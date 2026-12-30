-- Separate application blocking from host firewall/Nginx synchronization.
-- New automatic admin-prefix bans block the application immediately and wait
-- for an administrator to request host synchronization.
ALTER TABLE login_ip_bans
    ADD COLUMN IF NOT EXISTS sync_requested BOOLEAN NOT NULL DEFAULT false;

ALTER TABLE login_ip_bans
    ALTER COLUMN firewall_status SET DEFAULT 'not_requested',
    ALTER COLUMN nginx_status SET DEFAULT 'not_requested';

ALTER TABLE login_ip_bans
    DROP CONSTRAINT IF EXISTS login_ip_bans_firewall_status_check,
    DROP CONSTRAINT IF EXISTS login_ip_bans_nginx_status_check;

ALTER TABLE login_ip_bans
    ADD CONSTRAINT login_ip_bans_firewall_status_check
        CHECK (firewall_status IN ('not_requested', 'pending', 'applied', 'failed')),
    ADD CONSTRAINT login_ip_bans_nginx_status_check
        CHECK (nginx_status IN ('not_requested', 'pending', 'applied', 'failed'));

-- Existing rows were created under the old automatic synchronization model.
-- Preserve their host synchronization relationship during the transition.
UPDATE login_ip_bans
SET sync_requested = true
WHERE firewall_status <> 'not_requested'
   OR nginx_status <> 'not_requested';

DROP INDEX IF EXISTS login_ip_bans_outstanding_ip_idx;
CREATE INDEX IF NOT EXISTS login_ip_bans_outstanding_ip_idx ON login_ip_bans (ip)
    WHERE sync_requested AND (firewall_status <> 'applied' OR nginx_status <> 'applied');

CREATE TABLE IF NOT EXISTS login_ip_allowlist (
    id BIGSERIAL PRIMARY KEY,
    network CIDR NOT NULL UNIQUE,
    label TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS login_ip_allowlist_network_idx
    ON login_ip_allowlist USING gist (network inet_ops);

-- Automatic application-only bans must not wake the host synchronizer. A
-- notification is emitted only after an administrator explicitly requests
-- firewall/Nginx synchronization.
CREATE OR REPLACE FUNCTION notify_login_ip_ban() RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.sync_requested THEN
        PERFORM pg_notify('sub2api_login_ip_ban', host(NEW.ip));
    END IF;
    RETURN NEW;
END;
$$;
