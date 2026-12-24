# Sub2API v1.5.16

## API Key 消费统计

- 消费趋势固定按天汇总。即使只选一天或两天，或其他图表切换为按小时显示，消费图也保持一天一根柱。
- 展开卡片即可选择起止日期，最长一个月。支持今天、昨天、近 7 天、近 14 天、本月和上月，也可自定义日期。
- 日期与用量明细联动。页面顶部选择更长范围时，消费卡片显示截至结束日期的最后一个月并给出提示，其他报表保留原范围。

无需数据库迁移，计费规则不变。沿用 v1.5.15 的渠道验证记录，未发起新的付费调用。

## English summary

API key spending now shows daily totals for a selectable range of up to one calendar month. Longer page filters retain their full range for other reports. No database migration or billing changes are required.
