CREATE TABLE IF NOT EXISTS login_ip_bans (
    ip INET PRIMARY KEY CHECK (masklen(ip) = CASE family(ip) WHEN 4 THEN 32 ELSE 128 END),
    active BOOLEAN NOT NULL,
    reason TEXT NOT NULL,
    banned_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    revision BIGINT NOT NULL DEFAULT 1,
    firewall_status TEXT NOT NULL DEFAULT 'pending' CHECK (firewall_status IN ('pending', 'applied', 'failed')),
    nginx_status TEXT NOT NULL DEFAULT 'pending' CHECK (nginx_status IN ('pending', 'applied', 'failed'))
);

CREATE INDEX IF NOT EXISTS login_ip_bans_outstanding_ip_idx ON login_ip_bans (ip)
    WHERE firewall_status <> 'applied' OR nginx_status <> 'applied';
CREATE INDEX IF NOT EXISTS login_ip_bans_updated_ip_idx ON login_ip_bans (updated_at DESC, ip);

CREATE OR REPLACE FUNCTION notify_login_ip_ban() RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    PERFORM pg_notify('sub2api_login_ip_ban', host(NEW.ip));
    RETURN NEW;
END;
$$;

DROP TRIGGER IF EXISTS login_ip_ban_notice ON login_ip_bans;
CREATE TRIGGER login_ip_ban_notice AFTER INSERT OR UPDATE OF revision ON login_ip_bans
    FOR EACH ROW EXECUTE FUNCTION notify_login_ip_ban();

CREATE OR REPLACE FUNCTION guard_reserved_login_email() RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.deleted_at IS NULL AND NEW.email ~* '^[[:space:]]*admin' THEN
        -- Share the enable transaction's lock so an account cannot be created
        -- between its existing-account check and the setting taking effect.
        PERFORM pg_advisory_xact_lock_shared(13327, 264);
        IF (SELECT value FROM settings WHERE key = 'login_protection')::jsonb->'auto_ban_enabled' = 'true'::jsonb THEN
            RAISE EXCEPTION USING ERRCODE = '23514', CONSTRAINT = 'users_reserved_login_email',
                MESSAGE = 'email prefix is reserved by login protection';
        END IF;
    END IF;
    RETURN NEW;
END;
$$;

DROP TRIGGER IF EXISTS users_guard_reserved_login_email ON users;
CREATE TRIGGER users_guard_reserved_login_email BEFORE INSERT OR UPDATE OF email, deleted_at ON users
    FOR EACH ROW EXECUTE FUNCTION guard_reserved_login_email();
