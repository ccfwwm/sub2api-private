# Sub2API v1.5.17

本版本完善媒体文件落盘、下载保留和运维内存监控。

## 主要变更

- 媒体继续保存到本地磁盘，下载大文件完成后在 Linux 上提示回收可回收页缓存。
- 记录媒体首次成功正文下载、最后访问时间和活动下载租约。
- 旧媒体继续按原有交付时间保留，默认 7 天。新媒体未获取时默认保留 7 天，首次成功获取后默认保留 24 小时，活动下载在租约结束前受保护。
- 管理端内存主指标改为工作集，单独展示原始 cgroup 占用、文件缓存和非活跃文件缓存。
- 下载继续支持 `HEAD`、Range、ETag、MIME 和 `Cache-Control: private, no-store`。

## 迁移与升级

- 新增迁移 `271_media_artifact_download_tracking.sql`，为媒体首次访问跟踪增加字段、约束和索引。
- 新增迁移需要按生产手册完成独立审核并安装审核清单，再使用 `prepare` 和 `deploy-reviewed` 流程上线。现有管理后台只显示迁移清单相同的版本。
- 升级时先检查只读清理报告，核对数量、字节数和异常文件后再启用新清理规则。
- 本版本沿用 `v1.5.16` 及历史已完成的渠道验证记录，未发起新的付费模型请求。

## English summary

Sub2API v1.5.17 adds local media access tracking, bounded retention after the first
successful download, Linux page-cache advice, and working-set memory reporting.
Migration `271_media_artifact_download_tracking.sql` adds the access timestamps,
download lease fields, constraint, and index. The release reuses the recorded
channel verification evidence and makes no new paid model requests.
