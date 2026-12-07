# 运营日志（代理交接）

本文件记录跨会话的现状、决定与待办。新会话先读这里，再读 `AGENTS.md` §10 / §10.7。

## 当前状态（2026-12-07）

| 项 | 值 |
| --- | --- |
| 最近已验证生产版本 | **`v1.8.6`**，Schema **105**（2026-11-18 核对时官方素材账本 4/4、五服务 healthy）；本轮未读取线上状态 |
| 仓库 | 根工作树 `E:\zm-ai-canvas` 保留用户改动；本轮发布工作树完成 `v1.9.0.6` 发版 |
| 当前发布提交 | 标签 `v1.9.0.6` 为 `eff69ceb`；正式 Release 已发布，生产是否已升级未核对 |
| 上游 | `upstream/main=ff1211f7`；Schema 目标 `121`，独立 yingce 迁移 5 项 |
| 生产域名 | `https://ai.zhimomedia.com`（宝塔反代 → 127.0.0.1:3000），`zhimo.pro` 301 跳转 |
| 服务器 | 香港 Debian 12，Compose **v2.40.3**（低于 2.30 会导致后台更新在备份步骤失败）；用户 2026-11-17 确认配置足够承载 v1.8.6 新增资源上限 |

## v1.9.0.6 用户分组统计修复（2026-12-07）

- 原因与范围：修复用户分组列表在 PostgreSQL 下的成员计数聚合查询。查询先在子查询计算有效分组，再按计算列汇总，避免 PostgreSQL 将重复绑定参数视为不同表达式。
- 提交与发布：修复提交 `7f672ad3`；发布提交及 tag `v1.9.0.6` 为 `eff69ceb2562f370b45158c6beebb22b793ce8f1`。发布工作树 `C:\Users\Administrator\.codex\worktrees\hotfix-user-group-counts\zm-ai-canvas` 保持干净。
- 验证：Linux 推送前验证在最终发布提交上 **9 项通过、0 项失败**，用时 485.8 秒；Web 检查因无前端改动跳过。Payment plugin 双架构 Docker 构建由 CI 覆盖。main Run `47770508757` 和 tag Run `47770549398` 均成功，tag 轮复用了 main 验证过的同一提交镜像。
- 镜像 digest：web `sha256:70c11654542b7e0e31db77d2a2a113a1685e87f09b7fbaa043e339a4130ae391`；backend `sha256:4e8807a3694cf03d5a7b55c62d5b45dafe500bdfc88427a25d6adf1bf6baefaf`；yingce-agent `sha256:fcfb0a00a5e67d0387b9633e8ea86a1a811cb11a79827933f489a5e6c2f1515e`。
- Release：GitHub Release `v1.9.0.6` 已正式发布，四项附件齐全。`docker-compose.deploy.yml` SHA256 `fbe9892bc9388bc8daedb126605d142611215393ae70baf556138eca7a2ac19f`；Host Updater amd64 `f6c17e864e4383d550db7072f60ab57783285ea9ee15f34e9e757b2344aa8528`；arm64 `8684b9f0b7f9b69b1efc14fd53cd2f239a768dff90ad33a3c91ec69611848f54`；`SHA256SUMS` `cf025bfdc927e84aac644c14459ece4b98c3f4c2f5b6c9d0b4f8af0d0f953c37`。
- 数据库与生产：本版只修复查询，无 Schema 变更。未执行后台更新、服务器操作或数据库迁移；生产状态本轮未重新核对，最近可查记录为 `v1.8.6` / Schema `105`。管理员需在后台手动检查更新。

## v1.9.0.4 正式 Release（2026-12-07）

- 基线：`origin/main=ea7a3008`（v1.9.0.3）；合并范围为上游 `f16676c3..ff1211f7`，共 54 个提交。上游 SHA 的 Actions workflow runs `47709587402` 和 `47709776674` 均成功。
- 合并候选在临时分支 `codex/sync-upstream-20261207` 和工作树 `E:\zm-ai-canvas-release-2026-12-07`。11 处冲突已解决，RunningHub 固定价与恢复、Agent drain、Host Updater 回滚/保留策略和镜像复用规则经差异核对后保留。
- 上游新增会员、发现广场、短剧批产、手机布局和视频协议能力。Schema 从 119 升至 121，yingce 独立迁移由 4 项升至 5 项。升级前备份和回退使用匹配版本数据库及后端数据目录。
- 发布：合并提交 `851d2251967473983aee24638b87eb50e0a220ea` 已推送到 `origin/main`；发布提交和 tag `v1.9.0.4` 为 `1bf4da2f8985afbbb71528a8fe3cb362ba1ba7de`。main Run `47725830057` 和 tag Run `47725834782` 均成功，tag 轮复用已验证的 main 镜像，未重建三张镜像。Release `https://github.com/anlongvip/zm-ai-canvas/releases/tag/v1.9.0.4` 已正式发布，tag 流水线从启动到发布约 10 分 20 秒。
- 验证：`scripts/verify-linux.ps1` **14 项通过、0 失败**（455.6 秒，并行 4），Web E2E、前端测试、类型检查、lint/format、后端分片、Agent 检查和 gofmt 均通过。Payment plugin 双架构 Docker 步骤在本次 CI 中按配置跳过，GitHub 的制品归档检查成功。
- Schema：主 Schema `119 → 121`，独立 yingce 迁移从 4 项升至 5 项。生产尚未迁移。
- 三张 GHCR 镜像 tag `1.9.0.4` 的 manifest digest：web `sha256:eeb1321cda0c3f34d4b540e774b3a17ace23bfe55583dcc344f4da66fcbe2107`；backend `sha256:91d606ffa911c77daed79b96bf9f6c4b008b606987f576eef5c229bade0b9b8f`；yingce-agent `sha256:95958393e954e351b718997bf643d169eb56f38ef7d3f47e3b7ad5021e1bec4b`。已从 GHCR Registry 读取并核对版本 tag。
- Release 附件：`docker-compose.deploy.yml` 5,847 B，SHA256 `fbe9892bc9388bc8daedb126605d142611215393ae70baf556138eca7a2ac19f`；Host Updater amd64 6,906,040 B，SHA256 `2ec9e2c26951057db21e293c9425cb2d1a450fd9ff43bce8c3a6e92da5d58ff1`；arm64 6,422,712 B，SHA256 `c990393dd1336ac4be75eb1ba338aafdf318e7498b61b75acb12eedf12780db6`；`SHA256SUMS` 212 B，SHA256 `66fb3ac71d56fed9af52dcaf41145315c22180f10b9327122780bb8e8c62b548`。下载附件已逐项核对 Release API 摘要，两个 updater 的实际哈希与 `SHA256SUMS` 一致。证据副本保存在 `.local/cache/release-v1.9.0.4/`。
- 生产动作：未执行后台更新、服务器配置、Docker/systemd 操作或数据库迁移。最近有记录的生产状态为 `v1.8.6` / Schema `105`（2026-11-18），本轮未重新核对。管理员可在后台手动检查更新，升级后核对版本 `v1.9.0.4`、Schema `121`、五服务健康、三镜像 digest 及历史任务和视频访问。

## v1.9.0 同步与发版准备（2026-11-30）

- 上游范围：共同基线 `7da665512f30efeb46fa6f9703aa6472dedadcf1`，合并至 `a2ecc6a083431886a9b78b5d78dce047fd7c6cc2`，共 87 个上游提交；远端正式标签为 `v1.9.0`。
- 合并：`088c03c318f9fe35ccfb09577bd6c8fa8de58abf`。RunningHub 算力档位保留在 `1b98a6e72bb1f358695bcd75625aaa3765baa6f1`，源提交 `1c378175b99404625ad40521b5b1fd241e9544fa`。
- 冲突与适配：已处理 finance、Host Updater、计费仓储、模型能力和短剧协议等共同修改；字段跟随上游改为参考音视频总时长；Host Updater 正式版本筛选与 Windows 回退测试已修复。
- Schema：`110 → 119`，涉及兑换与积分池、短剧分集与制作方案、请求协议快照、视频剪点和 MCP 模板。生产尚未迁移。
- 已验证：`go test ./internal/hostupdate/...`、模型能力专项、前端专项 171 项、typecheck、生产构建、lint、迁移版本匹配、RunningHub 入口测试均通过；最终提交 `7e76873c` 在 Linux 验证环境运行 `scripts/verify-linux.ps1 -Distro zm-ai-canvas-ci -Jobs 4` 共 14 项、失败 0 项，用时 518.6 秒。Web E2E 因无预演台改动跳过，Payment plugin 双架构构建由 CI 覆盖。
- 未验证：Windows 本机 SQLite 集成路径因默认 `CGO_ENABLED=0` 无法运行，开启 CGO 时缺少 `gcc`；`cut-release --dry-run`、影策远端 CI/Release 附件、镜像摘要和生产更新仍未验证。
- 生产动作：未执行后台更新、服务器配置、Docker 或 systemd 操作。下一步由管理员在后台检查更新并按升级前后清单验收。

## v1.9.0 正式 Release（2026-12-01 00:24）

- 标签代码提交：`v1.9.0` → `ba8ec6afdede9f5d3cf2876f2da82e77034e41f9`；发布后主线补充证据提交 `144673e09cd39c503c3115679ace8e93fa4f716b`。
- GitHub Actions：main Run `46417078021` 成功；标签 Run `46417128608` 第 3 次尝试成功，三个镜像构建、三个 manifest 发布及 Release 资产作业全部成功。首次尝试的 GHCR `denied` 已通过重跑解决。
- Release 附件：`docker-compose.deploy.yml` 5.71 KB，`sha256:fbe9892bc9388bc8daedb126605d142611215393ae70baf556138eca7a2ac19f`；Host Updater amd64 6.59 MB，`sha256:5d042e7dfa746fa1569dec06abdb2472662068187e717030788a0fe905b414d4`；Host Updater arm64 6.13 MB，`sha256:64bcf5a0f6261a67c4d25bd331bdfdcf071ff4b19467a9a32c7f640940d928be`；`SHA256SUMS` 212 Bytes，`sha256:ffbf4e550831d63679fe177cf3a9a8f53e89524cd4c22e817a61b6efc0b95b73`。
- 未验证：三张 GHCR 业务镜像的精确 digest。Windows 本机无 Docker CLI，匿名 GitHub API 查询受速率限制；Actions 页面已确认对应 manifest 发布任务成功。
- 生产动作：未执行后台更新、服务器配置、Docker/systemd 操作或数据库迁移。最近一次有记录的生产状态为 `v1.8.6` / Schema `105`（2026-11-18），本轮未重新核对线上；管理员可在后台手动检查更新，升级后需核对 Schema `119`、五服务健康、三镜像 digest 和任务访问。

## v1.9.0.1 正式 Release（2026-12-01）

- 发布范围：补发「智墨写作」后台开关、新窗口入口及游客侧栏功能状态同步。功能提交 `f04218b9266e61395694d27876503587a33e5286`，合并提交 `293d1274263f17e4bdd5a66570774a97989740a6`，发布提交及 tag `v1.9.0.1` 均为 `a1e2bf7145d2574cf9ee113ff3c71c8973995371`。`upstream/main` `a2ecc6a0` 已包含在 `origin/main`，本版无新增上游同步。
- Schema：保持 `119`，本版只扩展现有功能开放 JSON 设置，不新增数据库迁移。
- 验证：Linux 推送前检查在功能合并提交上 **13/13 通过**（516.9 秒；无预演台改动，E2E 按规则跳过）。发布元数据提交只改 `VERSION` 与 `CHANGELOG.md`，复核通过且无其他适用检查。GitHub main Run `46538954196` 与 tag Run `46538983446` 均整体成功，标签流水线含 Quality checks、镜像构建 / manifest 发布及 Release 资产作业。
- Release 附件：四个下载地址均返回 HTTP 200。`docker-compose.deploy.yml` 5,847 B，SHA256 `fbe9892bc9388bc8daedb126605d142611215393ae70baf556138eca7a2ac19f`；Host Updater amd64 6,906,040 B，SHA256 `9edf2f696ab419f5d4323849942fef5d9c27c16c7a140e4e3d90235c76b370d4`；Host Updater arm64 6,422,712 B，SHA256 `279850e83bb64d42291ea9c68251e7145c4d682b07060575b2c44bbaf1a9985c`；`SHA256SUMS` 212 B，SHA256 `ff4bc2278bc4d8b9c76f2893a9cdb0935beeda42519c97b0fde03b6326a0fee2`。两个 updater 的实际哈希与清单内容一致。附件副本及验证记录保存在 `.local/cache/release-v1.9.0.1/`。
- 未验证：三张 GHCR 镜像的精确 digest；匿名 Registry 读取被拒绝（403），没有读取或输出 Actions Secret。Actions 镜像构建和 manifest 发布作业整体成功。
- 生产动作：未执行后台更新、服务器配置、Docker/systemd 操作或数据库迁移。最近有记录的生产版本仍为 `v1.8.6` / Schema `105`，线上状态未重新核对。管理员可在后台手动「检查更新 → 开始更新」；升级后核对版本 `v1.9.0.1`、Schema `119`、五服务健康、三镜像 digest、任务与视频访问，以及「功能开放 → 插件与记录 → 智墨写作」开关和游客侧栏显示。

## v1.9.0.2 正式 Release（2026-12-02）

- 发布提交及 tag：`5ccd7271696ea850f59f4f8989ceebe49be2e0ab`；main 快进推送成功。修复创作批量图片结果恢复和图片预览重复点击问题。Schema 目标仍为 `119`，本次无数据库迁移。
- 验证：本地 Linux `scripts/verify-linux.ps1` **13 项通过、0 失败**（450.0 秒）；本地生产构建和专项前端测试通过。GitHub main Run `46790096055` 全绿；tag Run `46790101050` 全绿，含 Web E2E、后端分片、Agent 检查、三张业务镜像 manifest 与 Release 资产。
- Release：[`v1.9.0.2`](https://github.com/anlongvip/zm-ai-canvas/releases/tag/v1.9.0.2) 四附件齐全。验证副本在 `.local/cache/release-v1.9.0.2/`；`docker-compose.deploy.yml` SHA256 `fbe9892bc9388bc8daedb126605d142611215393ae70baf556138eca7a2ac19f`；Host Updater amd64 `8ea5a64a990f9432eb5fb486c259f8ae9df4379490052c594fd6bf59c29ef5b4`，arm64 `ef379d95908021cbbafef0e7db44a1aaf43e381a945a6356ce1dcb290368e0cd`，均与 `SHA256SUMS` 一致；`SHA256SUMS` 文件 SHA256 `a3c70482d3bec449b09872d8dfee9fa3666129524192e910064d476d071916a2`。
- 镜像 manifest：Web `sha256:06ddab270b404aa6daa3347727fe28b89720d1089a065e4700f27b1e9f5b0925`，Backend `sha256:900d19c4bb6a4e1d0dea162a83022a25a6f37ea59fb9b5f96144fb4b6a701a41`，yingce-agent `sha256:482a4b719c0a11abd302ef10f8c909d11d5f3126c62771407c477e7b149597cd`；发布日志显示三个版本 tag 均指向本次 tag 提交。
- 流水线偏差：tag Run 的三个 amd64 镜像步骤实际再次执行了 `docker buildx build`，而不是按流程跳过构建并复用 main 产物。最终 tag manifest 发布成功；该重复构建不影响本次发布可用性，但需在后续检查镜像复用条件。
- 未验证：生产后台升级、Schema 实际迁移、真实生成与历史资源访问均未执行。由管理员在后台手动更新后核对版本、Schema 119、五服务健康、三镜像 digest 及任务/视频访问。

## v1.9.0 最终验证记录（2026-11-30）

- 发布工作树：`E:\zm-ai-canvas-release-v1.9.0-final`，分支 `codex/release-v1.9.0-final`，提交 `7e76873ca3e72bf399ff9b37cd75c7e9974ef06e`，工作区干净且无未完成冲突。
- 业务口径：RunningHub 客户侧统一按次冻结、结算和退款恢复，`usage.taskCostTime`、`consumeCoins`、`consumeMoney` 不参与用户扣费、平台成本或利润计算；当前数据为测试数据，不新增历史运行时计费兼容逻辑。
- 验证：Linux `verify-linux.ps1` 14 项通过、0 失败、518.6 秒；定向 `TestRunningHubEntryIntegrationDrama` 通过。Web E2E 因无预演台改动跳过，Payment plugin 双架构构建待 CI。
- 已执行：`cut-release --dry-run`、推送 `origin/main`、推送 `v1.9.0` 标签；main Run `46417078021` Quality checks 和镜像流程成功。
- 未完成：标签 Run `46417128608` 在 main 验证完成前启动，三个镜像构建因 GHCR 返回 `denied` 失败，`Publish release assets` 被跳过。GitHub Release 四附件、镜像摘要和生产后台更新尚未完成；生产 Docker/systemd 和数据库迁移未执行。
- 下一步：在标签 Run 页面重跑失败任务，确认复用 main 镜像后上传四个 Release 附件，再记录附件哈希和 CI 结果。

### RunningHub 纯按次结算决定（2026-11-30）

- 用户确认当前数据均为测试数据，不保留历史 RunningHub 运行时计费兼容逻辑。
- 发布工作树中的新订单只接受正数 `fixed_request`。成功、已退款恢复和取消后确认上游成功均按订单快照调用通用固定价结算。`usage.taskCostTime`、`consumeCoins` 和 `consumeMoney` 不参与用户扣费、平台成本或利润计算，只保留上游审计信息。
- 已改动 RunningHub 结算入口、工作台/画布/短剧集成断言、专项测试和计费文档。根工作树用户修改保持原样。
- 已验证：删除旧运行时补扣人工核对测试，补齐固定价成功、退款恢复、取消对账和 usage 审计断言；`go test ./internal/provider/runninghub -count=1`、`go test ./internal/app -run '^TestRunningHubSystem' -count=1`、空跑编译、`gofmt` 和 `git diff --check` 通过。完整 RunningHub SQLite 集成测试在 Windows 因 `CGO_ENABLED=0` 的 `go-sqlite3` stub 阻断，需 Linux 验证环境复核。未验证：最终 Linux 全量验证、发布 dry-run、推送、标签、Release 和生产更新。

## v1.8.7.5 发版记录（2026-11-30）

- 基线与提交：从 `v1.8.7.4`（`d09c2f21`）继续；RunningHub 规格提交 `e944a2b4`，发版提交 `f2ac8bd5da7c0701f9af5fb6f21bd8b78f4068ea`。
  `origin/main` 与正式 tag `v1.8.7.5` 均指向发版提交。按用户此前决定，本版未合并尚未发布的 upstream 主线更新。
- 产品规格：只开放 480P / 720P / 1080P，分别提交 0.4 / 0.9 / 2.0 MP；旧 `0.5 MP` 价格兼容到 480P，`1.5 MP` 不进入前台目录。视频时长与 RunningHub 工作流未作调整。
- Schema：沿用 `v1.8.7.4` 的 Schema 110；本版无数据库迁移。
- 验证：Linux 隔离推送前检查 **13 项通过、0 失败**（约 449 秒；本地 `web:e2e` 因无 previs 改动跳过）。GitHub Actions tag run `46287572382` 的 Quality checks、三镜像 build / manifest publish 和 Publish release assets 均成功；提交检查页无失败或运行中项目。
- Release：正式版 `v1.8.7.5`，触发至资产上传约 10 分钟。四个正式附件均可 HTTP 访问：
  - `docker-compose.deploy.yml`，5.71 KB，`sha256:fbe9892bc9388bc8daedb126605d142611215393ae70baf556138eca7a2ac19f`
  - Host Updater amd64，6.59 MB，`sha256:8396693cdd9fee14e42816926956b9b832a764432bb5091b32cf620cc6e47983`
  - Host Updater arm64，6.13 MB，`sha256:efc5d3de5893da053606e6455d082714f7815695b4ea96484419e4a528a4927a`
  - `SHA256SUMS`，212 B，`sha256:cccc59f006d0540a16b0c5034c4d00ad3cdd6d106a8f289160ad9143b986e0d1`；清单内两个 updater 哈希与 Release 页面显示的文件哈希一致。
- **未验证**：GHCR 私有包的三个版本镜像精确 digest（匿名 Registry 请求返回 403）；GitHub Actions 的三个 manifest 发布任务成功。支付插件 ARM64 Docker smoke 仅配置为 PR 检查，本次 push 未执行该项。
- 生产操作：未在服务器执行更新；等待管理员在后台检查并手动更新，再记录运行版本、Schema、服务健康与镜像 digest。

## v1.8.6 发版记录（2026-11-17 17:25）

- 上游范围：`ac5e01ca..f33c39c0`（作者 v1.8.6），67 个提交、799 个文件，+58841/−4473；Schema **100 → 105**。
- 上游健康闸门：**未核对**——GitHub API 未认证限流（remaining 0，/commit 页与 /checks 均拿不到 check run），
  仅依据作者已发正式 tag。下次开工若额度恢复应补核。
- 合并：`0a468c3f`。5 处冲突：
  1. `backend/internal/hostupdate/manager.go`：保留我方 fail-fast 回退（先停服 → 校验备份 → 还原数据库与 `backend` 数据目录 → 再启动），合入上游回退启动新增的 `--pull never`。
  2. `backend/internal/hostupdate/manager_ops.go`：`selectLatestRelease` 过滤条件取并集（跳过 draft/prerelease，且要求 `v` 前缀 + `IsReleaseVersion`）。
  3. `backend/internal/repository/finance_billing.go`：我方「不确定单（按秒视频、已退过）不得再结算」防护置于上游图片按用量计费分支之前。
  4. `CHANGELOG.md`：合成我方格式段落（上游同步 + 二开核对 + 上游分项 + 升级说明）。
  5. `docs/content/docs/overview/features.mdx`：双方新增段落都保留。
- **二开补丁（本轮新发现的上游回归）**：上游 `584a05e9` 把 `getActiveUserScope()` 从「每次读 localStorage」改为内存快照，
  但生成任务订阅（`web/src/services/api/task-center.ts`）仍用它和订阅时捕获的 scope 比较，账号切换后恒等 →
  旧账号的查询/等待结果会继续落地并触发 `wallet:updated`，属于跨账号串数据。已改用
  `captureUserSession`/`assertCurrentUserSession` 校验会话快照（提交 `0d88e5be`），`web:test` 3586 项全过，未放宽任何断言。
- 迁移演练（WSL，PostgreSQL 16）：旧版 `v1.8.5` 空库 → 100；新版 100→105
  `{"current":105,"expected":105,"yingceCurrent":4,"yingceExpected":4,"ready":true}`；空库 0→105 同上。
- 验证：`scripts/verify-linux.ps1` **14/14 通过（401.6s）**。本轮修掉两个长期环境问题：
  1. 验证脚本改用 `mount --bind` 挂 `node_modules`（原来是软链，指向副本外真实路径，Vite `server.fs.allow` 拒绝
     `/@fs` 请求，previs E2E 报 `@fontsource-variable` 403；这是 v1.8.4.1 起的老问题，现已在脚本里根治）。
  2. 脚本清理历史副本前先 `umount` 挂载点，避免 `rm -rf` 失败。
- CI：main `0d88e5be` 通过（`Publish container images` 徽章 passing，72 次运行最新一次成功）；tag 轮成功、
  Release 四附件齐全（`docker-compose.deploy.yml` 5.71 KB `sha256:fbe9892b…c19f`、
  updater amd64 6.59 MB `sha256:8e223695…113f`、arm64 6.13 MB `sha256:1fc91dfa…004b`、
  `SHA256SUMS` 212 B `sha256:e3e6e3a2…46ec`）。
- **未验证**：tag 轮「镜像复用」step 明细（GitHub API 限流，仅从执行时长与徽章推断）。
  三镜像 digest 与生产抽查已在升级后核对，见下方「生产升级记录」。
- 升级前注意：v1.8.6 给 backend 与 yingce-agent 各加 `mem_limit 4g` / `cpus 2` / `pids_limit 256`，
  agent 改 `read_only: true` + tmpfs 512m，`MAX_CONCURRENT_SESSIONS` 30→8；用户 2026-11-17 确认服务器配置足够。
  另：工具合同 `cloud-agent-tools/v11` → v12，升级前需处理正在执行或待审批的旧运行。

## 生产升级记录：v1.8.3 → v1.8.6（2026-11-17 17:0x）

- 升级方式：后台「检查更新 → 开始更新」（用户执行），部署目录 `/opt/open-ai-canvas`，`CANVAS_IMAGE_TAG=1.8.6`。
- 版本与提交：`/api/health` 返回 `build.version=v1.8.6`、
  `build.commit=0d88e5be355ef814f99764676fbf782d2cfa3707`（与 tag `v1.8.6` 指向同一提交）、`buildTime=2026-11-17T17:03:13+08:00`。
- Schema：`migrate verify` → `{"current":105,"expected":105,"yingceCurrent":4,"yingceExpected":4,"ready":true}`；
  health 里 `schema.current=105`、`checks.database/runtime/schema` 全 true。
- 服务：postgres、redis、backend、web、yingce-agent 全部 `healthy`（升级 16 小时后复查，Up 16 hours）。
- 三镜像 digest（`docker image inspect` 核对，均为 `@sha256` 固定引用）：
  - backend `sha256:3815d7c8eb3f1f985698978b26cb919783401dff01a6990dd980161a271b396b`
  - web `sha256:94054f1b68ebe314ecdd79f291b6fe7357547d47087abcf4700f58658d64eb49`
  - yingce-agent `sha256:4edd4348c93971d99a734b40847c2cd0eab75211bbb0451c322561b697b9910e`
- 运行时：`status=ok`、`draining=false`、`activeWorkerTasks=0`，无残留旧合同（v11）运行；
  `docker compose logs backend | grep -iE "panic|fatal"` 无输出。
- 抽检：后台使用未发现错误（用户 2026-11-18 确认）。
- **未记录**：本版停服备份文件名与升级耗时（代理拿不到后台更新日志，用户亦未提供）；下次升级前可在
  `backup-*.zip` 目录核对。回滚仍为「恢复停服备份 + 切回 v1.8.3 镜像」，迁移单向。

## v1.8.5 发版记录（2026-11-12 08:34）

- 上游范围：`c8d274f4..ac5e01ca`（作者 v1.8.5），16 个提交、199 个文件，+24068/−2698；Schema **98 → 100**。
- 上游健康闸门：`ac5e01ca` 的 30 个 check run 全 success/skipped。
- 合并：`795edb01`。仅 2 处冲突：`CHANGELOG.md`（合成我方格式段落）、`scripts/verify-before-push.mjs`
  （上游新增 `backend:pi-runtime` 跑 `node --test`，我方保留「只对改动 `.go` 文件 gofmt」以避开 Windows CRLF 误报）。
- §10.6 核对结论：本轮上游**未改动** `finance|billing|refund|payment|hostupdate` 任何文件，二开计费三条规则路径不变；
  `cloud_agent_pi_model.go` 改为 Pi 1.5.2 自管压缩（删除 Go 侧二次裁剪，新增上下文超限识别与真实 Token 用量回传）；
  `service.go` 新增飞书日报 worker，未配置时直接返回；工具合同 `cloud-agent-tools/v11`、系统策略 v21。
- 迁移演练：旧版空库 → 98；新版 98→100 `{"current":100,"expected":100,"ready":true}`；空库 0→100 同样通过。
- 验证：Linux 全量 **13/13 通过**（109.6s，新增 `backend:pi-runtime`；`web:e2e` 跳过——本次无预演台改动）。
  **环境修复（下次会再遇到）**：首轮 `web:test` 2 项失败，根因验证副本共用的
  `/opt/canvas-ci/repo/web/node_modules` 是旧快照，缺上游新增依赖 `papaparse@5.7.0`。
  处理：把合并后的 `web/package.json`、`web/bun.lock` 覆盖到该目录并 `bun install` 补齐，重跑即全绿。
- CI：main `795edb01` run #69 **7m20s 全绿**（Quality checks 含支付插件双架构与三镜像 amd64 构建）；
  tag 轮 #70 **2m18s**，`Quality checks` 按设计 skipped，`Publish release assets` 成功。
- Release：`v1.8.5`（正式版），四附件齐全（`docker-compose.deploy.yml` 4.53 KB、
  `open-ai-canvas-host-updater-linux-amd64` 6.54 MB、`…-arm64` 6.13 MB、`SHA256SUMS` 212 B），
  附件 SHA256 已记录在 Release 页面。
- **未验证**：三镜像 digest（GHCR 需登录，本机无 `gh`/token）、tag 轮「镜像复用」step 明细（GitHub API 触发未认证限流，
  仅从 2m18s 时长与上一轮 138s 接近推断）、生产升级后的登录/画布/短剧/退款抽检。
- 其它：`git fetch upstream --tags` 本轮又导入作者 tag `v1.8.4`/`v1.8.5`（发版前已 `git tag -d` 清理）。

## v1.8.4.1 发版记录（2026-11-11 08:27）

- 上游范围：`ee6c0ee2..c8d274f4`（作者 v1.8.4 + v1.8.4.1），65 个提交、923 个文件，+61628/−20180；Schema **92 → 98**。
- 上游健康闸门：`c8d274f4` 的 30 个 check run 全 success/skipped（GitHub API 只读核对）。
- 合并：`f05c3436`。仅 2 处冲突 —— `cloud_agent_canvas_events_test.go`（注释措辞，取上游）、
  `model_capability.go`（上游把「型号建议」从保存路径移到默认配置构造 `model_capability_defaults.go`，
  已按上游语义处理，同时保留二开 RunningHub 档位校验）。
- §10.6 逐项核对：`docker-compose.deploy.yml` 仅新增 5 个 `CANVAS_OIDC_*`（默认空=关闭），不动镜像标签；
  `drama_orchestrator.go`（造型以本体为底图、本体失败落失败）、`provider.go`（`sourceResourceId` + 生成快照）、
  `cloud_agent_pi_coordinator.go`/`cloud_agent_runtime_media.go`（终态清理可续跑、取消先落库再中断）均为上游行为；
  计费三条二开规则在位：`finance.go:401` 不确定单（按秒视频、已退过）只走 `CloseRefundedRuntimeBillingReview`，
  `runninghub_runtime_billing.go` 仍按 `taskCostTime` 结算。
- 迁移演练：旧版 `migrate-schema` 空库 0→92，新版 92→98，均 `{"current":98,"expected":98,"ready":true}`；空库 0→98 同样通过。
- 验证：`scripts/verify-linux.ps1` 13 项，**最终 13/13 通过（210.9s）**。
  首轮 `web:e2e` 失败 7 条，全部是 `/@fs/.../node_modules/@fontsource-variable/jetbrains-mono/*.woff2` 403：
  验证副本把 `node_modules` 做成软链，Vite `server.fs.allow` 拒绝 root 外真实路径。字体引用早于本次合并
  （`c3e27587`，2026-09-06）。**环境问题，非业务回归**：把副本里的软链换成 `mount --bind` 后 E2E 76/76 通过。
  下次跑验证若复现，按同样方式处理，不要改业务代码或放宽断言。
- CI：main `b0c6f55b` 「Publish container images #66」7m18s 全绿（Quality checks 含支付插件双架构 + 三镜像 amd64 构建）；
  tag 轮 2m15s，`Reuse an existing commit image` 成功、`Build and push immutable commit image` **skipped**（镜像复用生效）。
- Release **#441089428**（`v1.8.4.1`，正式版非 prerelease），四附件齐全：
  `docker-compose.deploy.yml`、`open-ai-canvas-host-updater-linux-amd64`、
  `open-ai-canvas-host-updater-linux-arm64`、`SHA256SUMS`
  （amd64 `8b469dd2…98c7`、arm64 `48de764f…ab62`）。
- **未验证**：三镜像 digest（GHCR 包需登录，本机无 `gh`/token，只能升级后在服务器 `docker image inspect` 核对）；
  生产升级后的登录、画布写入、短剧流程与退款对账。
- 其它：本轮 `git fetch upstream --tags` 会把作者 tag `v1.8.4`/`v1.8.4.1` 拉进本地，它们指向作者提交，
  发版前必须 `git tag -d` 掉，否则 `cut-release.mjs` 的 `lastTag()` 会误取作者 tag；`origin` 上只有我方 tag。

## v1.8.1 发版记录（2026-11-06 10:06）

- 上游范围：`2fe3ca13..8611fc0e`，21 个提交、68 个文件，+2704/−165。
- 冲突只有 `CHANGELOG.md`；4 个计费文件（`finance.go`、`finance_billing.go`、`models_finance.go`、`drama_orchestrator.go`）自动合并。
- 迁移演练：87 → 89 通过，`migrate-schema verify` 返回 `ready=true`。
- 全量验证：第一次 `backend:test-rest` 失败（`TestCanvasAgentActivityIndexed/postgres/pi-history-indexes`
  报缺索引），单独跑该测试与整包均通过，重跑全量 12/12 通过 —— **判定为既有测试不稳定，与 1.8.1 无关**。
- CI：main 5m23s 通过；tag 轮成功（镜像复用生效）；Release `v1.8.1` 正式发布、4 附件齐全。
- 上游 1.8.1 要点：参考视频计费（默认关闭）、声明式插件晚到结果、合成失败原因、短剧参考图。
- **待用户操作**：后台升级到 `v1.8.1`，确认 Schema 89。

## 生产升级记录：v1.7.3.14 → v1.8.0（2026-11-06 00:21）

- 迁移：Schema **82 → 87**，升级器状态 `succeeded`，未触发回滚。
- 备份：`backup-20261105-162148`，431.76 MB，来源 `v1.7.3.14`。
- **保留策略首次生效**：升级日志出现「已清理旧备份：backup-20261104-113440.zip」。
  说明 v1.7.3.14 装的更新器已含 `retention.go`，无需再等一轮。
- 迁移确认：`select max(version) from schema_migrations` 返回 **87**；
  `docker compose run --rm migrate verify` 返回 `{"current":87,"expected":87,"ready":true}`。
- 启动日志无 panic / 5xx；v1.8.0 新增的灵感大厅同步已运行（`inspiration feed synced created=311`）。

## v1.8.0 合并记录（2026-11-06 00:00）

- 上游范围：`878b515b..2fe3ca13`，33 个提交、458 个文件；Schema **82 → 87**。
- 6 个冲突：`VERSION`、`CHANGELOG.md`、`agent-runtime.mjs`、`cloud_agent_pi_coordinator.go`、`cloud_agent_pi_model.go`、`drama.ts`。
- **真实回归**：上游新增的「步骤预算耗尽」拦截插在「认领孤儿任务」之前，会让中断恢复直接失败；
  由二开测试 `TestCloudAgentModelStepAdoptsOrphanedTask` 抓到，删除重复拦截后修复（`6da13ea2`）。
- 迁移演练：空库 0→87 通过；增量 82→87 通过（`migrate-schema verify` 返回 `ready=true`）。
- 前端新增依赖 `react-i18next` / `i18next`，需 `bun install`。
- Release 侧：`gh release create` 转正式时 GitHub 返回 500（瞬时故障），改为 API 重建 Release 并上传四个附件；
  附件哈希与本地构建一致。

## 下次升级要盯

v1.8.0 装好后保留策略才开始生效。再下一次升级应看到：
- 更新日志出现「已清理旧备份：…」；
- `df -h` 不再每版掉约 1.4GB。

若没有，检查 `CANVAS_UPDATER_BACKUP_RETENTION` 与备份目录权限。

## 已知坑（都踩过，别再踩）

| 现象 | 原因 | 处理 |
| --- | --- | --- |
| 验证报 `UNIQUE constraint failed: user_oss_settings.id` | 测试第 66 行**故意**制造重复插入 | 噪音，不是失败 |
| `backend:test-rest` 偶发失败（索引断言） | 多包并发共用同一 Postgres 测试库 | 已加 `-p 1`；若 CI 红了先重跑确认 |
| PowerShell 跑 `*.ps1` 报 ParserError | 脚本是无 BOM 的 UTF-8，PS 5.1 按 ANSI 读 | 存成带 BOM 的 UTF-8（`scripts/verify-linux.ps1` 已是 BOM） |
| `pack.py` 报 `Unexpected UTF-8 BOM` | 同上，反向问题 | JSON 写无 BOM 的 UTF-8 |
| 插件渠道图标显示灰底 PAY | 清单 icon 写的是包内路径，宿主只认 `brand:*` | manifest 用品牌键 |
| `verify-linux.ps1` 大批用例失败（app/rest/canvas/database） | WSL 里 PostgreSQL 与 Redis 没起，WSL 无 systemd | `wsl -d zm-ai-canvas-ci -- bash -lc "service postgresql start; service redis-server start"`，再跑验证 |
| 本机 `gofmt -l` 报全仓库文件未格式化 | Windows 检出 `core.autocrlf=true`，文件是 CRLF | 本地不看 gofmt 结论，以 WSL/Linux 验证为准 |
| `git fetch upstream` 报 `schannel SEC_E_NO_CREDENTIALS` | 本机 Git 走 schannel 取不到 TLS 凭证 | `git config --local http.sslBackend openssl` |
| 后台点「开始更新」在备份步骤失败 | 服务器 Compose `v2.28.1` 不支持 `compose run --pull never`（`manager_ops.go` 备份/恢复依赖它） | 升级 Compose CLI 插件到 `v2.40.3`，Docker Engine 不用换 |

## 待办（都不紧急）

1. **3000 端口暂不关闭**（用户 2026-11-07 决定，先开着方便调试）。风险已知：走 IP:3000 是 HTTP 明文，
   且绕过 HTTPS。等有真实用户必须关：云安全组删除 3000 入站，并把 `.env` 的 `CANVAS_HTTP_PORT`
   改为 `127.0.0.1:3000` 后 `--force-recreate web`（宝塔反代本来就走本机，不受影响）。
   注意：只删宝塔防火墙规则无效，Docker 发布端口会绕过主机防火墙。
2. 注册验证开关待定：未配 SMTP 时应在后台关闭「注册需要邮箱验证」，否则新用户注册收不到验证码。
3. 对象存储已配置并测试连接通过（阿里云），待确认保存与真实上传；通过后按
   `docs/plans/pricing-and-storage-tiers.md` 上架积分与存储扩容商品（在此之前不得售卖存储容量）。
4. **短剧「作品圣经」被 Gemini 内容策略拦截**（2026-11-10 诊断包确认，`PROHIBITED_CONTENT`，
   `gemini-3.8-flash-high` 返回 400）：建议把该步骤换成国内模型（通义/DeepSeek/豆包）。
   界面显示「没有返回可解析的 JSON」是**误导性报错**，真实原因是上游拒绝，见下面第 5 条。
5. 待开发（已与用户讨论，未动手）：
   - **上游错误透传**：内容策略拦截、额度不足等上游拒绝，应把真实原因透传到界面，而不是落在
     「没有返回可解析的 JSON」。改动小，价值高。
   - **RunningHub 工作流一键导入**：粘 workflow ID → 拉 JSON（`getJsonApiFormat`）→ 自动识别节点角色
     → 人工确认 → 试跑校验 → 上架。官方无「列出工作流」接口，只能按 ID 导入。
   - **节点级参数化**：文戏/武戏这类开关若是 API JSON 里的字段值（A 类）可参数化；纯前端开关（C 类）不行。
     若要差异化定价，需把参数组合绑到价格档。
6. 若要真正的"挂机"：GitHub Actions 定时做上游预检与开 PR，而不是让代理点鼠标。

已完成：
- 生产 `v1.8.2` 升级后登录与画布加载已验证（2026-11-07 用户截图确认）；画布写入路径尚未单独复验。
- 插件 1.0.5 已上传并在钱包页确认——品牌图标正常，文案为「使用支付宝支付 / 使用微信支付」。
- ~~免验证码注册无需二开~~ **此条曾误记**：上游 v1.8.0/v1.8.1 并未实现 `PasswordRegistration`，
  免验证码注册一直是本地二开。上游 v1.8.2 才以 `EmailRequired` / `EmailVerificationRequired`
  两个开关正式实现等价能力（可关闭注册验证码、可要求必填邮箱），并重构了注册表单。
  本次同步 v1.8.2 时已删除本地二开，改为完全使用上游实现。
- **分支收敛完毕**：仓库只剩 `main`。`codex/runninghub-video-phase1` 的目录特判已在 main，
  `codex/runninghub-phase1-complete` 的只读审计 SQL 已收编为 `scripts/audit-runninghub-billing.sql`，
  其余过期文档未保留。

## 变更记录

- 2026-11-18 17:10 生产升级核对完成：`v1.8.6` / 提交 `0d88e5be` / Schema 105（官方素材 4/4）/ 五服务 healthy /
  无 panic / 三镜像 digest 已记录；后台抽检未发现问题。当前状态表已改为 v1.8.6。
- 2026-11-17 17:25 `v1.8.6` 发布完成（main `0d88e5be`，tag `v1.8.6`）：合并上游 `ac5e01ca..f33c39c0`（67 提交/799 文件，Schema 100→105），
  5 处冲突按二开不变量解决；新增修复上游账号作用域改为内存快照后订阅路径的串数据问题；
  Linux 验证 14/14（401.6s，验证脚本改用 bind mount 后 previs E2E 首次全绿）；Release 四附件齐全。
  生产仍是 `v1.8.3`/Schema 92，待后台升级到 `v1.8.6`。
- 2026-11-05 23:29 插件 1.0.5 上线验证通过（钱包页图标与文案生效，插件页版本 1.0.5）。
- 2026-11-06 00:21 生产升级 v1.8.0 成功，Schema 87 确认；保留策略首次清理旧备份。
- 2026-11-06 00:45 清理分支：删除已合并的 8 个临时/同步分支，仅保留 main 与两支早期 runninghub 分支。
- 2026-11-06 01:00 仓库只剩 `main`；`scripts/verify-linux.ps1` 增加旧验证副本清理（只保留最近一份历史副本）。
- 2026-11-07 08:00 合并上游 v1.8.2（`8611fc0e..cd2512eb`，18 提交/219 文件，Schema 89→91）。
  处理 7 处冲突：认证类全部采用上游版本并删除本地免验证码注册二开；渠道投影保留二开并叠加上游媒体传输装饰。
  首次验证 5 项失败原因为 WSL 数据库服务未启动，启动 PostgreSQL/Redis 后 12 项全过（232 秒）。
- 2026-11-07 08:13 `v1.8.2` 发布完成：main CI 6m19s 全绿（三镜像已构建），tag 轮 2m35s、质量检查复用 main 结果跳过、
  Release 四附件齐全（compose、updater amd64/arm64、SHA256SUMS）。生产仍是 `v1.8.1`/Schema 89，待后台升级到 Schema 91。
- 2026-11-07 08:24 生产升级 `v1.8.1 → v1.8.2` 成功。升级前把服务器 Compose 从 v2.28.1 升到 **v2.40.3**
  （备份步骤依赖 `compose run --pull never`，低于 2.30 会失败）。备份 `backup-20261107-002414`，411.63 MB，
  来源 v1.8.1。升级后 Schema **91**，五服务 healthy，backend 日志无 panic/error。
  三镜像 digest：backend `sha256:18ab27e4737719f5b32077e8c06cc47d3a917f5c418a5d626cbe0f89988a99d4`、
  web `sha256:3946ac8c328b0ee453c245add696d18692e62db3c0b5739ecf103fbc89eb6dd8`、
  yingce-agent `sha256:7114dd88483897094ed5c4b0e4cf1b037f9817949aca35db92a1b9d65aa70064`。
  未验证：登录与画布实操抽查（待用户确认）。
- 2026-11-08 17:00 合并上游 v1.8.3（`cd2512eb..ee6c0ee2`，15 提交/103 文件，Schema 91→92）。
  仅 2 处冲突：`finance_billing.go`（计费，逐行核对）与 `agent-question-lifecycle.test.tsx`（上游重写测试，取上游并删除已无引用的 harness 夹具）。
  计费侧二开的「实际运行时间结算 / 不确定单防重复退款 / 恢复无债上限」三条规则完整保留，通用退款改走上游 `refundBillingOrder`。
  **行为变化**：自动退款队列改内连接 tasks，无任务行的孤儿订单不再自动退款（上游防误退电商独立域的语义），我方自测已同步更新。
- 2026-11-08 17:12 **二开测试抓到真实回归**：上游把退款主体抽成 `refundBillingOrder` 后，手动退款入口
  `RefundBillingOrder` 只剩加锁 + 调用，丢掉了「不确定单（按秒视频、已退过一次）不得再退」的防护。
  首次验证暴露为 `TestRestoreRefundedVideoRuntimeInsufficientCreditsRequiresReview` 把状态从 uncertain 改成 refunded，
  即会动用其他订单的冻结积分重复退款。已在手动退款入口补回该防护，验证 12 项全过。
  教训：计费重构类上游改动，冲突解决后必须看**测试是否仍在断言原有业务不变量**，不能只看编译通过。
- 2026-11-08 17:45 v1.8.3 合并期间另外两处回归与处置：
  1. `web/test/agent-question-lifecycle.test.tsx` 上游改成同进程注入 DOM，会污染同批 SSR 测试
     （`agent-chat-node-links.test.tsx` 报 `window is not defined`，CI 复现、本地复现不稳定）。
     处置：恢复二开的「子进程隔离」版本并还原 harness 夹具；**代价是失去上游该文件新增的部分断言**，
     后续如需找回，应把新用例移植进 harness 而不是退回同进程注入。
  2. 用 PowerShell `>` 还原文件写出了 UTF-16，导致 eslint/prettier 判定为二进制。
     教训：还原仓库文件一律用 `git checkout <commit> -- <path>`，不要用 shell 重定向。
- 2026-11-08 18:04 `v1.8.3` 发布完成：main CI 通过（run #63），tag 轮发布 Release #438162647，
  四附件齐全。用户随后在后台升级到 `v1.8.3`，Schema **92** 确认（诊断包 `context/runtime.json`
  记录 `appVersion: v1.8.3`、`buildCommit: 94023796`）。

## 环境说明（不要误删）

- `.local/wsl/zm-ai-canvas-ci`（约 21 GB）是 Linux 验证环境的虚拟磁盘，`scripts/verify-linux.ps1` 依赖它。
  用户在用它，**不要为了省空间删除**；如需瘦身，先清 `/opt/canvas-ci/verify/*` 与 apt 缓存。
- `.local/` 整体被 git 忽略，里面是缓存、日志与验证产物；清理时只删 `cache/` 下的可重建内容。

## 约定

- 代理执行同步、验证、发版；生产动作（后台点更新、回滚）由用户确认。
- 汇报格式：做了什么 → 结果 → 下一步等什么确认，三行以内。
- 发版只用 `scripts/cut-release.mjs`，不手写 VERSION/CHANGELOG。
