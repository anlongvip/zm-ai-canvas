# 官方更新同步流程

本仓库使用两个远程：

- `origin`：`anlongvip/zm-ai-canvas`，保存二开代码、集成分支和发布版本。
- `upstream`：`ddcat-ai/open-ai-canvas`，只用于读取作者更新。

`origin/main` 保存已经合入的二开功能。每次从它创建集成分支，再合并作者提交；不要用作者分支覆盖自己的 `main`，也不要直接部署作者镜像替换二开镜像。

## 同步步骤

先确认工作区干净并记录当前发布版本、源提交和目标上游提交：

```bash
git status --short
git fetch --multiple origin upstream
git log -1 --oneline origin/main
git log -1 --oneline upstream/main
git switch -c codex/sync-upstream origin/main
git merge --no-edit upstream/main
```

分支名每次使用新的名称。如果合并冲突，逐处核对双方业务语义；没有 Git 冲突也不代表功能兼容。RunningHub Provider、档位配置、固定价结算、取消退款、任务恢复、余额刷新及插件包属于二开范围，必须核对入口、调用方、接口字段和测试。实现范围及真实验收限制见 [RunningHub 第一阶段](plans/runninghub-video-phase1.md)。

每次代码、配置、插件包、测试、上游同步、版本、Release、生产升级、回滚或用户决策发生变化，都要在 [RunningHub 发版交接](plans/runninghub-release-handoff.md) 的「变更日志」追加记录，并同步更新本文的上游 SHA / 版本记录和 `docs/plans/ops-log.md` 的发布证据。交接记录不能写入 API Key、Cookie、密码、数据库内容或签名地址。新对话先读交接文档，再执行 Git 状态核对；不能把旧记录或旧测试结果当作当前版本已验证。

不要仅用版本号比较作者版本与二开版本；以提交关系和实际差异为准。PR #8 从二开 `v1.7.3.8` 基线整合作者提交 `dc035d51`；后续同步同样保留二开自己的版本序列。

## 推送前验证

合并后的源码、锁文件与测试需要一起核对。迭代时先跑相关专项测试；最后提交全部改动、fetch 并整合最新远端，保持工作区干净，再执行默认范围检查：

```bash
bun scripts/verify-before-push.mjs --jobs 4
```

Windows 本机使用 [Linux 验证环境](plans/local-ci-environment.md) 的 `scripts/verify-linux.ps1` 入口，避免换行和路径差异。该环境具备 PostgreSQL、Redis、Pi Agent 和 Chrome；不得通过跳过失败项换取推送。

检查通过后推送集成分支，向自己的 `origin/main` 创建 PR，确认 GitHub Actions 针对最终提交 SHA 全部通过，包括本地未覆盖的支付插件双架构构建。旧提交的通过结果不能证明新提交可发布。

## 发布与线上数据

PR 通过和合入不等于生产已更新。发布使用自己仓库构建的新版本；在新镜像、更新器和校验文件齐备后，按现有 Host Updater 流程升级。发布前确认数据库备份和旧镜像可回滚，保留数据库、Redis、Agent、OSS、配置和数据卷。

本轮同步以 `origin/main` 的 `v1.8.4.1`（`795ba1bb`）为基线，合并作者 `c8d274f4..ac5e01ca`（作者 v1.8.5）共 16 个提交、199 个文件，Schema 由 98 升至 100。合并冲突 2 处（`CHANGELOG.md`、`scripts/verify-before-push.mjs`）：后者取上游新增的 `backend:pi-runtime`（`node --test`）并保留二开「只对改动 `.go` 文件 gofmt」以避开 Windows CRLF 误报。本轮上游未改动 `finance|billing|refund|payment|hostupdate` 文件，二开计费规则路径不变。发布前注意：`git fetch upstream --tags` 会把作者 tag `v1.8.4` / `v1.8.5` 拉进本地且指向作者提交，打自己的 tag 前必须删除，否则 `cut-release.mjs` 的 `lastTag()` 会误取作者 tag。另：验证环境共用 `/opt/canvas-ci/repo/web/node_modules`，上游新增前端依赖后需把最新 `package.json`/`bun.lock` 覆盖过去并 `bun install`，否则测试会报缺包（本轮 `papaparse`）。

## v1.9.0.6 用户分组统计修复与正式 Release

- 本版没有新增上游同步，基于已发布的 `v1.9.0.5` 修复 PostgreSQL 用户分组成员数统计。有效分组在子查询中计算后再聚合，避免绑定参数表达式比较导致的数据库错误。
- 修复提交 `7f672ad3`，发布提交和 tag `v1.9.0.6` 均为 `eff69ceb2562f370b45158c6beebb22b793ce8f1`，已推送 `origin/main`。Schema 保持 `121`，无数据库迁移。
- 验证：`scripts/verify-linux.ps1` **9 项通过、0 项失败**（485.8 秒）；无前端改动，Web 检查跳过。Payment plugin 双架构 Docker 构建由 GitHub Actions 覆盖。main Run `47770508757` 与 tag Run `47770549398` 均成功，Release 已发布，tag 轮复用 main 已验证镜像。
- 三张镜像 digest、四项 Release 附件摘要和验证记录见 [运营日志](plans/ops-log.md)。
- 生产：未执行后台更新、服务器操作或数据库迁移；生产状态本轮未重新核对。管理员在后台手动检查更新后，应确认用户分组成员数显示正常。

## v1.9.0.4 上游同步与正式 Release

- 同步基线：影策 `origin/main=ea7a3008c435ddf617a1199d101142a947cba73e`（v1.9.0.3）；旧上游 SHA `f16676c300416aa296594f0f5bc4e6d41f85a171`，新上游 SHA `ff1211f762c9922e5b7ea89e7da69243be1e4c11`，上游新增 54 个提交。
- 上游健康闸门：新 SHA 的 `Publish container images` workflow runs `47709587402` 与 `47709776674` 均成功。
- 合并：分支 `codex/sync-upstream-20261207`，临时工作树 `E:\zm-ai-canvas-release-2026-12-07`。合并解决 11 处冲突，包含版本号、功能开放设置、模型价格目录、OpenAPI、Agent 行为合同、首页恢复、短剧接口和待测记录；冲突标记已清理。
- 二开保护：RunningHub 固定价、价格档与退款恢复，Agent drain，Host Updater 回滚和备份保留、origin 镜像来源与 main 镜像复用逻辑均已逐项比对，合并结果与 `origin/main` 中对应保护实现一致。商品视频登记的本地提交仍留在根目录 WIP 线上，不属于本次 `origin/main` 发布基线。
- 数据库：上游 Schema `119 → 121`，新增短剧批产流水线（120）和发现画布（121）；独立 yingce 迁移账本增加会员卡迁移第 5 项。升级前需备份数据库与后端数据目录，并核对匹配版本的回退条件。
- 合并：提交 `851d2251967473983aee24638b87eb50e0a220ea` 已推送至 `origin/main`。正式发布提交及 tag `v1.9.0.4` 均为 `1bf4da2f8985afbbb71528a8fe3cb362ba1ba7de`。
- 验证：`powershell -NoProfile -ExecutionPolicy Bypass -File scripts/verify-linux.ps1` 共 14 项通过、0 失败，用时 455.6 秒（并行 4）。main Run `47725830057` 与 tag Run `47725834782` 均成功；tag 轮跳过质量重跑并复用 main 已验证镜像。三镜像版本 manifest 发布和四项 Release 附件均成功。
- Release：已发布 [v1.9.0.4](https://github.com/anlongvip/zm-ai-canvas/releases/tag/v1.9.0.4)，包含两个架构的 Host Updater、`SHA256SUMS` 和 `docker-compose.deploy.yml`。精确附件和镜像摘要见 [运营日志](plans/ops-log.md)。
- 生产：未执行后台更新、服务器操作或数据库迁移；最近记录的生产版本为 `v1.8.6` / Schema `105`，本轮未重新核对。

## v1.9.0 同步记录

本轮从二开 `origin/main=595f525b190ab2fef873042415411d6bc2046f8a` 创建发布工作树，合并作者主线 `7da665512f30efeb46fa6f9703aa6472dedadcf1..a2ecc6a083431886a9b78b5d78dce047fd7c6cc2`。上游范围为 87 个提交，正式标签为 `upstream/v1.9.0`；合并提交为 `088c03c318f9fe35ccfb09577bd6c8fa8de58abf`。RunningHub 算力档位保留在发布分支提交 `1b98a6e72bb1f358695bcd75625aaa3765baa6f1`，源提交为 `1c378175b99404625ad40521b5b1fd241e9544fa`。

逐项核对并处理了 `finance.go`、Host Updater、计费仓储、模型能力、短剧协议和任务恢复相关共同修改。上游将参考媒体限制字段统一为总时长字段，二开默认配置、前端配置和短剧测试替身已同步；Host Updater 继续只选择正式版本并跳过 prerelease。当前内测数据均为测试数据，RunningHub 新订单只按 `fixed_request` 结算，不读取或计算 `taskCostTime` 成本；上游 `usage` 仅保留作审计。Schema 从 110 升至 119，生产迁移尚未执行。

验证结果：Host Updater 全包测试通过，模型能力专项测试通过，前端专项 171 项、typecheck、生产构建和 lint 已通过，迁移版本匹配通过；本次固定价改动的 provider 专项、RunningHub 系统专项、短剧入口断言和后端空跑编译通过。最终在 Linux 验证环境运行 `scripts/verify-linux.ps1 -Distro zm-ai-canvas-ci -Jobs 4`，14 项全部通过、失败 0 项，用时 518.6 秒。Web E2E 因本次无预演台改动跳过，Payment plugin 双架构构建由 CI 覆盖。Windows 本机 SQLite 集成路径仍因 `CGO_ENABLED=0` 使用 go-sqlite3 stub 无法运行，开启 CGO 时缺少 C 编译器。影策 `v1.9.0` 标签与 GitHub Release 已创建，生产未更新；远端 CI 与附件状态见下文。

最终验证提交为 `7e76873ca3e72bf399ff9b37cd75c7e9974ef06e`，其父提交为 `e89684c8b490b02b392b0032011a0dba0038ad3b`。发版提交为 `ba8ec6afdede9f5d3cf2876f2da82e77034e41f9`，已推送 `origin/main` 和 `v1.9.0`。该提交只更新 RunningHub 短剧入口测试对上游实际提示词 `随附参考图：Sphere` 的断言，并补充发布元数据，没有改变业务逻辑。

远端状态：main Run `46417078021` 已成功。标签 Run `46417128608` 第 3 次尝试已成功，三个镜像构建、三个 manifest 发布和 `Publish release assets` 均成功。该 Run 的首次尝试曾因 GHCR `denied` 失败，重跑未改写标签。GitHub Release `v1.9.0` 已于 2026-12-01 00:24（GMT+8）正式发布，四项附件摘要如下：`docker-compose.deploy.yml` 为 `sha256:fbe9892bc9388bc8daedb126605d142611215393ae70baf556138eca7a2ac19f`，Host Updater amd64 为 `sha256:5d042e7dfa746fa1569dec06abdb2472662068187e717030788a0fe905b414d4`，Host Updater arm64 为 `sha256:64bcf5a0f6261a67c4d25bd331bdfdcf071ff4b19467a9a32c7f640940d928be`，`SHA256SUMS` 为 `sha256:ffbf4e550831d63679fe177cf3a9a8f53e89524cd4c22e817a61b6efc0b95b73`。三张 GHCR 业务镜像的精确 digest 未独立核对，Actions 页面只读确认 manifest 发布成功；生产未部署。

上一轮：以 `origin/main` 的 `v1.8.3`（`94023796`）为基线，合并作者 `ee6c0ee2..c8d274f4`（作者 v1.8.4 与 v1.8.4.1）共 65 个提交、923 个文件，Schema 由 92 升至 98；合并冲突 2 处（Agent 画布事件测试的注释、模型能力保存路径），`model_capability.go` 按上游「已保存能力由管理员决定、型号建议只构造默认配置」处理并保留 RunningHub 档位校验。

禁止把 `.env`、API Key、数据库、上传文件和 `.settings-key` 提交到仓库。

## 发版脚本

每次上游同步后发一版，用脚本一次完成版本号、变更记录和标签，避免手工漏改导致 tag 构建失败：

```bash
bun scripts/cut-release.mjs --dry-run   # 预览版本号与本次 CHANGELOG 条目
bun scripts/cut-release.mjs             # 写入 VERSION/CHANGELOG，提交并打 tag（不推送）
git push origin HEAD && git push origin vX.Y.Z.N
```

- 版本号必须与 tag 完全一致，脚本会拒绝重复版本、脏工作区、非 `main` 分支和落后于最新 tag 的历史。
- 只用正式版本号：Host Updater 会跳过 GitHub 上的 prerelease，带 `-rc` / `-beta` 的标签发布后后台检测不到。
- 脚本只提交 `VERSION` 与 `CHANGELOG.md`，不夹带其他改动。

## v1.8.7.2 同步记录

以智墨 `v1.8.7.1`（`8e8e518a`）为基线，合并作者 `882a1d1a50523fe992831e2b0da69f44b4469835..7da665512f30efeb46fa6f9703aa6472dedadcf1` 的 28 个提交。新增世界引擎的专业画布入口，提供 3D 布景、运镜及时间轴；创作首页输入区继续使用上游 PR #1090 的实现。合并冲突仅涉及 Agent 节点卡测试文案，采用上游的世界引擎名称并保持本仓库格式。

Schema 109 → 110，新增 Agent 历史归档表和执行归档字段，并回填缺失的历史存储账本。升级前排空任务并成组备份数据库和后端数据目录，使用受管 Compose 执行迁移和校验，再切换三张业务镜像。回退到 `v1.8.7.1` 时恢复同一时间点的数据库和文件备份，并使用原镜像，不直接降级已迁移的数据库。

## v1.8.7.1 同步记录

从智墨 `v1.8.7`（`38593d6a`）合并作者主线 `6e82753ea92245f303b7517bd2392540d8684b23..882a1d1a50523fe992831e2b0da69f44b4469835`，共 20 个提交。创作首页自动展开直接继承上游 PR #1090，未带入本地同功能提交。保留 RunningHub 算力档位、短剧参考图槽位、实际运行时间结算及取消确认，也保留 Agent 排空时对新步骤的限制。

Schema 108 → 109，新增渠道模型协议版本和任务、路由尝试的协议绑定字段。升级前成组备份数据库和后端数据目录（含插件包和 `.settings-key`），通过受管 Compose 执行迁移和校验。回退到 `v1.8.7` 时恢复升级前同一时间点的数据库和文件备份，再启动旧版本镜像。

## v1.8.7 同步记录

合并作者主线 `f33c39c0..6e82753e`（26 个提交、489 个变更文件），Schema 105 → 108。保留 RunningHub 算力档位、按实际运行时间结算和重复退款防护。短剧参考图按 RunningHub 实际发送的图片槽位校验，兼容已安装的旧插件包。

## 备份与镜像保留

Host Updater 升级成功后会执行保留策略（`backend/internal/hostupdate/retention.go`），避免每次全量备份和旧镜像把磁盘写满：

| 配置 | 默认 | 作用 |
| --- | --- | --- |
| `CANVAS_UPDATER_BACKUP_RETENTION` | 3 | 保留最近 N 份 `backup-*.zip`，并始终保留状态里记录的最后一份 |
| `CANVAS_UPDATER_PRUNE_IMAGES` | true | 删除更早版本的业务镜像标签；仍被容器或回滚版本引用的镜像会被 Docker 拒绝删除并跳过 |

发版前仍要确认磁盘余量：单份全量备份约 1.4GB，保留 3 份意味着至少预留 5GB。
