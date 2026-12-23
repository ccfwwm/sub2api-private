package media

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	_ "golang.org/x/image/webp"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	"github.com/shopspring/decimal"
)

const (
	defaultMediaWorkers = 150
	maxMediaWorkers     = 256
)

type Engine struct {
	PlatformActive       atomic.Bool
	Config               func(context.Context, int64) ([]Capability, []PriceCard, error)
	Store                *Store
	Blobs                *BlobStore
	Adapter              *Adapter
	MaterialExternalizer MaterialExternalizer
	Lookup               AccountLookup
	Invalidate           CacheInvalidate
	Routes               *RoutePolicy
	Runtime              *Runtime
	Bus                  RuntimeBus
	BackgroundWorkers    int
	ctx                  context.Context
	cancel               context.CancelFunc
	wg                   sync.WaitGroup
}

func NewEngine(store *Store, blobs *BlobStore, lookup AccountLookup, invalidate CacheInvalidate) *Engine {
	ctx, cancel := context.WithCancel(context.Background())
	engine := &Engine{Store: store, Blobs: blobs, Lookup: lookup, Invalidate: invalidate, Adapter: &Adapter{SafeClient(false)}, BackgroundWorkers: configuredMediaWorkers(), ctx: ctx, cancel: cancel}
	var activity bool
	err := store.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM media_tasks) OR EXISTS(SELECT 1 FROM media_config_heads WHERE kind='capability' AND published_version IS NOT NULL)`).Scan(&activity)
	if err == nil {
		engine.PlatformActive.Store(activity)
	}
	return engine
}

func configuredMediaWorkers() int {
	raw := strings.TrimSpace(os.Getenv("SUB2API_MEDIA_WORKERS"))
	if raw == "" {
		return defaultMediaWorkers
	}
	workers, err := strconv.Atoi(raw)
	if err != nil || workers < 1 || workers > maxMediaWorkers {
		slog.Warn("media_worker_configuration_invalid", "setting", "SUB2API_MEDIA_WORKERS", "using_workers", defaultMediaWorkers, "minimum", 1, "maximum", maxMediaWorkers)
		return defaultMediaWorkers
	}
	return workers
}

func (e *Engine) Start() {
	if e.BackgroundWorkers < 1 || e.BackgroundWorkers > maxMediaWorkers {
		e.BackgroundWorkers = defaultMediaWorkers
	}
	e.startRuntime()
	slog.Info("media_workers_started", "config", e.Runtime.Record().Values)
	e.wg.Add(1)
	go e.schedule()
	// Cache invalidation must progress even while every processing slot is busy.
	e.wg.Add(1)
	go func() {
		defer e.wg.Done()
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-e.ctx.Done():
				return
			case <-ticker.C:
				_ = e.FlushCaches(e.ctx)
			}
		}
	}()
}
func (e *Engine) Stop() { e.cancel(); e.wg.Wait() }
func (e *Engine) configuration(ctx context.Context, groupID int64) ([]Capability, []PriceCard, error) {
	if e.Config != nil {
		caps, cards, err := e.Config(ctx, groupID)
		if err == nil && e.Store != nil {
			var issues []TemplateResolutionIssue
			caps, issues, err = e.Store.ResolveTemplatesIsolated(ctx, caps)
			logTemplateResolutionIssues(ctx, issues)
		}
		for _, cap := range caps {
			if cap.Enabled {
				e.PlatformActive.Store(true)
				break
			}
		}
		return filterTestCaps(ctx, caps), cards, err
	}
	caps, cards, err := e.Store.Published(ctx)
	if err == nil {
		var issues []TemplateResolutionIssue
		caps, issues, err = e.Store.ResolveTemplatesIsolated(ctx, caps)
		logTemplateResolutionIssues(ctx, issues)
	}
	return filterTestCaps(ctx, caps), cards, err
}

func logTemplateResolutionIssues(ctx context.Context, issues []TemplateResolutionIssue) {
	for _, issue := range issues {
		slog.Error("media_template_resolution_failed",
			"group_id", issue.GroupID,
			"account_id", issue.AccountID,
			"model", issue.Model,
			"binding_ids", issue.BindingIDs,
			"request_id", ctx.Value(ctxkey.RequestID),
			"client_request_id", ctx.Value(ctxkey.ClientRequestID),
			"error", issue.Err,
		)
	}
}
func (e *Engine) Capability(ctx context.Context, model, operation string, identity Identity) (*Capability, error) {
	caps, _, err := e.configuration(ctx, identity.GroupID)
	if err != nil {
		return nil, err
	}
	var found *Capability
	for _, c := range caps {
		if c.Matches(model, operation, identity.GroupID) {
			if found != nil && e.Config == nil && c.Template == nil {
				return nil, fail(409, "capability_conflict", "Multiple active profiles cover this request")
			}
			if found == nil {
				copy := c
				found = &copy
			}
		}
	}
	return found, nil
}

// SelectCapability keeps each account's limits and protocol together. A request
// may use a second account when the first profile does not support its parameters.
func (e *Engine) SelectCapability(ctx context.Context, model, operation string, p map[string]any, uploads []Upload, identity Identity) (*Capability, error) {
	caps, _, err := e.configuration(ctx, identity.GroupID)
	if err != nil {
		return nil, err
	}
	var validation error
	for _, cap := range caps {
		if !cap.Matches(model, operation, identity.GroupID) || (p["public_profile_id"] != nil && stringValue(p["public_profile_id"]) != publicProfileID(cap)) {
			continue
		}
		if _, err := NormalizeUploads(cap, operation, p, uploads); err != nil {
			if validation == nil {
				validation = err
			}
			continue
		}
		return &cap, nil
	}
	if validation == nil && testScope(ctx) != (adminTestScope{}) {
		return nil, fail(422, "test_binding_unavailable", "所选账号或协议模板不可用，请核对分组、启停状态、模型与操作绑定")
	}
	if validation == nil && p["public_profile_id"] != nil {
		validation = fail(400, "invalid_public_profile", "Selected capability is unavailable")
	}
	return nil, validation
}

// A published profile retains routing ownership after disablement. It must
// never fall back to legacy media pricing when new submissions are stopped.
func (e *Engine) ManagedModel(ctx context.Context, model, operation string, groupID int64) (bool, error) {
	models, err := e.ManagedModels(ctx, groupID, operation)
	return models[model], err
}

func (e *Engine) ManagedModels(ctx context.Context, groupID int64, operation string) (map[string]bool, error) {
	caps, _, err := e.configuration(ctx, groupID)
	if err != nil {
		return nil, err
	}
	models := map[string]bool{}
	for _, cap := range caps {
		for _, g := range cap.GroupIDs {
			if g != groupID {
				continue
			}
			for _, op := range cap.Operations {
				if operation == "" || Operation(op) == Operation(operation) {
					models[cap.Model] = true
				}
			}
		}
	}
	return models, nil
}
func (e *Engine) Snapshot(ctx context.Context, cap Capability, req Request, identity Identity) (Snapshot, int64, Calculation, error) {
	currentCaps, cards, err := e.configuration(ctx, identity.GroupID)
	if err != nil {
		return Snapshot{}, 0, Calculation{}, err
	}
	if cap.Template != nil {
		fresh := false
		for _, current := range currentCaps {
			if current.ID == cap.ID && current.Version == cap.Version && current.Enabled {
				fresh = true
				break
			}
		}
		if !fresh {
			return Snapshot{}, 0, Calculation{}, fail(409, "estimate_configuration_changed", "Template, binding or account configuration changed; refresh estimate")
		}
	}
	var account Account
	for _, id := range cap.AccountIDs {
		a, err := e.Lookup(id, identity.GroupID)
		if err == nil && a.Allowed {
			account = a
			break
		}
	}
	if account.ID == 0 {
		return Snapshot{}, 0, Calculation{}, fail(503, "channel_unavailable", "No configured account is currently eligible")
	}
	snapshot, quote, err := snapshotForAccount(cards, cap, req, identity, account, time.Now())
	return snapshot, account.ID, quote, err
}

func snapshotForAccount(cards []PriceCard, cap Capability, req Request, identity Identity, account Account, now time.Time) (Snapshot, Calculation, error) {
	identity.Multiplier = EffectiveMultiplier(cap, identity)
	sale, err := ResolvePrice(cards, cap, identity, req.Operation, false, account.ID, now)
	if err != nil {
		return Snapshot{}, Calculation{}, err
	}
	if sale.TimeMultiplier != "" {
		a, er := decimal.NewFromString(identity.TimeMultiplier)
		if er != nil {
			return Snapshot{}, Calculation{}, er
		}
		b, er := decimal.NewFromString(sale.TimeMultiplier)
		if er != nil {
			return Snapshot{}, Calculation{}, er
		}
		identity.TimeMultiplier = a.Mul(b).String()
	}
	rule, err := MatchRule(sale, req.Conditions)
	if err != nil {
		return Snapshot{}, Calculation{}, err
	}
	if cap.MaxImageOutputs > 0 && (len(rule.Charges) != 1 || rule.Charges[0].QuantitySource != "successful_outputs" || len(req.Quantities["requested_images"]) != 1) {
		return Snapshot{}, Calculation{}, fail(422, "invalid_image_price", "Per-output pricing is required")
	}
	quote, maximum, err := Quote(sale, rule, req, identity)
	if err != nil {
		return Snapshot{}, quote, err
	}
	snapshot := Snapshot{Capability: cap, Sale: sale, SaleRule: rule, Identity: identity, Request: req, Maximum: maximum, CostMultiplier: account.CostMultiplier}
	if snapshot.CostMultiplier == "" {
		snapshot.CostMultiplier = "1"
	}
	cost, err := ResolvePrice(cards, cap, identity, req.Operation, true, account.ID, now)
	if err == nil {
		costRule, err := MatchRule(cost, req.Conditions)
		if err == nil {
			snapshot.Cost = &cost
			snapshot.CostRule = &costRule
		}
	}
	return snapshot, quote, nil
}

// EffectiveMultiplier is shared by estimates, task snapshots and the simulator.
func EffectiveMultiplier(cap Capability, identity Identity) string {
	if identity.FreeGroup {
		return "0"
	}
	multiplier := identity.Multiplier
	if cap.MediaType == "image" && identity.ImageOverride != nil {
		multiplier = *identity.ImageOverride
	}
	if cap.MediaType == "video" && identity.VideoOverride != nil {
		multiplier = *identity.VideoOverride
	}
	if cap.MediaType == "audio" && cap.MusicRateOverride != nil {
		multiplier = *cap.MusicRateOverride
	}
	return multiplier
}

// PrepareRequest validates the same materials and measures the same accepted
// input durations for estimates and submissions. Caller metadata is never usage.
func (e *Engine) PrepareRequest(ctx context.Context, cap Capability, operation string, p map[string]any, uploads []Upload) (Request, error) {
	req, err := NormalizeUploads(cap, operation, p, uploads)
	if err != nil {
		return req, err
	}
	if err = e.measureInputs(ctx, cap, &req); err != nil {
		return req, err
	}
	req.Quantities["task_count"] = []string{"1"}
	if cap.Template != nil {
		wire, err := BuildTemplateRequestWithExternalizer(ctx, e.Adapter.Client, cap, req, e.MaterialExternalizer)
		if err != nil {
			return req, err
		}
		req.Wire = &wire
	}
	return req, nil
}

func (e *Engine) externalizeRequest(ctx context.Context, cap Capability, req *Request) error {
	if cap.MaxImageOutputs == 0 && (cap.Template == nil || cap.Template.MaterialStorage.Mode != "r2_private") {
		return nil
	}
	if e.MaterialExternalizer == nil {
		return fail(503, "material_storage_unavailable", "R2 material storage is not configured")
	}
	if err := e.MaterialExternalizer.Validate(ctx); err != nil {
		return fail(422, "material_storage_unavailable", err.Error())
	}
	if len(req.MaterialDispatch) > 0 {
		return nil
	}
	for kind, refs := range req.MaterialRefs {
		if len(refs) == 0 {
			continue
		}
		if req.MaterialDispatch == nil {
			req.MaterialDispatch = make(map[string][]MaterialDispatch)
		}
		dispatch := make([]MaterialDispatch, len(refs))
		for index, ref := range refs {
			raw, _, err := refString(ref)
			if err != nil {
				return err
			}
			url, source, err := e.MaterialExternalizer.Externalize(ctx, kind, raw, referenceMIME(ref))
			if err != nil {
				return fail(422, "material_externalization_failed", err.Error())
			}
			dispatch[index] = MaterialDispatch{URL: url, Source: source}
		}
		req.MaterialDispatch[kind] = dispatch
	}
	return nil
}

func (e *Engine) prepareDispatch(ctx context.Context, cap Capability, req *Request) error {
	if cap.Template == nil {
		return nil
	}
	if err := e.externalizeRequest(ctx, cap, req); err != nil {
		return err
	}
	wire, err := BuildTemplateRequestWithExternalizer(ctx, e.Adapter.Client, cap, *req, e.MaterialExternalizer)
	if err != nil {
		return err
	}
	req.Wire = &wire
	return nil
}

func (e *Engine) Create(ctx context.Context, cap Capability, operation string, p map[string]any, uploads []Upload, identity Identity, idem string) (StoredTask, error) {
	if len(idem) > 200 {
		return StoredTask{}, fail(400, "invalid_idempotency_key", "Idempotency key exceeds 200 characters")
	}
	canonical, err := json.Marshal(struct {
		Params map[string]any
		Files  []Upload
	}{p, uploads})
	if err != nil {
		return StoredTask{}, err
	}
	if scope := testScope(ctx); scope != (adminTestScope{}) {
		extra, _ := json.Marshal(scope)
		canonical = append(canonical, extra...)
	}
	sum := sha256.Sum256(canonical)
	hash := hex.EncodeToString(sum[:])
	previous, err := e.Store.Existing(ctx, identity.KeyID, operation, idem, hash)
	if err != nil {
		return StoredTask{}, err
	}
	if previous != nil {
		// Idempotent retries only recover the original durable task. In
		// particular, an HTTP retry must never take over a submission or create
		// another supplier job; the worker owns all new submissions.
		return *previous, nil
	}
	if e.Routes.Enabled(identity.GroupID) {
		return e.createRoutedTask(ctx, cap, operation, p, uploads, identity, idem, hash)
	}
	req, err := e.PrepareRequest(ctx, cap, operation, p, uploads)
	if err != nil {
		return StoredTask{}, err
	}
	if cap.Template != nil && cap.Template.MaterialStorage.Mode == "r2_private" {
		if err = e.prepareDispatch(ctx, cap, &req); err != nil {
			return StoredTask{}, err
		}
	}
	snapshot, accountID, _, err := e.Snapshot(ctx, cap, req, identity)
	if err != nil {
		return StoredTask{}, err
	}
	return e.persistTask(ctx, NewTaskID(), "request", snapshot, req, accountID, idem, hash)
}

func (e *Engine) persistTask(ctx context.Context, id, blob string, snapshot Snapshot, req Request, accountID int64, idem, hash string) (StoredTask, error) {
	if snapshot.Capability.MaxImageOutputs > 0 {
		if err := e.externalizeRequest(ctx, snapshot.Capability, &req); err != nil {
			return StoredTask{}, err
		}
	}
	path, err := e.Blobs.WriteJSON(id, blob, req)
	if err != nil {
		return StoredTask{}, err
	}
	snapshot.PinnedAccount = testScope(ctx).Account
	snapshot.RequestBytes, err = requestBytes(path)
	if err != nil {
		return StoredTask{}, err
	}
	snapshot.Inputs = InputSummary(req)
	snapshot.Request.Parameters = map[string]any{"request_blob": path}
	snapshot.Request.Incoming = nil
	snapshot.Request.Uploads = nil
	snapshot.Request.MaterialRefs = nil
	snapshot.Request.MaterialDispatch = req.MaterialDispatch
	snapshot.Request.Wire = nil
	// Persist the frozen request, reservation and queued task before returning.
	// The durable worker will submit it independently of the client connection.
	task, err := e.Store.CreateTask(ctx, snapshot, accountID, idem, hash, id)
	if err != nil {
		return StoredTask{}, err
	}
	e.PlatformActive.Store(true)
	if e.Runtime != nil {
		e.Runtime.signal()
	}
	_ = e.FlushCaches(context.WithoutCancel(ctx))
	return task, nil
}

func (e *Engine) Process(ctx context.Context, t StoredTask) error {
	if t.Settlement == "manual_review" {
		return nil
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	hold := &responseHold{}
	defer hold.close()
	ctx = context.WithValue(ctx, responseKey{}, hold)
	// Downloads and multi-output processing can outlast one lease interval.
	// Renew only the epoch that owns this worker, and stop on lost ownership.
	done := make(chan struct{})
	defer close(done)
	go func() {
		ticker := time.NewTicker(45 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case <-ctx.Done():
				return
			case <-ticker.C:
				r, err := e.Store.DB.ExecContext(ctx, `UPDATE media_tasks SET lease_until=now()+interval '4 minutes' WHERE id=$1 AND lease_epoch=$2 AND settlement_state IN ('held','pending_usage')`, t.ID, t.Epoch)
				if requireOne(r, err) != nil {
					cancel()
					return
				}
			}
		}
	}()
	if t.State == "failed" {
		return e.settleTask(ctx, t, "failure")
	}
	if t.State == "submitting" && t.SubmissionClaim && !t.RecoveryClaim &&
		t.Snapshot.Routing != nil && e.Routes.Enabled(t.Identity.GroupID) {
		return e.processRoutedSubmission(ctx, t)
	}
	account, err := e.Lookup(t.AccountID, t.Identity.GroupID)
	if err != nil {
		return err
	}
	// Bound tasks retain their account even after it is paused for new requests.
	if t.SubmissionClaim && t.Snapshot.PinnedAccount > 0 && (!account.Allowed || account.ID != t.Snapshot.PinnedAccount || account.Key == "") {
		return e.completeProcessing(ctx, t, account, UpstreamResult{Status: "failed", Rejected: true, Diagnostic: "指定测试账号不可用，未提交上游"}, nil, nil)
	}
	if account.Key == "" {
		return e.deferTask(ctx, t, "Bound account credentials unavailable")
	}
	// The task ID is durable and unique across worker restarts. Reuse it for the
	// upstream submission and the read-only recovery lookup.
	account.IdempotencyKey = t.ID
	if routing := t.Snapshot.Routing; routing != nil && len(routing.Attempts) > 0 {
		attempt := routing.Attempts[len(routing.Attempts)-1]
		if attempt.AccountID == t.AccountID && attempt.IdempotencyKey != "" {
			account.IdempotencyKey = attempt.IdempotencyKey
		}
	}
	var result UpstreamResult
	var previous map[string]any
	if t.State == "completed" && t.ResultPath != "" {
		size, statErr := requestBytes(t.ResultPath)
		if statErr != nil {
			return e.deferTask(ctx, t, "Stored result unavailable")
		}
		free, reserveErr := workSlots("response").reserve(ctx, t.ID, size)
		if reserveErr != nil {
			return reserveErr
		}
		defer free(size)
	}
	if t.State != "submitting" && t.ResultPath != "" {
		var object map[string]any
		if e.Blobs.ReadJSON(t.ResultPath, &object) == nil {
			previous = object
			stored := parseResult(object, t.Snapshot.Capability)
			if stored.Status == "completed" {
				result = stored
				result.Response, _ = json.Marshal(object)
			}
		}
	}
	if t.State == "submitting" && t.SubmissionClaim && !t.RecoveryClaim {
		var request Request
		path := stringValue(t.Snapshot.Request.Parameters["request_blob"])
		if err = e.Blobs.ReadJSON(path, &request); err != nil {
			return e.deferTask(ctx, t, "Durable request unavailable; inspect storage")
		}
		account.ObserveSubmission = func(receipt Submission) error { return e.Blobs.writeSubmission(t.ID, "submission", receipt) }
		result, err = e.Adapter.Submit(ctx, t.Snapshot.Capability, request, account)
		finishSubmission(ctx)
	} else if t.State == "submitting" || (t.State == "unknown" && t.UpstreamID == "") {
		if t.Snapshot.Capability.Template == nil || t.Snapshot.Capability.Template.Recover == nil {
			return e.deferTask(ctx, t, "No read-only recovery endpoint configured; acceptance requires manual reconciliation")
		}
		result, err = e.Adapter.Recover(ctx, account, t.Snapshot.Capability, t.Snapshot.Request.Operation)
	} else if result.Status == "completed" {
		// A newer adapter may recognize a durable response without resubmitting.
	} else if t.State == "completed" && t.ResultPath != "" {
		var object map[string]any
		if err = e.Blobs.ReadJSON(t.ResultPath, &object); err == nil {
			result = parseResult(object, t.Snapshot.Capability)
			result.Response, _ = json.Marshal(object)
		}
	} else if t.State == "failed" {
		return e.settleTask(ctx, t, "failure")
	} else if t.UpstreamID != "" {
		result, err = e.Adapter.Poll(ctx, t, account)
		if err == nil && result.ID != "" && result.ID != t.UpstreamID {
			return e.deferTask(ctx, t, "Upstream query returned a different job")
		}
		if err == nil {
			changed, routeErr := e.handleRoutedPoll(ctx, t, account, &result)
			if changed || routeErr != nil {
				return routeErr
			}
		}
	} else {
		return e.deferTask(ctx, t, "Acceptance requires operator reconciliation")
	}
	return e.completeProcessing(ctx, t, account, result, err, previous)
}

func (e *Engine) completeProcessing(ctx context.Context, t StoredTask, account Account, result UpstreamResult, err error, previous map[string]any) error {
	if err != nil {
		return e.deferTask(ctx, t, "Temporary upstream query failure")
	}
	path := t.ResultPath
	if len(result.Response) > 0 && (t.State != "completed" || t.ResultPath == "" || previous == nil) {
		var object map[string]any
		unchanged := previous != nil && result.Status == "in_progress" && json.Unmarshal(result.Response, &object) == nil && equivalentPoll(t, result, previous, object)
		if !unchanged && json.Valid(result.Response) {
			path, err = e.Blobs.WriteJSON(t.ID, fmt.Sprintf("result-%d", t.Epoch), result.Response)
			if err != nil {
				return err
			}
		}
	}
	if result.Status == "unknown" && t.UpstreamID == "" && result.ID == "" && t.Snapshot.Capability.Template != nil && t.Snapshot.Capability.Template.Recover != nil {
		// Preserve the response and leave an ambiguous submission eligible for
		// its configured read-only lookup. Always allow one lookup after POST;
		// subsequent unknown responses stop at the observation deadline.
		observation := t.Snapshot.Capability.Limits.ObservationSeconds
		if t.SubmissionClaim || observation != nil && time.Since(t.Created) < time.Duration(*observation)*time.Second {
			result.Status = "submitting"
		}
	}
	// Completion and its response persist before downloading; a crash resumes here.
	if err = e.Store.Progress(ctx, t, result, path); err != nil {
		return err
	}
	// Progress has committed the replacement reference. Epoch-private prior
	// polling files cannot be published by a later worker.
	if previous != nil && path != t.ResultPath && parseResult(previous, t.Snapshot.Capability).Status == "in_progress" {
		e.Blobs.removePriorPoll(t)
	}
	current, err := e.Store.GetTask(ctx, t.ID)
	if err != nil {
		return err
	}
	if current.Epoch != t.Epoch {
		return fail(409, "stale_lease", "Worker lease changed")
	}
	if result.Accepted {
		calc, err := Calculate(t.Snapshot.SaleRule, current.Quantities, t.Identity.Multiplier, t.Identity.TimeMultiplier, "accepted", &t.Snapshot.Maximum)
		if err != nil {
			return err
		}
		if err = e.Store.SettleClaim(ctx, t, calc, "accepted", e.costCalculation(current, "accepted")); err != nil {
			return err
		}
	}
	if result.Status == "completed" {
		if work(ctx).lane == "small" && path != "" && t.SubmissionClaim {
			return requireOne(e.Store.DB.ExecContext(ctx, `UPDATE media_tasks SET lease_until=NULL,lease_epoch=lease_epoch+1,next_poll_at=now() WHERE id=$1 AND lease_epoch=$2 AND state='completed' AND settlement_state='pending_usage'`, t.ID, t.Epoch))
		}
		if err = e.collectArtifacts(ctx, current, result.Artifacts, account); err != nil {
			return e.deferTask(ctx, current, "Completed task awaiting valid artifact delivery")
		}
		current, err = e.Store.GetTask(ctx, t.ID)
		if err != nil {
			return err
		}
		if current.Epoch != t.Epoch {
			return fail(409, "stale_lease", "Worker lease changed")
		}
		return e.settleTask(ctx, current, "all")
	}
	if result.Status == "failed" {
		return e.settleTask(ctx, current, "failure")
	}
	return nil
}
func (e *Engine) costCalculation(t StoredTask, event string) *Calculation {
	if t.Snapshot.CostRule == nil {
		return nil
	}
	calc, err := Calculate(*t.Snapshot.CostRule, t.Quantities, t.Snapshot.CostMultiplier, "1", event, nil)
	if err != nil {
		return nil
	}
	return &calc
}
func (e *Engine) settleTask(ctx context.Context, t StoredTask, event string) error {
	if event == "failure" {
		accepted, _ := number(t.Accepted)
		if accepted.IsZero() {
			t.Quantities["task_count"] = []string{"0"}
		}
	}
	stage(ctx, "settling")
	started := time.Now()
	defer func() {
		rt := work(ctx).runtime
		rt.mu.Lock()
		defer rt.mu.Unlock()
		rt.sampleLocked("settling", time.Since(started))
	}()
	calc, err := Calculate(t.Snapshot.SaleRule, t.Quantities, t.Identity.Multiplier, t.Identity.TimeMultiplier, event, &t.Snapshot.Maximum)
	if err != nil {
		return err
	}
	return e.Store.SettleClaim(ctx, t, calc, event, e.costCalculation(t, event))
}
func (e *Engine) deferTask(ctx context.Context, t StoredTask, diagnostic string) error {
	manual := time.Since(t.Created) > time.Duration(*t.Snapshot.Capability.Limits.ObservationSeconds)*time.Second
	if (t.State == "submitting" || t.State == "unknown") && t.UpstreamID == "" {
		recoveryConfigured := t.Snapshot.Capability.Template != nil && t.Snapshot.Capability.Template.Recover != nil
		if !recoveryConfigured {
			manual = true
		} else if t.SubmissionClaim {
			// A failed POST may still have been accepted. Allow a read-only
			// reconciliation request before the observation deadline can park it.
			manual = false
		}
	}
	_, err := e.Store.DB.ExecContext(ctx, `UPDATE media_tasks SET diagnostic=$1,lease_until=NULL,next_poll_at=now()+interval '30 seconds',settlement_state=CASE WHEN $2 THEN 'manual_review' ELSE settlement_state END,state=CASE WHEN $2 THEN 'unknown' ELSE state END WHERE id=$3 AND lease_epoch=$4 AND settlement_state IN ('held','pending_usage')`, diagnostic, manual, t.ID, t.Epoch)
	return err
}
func (e *Engine) FlushCaches(ctx context.Context) error {
	if e.Invalidate == nil {
		return nil
	}
	rows, err := e.Store.DB.QueryContext(ctx, `SELECT `+taskSelect+` FROM media_tasks WHERE cache_dirty=true ORDER BY created_at LIMIT 20`)
	if err != nil {
		return err
	}
	tasks := []StoredTask{}
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			_ = rows.Close()
			return err
		}
		tasks = append(tasks, t)
	}
	err = rows.Err()
	_ = rows.Close()
	if err != nil {
		return err
	}
	for _, t := range tasks {
		if err = e.Invalidate(t.Identity); err != nil {
			return err
		}
		_, err = e.Store.DB.ExecContext(ctx, `UPDATE media_tasks SET cache_dirty=false WHERE id=$1 AND version=$2`, t.ID, t.Version)
		if err != nil {
			return err
		}
	}
	return nil
}
func (e *Engine) collectArtifacts(ctx context.Context, t StoredTask, artifacts []Artifact, account Account) error {
	if len(artifacts) == 0 {
		return fmt.Errorf("missing artifacts")
	}
	seen := map[string]string{}
	for _, artifact := range artifacts {
		if n := t.Snapshot.Request.Quantities["requested_images"]; len(n) == 1 && fmt.Sprint(len(seen)) == n[0] {
			break
		}
		// A stale worker may finish an HTTP download after losing its lease.
		// Epoch-specific files keep it from replacing a newer worker's output.
		publicKey := artifact.Key
		artifact.Key = fmt.Sprintf("%s-%d", artifact.Key, t.Epoch)
		var path, hash string
		var err error
		if strings.HasPrefix(artifact.Source, "data:") {
			artifact, path, hash, err = e.Blobs.writeInlineArtifact(ctx, t.ID, artifact, 256<<20)
		} else {
			artifact, path, hash, err = e.Blobs.Download(ctx, e.Adapter.Client, t, artifact, account, 512<<20)
		}
		var normalization *ArtifactNormalization
		if err == nil {
			artifact, hash, normalization, err = normalizeOutputArtifact(t.Snapshot.Capability, artifact, path, hash)
		}
		if err != nil {
			if t.Snapshot.Sale.SuccessPolicy == "all_outputs" {
				return err
			}
			continue
		}
		if prior, ok := seen[hash]; ok {
			if path != prior {
				_ = os.Remove(path)
			}
			continue
		}
		if err = validateArtifact(ctx, path, &artifact); err != nil {
			if t.Snapshot.Sale.SuccessPolicy == "all_outputs" {
				return err
			}
			continue
		}
		if normalization != nil {
			if _, err = e.Blobs.WriteJSON(t.ID, "artifact-normalization-"+artifact.Key, normalization); err != nil {
				return err
			}
		}
		var outputURL string
		if t.Snapshot.Capability.MaxImageOutputs > 0 {
			outputURL, err = e.publishImage(ctx, path, artifact.MIME)
			if err != nil {
				_ = os.Remove(path)
				continue
			}
		}
		var referenced string
		err = e.Store.DB.QueryRowContext(ctx, `INSERT INTO media_artifacts(task_id,key,media_type,mime_type,size_bytes,duration_seconds,content_hash,file_path,available,filename,gptimage_url)
			SELECT $1,$2,$3,$4,$5,$6,$7,$8,true,$10,NULLIF($11,'') FROM media_tasks
			WHERE id=$1 AND lease_epoch=$9 AND settlement_state IN ('held','pending_usage')
			ON CONFLICT(task_id,content_hash) DO UPDATE SET available=media_artifacts.available RETURNING file_path`, t.ID, publicKey, artifact.Type, artifact.MIME, artifact.Size, artifact.Duration, hash, path, t.Epoch, safeArtifactFilename(artifact.Filename), outputURL).Scan(&referenced)
		if err != nil {
			return err
		}
		seen[hash] = referenced
		if referenced != path {
			_ = os.Remove(path)
		}
	}
	// Recover the entire durable set, including artifacts persisted before a crash.
	stored, err := e.Store.Artifacts(ctx, t.ID)
	if err != nil {
		return err
	}
	valid := 0
	durations := []string{}
	for _, a := range stored {
		if a.Available {
			valid++
			if a.Duration != nil {
				durations = append(durations, *a.Duration)
			}
		}
	}
	if valid == 0 {
		return fmt.Errorf("no deliverable artifact")
	}
	q := map[string][]string{"successful_outputs": {fmt.Sprint(valid)}, "task_count": {"1"}}
	if len(durations) == valid {
		q["artifact_duration"] = durations
	}
	raw, _ := json.Marshal(q)
	r, err := e.Store.DB.ExecContext(ctx, `UPDATE media_tasks SET quantities=quantities||$1::jsonb WHERE id=$2 AND lease_epoch=$3 AND settlement_state='pending_usage'`, raw, t.ID, t.Epoch)
	return requireOne(r, err)
}

func validateArtifact(ctx context.Context, path string, a *Artifact) error {
	if a.Type == "image" {
		finish, err := imageSlots.start(ctx, "")
		if err != nil {
			return err
		}
		defer finish(0)
		file, err := os.Open(path)
		if err != nil {
			return err
		}
		defer func() { _ = file.Close() }()
		config, format, err := image.DecodeConfig(file)
		if err != nil || config.Width <= 0 || config.Height <= 0 || int64(config.Width)*int64(config.Height) > 100000000 {
			return fmt.Errorf("invalid image artifact")
		}
		// Decoding catches truncated files whose header alone is valid.
		if _, err = file.Seek(0, 0); err != nil {
			return err
		}
		free, err := workSlots("pixels").reserve(ctx, "", int64(config.Width)*int64(config.Height)*10)
		if err != nil {
			return err
		}
		defer free(0)
		if _, _, err = image.Decode(file); err != nil {
			return fmt.Errorf("incomplete image artifact")
		}
		a.MIME = "image/" + format
		return nil
	}
	d, err := probeMedia(ctx, path, a.Type, a)
	if err != nil {
		return err
	}
	a.Duration = &d
	return nil
}
func probeMedia(ctx context.Context, path, kind string, outputArtifact ...*Artifact) (string, error) {
	finish, err := probeSlots.start(ctx, "")
	if err != nil {
		return "", err
	}
	defer finish(0)
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, "ffprobe", "-v", "error", "-threads", "1", "-protocol_whitelist", "file,pipe", "-show_entries", "format=duration,format_name:stream=codec_type", "-of", "json", path)
	var output limitedBuffer
	command.Stdout = &output
	command.Stderr = &limitedBuffer{}
	if err := command.Run(); err != nil {
		return "", fmt.Errorf("media duration unavailable")
	}
	var probe struct {
		Format struct {
			Duration string `json:"duration"`
			Name     string `json:"format_name"`
		} `json:"format"`
		Streams []struct {
			Type string `json:"codec_type"`
		} `json:"streams"`
	}
	if err := json.NewDecoder(bytes.NewBufferString(output.String())).Decode(&probe); err != nil {
		return "", fmt.Errorf("invalid media probe")
	}
	if kind != "" {
		found := false
		for _, s := range probe.Streams {
			if s.Type == kind {
				found = true
			}
		}
		if !found {
			return "", fmt.Errorf("missing media stream")
		}
	}
	if len(outputArtifact) > 0 {
		artifact := outputArtifact[0]
		switch strings.Split(probe.Format.Name, ",")[0] {
		case "mov":
			if kind == "audio" {
				artifact.MIME = "audio/mp4"
			} else if artifact.MIME != "video/quicktime" {
				artifact.MIME = "video/mp4"
			}
		case "mp3":
			artifact.MIME = "audio/mpeg"
		case "wav":
			artifact.MIME = "audio/wav"
		case "flac":
			artifact.MIME = "audio/flac"
		case "aac":
			artifact.MIME = "audio/aac"
		case "ogg":
			artifact.MIME = kind + "/ogg"
		case "matroska":
			if artifact.MIME != kind+"/webm" {
				artifact.MIME = kind + "/x-matroska"
			}
		}
	}
	value := probe.Format.Duration
	n, err := number(value)
	if err != nil || !n.IsPositive() {
		return "", fmt.Errorf("invalid artifact duration")
	}
	return n.String(), nil
}

type limitedBuffer struct{ raw []byte }

func (b *limitedBuffer) Write(p []byte) (int, error) {
	n := len(p)
	if len(b.raw) < 8192 {
		remaining := 8192 - len(b.raw)
		if len(p) > remaining {
			p = p[:remaining]
		}
		b.raw = append(b.raw, p...)
	}
	return n, nil
}
func (b *limitedBuffer) String() string { return string(b.raw) }
func (e *Engine) measureInputs(ctx context.Context, cap Capability, req *Request) error {
	// Input video/audio billing is never sourced from caller duration metadata.
	kinds := []string{"video", "audio"}
	if cap.Template != nil || cap.RequestFormat == "yunfei_multimodal" || cap.RequestFormat == "v6k_url" || cap.Adapter == "yunfei_gpt_images" || cap.Adapter == "yunfei_gemini_native" || cap.Adapter == "yunfei_lyria" {
		kinds = append(kinds, "image")
	}
	for _, kind := range kinds {
		values := req.MaterialRefs[kind]
		if len(values) == 0 {
			continue
		}
		// Probe under transport bounds, never stale per-model capability limits.
		// Measurements used by pricing remain server-owned.
		maxBytes := int64(50 << 20)
		material := Material{MaxFileBytes: &maxBytes}
		measured := []string{}
		id := NewTaskID()
		defer func() { _ = os.RemoveAll(e.Blobs.Root + string(os.PathSeparator) + id) }()
		for index, v := range values {
			source, _, err := refString(v)
			if err != nil {
				return err
			}
			t := StoredTask{ID: id, Snapshot: Snapshot{Capability: cap}}
			account := Account{BaseURL: "https://invalid.invalid"}
			var path string
			if !strings.HasPrefix(source, "https://") && !strings.HasPrefix(source, "data:") {
				decoded, decodeErr := base64.StdEncoding.DecodeString(source)
				if decodeErr != nil {
					return fail(400, "invalid_material", "Invalid Base64 material")
				}
				source = "data:" + http.DetectContentType(decoded) + ";base64," + source
			}
			if strings.HasPrefix(source, "data:") {
				var raw []byte
				var mime string
				raw, mime, err = decodeArtifact(source)
				if err == nil && (!strings.HasPrefix(mime, kind+"/") || int64(len(raw)) > *material.MaxFileBytes) {
					err = fmt.Errorf("invalid input media")
				}
				if err == nil {
					path, err = e.Blobs.Path(id, fmt.Sprint(kind, index))
					if err == nil {
						err = atomicWrite(path, raw)
					}
				}
			} else {
				_, path, _, err = e.Blobs.Download(ctx, e.Adapter.Client, t, Artifact{Key: fmt.Sprint(kind, index), Type: kind, Source: source}, account, *material.MaxFileBytes)
			}
			if err != nil {
				return fail(400, "invalid_material", "Cannot validate input media")
			}
			if kind == "image" {
				artifact := Artifact{Type: "image"}
				if err := validateArtifact(ctx, path, &artifact); err != nil {
					return fail(400, "invalid_material", "Cannot validate reference image")
				}
				continue
			}
			duration, err := probeMedia(ctx, path, kind)
			if err != nil {
				return fail(400, "invalid_material_duration", "Cannot measure input duration")
			}
			measured = append(measured, duration)
		}
		req.Quantities["accepted_input_"+kind+"_duration"] = measured
	}
	return nil
}
func NormalizeUploads(cap Capability, operation string, p map[string]any, uploads []Upload) (Request, error) {
	if cap.Template != nil {
		return normalizeTemplate(cap, operation, p, uploads)
	}
	if len(uploads) == 0 {
		return Normalize(cap, operation, p)
	}
	original := cap
	caps := map[string]Material{}
	for k, v := range cap.Materials {
		caps[k] = v
	}
	cap.Materials = caps
	normalized := map[string]any{}
	for k, v := range p {
		normalized[k] = v
	}
	if !contains(cap.Formats, "multipart") {
		return Request{}, fail(400, "unsupported_multipart", "Model only accepts JSON")
	}
	refs := map[string][]any{"image": {}, "video": {}, "audio": {}}
	originalCounts := map[string]int{}
	for kind := range refs {
		values, err := orderedValues(normalized[kind+"s"])
		if err != nil {
			return Request{}, err
		}
		refs[kind] = values
		originalCounts[kind] = len(values)
	}
	for _, u := range uploads {
		if cap.RequestFormat == "v6k_url" {
			return Request{}, fail(400, "reference_url_required", "This model accepts public material URLs only; Base64 and uploads are not supported")
		}
		if u.Field == "mask" {
			if normalized["mask"] != nil || u.MIME != "image/png" {
				return Request{}, fail(400, "invalid_mask", "One PNG mask is allowed")
			}
			normalized["mask"] = "data:image/png;base64," + base64String(u.Data)
			continue
		}
		kind := ""
		switch u.Field {
		case "image", "image[]", "images", "input_reference":
			kind = "image"
		case "video", "video[]", "videos":
			kind = "video"
		case "audio", "audio[]", "audios":
			kind = "audio"
		default:
			return Request{}, fail(400, "unsupported_upload_field", "Unsupported multipart file field")
		}
		format := strings.TrimPrefix(u.MIME, kind+"/")
		material := original.Materials[kind]
		allowed := contains(material.Formats, "file") || contains(material.Formats, "file_"+format) || (kind == "image" && u.Field == "input_reference" && contains(material.Formats, "multipart_input_reference"))
		if material.MaxFileBytes == nil || int64(len(u.Data)) > *material.MaxFileBytes || !strings.HasPrefix(u.MIME, kind+"/") || !allowed {
			return Request{}, fail(400, "unsupported_upload", "File MIME or size is not allowed")
		}
		if kind == "image" && http.DetectContentType(u.Data) != u.MIME {
			return Request{}, fail(400, "invalid_file_mime", "File content does not match MIME")
		}
		refs[kind] = append(refs[kind], "data:"+u.MIME+";base64,"+base64String(u.Data))
		material.Formats = append(material.Formats, "data_url")
		cap.Materials[kind] = material
	}
	for kind, values := range refs {
		if len(values) == originalCounts[kind] {
			continue
		}
		if cap.Adapter == "yunfei_grok" {
			if kind != "image" || len(values) != 1 || normalized["image"] != nil {
				return Request{}, fail(400, "reference_limit", "Grok accepts one image")
			}
			normalized["image"] = map[string]any{"url": values[0]}
			material := cap.Materials[kind]
			material.Formats = append(material.Formats, "data_url_in_url_object")
			cap.Materials[kind] = material
		} else {
			normalized[kind+"s"] = values
		}
	}
	req, err := Normalize(cap, operation, normalized)
	if err != nil {
		return req, err
	}
	for kind, values := range refs {
		if len(values) == originalCounts[kind] {
			continue
		}
		if originalCounts[kind] > 0 {
			req.Parameters[kind+"s"] = values[:originalCounts[kind]]
		} else {
			delete(req.Parameters, kind+"s")
		}
	}
	if cap.Adapter == "yunfei_grok" {
		delete(req.Parameters, "image")
	}
	req.Uploads = uploads
	for _, u := range uploads {
		if u.Field == "mask" {
			delete(req.Parameters, "mask")
		}
	}
	return req, nil
}
func base64String(raw []byte) string { return base64.StdEncoding.EncodeToString(raw) }
