# Sub2API v1.5.19

本版本在保留角色权限、多媒体、图片、视频和创作工作区生产实现的前提下，合并上游兼容修复并完善流式故障转移。

## 主要变更

- 修复 Chat Completions、Messages 和 Responses Lite 在上游流式读取失败时的故障转移与 SSE 错误透传。
- 保留 keepalive 后的 SSE 错误格式，并修复 Anthropic `ping` 事件误计为首 token 的问题。
- 修复国产模型 reasoning policy、Kimi 动态 tools 解析和管理员默认模型候选目录。
- 修复 sticky session 在优先级、容量溢出、不支持模型和 WebSocket 探测场景下的绑定保持行为。
- CC Switch 默认导入模型更新为 GPT `gpt-6.3-astra` 和 Claude `claude-opus-5-6`。
- Antigravity 继续使用 Gemini 模型族，默认路由模型为 `gemini-4-carbon`。

## 迁移与生产安全

- 本版本没有新增数据库迁移，沿用 `v1.5.18` 已审核并发布的迁移清单。
- 未修改角色权限、多媒体、图片、视频或创作工作区的生产逻辑。
- 渠道验证沿用 `v1.5.18` 及历史已完成记录，本版本未发起新的付费模型请求。

## English summary

Sub2API v1.5.19 preserves the production role, multimedia, image, video, and creative
workspace implementations while improving upstream stream failover, SSE error
propagation, reasoning policy handling, Kimi dynamic tools, and sticky-session
binding. CC Switch defaults now use `gpt-6.3-astra` for GPT and `claude-opus-5-6`
for Claude. Antigravity remains on the Gemini model family with `gemini-4-carbon`
as its default routed model. No new database migration or paid model request is
introduced in this release.
