# 通用服务计费接入与上线

账户与账本由 Sub2API 维护。用户在「服务消费」查看订单和流水、调整自动扣费与提醒。管理员在「服务计费」管理产品，查看未结算、待补款、疑似停滞订单和近一天幂等冲突。订单金额、预估金额、余额均以平台余额单位展示。

## 注册

1. 在业务服务所在主机生成独立随机凭据，至少 32 字节，存放于服务专用凭据管理器。在后台登记服务 ID 和密钥的 SHA-256 十六进制摘要。服务默认禁用，冲正权限默认关闭。轮换时更新摘要并同步重启调用服务。禁止向桌面、模型、日志或下载清单传递原值。
2. 管理员使用二次认证，经 `PUT /api/v1/admin/service-billing/products/{id}` 设置价格。新商品首次接入先设置 `pilot_user` 为指定内部账号的十进制字符串，启用接单并保持模拟。空字符串对所有用户开放。保存完整配置会生成独立价格版本。历史订单保留成交版本和模拟标记。
3. 按次商品示例如下。每次 0.03，数量必须为整数。定额商品每项数量为 1。按时长、数量和成本加价商品允许小数。每项按单价乘数量除以除数，四舍五入到 8 位，再应用每项最低金额。单价为基础单价或真实成本乘倍率与兑换系数。

```json
{
  "service_id": "documents", "mode": "count", "meter": "print", "unit": "page",
  "unit_price": "0.03", "divisor": "1", "multiplier": "1", "exchange_rate": "1",
  "minimum": "0", "accepting": false, "live": false, "settlement_enabled": true
}
```

## 调用顺序

以下路径以 `/api/v1/service-billing` 为前缀。用户接口走现有用户登录认证。业务服务 POST 使用 `X-Service-Key`，报价、开单及订单访问同时传 `X-Service-Grant`。只在 TLS 请求头中传递。所有金额和数量入参使用十进制字符串。

1. 用户调用 `GET /account` 与 `GET /products`。用户自愿开通时调用 `PUT /authorizations/print`，正文为 `{"enabled":true,"order_alert":"50","daily_alert":"200","warn_limit":true,"warn_low":true,"show_summary":true}`。提醒按北京时间自然日计算，不中断已接受订单。
2. Host 用 `POST /grants` 申请 120 秒凭据。字段有 `product`、`scope`、`binding`。quote 和 start 分别绑定请求编号，read 和 control 分别绑定订单编号。过期后申请同范围新凭据。付款身份仅来自已登录用户。
3. 业务端先后调用 `POST /quotes` 和 `POST /orders`，使用不同范围的凭据。请求形如 `{"product":"print","request_id":"req-1","fingerprint":"sha256-of-canonical-input","quantity":"2"}`。fingerprint 由可信服务根据规范化输入计算。成本加价另传 `unit_cost`。原单关联重算可带 `parent`，必须同商品、同账户。超时重发保留原请求编号。重复创建返回原单，异参冲突返回 409。欠费新单返回 402。
4. 以下写操作以 `/orders/{order_id}` 为前缀，每次带独立的 `request_id`。先 POST `/snapshots` 提交 `source_ref` 及实际 `unit_cost`，保存返回的 `pricing_snapshot_id`。按次商品可以省略成本。POST `/reserve` 以 events 数组提交目标冻结量，每项只需快照编号和数量。空数组释放全部预留。每轮刷新使用新编号。冻结不足继续执行原单。
5. POST `/usage` 传入最多 500 条事件。每项包含 `event_id`、`item_id`、`attempt_id`、`meter`、`unit`、`quantity`、`pricing_snapshot_id`、`outcome`。completed、truncated 和 cancelled 计费，failed 和 queued_cancelled 免收。相同事件重复上报无额外扣款。POST `/settle` 结算待处理用量，最终 POST `/close` 结算剩余并释放预留。每步超时均原样重放。同一编号换参会拒绝。
6. 服务端 POST `/access`，传 `product` 和 `scope` 并校验用户凭据。用户可 GET `/orders/{order_id}`、`/transactions?order_id=...`，明细按 offset 每次读取 100 条。授权服务或二次认证管理员可 POST `/adjustments`，提供正数 amount、原因 reason 与唯一 request_id。冲正先抵该笔欠款，超出部分退回余额。

## 对账与发布

- 核对实际订单的 amount 等于 paid 加 outstanding。closed 订单的 held 必须为零。按订单号与 settlement_ref 将已结算事件对应到账务流水 reference。charge 与 debt 构成应收，repayment 是后续收款。simulation 不改动钱包。充值写入 balance、total_recharged 时，触发器按先后次序抵扣欠款。核对充值总额和充值后可用余额时应扣除同期 repayment。
- 先运行隔离 PostgreSQL 测试。设置 BILLING_TEST_POSTGRES 为专用数据库的 lib/pq 键值连接串。可选设置 BILLING_TEST_NODE_DIR 为本地订单服务仓库绝对路径，运行 `go test -count=1 ./internal/servicebilling`。该测试仅在临时 schema 建表并清理。
- 正式发布按 [生产运行手册](../deploy/new-production/OPERATIONS.md) 执行。迁移 267 必须独立审核、核验归一化 SQL 摘要并安装主机审核文件。使用 GitHub Actions 先 prepare 演练备份恢复、克隆库升级、旧版和候选版启动，然后 deploy-reviewed。校验本机 8081 健康状态与公开版本。保留回滚作业编号。
- 开放顺序为内部模拟、指定账户真实小额、全量。每阶段核对预授权、费率、冻结、充值、账本与重复事件。出现异常先禁用 accepting，保留旧单结算。停用 live 仅使后续订单走模拟。紧急冻结实际结算可关闭 settlement_enabled，待事件留在业务方日志，修复后重放。回滚镜像保留数据库和账务记录。已有真实欠款时禁止删除抵扣触发器或回退数据库。
