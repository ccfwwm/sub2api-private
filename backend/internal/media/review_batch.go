package media

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"github.com/shopspring/decimal"
)

type ReviewSelection struct {
	IDs    []string `json:"ids"`
	Action string   `json:"action"`
	Amount string   `json:"amount"`
	Reason string   `json:"reason"`
}
type reviewItem struct {
	ID       string `json:"id"`
	Version  int64  `json:"version"`
	Target   string `json:"target"`
	Upstream string `json:"upstream,omitempty"`
}
type reviewBatch struct {
	Purpose        string
	ID             string
	Actor          int64
	Expires        int64
	Action, Reason string
	Items          []reviewItem
}
type ReviewPreview struct {
	Ticket   string            `json:"ticket"`
	Count    int               `json:"count"`
	Skipped  map[string]string `json:"skipped"`
	Reserved decimal.Decimal   `json:"reserved"`
	Previous decimal.Decimal   `json:"previous"`
	Debit    decimal.Decimal   `json:"debit"`
	Refund   decimal.Decimal   `json:"refund"`
	Final    decimal.Decimal   `json:"final"`
}

func (e *Engine) PreviewReviews(ctx context.Context, input ReviewSelection, actor int64) (ReviewPreview, error) {
	result := ReviewPreview{Skipped: map[string]string{}}
	if actor <= 0 || len(input.IDs) == 0 || len(input.IDs) > 5000 || strings.TrimSpace(input.Reason) == "" || len(input.Reason) > 2000 {
		return result, fail(400, "invalid_selection", "请选择 1 到 5000 笔任务并填写核对原因")
	}
	var amount decimal.Decimal
	switch input.Action {
	case "query", "failed", "reserved":
	case "amount":
		value, err := money(input.Amount)
		if err != nil {
			return result, err
		}
		amount = value
	default:
		return result, fail(400, "invalid_action", "未知核对操作")
	}
	batch := reviewBatch{Purpose: "media-review-batch-v1", ID: uuid.NewString(), Actor: actor, Expires: time.Now().Add(30 * time.Minute).Unix(), Action: input.Action, Reason: input.Reason}
	for _, id := range input.IDs {
		if len(id) > 100 || !strings.HasPrefix(id, "mt_") {
			return result, fail(400, "invalid_id", "无效任务 ID")
		}
		result.Skipped[id] = "not_manual"
	}
	rows, err := e.Store.DB.QueryContext(ctx, `SELECT id,version,coalesce(upstream_id,''),reserved,accepted+captured-refunded FROM media_tasks WHERE id=ANY($1) AND settlement_state='manual_review' ORDER BY id`, pq.Array(input.IDs))
	if err != nil {
		return result, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var item reviewItem
		var reserved, net decimal.Decimal
		if err = rows.Scan(&item.ID, &item.Version, &item.Upstream, &reserved, &net); err != nil {
			return result, err
		}
		target := amount
		switch input.Action {
		case "query":
			if strings.TrimSpace(item.Upstream) == "" {
				result.Skipped[item.ID] = "missing_upstream"
				continue
			}
			target = net
		case "reserved":
			target = reserved
		}
		if target.GreaterThan(reserved) {
			result.Skipped[item.ID] = "above_reserve"
			continue
		}
		delete(result.Skipped, item.ID)
		item.Target = target.StringFixed(8)
		batch.Items = append(batch.Items, item)
		result.Reserved = result.Reserved.Add(reserved)
		result.Previous = result.Previous.Add(net)
		result.Debit = result.Debit.Add(decimal.Max(decimal.Zero, target.Sub(net)))
		result.Refund = result.Refund.Add(decimal.Max(decimal.Zero, net.Sub(target)))
		result.Final = result.Final.Add(target)
	}
	if err = rows.Err(); err != nil {
		return result, err
	}
	result.Count = len(batch.Items)
	if result.Count == 0 {
		return result, nil
	}
	raw, err := json.Marshal(batch)
	if err != nil {
		return result, err
	}
	sealed, err := e.Blobs.SealAccess(raw)
	if err != nil {
		return result, err
	}
	result.Ticket = base64.RawURLEncoding.EncodeToString(sealed)
	return result, nil
}

type ReviewExecution struct {
	Ticket string   `json:"ticket"`
	Offset int      `json:"offset"`
	Retry  []string `json:"retry"`
}

func (e *Engine) ExecuteReviews(ctx context.Context, input ReviewExecution, actor int64) (map[string]string, error) {
	invalid := fail(400, "invalid_preview", "核对预览无效或已过期，请重新预览")
	if len(input.Ticket) > 4<<20 || input.Offset < 0 || actor <= 0 {
		return nil, invalid
	}
	sealed, err := base64.RawURLEncoding.DecodeString(input.Ticket)
	if err != nil {
		return nil, invalid
	}
	raw, err := e.Blobs.OpenAccess(sealed)
	var batch reviewBatch
	if err != nil || json.Unmarshal(raw, &batch) != nil || batch.Purpose != "media-review-batch-v1" || batch.Actor != actor || batch.Expires <= time.Now().Unix() || input.Offset >= len(batch.Items) {
		return nil, invalid
	}
	retry := map[string]bool{}
	for _, id := range input.Retry {
		retry[id] = true
	}
	result := map[string]string{}
	for _, item := range batch.Items[input.Offset:min(input.Offset+25, len(batch.Items))] {
		if len(retry) > 0 && !retry[item.ID] {
			continue
		}
		if err = ctx.Err(); err != nil {
			return nil, err
		}
		if batch.Action == "query" {
			err = e.Store.reconcile(ctx, item.ID, item.Upstream, "query", batch.Reason, item.Version, actor, batch.ID)
		} else {
			status := "completed"
			if batch.Action == "failed" {
				status = "failed"
			}
			err = e.Store.reviewTask(ctx, item.ID, "batch:"+batch.ID, ManualReview{Status: status, Target: item.Target, Reason: batch.Reason, Version: item.Version}, actor, true)
		}
		result[item.ID] = "ok"
		if err != nil {
			result[item.ID] = "failed"
			if current, readErr := e.Store.GetTask(ctx, item.ID); readErr == nil && (current.Settlement != "manual_review" || current.Version != item.Version) {
				result[item.ID] = "conflict"
				if batch.Action == "query" {
					var match bool
					checkErr := e.Store.DB.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM media_ledger_entries WHERE operation_key=$1 AND actor_id=$2 AND details->>'batch_id'=$3)`, fmt.Sprintf("%s:reconcile:%d", item.ID, item.Version), actor, batch.ID).Scan(&match)
					if checkErr == nil && match {
						result[item.ID] = "ok"
					}
				}
			}
		}
	}
	return result, nil
}
