package hostupdate

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

// testSources 是直连 GitHub + ghcr.io 的默认更新来源，与生产默认值一致。
var testSources = Sources{GitHubSource: "direct", ImageSource: "ghcr"}

type rollbackTestRunner struct {
	calls                []string
	marker               string
	backupFailure        bool
	oldStartFailure      bool
	rollbackStartFailure bool
	databaseFailure      bool
	dataFailure          bool
	databaseRestored     []byte
	dataRestored         []byte
	dataCleaned          bool
	servicesStarted      bool
	dataBeforeStart      bool
}

func (r *rollbackTestRunner) Run(_ context.Context, _ string, args, _ []string, stdout, _ io.Writer) error {
	joined := strings.Join(args, " ")
	r.calls = append(r.calls, joined)
	switch {
	case strings.Contains(joined, " pull backend web yingce-agent"):
		r.marker = "committed-during-image-download"
	case strings.Contains(joined, "image inspect"):
		image := args[2]
		repository := image[:strings.LastIndex(image, ":")]
		data, _ := json.Marshal([]string{repository + "@sha256:" + strings.Repeat("a", 64)})
		_, _ = stdout.Write(data)
	case strings.Contains(joined, "pg_dump"):
		_, _ = io.WriteString(stdout, "database:"+r.marker)
	case strings.Contains(joined, "tar backend -C /data -cf - ."):
		if r.backupFailure {
			return errors.New("injected backend-data backup failure")
		}
		writer := tar.NewWriter(stdout)
		content := []byte(r.marker)
		if err := writer.WriteHeader(&tar.Header{Name: "./committed.txt", Mode: 0o600, Size: int64(len(content)), Typeflag: tar.TypeReg}); err != nil {
			return err
		}
		if _, err := writer.Write(content); err != nil {
			return err
		}
		if err := writer.Close(); err != nil {
			return err
		}
	case strings.Contains(joined, " run --rm migrate"):
		return errors.New("injected migration failure")
	case strings.Contains(joined, " stop web backend yingce-agent"):
		r.dataCleaned = false
		r.servicesStarted = false
	case strings.Contains(joined, " start backend yingce-agent web") && r.oldStartFailure:
		return errors.New("injected old service startup failure")
	case strings.Contains(joined, "entry in /data/"):
		r.dataCleaned = true
	case strings.Contains(joined, " up -d") && strings.Contains(joined, "--remove-orphans"):
		r.servicesStarted = true
		r.dataBeforeStart = !r.dataFailure && !r.databaseFailure && len(r.databaseRestored) > 0 && len(r.dataRestored) > 0
		if r.rollbackStartFailure {
			return errors.New("injected partial rollback service startup failure")
		}
	}
	return nil
}

func (r *rollbackTestRunner) RunWithInput(_ context.Context, _ string, args, _ []string, input io.Reader, _, _ io.Writer) error {
	joined := strings.Join(args, " ")
	r.calls = append(r.calls, joined)
	data, err := io.ReadAll(input)
	if err != nil {
		return err
	}
	switch {
	case strings.Contains(joined, "pg_restore"):
		if r.databaseFailure {
			return errors.New("injected database restore failure")
		}
		r.databaseRestored = data
	case strings.Contains(joined, "tar backend -C /data -xf -"):
		if r.dataFailure {
			return errors.New("injected data restore failure")
		}
		r.dataRestored = data
	case strings.Contains(joined, "tar backend -C /data"):
		return errors.New("unexpected data restore command")
	}
	return nil
}

type releaseTestTransport struct{ base http.RoundTripper }

func (t releaseTestTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	if request.URL.Host == "raw.githubusercontent.com" {
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body:       io.NopCloser(strings.NewReader("services:\n  backend:\n    image: test\n")),
			Request:    request,
		}, nil
	}
	return t.base.RoundTrip(request)
}

func newRollbackTestManager(t *testing.T, runner *rollbackTestRunner) (*Manager, func()) {
	t.Helper()
	installDir := t.TempDir()
	stateDir := filepath.Join(installDir, "state")
	backupDir := filepath.Join(installDir, "backups")
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(backupDir, 0o700); err != nil {
		t.Fatal(err)
	}
	composePath := filepath.Join(installDir, "docker-compose.deploy.yml")
	envPath := filepath.Join(installDir, ".env")
	if err := os.WriteFile(composePath, []byte("services:\n  backend:\n    image: old\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(envPath, []byte("CANVAS_IMAGE_TAG=1.0.0\nPOSTGRES_USER=canvas\nPOSTGRES_DB=canvas\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/health" {
			http.NotFound(w, request)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"code":0,"data":{"build":{"version":"v1.0.0"}}}`)
	}))
	manager := &Manager{
		config: Config{
			Repository:   "example/canvas",
			InstallDir:   installDir,
			ComposeFile:  "docker-compose.deploy.yml",
			EnvFile:      ".env",
			StateDir:     stateDir,
			BackupDir:    backupDir,
			HealthURL:    server.URL + "/health",
			StableWindow: time.Millisecond,
			StepTimeout:  time.Minute,
		},
		runner: runner,
		httpClient: &http.Client{
			Transport: releaseTestTransport{base: http.DefaultTransport},
			Timeout:   time.Second,
		},
		state: persistedState{Operation: Operation{Phase: PhasePreflight, FromVersion: "v1.0.0", TargetVersion: "v1.0.1"}},
	}
	return manager, server.Close
}

func TestUpdateMigrationFailureRestoresFinalDatabaseAndBackendDataSnapshot(t *testing.T) {
	runner := &rollbackTestRunner{marker: "before-image-download"}
	manager, closeServer := newRollbackTestManager(t, runner)
	defer closeServer()

	manager.runUpdate("v1.0.0", "v1.0.1", testSources)

	if manager.state.Operation.Phase != PhaseRolledBack {
		t.Fatalf("operation phase = %q, want rolled_back; operation=%#v", manager.state.Operation.Phase, manager.state.Operation)
	}
	if manager.state.LastBackup == nil {
		t.Fatal("final backup was not retained")
	}
	if !bytes.Contains(runner.databaseRestored, []byte("database:committed-during-image-download")) {
		t.Fatalf("restored database missed committed write during image download: %q", runner.databaseRestored)
	}
	archive := tar.NewReader(bytes.NewReader(runner.dataRestored))
	header, err := archive.Next()
	if err != nil {
		t.Fatalf("read restored backend data archive: %v", err)
	}
	content, err := io.ReadAll(archive)
	if err != nil {
		t.Fatal(err)
	}
	if header.Name != "./committed.txt" || string(content) != "committed-during-image-download" {
		t.Fatalf("restored backend data = %q:%q", header.Name, content)
	}
	if !runner.dataBeforeStart {
		t.Fatal("old services started before database and backend data restoration completed")
	}
	assertCallOrder(t, runner.calls,
		"stop web backend yingce-agent",
		"pg_dump",
		"run --rm migrate",
		"pg_restore",
		"entry in /data/",
		"tar backend -C /data -xf -",
		"up -d --pull never --remove-orphans",
	)
}

func TestBackupFailureRestartsOldServicesWithoutDatabaseOrDataRestore(t *testing.T) {
	runner := &rollbackTestRunner{marker: "committed-during-image-download", backupFailure: true}
	manager, closeServer := newRollbackTestManager(t, runner)
	defer closeServer()

	manager.runUpdate("v1.0.0", "v1.0.1", testSources)

	if manager.state.Operation.Phase != PhaseFailed {
		t.Fatalf("operation phase = %q, want failed; operation=%#v", manager.state.Operation.Phase, manager.state.Operation)
	}
	for _, call := range runner.calls {
		if strings.Contains(call, "dropdb") || strings.Contains(call, "pg_restore") || strings.Contains(call, " -xf -") || strings.Contains(call, "run --rm migrate") {
			t.Fatalf("backup failure must not restore or migrate: %s", call)
		}
	}
	if runner.dataCleaned || runner.servicesStarted {
		t.Fatalf("backup failure changed backend data or used target up path: cleaned=%t started=%t", runner.dataCleaned, runner.servicesStarted)
	}
	if !hasCall(runner.calls, "start backend yingce-agent web") {
		t.Fatal("old services were not restarted after backup failure")
	}
}

func TestBackupFailureAndOldServiceStartFailureRequireManualIntervention(t *testing.T) {
	runner := &rollbackTestRunner{marker: "committed-during-image-download", backupFailure: true, oldStartFailure: true}
	manager, closeServer := newRollbackTestManager(t, runner)
	defer closeServer()

	manager.runUpdate("v1.0.0", "v1.0.1", testSources)

	if manager.state.Operation.Phase != PhaseManualIntervention {
		t.Fatalf("operation phase = %q, want manual_intervention; operation=%#v", manager.state.Operation.Phase, manager.state.Operation)
	}
	if !strings.Contains(manager.state.Operation.Error, "恢复旧服务") {
		t.Fatalf("manual intervention error does not identify old service recovery: %q", manager.state.Operation.Error)
	}
	if runner.servicesStarted || !hasCall(runner.calls, "start backend yingce-agent web") {
		t.Fatalf("unexpected service start state: started=%t calls=%#v", runner.servicesStarted, runner.calls)
	}
	if !strings.Contains(runner.calls[len(runner.calls)-1], "stop web backend yingce-agent") {
		t.Fatalf("failed old service restart did not stop partial services: %#v", runner.calls)
	}
}

func TestDatabaseRestoreFailureKeepsBusinessServicesStopped(t *testing.T) {
	runner := &rollbackTestRunner{marker: "committed-during-image-download", databaseFailure: true}
	manager, closeServer := newRollbackTestManager(t, runner)
	defer closeServer()

	manager.runUpdate("v1.0.0", "v1.0.1", testSources)

	if manager.state.Operation.Phase != PhaseManualIntervention {
		t.Fatalf("operation phase = %q, want manual_intervention; operation=%#v", manager.state.Operation.Phase, manager.state.Operation)
	}
	if runner.dataCleaned || runner.servicesStarted || hasCall(runner.calls, "-xf -") || hasCall(runner.calls, " up -d --pull never --remove-orphans") {
		t.Fatalf("database restore failure proceeded to data restore or service start: %#v", runner)
	}
}

func TestBackendDataRestoreFailureKeepsBusinessServicesStopped(t *testing.T) {
	runner := &rollbackTestRunner{marker: "committed-during-image-download", dataFailure: true}
	manager, closeServer := newRollbackTestManager(t, runner)
	defer closeServer()

	manager.runUpdate("v1.0.0", "v1.0.1", testSources)

	if manager.state.Operation.Phase != PhaseManualIntervention {
		t.Fatalf("operation phase = %q, want manual_intervention; operation=%#v", manager.state.Operation.Phase, manager.state.Operation)
	}
	if !runner.dataCleaned || runner.servicesStarted || !hasCall(runner.calls, "tar backend -C /data -xf -") || hasCall(runner.calls, " up -d --pull never --remove-orphans") {
		t.Fatalf("data restore failure proceeded to service start: %#v", runner)
	}
}

func TestRollbackStartupFailureStopsPartiallyStartedBusinessServices(t *testing.T) {
	runner := &rollbackTestRunner{marker: "committed-during-image-download", rollbackStartFailure: true}
	manager, closeServer := newRollbackTestManager(t, runner)
	defer closeServer()

	manager.runUpdate("v1.0.0", "v1.0.1", testSources)

	if manager.state.Operation.Phase != PhaseManualIntervention {
		t.Fatalf("operation phase = %q, want manual_intervention; operation=%#v", manager.state.Operation.Phase, manager.state.Operation)
	}
	if runner.servicesStarted || len(runner.calls) == 0 || !strings.Contains(runner.calls[len(runner.calls)-1], "stop web backend yingce-agent") {
		t.Fatalf("partially started services were not stopped after rollback startup failure: started=%t calls=%#v", runner.servicesStarted, runner.calls)
	}
}

func TestValidateBackendDataTarRejectsPathTraversal(t *testing.T) {
	var buffer bytes.Buffer
	writer := tar.NewWriter(&buffer)
	content := []byte("outside")
	if err := writer.WriteHeader(&tar.Header{Name: "../../outside.txt", Mode: 0o600, Size: int64(len(content)), Typeflag: tar.TypeReg}); err != nil {
		t.Fatal(err)
	}
	if _, err := writer.Write(content); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	if err := validateBackendDataTar(bytes.NewReader(buffer.Bytes())); err == nil {
		t.Fatal("path traversal entry was accepted")
	}
}

func TestValidateBackendDataBackupRejectsPathTraversal(t *testing.T) {
	var tarBuffer bytes.Buffer
	writer := tar.NewWriter(&tarBuffer)
	if err := writer.WriteHeader(&tar.Header{Name: "../../outside.txt", Mode: 0o600, Size: 1, Typeflag: tar.TypeReg}); err != nil {
		t.Fatal(err)
	}
	if _, err := writer.Write([]byte("x")); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	backup := writeTestBackup(t, t.TempDir(), tarBuffer.Bytes())
	if err := validateBackendDataBackup(backup); err == nil {
		t.Fatal("backup containing path traversal was accepted")
	}
}

func TestValidateBackendDataTarLinks(t *testing.T) {
	for _, test := range []struct {
		name    string
		headers []tar.Header
		valid   bool
	}{
		{"contained links", []tar.Header{{Name: "file", Typeflag: tar.TypeReg}, {Name: "alias", Typeflag: tar.TypeSymlink, Linkname: "file"}, {Name: "hard", Typeflag: tar.TypeLink, Linkname: "file"}}, true},
		{"link chain parent traversal", []tar.Header{{Name: "a", Typeflag: tar.TypeSymlink, Linkname: "."}, {Name: "b", Typeflag: tar.TypeSymlink, Linkname: "a/../outside"}}, false},
		{"link before child", []tar.Header{{Name: "alias", Typeflag: tar.TypeSymlink, Linkname: "dir"}, {Name: "alias/file", Typeflag: tar.TypeReg}}, false},
		{"link after child", []tar.Header{{Name: "alias/file", Typeflag: tar.TypeReg}, {Name: "alias", Typeflag: tar.TypeSymlink, Linkname: "dir"}}, false},
		{"hard link to symlink", []tar.Header{{Name: "alias", Typeflag: tar.TypeSymlink, Linkname: "file"}, {Name: "hard", Typeflag: tar.TypeLink, Linkname: "alias"}}, false},
		{"duplicate path", []tar.Header{{Name: "file", Typeflag: tar.TypeReg}, {Name: "./file", Typeflag: tar.TypeSymlink, Linkname: "target"}}, false},
		{"absolute link", []tar.Header{{Name: "alias", Typeflag: tar.TypeSymlink, Linkname: "/outside"}}, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			var buffer bytes.Buffer
			writer := tar.NewWriter(&buffer)
			for _, header := range test.headers {
				if err := writer.WriteHeader(&header); err != nil {
					t.Fatal(err)
				}
			}
			if err := writer.Close(); err != nil {
				t.Fatal(err)
			}
			err := validateBackendDataTar(bytes.NewReader(buffer.Bytes()))
			if (err == nil) != test.valid {
				t.Fatalf("valid=%t error=%v", test.valid, err)
			}
		})
	}
}

func hasCall(calls []string, fragment string) bool {
	for _, call := range calls {
		if strings.Contains(call, fragment) {
			return true
		}
	}
	return false
}

func assertCallOrder(t *testing.T, calls []string, fragments ...string) {
	t.Helper()
	start := 0
	for _, fragment := range fragments {
		found := -1
		for index := start; index < len(calls); index++ {
			if strings.Contains(calls[index], fragment) {
				found = index
				break
			}
		}
		if found < 0 {
			t.Fatalf("call %q missing after index %d; calls=%#v", fragment, start, calls)
		}
		start = found + 1
	}
}

func writeTestBackup(t *testing.T, directory string, dataTar []byte) Backup {
	t.Helper()
	path := filepath.Join(directory, "rollback-fixture.zip")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	writer := zip.NewWriter(file)
	for name, content := range map[string][]byte{
		"metadata.json":    []byte(`{"version":"v1.0.0"}`),
		"database.dump":    []byte("database snapshot"),
		"backend-data.tar": dataTar,
	} {
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write(content); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	hash := sha256.Sum256(data)
	return Backup{ID: "rollback-fixture", Path: path, Checksum: "sha256:" + hex.EncodeToString(hash[:]), Version: "v1.0.0"}
}

type rollbackDockerCall struct {
	Args []string
	Tag  string
}

// Every Docker invocation stays in this test executable, including pg_restore's stdin.
func TestRollbackDockerHelper(t *testing.T) {
	if os.Getenv("HOSTUPDATE_DOCKER_HELPER") != "1" {
		return
	}
	separator := slices.Index(os.Args, "--")
	if separator < 0 {
		os.Exit(2)
	}
	args := os.Args[separator+1:]
	file, err := os.OpenFile(os.Getenv("HOSTUPDATE_DOCKER_CALLS"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		os.Exit(2)
	}
	err = json.NewEncoder(file).Encode(rollbackDockerCall{Args: args, Tag: os.Getenv("CANVAS_IMAGE_TAG")})
	_ = file.Close()
	if err != nil {
		os.Exit(2)
	}
	for _, step := range []string{"stop", "config", "dropdb", "createdb", "pg_restore", "up"} {
		if !slices.Contains(args, step) {
			continue
		}
		if step == "pg_restore" {
			input, readErr := io.ReadAll(os.Stdin)
			if readErr != nil || os.WriteFile(os.Getenv("HOSTUPDATE_RESTORED_DATABASE"), input, 0o600) != nil {
				os.Exit(2)
			}
		}
		if step == os.Getenv("HOSTUPDATE_DOCKER_FAILURE") {
			if os.Getenv("HOSTUPDATE_SILENT_FAILURE") != "1" {
				_, _ = io.WriteString(os.Stderr, step+" fixture failure")
			}
			os.Exit(1)
		}
	}
	os.Exit(0)
}

type rollbackHealthTransport struct{ requests int }

func (transport *rollbackHealthTransport) RoundTrip(*http.Request) (*http.Response, error) {
	transport.requests++
	return &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader(`{"code":0,"data":{"build":{"version":"1.0.0"}}}`)),
		Header:     make(http.Header),
	}, nil
}

func rollbackFixture(t *testing.T) (*Manager, Backup, *rollbackHealthTransport) {
	t.Helper()
	root := t.TempDir()
	installDir := filepath.Join(root, "canvas installation")
	stateDir := filepath.Join(root, "updater state")
	binDir := filepath.Join(root, "fixture bin")
	for _, directory := range []string{installDir, stateDir, binDir} {
		if err := os.MkdirAll(directory, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	shimName := "docker"
	shim := "#!/bin/sh\nexec \"$HOSTUPDATE_TEST_BINARY\" -test.run '^TestRollbackDockerHelper$' -- \"$@\"\n"
	if runtime.GOOS == "windows" {
		shimName = "docker.cmd"
		shim = "@echo off\r\n\"%HOSTUPDATE_TEST_BINARY%\" -test.run \"^TestRollbackDockerHelper$\" -- %*\r\nexit /b %ERRORLEVEL%\r\n"
	}
	if err := os.WriteFile(filepath.Join(binDir, shimName), []byte(shim), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir)
	t.Setenv("HOSTUPDATE_TEST_BINARY", binary)
	t.Setenv("HOSTUPDATE_DOCKER_HELPER", "1")
	t.Setenv("HOSTUPDATE_DOCKER_FAILURE", "")
	t.Setenv("HOSTUPDATE_SILENT_FAILURE", "")
	t.Setenv("HOSTUPDATE_DOCKER_CALLS", filepath.Join(root, "docker-calls.jsonl"))
	t.Setenv("HOSTUPDATE_RESTORED_DATABASE", filepath.Join(root, "restored-database"))
	transport := &rollbackHealthTransport{}
	manager := &Manager{
		config: Config{
			InstallDir: installDir, StateDir: stateDir,
			ComposeFile: "compose.yml", EnvFile: ".env",
			StepTimeout: time.Minute, StableWindow: time.Nanosecond,
			HealthURL: "http://rollback.invalid/api/health/ready",
		},
		runner:     execRunner{dir: installDir},
		httpClient: &http.Client{Transport: transport},
	}
	for path, data := range map[string]string{
		manager.composePath():         "services: {} # current\n",
		manager.previousComposePath(): "services: {} # old\n",
		manager.envPath():             "CANVAS_IMAGE_TAG=2.0.0\nPOSTGRES_DB=canvas\n",
		manager.previousEnvPath():     "CANVAS_IMAGE_TAG=1.0.0\nPOSTGRES_DB=canvas\n",
	} {
		if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	backup := Backup{ID: "rollback-fixture", Path: filepath.Join(root, "backup.zip"), Version: "v1.0.0"}
	file, err := os.Create(backup.Path)
	if err != nil {
		t.Fatal(err)
	}
	archive := zip.NewWriter(file)
	var backendData bytes.Buffer
	tarWriter := tar.NewWriter(&backendData)
	if err := tarWriter.WriteHeader(&tar.Header{Name: ".settings-key", Mode: 0o600, Size: 3}); err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(tarWriter, "key"); err != nil {
		t.Fatal(err)
	}
	if err := tarWriter.Close(); err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string][]byte{"metadata.json": []byte(`{"format":1,"version":"v1.0.0"}`), "database.dump": []byte("previous database"), "backend-data.tar": backendData.Bytes()} {
		if err := writeZipBytes(archive, name, data); err != nil {
			t.Fatal(err)
		}
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(backup.Path)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(data)
	backup.Checksum = "sha256:" + hex.EncodeToString(digest[:])
	manager.state = persistedState{
		LastBackup: &backup, RollbackVersion: backup.Version,
		Operation: Operation{ID: "rollback-fixture", Phase: PhaseRollingBack, Error: "original update failure", Logs: []LogEntry{{Message: "original evidence"}}},
	}
	return manager, backup, transport
}

func rollbackCalls(t *testing.T) []rollbackDockerCall {
	t.Helper()
	file, err := os.Open(os.Getenv("HOSTUPDATE_DOCKER_CALLS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := json.NewDecoder(file)
	var calls []rollbackDockerCall
	for {
		var call rollbackDockerCall
		if err := decoder.Decode(&call); err == io.EOF {
			break
		} else if err != nil {
			t.Fatal(err)
		}
		calls = append(calls, call)
	}
	return calls
}

func TestRollbackStopsAfterPrerequisiteFailure(t *testing.T) {
	for _, failure := range []string{"stop", "missing-compose", "missing-env", "unreadable-compose", "unreadable-env", "config", "checksum", "system-database", "dropdb", "createdb", "pg_restore", "pg_restore-silent"} {
		t.Run(failure, func(t *testing.T) {
			manager, backup, transport := rollbackFixture(t)
			switch failure {
			case "missing-compose":
				if err := os.Remove(manager.previousComposePath()); err != nil {
					t.Fatal(err)
				}
			case "missing-env":
				if err := os.Remove(manager.previousEnvPath()); err != nil {
					t.Fatal(err)
				}
			case "unreadable-compose", "unreadable-env":
				path := manager.previousComposePath()
				if failure == "unreadable-env" {
					path = manager.previousEnvPath()
				}
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
				if err := os.Mkdir(path, 0o700); err != nil {
					t.Fatal(err)
				}
			case "checksum":
				backup.Checksum = "invalid-checksum"
			case "system-database":
				if err := setEnvValue(manager.previousEnvPath(), "POSTGRES_DB", "postgres"); err != nil {
					t.Fatal(err)
				}
			case "pg_restore-silent":
				t.Setenv("HOSTUPDATE_DOCKER_FAILURE", "pg_restore")
				t.Setenv("HOSTUPDATE_SILENT_FAILURE", "1")
			default:
				t.Setenv("HOSTUPDATE_DOCKER_FAILURE", failure)
			}
			manager.runRollback(backup.Version, backup, true)
			calls := rollbackCalls(t)
			for _, call := range calls {
				if slices.Contains(call.Args, "up") {
					t.Errorf("started services after %s failure: %v", failure, call.Args)
				}
			}
			if failure == "stop" && len(calls) != 1 {
				t.Errorf("continued recovery after stop failed: %v", calls)
			}
			if transport.requests != 0 {
				t.Errorf("checked health after failed prerequisite: requests=%d", transport.requests)
			}
			operation := manager.state.Operation
			if operation.Phase != PhaseManualIntervention || operation.RollbackError == "" || operation.Error != "original update failure" || !operation.AutomaticRollback || operation.FinishedAt == nil {
				t.Errorf("rollback failure evidence lost: %+v", operation)
			}
			if operation.Logs[0].Message != "original evidence" || manager.state.LastBackup.ID != backup.ID || manager.state.RollbackVersion != backup.Version {
				t.Fatal("existing operation evidence or backup metadata was changed")
			}
			if failure == "pg_restore-silent" && !strings.Contains(operation.RollbackError, "exit status 1") {
				t.Errorf("pg_restore exit cause was lost: %q", operation.RollbackError)
			}
			if err := manager.loadState(); err != nil || manager.state.Operation.RollbackError != operation.RollbackError {
				t.Fatalf("failure result was not persisted: %v", err)
			}
		})
	}
}

func TestRollbackManagementAPIKeepsAcceptedRequestAndStatus(t *testing.T) {
	manager, backup, _ := rollbackFixture(t)
	manager.state.Operation.Phase = PhaseIdle
	t.Setenv("HOSTUPDATE_DOCKER_FAILURE", "stop")
	token := strings.Repeat("t", 32)
	server, err := NewServer(manager, token)
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/v1/rollback", strings.NewReader(`{"reason":"fixture rollback"}`))
	unauthorized := httptest.NewRecorder()
	server.Handler().ServeHTTP(unauthorized, request)
	if unauthorized.Code != http.StatusUnauthorized || manager.Snapshot().Operation.Phase != PhaseIdle {
		t.Fatal("unauthenticated rollback changed state")
	}
	request = httptest.NewRequest(http.MethodPost, "/v1/rollback", strings.NewReader(`{"reason":"fixture rollback"}`))
	request.Header.Set("Authorization", "Bearer "+token)
	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, request)
	var accepted Status
	if err := json.Unmarshal(response.Body.Bytes(), &accepted); err != nil || response.Code != http.StatusAccepted || accepted.Operation.Phase != PhaseRollingBack || accepted.Operation.TargetVersion != backup.Version {
		t.Fatalf("rollback acceptance contract changed: status=%d payload=%s err=%v", response.Code, response.Body, err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for manager.Snapshot().Operation.Phase.Active() && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	operation := manager.Snapshot().Operation
	if operation.Phase != PhaseManualIntervention || operation.AutomaticRollback || operation.FromVersion != "v2.0.0" || operation.RollbackError == "" || !strings.Contains(operation.Logs[0].Message, "fixture rollback") {
		t.Fatalf("manual rollback status contract changed: %+v", operation)
	}
}

func TestRollbackKeepsSuccessfulRecoveryContract(t *testing.T) {
	for _, automatic := range []bool{false, true} {
		t.Run(map[bool]string{false: "manual", true: "automatic"}[automatic], func(t *testing.T) {
			manager, backup, transport := rollbackFixture(t)
			manager.runRollback(backup.Version, backup, automatic)
			if manager.state.Operation.Phase != PhaseRolledBack || manager.state.Operation.RollbackError != "" || manager.state.Operation.AutomaticRollback != automatic || manager.state.Operation.Error != "original update failure" {
				t.Fatalf("unexpected recovery result: %+v", manager.state.Operation)
			}
			calls := rollbackCalls(t)
			if !slices.Contains(calls[0].Args, "yingce-agent") {
				t.Error("rollback did not stop the Agent runtime")
			}
			for _, call := range calls {
				for key, want := range map[string]string{"--project-name": composeProjectName(manager.config.InstallDir), "--env-file": manager.envPath(), "-f": manager.composePath()} {
					index := slices.Index(call.Args, key)
					if index < 0 || index+1 >= len(call.Args) || call.Args[index+1] != want {
						t.Errorf("%s identity mismatch: %v, want %s", key, call.Args, want)
					}
				}
				if call.Tag != "1.0.0" {
					t.Errorf("recovery used image tag %q", call.Tag)
				}
				if slices.Contains(call.Args, "up") && !slices.Contains(call.Args, "never") {
					t.Error("rollback attempted to pull images")
				}
			}
			data, err := os.ReadFile(os.Getenv("HOSTUPDATE_RESTORED_DATABASE"))
			if err != nil || string(data) != "previous database" {
				t.Fatalf("database restore input was lost: %q, %v", data, err)
			}
			if transport.requests < 2 {
				t.Errorf("stable health verification was skipped: requests=%d", transport.requests)
			}
			if err := manager.loadState(); err != nil || manager.state.Operation.Phase != PhaseRolledBack {
				t.Fatalf("recovery result was not persisted: %v", err)
			}
		})
	}
}
