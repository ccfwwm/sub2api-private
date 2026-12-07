# AIStudio Gemini Omni 1.2 联调失败诊断

核验时间：2026-11-08 22:18，北京时间。通过 `ssh rakserver` 对生产 Sub2API PostgreSQL 执行只读事务，并读取加密任务回执及现有上游任务。未修改生产配置、账务或任务，未提交新的媒体生成请求。

## 结论

此次失败发生在 HTTP 请求写出之前，根因是正式媒体任务固定使用 `SafeClient(false)`，阻止 Docker 私有地址；账号直接测试使用配置中的 `allow_private_hosts=true`，可以访问同一服务。

联调页面选择的账号没有进入付费提交请求。页面显示 2205，但失败任务实际使用 2201 的绑定和模板。1.1 成功任务走的是其他公网账号，不能据此判断 1.2 需要特殊接口。

在当前部署的 AIStudio2API 中，1.2 使用标准 `POST /v1/videos`、`GET /v1/videos/{id}`，不需要独立的 1.2 路径；`seconds` 与整数 `duration` 均被支持。

## 生产证据

| 对照 | 实际账号 | 上游 | 结果 |
| --- | --- | --- | --- |
| 1.2 直接测试 | 2205，AIStudio R2 Async Media | `http://aistudio2api:2048` | 15 秒请求完成 |
| 1.2 联调，15 秒 | 2201，google-pro | `http://aistudio2api:2048/v1` | unknown / manual_review |
| 1.2 联调，10 秒，新截图 | 2201，google-pro | `http://aistudio2api:2048/v1` | unknown / manual_review |
| 1.1 联调成功记录 | 2193 | `https://img.yunfei.best` | 最近 24 小时查到 2 笔 completed |

直接测试编号 `mt_2520c4eb85074628ad3b0daf75b4e554`，请求为 `gemini-omni-1.2-flash`、`seconds=15`，22:05:44 开始、22:06:55 完成。已有上游任务 `vid_5WAGXIUZSW56WOE327D3LJRVTJ` 的只读查询返回 HTTP 200 / completed，并含一个视频产物。本地成品文件存在，大小为 10,238,157 字节。

Sub2API 与 AIStudio2API 位于同一 Docker 网络。AIStudio2API 地址解析为私有 IP `192.168.64.13`。生产 Sub2API 环境包含 `SECURITY_URL_ALLOWLIST_ALLOW_PRIVATE_HOSTS=true`，但正式媒体引擎未使用该配置。两账号现有认证均通过只读 `/v1/models` 验证，HTTP 200，模型目录均包含 `gemini-omni-1.2-flash`。

截至 22:18，以下 5 笔 1.2 任务均满足：提交回执停留在 `prepared`，没有上游 HTTP 响应状态；用原幂等键查询 AIStudio2API 均返回 HTTP 404，未找到任务。

| 任务 | 请求时长 | 预留 USD |
| --- | --- | --- |
| `mt_707d480f-c990-4157-b18d-c214292ced80` | 15 秒 | 3.00 |
| `mt_d349966f-bfc7-4ad2-a4af-6b7747ba4ffa` | 10 秒 | 2.00 |
| `mt_be2d8dd4-e246-409f-a469-8664b889649e` | 15 秒 | 3.00 |
| `mt_47368dba-170c-408f-a37a-29fa18bc3a9c` | 15 秒 | 3.00 |
| `mt_a6dff0ab-98a9-4e8b-9124-fe66a4d26769` | 10 秒 | 2.00 |

这 5 笔记录为 unknown / manual_review，合计预留 13.00 USD，实际捕获费用为 0。此次诊断未执行人工结算或释放操作。404 单独不能证明未受理；结合回执和下述连接策略复现，证据指向请求在写出前被本站拦截。

## 代码与复现

- `backend/internal/media/engine.go` 的 `NewEngine` 固定创建 `Adapter{SafeClient(false)}`。
- `backend/internal/service/media_account_testing.go` 的 `initMediaTests` 使用 `SafeClient(s.cfg.Security.URLAllowlist.AllowPrivateHosts)`。
- `backend/internal/media/storage.go` 的 `SafeClient` 在建立连接前解析 DNS；当 `allowPrivate=false` 时，对私有 IP 返回 `non-public media address`。
- `backend/internal/media/adapter.go` 将上述错误转换成截图中的通用提示：`提交失败：连接传输中断；受理状态待核对，请勿重复提交`。
- `frontend/src/components/media/MediaDiagnostics.vue` 的付费请求快照只有 API Key、operation、request，没有当前账号；`AdminProtocolTest` 也不接收账号限定，随后按正常绑定选择能力。因此实际可能选中另一个账号。

使用临时 Go overlay 对真实媒体包进行本地隔离复现，未修改源码：

```text
SafeClient(false): non-public media address; server requests=0
Adapter + SafeClient(false): unknown; 提交失败：连接传输中断；受理状态待核对，请勿重复提交; server requests=0
SafeClient(true): HTTP 200; server requests=1
PASS TestDiagnosticPrivateOriginPolicy
```

生产 Sub2API revision 为 `f150f0d80b9ca8f0175f5486b84c77551f02e7dc`；此次检查的正式媒体引擎文件没有本地改动。生产 AIStudio2API revision 为 `242ec6e35c8abecfb8a10832692bfa9ca3819007`，与本地检查的 AIStudio2API 源码一致。

## 模板判断与修复方向

2205 使用 `aistudio-video-async-v1@4`，2201 使用 `custom-48b1d051-aa42-4048-a350-12d363a54fe6@1`（omni-foxbas64-视频组）。后者会将 `seconds` 改名为 `duration`。当前 AIStudio2API 的异步视频处理明确支持这两个字段，因此这个改名不是本次连接失败的原因。Base URL 尾部的 `/v1` 也由 `originURL` 去重，不会拼成 `/v1/v1/videos`。

应修正联调真实提交的账号固定，并对管理员配置的可信内网上游采用一致的连接策略；素材 URL 和跨域下载仍需独立限制，不能简单对所有外部输入放开内网访问。AIStudio 账号应核对使用对应模板及幂等恢复接口。仅更改时长或模板字段无法消除当前连接拦截。

修复后需要通过 Sub2API 正式任务链路验证：实际账号正确、上游受理编号存在、任务完成、视频可取、结算正确；账号直接测试成功不能代替该验收。
