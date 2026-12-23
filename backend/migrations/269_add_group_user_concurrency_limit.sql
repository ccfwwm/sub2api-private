-- 分组级每用户并发上限。
-- 0 表示不限制。仅新增 groups 字段，不修改现有用户并发或用户数据。
ALTER TABLE groups
    ADD COLUMN IF NOT EXISTS user_concurrency_limit integer NOT NULL DEFAULT 0;

COMMENT ON COLUMN groups.user_concurrency_limit IS
    '分组内每用户并发上限；0 表示不限制；与用户级并发同时生效时取较小值。';

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'groups_user_concurrency_limit_nonnegative'
    ) THEN
        ALTER TABLE groups
            ADD CONSTRAINT groups_user_concurrency_limit_nonnegative
            CHECK (user_concurrency_limit >= 0);
    END IF;
END $$;

-- 仅启用分组并发时查询未结算的异步任务。
CREATE INDEX IF NOT EXISTS media_tasks_active_user_group
    ON media_tasks(user_id, group_id) WHERE settlement_state IN ('held', 'pending_usage');
