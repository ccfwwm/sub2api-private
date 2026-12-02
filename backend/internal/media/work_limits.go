package media

import (
	"context"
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
