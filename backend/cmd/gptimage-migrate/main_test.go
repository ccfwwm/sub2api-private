package main

import (
	"context"
	"database/sql"
	"github.com/Wei-Shaw/sub2api/ent"
	_ "github.com/Wei-Shaw/sub2api/ent/runtime"
	"os"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/media"
	"github.com/Wei-Shaw/sub2api/internal/repository"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestGPTImageModels(t *testing.T) {
	for _, p := range []pool{{Name: "provider-d"}, {Name: "provider-a"}} {
		cents := 4
		if p.Name == "provider-d" {
			cents = 40
			for _, model := range models(40) {
				p.EnabledModels = append(p.EnabledModels, model+"-4k")
			}
		}
		list, mapping := capabilities(p, cents, 100)
		require.Equal(t, len(models(cents)), len(list))
		for _, cap := range list {
			cap.GroupIDs = []int64{67}
			cap.AccountIDs = []int64{1}
			require.NoError(t, media.ValidateCapability(cap, true))
			require.Equal(t, cents == 40, strings.HasSuffix(mapping[cap.Model], "-4k"))
			_, err := media.Normalize(cap, "image", map[string]any{"model": cap.Model, "prompt": "test", "n": 4})
			require.NoError(t, err)
		}
	}
}

func TestGPTImageEdits(t *testing.T) {
	caps, _ := capabilities(pool{Name: "provider-a"}, 4, 200)
	for _, n := range []int{6, 16, 17} {
		refs := make([]any, n)
		files := make([]media.Upload, n)
		for i := range refs {
			refs[i] = "https://example.org/reference.png"
			files[i] = media.Upload{Field: "image[]", Name: "ref.png", MIME: "image/png", Data: []byte("\x89PNG\r\n\x1a\n")}
		}
		req, err := media.Normalize(caps[0], "image_edit", map[string]any{"images": refs, "prompt": "edit"})
		if n > 16 {
			require.Error(t, err)
			continue
		}
		require.NoError(t, err)
		require.Equal(t, n, req.InputImages)
		fileReq, err := media.NormalizeUploads(caps[0], "image_edit", map[string]any{"prompt": "edit"}, files)
		require.NoError(t, err)
		require.Equal(t, n, fileReq.InputImages)
	}
}

func TestGPTImageStored(t *testing.T) {
	k := sourceKey{id: "k", owner: "u", value: "synthetic-test", quota: 1, used: 12, display: 20}
	k.digest = strings.TrimPrefix(service.ImageDigest(k.value), service.ImageDigestPrefix)
	v, ok := k.stored()
	require.True(t, ok)
	require.Equal(t, k.value, v)
	k.value = ""
	v, ok = k.stored()
	require.True(t, ok)
	require.True(t, service.IsImageDigest(v))
	k.value = "other"
	_, ok = k.stored()
	require.False(t, ok)
}

func TestGPTImageProviderLimits(t *testing.T) {
	az := pool{Name: "provider-d", MaxRefs: 16, EnabledModels: []string{"gpt-image-2.5-flare-4k"}, Transforms: map[string]map[string]string{"model": {"gpt-image-2.5": "gpt-image-2.5-flare-4k"}}}
	_, mapping := capabilities(az, 40, 100)
	require.Equal(t, "gpt-image-2.5-flare-4k", mapping["gpt-image-2.5"])
	list, _ := capabilities(pool{Name: "provider-c", MaxRefs: 8}, 40, 100)
	require.Equal(t, 8, *list[0].Materials["image"].MaxCount)
	require.NotContains(t, models(4), "gpt-image-2.6-sunburst")
}

func TestGPTImagePublishedProfile(t *testing.T) {
	caps, _ := capabilities(pool{Name: "provider-a"}, 4, 200)
	c := media.CapabilityDefaults(caps[0])
	c.GroupIDs, c.AccountIDs = []int64{81}, []int64{1001}
	for _, status := range []string{"enabled", "disabled"} {
		resolved, issues, err := media.ResolveTemplateBindingsIsolated([]media.Capability{c}, nil, func(ref media.TemplateRef) (media.ProtocolTemplate, error) {
			require.Equal(t, media.TemplateRef{ID: "image-json-multipart", Version: 1}, ref)
			return media.ProtocolTemplate{Status: status, MediaTypes: []string{"image"}, Operations: c.Operations, PollSeconds: 3}, nil
		})
		require.NoError(t, err)
		require.Empty(t, issues)
		require.Len(t, resolved, 1)
		require.Equal(t, status == "enabled", resolved[0].Enabled)
		if status == "enabled" {
			require.Equal(t, "yunfei_gpt_images", resolved[0].Adapter)
			for _, op := range c.Operations {
				params := map[string]any{"model": c.Model, "prompt": "test", "size": "1024x1024", "n": 3}
				if op == "image_edit" {
					params["image"] = "https://example.org/ref.png"
				}
				req, err := media.NormalizeUploads(resolved[0], op, params, nil)
				require.NoError(t, err)
				require.Equal(t, []string{"3"}, req.Quantities["requested_images"])
			}
		}
	}
}

func TestGPTImageRehearsal(t *testing.T) {
	if os.Getenv("GIW_REHEARSE_LOCAL") != "1" {
		t.Skip("temporary local Postgres only")
	}
	ctx := context.Background()
	t.Setenv("GPTIMAGE_PROVIDER_TIERS", `{"provider-a":4,"provider-b":4,"provider-c":40,"provider-d":40}`)
	const base = "postgres://postgres@127.0.0.1:56426/"
	db := func(name string) *sql.DB {
		c, err := sql.Open("postgres", base+name+"?sslmode=disable")
		require.NoError(t, err)
		t.Cleanup(func() { _ = c.Close() })
		return c
	}
	exec := func(c *sql.DB, q string) { _, err := c.ExecContext(ctx, q); require.NoError(t, err) }
	admin := db("postgres")
	exec(admin, "CREATE DATABASE giw_source")
	t.Cleanup(func() { exec(admin, "DROP DATABASE giw_source WITH (FORCE)") })
	exec(admin, "CREATE DATABASE giw_target")
	t.Cleanup(func() { exec(admin, "DROP DATABASE giw_target WITH (FORCE)") })
	s, d := db("giw_source"), db("giw_target")
	require.NoError(t, repository.ApplyMigrations(ctx, d))
	t.Setenv("GPTIMAGE_SOURCE_DSN", base+"giw_source?sslmode=disable")
	t.Setenv("SUB2API_TARGET_DSN", base+"giw_target?sslmode=disable")
	exec(s, `CREATE TABLE platform_users AS SELECT i::text id,'sub2api'::text external_provider,i::text external_user_id, 'user'||i||'@example.invalid' AS email,'active'::text AS status FROM generate_series(1,64) i;
 CREATE TABLE platform_billing_groups AS SELECT 'high'::text AS id,'az-4k-token计费-官方8折-最稳定'::text AS name;
 CREATE TABLE platform_api_keys AS SELECT i::text id,i::text user_id,'test'::text AS name, encode(sha256(convert_to('synthetic'||i,'UTF8')),'hex') AS key_hash,
 CASE WHEN i<=12 THEN '' ELSE 'synthetic'||i END AS key_value, CASE WHEN i=1 THEN 100 ELSE 0 END quota_cents,
 42 used_cents, CASE WHEN i BETWEEN 44 AND 51 THEN 'high' ELSE '' END billing_group_id,true enabled FROM generate_series(1,64) i;
 CREATE TABLE platform_sub2api_key_mirrors(key_hash text);
 CREATE TABLE platform_credit_ledger(id text,reference_id text,amount integer,reason text);
 CREATE TABLE platform_image_tasks(id text,api_key_id text,price_cents integer,client_task_id text);
 INSERT INTO platform_image_tasks VALUES('old','1',4,'old-request');
 CREATE TABLE platform_billing_transactions AS SELECT i::text api_key_id,'success'::text AS status,'debit'::text direction,56 amount_cents FROM generate_series(1,45) i WHERE i<=7 OR i>=44;
 CREATE TABLE platform_system_settings AS SELECT 'runtime_config'::text AS key,jsonb_build_object('image_upstreams',jsonb_agg(jsonb_build_object('name',n,'api_keys',array['example-'||n],'base_url','https://example.invalid/v1','key_concurrency',v))) AS value FROM (VALUES ('provider-a',200),('provider-b',200),('provider-c',100),('provider-d',100)) t(n,v);`)
	exec(d, `INSERT INTO users(id,email,password_hash,status,balance,created_at,updated_at) SELECT i,'user'||i||'@example.invalid','unused',CASE WHEN i<=51 THEN 'active' ELSE 'disabled' END,10,now(),now() FROM generate_series(1,60) i;
 INSERT INTO groups(id,name,platform,status,created_at,updated_at) VALUES(66,'original','imagevideo','active',now(),now());
 INSERT INTO api_keys(user_id,group_id,name,key,status,created_at,updated_at) SELECT 1,66,'original','original-'||i,'active',now(),now() FROM generate_series(1,11) i;`)
	count := func(query string, want int) {
		var n int
		require.NoError(t, d.QueryRowContext(ctx, query).Scan(&n))
		require.Equal(t, want, n)
	}
	exercise := func(apply bool, percent int) report {
		var r report
		err := run(ctx, &r, apply, percent)
		t.Logf("rehearsal %+v", r)
		require.NoError(t, err)
		require.Equal(t, 43, r.Low)
		require.Equal(t, 8, r.High)
		require.Equal(t, 13, r.Isolated)
		require.Equal(t, 9, r.Differences)
		require.Equal(t, 12, r.DigestOnly)
		return r
	}
	exercise(false, 100)
	count("SELECT count(*) FROM gptimage_keys", 0)
	exercise(true, 0)
	count("SELECT count(*) FROM gptimage_keys WHERE activated_at IS NOT NULL", 0)
	first := exercise(true, 10)
	require.Positive(t, first.Activated)
	require.Zero(t, exercise(true, 10).Activated)
	require.Equal(t, 51-first.Activated, exercise(true, 100).Activated)
	client, err := ent.Open("postgres", base+"giw_target?sslmode=disable")
	require.NoError(t, err)
	defer func() { _ = client.Close() }()
	repo := repository.NewAPIKeyRepository(client, d)
	for _, value := range []string{"synthetic1", "synthetic51", "original-1"} {
		key, err := repo.GetByKeyForAuth(ctx, value)
		require.NoError(t, err)
		require.Equal(t, value != "original-1", key.LegacyImageCompat)
		if value == "synthetic1" {
			require.Equal(t, 1.0, key.Quota)
			require.Equal(t, 0.42, key.QuotaUsed)
		}
	}
	_, err = repo.GetByKeyForAuth(ctx, service.ImageDigest("synthetic1"))
	require.ErrorIs(t, err, service.ErrAPIKeyNotFound)
	_, err = repo.GetByKeyForAuth(ctx, "synthetic52")
	require.ErrorIs(t, err, service.ErrAPIKeyNotFound)
	exec(d, "UPDATE api_keys SET status='inactive',quota_used=0.75 WHERE id=(SELECT api_key_id FROM gptimage_keys WHERE source_key_id='1')")
	require.Zero(t, exercise(true, 100).Inserted)
	inactive, err := repo.GetByKeyForAuth(ctx, "synthetic1")
	require.NoError(t, err)
	require.Equal(t, "inactive", inactive.Status)
	require.Equal(t, 0.75, inactive.QuotaUsed)
	count("SELECT count(*) FROM api_keys WHERE group_id=66 AND status='active'", 11)
	count("SELECT count(*) FROM gptimage_accounts", 4)
	count("SELECT count(*) FROM gptimage_keys WHERE legacy_request_hashes ? encode(sha256(convert_to('old-request','UTF8')),'hex')", 1)
	count("SELECT count(*) FROM gptimage_keys k JOIN gptimage_groups g USING(group_id) WHERE g.tier=40 AND k.source_used_cents<>k.display_used_cents AND k.activated_at IS NOT NULL", 2)
	count("SELECT count(*) FROM gptimage_keys k JOIN gptimage_groups g USING(group_id) WHERE g.tier=4 AND k.source_used_cents<>k.display_used_cents AND k.activated_at IS NOT NULL", 7)
	count("SELECT count(*) FROM api_keys WHERE quota_used=0.75 AND status='inactive'", 1)
	count("SELECT count(*) FROM users WHERE balance<>10", 0)
	testConcurrentHolds(t, d, ctx, count)
}

func testConcurrentHolds(t *testing.T, db *sql.DB, ctx context.Context, count func(string, int)) {
	store := media.Store{DB: db}
	var keyID, groupID, accountID int64
	require.NoError(t, db.QueryRowContext(ctx, `SELECT k.api_key_id,k.group_id,a.account_id FROM gptimage_keys k JOIN gptimage_accounts a USING(group_id) WHERE k.source_key_id='2' LIMIT 1`).Scan(&keyID, &groupID, &accountID))
	_, err := db.ExecContext(ctx, "UPDATE api_keys SET quota=0.60 WHERE id=$1", keyID)
	require.NoError(t, err)
	snap := media.Snapshot{Maximum: "0.16", Identity: media.Identity{UserID: 2, KeyID: keyID, GroupID: groupID, Platform: "imagevideo", Multiplier: "1", TimeMultiplier: "1", LegacyImageFormat: "url"},
		Request:    media.Request{Operation: "image", Model: "gpt-image-2", Quantities: map[string][]string{"requested_images": {"4"}}},
		Capability: media.Capability{MediaType: "image", Model: "gpt-image-2", MaxImageOutputs: 4}}
	create := func(idem string) error {
		_, err := store.CreateTask(ctx, snap, accountID, idem, strings.Repeat("a", 64), media.NewTaskID())
		return err
	}
	results := make(chan error, 8)
	for i := 0; i < 8; i++ {
		go func() { results <- create("same-request") }()
	}
	for i := 0; i < 8; i++ {
		require.NoError(t, <-results)
	}
	count("SELECT count(*) FROM media_tasks WHERE reserved=0.16", 1)
	count("SELECT count(*) FROM gptimage_tasks WHERE public_id LIKE 'task_g_%'", 1)
	count("SELECT count(*) FROM media_ledger_entries WHERE kind='reserve'", 1)
	require.Error(t, create("over-quota"))
	_, err = db.ExecContext(ctx, "UPDATE users SET balance=0 WHERE id=2")
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, "UPDATE api_keys SET quota=0 WHERE id=$1", keyID)
	require.NoError(t, err)
	require.Error(t, create("insufficient-balance"))
	count("SELECT count(*) FROM media_tasks", 1)
	count("SELECT count(*) FROM media_ledger_entries", 1)
}
