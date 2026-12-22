# Sub2API 项目规则

## 生产操作前必读

- 只要任务涉及发布、生产配置、故障排查或回滚，先读 [中文发布手册](deploy/new-production/RELEASE_CN.md) 和 [主机运行手册](deploy/new-production/OPERATIONS.md)。若存在 `docs-local/PRODUCTION.md`，还必须读取其中的本机授权、SSH 和验收要求；关联工作树可在主工作树查找该文件。仓库本身不授予生产权限。
- 目标是 `ccfwwm/sub2api-private` 的 `origin/main`，不是 `upstream` 或 `public-fork`。该仓库、Release 和镜像公开。不得提交本机授权文件、凭据、生产日志、备份或环境配置。
- **常规发布只走 GitHub Actions 蓝绿流程。禁止直接停止、重启、删除、重建生产容器，禁止手动切 Nginx、替换二进制、运行安装脚本或手工改库。** 不要将 README 中的自托管安装命令、旧版管理脚本或历史发布记录当成生产操作指令。
- 状态查询只读；提交、发布和生产切换是不同操作。未获上线授权只报告状态或停在暂存。排查 502 先核对入口、回环健康、版本、作业阶段和停止事件，不能用重启试错。
- `release.yml` 成功默认只完成 `stage`。获准上线后，通过 `deploy-production.yml` 操作：迁移清单完全相同用 `deploy`；新增迁移先独立审核、安装主机审核清单，再 `prepare` 成功后 `deploy-reviewed`。历史迁移漂移、CI 失败或已有作业未结束时停止，不能绕过检查或重复提交。
- 只有作业成功、目标版本与健康检查一致、旧实例排空且有可用回滚回执，才能报告部署完成。回滚使用成功部署的主机作业 ID，不是 Actions run ID。
