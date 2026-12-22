package media

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"time"
)

type RuntimeSettings struct {
	Workers     int `json:"workers"`
	Small       int `json:"small_reserved"`
	Recovery    int `json:"recovery_reserved"`
	Submissions int `json:"submissions"`
	Threshold   int `json:"threshold_mib"`
	Budget      int `json:"budget_mib"`
	Transfer    int `json:"transfer"`
	Image       int `json:"image"`
	Probe       int `json:"probe"`
	Retention   int `json:"retention_days"`
}
type RuntimeRecord struct {
	Values  RuntimeSettings   `json:"values"`
	Version int64             `json:"version"`
	Actor   int64             `json:"actor"`
	Updated time.Time         `json:"updated_at"`
	Sources map[string]string `json:"sources,omitempty"`
}
type RuntimeBus interface {
	WatchMedia(context.Context, func())
	NotifyMedia(context.Context)
	ReserveMedia(context.Context, string, int64, int, int) (bool, error)
	ReleaseMedia(context.Context, string) error
}

const runtimeKeyDB = "media_runtime_v1"

func RuntimeDefaults() RuntimeSettings {
	return RuntimeSettings{150, 24, 12, 64, 2, 1024, 32, 32, 32, 7}
}
func environmentRecord() RuntimeRecord {
	record := RuntimeRecord{Values: RuntimeDefaults(), Sources: map[string]string{}}
	cfg := &record.Values
	env := func(field, name string, dest *int, low, high int) {
		value, err := strconv.Atoi(os.Getenv("SUB2API_MEDIA_" + name))
		if err == nil && value >= low && value <= high {
			*dest = value
			record.Sources[field] = "env"
		}
	}
	env("workers", "WORKERS", &cfg.Workers, 1, 256)
	env("submissions", "LARGE_SUBMISSIONS", &cfg.Submissions, 1, 256)
	env("transfer", "TRANSFER_SLOTS", &cfg.Transfer, 1, 256)
	env("probe", "PROBE_SLOTS", &cfg.Probe, 1, 128)
	env("image", "IMAGE_SLOTS", &cfg.Image, 1, 128)
	env("threshold_mib", "LARGE_THRESHOLD_MIB", &cfg.Threshold, 1, 64)
	env("budget_mib", "SUBMISSION_BUDGET_MIB", &cfg.Budget, 128, 8192)
	env("small_reserved", "SMALL_RESERVED", &cfg.Small, 1, 128)
	env("recovery_reserved", "RECOVERY_RESERVED", &cfg.Recovery, 1, 64)
	cfg.fit()
	return record
}
func (cfg *RuntimeSettings) fit() {
	if cfg.Small+cfg.Recovery >= cfg.Workers {
		cfg.Small = cfg.Workers / 6
		cfg.Recovery = cfg.Workers / 12
	}
}
func (cfg RuntimeSettings) valid() bool {
	return cfg.Workers >= 16 && cfg.Workers <= 256 && cfg.Small >= 1 && cfg.Small <= 128 && cfg.Recovery >= 1 && cfg.Recovery <= 64 && cfg.Small+cfg.Recovery < cfg.Workers && cfg.Submissions >= 1 && cfg.Submissions <= 256 && cfg.Threshold >= 1 && cfg.Threshold <= 64 && cfg.Budget >= 128 && cfg.Budget <= 8192 && cfg.Transfer >= 1 && cfg.Transfer <= 256 && cfg.Image >= 1 && cfg.Image <= 128 && cfg.Probe >= 1 && cfg.Probe <= 128 && cfg.Retention >= 1 && cfg.Retention <= 3650
}
func (rt *Runtime) Record() RuntimeRecord {
	rt.mu.Lock()
	defer rt.mu.Unlock()
	return rt.config
}
func (rt *Runtime) apply(record RuntimeRecord) {
	rt.mu.Lock()
	defer rt.mu.Unlock()
	if record.Version < rt.config.Version {
		return
	}
	rt.syncError = false
	if record.Values != rt.config.Values || rt.config.Version != record.Version {
		rt.notifyLocked()
	}
	rt.config = record
}
func (e *Engine) refresh(ctx context.Context) (err error) {
	defer func() {
		if err != nil {
			e.Runtime.mu.Lock()
			e.Runtime.syncError = true
			e.Runtime.mu.Unlock()
		}
	}()
	var raw, days sql.NullString
	if err = e.Store.DB.QueryRowContext(ctx, `SELECT (SELECT value FROM settings WHERE key=$1),(SELECT value FROM settings WHERE key=$2)`, runtimeKeyDB, retentionDaysKey).Scan(&raw, &days); err != nil {
		return err
	}
	record := environmentRecord()
	if e.BackgroundWorkers > 0 && e.BackgroundWorkers <= maxMediaWorkers {
		record.Values.Workers = e.BackgroundWorkers
		record.Values.fit()
	}
	if raw.Valid {
		record = RuntimeRecord{}
		if json.Unmarshal([]byte(raw.String), &record) != nil || !record.Values.valid() || record.Version < 1 {
			return fmt.Errorf("invalid media runtime settings")
		}
	}
	if days.Valid {
		value, parseErr := strconv.Atoi(days.String)
		if parseErr != nil || value < 1 || value > 3650 {
			return fmt.Errorf("invalid media retention")
		}
		record.Values.Retention = value
		if record.Sources != nil {
			record.Sources["retention_days"] = "db"
		}
	}
	e.Runtime.apply(record)
	return nil
}
func (e *Engine) SaveRuntime(ctx context.Context, record RuntimeRecord, actor int64) error {
	if actor <= 0 || !record.Values.valid() {
		return fail(400, "invalid_runtime", "参数超出范围或保留工作位过多")
	}
	tx, err := e.Store.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, runtimeKeyDB); err != nil {
		return err
	}
	var version int64
	if err = tx.QueryRowContext(ctx, `SELECT coalesce((SELECT (value::jsonb->>'version')::bigint FROM settings WHERE key=$1),0)`, runtimeKeyDB).Scan(&version); err != nil {
		return err
	}
	if version != record.Version {
		return fail(409, "version_conflict", "配置已被其他管理员更新，请刷新后重试")
	}
	record = RuntimeRecord{Values: record.Values, Actor: actor, Updated: time.Now().UTC(), Version: version + 1}
	raw, err := json.Marshal(record)
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO settings(key,value,updated_at) VALUES($1,$2,now()),($3,$4,now()) ON CONFLICT(key) DO UPDATE SET value=EXCLUDED.value,updated_at=now()`, runtimeKeyDB, string(raw), retentionDaysKey, strconv.Itoa(record.Values.Retention)); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO settings(key,value,updated_at) VALUES($1,$2,now())`, fmt.Sprintf("media_runtime_history_%020d", record.Version), string(raw)); err != nil {
		return err
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	e.Runtime.apply(record)
	if e.Bus != nil {
		e.Bus.NotifyMedia(ctx)
	}
	return nil
}
func (e *Engine) RuntimeHistory(ctx context.Context) ([]RuntimeRecord, error) {
	rows, err := e.Store.DB.QueryContext(ctx, `SELECT value FROM settings WHERE starts_with(key,'media_runtime_history_') ORDER BY key DESC`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	result := []RuntimeRecord{}
	for rows.Next() {
		var raw string
		var record RuntimeRecord
		if err = rows.Scan(&raw); err != nil {
			return nil, err
		}
		if err = json.Unmarshal([]byte(raw), &record); err != nil {
			return nil, err
		}
		result = append(result, record)
	}
	return result, rows.Err()
}
func (e *Engine) startRuntime() {
	e.Runtime = newRuntime()
	initial := e.Runtime.Record()
	initial.Values.Workers = e.BackgroundWorkers
	initial.Values.fit()
	e.Runtime.apply(initial)
	refresh := func() {
		ctx, cancel := context.WithTimeout(e.ctx, 3*time.Second)
		defer cancel()
		_ = e.refresh(ctx)
	}
	refresh()
	if e.Bus != nil {
		e.wg.Add(1)
		go func() { defer e.wg.Done(); e.Bus.WatchMedia(e.ctx, refresh) }()
	}
	e.wg.Add(1)
	go func() {
		defer e.wg.Done()
		ticker := time.NewTicker(4 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-e.ctx.Done():
				return
			case <-ticker.C:
				refresh()
			}
		}
	}()
}
