# Sub2API v1.5.22

本版本是 `v1.5.21` 的修复补丁，保留角色权限、多媒体、图片、视频和创作工作区生产实现。

## 主要变更

- 恢复 buffered-response 回归测试依赖的兼容辅助函数，并保留 Linux lint 兼容标注。
- 延续 `v1.5.21` 的 Go lint 修复、stale snapshot sticky 绑定保持和 Anthropic SSE `error.code` 修复。

## 迁移与生产安全

- 本版本没有新增数据库迁移，沿用已审核并发布的迁移清单。
- 未修改角色权限、多媒体、图片、视频或创作工作区的生产逻辑。
- 渠道验证沿用已完成记录，本补丁未发起新的付费模型请求。

## English summary

Sub2API v1.5.22 restores the buffered-response compatibility helper required by
the regression suite while retaining the v1.5.21 lint and gateway fixes. No
database migration or paid model request is introduced.
