# Sub2API v1.5.28

## 首页与导航

- 词元创意坊、词元PPT、ZeroWall Science 和 Coding 能力各有独立展示区。首页提供等宽的快捷入口，支持键盘与触屏操作。
- 图片、视频和音频创作统一从词元创意坊进入。移除重复的多媒体目录菜单，保留媒体任务、管理功能和原有目录链接的兼容性。
- Coding 入口指向 API 密钥页。点击「使用密钥」即可查看当前分组支持的客户端配置。
- 产品插图接近可视区域时加载，为星空、地球和首屏操作优先留出带宽。弱网或插图加载失败时仍可使用各区入口。

## 网关修复与兼容性

- 合入上游 v0.2.34 的网关错误分类和 OpenAI WebSocket 调度修复。协议不匹配时保留有效的 HTTP 会话绑定，改善首次连接失败时的账号切换。
- 修复传统调度命中会话并获取并发名额后仍返回等待计划的问题，确保请求结束时能够释放名额。
- 渠道定价规则明确禁用的模型现在返回 HTTP 404 和 model_not_found。依赖原有 503 重试的客户端应检查渠道模型配置。非限流原因导致的模型冷却不再误报 429。
- 数据库迁移清单未变。异步媒体任务在隔离 PostgreSQL 和模拟上游环境中完成回归。渠道记录沿用 v1.5.27 所载历史案例，本次未发起付费模型调用。

## English summary

Four equally weighted homepage sections cover creative tools, presentations,
ZeroWall Science and coding integrations. Product artwork loads on demand.
This release includes upstream v0.2.34 fixes for WebSocket routing and gateway
errors. Models disabled by channel pricing rules now return 404 model_not_found
instead of 503. No database migrations are required.
