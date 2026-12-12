-- Installed inert. Only the server-side importer provisions groups and identities.
ALTER TABLE media_artifacts ADD COLUMN IF NOT EXISTS gptimage_url text;

CREATE TABLE IF NOT EXISTS gptimage_tasks (
    task_id text PRIMARY KEY REFERENCES media_tasks(id) ON DELETE CASCADE,
    public_id text NOT NULL UNIQUE,
    response_format text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS gptimage_groups (
    tier smallint PRIMARY KEY CHECK (tier IN (4,40)),
    group_id bigint NOT NULL UNIQUE REFERENCES groups(id)
);

CREATE TABLE IF NOT EXISTS gptimage_keys (
    source_key_id text PRIMARY KEY,
    source_user_id text NOT NULL,
    source_group text NOT NULL,
    api_key_id bigint NOT NULL UNIQUE REFERENCES api_keys(id),
    user_id bigint NOT NULL REFERENCES users(id),
    group_id bigint NOT NULL REFERENCES gptimage_groups(group_id),
    digest_only boolean NOT NULL,
    source_quota_cents bigint NOT NULL,
    source_used_cents bigint NOT NULL,
    display_used_cents bigint,
    legacy_request_hashes jsonb NOT NULL DEFAULT '[]'::jsonb,
    activated_at timestamptz,
    imported_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS gptimage_accounts (
    source_name text PRIMARY KEY,
    account_id bigint NOT NULL UNIQUE REFERENCES accounts(id),
    group_id bigint NOT NULL REFERENCES gptimage_groups(group_id)
);
