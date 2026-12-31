-- Keep login checks independent of the allowlist while granting the
-- application role the permissions needed to manage it.
DO $$
DECLARE
    app_role name;
    allowlist_sequence regclass;
BEGIN
    SELECT pg_get_userbyid(relowner)
      INTO app_role
      FROM pg_class
     WHERE oid = 'login_ip_bans'::regclass;
    IF app_role IS NULL THEN
        RAISE EXCEPTION 'login_ip_bans owner is required to grant login allowlist access';
    END IF;

    allowlist_sequence := pg_get_serial_sequence('login_ip_allowlist', 'id')::regclass;
    IF allowlist_sequence IS NULL THEN
        RAISE EXCEPTION 'login_ip_allowlist id sequence is required';
    END IF;

    EXECUTE format('GRANT SELECT, INSERT, DELETE ON TABLE %s TO %I', 'login_ip_allowlist'::regclass, app_role);
    EXECUTE format('GRANT USAGE ON SEQUENCE %s TO %I', allowlist_sequence, app_role);
END;
$$;

-- Completed historical unbans have no outstanding host work. Clear their
-- sticky request bit so a later application-only reban stays application-only.
UPDATE login_ip_bans
   SET sync_requested = false
 WHERE sync_requested
   AND NOT active
   AND firewall_status = 'applied'
   AND nginx_status = 'applied';

-- The host agent has column-level permission for these two acknowledgements,
-- but must not need UPDATE permission on sync_requested.
CREATE OR REPLACE FUNCTION clear_completed_login_ip_unban_sync_request()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    IF OLD.sync_requested
       AND NOT NEW.active
       AND NEW.firewall_status = 'applied'
       AND NEW.nginx_status = 'applied' THEN
        NEW.sync_requested := false;
    END IF;
    RETURN NEW;
END;
$$;

DROP TRIGGER IF EXISTS login_ip_ban_clear_completed_unban ON login_ip_bans;
CREATE TRIGGER login_ip_ban_clear_completed_unban
    BEFORE UPDATE OF firewall_status, nginx_status ON login_ip_bans
    FOR EACH ROW EXECUTE FUNCTION clear_completed_login_ip_unban_sync_request();
