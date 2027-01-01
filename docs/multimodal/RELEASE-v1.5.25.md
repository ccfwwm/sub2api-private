# Sub2API v1.5.25

本版本优化普通用户页面加载和使用记录查询，保留现有 Web 升级入口，缩短补丁验证与打包流程中的重复工作。

## 主要变更

- 登录页优先展示可输入的表单。公开设置复用入口数据，按需加载页面组件，弱网下限制预取。请求失败时提供重试，切换版本导致旧资源失效时保留当前路由并提示刷新。
- 控制台先显示近期记录，统计和图表独立加载。使用记录先取明细和汇总，筛选选项按需获取，避免翻页后旧请求覆盖新结果。密钥、模型、订阅、订单、个人资料等页面减少重复请求并优化等待提示。
- Web 升级分开展示正式版本和主机允许执行的操作。遇到需审核的迁移仍能看到新版和说明。执行前重新核对主机状态，沿用原确认与二次验证流程。
- 增加补丁选择性测试和发布前检查。正式构建并行执行关键测试，复用已通过嵌入测试和摘要校验的前端产物，保留集成测试、镜像扫描和隔离启动验证。

## 发布与迁移

- 相对 v1.5.24 没有增删或修改数据库迁移。正式发布默认暂存。上线前须核对实际迁移清单并获得授权，按既有蓝绿流程执行。
- 沿用 v1.5.24 中记录的历史渠道验证案例，保留原始验证时间。本次没有调用付费模型。
- [性能测试与限制](WEB_PERFORMANCE_CN.md)记录了本地弱网模拟和线上基线。不同网络和账户的实际耗时会有差异。

## English summary

Sub2API v1.5.25 prioritizes sign-in and recent usage, defers secondary requests,
and improves loading feedback and recovery across user pages. The existing update
dialog shows new releases separately from host deployment eligibility. Release
checks run in parallel and reuse a verified frontend build. The migration inventory
is unchanged from v1.5.24. Historical provider checks were reused without paid calls.
