# Sub2API v1.5.32

## 仪表盘与导航

- 仪表盘把充值或订阅、文档、API 密钥和模型广场放在首屏，按站点开关和用户权限展示。主页和侧栏提供词元创意坊、词元 PPT 和 ZeroWall Science 入口。
- 词元站点使用透明立体 SVG 图标。横幅的地球在离屏时暂停，在弱网或减少动态效果模式下保留静态图。顶部「联系我」复用登录后的微信客服配置，点击时读取详情。
- ZeroWall Science 使用独立站内页。三个受支持的入口仅向固定官网发送来源，嵌入依赖官网的许可。页面保留简介、下载和新窗口访问方式。

## 媒体任务与管理

- 生成结果、文件有效期、结算和退款分别展示。用户主动预览时才请求文件。管理员可在详情中核对执行记录和账务操作。
- 渠道同步遍历相关账号分页并展示差异。管理员根据操作、编码和素材约束选择已发布模板，按已知上游字段采纳或撤销映射建议。采纳只更新草稿，保存和启用分开操作。
- 区分预览与真实测试。运行配置按调度、大请求、成品和留存分组，保存前显示生效值、改动和缩短留存期的影响。

数据库迁移、网关计费与已有任务快照保持不变。渠道案例沿用 v1.5.31 中的历史记录。本次使用本地模拟数据验证，未发起新的付费生成。

## English summary

The dashboard and sidebar surface billing, documentation and three product links. The embedded ZeroWall Science website has an overview and external links as fallbacks. The globe pauses offscreen and stays static on constrained connections or with reduced motion.

Media tasks separate delivery, file expiry and billing. Channel discovery spans account pages. Administrators can review and undo protocol and field suggestions before saving, inspect pricing and distinguish previews from live tests. No migrations, changes to gateway billing or new paid model requests are included.
