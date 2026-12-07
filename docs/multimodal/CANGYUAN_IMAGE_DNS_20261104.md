# 生产图片路由与登录恢复记录（2026-11-04）

生产 Sub2API 只有一个实例。账号 #2198 `A-【ai.cangyuansuanli.cn】-IMAGE` 的公网请求失败，根因是两个独立业务项目在 Docker 共享网络中注册了同名 `postgres`、`redis`：Sub2API 的数据库连接偶尔连到生图平台 PostgreSQL，调度缓存和会话则分散到两个 Redis。管理员直接测试账号绕过调度器，因此直接测试成功不能证明用户路由正常。

## 请求验证

原样使用用户提供的模型、提示词、3840x2160、透明背景、PNG、quality=max、n=1、response_format=url；凭据未写入报告。

| 路径 | HTTP | 耗时 | 结果 |
| --- | --- | --- | --- |
| 修复前公网 `/v1/images/generations` | 503 | 0.401 秒 | No available compatible accounts，未到上游 |
| 账号配置的直接上游 | 200 | 43.511 秒 | 返回一张图片 URL |
| 修复后同一公网请求 | 200 | 78.983 秒 | 返回一张图片 URL |

修复后用量记录 #3317367：账号 2198、分组 57、请求模型和上游模型均为 `gpt-image-2.5-sunburst-4k`，图片数 1。本次确认请求通过并返回 URL，未另行验证图片像素与透明通道。

## 已执行变更

- 按用户要求，Sub2API 的 Compose、config.yaml、active.json、镜像和容器保持原样，容器 ID 与切换前一致。
- 生图平台应用和 6 个 worker 改为使用 `gptimageweb-pro-postgres-1`、`gptimageweb-pro-redis-1`，并保留它们访问 Sub2API 的共享网络连接。
- 生图平台 PostgreSQL、Redis 从 Sub2API 网络移除，仅留在 `gptimageweb-pro_default`；数据库、Redis 容器及数据卷均未重建。通用服务别名只存在于各自隔离的网络中。
- 生图平台 PostgreSQL 只有 `gptimageweb_pro` 业务库，没有另一套 Sub2API 库；`platform_sub2api_*` 为生图平台自身同步业务表，予以保留，未迁移或删除。
- 在迁移前备份配置、容器信息及两边 Redis RDB。将误入生图平台 Redis 的 3,560 个有效刷新令牌迁入 Sub2API Redis，校验用户状态、密码指纹、过期时间与令牌家族；保留目标端已有有效家族，未迁移失效令牌。
- 通过 Sub2API `scheduler_outbox` 事件 #1785978 从正式 PostgreSQL 重建调度快照，未复制旧调度缓存。误入生图平台 Redis 的已识别 Sub2API 缓存已清理，剩余键均为生图平台 `tuwanwu:` 前缀。
- 生图平台使用原镜像重新创建应用和 6 个 worker；worker 通过 SIGTERM 等待任务结束后退出，无强杀在途任务。

## 登录 502 事件及恢复

应用重建后，生图平台前端 Nginx 仍缓存旧应用 IP `192.168.48.4`，新应用位于 `192.168.48.6`。因此静态登录页面可打开，登录与图片 API 却返回 502。本次操作遗漏了刷新前端代理，造成该故障。

重启前端代理刷新上游解析后恢复：北京时间 **15:30:32** 的真实 `POST /api/public/login` 返回 **200**；此后管理 API 与多次图片编辑请求也有 200 响应。另行检查登录页面和 `/version` 均返回 200，匿名 `/api/me` 返回应用预期的 401；缺少请求体的登录请求返回应用校验的 422。

本地及生产 `deploy/pro/deploy.sh` 已补上保护：常规部署若重建了应用容器，则自动重启前端代理。已通过 `bash -n`，保存脚本后未再次执行整站部署。

## 最终核验

- 连续 5 次从 Sub2API 查询：`postgres` 均为 `192.168.64.3`，`redis` 均为 `192.168.64.4`。
- 分组 57 的 single、forced 调度池均包含账号 2198，状态 active、schedulable=true。
- Sub2API Redis 水位从诊断时 1785624 推进到核验时 1786066。
- 生图平台实际连接库名为 `gptimageweb_pro`；6 个 worker 均恢复心跳并处理任务。
- Sub2API 及两个项目的 PostgreSQL、Redis 容器 ID 均与修复前一致，Sub2API 配置文件 SHA256 一致。
- 未执行数据库删除、数据卷删除、Compose down、镜像拉取或重新构建。

生产备份目录：`/root/sub2api-cangyuan-image-diagnosis-20261104/repair-backup-072227/`。脱敏证据见同目录的 `CANGYUAN_IMAGE_DNS_20261104.evidence.json`。修复中曾短暂等待 Sub2API 请求排空；长连接未在时限内结束，已取消该方案并恢复接入，最终通过在线隔离完成。
