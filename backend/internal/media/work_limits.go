package media

import (
	"context"
	"log/slog"
	"sort"
	"sync"
	"time"
)

type runtimeKey struct{}
type workContext struct {
	runtime *Runtime
	id      string
	lane    string
	release func()
}
type phase struct {
	Name string    `json:"name"`
	At   time.Time `json:"at"`
}
type waiter struct {
	small bool
	at    time.Time
}
type Runtime struct {
	mu        sync.Mutex
	config    RuntimeRecord
	changed   chan struct{}
	wake      chan struct{}
	used      map[string]int64
	waiting   map[string][]*waiter
	events    map[string][]phase
	timings   map[string][]int64
	counters  map[string]int64
	syncError bool
}

func newRuntime() *Runtime {
	return &Runtime{config: environmentRecord(), changed: make(chan struct{}), wake: make(chan struct{}, 1), used: map[string]int64{}, waiting: map[string][]*waiter{}, events: map[string][]phase{}, timings: map[string][]int64{}, counters: map[string]int64{}}
}

var fallbackRuntime = newRuntime()

func work(ctx context.Context) workContext {
	if current, ok := ctx.Value(runtimeKey{}).(workContext); ok {
		return current
	}
	return workContext{runtime: fallbackRuntime}
}
func (rt *Runtime) signal() {
	select {
	case rt.wake <- struct{}{}:
	default:
	}
}
func (rt *Runtime) notifyLocked() {
	close(rt.changed)
	rt.changed = make(chan struct{})
	rt.signal()
}
func (rt *Runtime) markLocked(id, name string) {
	if id == "" {
		return
	}
	history := rt.events[id]
	if len(history) > 0 && history[len(history)-1].Name == name {
		return
	}
	if len(history) >= 40 {
		history = history[1:]
	}
	if len(rt.events) >= 4096 && len(history) == 0 {
		for key := range rt.events {
			delete(rt.events, key)
			break
		}
	}
	rt.events[id] = append(history, phase{name, time.Now().UTC()})
}
func stage(ctx context.Context, name string) {
	current := work(ctx)
	rt := current.runtime
	rt.mu.Lock()
	defer rt.mu.Unlock()
	rt.markLocked(current.id, name)
}
func (rt *Runtime) Timeline(id string) []phase {
	rt.mu.Lock()
	defer rt.mu.Unlock()
	return append([]phase{}, rt.events[id]...)
}
func (rt *Runtime) sampleLocked(name string, d time.Duration) {
	values := rt.timings[name]
	if len(values) >= 1024 {
		values = values[len(values)-1023:]
	}
	rt.timings[name] = append(values, max(int64(0), d.Milliseconds()))
}
func (rt *Runtime) Stats() map[string]any {
	rt.mu.Lock()
	defer rt.mu.Unlock()
	used, queued, oldest, counts := map[string]int64{}, map[string]int64{}, map[string]int64{}, map[string]int64{}
	for key, num := range rt.used {
		used[key] = num
	}
	for key, num := range rt.counters {
		counts[key] = num
	}
	for key, list := range rt.waiting {
		queued[key] = int64(len(list))
		if len(list) > 0 {
			oldest[key] = time.Since(list[0].at).Milliseconds()
		}
	}
	times := map[string]any{}
	for key, values := range rt.timings {
		copyValues := append([]int64{}, values...)
		sort.Slice(copyValues, func(left, right int) bool { return copyValues[left] < copyValues[right] })
		times[key] = []int64{copyValues[len(values)/2], copyValues[len(values)*95/100], copyValues[len(values)*99/100]}
	}
	return map[string]any{"used": used, "waiting": queued, "oldest_ms": oldest, "latency_ms": times, "counts": counts, "version": rt.config.Version, "sync_error": rt.syncError}
}

func (rt *Runtime) admit(id, lane string, size int64) (func(), func(), string) {
	rt.mu.Lock()
	defer rt.mu.Unlock()
	cfg := rt.config.Values
	shared := int64(cfg.Workers - cfg.Small - cfg.Recovery)
	used := rt.used
	sharedTaken := used["large"] + max(used["small"]-int64(cfg.Small), 0) + max(used["recovery"]-int64(cfg.Recovery), 0)
	reserved := (lane == "small" && used[lane] < int64(cfg.Small)) || (lane == "recovery" && used[lane] < int64(cfg.Recovery))
	block := func(reason string) (func(), func(), string) { rt.markLocked(id, reason); return nil, nil, reason }
	if used["workers"] >= int64(cfg.Workers) || (!reserved && sharedTaken >= shared) {
		return block("waiting_workers")
	}
	if lane == "large" {
		if used["submissions"] >= int64(cfg.Submissions) {
			return block("waiting_submission")
		}
		if used["bytes"] > 0 && used["bytes"]+size > int64(cfg.Budget)<<20 {
			return block("waiting_memory")
		}
		used["submissions"]++
		used["bytes"] += size
	}
	used["workers"]++
	used[lane]++
	release := sync.OnceFunc(func() {
		if lane != "large" {
			return
		}
		rt.mu.Lock()
		defer rt.mu.Unlock()
		used["submissions"]--
		used["bytes"] -= size
		rt.notifyLocked()
	})
	return release, sync.OnceFunc(func() {
		release()
		rt.mu.Lock()
		defer rt.mu.Unlock()
		used["workers"]--
		used[lane]--
		rt.notifyLocked()
	}), ""
}

type workSlots string

const (
	transferSlots workSlots = "transfer"
	probeSlots    workSlots = "probe"
	imageSlots    workSlots = "image"
)

func (slots workSlots) start(ctx context.Context, task string) (func(int64), error) {
	return slots.reserve(ctx, task, 1)
}
func (slots workSlots) reserve(ctx context.Context, task string, weight int64) (func(int64), error) {
	current := work(ctx)
	rt := current.runtime
	if task == "" {
		task = current.id
	}
	key := string(slots)
	pending := &waiter{current.lane == "small", time.Now()}
	rt.mu.Lock()
	rt.waiting[key] = append(rt.waiting[key], pending)
	remove := func() {
		list := rt.waiting[key]
		for index, item := range list {
			if item == pending {
				rt.waiting[key] = append(list[:index], list[index+1:]...)
				break
			}
		}
	}
	for {
		if err := ctx.Err(); err != nil {
			remove()
			rt.notifyLocked()
			rt.mu.Unlock()
			return nil, err
		}
		cfg := rt.config.Values
		limit := map[string]int64{"transfer": int64(cfg.Transfer), "probe": int64(cfg.Probe), "image": int64(cfg.Image), "pixels": 2 << 30, "response": 512 << 20}[key]
		list := rt.waiting[key]
		head := list[0]
		if time.Since(head.at) < time.Second {
			for _, item := range list {
				if item.small {
					head = item
					break
				}
			}
		}
		if head == pending && (rt.used[key] == 0 || rt.used[key]+weight <= limit) {
			remove()
			rt.used[key] += weight
			rt.sampleLocked(key+"_wait", time.Since(pending.at))
			rt.markLocked(task, key)
			rt.notifyLocked()
			rt.mu.Unlock()
			break
		}
		rt.markLocked(task, "waiting_"+key)
		changed := rt.changed
		rt.mu.Unlock()
		select {
		case <-ctx.Done():
		case <-changed:
		}
		rt.mu.Lock()
	}
	started := time.Now()
	var once sync.Once
	return func(bytes int64) {
		once.Do(func() {
			rt.mu.Lock()
			rt.used[key] -= weight
			rt.sampleLocked(key, time.Since(started))
			rt.notifyLocked()
			rt.mu.Unlock()
			slog.InfoContext(ctx, "media_stage_finished", "stage", key, "task_id", task, "wait_ms", started.Sub(pending.at).Milliseconds(), "duration_ms", time.Since(started).Milliseconds(), "bytes", bytes)
		})
	}, nil
}
