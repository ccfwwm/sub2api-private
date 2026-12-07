# 沧元 Omni 视频地址识别与结算修复

核验时间：2026-11-17 11:55，北京时间。生产服务器：`rakserver.aicodeme.cn`。用户指定任务：`mt_90dc3398-7f90-43a5-9686-b8240f317dea`。

## 原因与修复

账号 2216 使用模板 `custom-f8f9a4a7-dcc6-4f2c-8694-251fbbb7aaef@1`（沧元-Gemini Omni Flash）。上游完成回执同时返回根级 `video_url` 和 `metadata.url`，二者为同一个 MP4 地址；模板原有六条 `response.urls` 规则均未覆盖这两个字段。

因此任务显示 completed，但没有可交付制品，诊断为 `Completed task awaiting valid artifact delivery`，账务停留在 pending_usage。超过观察期限的一条旧任务已进入 manual_review。

在线为模板追加 `video_url`、`metadata.url`，并对经保存回执和实际 MP4 GET 验证的 11 条受影响任务，仅修正快照中的相同地址规则，更新处理租约并重新调度。旧 manual_review 任务记录了金额为 0 的 reconcile 审计事件。恢复后由现有 worker 下载、校验、保存视频，并使用任务原有价格完成结算。逐条比较确认，任务快照除此地址数组外没有变化。

本次没有重启服务或提交新的生成请求。上游 HEAD 返回 403，实际 GET/Range 正常；下载器使用 GET，因此不需要额外修改下载逻辑。两个重复地址经制品哈希去重，每个任务只保留一个视频。

## 结果

- 指定任务：completed / settled，扣费 **1.70 USD**；视频 4,445,338 字节，时长 10.026667 秒。
- 指定任务本站地址：`https://code.aicodeme.cn/v1/tasks/mt_90dc3398-7f90-43a5-9686-b8240f317dea/artifacts/video1/content`，沿用现有 API Key 鉴权。
- 共恢复 **11 条**：10 条按各自快照收取 1.70 USD，1 条旧任务按原快照收取 1.20 USD，合计 **18.20 USD**。
- 每条任务恰有一个可用视频、一次 finalize 记录，usage_logs 金额与实际扣费一致，额度预留剩余为 0。
- 11 条本站视频 Range 请求均返回 206。指定任务完整 GET 和 HEAD 均返回 200，完整下载哈希与制品记录一致，ffmpeg 完整解码通过。
- 当前免费估价接口返回 200，原价格版本及 1.70 USD 最高收费保持一致；没有为验证新生成视频。
- 相同模板、账号及诊断的 pending_usage / manual_review 残留为 0。

脱敏验证记录：`CANGYUAN_OMNI_VIDEO_URL_REPAIR_20261117.evidence.json`。生产变更前备份、实际执行 SQL 和验证记录位于 `/root/sub2api-ops/model-fixes/cangyuan-omni-20261117-034827/`；原始任务备份仅限 root 访问。
