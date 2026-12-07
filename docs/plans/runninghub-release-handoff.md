# RunningHub 发版交接文档

> 这份文档是 RunningHub 二开和发版工作的当前交接入口，供新的对话、协作者和发布前复核使用。先读本文件，再读 [上游同步流程](../upstream-sync.md)、[RunningHub 第一阶段](runninghub-video-phase1.md) 和仓库根目录的 `AGENTS.md`。代码、Git 状态、测试输出和线上状态优先于本文件；每次有变化都要在本文「变更日志」追加一条记录。

## 当前快照

更新时间：2026-12-07

| 项目 | 当前值 | 说明 |
| --- | --- | --- |
| 二开基线 | `origin/main` 已包含正式发布 `v1.9.0.6` | 当前发布 tag 指向 `eff69ceb`；本版修复 PostgreSQL 用户分组统计 |
| 上游主线 | `upstream/main` = `ff1211f7` | 相对旧上游 SHA `f16676c3` 前进 54 个提交，上游 Actions 检查成功 |
| 分辨率收敛提交 | `e944a2b4` | 客户公开规格为 480P / 720P / 1080P，分别对应 0.4 / 0.9 / 2.0 MP |
| 算力档位提交 | `1c378175`（发布分支 `1b98a6e7`） | 规格行绑定 RunningHub Standard / Plus / Ultra |
| 当前发布状态 | `v1.9.0.6` 已正式发布 | Release 附件和 GHCR 版本镜像均已核对 |
| 生产状态 | 本轮未操作、未重新核对 | 最近记录为 `v1.8.6` / Schema `105`（2026-11-18）；由管理员在后台手动检查更新 |

### 不能直接当作发布基线的状态

此前的独立发布工作树曾把 `1c378175` 与旧上游合并并留下未完成冲突。该工作树没有作为发布基线使用。当前发布工作树已从 `origin/main` 重新创建，并合入上游正式 `v1.9.0`。

旧工作树涉及的冲突文件为：

- `backend/internal/app/finance.go`
- `backend/internal/hostupdate/manager.go`
- `backend/internal/hostupdate/manager_ops.go`
- `backend/internal/hostupdate/manager_rollback_test.go`
- `backend/internal/repository/finance_billing.go`

当前工作树的合并提交为 `088c03c3`，RunningHub 算力档位已由 `1b98a6e7` 带入。所有未合并文件和冲突标记已清理，生产仍未更新。

## 已完成的业务改动

1. RunningHub 生成成功后登记到素材库，保留任务、资源和画布引用关系。对应提交：`73a110fb`。
2. 客户侧视频按次冻结和结算售价；RunningHub 上游运行时间和钱包用量不参与影策扣费或平台成本计算，结果中的 `usage` 仅保留作审计。失败、取消和状态不明继续走退款或人工核对。基础按次能力对应提交：`bf365c84`。
3. 1080P 提交使用 `2.0MP`，预览尺寸与公开规格一致。对应提交：`f7a8d750`。
4. 客户公开规格收敛为 480P、720P、1080P，兼容旧价格配置。对应提交：`e944a2b4`。
5. 管理员可以在每条 RunningHub 视频规格中选择内部上游算力：
   - `Standard`：24G，提交值 `default`
   - `Plus`：48G，提交值 `plus`
   - `Ultra`：84G，提交值 `ultra`
   - 跟随模型默认：不覆盖模型默认值
6. 客户仍只选择分辨率，内部算力不参与客户价格档匹配；命中规格后算力写入任务快照并随提交发送。对应提交：`1c378175`。
7. 已补充价格档重复校验、公开目录字段隔离、前后端专项测试和配置文档。

## 必须保持的业务不变量

- 客户界面不显示或提交内部 `executionTier`；管理员配置才可看到上游算力。
- 480P、720P、1080P 的公开规格和 `0.4 / 0.9 / 2.0 MP` 映射不能被上游合并覆盖。
- H3 工作流视频时长为 1–15 秒；不要恢复 20 秒默认值。
- 客户售价按次冻结，不能因为上游运行时间变化而向客户补扣；RunningHub 不读取或计算上游运行成本。
- RunningHub 实际请求必须使用服务端配置的 Key；Key 不进入前端 URL、插件包、工作流 JSON、日志或文档。
- 上游提交后不能通过前端取消假装未产生成本；状态不明要保留冻结并等待原任务核对，不能自动重提交。
- 生成成功的视频必须进入资源库，并保留任务、资源、画布或作品引用关系。
- 计费、退款、任务恢复、Agent drain、支付和 Host Updater 的上游改动必须逐行核对，不能只看 Git 是否无冲突。

## 上游发布后的执行顺序

1. `git fetch upstream --tags`，记录旧、新 `upstream/main` SHA 和正式标签。
2. 从 `origin/main` 创建新的干净同步工作树；不要复用上文列出的冲突工作树。
3. 合并上游 `v1.9.0` 对应主线，逐文件保留 RunningHub 准入、算力档位、固定价结算、取消退款、任务恢复、素材入库和 Host Updater 约束。
4. 将 `1c378175` 合入新基线；如果上游已经实现同一能力，先逐项核对行为和测试，再删除重复二开。
5. 更新本文「当前快照」和「变更日志」，同时更新 `docs/upstream-sync.md` 与 `docs/plans/ops-log.md` 中的同步记录。
6. 运行相关专项测试，再在干净工作树运行：

   ```bash
   bun scripts/verify-before-push.mjs --jobs 4
   ```

7. 推送 `origin/main`，确认同一 SHA 的 CI 全绿。
8. 在干净的 `main` 上先运行 `bun scripts/cut-release.mjs --dry-run`，核对版本和变更条目，再按用户确认执行正式发版。Release 必须复用已通过 CI 的 main 镜像，并核对三张业务镜像 digest、更新器二进制、`SHA256SUMS` 和 `docker-compose.deploy.yml`。
9. 发布后只通知管理员在后台检查更新；生产升级、回滚和服务器配置由用户执行。完成后把版本、SHA、Schema、digest、耗时和未覆盖项写入 `docs/plans/ops-log.md`，并在本文追加结果。

## 新对话启动清单

新对话开始时按以下顺序读取并报告，不要凭历史记忆判断：

1. 本文件；
2. `AGENTS.md`；
3. `docs/upstream-sync.md`；
4. `docs/plans/runninghub-video-phase1.md`；
5. `docs/plans/ops-log.md`；
6. 执行 `git status --short --branch`、`git worktree list`、`git log --oneline --decorate -8`、`git rev-parse origin/main`、`git rev-parse upstream/main`。

报告应明确区分：源码修改、提交、合并状态、验证结果、Release 是否存在、生产是否已经应用。未验证的内容写「未验证」，不能用旧版本证据代替新版本证据。

## 每次变更记录规则

下列任一变化都必须追加到本文「变更日志」：代码、数据库/协议、价格或算力配置、插件包、测试结果、上游同步、版本号、Release、生产升级、回滚、未覆盖项或用户决策。记录应包含：

- 日期和操作者；
- 变更原因与影响范围；
- 提交、分支或远端 SHA；
- 修改的文件或配置边界；
- 已执行、未执行、失败或受阻的验证；
- 当前状态、风险和下一步；
- 生产动作由谁执行及其结果（没有执行就明确写未执行）。

不要把 API Key、Cookie、密码、数据库内容、签名地址或其他敏感值写入交接记录。

## 变更日志

### 2026-12-07 · v1.9.0.6 用户分组统计修复与正式 Release

- 原因与影响：修复 PostgreSQL 用户分组列表的成员数聚合错误。先计算有效分组，再按子查询结果统计，消除重复绑定参数引起的表达式不匹配。
- 提交与发布：修复提交 `7f672ad3`；发布提交及 tag `v1.9.0.6` 为 `eff69ceb2562f370b45158c6beebb22b793ce8f1`，已推送 `origin/main`。本版无新增上游同步，Schema 保持 `121`。
- 验证：最终提交的 Linux 推送前验证 **9 项通过、0 项失败**（485.8 秒）；因无前端改动跳过 Web 检查。Payment plugin 双架构 Docker 构建由 CI 覆盖。main Run `47770508757` 与 tag Run `47770549398` 均成功。
- Release：GitHub Release 已发布，三张 GHCR 镜像和四项附件均已核对，摘要见 [运营日志](ops-log.md)。
- 生产与下一步：未执行后台更新、服务器操作或数据库迁移，生产状态本轮未重新核对。管理员在后台手动检查更新后，抽查用户分组列表的计数结果。

### 2026-12-07 · v1.9.0.4 正式 Release

- 上游范围：旧 SHA `f16676c300416aa296594f0f5bc4e6d41f85a171` 至新 SHA `ff1211f762c9922e5b7ea89e7da69243be1e4c11`，共 54 个提交。上游 Actions workflow runs `47709587402`、`47709776674` 均成功。
- 合并：基于 `origin/main=ea7a3008`，合并提交 `851d2251967473983aee24638b87eb50e0a220ea` 已推送 `origin/main`。11 处冲突已解决，包含功能开关、价格目录、短剧入口、首页恢复与 Agent 行为合同。
- 二开核对：RunningHub 固定价、按次订单恢复与档位校验，Agent drain，Host Updater 回滚/备份保留，影策镜像来源和 main 镜像复用实现仍与 `origin/main` 一致。
- Schema：上游主 Schema `119 → 121`，独立 yingce 迁移从 4 项增至 5 项。新迁移涉及短剧批产、发现画布和会员卡。
- 发布：`v1.9.0.4` 发布提交与 tag 均为 `1bf4da2f8985afbbb71528a8fe3cb362ba1ba7de`。main Run `47725830057`、tag Run `47725834782` 成功，Release 已发布，tag 轮复用 main 镜像。
- 验证：`scripts/verify-linux.ps1` **14 项通过、0 失败**（455.6 秒，并行 4），含 Web E2E、前端、后端、Agent 和格式检查。CI 支付插件双架构 Docker 步骤按配置跳过，归档检查成功。主 Schema `119 → 121`，独立 yingce 迁移 4 → 5。
- Release 附件和三镜像 digest 已核对，明细见 `docs/plans/ops-log.md` 和 `.local/cache/release-v1.9.0.4/`。
- 生产：未执行后台更新、服务器操作或数据库迁移。最近记录为 `v1.8.6` / Schema `105`，本轮未重新核对；管理员需在后台手动检查更新并按升级清单验收。

### 2026-11-30 · RunningHub 改为纯按次结算

- 用户决定当前数据均为测试数据，不保留历史 RunningHub 运行时计费兼容逻辑。
- 新订单只接受正数 `fixed_request`，成功、已确认取消前完成和已退款恢复均调用通用按次结算；`usage.taskCostTime`、`consumeCoins`、`consumeMoney` 只保存在上游结果和请求日志中，不参与用户扣费、平台成本或利润计算。
- 发布工作树：`E:\zm-ai-canvas-release-v1.9.0-final`，分支 `codex/release-v1.9.0-final`。修改集中在 RunningHub 结算、集成测试和文档，根工作树的用户修改未触碰。
- 已验证：新订单按次预留、成功结算、退款恢复和重复调用幂等路径已改为固定价断言；`go test ./internal/provider/runninghub -count=1`、`go test ./internal/app -run '^TestRunningHubSystem' -count=1` 和空跑编译通过；完整 RunningHub SQLite 集成测试已尝试，但被 Windows `CGO_ENABLED=0` 的 `go-sqlite3` stub 阻断；旧运行时补扣人工核对测试已删除，避免继续固化历史口径。未验证：最终 Linux 全量验证、干净工作树提交后的 Release dry-run、推送和生产部署。
- 下一步：完成后端专项和 Linux 验证，清理未提交改动，运行 `cut-release.mjs --dry-run`，等待用户确认后再推送、打标签和创建 Release。

### 2026-11-30 · v1.9.0 最终验证完成

- 原因：修正 RunningHub 短剧入口测试对上游提示词格式的旧断言，保持“参考图已绑定”的行为验证。
- 提交：`7e76873ca3e72bf399ff9b37cd75c7e9974ef06e`，发布工作树 `E:\zm-ai-canvas-release-v1.9.0-final` 保持干净；根工作树用户修改未触碰。
- 已验证：`TestRunningHubEntryIntegrationDrama` 在 Linux 通过；`scripts/verify-linux.ps1 -Distro zm-ai-canvas-ci -Jobs 4` 共 14 项、失败 0 项，用时 518.6 秒；Web E2E 因本次无预演台改动跳过，Payment plugin 双架构构建由 CI 覆盖。
- 当前状态：没有未完成合并冲突；上游 `v1.9.0` 已正式发布；影策 `origin/main`、影策标签、GitHub Release 和生产部署尚未执行。
- 下一步：运行 `bun scripts/cut-release.mjs --dry-run --version v1.9.0 --branch codex/release-v1.9.0-final`，核对条目后推送主线、打正式标签并等待 CI/Release 结果。

### 2026-11-30 · v1.9.0 已推送，标签流水线待重跑

- 已执行：`origin/main` 与 `v1.9.0` 均指向 `ba8ec6afdede9f5d3cf2876f2da82e77034e41f9`；main Run `46417078021` 页面显示成功，标签 Run `46417128608` 已结束。
- 失败原因：标签 Run 在 main 验证完成前启动，未复用 main 镜像；三个镜像构建的 GHCR 请求返回 `denied`，因此 `Publish release assets` 被跳过。没有代码测试失败，也没有改写标签。
- 未完成：GitHub Release、Host Updater amd64/arm64、`SHA256SUMS` 和 `docker-compose.deploy.yml` 尚未生成或上传；生产未部署。
- 下一步：在标签 Run 页面点击一次 “Re-run failed jobs”。重跑应在 main 已成功后复用同一 SHA 镜像，再检查四个附件和正式 Release。

### 2026-12-01 · v1.9.0 正式 Release 完成

- 标签代码提交：`v1.9.0` 指向 `ba8ec6afdede9f5d3cf2876f2da82e77034e41f9`；发布后主线当前为 `144673e09cd39c503c3115679ace8e93fa4f716b`，只包含本次发布证据文档。
- 远端验证：main Run `46417078021` 成功；标签 Run `46417128608` 第 3 次尝试成功，三个镜像构建、三个 manifest 发布和 `Publish release assets` 均成功。此前 GHCR `denied` 失败通过重跑解决，标签未重写。
- GitHub Release：`v1.9.0` 于 2026-12-01 00:24（GMT+8）正式发布，四项附件齐全：
  - `docker-compose.deploy.yml`，5.71 KB，`sha256:fbe9892bc9388bc8daedb126605d142611215393ae70baf556138eca7a2ac19f`
  - `open-ai-canvas-host-updater-linux-amd64`，6.59 MB，`sha256:5d042e7dfa746fa1569dec06abdb2472662068187e717030788a0fe905b414d4`
  - `open-ai-canvas-host-updater-linux-arm64`，6.13 MB，`sha256:64bcf5a0f6261a67c4d25bd331bdfdcf071ff4b19467a9a32c7f640940d928be`
  - `SHA256SUMS`，212 Bytes，`sha256:ffbf4e550831d63679fe177cf3a9a8f53e89524cd4c22e817a61b6efc0b95b73`
- 未验证：三张 GHCR 业务镜像的精确 digest。当前 Windows 环境没有 Docker CLI，匿名 Registry/API 查询分别受工具缺失和 GitHub API 速率限制影响；Actions 页面已显示三个 manifest 发布任务成功。
- 生产状态：未执行后台更新、服务器配置、Docker/systemd 操作或数据库迁移。下一步由管理员在后台检查更新，升级前核对磁盘、备份、活动任务和当前三镜像 digest，升级后核对 Schema `110 → 119`、五服务健康和任务访问。

### 2026-11-30 · 上游 v1.9.0 合并与发布准备

- 原因：上游已正式发布 `v1.9.0`，按 1:1 同步策略创建新的发布工作树并合入作者主线。
- 上游证据：`upstream/main=a2ecc6a083431886a9b78b5d78dce047fd7c6cc2`，远端 `upstream` 存在 `refs/tags/v1.9.0`；共同基线为 `7da665512f30efeb46fa6f9703aa6472dedadcf1`。
- 合并状态：发布工作树 `E:\zm-ai-canvas-release-v1.9.0-final`、分支 `codex/release-v1.9.0-final`；合并提交 `088c03c3`，RunningHub 算力档位提交为 `1b98a6e7`（源提交 `1c378175`）。`finance.go`、`hostupdate`、计费仓储、模型能力和短剧协议等双方共同修改文件已逐项处理，当前没有未完成冲突。
- 适配修复：跟随上游将参考媒体限制字段改为 `MaxTotalVideoDuration` / `MaxTotalAudioDuration` 及对应前端字段；更新短剧尾帧测试回调；Host Updater 正式版本筛选抽成共用函数并跳过 prerelease；Windows 回退测试使用 `.cmd` Docker shim。
- Schema：上游迁移目标从 `110` 升至 `119`。生产尚未执行迁移。
- 已验证：`go test ./internal/hostupdate/...` 通过；`go test ./internal/app -run 'TestModelCapability' -count=1` 通过；前端专项测试 171 项、typecheck、生产构建和 lint 已通过；迁移版本匹配已通过。
- 未验证：Windows 本机 SQLite 集成路径因默认 `CGO_ENABLED=0` 被 `go-sqlite3` stub 拒绝，显式开启 CGO 又缺少 `gcc`；RunningHub 工作台/画布/短剧完整 SQLite 集成、账单恢复并发和 Repository SQLite 恢复需在 Linux 验证环境复核。`scripts/verify-linux.ps1` 的最终提交检查尚未完成。
- 状态与下一步：尚未推送 `origin/main`，尚未创建影策 `v1.9.0` 标签或 GitHub Release，未部署生产。完成 Linux 验证并提交记录后运行 `bun scripts/cut-release.mjs --dry-run`，正式推送和打标签按用户确认执行。

### 2026-11-30 · 建立交接入口

- 原因：为新对话提供 RunningHub 二开、上游同步和发版的单一读取入口。
- 当前代码证据：`origin/main=595f525b`，算力档位提交 `1c378175`，分辨率提交 `e944a2b4`。
- 上游证据：当时记录的 `upstream/main=732b7c37`，远端尚未出现 `v1.9.0` 标签。
- 验证：算力档位专项前端测试、类型检查、Lint 和构建此前已通过；基于 `v1.9.0` 的合并验证尚未执行。
- 状态：等待上游正式发布；没有推送本轮未完成的合并，也没有修改生产环境。

### 历史功能提交索引

| 提交 | 功能 |
| --- | --- |
| `73a110fb` | 商品视频生成成功后登记素材库 |
| `bf365c84` | 按次售价冻结，按实际运行时间核算平台成本 |
| `f7a8d750` | 1080P 使用 2.0 MP 提交 |
| `e944a2b4` | 收敛 480P / 720P / 1080P 并兼容旧价格 |
| `1c378175` | 规格绑定 RunningHub Standard / Plus / Ultra 算力 |
