# 多模态生产发布记录

> 本文是历史记录，不代表当前线上版本或操作授权。请使用[当前生产发布与验收手册](../../deploy/new-production/RELEASE_CN.md)，不要重放历史命令或作业 ID。

## 历史发布：v1.3.23

2026-11-03 22:25:41（北京时间）按用户明确授权立即切换成功。管理器任务 `8b5d8a041df549e4b11762068d135c7f`、自动任务 `08b1219d51204ff88c9f622e7e11f420` 均成功，备份 `19a0d36205034498aac6860343ccf919`。生产部署流水线为 [41651720707](https://github.com/ccfwwm/sub2api-private/actions/runs/41651720707)。

三个公网入口健康与版本接口均为 HTTP 200，版本均为 `1.3.23`；应用和文档 digest 匹配正式 Release，310 个迁移 checksum 全部一致。迁移 255 新增监控配置，旧监控仍为文本模式，生图和自定义周期检测默认关闭。PostgreSQL 与 Redis 容器 ID 和启动时间未变。本轮没有提交付费生成请求。

账号参数适配、图片检测和自定义接口已随版本部署。完整测试、发布恢复过程、迁移兼容证明及线上检查见 [v1.3.23 验收](VALIDATION-v1.3.23.md) 和 [脱敏证据](production-v1.3.23-evidence.json)。

## 历史生产：v1.3.21

2026-11-01 01:45:33（北京时间，`2026-10-31T17:45:33Z`）完成立即切换。宿主管理器任务 `a234f692dd92450abef63c869b80adb7` 状态为 `succeeded`，备份 `ad52ef93992e4502ae9c27116d76d9b3`；备份隔离恢复及回滚演练通过。

- 正式 Release 最新版本为 `v1.3.21`，源码提交 `49d508b06682fc66e1b00110ff4dafced2d1e029`。应用和文档复用已发布的固定镜像摘要，没有重新构建或移动标签：应用 `sha256:983add395ca89187b8f8e7c49cdf951b3d6409b5b726810c9feb166ddafe8d16`，文档 `sha256:04455f8957d1bf2d0f29c8883dd89bd0a9e8c6e075e238fb93315896d96e87a4`。
- 应用容器 healthy，文档容器 running，revision 均匹配发布提交。PostgreSQL 与 Redis 容器身份和启动时间保持不变。数据库实际登记的 309 条迁移与发布 manifest 的 309 条迁移逐项同名、同 checksum，无缺失、额外或 checksum 差异。
- `code.aicodeme.xyz`、`code.aicodeme.cn`、`hkcode.aicodeme.xyz` 的健康和公共设置接口均为 HTTP 200，公共版本均为 `1.3.21`。三个入口的文档页、文档脚本及公开文档 API 均为 HTTP 200；浏览器实际显示 `MEDIA API · v1.3.21`。完整记录见 [v1.3.21 验证记录](VALIDATION-v1.3.21.md)。
- 现有真实渠道记录中的 Anthropic 请求发生在旧版 `v1.3.19`，返回 HTTP 502，实际消耗 `$0.00`，测试 Key 已删除。它不是成功生成，也不是 `v1.3.21` 的渠道验收；本次生产切换没有提交付费生成请求。

本次应用发布没有调整 PostgreSQL、Redis 或宿主机容量；容量配置仍按七天观测和 1.5 倍负载门禁单独执行。`v1.3.13` 等按版本命名的 JSON 文件保留为历史验收，不作为当前版本指针。

## 历史生产：v1.3.2

北京时间 **2026-10-23 17:02:36**（`2026-10-23T09:02:36.764114Z`）已按用户授权立即切换，升级任务为 `succeeded`，三个公网入口均独立验收为 `1.3.2`。

- 发布提交及不可变标签：`17dded99cd77b22df87358bf6a27c35ced180486`、`v1.3.2`。
- 应用镜像：`ghcr.io/ccfwwm/sub2api-private@sha256:7a15d11d8217a3fe6b04c4b202ab9ef6133af332ac27361c0658bd508eab6b12`。
- 文档镜像：`ghcr.io/ccfwwm/sub2api-private-docs@sha256:7b4ea82bf6951f8c3c54eea7de8ba60b76ff6cca8ce62b47372d2a1969e5fab9`。
- 升级任务：`c81776d45eff478481fe11d90f8d069d`；备份：`2f8463f7e31a4aaf8882c265347ef701`。
- 切换方式：`immediate=true`、`cutover_mode=immediate`；本次备份和隔离恢复验证成功。
- [正式发布](https://github.com/ccfwwm/sub2api-private/releases/tag/v1.3.2)；[成功发布流水线](https://github.com/ccfwwm/sub2api-private/actions/runs/39922270146)；功能说明见 [RELEASE-v1.3.2.md](RELEASE-v1.3.2.md)。

### 功能与生产验收

- 管理员可编辑媒体分组“可用 / 不可用”，默认全部可用；用户在模型广场和多媒体模型能力页看到对应状态文字及图标。
- 状态仅用于展示，不改变 API 调用、调度、定价或计费。
- 真实普通用户浏览器已验证能力页和模型广场的绿色 `checkCircle`、“可用”文字；能力页分组下拉含“可用”，16 行模型正常显示。
- `code.aicodeme.cn`、`code.aicodeme.xyz`、`hkcode.aicodeme.xyz` 独立 GET 验证健康接口 HTTP 200、公共版本 `1.3.2`。
- 三个入口公共媒体目录均为 1 个分组（ID `66`）、`media_availability=available`、16 个模型，响应使用 `Cache-Control: private, no-store`。
- 渠道只读 `GET /v1/models` 返回 HTTP 200、16 个模型；本轮未提交新的付费生成调用。

### 测试、迁移与保护检查

后端完整 unit / integration、前端 611 项关键测试及 20 项定向回归、lint、typecheck、生产构建均通过；部署工具 71 项通过、1 项跳过。正式发布流水线的安全检查、应用及文档镜像验证、恢复与回退演练全部通过。

- 迁移 `251_media_group_availability.sql` 增加 `media_availability`，非空、默认 `available`，仅允许 `available` / `unavailable`。
- 独立 SSH 与 SQL 核验：迁移文件名及 checksum 匹配；非空、默认值、两值约束均存在；现有 67 个分组全部为 `available`，媒体分组 `66` 唯一且可用。
- 应用及文档运行镜像身份和 revision 均匹配正式 Release；应用 healthy、文档 running。
- PostgreSQL、Redis 的容器 ID 和启动时间保护检查通过。
- 前次自动部署作业 `75527f16b1be486c8b3978d4c6a9032f` 已完成迁移恢复、回退和原数据不变验证，`group_availability_migration` 的 `restore_verified`、`rollback_verified`、`data_unchanged` 均为 `true`；对应备份 `761c343b19a44140a2d371b9d17d4ae2`。
- 本次立即切换时数据库已包含迁移 251，因此未重复记录该迁移演练字段，保留前次验证记录。

前次[自动部署运行](https://github.com/ccfwwm/sub2api-private/actions/runs/39925813037) 以 `failure` 结束，宿主机任务为 `failed_needs_inspection`，未完成切换，原失败记录保留；精确原因尚未确认。本次成功来自上方独立的立即切换任务。

本段为发布后的文档同步，不移动已发布标签，不重新构建正式产物。

## 历史生产：v1.3.1

北京时间 **2026-10-23 03:35:59** 已按用户授权立即切换，不等待自然空闲。升级任务为 `succeeded`，应用容器 healthy；三个公网入口均返回版本 `1.3.1`。

- 发布提交及不可变标签：`cbcb94d2d0bd0eafe16e97a05a60e5bc4aeb7cad`、`v1.3.1`。
- 应用镜像：`ghcr.io/ccfwwm/sub2api-private@sha256:bdb5ce42e69400aaa481ab2098a9603e628a80c80d6b57950abab3da0525bee0`。
- 文档镜像：`ghcr.io/ccfwwm/sub2api-private-docs@sha256:fb19a0317f695dee06a3f30d75fb6dfed9acd69f8338a48315e99a2b0c3574ac`。
- 升级任务：`77bbb9aa1ff4499ea632d1ca05782951`；备份：`91a5959c32734cbbab85af385210fe48`。
- [正式发布](https://github.com/ccfwwm/sub2api-private/releases/tag/v1.3.1)；[发布流水线](https://github.com/ccfwwm/sub2api-private/actions/runs/39837079900) 的 validate、test、image 三个任务全部成功。功能说明见 [RELEASE-v1.3.1.md](RELEASE-v1.3.1.md)。

### 生产功能与浏览器验收

- 管理员可在“多媒体模型能力”模型行编辑“官方参考价 $”，保存金额和单位、读取、清空均通过；旧版本写入返回 HTTP 409。参考价与能力说明互相保留，测试后已恢复原参考价，实际售价和运行配置指纹未变。匿名写入返回 401，普通用户写入返回 403。
- 管理员实际页面已显示 v1.3.1；参考价编辑表单可打开，能力页只保留外层标题，截图中红框对应的重复标题、说明及区域已移除。普通用户页面没有参考价编辑按钮。
- 侧栏及页面标题已统一为“多媒体模型能力”“多媒体接口文档”。侧栏“模型广场”可打开实际模型列表，并保留侧栏布局。
- 管理员 Chrome 的新文档页面已完整显示协议导航、模型列表和参数表，加载提示消失，外层仅一个“多媒体接口文档”标题，文档 iframe 实测高 948 像素。已有标签页曾停留在加载提示，因此最终采用新页面实际渲染截图作为验收证据。
- 主站和香港入口的匿名浏览器均已实际显示嵌入文档。香港入口仍有重复的 `X-Frame-Options: SAMEORIGIN` / `DENY` 边缘响应头；严格响应头检查未通过，但此次实际浏览器嵌入已通过，不能将响应头异常直接记为页面不可用。本次未修改该边缘节点安全配置。
- `code.aicodeme.xyz`、`code.aicodeme.cn`、`hkcode.aicodeme.xyz` 的健康、公共设置、能力页、文档页、任务页和文档内容均返回 HTTP 200；公共目录返回 1 个分组、15 个模型。本轮没有提交新的付费生成任务。

### 验证、数据与发布记录

正式流水线前端 40 个文件、611 项测试通过，lint、typecheck、生产构建以及后端完整单元和集成测试通过；规格及公开客户端验证通过。部署工具 67 项通过、1 项跳过，golangci-lint 为 0 issues；Go 漏洞检查和前端生产依赖安全门禁均通过。应用及文档镜像的隔离启动、匿名 digest 拉取、发布演练通过，生产备份及隔离恢复、新旧程序兼容演练通过。

前两次候选发布失败记录保留：[安全审计阻断](https://github.com/ccfwwm/sub2api-private/actions/runs/39832656487) 通过升级 DOMPurify 3.4.17 及传递依赖覆盖修复；[渠道验收记录过期阻断](https://github.com/ccfwwm/sub2api-private/actions/runs/39833891879) 在重新执行 `/v1/models` 只读验收并更新记录后修复，没有豁免发布门禁。最终正式产物来自上方成功运行。

本次没有新增数据库迁移。PostgreSQL、Redis 以及其他受保护服务的容器身份和启动时间与切换前相同；只替换应用和文档容器。原始脱敏证据保存在服务器 `/root/sub2api-ops/state/releases/v1.3.1/`，汇总见 [production-v1.3.1-evidence.json](production-v1.3.1-evidence.json)，本地日志与截图在 `output/media-v131/`。本段为上线后的证据同步，不移动已发布标签、不重新构建或再次部署 v1.3.1。

## 历史生产：v1.2.18

北京时间 **2026-10-22 04:50:25** 已按用户授权完成立即切换。升级任务为 `succeeded`，应用容器 healthy；三个公网入口均返回版本 `1.2.18`。

- 发布提交及不可变标签：`072e3731bb66fe71222238e1f285afe384ec7e8b`、`v1.2.18`。
- 应用镜像：`ghcr.io/ccfwwm/sub2api-private@sha256:7f67f14294358029ab67a5c979950890df5051ca54c89448eb9c315517f4cabf`。
- 文档镜像：`ghcr.io/ccfwwm/sub2api-private-docs@sha256:4e5e3444085111a23d94790974c42ef4ce02c199d371ad7f0997315c20600d8e`。
- 升级任务：`abd5e287b7914977b5c8204e5b50395e`；备份：`68b4602a7fa040d18503d9652fc7ce11`。
- [正式发布](https://github.com/ccfwwm/sub2api-private/releases/tag/v1.2.18)；修复内容见 [RELEASE_v1.2.18.md](RELEASE_v1.2.18.md)。

本次立即替换应用和文档容器，不等待自然空闲。没有新增数据库迁移；PostgreSQL、Redis 的容器身份、镜像、启动时间与发布前相同。生产备份与升级回退记录保留，回滚须使用对应备份及历史发布清单，不以数据库恢复覆盖当前业务数据。

### 生产浏览器与公网验收

- `code.aicodeme.xyz`、`code.aicodeme.cn`、`hkcode.aicodeme.xyz` 的 `/health`、公共设置、`/docs/imagevideo`、`/media-tasks` 均为 HTTP 200；公共版本为 `1.2.18`。未登录访问管理员模板接口均为 HTTP 401。
- 在真实管理员会话中确认“媒体能力”侧栏含账号模型、协议模板、联调检测、媒体任务四个入口；协议模板加载 19 项，图片生成模板的编辑表单可打开，验收未修改生产模板。
- 账号 2114 的 `gpt-image-2-1k` 仅提交一次新图片测试，记录 `mt_a4e9aa70aab04f8d91004ba538bd9ad7` 为 completed，耗时 15 秒。图片通过同源认证读取为 blob，浏览器实际解码为 PNG 1254×1254，并在测试弹窗显示。
- 个人 `/media-tasks` 显示当前登录用户的 194 条历史记录、10 页；末页成功加载，最早可见记录为北京时间 2026-10-14 22:24:51，图片、音频和视频历史均保留。管理员任务入口加载 245 条记录。个人历史不再受用量页默认最近一天日期范围遮挡。
- 本轮浏览器验收使用管理员会话的个人任务页；普通用户的权限隔离由自动化测试覆盖，没有宣称现场切换普通账号验收。页面日志仅见切换时刻的一次用户信息自动刷新失败，未见此次验收产生的新错误。

本轮新提交的付费验收为上述图片任务；音频和视频沿用下方 v1.2.17 的历史实测结果，本轮未重新提交音视频生成任务。原失败任务仍保留失败及已释放状态，不改写历史为成功。

### 自动化与产物校验

前端全量测试 377 个文件、2867 项通过；最后补充用例后，相关 5 个文件、31 项定向回归通过，lint、typecheck 和生产构建通过。Go 媒体、服务和处理器单元测试及 vet 通过，golangci-lint v2.14.0 为 0 issues；全新隔离 PostgreSQL 的媒体与迁移测试 337 项通过、0 失败、0 跳过。部署工具测试 67 项通过、1 项跳过。正式 digest 的隔离启动、登录、16 个内置模板、权限隔离、模板生命周期和 Base64 映射验收通过。

发布提交的 [main CI](https://github.com/ccfwwm/sub2api-private/actions/runs/39671965980) 与 [标签 CI](https://github.com/ccfwwm/sub2api-private/actions/runs/39672855579) 的六个任务均成功；[main 安全扫描](https://github.com/ccfwwm/sub2api-private/actions/runs/39671965644) 与 [标签安全扫描](https://github.com/ccfwwm/sub2api-private/actions/runs/39672855612) 均成功。重复触发的 [Private Release](https://github.com/ccfwwm/sub2api-private/actions/runs/39672855493) 因正式 Release 已存在，在 validate 门禁拒绝，未构建或覆盖正式镜像。

脱敏摘要见 [production-v1.2.18-evidence.json](production-v1.2.18-evidence.json)，本地原始验收日志与截图保留于 `output/media-v1218/`。本段为发布后证据同步，不移动 `v1.2.18` 标签、不重新构建或再次部署。

## 历史生产：v1.2.17

北京时间 **2026-10-22 01:52:51** 已按用户授权完成立即切换。升级任务最终状态为 `succeeded`；三个公网入口的 `/health` 和 `/api/v1/settings/public` 均返回 HTTP 200，版本为 `1.2.17`。

- 应用提交及不可变标签：`954b72e1984ccdf51c1e83cf179e80ee4ab6f7a4`、`v1.2.17`。
- 应用容器镜像：`sha256:3aac8d7fb1fcd1675638dfe25eb6dfe94e0fed458dcf88cf0e7b68dbb2135c8a`。
- 文档容器镜像：`sha256:6d395bd6bcdf87ec930d0a86e1177c65ae2264ac9d9dfd572ae62663d0ebd1c6`。
- 升级任务：`158217e4f15f49f88cec2b199d47de97`；备份：`7f077929466a4891b57dbac7967a22be`。

本次使用立即切换模式，跳过自然空闲和请求排空等待，保留备份、隔离恢复验证和失败回滚。PostgreSQL、Redis 的容器 ID、镜像、启动时间和健康状态与切换前一致；没有重启数据服务。

### 生产验收

- 使用测试 Key 请求 `/v1/models`：HTTP 200，返回 14 个模型，包括 `XXsedanco2.5S`、`grok-imagine-video`、`grok-imagine-video-1.5`。
- `code.aicodeme.xyz`、`code.aicodeme.cn`、`hkcode.aicodeme.xyz` 的健康和公共设置接口均为 HTTP 200、版本 `1.2.17`；`/docs/imagevideo` 正常。
- 使用真实管理员浏览器会话验收：版本、媒体管理侧栏、五个页面分区和 `account_id=2139` 深链接均正确，模型广场正常加载。
- 账号 2117 一键拉取发现 40 个模型，新增 34 个待绑定项，合并后共 41 个，启用数量保持 7 个；原有七个视频模型显示渠道定价匹配。验收草稿没有保存，已刷新清理。
- 409 根因是账号 2093、数据库分组 66 的历史 `image → image.url` 素材映射被通用重命名校验拒绝；已增加兼容并隔离无效绑定及分组目录错误。界面错误中的标识 19 与数据库分组 ID 不是同一层标识。
- 连续 20 次能力查询均为 HTTP 200，同一 `XXsedanco2.5S` 模型只返回 1 个 profile；12 次估价均为 HTTP 200，未提交额外付费任务。
- 图片、音频和视频链路均完成一次端到端验收：图片任务 `mt_e313b4c4-f829-4f5c-b4f1-0e3d16973bcd`、音频任务 `mt_da002bb6-1c4c-4674-a919-dc87a5685959`、视频任务 `mt_0df979cb-aa94-486c-aed0-efea30ab4129` 均完成并可读取成品。视频完整解码为 H.264 1280×720、AAC 双声道，5.05 秒，文件 16,130,426 bytes。

### 验证范围与剩余边界

本地完整前端测试通过 375 个文件、2857 项用例，lint、typecheck 和生产构建通过；后端 `go test -tags unit ./...`、`go vet -tags unit ./...` 通过。全新隔离数据库的媒体与迁移测试 336 项全部通过。Linux/amd64 govulncheck 未发现可达漏洞，另有两个未调用模块漏洞。

GitHub CI **未全绿**：集成任务缺少 ffmpeg，golangci-lint 报告 17 个既有问题；发布任务因正式 Release 已存在而拒绝重复发布，没有覆盖已部署镜像或版本标签。上述远端失败与本地通过记录均保留。

`TTseadanco2.5-720` 未出现在本次 Key 的模型列表中，未标记为通过；历史未知任务仍须先核对再决定是否补测。完整证据见 [CHANNEL_VERIFICATION_CURRENT.json](CHANNEL_VERIFICATION_CURRENT.json) 和 `output/media-v1217/`。

脱敏摘要见 [production-v1.2.17-evidence.json](production-v1.2.17-evidence.json) 和 [CHANNEL_VERIFICATION_CURRENT.json](CHANNEL_VERIFICATION_CURRENT.json)。本次记录为发布后的文档同步，不修改 `v1.2.17` 标签及已发布产物。

## 历史生产：v1.1.2

北京时间 **2026-10-13 02:29** 已完成 v1.1.2 切换与验收。媒体平台 `imagevideo` 融入现有账号、分组和渠道模型定价；用户使用模型广场和使用记录，旧 `/admin/media` 跳转到渠道管理。价格手动配置，不同步供应商价格、不建立来源或模板。配置步骤见 [v1.1.2 配置说明](../MEDIA_PLATFORM_V112_CN.md)。

- 应用提交：`ecf8332560d49b59a881a6a28b66b2b38b63ba38`，基线仍为官方 v0.2.15。
- 不可变镜像：`ghcr.io/ccfwwm/sub2api-private@sha256:fa60314a66d84281c50cbc57e0d9cb5d1b2b57ca9471e4019e58702fdf623788`。
- [私有发布](https://github.com/ccfwwm/sub2api-private/releases/tag/v1.1.2)、[发布验证与镜像构建](https://github.com/ccfwwm/sub2api-private/actions/runs/38283872233)、[离线导出](https://github.com/ccfwwm/sub2api-private/actions/runs/38288365384)。直接发布已验证候选的清单与 digest，未重新构建镜像。
- 部署工具修复提交：`14f73edf0500547038b7c95a8bdad2ccbfe7a97e`；管理包取自该提交的 canonical Git 文件，服务器工具版本 `85d114fc794af996`，30 项管理测试通过。应用镜像及标签身份不变。

| 操作 | 任务 ID | 备份 ID | 状态 |
|---|---|---|---|
| 副本迁移演练 | `40cf4bc14c1d4eebb85843c85047fb04` | `f943948c885d46c7b5898c9c6dc9e09d` | succeeded |
| 新增字段 apply | `b98f8f6a38f344cca33ae58a92eb3446` | `62205baa88f548f3b1ccca441c2a57f9` | succeeded |
| prepare | `192f2b28c0a34883a00eccc1dc5eeeb6` | `9d86a4bd18784dcba40f1419ef71cabd` | succeeded |
| upgrade | `bf528689fa3f498cb75dde487cfaa27e` | `2b926fb6ca764b33bcef4179e7cc6d08` | succeeded |

只执行 244/245 的两个可空 JSONB 加列，旧迁移及校验值不变。副本验证恢复指纹一致、新旧程序可启动、新增字段不改变原有业务数据；成功操作的四份备份完整性校验通过，备份留在服务器。按用户已授权的即时方式切换，当时有 3 个在途请求；旧应用关闭耗时接近 120 秒退出上限，期间有连接中断/维护响应。普通脚本仍保留自然空闲/排空门禁。

最终核验：首页、health、版本接口 HTTP 200，公共版本 `1.1.2`；未认证模型及媒体管理 API 为 401，Nginx 配置通过。应用挂载、网络及 `127.0.0.1:8081` 映射未变；PostgreSQL、Redis、定价覆盖服务、codebuddy 的容器 ID、启动时间、完整挂载和网络均未变。维护标记不存在，`draining:false`。新前端包含媒体平台及旧媒体地址跳转。媒体账号/分组/售价/成本配置均为 0，八个媒体表为空；没有在生产执行媒体生成或导入本地测试配置。

两次初始迁移演练因 SQL 注释与严格事务格式门禁不一致而停止，均未修改生产数据库。修复忽略整行注释并生成固定的允许语句，保留原始文件 checksum，新增测试读取实际 244/245 文件验证事务往返；失败记录保留。提前执行的前端检查已在真实 v1.1.2 上重新验证，不采用旧版本页面作为发布证据。

创建 Git 标签另外触发了 [重复发布运行](https://github.com/ccfwwm/sub2api-private/actions/runs/38288299157)：其测试与演练通过，最终因 Release 已存在而拒绝重复发布，但版本镜像标签被额外构建更新。生产一直使用正式清单中的 image ID/digest，没有再次切换。[标签修复运行](https://github.com/ccfwwm/sub2api-private/actions/runs/38292178093) 比较成功候选与正式发布清单，恢复 registry 的 `v1.1.2` 标签并核验其 digest 为 `fa60314…`。另增加源码测试结束、镜像打包开始前的发布存在性检查；已发布或 API 状态无法确定时拒绝覆盖版本标签。

本地及发布 CI 验证见 [VALIDATION.md](VALIDATION.md)。真实渠道累计费用 **5.540890 USD**，见 [REAL_CHANNEL_VALIDATION.md](REAL_CHANNEL_VALIDATION.md)；当前测试 Key 无权调用 `00sd2.5`、`LLseadanco2.5`，不标为实测通过。

脱敏证据：[production-v1.1.2-evidence.json](production-v1.1.2-evidence.json)。服务器原件为 `/root/sub2api-ops/state/releases/v1.1.2/production-rollout-evidence.json`，整体记录为 `/root/sub2api-ops/state/rollout-media-v1.1.2.json`。本次迁移和升级已完成，不重复执行 apply；后续使用 `/root/sub2api-manage status`。

## 历史生产：v1.1.1

生产已于北京时间 2026-10-12 23:06 切换到私有多模态版本 **v1.1.1**，23:11 完成独立验收。应用基线为官方 v0.2.15。

## 发布身份与验收

- 应用提交：`b8f1ddf4f45670e7cf70ed906930c17ca91137e9`。
- 不可变镜像：`ghcr.io/ccfwwm/sub2api-private@sha256:85b53db49022fa76677f1f629c2084d4e88d26a4bf3a62b533b59327f5870193`。
- 镜像 ID：`sha256:2b9a70ec07e546709736ead444160d9a6bac285e171e52d42102330835bb72ec`。
- [私有发布 v1.1.1](https://github.com/ccfwwm/sub2api-private/releases/tag/v1.1.1)，标签与镜像保持不可变。
- GitHub Actions：[完整 CI](https://github.com/ccfwwm/sub2api-private/actions/runs/38260190147)、[安全扫描](https://github.com/ccfwwm/sub2api-private/actions/runs/38260190402)、[正式发布](https://github.com/ccfwwm/sub2api-private/actions/runs/38261350808)、[离线镜像导出](https://github.com/ccfwwm/sub2api-private/actions/runs/38265441617) 均成功。发布包含镜像启动、隔离恢复与受控切换演练。
- 本地前后端、账务与真实渠道结果见 [VALIDATION.md](VALIDATION.md) 和 [REAL_CHANNEL_VALIDATION.md](REAL_CHANNEL_VALIDATION.md)。14 个模型实测通过，累计供应商测试费用为 5.178424 USD。
- 管理工具修复提交：`0b8639ef2751069e49cb7260c6ba541676e8b08e`；本地管理/迁移工具测试共 28 项通过。服务器已安装工具版本 `ed839bca85a6bc69`。

## 生产执行结果

[生产站点](https://code.aicodeme.xyz) 公共版本为 `1.1.1`，应用容器 healthy，维护标记已解除，`draining:false`。新管理入口为 [媒体配置](https://code.aicodeme.xyz/admin/media)，使用现有管理员账号登录。

| 操作 | 任务 ID | 备份 ID | 最终状态 |
|---|---|---|---|
| 生产备份副本迁移演练 | `8ba199bc35474569a85463d4cfa7ab65` | `2656719d08494732b4d280b95b3ba254` | succeeded |
| 加法迁移 apply | `4340344be6494fccac67f4582eab7294` | `7e3cba1f0f7540cf9e3f9ee8edeb4acb` | succeeded |
| prepare | `cf0f2d5b82644c449a8557a968d18d09` | `2ea9f0a172364b269a7a5f0b147834aa` | succeeded |
| upgrade | `497d463109ce4e08bb6d62667be9b613` | `762b404e54f541859f831c1614e43c09` | succeeded |

副本演练证明恢复指纹一致、旧实际程序可启动、新迁移不改变核心业务数据。四份备份的完整性校验通过，保留在服务器本地，不上传 GitHub。

## 即时切换与验收修正

用户明确要求“不要等待，直接切换”。原在线等待任务 `4da57db0a663404aaf23dc454d32575b` 已停止并保留 `UserRequestedImmediateCutover` 记录。本次 root 进程只对本次调用跳过空闲/排空等待，保留备份、sealed receipt、镜像身份、迁移校验和回退检查；允许切换时中断在途请求。正常管理工具仍采用最多 15 分钟在线等待及 120 秒排空门禁。

即时切换 worker 完成迁移、prepare 和 upgrade 后，最终验收因直接比较 Docker 的 `Mounts` 数组而失败。连续 inspect 证明数组顺序变化、所有挂载字段一致；验收脚本改为按唯一 Destination 排序后比较完整字段，独立重验全部通过，没有再次重启或重做迁移。原 systemd worker 的失败结果保留，整体发布记录保存失败历史及重验成功证据后标记 succeeded。

原 v1.1.0 候选在生产 SQL 执行前因安全检查取消。v1.1.1 已升级 `golang.org/x/image` 到 v0.45.0，加入 govulncheck 和前端生产依赖安全门禁，并重新完成生产副本迁移演练。

## 数据与配置边界

已执行经校验的 `243_media_tasks_and_pricing.sql` 加法迁移，增加新媒体表和旧额度表字段。事务使用 3 秒锁等待、60 秒语句超时；旧迁移及校验值保持一致。没有删除、重算或以备份覆盖历史业务数据。

切换只替换应用容器。PostgreSQL、Redis、定价覆盖服务、codebuddy 容器的 ID、启动时间、完整挂载和网络均与切换前一致；应用数据挂载、网络和 `127.0.0.1:8081` 端口保持一致。

38 个媒体能力模板默认关闭，生产不导入 staging 凭证、测试价卡或测试任务。新接口上线不表示每个模型已可调用；未实测场景、缺正式售价、缺成本配置或缺有限预留上限的配置需在后台完成验证后发布。成本未配置保持未知。

## 最终验收与证据

| 核验 | 结果 |
|---|---|
| 镜像 ID、发布 commit、版本、迁移清单 | 与 v1.1.1 发布匹配 |
| 首页、health、公共设置 | HTTP 200 |
| 未认证模型 API、媒体管理 API | HTTP 401 |
| Nginx 配置 | `nginx -t` 通过 |
| 应用挂载、网络、端口；相邻容器身份与挂载 | 与基线一致 |
| 八个新增媒体表 | 均为空，未导入测试配置或任务 |
| 维护状态 | 标记不存在，未排空 |

脱敏证据：[production-v1.1.1-evidence.json](production-v1.1.1-evidence.json)。服务器原件为 `/root/sub2api-ops/state/releases/v1.1.1/production-rollout-evidence.json`，整体发布记录为 `/root/sub2api-ops/state/rollout-media-v1.1.1.json`。

后续查看状态使用 `/root/sub2api-manage status`。本次迁移已完成，不重复执行 apply；未来只改前端/业务代码且迁移清单不变时，继续使用 prepare → upgrade。出现新媒体在途任务后，回滚前须停止新提交并处理任务，不能切回无法查询和结算它们的旧程序。
