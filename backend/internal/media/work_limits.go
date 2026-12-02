package media

import (
	"context"
	"golang.org/x/sync/semaphore"
	"log/slog"
	"os"
	"strconv"
	"time"
)

var transferSlots = newWorkSlots("transfer", "SUB2API_MEDIA_TRANSFER_SLOTS", 8)
var probeSlots = newWorkSlots("probe", "SUB2API_MEDIA_PROBE_SLOTS", 2)

type workSlots struct {
	stage string
	slots chan struct{}
}

func newWorkSlots(stage, setting string, capacity int) workSlots {
	if raw := os.Getenv(setting); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 && n <= maxMediaWorkers {
			capacity = n
		} else {
			slog.Warn("invalid_media_concurrency", "setting", setting, "default", capacity)
		}
	}
	return workSlots{stage: stage, slots: make(chan struct{}, capacity)}
}

func (w workSlots) start(ctx context.Context, task string) (func(int64), error) {
	queued := time.Now()
	select {
	case w.slots <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	started := time.Now()
	return func(bytes int64) {
		<-w.slots
		slog.InfoContext(ctx, "media_stage_finished", "stage", w.stage, "task_id", task,
			"wait_ms", started.Sub(queued).Milliseconds(), "duration_ms", time.Since(started).Milliseconds(), "bytes", bytes)
	}, nil
}

// The encrypted snapshot includes the frozen JSON, uploads and prepared body.
// Weight by its actual size before decoding. Small submissions stay independent.
const submissionBudgetBytes int64 = 512 << 20

var submissionBytes = semaphore.NewWeighted(submissionBudgetBytes)
var largeSubmissions = newWorkSlots("large_submission", "SUB2API_MEDIA_LARGE_SUBMISSIONS", 2)

func reserveSubmission(ctx context.Context, t StoredTask) (func(), error) {
	path := stringValue(t.Snapshot.Request.Parameters["request_blob"])
	info, err := os.Stat(path)
	if err != nil || info.Size() < 1<<20 {
		return func() {}, nil
	}
	done, err := largeSubmissions.start(ctx, t.ID)
	if err != nil {
		return nil, err
	}
	weight := min(info.Size(), submissionBudgetBytes)
	if err = submissionBytes.Acquire(ctx, weight); err != nil {
		done(0)
		return nil, err
	}
	return func() { submissionBytes.Release(weight); done(info.Size()) }, nil
}
