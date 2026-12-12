// Runs on the database host. Never print source rows, DSNs, driver errors or bind values.
package main

import (
	"context"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Wei-Shaw/sub2api/internal/service"
	_ "github.com/lib/pq"
)

const low = "image-4分一张"
const high = "原生-4k-4毛一张"
const az = "az-4k-token计费-官方8折-最稳定"

func tier(group string) int {
	switch strings.TrimSpace(group) {
	case high, az:
		return 40
	case low, "adobe-4k-1.5毛一次", "企业-adobe-4k-1.4毛一张", "企业专属生图-3分一张", "":
		return 4
	default:
		return 0
	}
}

type report struct {
	Committed                                                                                    bool
	Seen, Low, High, DigestOnly, Differences, Isolated, Existing, Conflicts, Inserted, Activated int
	Stage                                                                                        string
}
type sourceKey struct {
	id, owner, provider, external, email, status, group, name, digest, value string
	quota, used, display                                                     int64
	requests                                                                 string
}

const sourceSQL = `WITH billed AS (
 SELECT api_key_id, greatest(0, sum(case direction when 'debit' then amount_cents when 'refund' then -amount_cents else 0 end)) AS cents
 FROM platform_billing_transactions WHERE status IN ('succeeded','success') GROUP BY api_key_id
), ledger AS (
 SELECT t.api_key_id, greatest(0,sum(-sign(c.amount) * COALESCE(NULLIF(t.price_cents,0),abs(c.amount)*100)))::bigint AS cents
 FROM platform_credit_ledger c LEFT JOIN platform_credit_ledger d ON c.amount>0 AND d.amount<0 AND d.id=c.reference_id
 JOIN platform_image_tasks t ON t.id=coalesce(d.reference_id,c.reference_id)
 WHERE c.reason IN ('image_task','image_task_refund','image_task_recovered') GROUP BY t.api_key_id
)
, requests AS (
 SELECT api_key_id, jsonb_agg(distinct encode(sha256(convert_to(btrim(client_task_id),'UTF8')),'hex')) AS hashes
 FROM platform_image_tasks WHERE nullif(btrim(client_task_id),'') IS NOT NULL AND api_key_id IS NOT NULL GROUP BY api_key_id
)
SELECT k.id,u.id,u.external_provider,u.external_user_id,u.email,u.status,
 CASE WHEN COALESCE(k.billing_group_id,'')='' THEN '' ELSE COALESCE(g.name,'?') END,
 k.name,k.key_hash,coalesce(k.key_value,''),k.quota_cents,k.used_cents,coalesce(b.cents,nullif(l.cents,0),k.used_cents),coalesce(r.hashes,'[]'::jsonb)::text
 FROM platform_api_keys k JOIN platform_users u ON u.id=k.user_id
 LEFT JOIN platform_billing_groups g ON g.id=k.billing_group_id
 LEFT JOIN billed b ON b.api_key_id=k.id LEFT JOIN ledger l ON l.api_key_id=k.id
 LEFT JOIN requests r ON r.api_key_id=k.id
 WHERE k.enabled AND NOT EXISTS (SELECT 1 FROM platform_sub2api_key_mirrors m WHERE m.key_hash=k.key_hash)
 ORDER BY k.id`

func (k sourceKey) stored() (string, bool) {
	if k.id == "" || k.owner == "" || k.quota < 0 || k.used < 0 || tier(k.group) == 0 || utf8.RuneCountInString(k.name) > 100 {
		return "", false
	}
	digest, err := hex.DecodeString(k.digest)
	if err != nil || len(digest) != 32 || strings.ToLower(k.digest) != k.digest {
		return "", false
	}
	marker := service.ImageDigestPrefix + k.digest
	if k.value == "" {
		return marker, true
	}
	if service.IsImageDigest(k.value) || len(k.value) > 128 || service.ImageDigest(k.value) != marker {
		return "", false
	}
	return k.value, true
}

func main() {
	apply := flag.Bool("apply", false, "commit staged rows (default rolls back)")
	percent := flag.Int("activate", 0, "activate a stable cumulative percentage after the legacy writer is fenced")
	flag.Parse()
	result := report{Stage: "connect"}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	err := run(ctx, &result, *apply, *percent)
	_ = json.NewEncoder(os.Stdout).Encode(result)
	if err != nil {
		os.Exit(1)
	}
}

func run(ctx context.Context, r *report, apply bool, percent int) error {
	if percent < 0 || percent > 100 {
		return errors.New("invalid rollout")
	}
	srcDSN, dstDSN := os.Getenv("GPTIMAGE_SOURCE_DSN"), os.Getenv("SUB2API_TARGET_DSN")
	if srcDSN == "" || dstDSN == "" || srcDSN == dstDSN {
		return errors.New("distinct database connections required")
	}
	src, err := sql.Open("postgres", srcDSN)
	if err != nil {
		return err
	}
	defer func() { _ = src.Close() }()
	dst, err := sql.Open("postgres", dstDSN)
	if err != nil {
		return err
	}
	defer func() { _ = dst.Close() }()
	s, err := src.BeginTx(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return err
	}
	defer func() { _ = s.Rollback() }()
	tx, err := dst.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(714720266)"); err != nil {
		return err
	}
	r.Stage = "provision"
	groups, err := provision(ctx, s, tx)
	if err != nil {
		return err
	}
	r.Stage = "source"
	rows, err := s.QueryContext(ctx, sourceSQL)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var k sourceKey
		if err = rows.Scan(&k.id, &k.owner, &k.provider, &k.external, &k.email, &k.status, &k.group, &k.name, &k.digest, &k.value, &k.quota, &k.used, &k.display, &k.requests); err != nil {
			return err
		}
		r.Seen++
		r.Stage = "identity"
		if err = importKey(ctx, tx, k, groups[tier(k.group)], percent, r); err != nil {
			return err
		}
	}
	if err = rows.Err(); err != nil {
		return err
	}
	r.Stage = "reconcile"
	if r.Conflicts > 0 || r.Seen == 0 {
		return errors.New("unresolved conflicts")
	}
	if apply {
		if err = tx.Commit(); err != nil {
			return err
		}
		r.Committed = true
	}
	r.Stage = "complete"
	return nil
}

func selected(k sourceKey, percent int) bool {
	bucket, err := strconv.ParseUint(k.digest[:8], 16, 32)
	return err == nil && bucket%100 < uint64(percent)
}

func importKey(ctx context.Context, tx *sql.Tx, k sourceKey, group int64, percent int, r *report) error {
	uid, err := strconv.ParseInt(k.external, 10, 64)
	if err != nil || uid <= 0 || k.provider != "sub2api" || k.status != "active" {
		r.Isolated++
		return nil
	}
	var email, status string
	err = tx.QueryRowContext(ctx, "SELECT email,status FROM users WHERE id=$1 AND deleted_at IS NULL FOR SHARE", uid).Scan(&email, &status)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && status != "active") {
		r.Isolated++
		return nil
	}
	if err != nil {
		return err
	}
	value, ok := k.stored()
	if !ok || group <= 0 || group == 66 || email == "" || !strings.EqualFold(strings.TrimSpace(k.email), strings.TrimSpace(email)) {
		r.Conflicts++
		return nil
	}
	if k.used != k.display {
		r.Differences++
	}
	if k.value == "" {
		r.DigestOnly++
	}
	if tier(k.group) == 4 {
		r.Low++
	} else {
		r.High++
	}
	var id int64
	var matches, active bool
	err = tx.QueryRowContext(ctx, `SELECT m.api_key_id,m.source_user_id=$2 AND m.user_id=$3 AND m.group_id=$4 AND a.user_id=$3 AND a.group_id=$4 AND a.key=$5 AND a.deleted_at IS NULL,m.activated_at IS NOT NULL
 FROM gptimage_keys m JOIN api_keys a ON a.id=m.api_key_id WHERE m.source_key_id=$1 FOR UPDATE`, k.id, k.owner, uid, group, value).Scan(&id, &matches, &active)
	if err == nil {
		if !matches {
			r.Conflicts++
			return nil
		}
		r.Existing++
		if active {
			return nil
		}
	} else if errors.Is(err, sql.ErrNoRows) {
		var clash bool
		err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM api_keys WHERE key=$1 OR key=$2 OR encode(sha256(convert_to(key,'UTF8')),'hex')=$3)`, value, service.ImageDigestPrefix+k.digest, k.digest).Scan(&clash)
		if err != nil {
			return err
		}
		if clash {
			r.Conflicts++
			return nil
		}
		err = tx.QueryRowContext(ctx, `INSERT INTO api_keys(user_id,group_id,name,key,status,quota,quota_used,created_at,updated_at)
  VALUES($1,$2,$3,$4,'inactive',$5::numeric/100,$6::numeric/100,now(),now()) RETURNING id`, uid, group, k.name, value, k.quota, k.used).Scan(&id)
		if err != nil {
			return err
		}
		r.Inserted++
	} else {
		return err
	}
	activate := selected(k, percent)
	_, err = tx.ExecContext(ctx, `INSERT INTO gptimage_keys(source_key_id,source_user_id,source_group,api_key_id,user_id,group_id,digest_only,source_quota_cents,source_used_cents,display_used_cents,activated_at)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,CASE WHEN $11 THEN now() END)
 ON CONFLICT(source_key_id) DO UPDATE SET source_quota_cents=excluded.source_quota_cents,source_used_cents=excluded.source_used_cents,display_used_cents=excluded.display_used_cents,activated_at=excluded.activated_at WHERE gptimage_keys.activated_at IS NULL`,
		k.id, k.owner, k.group, id, uid, group, k.value == "", k.quota, k.used, k.display, activate)
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "UPDATE gptimage_keys SET legacy_request_hashes=$1::jsonb WHERE api_key_id=$2", k.requests, id); err != nil {
		return err
	}
	next := "inactive"
	if activate {
		next = "active"
		r.Activated++
	}
	result, err := tx.ExecContext(ctx, `UPDATE api_keys SET quota=$2::numeric/100,quota_used=$3::numeric/100,status=$4,updated_at=now() WHERE id=$1 AND status='inactive' AND deleted_at IS NULL`, id, k.quota, k.used, next)
	if err != nil {
		return err
	}
	if count, err := result.RowsAffected(); err != nil || count != 1 {
		return fmt.Errorf("staged identity changed")
	}
	return nil
}
