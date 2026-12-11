# AGENTS.md

本文件是 `anlongvip/zm-ai-canvas`（基于 `ddcat-ai/open-ai-canvas` 的 1:1 跟随二开）中 AI 与协作者的唯一精简工作约定。用户当前指令优先于本文件；所有结论必须回溯到当前代码、配置、测试或日志，不得凭历史印象推断。

## 1. 仓库定位与二开隔离原则

- **结构**：`web/`（Vite + React 19 + TS + AntD + Tailwind + Zustand + TanStack Query）、`backend/`（Go 1.25 + Gin + GORM + SQLite/PostgreSQL + Redis）、`yingce-agent/`（独立 Node Agent 服务）、`docs/`（Fumadocs MDX）。
- **低冲突二开**：每次上游更新都会 1:1 合并并发布。二开逻辑优先写入**独立文件**（如 `finance_billing_runtime.go`、`storage_lock.go`、`locale-bundles.ts`），在上游热点文件只保留极窄调用点；不为旧字段/旧 API 增加兼容层，不为“统一风格”大面积改写上游文件。
- **工作区纪律**：动手前先查 `git status --short`、`git log --oneline origin/main..main`、`git worktree list`。严禁覆盖/回滚非本次任务的用户改动，不使用 `git reset --hard` 或 `git checkout --`。

## 2. 架构与接口契约

### 后端（`backend/`）
- **调用链**：`HTTP -> handler -> service（aliases 稳定导出面）-> app（组合根）-> 业务域包 -> repository/model -> database`。域包不得 import `internal/service` 或 `internal/app`。
- **响应与安全**：接口统一返回 `{ code, data, msg, reason }`（错误码见 `docs/content/docs/backend/http-api.mdx`），失败同时返回真实 HTTP 状态码。所有读写与管理员权限必须在 service 校验归属与身份；出站 HTTP 统一经 `internal/outbound` 做 SSRF 防护（只通过 `CANVAS_ALLOWED_PRIVATE_UPSTREAM_HOSTS` 精确放行私网）；控制面写接口限制请求体大小。
- **Agent 边界**：本地未设 `YINGCE_AGENT_URL` 时内嵌运行 `backend/agent-runtime/pi`；生产配置 `YINGCE_AGENT_URL` 后只调用 `yingce-agent` 容器，远程失败**严禁回退内嵌进程**。
- **数据表变更**：改动 schema 或字段时同步更新 `docs/content/docs/backend/backend-database.mdx`，不改动上游既有迁移编号与校验和。

### 前端（`web/`）
- **API 唯一入口**：业务 JSON 只通过 `web/src/services/api/request.ts` 导出的 `http`（自动解包 `{ code, data, msg, reason }`，`code !== 0` 抛 `ApiError`，用 `ApiError.reason`/`code` 判断而非解析 `msg`）；二进制用 `http.raw`；自定义渠道走 `channel-transport.ts` + 后端 `/api/ai/custom`。
- **原始 `fetch` 与缓存**：`fetch` 仅用于媒体 blob/data URL、资源或 SSE，必须校验 `response.ok`（媒体拉取优先用 `web/src/lib/fetch-blob.ts` 的 `fetchCheckedBlob`）。大对象用带用户 scope 的 `localforage`，账号切换必须清空 React Query、资源和内存缓存；写路径失败向上抛出，UI 必须区分本地缓存与服务端落库。
- **UI 与画布规范**：新建或改造页面、弹窗、后台页、画布组件前先读 `skills/SKILLS.md`，按对应 Skill 执行（三层 CSS token、`AppModal`/`AppDrawer`、不新增全局 `.ant-*` 补丁、不造独立静态 HTML 代替真实页面验证）。改了 Skill 或引用路径后跑 `bun scripts/check-skills.mjs`。

## 3. 本地开发、部署与安全底线

- **本地开发**：后端固定使用被忽略的数据目录 `CANVAS_BACKEND_DATA_DIR=../.local/project-workbench-debug go run ./cmd/server`（不把 `backend/data` 当开发库）；前端在 `web/` 仅用 Bun（禁止提交 `package-lock.json` / `pnpm-lock.yaml` / `yarn.lock`）；默认不自行启动 dev server，除非用户要求预览或联调。
- **生产部署**：默认采用 `scripts/install-server-image.sh` + 官方 Release + `docker-compose.deploy.yml` + Host Updater（PostgreSQL、Redis、migrate、yingce-agent、backend、web），公网仅暴露 web 端口。严禁把 `.env`、数据库、`.settings-key`、Cookie 或真实 API Key 写入日志、URL 或提交到仓库。
- **生产操作边界**：服务器更新、回滚、修改线上配置、执行 `docker`/`systemctl`、推送远端或打发版 tag 必须经用户明确确认；健康检查不能替代登录、SSE、任务生成与计费验收。

## 4. 验证纪律

- **迭代期**：只跑受影响的专项测试，同类失败连续 3 次停止盲试并汇报现象与假设。
- **推送前门禁（必须）**：
  - 修改过的 `web/` 文件单独执行 Prettier（`cd web && ./node_modules/.bin/prettier --write <文件>`），修改过的 `.go` 文件执行 `gofmt -w`。
  - Windows 运行 `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/verify-linux.ps1`（在干净提交上跑全量 Linux Go + PostgreSQL + Redis + Pi Agent + Web 检查）；Linux 直接运行 `bun scripts/verify-before-push.mjs --jobs 4`。
  - 交付时如实列出通过项与未覆盖项，不把静态阅读当运行验证。
- **提交规范**：`<type>(<scope>): <业务模块> - <变更摘要>`（`feat|fix|refactor|perf|docs|test|build|ci|chore|revert`）。

## 5. 上游同步与发版流程（每次上游更新 = 一次发版）

目标：**每次发版便宜、可重复、可回退**。详细模板见 `docs/upstream-sync.md`。

1. **同步**：`git fetch upstream`（已配置 `--no-tags` 防 tag 污染）→ 确认上游健康无半成品 → `git merge upstream/main` 处理冲突并核对下方 6 项不变量。
2. **本地验证**：提交后运行 `scripts/verify-linux.ps1`，全绿才可推送。若主工作区有未提交 WIP，用临时 `git worktree add` 发版，不 stash 用户改动。
3. **推 `main` 等 CI**：推送 `origin/main` 并确认同 SHA 的 CI 全绿、镜像已构建。
4. **切版打 tag**：先跑 `bun scripts/cut-release.mjs --dry-run` 向用户确认版本号与 `CHANGELOG.md` 条目，获批后 `--push`。确认 tag 流水线**复用 main 同 SHA 镜像**（`Build` 为 skipped）且 Release 附件齐全（更新器双架构二进制、`SHA256SUMS`、`docker-compose.deploy.yml`）。
5. **生产升级与留痕**：由用户在后台手动「检查更新 → 开始更新」；代理提供核对清单，验收后把版本、提交、三镜像 digest、Schema 与未覆盖项记入 `docs/plans/ops-log.md`。

### 发版必核二开不变量（仅靠无冲突不够）

| # | 回归项 | 判定标准 |
| --- | --- | --- |
| 1 | RunningHub 档位准入与单价 | 普通 / Plus / Ultra 档位与单价配置逐项一致 |
| 2 | 实际运行时间结算 | `taskCostTime` 成本核算与固定/按秒销售口径一致 |
| 3 | 取消 / 退款 / 防重退 | 终态、退款额、审计流水一致，已退不确定单不可二次退款 |
| 4 | 支付下单 / 查单 / 关单 | 无异常状态扩散，支付插件双架构冒烟通过 |
| 5 | Agent drain 与任务恢复 | 排空后无重复执行、无丢失会话 |
| 6 | Host Updater | 版本比较、备份、迁移、回滚状态机正常 |

### 禁止事项
- 禁止 tag 轮无条件重建镜像、同一 SHA 重复打 tag、一天发多版或推空提交。
- 禁止使用 `-rc`/预发布号打线上 tag（更新器会跳过 draft 与 prerelease）。
- 禁止重写已推送历史；禁止在未记录旧镜像与备份状态前执行回滚。
- 上游触及支付 RPC、数据库 schema、计费退款、任务恢复、Agent drain、host-updater 或 `docker-compose.deploy.yml` 时，必须人工逐行核对 diff 并补测。
