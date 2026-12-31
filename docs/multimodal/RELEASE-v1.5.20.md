# Sub2API v1.5.20

本版本是 `v1.5.19` 的修复补丁，保留角色权限、多媒体、图片、视频和创作工作区生产实现。

## 主要变更

- 修复 scheduler snapshot 暂时过期时，load-batch 路径在模型不支持场景错误删除 sticky 绑定的问题。
- 保留 Anthropic 流式错误中的公开 `error.code`，并同步修正回归断言。
- 补充网关 SSE 刷新调用的 lint 兼容标注。
- 延续 `v1.5.19` 的流式故障转移、SSE 错误透传、reasoning policy、Kimi 动态 tools、sticky session 和 CC Switch 默认模型修复。
- GPT 默认模型为 `gpt-6.3-astra`，Claude 默认模型为 `claude-opus-5-6`，Antigravity 继续使用 Gemini 模型族，默认路由模型为 `gemini-4-carbon`。

## 迁移与生产安全

- 本版本没有新增数据库迁移，沿用 `v1.5.19` 已审核并发布的迁移清单。
- 未修改角色权限、多媒体、图片、视频或创作工作区的生产逻辑。
- 渠道验证沿用已完成记录，本补丁未发起新的付费模型请求。

## English summary

Sub2API v1.5.20 is a patch release that preserves the production role, multimedia,
image, video, and creative workspace implementations. It fixes sticky binding
retention when a scheduler snapshot is stale, keeps the public Anthropic
`error.code` in committed SSE errors, and retains the v1.5.19 gateway and CC
Switch improvements. No database migration or paid model request is introduced.
