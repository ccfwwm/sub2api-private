# Sub2API v1.5.23

本版本恢复合并时丢失的 8K 图片用量约束迁移，并保留角色权限、多媒体、图片、视频和创作工作区生产实现。

## 主要变更

- 新增 `273_allow_8k_image_usage.sql`，恢复 `usage_logs` 对 `8K` 图片尺寸的兼容约束，同时保留视频豁免逻辑。
- 从仍运行 `v1.5.17` 的生产基线直升时，审核清单会按顺序补齐尚未应用的 `272_login_ip_allowlist_manual_sync.sql` 和 `273_allow_8k_image_usage.sql`。已应用 `272` 的环境只执行 `273`。
- 继续保留 `v1.5.22` 的 buffered-response 兼容函数、Go lint 修复、stale snapshot sticky 绑定保持和 Anthropic SSE `error.code` 修复。

## 迁移与生产安全

- 本版本包含一条新的兼容性数据库迁移，生产上线必须先执行 `prepare` 并核对审核回执，再执行 `deploy-reviewed`。`272` 已有独立审核绑定，沿用原始校验和。
- 未修改角色权限、多媒体、图片、视频或创作工作区的生产业务逻辑，迁移只恢复已有 8K 约束。
- 渠道验证沿用已完成记录，本版本未发起新的付费模型请求。

## English summary

Sub2API v1.5.23 restores the lost 8K image usage constraint through an additive
migration while retaining the v1.5.22 compatibility and gateway fixes. Because
the release adds a migration, production rollout requires the reviewed prepare
and deploy-reviewed blue-green path. No paid model request is introduced.
