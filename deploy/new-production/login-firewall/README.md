# Sub2API 登录防火墙部署

登录冷却和自动 IP 封禁在升级后默认关闭。现有登录和历史 IP 名单保持原样。管理员在部署验证完成后通过 **系统设置 → 安全与认证 → 登录防护** 启用功能。

## 发布与迁移

1. 使用从当前生产版本构建、包含迁移 `264_login_protection.sql` 的正式稳定发布。按现有生产网关流程核对发布标签、镜像提交和迁移清单。
2. 独立安装经过审查的 `reviewed_upgrade.py` 于生产网关目录。将本次获准的正式版本号写入同目录由 root 独占写入的 `login-firewall-release`。发布归档无法更改此授权。迁移限定到固定文件及 SHA-256。
3. 通过网关运行准备模式。保留备份恢复、候选版和回滚版的克隆启动、迁移清单以及受保护表指纹的验证结果。正常发布时应用同一密封 SQL 并保留迁移回执。

## 宿主机联动

1. 用与应用发布相同的源码构建 `backend/cmd/login-firewall`（`GOOS=linux`、`CGO_ENABLED=0`，架构与宿主机一致）。将二进制和附带的 systemd 单元安装到其规定位置。
2. 给监听进程配置独立 PostgreSQL 登录角色。授予连接权限、`public` 架构访问、`SELECT ON login_ip_bans` 和 `UPDATE (firewall_status, nginx_status) ON login_ip_bans`。让进程通过 PostgreSQL 的私有 Docker 网络地址连接。将 DSN 存放在仅 root 可读的 `/etc/sub2api-login-firewall.env`，变量名为 `SUB2API_LOGIN_FIREWALL_DSN`。使用有限连接超时。数据库端口继续留在私有网络。
3. 在应用环境设置 `SERVER_TRUSTED_PROXIES` 为应用实际看到的 Nginx 连接地址。Nginx 仅接受已配置可信代理传入的真实 IP，并覆盖转发给应用的 `X-Forwarded-For`。应用与宿主机的 `SUB2API_LOGIN_PROTECTED_CIDRS` 填入源站和实际可信代理公网出口、Cloudflare 的受信任网段，使用逗号分隔。应用容器端口保持绑定回环。
4. 首次创建 root 所有的 `/var/lib/sub2api-login-firewall` 与空的 `banned.geo`。保留已有文件。将 `http.conf` 加入 Nginx 的 `http` 层，将 `server.conf` 加入 Sub2API 线上虚拟主机。通过 `nginx -t` 后平滑重载，再启动并启用 `sub2api-login-firewall.service`。主机必须提供 `nft`、`nginx`、`systemctl`。
5. 在隔离环境验证正常登录、伪造代理头、永久封禁和解封。查看独立的 `inet sub2api_login` nftables 表与应用后台的两项同步状态。确认生产监听连接健康后开启配置。

`nftables` 的规则覆盖宿主机直连 TCP 80 和 443。Nginx 的真实 IP 拒绝规则仅安装在 Sub2API 虚拟主机。状态文件用于本机重启恢复，服务重连只补读有索引的未确认变更。手动同步按选中的 IP 或待处理记录执行。

## 故障恢复

- 单个入口失败会反映在列表中。修复后在面板同步该 IP 或重试待同步项。后台审计可与宿主机的 `journalctl -u sub2api-login-firewall` 对照。
- 关闭自动封禁可以停止接收新封禁。永久规则须通过解封操作撤销。应用回滚保留新增表和已生效的主机规则。
- 受影响的管理人员可通过既有 SSH 管理入口登录宿主机。由运维在数据库中对相应记录更新 `active = false`、递增 `revision`、置两项同步状态为 `pending`，由同一事件流程解封。
