# Sub2API v1.5.18

本版本增加可审计的 IP 安全封禁、白名单和默认模型更新，同时合并上游最新修复。

## 主要变更

- 新增独立的 IP 安全设置页，自动封禁仅针对尝试登录 `admin` 前缀邮箱的 IP。
- 自动封禁立即在应用内生效，防火墙和 Nginx 同步由管理员手动触发。
- 白名单支持单个 IPv4、IPv6 地址和 CIDR 网段，始终优先放行，并可在应用内封禁、手动同步和自动封禁前统一生效。
- IP 地理位置复用现有 `IpGeoCell` 数据接口。
- 默认模型更新为 GPT `gpt-6.3-astra`、Claude `claude-opus-5-6`，Antigravity 使用 Gemini `gemini-4-carbon`。
- 保留角色权限、多媒体、图片、视频和创作工作区的生产实现。

## 迁移与升级

- 新增迁移 `272_login_ip_allowlist_manual_sync.sql`，为 IP 封禁增加应用封禁与宿主机同步状态，并建立 IP 白名单表和索引。
- 新增迁移需要按生产手册完成独立审核并安装审核清单，再使用 `prepare` 和 `deploy-reviewed` 流程上线。
- 本版本沿用 `v1.5.17` 及历史已完成的渠道验证记录，未发起新的付费模型请求。

## English summary

Sub2API v1.5.18 adds auditable IP protection with admin-prefix login bans, IP and CIDR
allowlisting, manual host synchronization, and IP geolocation reuse. It updates the
default GPT, Claude, and Antigravity Gemini models while preserving the production
role, multimedia, and creative workspace implementation. Migration
`272_login_ip_allowlist_manual_sync.sql` separates application blocking from host
synchronization and creates the IP allowlist table. The release reuses recorded
channel verification evidence and makes no new paid model requests.
