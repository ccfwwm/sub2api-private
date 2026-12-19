package handler

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/media"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

type legacyImageOptions struct {
	async, stream    bool
	format, clientID string
}

func (h *MediaHandler) LegacyImageRequest(c *gin.Context) bool {
	k, ok := middleware.GetAPIKeyFromContext(c)
	return ok && k.LegacyImageCompat && k.Group != nil && k.Group.Platform == service.PlatformImageVideo
}

func legacyImageParams(c *gin.Context, p map[string]any, operation string) (*legacyImageOptions, error) {
	get := func(field string) string {
		if v, ok := p[field]; ok && v != nil {
			return strings.TrimSpace(fmt.Sprint(v))
		}
		return strings.TrimSpace(c.Query(field))
	}
	enabled := func(field string) bool { v, _ := strconv.ParseBool(get(field)); return v }
	o := &legacyImageOptions{async: strings.HasSuffix(c.Request.URL.Path, "/async") || enabled("async"), stream: enabled("stream"), format: get("response_format"), clientID: get("client_task_id")}
	if o.format == "" {
		o.format = "url"
	}
	if o.format != "url" && o.format != "b64_json" {
		return nil, &media.Error{Status: 400, Code: "invalid_response_format", Message: "Expected url or b64_json"}
	}
	if v := get("callback_url"); v != "" {
		u, err := url.Parse(v)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Fragment != "" {
			return nil, &media.Error{Status: 400, Code: "invalid_callback_url", Message: "Expected HTTPS callback URL"}
		}
		p["callback_url"] = v
	}
	if get("model") == "" {
		p["model"] = "gpt-image-2"
	}
	for _, field := range []string{"async", "stream", "client_task_id", "response_format", "callback_secret", "engine_mode", "upstream_pool_id", "partial_images"} {
		delete(p, field)
	}
	if operation == "image_edit" {
		for _, field := range []string{"reference_images", "reference_image_urls", "image_urls", "image_url", "image[]"} {
			if value, ok := p[field]; ok {
				if p["images"] != nil || p["image"] != nil {
					return nil, &media.Error{Status: 400, Code: "reference_conflict", Message: "Choose one image field"}
				}
				if _, one := value.(string); one {
					value = []any{value}
				}
				p["images"] = value
				delete(p, field)
			}
		}
	}
	return o, nil
}

func publicImageID(t media.StoredTask) string {
	return media.PublicImageID(t.ID, t.Snapshot.Request.Operation, t.Created)
}

func imageStatus(t media.StoredTask) string {
	switch {
	case t.State == "completed" && t.Settlement == "settled":
		return "success"
	case t.State == "failed" || t.Settlement == "released":
		return "error"
	case t.State == "queued":
		return "queued"
	default:
		return "running"
	}
}

func (h *MediaHandler) legacyData(ctx context.Context, t media.StoredTask, format string) ([]gin.H, error) {
	// Managed template accounts store the artifact on the standard media
	// content endpoint and may not populate the legacy gptimage_url column.
	// Keep the legacy async response usable by deriving that endpoint when the
	// provider did not return a public URL.
	rows, err := h.db.QueryContext(ctx, `SELECT key,COALESCE(NULLIF(gptimage_url,''), '/v1/tasks/' || task_id || '/artifacts/' || key || '/content') FROM media_artifacts WHERE task_id=$1 AND available ORDER BY key`, t.ID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	type ref struct{ key, url string }
	var refs []ref
	for rows.Next() {
		var r ref
		if err = rows.Scan(&r.key, &r.url); err != nil {
			return nil, err
		}
		refs = append(refs, r)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	if len(refs) == 0 {
		return nil, &media.Error{Status: 410, Code: "image_unavailable", Message: "Image is no longer available"}
	}
	var out []gin.H
	for _, r := range refs {
		if format != "b64_json" {
			out = append(out, gin.H{"url": r.url})
			continue
		}
		f, _, _, err := h.Engine.Store.ArtifactFile(ctx, t.ID, r.key)
		if err != nil {
			return nil, err
		}
		data, err := io.ReadAll(io.LimitReader(f, (64<<20)+1))
		_ = f.Close()
		if err != nil {
			return nil, err
		}
		if len(data) > 64<<20 {
			return nil, &media.Error{Status: 413, Code: "image_too_large", Message: "Use response_format=url"}
		}
		out = append(out, gin.H{"b64_json": base64.StdEncoding.EncodeToString(data)})
	}
	return out, nil
}

func (h *MediaHandler) legacyResult(ctx context.Context, t media.StoredTask, format string) (gin.H, error) {
	id, status := publicImageID(t), imageStatus(t)
	req := t.Snapshot.Request
	mode := "generate"
	if req.Operation == "image_edit" {
		mode = "edit"
	}
	cost, _ := decimal.NewFromString(t.Captured)
	updated := t.Created
	if t.Completed != nil {
		updated = *t.Completed
	}
	out := gin.H{"id": id, "task_id": id, "status": status, "mode": mode, "model": req.Model, "size": req.Conditions["size"],
		"created": t.Created.Unix(), "created_at": t.Created, "updated_at": updated, "duration_ms": updated.Sub(t.Created).Milliseconds(),
		"price_decimal": cost.StringFixed(2), "price_cents": cost.Shift(2).IntPart(), "reference_price_cents": 0, "reference_count": req.InputImages}
	switch status {
	case "success":
		data, err := h.legacyData(ctx, t, format)
		if err != nil {
			return nil, err
		}
		out["data"] = data
	case "error":
		out["error_code"] = "image_generation_failed"
		out["error_message"] = "Image generation failed"
		out["error"] = out["error_message"]
	}
	return out, nil
}

func imageEvent(c *gin.Context, event string, data any) {
	raw, _ := json.Marshal(data)
	_, _ = fmt.Fprintf(c.Writer, "event: %s\ndata: %s\n\n", event, raw)
	c.Writer.Flush()
}

func (h *MediaHandler) respondLegacyImage(c *gin.Context, t media.StoredTask, o legacyImageOptions) {
	ctx := c.Request.Context()
	id := publicImageID(t)
	var err error
	c.Header("X-Task-ID", id)
	if o.async {
		item, err := h.legacyResult(ctx, t, o.format)
		if err != nil {
			mediaError(c, err)
			return
		}
		c.JSON(200, item)
		return
	}
	prefix := "image_generation."
	if t.Snapshot.Request.Operation == "image_edit" {
		prefix = "image_edit."
	}
	if o.stream {
		c.Header("Content-Type", "text/event-stream")
		c.Header("Cache-Control", "no-cache")
		c.Header("X-Accel-Buffering", "no")
	}
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	last := ""
	for {
		state := imageStatus(t)
		if state == "success" || state == "error" {
			break
		}
		if o.stream && last != state {
			last = state
			imageEvent(c, prefix+"in_progress", gin.H{"type": prefix + "in_progress", "task_id": id, "status": state})
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		t, err = h.Engine.Store.GetTask(ctx, t.ID)
		if err != nil {
			break
		}
	}
	var item gin.H
	if err == nil {
		item, err = h.legacyResult(ctx, t, o.format)
	}
	if o.stream {
		data, ok := item["data"].([]gin.H)
		if err != nil || imageStatus(t) == "error" || !ok {
			imageEvent(c, "error", gin.H{"type": "error", "task_id": id, "message": "Image generation failed"})
		} else {
			for i, row := range data {
				row["type"] = prefix + "completed"
				row["task_id"] = id
				row["output_index"] = i
				imageEvent(c, prefix+"completed", row)
			}
		}
		_, _ = io.WriteString(c.Writer, "data: [DONE]\n\n")
		c.Writer.Flush()
		return
	}
	if err != nil {
		mediaError(c, err)
		return
	}
	if imageStatus(t) == "error" {
		c.JSON(502, gin.H{"task_id": id, "detail": gin.H{"error": item["error"]}, "error": gin.H{"message": item["error"], "code": item["error_code"]}})
		return
	}
	c.JSON(200, item)
}

func (h *MediaHandler) LegacyImageTasks(c *gin.Context) {
	if !h.LegacyImageRequest(c) {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}
	key, _ := middleware.GetAPIKeyFromContext(c)
	ctx := c.Request.Context()
	single := c.Param("id")
	ids := strings.Split(c.Query("ids"), ",")
	if single != "" {
		ids = []string{single}
	}
	if len(ids) > 100 {
		c.AbortWithStatus(400)
		return
	}
	if single == "" && c.Query("ids") == "" {
		rows, err := h.db.QueryContext(ctx, `SELECT m.public_id FROM gptimage_tasks m JOIN media_tasks t ON t.id=m.task_id WHERE t.user_id=$1 AND t.api_key_id=$2 ORDER BY m.created_at DESC LIMIT 100`, key.UserID, key.ID)
		if err != nil {
			mediaError(c, err)
			return
		}
		defer func() { _ = rows.Close() }()
		ids = nil
		for rows.Next() {
			var id string
			if err = rows.Scan(&id); err != nil {
				mediaError(c, err)
				return
			}
			ids = append(ids, id)
		}
		if err = rows.Err(); err != nil {
			mediaError(c, err)
			return
		}
	}
	items, missing := []gin.H{}, []string{}
	for _, rawID := range ids {
		id := strings.TrimSpace(rawID)
		var native, format string
		err := h.db.QueryRowContext(ctx, `SELECT m.task_id,m.response_format FROM gptimage_tasks m JOIN media_tasks t ON t.id=m.task_id WHERE m.public_id=$1 AND t.user_id=$2 AND t.api_key_id=$3`, id, key.UserID, key.ID).Scan(&native, &format)
		if errors.Is(err, sql.ErrNoRows) {
			if single != "" && h.legacyProxy != nil {
				var known bool
				if err = h.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM gptimage_tasks WHERE public_id=$1)`, id).Scan(&known); err != nil {
					mediaError(c, err)
					return
				}
				if !known {
					h.legacyProxy.ServeHTTP(c.Writer, c.Request)
					return
				}
			}
			missing = append(missing, id)
			continue
		}
		if err != nil {
			mediaError(c, err)
			return
		}
		t, err := h.Engine.Store.GetTask(ctx, native)
		if err != nil {
			mediaError(c, err)
			return
		}
		if t.Identity.UserID != key.UserID || t.Identity.KeyID != key.ID {
			missing = append(missing, id)
			continue
		}
		if query := c.Query("response_format"); query != "" {
			format = query
		}
		if single == "" {
			format = "url"
		}
		item, err := h.legacyResult(ctx, t, format)
		if err != nil {
			mediaError(c, err)
			return
		}
		items = append(items, item)
	}
	if single != "" {
		if len(items) == 0 {
			c.JSON(404, gin.H{"detail": gin.H{"error": "Task not found"}})
			return
		}
		c.JSON(200, items[0])
		return
	}
	c.JSON(200, gin.H{"items": items, "missing_ids": missing})
}

func (h *MediaHandler) LegacyImageBalance(c *gin.Context) {
	if !h.LegacyImageRequest(c) {
		c.AbortWithStatus(404)
		return
	}
	k, _ := middleware.GetAPIKeyFromContext(c)
	var balance, quota, used int64
	var id, user, name, group string
	var digest bool
	err := h.db.QueryRowContext(c.Request.Context(), `SELECT m.source_key_id,m.source_user_id,a.name,g.name,m.digest_only,
 round(u.balance*100)::bigint,round(a.quota*100)::bigint,round(a.quota_used*100)::bigint
 FROM gptimage_keys m JOIN api_keys a ON a.id=m.api_key_id JOIN users u ON u.id=a.user_id JOIN groups g ON g.id=a.group_id
 WHERE a.id=$1 AND u.id=$2 AND a.deleted_at IS NULL AND u.deleted_at IS NULL AND m.activated_at IS NOT NULL`, k.ID, k.UserID).Scan(&id, &user, &name, &group, &digest, &balance, &quota, &used)
	if err != nil {
		mediaError(c, err)
		return
	}
	remaining := balance
	if quota > 0 {
		remaining = max(int64(0), quota-used)
	}
	spendable := max(int64(0), min(balance, remaining))
	amount := func(v int64) float64 { return float64(v) / 100 }
	info := gin.H{"id": id, "user_id": user, "name": name, "enabled": true, "has_secret": !digest, "billing_group_name": group, "quota_cents": quota, "quota_amount": amount(quota), "quota_limited": quota > 0,
		"recorded_used_cents": used, "recorded_used_amount": amount(used), "user_balance_cents": balance, "user_balance": amount(balance), "balance_source": "sub2api"}
	out := gin.H{"api_key": info, "balance": amount(balance), "balance_cents": balance}
	for field, value := range map[string]int64{"used": used, "remaining": remaining, "spendable_remaining": spendable} {
		for _, o := range []gin.H{info, out} {
			o[field+"_cents"] = value
			o[field+"_amount"] = amount(value)
		}
	}
	c.JSON(200, out)
}
