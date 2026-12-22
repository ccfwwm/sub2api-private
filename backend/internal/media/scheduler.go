package media

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"sync"
	"time"

	"github.com/google/uuid"
)

type candidate struct {
	id, lane, path string
	version, size  int64
	created        time.Time
}

const laneSQL = `CASE WHEN state<>'queued' THEN 'recovery'
 WHEN snapshot->>'request_bytes' IS NULL THEN 'legacy'
 WHEN (snapshot->>'request_bytes')::bigint >= $1 THEN 'large' ELSE 'small' END`

func (e *Engine) candidates(ctx context.Context, cfg RuntimeSettings) ([]candidate, error) {
	rows, err := e.Store.DB.QueryContext(ctx, `WITH ready AS (
 SELECT id,version,created_at,coalesce((snapshot->>'request_bytes')::bigint,0) AS bytes,
 coalesce(snapshot#>>'{normalized,request,request_blob}','') AS path,`+laneSQL+` AS lane
 FROM media_tasks WHERE settlement_state IN ('held','pending_usage') AND next_poll_at<=now()
 AND (lease_until IS NULL OR lease_until<now())
 ), ranked AS (SELECT *,row_number() OVER(PARTITION BY lane ORDER BY created_at,id) AS rank FROM ready)
 SELECT id,version,created_at,bytes,path,lane FROM ranked WHERE rank<=32 ORDER BY rank,created_at,id`, int64(cfg.Threshold)<<20)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var result []candidate
	for rows.Next() {
		var item candidate
		if err = rows.Scan(&item.id, &item.version, &item.created, &item.size, &item.path, &item.lane); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}
func requestBytes(path string) (int64, error) {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
		return 0, fmt.Errorf("missing media request snapshot")
	}
	return info.Size(), nil
}

func (e *Engine) dispatch(ctx context.Context, item candidate, cfg RuntimeSettings) (bool, error) {
	if item.lane != "recovery" {
		size, err := requestBytes(item.path)
		if err != nil || item.size != 0 && item.size != size {
			_, err = e.Store.DB.ExecContext(ctx, `UPDATE media_tasks SET diagnostic='Durable request unavailable; inspect storage',next_poll_at=now()+interval '30 seconds',version=version+1,settlement_state=CASE WHEN created_at<now()-interval '5 minutes' THEN 'manual_review' ELSE settlement_state END WHERE id=$1 AND version=$2 AND state='queued' AND settlement_state='held'`, item.id, item.version)
			return false, err
		}
		if item.lane == "legacy" {
			if _, err = e.Store.DB.ExecContext(ctx, `UPDATE media_tasks SET snapshot=jsonb_set(snapshot,'{request_bytes}',to_jsonb($1::bigint)) WHERE id=$2 AND version=$3 AND state='queued'`, size, item.id, item.version); err != nil {
				return false, err
			}
			item.size = size
			item.lane = "small"
			if size >= int64(cfg.Threshold)<<20 {
				item.lane = "large"
			}
		}
	}
	rt := e.Runtime
	release, done, reason := rt.admit(item.id, item.lane, item.size)
	if reason != "" {
		return false, nil
	}
	if e.Bus != nil && item.lane == "large" {
		token := uuid.NewString()
		reserveCtx, cancel := context.WithTimeout(ctx, 200*time.Millisecond)
		acquired, err := e.Bus.ReserveMedia(reserveCtx, token, item.size, cfg.Submissions, cfg.Budget)
		cancel()
		if err != nil || !acquired {
			done()
			rt.mu.Lock()
			rt.markLocked(item.id, "waiting_cluster")
			rt.mu.Unlock()
			return false, err
		}
		local := release
		release = sync.OnceFunc(func() {
			local()
			cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
			defer cancel()
			_ = e.Bus.ReleaseMedia(cleanup, token)
		})
	}
	task, err := e.Store.claim(ctx, item.id, item.version)
	if err != nil || task == nil {
		release()
		done()
		if err == nil {
			rt.mu.Lock()
			rt.markLocked(item.id, "waiting_account")
			rt.mu.Unlock()
		}
		return false, err
	}
	current := workContext{runtime: rt, id: item.id, lane: item.lane, release: release}
	rt.mu.Lock()
	if item.lane != "recovery" {
		rt.sampleLocked(item.lane+"_queue", time.Since(item.created))
		rt.markLocked(item.id, "preparing")
	} else {
		rt.markLocked(item.id, "recovery")
	}
	rt.mu.Unlock()
	e.wg.Add(1)
	go func() {
		defer e.wg.Done()
		defer done()
		defer release()
		worker := context.WithValue(ctx, runtimeKey{}, current)
		if err := e.Process(worker, *task); err != nil && ctx.Err() == nil {
			stage(worker, "interrupted")
			slog.Error("media_worker_processing_failed", "task_id", task.ID, "error_type", fmt.Sprintf("%T", err))
		} else {
			stage(worker, "idle")
		}
	}()
	return true, nil
}
func (e *Engine) schedule() {
	defer e.wg.Done()
	ctx := e.ctx
	for ctx.Err() == nil {
		cfg := e.Runtime.Record().Values
		items, err := e.candidates(ctx, cfg)
		progress := false
		blocked := map[string]bool{}
		for _, item := range items {
			if ctx.Err() != nil {
				return
			}
			if blocked[item.lane] {
				continue
			}
			if cfg != e.Runtime.Record().Values {
				progress = true
				break
			}
			ok, dispatchErr := e.dispatch(ctx, item, cfg)
			if dispatchErr != nil {
				err = dispatchErr
			}
			if ok {
				progress = true
			} else if item.lane != "legacy" {
				history := e.Runtime.Timeline(item.id)
				if len(history) > 0 && history[len(history)-1].Name != "waiting_account" {
					blocked[item.lane] = true
				}
			}
		}
		if err != nil && ctx.Err() == nil {
			slog.Warn("media_dispatch_failed", "error_type", fmt.Sprintf("%T", err))
		}
		if progress {
			continue
		}
		select {
		case <-e.Runtime.wake:
		default:
		}
		delay := 400 * time.Millisecond
		if len(items) > 0 {
			delay = 250 * time.Millisecond
		}
		select {
		case <-ctx.Done():
			return
		case <-e.Runtime.wake:
		case <-time.After(delay):
		}
	}
}
func finishSubmission(ctx context.Context) {
	current := work(ctx)
	if current.release != nil {
		current.release()
		stage(ctx, "submitted")
	}
}
