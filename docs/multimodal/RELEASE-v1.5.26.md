# Sub2API v1.5.26

本次补丁改善高延迟网络下返回使用记录、切回已访问页码的等待体验。

## 使用记录

- 指针停留或键盘聚焦导航项时，在网络条件允许时预加载页面代码。通过导航权限检查后才请求明细。
- 同一会话返回相同筛选、排序和页码时，先展示最近一次成功的记录并标明时间。每次仍请求最新明细和统计，刷新完成前不能导出。失败会移除预览并提供重试。
- 预览仅在当前页面运行内存中保留 30 秒，最多三页，每页上限 50 条。切换账号、权限或会话时清空。明细、统计接口明确禁止共享代理和浏览器 HTTP 缓存，并返回应用处理耗时。

## 分发与验证

- 新增三个公开入口的 HTTP/2 检查工具。可根据本地模拟访问产生的资源列表，验证香港入口静态资源与本地构建一致并检查再次访问的缓存状态。
- 未变更生产代理配置或数据库迁移。蓝绿上线仍需核对完整迁移清单并取得授权。本次沿用历史渠道验证记录，未发起付费模型调用。

## English summary

Sub2API v1.5.26 shows recent usage rows while refreshing the same page and filters.
Previews are session-scoped, in memory only, and expire after 30 seconds. The
release includes application timing headers and an opt-in static asset delivery
check. The database migration inventory is unchanged from v1.5.25.
