package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"yingce/backend/internal/model"
	"yingce/backend/internal/repository"
	"yingce/backend/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestWelcomeAvailabilityPublicRoute(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqlDB.Close() })
	if err := db.AutoMigrate(&model.SystemSetting{}); err != nil {
		t.Fatal(err)
	}
	router := gin.New()
	RegisterFeatureAvailabilityRoutes(router.Group("/api"), service.New(repository.New(db), t.TempDir()))
	for _, enabled := range []bool{true, false, true} {
		payload, _ := json.Marshal(map[string]bool{"welcomeEnabled": enabled})
		if err := db.Save(&model.SystemSetting{Key: "feature_availability", ValueJSON: string(payload)}).Error; err != nil {
			t.Fatal(err)
		}
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/public/welcome", nil))
		if response.Code != http.StatusOK || response.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("unexpected public response: %d %s", response.Code, response.Body.String())
		}
		var body struct {
			Code int             `json:"code"`
			Data map[string]bool `json:"data"`
		}
		if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if body.Code != 0 || len(body.Data) != 1 || body.Data["welcomeEnabled"] != enabled {
			t.Fatalf("unexpected public payload: %s", response.Body.String())
		}
	}
}

func TestFeatureAvailabilityPublicRouteAndAnonymousSession(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqlDB.Close() })
	if err := db.AutoMigrate(&model.SystemSetting{}); err != nil {
		t.Fatal(err)
	}
	if err := db.Save(&model.SystemSetting{Key: "feature_availability", ValueJSON: `{"imageWorkbenchEnabled":true,"writingPlatformEnabled":true}`}).Error; err != nil {
		t.Fatal(err)
	}
	svc := service.New(repository.New(db), t.TempDir())
	publicRouter := gin.New()
	RegisterFeatureAvailabilityRoutes(publicRouter.Group("/api"), svc)
	response := httptest.NewRecorder()
	publicRouter.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/public/features", nil))
	if response.Code != http.StatusOK || response.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("unexpected public features response: %d %s", response.Code, response.Body.String())
	}
	var publicBody struct {
		Data struct {
			Features map[string]any `json:"features"`
		} `json:"data"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &publicBody); err != nil {
		t.Fatal(err)
	}
	if publicBody.Data.Features["writingPlatformEnabled"] != true || publicBody.Data.Features["imageWorkbenchEnabled"] != true {
		t.Fatalf("public feature flags = %#v", publicBody.Data.Features)
	}
	for _, key := range []string{"configured", "updatedBy", "updatedAt"} {
		if _, ok := publicBody.Data.Features[key]; ok {
			t.Fatalf("public feature flags expose admin metadata: %#v", publicBody.Data.Features)
		}
	}

	authRouter := gin.New()
	RegisterAuthRoutes(authRouter.Group("/api"), svc)
	response = httptest.NewRecorder()
	authRouter.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/auth/session", nil))
	if response.Code != http.StatusOK || response.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("anonymous session response: %d %s", response.Code, response.Body.String())
	}
	var sessionBody struct {
		Data struct {
			User     any            `json:"user"`
			Features map[string]any `json:"features"`
		} `json:"data"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &sessionBody); err != nil {
		t.Fatal(err)
	}
	if sessionBody.Data.User != nil || sessionBody.Data.Features["writingPlatformEnabled"] != true {
		t.Fatalf("anonymous session payload = %#v", sessionBody.Data)
	}
	for _, key := range []string{"configured", "updatedBy", "updatedAt"} {
		if _, ok := sessionBody.Data.Features[key]; ok {
			t.Fatalf("anonymous session exposes admin metadata: %#v", sessionBody.Data.Features)
		}
	}
}
