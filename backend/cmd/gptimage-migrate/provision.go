package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/Wei-Shaw/sub2api/internal/media"
	"net/url"
	"os"
	"strings"
)

type pool struct {
	Name          string                       `json:"name"`
	URL           string                       `json:"base_url"`
	Keys          []string                     `json:"api_keys"`
	Concurrency   int                          `json:"key_concurrency"`
	MaxRefs       int                          `json:"max_reference_images"`
	MaxSize       string                       `json:"max_size"`
	EnabledModels []string                     `json:"enabled_models"`
	Disabled      []string                     `json:"disabled_request_fields"`
	Quality       map[string]string            `json:"quality_transforms"`
	Transforms    map[string]map[string]string `json:"field_value_transforms"`
}

func models(cents int) []string {
	list := []string{"gpt-image-2", "gpt-image-2.5", "gpt-image-2.5-flare", "gpt-image-2.5-sunburst"}
	if cents == 4 {
		list = append(list, "gpt-image-2.6", "gpt-image-2.6-flare")
	}
	return list
}

func groupID(ctx context.Context, tx *sql.Tx, cents int, name string) (int64, error) {
	var id int64
	err := tx.QueryRowContext(ctx, `SELECT g.id FROM groups g JOIN gptimage_groups m ON g.id=m.group_id
 WHERE m.tier=$1 AND g.platform='imagevideo' AND g.name=$2 AND g.deleted_at IS NULL AND g.id<>66`, cents, name).Scan(&id)
	if !errors.Is(err, sql.ErrNoRows) {
		return id, err
	}
	pricing := []map[string]any{}
	for _, model := range models(cents) {
		pricing = append(pricing, map[string]any{"platform": "imagevideo", "models": []string{model}, "billing_mode": "per_request", "per_request_price": float64(cents) / 100})
	}
	raw, err := json.Marshal(pricing)
	if err != nil {
		return 0, err
	}
	err = tx.QueryRowContext(ctx, `INSERT INTO groups(name,platform,status,is_exclusive,rate_multiplier,allow_image_generation,image_rate_independent,image_rate_multiplier,model_pricing,created_at,updated_at)
 SELECT $1::text,'imagevideo','active',false,1,true,true,1,$2::jsonb,now(),now()
 WHERE NOT EXISTS(SELECT 1 FROM groups WHERE name=$1::text AND deleted_at IS NULL) RETURNING id`, name, string(raw)).Scan(&id)
	if err != nil {
		return 0, err
	}
	if id == 66 {
		return 0, errors.New("reserved group")
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO gptimage_groups(tier,group_id) VALUES($1,$2)", cents, id)
	return id, err
}

func provision(ctx context.Context, src, tx *sql.Tx) (map[int]int64, error) {
	var raw []byte
	if err := src.QueryRowContext(ctx, `SELECT value::jsonb->'image_upstreams' FROM platform_system_settings WHERE key='runtime_config'`).Scan(&raw); err != nil {
		return nil, err
	}
	var pools []pool
	if err := json.Unmarshal(raw, &pools); err != nil {
		return nil, err
	}
	groups := map[int]int64{}
	var wanted map[string]int
	if err := json.Unmarshal([]byte(os.Getenv("GPTIMAGE_PROVIDER_TIERS")), &wanted); err != nil || len(wanted) != 4 {
		return nil, errors.New("expected four source providers")
	}
	lowCount := 0
	for name, tier := range wanted {
		if name == "" || (tier != 4 && tier != 40) {
			return nil, errors.New("invalid provider tier")
		}
		if tier == 4 {
			lowCount++
		}
	}
	if lowCount != 2 {
		return nil, errors.New("expected two providers per tier")
	}
	for _, i := range []int{4, 40} {
		id, err := groupID(ctx, tx, i, map[int]string{4: low, 40: high}[i])
		if err != nil {
			return nil, err
		}
		groups[i] = id
	}
	found := map[string]bool{}
	for _, p := range pools {
		cents, ok := wanted[p.Name]
		if !ok {
			continue
		}
		if found[p.Name] || len(p.Keys) != 1 || p.Keys[0] == "" {
			return nil, errors.New("unexpected upstream identity")
		}
		found[p.Name] = true
		if err := addAccount(ctx, tx, p, cents, groups[cents]); err != nil {
			return nil, err
		}
	}
	if len(found) != len(wanted) {
		return nil, errors.New("incomplete upstream inventory")
	}
	return groups, nil
}

func capabilities(p pool, cents, parallel int) ([]media.Capability, map[string]string) {
	var caps []media.Capability
	mapping := map[string]string{}
	maxBytes, maxFile, timeout := int64(256<<20), int64(50<<20), 900
	refs := p.MaxRefs
	if refs <= 0 || refs > 16 {
		refs = 16
	}
	sizes := []string{"auto", "1024x1024", "1536x1024", "1024x1536"}
	if cents == 40 && strings.ToLower(p.MaxSize) != "1k" {
		sizes = append(sizes, "2048x2048", "3072x2048", "2048x3072", "3840x2160", "2160x3840", "4096x4096")
	}
	for _, name := range models(cents) {
		target := name
		for _, upstream := range p.EnabledModels {
			if upstream == name+"-4k" && cents == 40 {
				target = upstream
			}
		}
		if mapped := p.Transforms["model"][name]; mapped != "" {
			target = mapped
		}
		if len(p.EnabledModels) > 0 {
			ok := false
			for _, m := range p.EnabledModels {
				if m == target || m == name {
					ok = true
					break
				}
			}
			if !ok {
				continue
			}
		}
		mapping[name] = target
		cap := media.Capability{ID: p.Name + ":" + name, Version: "1", Model: name, UpstreamModel: target, Provider: p.Name,
			Adapter: "yunfei_gpt_images", RequestFormat: "legacy", MediaType: "image", Enabled: true, Status: "enabled",
			TemplateRef: &media.TemplateRef{ID: "image-json-multipart", Version: 1},
			Operations:  []string{"image", "image_edit"}, MaxImageOutputs: 4,
			Formats: []string{"json", "multipart"},
			Sizes:   sizes, Qualities: []string{"auto", "low", "medium", "high"}, OutputFormats: []string{"png", "webp", "jpeg"},
			Materials:       map[string]media.Material{"image": {MaxCount: &refs, MaxFileBytes: &maxFile, Formats: []string{"public_url", "public_url_object", "data_url", "base64", "data_url_in_url_object", "file_png", "file_jpeg", "file_webp"}}},
			ImageTransforms: p.Transforms, ImageQuality: p.Quality, ImageDisabled: p.Disabled}
		cap.Limits.MaxConcurrentTasks = &parallel
		cap.Limits.MaxRequestBytes = &maxBytes
		cap.Limits.ObservationSeconds = &timeout
		cap.Delivery.PollSeconds = 3
		caps = append(caps, cap)
	}
	return caps, mapping
}

func addAccount(ctx context.Context, tx *sql.Tx, p pool, cents int, group int64) error {
	parallel := map[int]int{4: 200, 40: 100}[cents]
	u, err := url.Parse(p.URL)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || p.Concurrency != parallel {
		return errors.New("check upstream limits and endpoint")
	}
	var existing int64
	err = tx.QueryRowContext(ctx, `SELECT a.id FROM accounts a JOIN gptimage_accounts m ON a.id=m.account_id JOIN account_groups ag ON ag.account_id=a.id AND ag.group_id=m.group_id
 WHERE m.source_name=$1 AND m.group_id=$2 AND a.deleted_at IS NULL AND a.credentials->>'api_key'=$3`, p.Name, group, p.Keys[0]).Scan(&existing)
	if err == nil {
		return nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	caps, mapping := capabilities(p, cents, parallel)
	if len(caps) == 0 {
		return errors.New("no supported model")
	}
	extra, err := json.Marshal(map[string]any{"media_models": caps})
	if err != nil {
		return err
	}
	creds, err := json.Marshal(map[string]any{"base_url": strings.TrimSuffix(strings.TrimRight(p.URL, "/"), "/v1"), "api_key": p.Keys[0], "model_mapping": mapping})
	if err != nil {
		return err
	}
	err = tx.QueryRowContext(ctx, `INSERT INTO accounts(name,platform,type,credentials,extra,concurrency,priority,status,schedulable,created_at,updated_at)
 SELECT $1::text,'imagevideo','apikey',$2::jsonb,$3::jsonb,$4,1,'active',true,now(),now()
 WHERE NOT EXISTS(SELECT 1 FROM accounts WHERE deleted_at IS NULL AND (name=$1::text OR credentials->>'api_key'=$5)) RETURNING id`,
		p.Name, string(creds), string(extra), parallel, p.Keys[0]).Scan(&existing)
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO account_groups(account_id,group_id,priority,created_at) VALUES($1,$2,1,now())", existing, group); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO gptimage_accounts(source_name,account_id,group_id) VALUES($1,$2,$3)", p.Name, existing, group)
	return err
}
