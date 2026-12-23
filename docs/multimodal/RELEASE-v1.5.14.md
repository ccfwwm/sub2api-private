# Sub2API v1.5.14

本版本聚焦多项目统一身份、业务角色授权和分组级用户并发控制。

## 主要变更

- 新增业务角色和项目注册来源字段，支持一个用户拥有多个业务角色。
- 新增项目注册规则，可按项目、来源、已验证邮箱域名、用户属性和优先级自动授予角色。
- 分组可绑定多个业务角色，角色授予的分组会随角色有效期自动生效和撤销。管理员手工授权保持独立。
- 角色控制分组访问权限。特价沿用分组倍率，用户专属倍率优先，媒体独立倍率规则保持不变。
- 新增分组级每用户并发限制。`0` 表示不限制，限制只对新请求生效，不修改既有用户并发或注册默认并发。
- 文本、流式、WebSocket、Live、异步媒体路径统一执行并发与计费规则。
- 管理端补充业务角色、项目规则和分组级每用户并发限制配置。
- 沿用已有渠道验证记录，本版本没有新增付费模型请求。

## 迁移

- `269_add_group_user_concurrency_limit.sql`
- `270_add_business_roles.sql`

新增迁移需要按生产手册使用独立审核后的 `prepare` 和 `deploy-reviewed` 流程。

## English summary

Sub2API v1.5.14 adds project-aware business roles, automatic project admission, role-bound groups and per-user concurrency limits at group level. Discounts use existing group and user-specific rates. Existing user concurrency defaults remain unchanged. The release reuses the recorded channel verification evidence and makes no new paid model requests.
