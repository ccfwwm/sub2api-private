# Sub2API 生产发布与 502 排查

适用于本项目托管生产环境（v1.5.0 起）。自托管安装文档、旧主机命令、历史版本号和历史作业 ID 不能作为上线依据。实际状态以主机回执、回环探测和公网版本为准。

**不要直接操作生产容器。** 停止正在接流量的实例时，监听端口可能已关闭，而长请求还在退出；此时 Nginx 无可用后端，会持续返回 502。缩短停止超时还会中断长请求。正确顺序是先启动候选实例、验证、切流，最后排空旧实例。

## 1. 先确认任务边界

| 用户要求 | 允许的下一步 | 不代表 |
| --- | --- | --- |
| 查状态、查 502 | 只读检查，见第 5 节 | 授权重启、回滚或部署 |
| 提交、推送 | 提交到约定分支，检查 CI | 已发布或上线 |
| 发布版本 | 正式 Release、镜像扫描、主机暂存 | 已切换流量 |
| 部署上线 | 确认目标版本和授权，按第 3 节选一条路径 | 可以绕过检查或手动调容器 |

先读[项目规则](../../AGENTS.md)和[主机运行手册](OPERATIONS.md)。本机的 `docs-local/PRODUCTION.md` 若存在，按其授权与严格 SSH 校验要求执行。缺少主机访问配置时只读检查 Actions 和可访问入口，明确说明缺少的证据。不要复制其他环境的密钥、关闭主机校验或在日志中打印生产配置。

以下 PowerShell 示例按步骤执行，不要整页批量运行。固定指定仓库，避免 GitHub CLI 误选上游。

```powershell
$repo = 'ccfwwm/sub2api-private'
git status -sb
git fetch origin --prune --no-tags
git rev-parse HEAD origin/main
gh run list -R $repo -w release.yml --limit 5
gh run list -R $repo -w deploy-production.yml --limit 5
gh release list -R $repo --limit 5
```

检查是否有在途发布、管理后台更新、主机作业或其他维护会话。发现重叠先协调。Actions 被取消或 SSH 中断不代表主机作业已停止；取得原作业状态前不要再次触发。

## 2. 创建正式 Release

1. 确认 `origin`、目标提交和 CI 结果，目标提交须已进入 `origin/main`。普通 push 不部署。已发布版本直接验证产物，不重打标签。
2. 新版本使用稳定标签 `vMAJOR.MINOR.PATCH`，核对 `backend/cmd/server/VERSION`（无 v）、`docs/multimodal/RELEASE-vX.Y.Z.md`、`docs/multimodal/CHANNEL_VERIFICATION_CURRENT.json` 和 `deploy/private-release.json` 的来源信息。渠道记录必须真实，复用需注明原版本及范围，不得伪造验证或擅自发起付费调用。新增迁移还要先完成第 3 节的审核准备。
3. 获准发布后，将**新标签**推至 origin 触发 [Sub2API Release](../../.github/workflows/release.yml)。已有未发布标签只在核对提交后手动运行该工作流。不要同时用标签和手动触发；不强推、不移动已发布标签。失败先查明原因，不能绕过 CI、构建、隔离启动、扫描或来源验证。
4. 等 Release 成功，检查正式版非草稿、非预发布，`deployment.json` 的版本、提交、应用与文档摘要、迁移清单、渠道记录摘要和标签一致。当前常规发布末尾调用 `action=stage`，只暂存归档，不启动容器。若暂存失败，先查原作业，仅在正式产物完整时重试 `stage`。特殊发布恢复见[发布规则](../../.github/RELEASE.md)。

```powershell
$version = Read-Host '已核实的正式标签（含 v）'
if ($version -notmatch '^v(0|[1-9][0-9]*)\.[0-9]+\.[0-9]+$') { throw '标签格式错误' }
gh release view $version -R $repo --json tagName,isDraft,isPrerelease,publishedAt
git ls-remote --tags origin "refs/tags/$version" "refs/tags/$version^{}"
$manifest = gh release download $version -R $repo -p deployment.json -O - | ConvertFrom-Json
if ($LASTEXITCODE -ne 0 -or $manifest.version -ne $version) { throw '发布清单不匹配' }
$manifest | Select-Object version,commit,digest,docs_digest
```

## 3. 选择唯一切换路径

使用 [Production Deployment](../../.github/workflows/deploy-production.yml) 的 `main` 版本。比较**生产实际迁移回执**与目标清单的文件名及归一化 SHA-256，不能仅比较版本号或文件数量。若无法核对，先停下确认，不要猜测。

| 前提 | 操作 |
| --- | --- |
| 已是目标版本、镜像一致 | 仅验收，不重复部署 |
| 迁移完全相同 | 获准后执行一次 `deploy`；如管理员已在后台确认同一暂存版本，只跟踪该作业，不能双发 |
| 仅新增且已独立审核的兼容迁移 | 先 `prepare`，确认恢复、迁移及新旧版本验证通过，再单独执行 `deploy-reviewed` |
| 历史迁移被修改、删除，来源或版本不匹配，尝试降级 | 停止并调查；不要改迁移表或手工执行 SQL |

**新增迁移的准备**：检查锁、数据影响及旧版兼容性。按 [reviewed_upgrade.py](reviewed_upgrade.py) 把目标版本、文件名、SQL 内容摘要绑定，补充正反测试，核对发布清单和打包路径。摘要按 UTF-8 文本统一 LF、去首尾空白后计算，见 [release_manifest.py](../private/release_manifest.py)。由授权运维人员独立复核、备份并安装主机审核文件；仓库提交不会自动更新主机审核模块。不得让候选包自行授予执行权限。

```powershell
$action = Read-Host '仅输入本次已批准的一步：deploy、prepare 或 deploy-reviewed'
if ($action -cnotin @('deploy','prepare','deploy-reviewed')) { throw '操作无效' }
gh workflow run deploy-production.yml -R $repo --ref main -f "version=$version" -f "action=$action"
```

记录返回的 **Actions run ID**，确认操作、版本及提交。每一步都要单独核验，不要把两个迁移操作串成无人确认的命令。主机使用独立 **32 位小写十六进制作业 ID**，从 `Submitted durable deployment job` 获取，不能与 Actions ID 混用。

```powershell
$run = Read-Host '本次 Actions run ID'
gh run watch $run -R $repo --exit-status
if ($LASTEXITCODE -ne 0) { throw '先核对主机作业状态，不要重试或切流' }
gh run view $run -R $repo --json headSha,status,conclusion,url
```

`prepare` 要看到 `succeeded / prepared`、`restore_verified=true`、`production_changed=false`。它验证备份恢复、受保护表指纹、克隆库升级、新旧镜像启动，不切流。正式 `deploy-reviewed` 会再次演练、核对清单未漂移，才执行受审迁移并切流。

## 4. 蓝绿切换与验收

[主机网关](gateway.py) 串行执行任务，[部署控制器](handler.py) 验证镜像、迁移与回滚材料，[蓝绿切换器](hot_release.py) 操作空闲槽位并切换 Nginx。不要手改端口、路由或排空标记。

- `starting_candidate`：旧实例继续服务，候选必须经过健康、版本和上游策略检查。
- `switching_ingress`：核对实际回环端口与目标版本。切换失败由控制器尝试恢复旧路由。
- `draining_previous`：新流量已切换，允许旧长请求自然结束。连续 3 次空闲后才退出；最多等 15 分钟。超时会保留旧实例，不要强杀或清理旧镜像。
- `succeeded / online_verified`：确认部署工作流成功、本机 8081 的 `/health` 为 200、`/api/v1/settings/public` 的 `data.version` 与目标一致（去掉前缀 v）。核对三个公网入口的首页、健康和版本，以及应用镜像提交、5xx、数据库和 Redis 启动时间、旧实例退出及回滚回执。

报告目标版本、提交、Actions 链接、核验时间及结果。受控记录中保留成功部署的主机作业 ID；不得公开凭据、备份、完整回执或原始请求。只要仍在排空，就明确区分“已经切流”和“部署完成”。

## 5. 502 排查与回滚

1. 先记时间及时区、受影响入口和路径。对照三个公网入口与本机回环：仅单入口失败先查该入口代理链；回环也失败先查活动槽位、监听、容器停止事件、OOM 和作业阶段；只有特定 API 失败再查请求与上游错误归因。连接重置、超时与 HTTP 502 分开统计。
2. 只读核对 Nginx 配置校验结果、`X-Sub2API-Peer`、分时段 5xx 数量和当前镜像。检查是否有人同时直接重启或切流。不得只凭一次健康探测宣布恢复。
3. `failed_rolled_back` 要验收旧版；`failed_needs_inspection` 保留两个槽位和证据，先查路由、在途数、作业与迁移回执，禁止并发重试。主机状态不明时不要覆盖原任务。
4. 仅在已授权回滚、原部署成功且当前版本、镜像和迁移仍匹配回滚回执时，执行下列操作并重复第 4 节验收。**回滚切换应用镜像，不回滚数据库写入**；若旧版不兼容，停止并制定专门恢复方案。

```powershell
$job = Read-Host '成功部署的主机作业 ID（不是 prepare 或 Actions ID）'
if ($job -cnotmatch '^[0-9a-f]{32}$') { throw '作业 ID 无效' }
gh workflow run deploy-production.yml -R $repo --ref main -f action=rollback -f "rollback_job=$job"
```
