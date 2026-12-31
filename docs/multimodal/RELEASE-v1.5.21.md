# Sub2API v1.5.21

本版本是 `v1.5.20` 的修复补丁，保留角色权限、多媒体、图片、视频和创作工作区生产实现。

## 主要变更

- 修复 Go lint 门禁发现的未使用兼容辅助代码和 map 类型断言问题。
- 修复 sticky 调度路径中的无效赋值告警。
- 延续 `v1.5.20` 的 stale snapshot sticky 绑定保持和 Anthropic SSE `error.code` 修复。

## 迁移与生产安全

- 本版本没有新增数据库迁移，沿用已审核并发布的迁移清单。
- 未修改角色权限、多媒体、图片、视频或创作工作区的生产逻辑。
- 渠道验证沿用已完成记录，本补丁未发起新的付费模型请求。

## English summary

Sub2API v1.5.21 is a patch release that fixes Go lint findings while preserving
the v1.5.20 gateway behavior. No database migration or paid model request is
introduced.
