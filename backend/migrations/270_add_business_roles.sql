-- 手工授权继续使用 user_allowed_groups。自动授权按有效角色实时计算，避免历史数据回填。
ALTER TABLE users
    ADD COLUMN IF NOT EXISTS business_roles jsonb NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS business_role_expiries jsonb NOT NULL DEFAULT '{}'::jsonb,
    ADD COLUMN IF NOT EXISTS group_grant_expiries jsonb NOT NULL DEFAULT '{}'::jsonb,
    ADD COLUMN IF NOT EXISTS registration_project varchar(64) NOT NULL DEFAULT '';

ALTER TABLE groups
    ADD COLUMN IF NOT EXISTS free_group boolean NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS business_roles jsonb NOT NULL DEFAULT '[]'::jsonb;
