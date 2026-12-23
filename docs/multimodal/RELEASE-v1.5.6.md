# Sub2API v1.5.6 媒体分组路由修复

## 变更摘要

- 恢复 `imagevideo` 媒体分组对 `/v1/images/generations` 和 `/v1/images/edits` 的媒体任务提交路由。
- 恢复媒体模型目录路由，避免媒体分组模型列表落入通用网关。
- 恢复媒体音频、视频任务状态、制品访问、异步图片兼容入口和计费委托。
- 保留 OpenAI 与 Grok 图片请求的原有回退路径。
- 升级前端 `axios` 与 `es-toolkit` 到已修复安全公告的版本，保持 Release 安全门禁通过。

## 故障修复

v1.5.3/v1.5.4 的路由回归移除了媒体引擎提交钩子，导致 `imagevideo` 分组请求 `/v1/images/generations` 被固定返回 `Images API is not supported for this platform`（404）。v1.5.6 将请求重新交给媒体引擎，未匹配媒体能力时再按原有平台回退。

## 兼容性与发布约束

- 本版本不新增、修改或删除数据库迁移。
- 沿用 v1.5.4、v1.5.3 及既有渠道核验记录，本次未新增付费请求。
- 生产上线使用迁移清单完全一致的 `deploy` 路径。

## 验证记录

- `go test ./internal/server/routes` 通过。
- 发布流程将继续执行前端、后端、集成测试、镜像隔离启动、漏洞扫描和暂存验收。
