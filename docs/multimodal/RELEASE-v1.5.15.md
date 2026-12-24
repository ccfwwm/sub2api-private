# Sub2API v1.5.15

## 主要变更

- 用户在使用记录页展开「API Key 消费统计」后，可查看按小时或按天汇总的实际消费、请求次数、Token 和各密钥的消费占比。图表与用量明细共用筛选条件，默认收起，不后台轮询。
- 账号管理新增独立的调度开关筛选，支持跨页选择、按条件批量编辑和导出。切换开关后，筛选结果同步更新。
- 站点设置新增微信客服配置。管理员可单独保存微信号和 PNG 二维码。启用后，登录用户可从顶部导航打开客服窗口，扫码或复制微信号。

## 升级说明

本次没有数据库迁移，原有计费和调度规则保持不变。微信客服默认关闭，需管理员完整配置后启用。沿用 v1.5.14 的渠道验证记录，未新增付费模型请求。

## English summary

Users can open an on-demand API key spending chart with the same filters as their usage records. Administrators can filter accounts by the scheduling switch and configure a WeChat support dialog for signed-in users. No database migration is required. This release reuses existing channel verification evidence without new paid requests.
