package loginprotection

import (
	"context"
	"database/sql"
	"net/netip"
	"os"
	"testing"
	"time"

	"github.com/lib/pq"
	"github.com/stretchr/testify/require"

	"github.com/Wei-Shaw/sub2api/migrations"
)

func TestPostgresBanTransitions(t *testing.T) {
	dsn := os.Getenv("SUB2API_LOGIN_TEST_DSN")
	if dsn == "" {
		t.Skip("SUB2API_LOGIN_TEST_DSN must point to an empty disposable PostgreSQL database")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	defer func() { _ = db.Close() }()
	_, err = db.ExecContext(ctx, `CREATE TABLE users (email text NOT NULL, deleted_at timestamptz);
		CREATE TABLE settings (key text PRIMARY KEY, value text NOT NULL, updated_at timestamptz NOT NULL DEFAULT now());
		INSERT INTO settings (key,value) VALUES ('example', 'plain text');`)
	require.NoError(t, err)
	for _, name := range []string{"264_login_protection.sql", "272_login_ip_allowlist_manual_sync.sql"} {
		migration, readErr := migrations.FS.ReadFile(name)
		require.NoError(t, readErr)
		for i := 0; i < 2; i++ {
			_, err = db.ExecContext(ctx, string(migration))
			require.NoError(t, err)
		}
	}
	store := NewStore(db)
	settings := DefaultSettings()
	settings.AutoBanEnabled = true
	_, err = db.ExecContext(ctx, "INSERT INTO users (email) VALUES (E'\\tAdmin-legacy@example.net')")
	require.NoError(t, err)
	require.ErrorIs(t, store.SaveSettings(ctx, settings), ErrReservedEmailInUse)
	_, err = db.ExecContext(ctx, "UPDATE users SET email='normal@example.net'")
	require.NoError(t, err)
	require.NoError(t, store.SaveSettings(ctx, settings))
	_, err = db.ExecContext(ctx, "UPDATE users SET email='Admin-new@example.net'")
	var pgErr *pq.Error
	require.ErrorAs(t, err, &pgErr)
	require.Equal(t, "users_reserved_login_email", pgErr.Constraint)

	listener := pq.NewListener(dsn, time.Second, time.Second, nil)
	defer func() { _ = listener.Close() }()
	require.NoError(t, listener.Listen(NotifyChannel))
	ip := netip.MustParseAddr("2001:db8:1234::10")
	event := func() {
		t.Helper()
		select {
		case notice := <-listener.Notify:
			require.NotNil(t, notice)
			require.Equal(t, ip.String(), notice.Extra)
		case <-time.After(3 * time.Second):
			t.Fatal("no notification for login ban")
		}
	}

	// Allowlist entries accept individual IPv4/IPv6 addresses and CIDR ranges.
	// They prevent automatic application bans and make an existing synchronized
	// ban enter the host-side removal queue.
	allowlistedIPv4, err := store.AddAllowlist(ctx, "198.51.100.0/24", "test IPv4 range")
	require.NoError(t, err)
	require.Equal(t, "198.51.100.0/24", allowlistedIPv4.Network)
	blocked, err := store.BanReservedLogin(ctx, netip.MustParseAddr("198.51.100.42"))
	require.NoError(t, err)
	require.False(t, blocked)
	_, err = store.BanByIP(ctx, "198.51.100.42")
	require.ErrorIs(t, err, sql.ErrNoRows)
	require.NoError(t, store.DeleteAllowlist(ctx, allowlistedIPv4.ID))

	allowlistedIPv6, err := store.AddAllowlist(ctx, "2001:db8:abcd::/48", "test IPv6 range")
	require.NoError(t, err)
	blocked, err = store.BanReservedLogin(ctx, netip.MustParseAddr("2001:db8:abcd::42"))
	require.NoError(t, err)
	require.False(t, blocked)
	require.NoError(t, store.DeleteAllowlist(ctx, allowlistedIPv6.ID))

	allowlistedExisting, err := store.AddAllowlist(ctx, "203.0.113.0/24", "remove synchronized ban")
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `ALTER TABLE login_ip_bans DISABLE TRIGGER login_ip_ban_notice;
		INSERT INTO login_ip_bans
		(ip, active, sync_requested, reason, firewall_status, nginx_status)
		VALUES ('203.0.113.10'::inet, true, true, 'fixture', 'applied', 'applied');
		ALTER TABLE login_ip_bans ENABLE TRIGGER login_ip_ban_notice;`)
	require.NoError(t, err)
	_, err = store.AddAllowlist(ctx, "203.0.113.0/24", "duplicate should fail")
	require.Error(t, err)
	require.NoError(t, store.DeleteAllowlist(ctx, allowlistedExisting.ID))

	allowlistedExisting, err = store.AddAllowlist(ctx, "203.0.113.0/24", "remove synchronized ban")
	require.NoError(t, err)
	event()
	removed, err := store.BanByIP(ctx, "203.0.113.10")
	require.NoError(t, err)
	require.False(t, removed.Active)
	require.True(t, removed.SyncRequested)
	require.Equal(t, "pending", removed.FirewallStatus)
	require.Equal(t, "pending", removed.NginxStatus)
	require.NoError(t, store.DeleteAllowlist(ctx, allowlistedExisting.ID))

	// A stored active ban is still ignored by application checks while its IP
	// is allowlisted.
	allowlistedSingle, err := store.AddAllowlist(ctx, "192.0.2.10", "single address")
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `ALTER TABLE login_ip_bans DISABLE TRIGGER login_ip_ban_notice;
		INSERT INTO login_ip_bans
		(ip, active, sync_requested, reason, firewall_status, nginx_status)
		VALUES ('192.0.2.10'::inet, true, false, 'fixture', 'not_requested', 'not_requested');
		ALTER TABLE login_ip_bans ENABLE TRIGGER login_ip_ban_notice;`)
	require.NoError(t, err)
	blocked, err = store.Blocked(ctx, netip.MustParseAddr("192.0.2.10"))
	require.NoError(t, err)
	require.False(t, blocked)
	require.NoError(t, store.DeleteAllowlist(ctx, allowlistedSingle.ID))

	yes, err := store.BanReservedLogin(ctx, ip)
	require.NoError(t, err)
	require.True(t, yes)
	automatic, err := store.BanByIP(ctx, ip.String())
	require.NoError(t, err)
	require.False(t, automatic.SyncRequested)
	require.Equal(t, "not_requested", automatic.FirewallStatus)
	require.Equal(t, "not_requested", automatic.NginxStatus)
	select {
	case notice := <-listener.Notify:
		t.Fatalf("unexpected host synchronization notification for automatic ban: %v", notice)
	case <-time.After(150 * time.Millisecond):
	}
	yes, err = store.Resync(ctx, ip, automatic.Revision)
	require.NoError(t, err)
	require.True(t, yes)
	event()
	yes, err = store.BanReservedLogin(ctx, ip)
	require.NoError(t, err)
	require.False(t, yes)
	initial, err := store.BanByIP(ctx, ip.String())
	require.NoError(t, err)
	require.EqualValues(t, 1, initial.Revision)
	require.True(t, initial.Active)
	require.NoError(t, store.Acknowledge(ctx, initial, "applied", "failed"))
	outstanding, err := store.OutstandingAfter(ctx, "", 10)
	require.NoError(t, err)
	require.Len(t, outstanding, 1)
	yes, err = store.Unban(ctx, ip, initial.Revision)
	require.NoError(t, err)
	require.True(t, yes)
	event()
	require.NoError(t, store.Acknowledge(ctx, initial, "applied", "applied"))
	unban, err := store.BanByIP(ctx, ip.String())
	require.NoError(t, err)
	require.False(t, unban.Active)
	require.Equal(t, "pending", unban.NginxStatus)
	yes, err = store.BanReservedLogin(ctx, ip)
	require.NoError(t, err)
	require.True(t, yes)
	event()

	_, err = db.ExecContext(ctx, `ALTER TABLE login_ip_bans DISABLE TRIGGER login_ip_ban_notice;
		INSERT INTO login_ip_bans (ip, active, reason, firewall_status, nginx_status)
		SELECT ('11.0.0.0'::inet + n), true, 'fixture', 'applied', 'applied' FROM generate_series(1, 5000) AS n;
		ALTER TABLE login_ip_bans ENABLE TRIGGER login_ip_ban_notice;`)
	require.NoError(t, err)
	outstanding, err = store.OutstandingAfter(ctx, "", 128)
	require.NoError(t, err)
	require.Len(t, outstanding, 1)
	require.Equal(t, ip.String(), outstanding[0].IP)
	items, summary, err := store.List(ctx, 1, 20)
	require.NoError(t, err)
	require.Equal(t, BanSummary{Total: 5001, Outstanding: 1}, summary)
	require.Len(t, items, 20)
	_, err = db.ExecContext(ctx, "UPDATE login_ip_bans SET updated_at = now()-interval '2 minutes' WHERE ip=$1", ip.String())
	require.NoError(t, err)
	_, summary, err = store.List(ctx, 2, 20)
	require.NoError(t, err)
	require.Equal(t, 1, summary.Delayed)
	current, err := store.BanByIP(ctx, ip.String())
	require.NoError(t, err)
	require.NoError(t, store.Acknowledge(ctx, current, "applied", "failed"))
	_, summary, err = store.List(ctx, 2, 20)
	require.NoError(t, err)
	require.Equal(t, BanSummary{Total: 5001, Outstanding: 1, Failed: 1}, summary)
	retried, err := store.RetryOutstanding(ctx)
	require.NoError(t, err)
	require.EqualValues(t, 1, retried)
	event()
	yes, err = store.Unban(ctx, ip, current.Revision)
	require.NoError(t, err)
	require.False(t, yes)
	yes, err = store.Unban(ctx, ip, 0)
	require.NoError(t, err)
	require.True(t, yes)
	event()
	yes, err = store.Resync(ctx, ip, initial.Revision)
	require.NoError(t, err)
	require.False(t, yes)
	current, err = store.BanByIP(ctx, ip.String())
	require.NoError(t, err)
	yes, err = store.Resync(ctx, ip, current.Revision)
	require.NoError(t, err)
	require.True(t, yes)
	event()
	current, err = store.BanByIP(ctx, ip.String())
	require.NoError(t, err)
	require.False(t, current.Active)
	require.NoError(t, store.Acknowledge(ctx, current, "applied", "applied"))
	_, summary, err = store.List(ctx, 1, 20)
	require.NoError(t, err)
	require.Equal(t, BanSummary{Total: 5001}, summary)
}
