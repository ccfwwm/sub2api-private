# Sub2API v1.5.24

本版本修复登录白名单权限导致的普通登录失败，并明确白名单只用于防止 IP 被封禁。

## 主要变更

- 普通登录只查询 IP 黑名单。白名单不能绕过已有黑名单，也不会让白名单读取故障阻断登录。
- 新增迁移 `274_login_allowlist_permissions_and_firewall_ack.sql`，授予应用角色管理白名单表所需的读取、插入、删除及序列使用权限。
- 已完成的历史解封清理旧同步请求标记，避免之后重新封禁时意外自动同步到主机防火墙。
- 防火墙服务只需更新已有的防火墙和 Nginx 状态列，数据库触发器会在完整解封确认后清除同步请求标记。
- 保留 8K 图片用量兼容、角色权限、多媒体、图片、视频和创作工作区现有功能。

## 发布与迁移

- `274` 仅增加权限和回执兼容处理，不修改既有迁移。生产发布需审核新增迁移并经过 `prepare`，随后由授权运维执行 `deploy-reviewed`。
- `v1.5.17` 直升会按序补齐现有审核迁移 `255`、`272`、`273` 和新增 `274`。数据库写入不会随应用回滚撤销。
- 渠道验证记录不代表本版本新发起过模型请求。本版本不发起付费模型调用。

## English summary

Sub2API v1.5.24 fixes login allowlist permissions and clarifies that the allowlist
prevents bans rather than bypassing an active ban. Ordinary login checks only the
ban table. Migration 274 grants the application role the required allowlist
permissions, clears completed legacy unban requests, and lets the restricted host
agent acknowledge both status columns without write access to the request flag.
Production rollout requires reviewed migration preparation before deployment.
No paid model requests were made for this release.
