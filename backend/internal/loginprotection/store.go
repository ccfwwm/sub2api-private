package loginprotection

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"strings"
	"sync"
	"time"
)

const (
	SettingsKey   = "login_protection"
	NotifyChannel = "sub2api_login_ip_ban"
)

var ErrReservedEmailInUse = errors.New("an existing account uses the reserved email prefix")

type Settings struct {
	CooldownEnabled     bool  `json:"cooldown_enabled"`
	AutoBanEnabled      bool  `json:"auto_ban_enabled"`
	FailureThreshold    int   `json:"failure_threshold"`
	FailureRetentionMin int   `json:"failure_retention_minutes"`
	CooldownMinutes     []int `json:"cooldown_minutes"`
	ResetIdleMin        int   `json:"reset_idle_minutes"`
}

func DefaultSettings() Settings {
	return Settings{
		FailureThreshold: 3, FailureRetentionMin: 1440,
		CooldownMinutes: []int{5, 60, 360, 1440}, ResetIdleMin: 10080,
	}
}

func (s Settings) Validate() error {
	const maxMinutes = 90 * 24 * 60
	if s.FailureThreshold < 1 || s.FailureThreshold > 20 {
		return fmt.Errorf("failure threshold must be between 1 and 20")
	}
	if s.FailureRetentionMin < 1 || s.FailureRetentionMin > maxMinutes || s.ResetIdleMin < 1 || s.ResetIdleMin > maxMinutes {
		return fmt.Errorf("retention and reset intervals must be between 1 minute and 90 days")
	}
	if len(s.CooldownMinutes) < 1 || len(s.CooldownMinutes) > 10 {
		return fmt.Errorf("configure between 1 and 10 cooldown tiers")
	}
	previous := 0
	for _, minutes := range s.CooldownMinutes {
		if minutes <= previous || minutes > maxMinutes {
			return fmt.Errorf("cooldown tiers must increase strictly and be at most 90 days")
		}
		previous = minutes
	}
	return nil
}

func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func ReservedEmail(email string) bool {
	return strings.HasPrefix(NormalizeEmail(email), "admin")
}

type Store struct {
	db *sql.DB

	settingsMu sync.Mutex
	settings   Settings
	freshUntil time.Time
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) Settings(ctx context.Context) (Settings, error) {
	s.settingsMu.Lock()
	defer s.settingsMu.Unlock()
	if time.Now().Before(s.freshUntil) {
		return s.settings, nil
	}
	var raw []byte
	err := s.db.QueryRowContext(ctx, "SELECT value FROM settings WHERE key = $1", SettingsKey).Scan(&raw)
	settings := DefaultSettings()
	if err == nil {
		if err = json.Unmarshal(raw, &settings); err != nil {
			return Settings{}, err
		}
		if err = settings.Validate(); err != nil {
			return Settings{}, err
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return Settings{}, err
	}
	s.settings, s.freshUntil = settings, time.Now().Add(3*time.Second)
	return settings, nil
}

func (s *Store) SaveSettings(ctx context.Context, settings Settings) error {
	if err := settings.Validate(); err != nil {
		return err
	}
	raw, err := json.Marshal(settings)
	if err != nil {
		return err
	}
	s.settingsMu.Lock()
	defer s.settingsMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(13327, 264)"); err != nil {
		return err
	}
	if settings.AutoBanEnabled {
		var conflicts bool
		err = tx.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM users WHERE deleted_at IS NULL AND email ~* '^[[:space:]]*admin')").Scan(&conflicts)
		if err != nil {
			return err
		}
		if conflicts {
			return ErrReservedEmailInUse
		}
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO settings (key, value) VALUES ($1, $2)
		ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = now()`, SettingsKey, string(raw))
	if err != nil {
		return err
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	s.settings, s.freshUntil = settings, time.Now().Add(3*time.Second)
	return nil
}

type Ban struct {
	IP             string    `json:"ip"`
	Active         bool      `json:"active"`
	SyncRequested  bool      `json:"sync_requested"`
	Reason         string    `json:"reason"`
	BannedAt       time.Time `json:"banned_at"`
	UpdatedAt      time.Time `json:"updated_at"`
	Revision       int64     `json:"revision"`
	FirewallStatus string    `json:"firewall_status"`
	NginxStatus    string    `json:"nginx_status"`
}

type AllowlistEntry struct {
	ID        int64     `json:"id"`
	Network   string    `json:"network"`
	Label     string    `json:"label"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

const outstanding = "sync_requested AND (firewall_status <> 'applied' OR nginx_status <> 'applied')"
const banFields = "host(ip), active, sync_requested, reason, banned_at, updated_at, revision, firewall_status, nginx_status"
const enqueue = "revision = login_ip_bans.revision + 1, sync_requested = true, firewall_status = 'pending', nginx_status = 'pending', updated_at = now()"
const notRequested = "firewall_status = 'not_requested', nginx_status = 'not_requested'"

func scanBan(row interface{ Scan(...any) error }) (Ban, error) {
	var b Ban
	err := row.Scan(&b.IP, &b.Active, &b.SyncRequested, &b.Reason, &b.BannedAt, &b.UpdatedAt, &b.Revision, &b.FirewallStatus, &b.NginxStatus)
	return b, err
}

func NormalizeNetwork(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if addr, err := netip.ParseAddr(raw); err == nil && addr.Zone() == "" {
		return netip.PrefixFrom(addr.Unmap(), addr.Unmap().BitLen()).String(), nil
	}
	prefix, err := netip.ParsePrefix(raw)
	if err != nil || prefix.Addr().Zone() != "" || prefix.Addr().Is4In6() {
		return "", fmt.Errorf("invalid IP or CIDR network")
	}
	return prefix.Masked().String(), nil
}

func (s *Store) IsAllowlisted(ctx context.Context, ip netip.Addr) (bool, error) {
	var allowed bool
	err := s.db.QueryRowContext(ctx, `SELECT EXISTS (
		SELECT 1 FROM login_ip_allowlist WHERE $1::inet <<= network
	)`, ip.Unmap().String()).Scan(&allowed)
	return allowed, err
}

func (s *Store) ListAllowlist(ctx context.Context) ([]AllowlistEntry, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, network::text, label, created_at, updated_at
		FROM login_ip_allowlist ORDER BY network, id`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	items := make([]AllowlistEntry, 0)
	for rows.Next() {
		var item AllowlistEntry
		if err := rows.Scan(&item.ID, &item.Network, &item.Label, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) AddAllowlist(ctx context.Context, network, label string) (AllowlistEntry, error) {
	normalized, err := NormalizeNetwork(network)
	if err != nil {
		return AllowlistEntry{}, err
	}
	label = strings.TrimSpace(label)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return AllowlistEntry{}, err
	}
	defer func() { _ = tx.Rollback() }()
	var item AllowlistEntry
	err = tx.QueryRowContext(ctx, `INSERT INTO login_ip_allowlist (network, label)
		VALUES ($1::cidr, $2)
		RETURNING id, network::text, label, created_at, updated_at`, normalized, label).
		Scan(&item.ID, &item.Network, &item.Label, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		return AllowlistEntry{}, err
	}
	_, err = tx.ExecContext(ctx, `UPDATE login_ip_bans
		SET active = false,
			revision = revision + 1,
			firewall_status = CASE WHEN sync_requested THEN 'pending' ELSE firewall_status END,
			nginx_status = CASE WHEN sync_requested THEN 'pending' ELSE nginx_status END,
			updated_at = now()
		WHERE ip <<= $1::cidr AND active`, normalized)
	if err != nil {
		return AllowlistEntry{}, err
	}
	if err := tx.Commit(); err != nil {
		return AllowlistEntry{}, err
	}
	return item, nil
}

func (s *Store) DeleteAllowlist(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM login_ip_allowlist WHERE id = $1", id)
	return err
}

func (s *Store) BanReservedLogin(ctx context.Context, ip netip.Addr) (bool, error) {
	result, err := s.db.ExecContext(ctx, `INSERT INTO login_ip_bans (ip, active, reason)
		SELECT $1::inet, true, 'reserved_email_prefix'
		WHERE (SELECT value FROM settings WHERE key = $2)::jsonb->'auto_ban_enabled' = 'true'::jsonb
		  AND NOT EXISTS (SELECT 1 FROM login_ip_allowlist WHERE $1::inet <<= network)
		  AND NOT EXISTS (SELECT 1 FROM login_ip_bans WHERE ip = $1::inet AND active)
		ON CONFLICT (ip) DO UPDATE SET active = true, banned_at = now(),
			sync_requested = login_ip_bans.sync_requested,
			firewall_status = CASE WHEN login_ip_bans.sync_requested THEN 'pending' ELSE 'not_requested' END,
			nginx_status = CASE WHEN login_ip_bans.sync_requested THEN 'pending' ELSE 'not_requested' END,
			revision = login_ip_bans.revision + 1, updated_at = now()
		WHERE NOT login_ip_bans.active
		  AND NOT EXISTS (SELECT 1 FROM login_ip_allowlist WHERE $1::inet <<= network)`, ip.String(), SettingsKey)
	return changed(result, err)
}

func (s *Store) Blocked(ctx context.Context, ip netip.Addr) (bool, error) {
	allowed, err := s.IsAllowlisted(ctx, ip)
	if err != nil {
		return false, err
	}
	if allowed {
		return false, nil
	}
	var active bool
	err = s.db.QueryRowContext(ctx, "SELECT active FROM login_ip_bans WHERE ip = $1::inet", ip.String()).Scan(&active)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return active, err
}

func (s *Store) Unban(ctx context.Context, ip netip.Addr, revision int64) (bool, error) {
	result, err := s.db.ExecContext(ctx, `UPDATE login_ip_bans SET active = false,
		revision = revision + 1,
		firewall_status = CASE WHEN sync_requested THEN 'pending' ELSE 'not_requested' END,
		nginx_status = CASE WHEN sync_requested THEN 'pending' ELSE 'not_requested' END,
		updated_at = now()
		WHERE ip = $1::inet AND active AND ($2::bigint = 0 OR revision = $2)`, ip.String(), revision)
	return changed(result, err)
}

func (s *Store) Resync(ctx context.Context, ip netip.Addr, revision int64) (bool, error) {
	result, err := s.db.ExecContext(ctx, "UPDATE login_ip_bans SET "+enqueue+" WHERE ip = $1::inet AND NOT EXISTS (SELECT 1 FROM login_ip_allowlist WHERE $1::inet <<= network) AND ($2::bigint = 0 OR revision = $2)", ip.String(), revision)
	return changed(result, err)
}

func (s *Store) RetryOutstanding(ctx context.Context) (int64, error) {
	result, err := s.db.ExecContext(ctx, "UPDATE login_ip_bans SET "+enqueue+" WHERE "+outstanding)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

func changed(result sql.Result, err error) (bool, error) {
	if err != nil {
		return false, err
	}
	count, err := result.RowsAffected()
	return count != 0, err
}

type BanSummary struct {
	Total       int `json:"total"`
	Outstanding int `json:"outstanding"`
	Failed      int `json:"failed"`
	Delayed     int `json:"delayed"`
}

func (s *Store) List(ctx context.Context, page, pageSize int) ([]Ban, BanSummary, error) {
	var summary BanSummary
	err := s.db.QueryRowContext(ctx, `SELECT count(*),
		count(*) FILTER (WHERE `+outstanding+`),
		count(*) FILTER (WHERE sync_requested AND (firewall_status = 'failed' OR nginx_status = 'failed')),
		count(*) FILTER (WHERE sync_requested AND (firewall_status = 'pending' OR nginx_status = 'pending')
			AND updated_at < now() - interval '60 seconds')
		FROM login_ip_bans`).Scan(&summary.Total, &summary.Outstanding, &summary.Failed, &summary.Delayed)
	if err != nil {
		return nil, BanSummary{}, err
	}
	bans, err := s.queryBans(ctx, "SELECT "+banFields+" FROM login_ip_bans ORDER BY updated_at DESC, ip LIMIT $1 OFFSET $2", pageSize, (page-1)*pageSize)
	return bans, summary, err
}

func (s *Store) BanByIP(ctx context.Context, ip string) (Ban, error) {
	return scanBan(s.db.QueryRowContext(ctx, "SELECT "+banFields+" FROM login_ip_bans WHERE ip = $1::inet", ip))
}

func (s *Store) OutstandingAfter(ctx context.Context, after string, limit int) ([]Ban, error) {
	if after == "" {
		return s.queryBans(ctx, "SELECT "+banFields+" FROM login_ip_bans WHERE "+outstanding+" ORDER BY ip LIMIT $1", limit)
	}
	return s.queryBans(ctx, "SELECT "+banFields+" FROM login_ip_bans WHERE "+outstanding+" AND ip > $1::inet ORDER BY ip LIMIT $2", after, limit)
}

func (s *Store) queryBans(ctx context.Context, query string, args ...any) ([]Ban, error) {
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	bans := make([]Ban, 0)
	for rows.Next() {
		b, err := scanBan(rows)
		if err != nil {
			return nil, err
		}
		bans = append(bans, b)
	}
	return bans, rows.Err()
}

func (s *Store) Acknowledge(ctx context.Context, ban Ban, firewall, nginx string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE login_ip_bans SET firewall_status = $3, nginx_status = $4,
		sync_requested = CASE WHEN NOT active AND $3 = 'applied' AND $4 = 'applied' THEN false ELSE sync_requested END
		WHERE ip = $1::inet AND revision = $2`, ban.IP, ban.Revision, firewall, nginx)
	return err
}
