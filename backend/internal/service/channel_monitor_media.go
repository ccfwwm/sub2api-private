package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/media"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/google/uuid"
)

// Media configuration lives in the existing request snapshot. Old clients,
// duplication and request templates can preserve it without a new API or column.
type MonitorMediaConfig struct {
	Mode     string                       `json:"mode"`
	Revision string                       `json:"revision,omitempty"`
	Models   map[string]MonitorMediaModel `json:"models"`
	TaskAPI  bool                         `json:"task_api,omitempty"`
}

func (s *ChannelMonitorService) SetMediaTemplateStore(store *media.Store) {
	s.mediaTemplateStore = store
}

type MonitorMediaModel struct {
	Capability *media.Capability `json:"capability,omitempty"`
	Operation  string            `json:"operation,omitempty"`
	Parameters map[string]any    `json:"parameters,omitempty"`
}

func monitorMediaConfig(body map[string]any) (MonitorMediaConfig, error) {
	c, err := parseMonitorMediaConfig(body)
	if err != nil || c.Mode != "generation" {
		return c, err
	}
	for model, entry := range c.Models {
		if _, _, err := normalizeMonitorMediaModel(model, entry); err != nil {
			return c, monitorMediaConfigError(model, err)
		}
	}
	return c, nil
}

// Existing journals must remain readable even when their saved monitor settings
// no longer satisfy the requirements for a new generation.
func parseMonitorMediaConfig(body map[string]any) (MonitorMediaConfig, error) {
	c := MonitorMediaConfig{Mode: "connection", Models: map[string]MonitorMediaModel{}}
	if len(body) == 0 {
		return c, nil
	}
	if len(body) != 1 || body["media_monitor"] == nil {
		return c, ErrChannelMonitorInvalidRequestBody
	}
	raw, err := json.Marshal(body["media_monitor"])
	if err != nil || len(raw) > 64<<10 {
		return c, ErrChannelMonitorInvalidRequestBody
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&c); err != nil || (c.Mode != "connection" && c.Mode != "generation") || len(c.Models) > 20 || len(c.Revision) > 100 {
		return c, ErrChannelMonitorInvalidRequestBody
	}
	for model, entry := range c.Models {
		if c.Mode == "connection" {
			if entry.Capability != nil && (entry.Capability.Model != model || strings.TrimSpace(entry.Capability.UpstreamModel) == "") {
				return c, ErrChannelMonitorInvalidRequestBody
			}
			continue
		}
	}
	return c, nil
}

func monitorMediaConfigError(model string, err error) error {
	return infraerrors.BadRequest("CHANNEL_MONITOR_INVALID_REQUEST_BODY", truncateMessage("Media model "+model+": "+err.Error()))
}

func normalizeMonitorMediaModel(model string, entry MonitorMediaModel) (media.Capability, media.Request, error) {
	if entry.Capability == nil || entry.Capability.Model != model || strings.TrimSpace(entry.Capability.UpstreamModel) == "" {
		return media.Capability{}, media.Request{}, fmt.Errorf("configure an exact media capability for model %s", model)
	}
	cap := media.CapabilityDefaults(*entry.Capability)
	if err := media.ValidateCapability(cap, false); err != nil {
		return cap, media.Request{}, err
	}
	if cap.Limits.ObservationSeconds == nil || *cap.Limits.ObservationSeconds < 15 || *cap.Limits.ObservationSeconds > 86400 {
		return cap, media.Request{}, fmt.Errorf("observation limit must be 15-86400 seconds")
	}
	op := entry.Operation
	if op == "" && len(cap.Operations) > 0 {
		op = cap.Operations[0]
	}
	allowed := false
	for _, value := range cap.Operations {
		allowed = allowed || value == op
	}
	if !allowed {
		return cap, media.Request{}, fmt.Errorf("operation is not supported by this model")
	}
	p := minimalTestParameters(cap, "")
	for key, value := range entry.Parameters {
		p[key] = value
	}
	// One output, no materials or streaming in scheduled probes. Generation
	// parameters still go through exactly the same normalizer as business calls.
	if fmt.Sprint(p["n"]) != "<nil>" && fmt.Sprint(p["n"]) != "1" {
		return cap, media.Request{}, fmt.Errorf("monitor probes require one output")
	}
	if cap.MediaType == "audio" {
		var seconds int
		if _, err := fmt.Sscanf(fmt.Sprint(p["seconds"]), "%d", &seconds); err != nil || seconds < 1 || seconds > 600 || fmt.Sprint(seconds) != fmt.Sprint(p["seconds"]) {
			return cap, media.Request{}, fmt.Errorf("audio monitor duration must be an integer between 1 and 600")
		}
	}
	for _, key := range []string{"image", "images", "image_url", "image_urls", "input_reference", "videos", "audios", "reference_image_urls", "reference_video_urls", "reference_audio_urls", "reference_images", "reference_videos", "reference_audios", "mask", "masks", "first_frame", "last_frame", "messages", "contents", "metadata", "generationConfig", "async", "stream"} {
		if _, ok := entry.Parameters[key]; ok {
			return cap, media.Request{}, fmt.Errorf("monitor parameter %s is not supported", key)
		}
	}
	if op == "gemini_image" && cap.Template == nil {
		p["contents"] = []any{map[string]any{"role": "user", "parts": []any{map[string]any{"text": p["prompt"]}}}}
		delete(p, "prompt")
		delete(p, "n")
	}
	if op == "chat_music" && cap.Template == nil {
		p["messages"] = []any{map[string]any{"role": "user", "content": p["prompt"]}}
	}
	raw, _ := json.Marshal(p)
	if len(raw) > 64<<10 {
		return cap, media.Request{}, fmt.Errorf("monitor request exceeds 64 KiB")
	}
	req, err := media.Normalize(cap, op, p)
	return cap, req, err
}

func validateMonitorMediaModels(provider, primary string, extra []string, body map[string]any) error {
	if provider != MonitorProviderImageVideo {
		return nil
	}
	c, err := monitorMediaConfig(body)
	if err != nil {
		return err
	}
	if len(extra) > 19 {
		return ErrChannelMonitorInvalidRequestBody
	}
	if c.Mode == "generation" {
		for _, model := range normalizeModels(append([]string{primary}, extra...)) {
			if _, _, err := normalizeMonitorMediaModel(model, c.Models[model]); err != nil {
				return monitorMediaConfigError(model, err)
			}
		}
	}
	return nil
}

type monitorMediaHeaders struct {
	base    http.RoundTripper
	headers map[string]string
	origin  string
}

func (t monitorMediaHeaders) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.Scheme+"://"+req.URL.Host == t.origin {
		req = req.Clone(req.Context())
		for key, value := range t.headers {
			if !IsForbiddenHeaderName(key) {
				req.Header.Set(key, value)
			}
		}
	}
	return t.base.RoundTrip(req)
}

func monitorMediaClient(m *ChannelMonitor) *http.Client {
	client := *monitorHTTPClient
	client.Timeout = 180 * time.Second
	// Keep safe dialing while giving synchronous media enough time for headers.
	// A custom test transport is preserved.
	if monitorHTTPClient.Timeout == monitorRequestTimeout {
		client = *newSSRFSafeHTTPClient(180 * time.Second)
		client.Transport = &http.Transport{DialContext: safeDialContext, ForceAttemptHTTP2: true,
			MaxIdleConns: 16, IdleConnTimeout: monitorIdleConnTimeout,
			TLSHandshakeTimeout: monitorTLSHandshakeTimeout, ResponseHeaderTimeout: 600 * time.Second}
	}
	if client.Transport == nil {
		client.Transport = http.DefaultTransport
	}
	origin, _ := extractOrigin(m.Endpoint)
	client.Transport = monitorMediaHeaders{base: client.Transport, headers: m.ExtraHeaders, origin: origin}
	// Redirects must never forward custom credentials to another origin.
	client.CheckRedirect = func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }
	return &client
}

func runMonitorMediaConnection(ctx context.Context, m *ChannelMonitor, c MonitorMediaConfig, client *http.Client) []*CheckResult {
	models := normalizeModels(append([]string{m.PrimaryModel}, m.ExtraModels...))
	start := time.Now()
	endpoint := strings.TrimRight(m.Endpoint, "/")
	if !strings.HasSuffix(endpoint, "/v1") {
		endpoint += "/v1"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"/models", nil)
	available := map[string]bool{}
	message := ""
	if err == nil {
		req.Header.Set("Authorization", "Bearer "+m.APIKey)
		var resp *http.Response
		resp, err = client.Do(req)
		if err == nil {
			defer func() { _ = resp.Body.Close() }()
			var payload struct {
				Data []struct {
					ID string `json:"id"`
				} `json:"data"`
			}
			raw, readErr := io.ReadAll(io.LimitReader(resp.Body, (1<<20)+1))
			if resp.StatusCode < 200 || resp.StatusCode >= 300 {
				message = fmt.Sprintf("connection: upstream HTTP %d; no generation", resp.StatusCode)
			} else if readErr != nil || len(raw) > 1<<20 || json.Unmarshal(raw, &payload) != nil || payload.Data == nil {
				message = "connection: invalid model-list response; no generation"
			} else {
				for _, item := range payload.Data {
					available[item.ID] = true
				}
			}
		}
	}
	if err != nil {
		message = "connection: request unavailable; no generation"
	}
	latency := int(time.Since(start).Milliseconds())
	results := make([]*CheckResult, 0, len(models))
	for _, model := range models {
		res := &CheckResult{Model: model, Status: MonitorStatusError, Message: message, LatencyMs: &latency, CheckedAt: start}
		upstream := model
		if entry := c.Models[model]; entry.Capability != nil {
			upstream = entry.Capability.UpstreamModel
		}
		if message == "" {
			res.Status, res.Message = MonitorStatusFailed, "connection: model is not advertised; generation not checked"
			if available[upstream] {
				res.Status, res.Message = MonitorStatusOperational, "connection: model advertised; generation not checked"
			}
		}
		results = append(results, res)
	}
	return results
}

// A durable encrypted acceptance journal is written BEFORE the billable POST.
// Pending tasks are polled by later checks. Terminal failures are recorded for
// this check and a new availability probe may be submitted by the next check.
type monitorMediaTask struct {
	ReceiptVersion      int              `json:"receipt_version,omitempty"`
	HistoryPersisted    bool             `json:"history_persisted,omitempty"`
	Receipt             *CheckResult     `json:"receipt,omitempty"`
	CompletedAt         *time.Time       `json:"completed_at,omitempty"`
	Revision            string           `json:"revision"`
	Fingerprint         string           `json:"fingerprint"`
	StartedAt           time.Time        `json:"started_at"`
	NextRetryAt         time.Time        `json:"next_retry_at,omitempty"`
	RetryAttempts       int              `json:"retry_attempts,omitempty"`
	State               string           `json:"state"`
	ExplicitReject      bool             `json:"explicit_reject,omitempty"`
	AcceptanceUncertain bool             `json:"acceptance_uncertain,omitempty"`
	UpstreamID          string           `json:"upstream_id"`
	ResultStatus        string           `json:"result_status,omitempty"`
	Message             string           `json:"message,omitempty"`
	Capability          media.Capability `json:"capability"`
	Account             media.Account    `json:"account"`
	Operation           string           `json:"operation,omitempty"`
	IdempotencyKey      string           `json:"idempotency_key,omitempty"`
}

func (s *ChannelMonitorService) monitorMediaStatePath(id int64, model string) string {
	root := os.Getenv("SUB2API_MONITOR_DATA_DIR")
	if root == "" {
		root = filepath.Join("data", "channel-monitor-tasks")
	}
	return filepath.Join(root, fmt.Sprintf("%d-%x.state", id, sha256.Sum256([]byte(model))))
}

// archiveMonitorMediaTask moves a completed probe journal out of the active
// slot. The encrypted file remains available for incident review, while the
// next monitor cycle gets a fresh journal and idempotency key.
func (s *ChannelMonitorService) archiveMonitorMediaTask(path string, id int64, model string) error {
	root := filepath.Join(filepath.Dir(path), "history")
	if err := os.MkdirAll(root, 0700); err != nil {
		return err
	}
	archive := filepath.Join(root, fmt.Sprintf("%d-%x-%s.state", id, sha256.Sum256([]byte(model)), uuid.NewString()))
	if err := os.Rename(path, archive); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	return syncMonitorDir(root)
}

// ConfirmMediaTaskReset clears a blocked task only after an administrator has
// reconciled its upstream state. A known active task remains query-only.
func (s *ChannelMonitorService) ConfirmMediaTaskReset(ctx context.Context, id int64, model string, confirmed bool) error {
	if !confirmed || strings.TrimSpace(model) == "" {
		return infraerrors.BadRequest("CHANNEL_MONITOR_MEDIA_RESET_CONFIRMATION_REQUIRED", "Confirm the upstream task was checked before retrying")
	}
	m, err := s.Get(ctx, id)
	if err != nil {
		return err
	}
	allowed := false
	for _, candidate := range normalizeModels(append([]string{m.PrimaryModel}, m.ExtraModels...)) {
		allowed = allowed || candidate == model
	}
	if m.Provider != MonitorProviderImageVideo || !allowed {
		return infraerrors.BadRequest("CHANNEL_MONITOR_MEDIA_MODEL_INVALID", "Model is not part of this media monitor")
	}
	lock, _ := s.mediaMonitorLocks.LoadOrStore(id, &sync.Mutex{})
	mu, ok := lock.(*sync.Mutex)
	if !ok || !mu.TryLock() {
		return infraerrors.Conflict("CHANNEL_MONITOR_MEDIA_CHECK_RUNNING", "A media check is still running")
	}
	defer mu.Unlock()

	path := s.monitorMediaStatePath(id, model)
	stored, err := os.ReadFile(path)
	if err != nil {
		return infraerrors.BadRequest("CHANNEL_MONITOR_MEDIA_TASK_NOT_BLOCKED", "No blocked media task is available to reset")
	}
	plain, err := s.encryptor.Decrypt(string(stored))
	var task monitorMediaTask
	if err != nil || json.Unmarshal([]byte(plain), &task) != nil {
		return infraerrors.BadRequest("CHANNEL_MONITOR_MEDIA_JOURNAL_UNREADABLE", "The task journal cannot be safely reset")
	}
	resettable := task.ResultStatus == MonitorStatusFailed || task.ResultStatus == MonitorStatusError && task.UpstreamID == ""
	if task.State != "blocked" || task.ExplicitReject || !resettable {
		return infraerrors.BadRequest("CHANNEL_MONITOR_MEDIA_TASK_NOT_RESETTABLE", "Only an unresolved or terminal failed task can be reset")
	}
	if task.UpstreamID != "" && task.ResultStatus != MonitorStatusFailed {
		return infraerrors.BadRequest("CHANNEL_MONITOR_MEDIA_TASK_STILL_QUERYABLE", "The original task has an ID and must be queried instead of resubmitted")
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("reset media task journal: %w", err)
	}
	return nil
}

func (s *ChannelMonitorService) saveMonitorMediaTask(path string, task monitorMediaTask) error {
	task.Message = truncateMessage(task.Message)
	raw, err := json.Marshal(task)
	if err != nil {
		return err
	}
	sealed, err := s.encryptor.Encrypt(string(raw))
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".journal-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(f.Name()) }()
	if _, err = f.WriteString(sealed); err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Rename(f.Name(), path); err != nil {
		return err
	}
	// Persist the directory entry too, so a host crash cannot lose the journal
	// after the upstream has accepted a request. Windows lacks directory fsync.
	if runtime.GOOS != "windows" {
		dir, err := os.Open(filepath.Dir(path))
		if err != nil {
			return err
		}
		defer func() { _ = dir.Close() }()
		return dir.Sync()
	}
	return nil
}

func (s *ChannelMonitorService) runMediaMonitor(ctx context.Context, m *ChannelMonitor) []*CheckResult {
	lock, _ := s.mediaMonitorLocks.LoadOrStore(m.ID, &sync.Mutex{})
	mu, ok := lock.(*sync.Mutex)
	if !ok || !mu.TryLock() {
		return []*CheckResult{{Model: m.PrimaryModel, Status: MonitorStatusPending, Message: "media: detection already running", CheckedAt: time.Now()}}
	}
	defer mu.Unlock()
	c, err := parseMonitorMediaConfig(m.BodyOverride)
	if err != nil {
		return []*CheckResult{{Model: m.PrimaryModel, Status: MonitorStatusError, Message: "media: invalid configuration", CheckedAt: time.Now()}}
	}
	client := monitorMediaClient(m)
	if c.Mode == "connection" {
		return runMonitorMediaConnection(ctx, m, c, client)
	}
	results := []*CheckResult{}
	for _, model := range normalizeModels(append([]string{m.PrimaryModel}, m.ExtraModels...)) {
		if ctx.Err() != nil {
			results = append(results, &CheckResult{Model: model, Status: MonitorStatusError, Message: "media: detection deadline reached; no submission", CheckedAt: time.Now()})
			continue
		}
		results = append(results, s.runMonitorMediaGeneration(ctx, m, model, c, client))
	}
	return results
}

func (s *ChannelMonitorService) runMonitorMediaGeneration(ctx context.Context, m *ChannelMonitor, model string, c MonitorMediaConfig, client *http.Client) *CheckResult {
	res := &CheckResult{Model: model, Status: MonitorStatusError, CheckedAt: time.Now()}
	start := time.Now()
	var task monitorMediaTask
	replayingReceipt := false
	kind := "image"
	if cap := c.Models[model].Capability; cap != nil {
		kind = cap.MediaType
	}
	policy := resolveMonitorPolicy(m.ProbeConfig, model, kind)
	local := *client
	local.Timeout = policy.RequestTimeout
	client = &local
	ctx, cancel := context.WithTimeout(ctx, 2*policy.RequestTimeout)
	defer cancel()
	defer func() {
		if replayingReceipt {
			return
		}
		ms := int(time.Since(start).Milliseconds())
		res.RequestLatencyMs = &ms
		total := ms
		if !task.StartedAt.IsZero() && task.CompletedAt != nil {
			total = int(task.CompletedAt.Sub(task.StartedAt).Milliseconds())
		}
		res.LatencyMs = &total
		if res.Status == MonitorStatusOperational || res.Status == MonitorStatusDegraded {
			finalizeOperationalOrDegraded(res, time.Duration(total)*time.Millisecond, total, policy.NormalLatency)
		}
		if task.IdempotencyKey != "" {
			res.SampleID = task.IdempotencyKey
		}
		res.Message = truncateMessage(res.Message)
		if task.ReceiptVersion > 0 && task.IdempotencyKey != "" && res.Status != MonitorStatusPending {
			copy := *res
			task.Receipt = &copy
			task.HistoryPersisted = false
			if err := s.saveMonitorMediaTask(s.monitorMediaStatePath(m.ID, model), task); err != nil {
				res.Status = MonitorStatusError
				res.Message = "generation: result receipt could not be persisted; no resubmission"
			}
		}
	}()
	path := s.monitorMediaStatePath(m.ID, model)
	stored, readErr := os.ReadFile(path)
	archived := false
	if readErr == nil {
		plain, decryptErr := s.encryptor.Decrypt(string(stored))
		if decryptErr != nil || json.Unmarshal([]byte(plain), &task) != nil {
			res.Message = "generation: task journal unreadable; no resubmission"
			return res
		}
		if task.Capability.MediaType != "" {
			policy = resolveMonitorPolicy(m.ProbeConfig, model, task.Capability.MediaType)
			client.Timeout = policy.RequestTimeout
		}
		// A terminal result is safe to replace only after its history row was
		// committed. Before that acknowledgement, replay the receipt so a
		// restart cannot submit a billable probe twice. Once acknowledged, move
		// the old encrypted journal to history and start an independent cycle.
		retryWaiting := task.ExplicitReject && !task.NextRetryAt.IsZero() && time.Now().Before(task.NextRetryAt)
		if !retryWaiting && task.HistoryPersisted && task.ResultStatus != MonitorStatusPending && (task.ResultStatus != "" || task.Receipt != nil) {
			if err := s.archiveMonitorMediaTask(path, m.ID, model); err != nil {
				res.Message = "generation: previous task could not be archived; no resubmission"
				return res
			}
			readErr = os.ErrNotExist
			task = monitorMediaTask{}
			archived = true
		}
		if !archived {
			if task.ReceiptVersion > 0 && !task.HistoryPersisted && (task.Receipt != nil || task.State == "completed" || task.State == "blocked") {
				if task.Receipt != nil {
					*res = *task.Receipt
					replayingReceipt = true
					return res
				}
				res.Status = task.ResultStatus
				if res.Status == "" {
					res.Status = MonitorStatusError
				}
				res.SampleID = task.IdempotencyKey
				res.Message = task.Message
				return res
			}
			if task.StartedAt.IsZero() {
				task.StartedAt = start
			}
			canRecover := task.Account.TaskAPI || task.Capability.Template != nil && task.Capability.Template.Recover != nil
			if task.State == "submitting" && task.UpstreamID == "" && !canRecover {
				task.State = "blocked"
				task.ResultStatus = MonitorStatusFailed
				task.AcceptanceUncertain = true
				task.Message = "generation: previous submission outcome is uncertain; this probe failed without a user prompt; no resubmission"
				if s.saveMonitorMediaTask(path, task) != nil {
					res.Message = "generation: task journal update failed; no resubmission"
					return res
				}
				res.Status, res.Message = task.ResultStatus, task.Message
				return res
			}
			if task.State == "blocked" && task.UpstreamID == "" && task.ResultStatus == MonitorStatusError {
				// Older journals exposed an error plus a manual reset prompt for the
				// same unresolved submission. Keep the result failed and query-only.
				task.ResultStatus = MonitorStatusFailed
				task.AcceptanceUncertain = true
				task.Message = "generation: previous submission outcome is uncertain; this probe failed without a user prompt; keep checking the original task; no resubmission"
				if s.saveMonitorMediaTask(path, task) != nil {
					res.Message = "generation: task journal update failed; no resubmission"
					return res
				}
				res.Status, res.Message = task.ResultStatus, task.Message
				return res
			}
			if task.Revision != c.Revision && task.ResultStatus == MonitorStatusFailed && !task.AcceptanceUncertain {
				readErr = os.ErrNotExist
			} else if task.ExplicitReject && !task.NextRetryAt.IsZero() {
				if time.Now().Before(task.NextRetryAt) {
					res.Status = MonitorStatusFailed
					res.Message = task.Message + "; retry available after " + task.NextRetryAt.UTC().Format(time.RFC3339)
					return res
				}
				readErr = os.ErrNotExist
			} else if task.State != "completed" && (task.Account.BaseURL != m.Endpoint || task.Account.Key != m.APIKey) {
				res.Message = "generation: 配置已变化，需核对原任务后恢复；no resubmission"
				return res
			}
		}
	} else if !os.IsNotExist(readErr) {
		res.Message = "generation: task journal unavailable; no submission"
		return res
	}
	adapter := &media.Adapter{Client: client}
	var upstream media.UpstreamResult
	var err error
	submittedThisCheck := false
	if os.IsNotExist(readErr) || task.State == "completed" {
		entry := c.Models[model]
		if entry.Capability == nil {
			res.Message = "generation: select an explicit protocol template; no submission"
			return res
		}
		if s.mediaTemplateStore != nil {
			resolved, resolveErr := s.mediaTemplateStore.ResolveTemplates(ctx, []media.Capability{*entry.Capability})
			if resolveErr != nil || len(resolved) != 1 || resolved[0].Template == nil {
				res.Message = "generation: published protocol template required; no submission"
				return res
			}
			entry.Capability = &resolved[0]
		}
		if entry.Capability.Template == nil || entry.Capability.Template.Status != "enabled" {
			res.Message = "generation: published protocol template required; no submission"
			return res
		}
		limit := policy.RequestTimeout
		if entry.Capability.Template.Mode == "async" {
			limit = policy.ObservationTimeout
		} else if kind == "video" {
			policy = resolveMonitorPolicy(m.ProbeConfig, model, "video_sync")
		}
		if policy.NormalLatency >= limit {
			res.Message = "generation: normal latency must be below the resolved protocol timeout; no submission"
			return res
		}
		entry.Parameters = cloneMonitorMediaParameters(entry.Parameters)
		if strings.TrimSpace(policy.Prompt) != "" {
			entry.Parameters["prompt"] = policy.Prompt
		}
		cap, req, normalizeErr := normalizeMonitorMediaModel(model, entry)
		if normalizeErr != nil {
			res.Message = "generation: invalid model parameters"
			return res
		}
		raw, _ := json.Marshal([]any{m.Endpoint, m.APIKey, m.ExtraHeaders, cap, req, c.Revision})
		task = monitorMediaTask{ReceiptVersion: 1, StartedAt: start, State: "submitting", Revision: c.Revision, Capability: cap,
			Fingerprint: fmt.Sprintf("%x", sha256.Sum256(raw)), Operation: string(req.Operation),
			IdempotencyKey: "monitor-" + uuid.NewString(),
			Account:        media.Account{BaseURL: m.Endpoint, Key: m.APIKey, TaskAPI: c.TaskAPI}}
		task.Account.IdempotencyKey = task.IdempotencyKey
		if s.saveMonitorMediaTask(path, task) != nil {
			res.Message = "generation: cannot persist acceptance journal; no submission"
			return res
		}
		if cap.Template != nil {
			wire, e := media.BuildTemplateRequest(ctx, client, cap, req)
			if e != nil {
				res.Message = "generation: template request invalid; no submission"
				return res
			}
			req.Wire = &wire
		}
		upstream, err = adapter.Submit(ctx, cap, req, task.Account)
		submittedThisCheck = true
	} else {
		canRecover := task.Account.TaskAPI || task.Capability.Template != nil && task.Capability.Template.Recover != nil
		if task.UpstreamID == "" && canRecover && task.IdempotencyKey != "" {
			task.Account.IdempotencyKey = task.IdempotencyKey
			upstream, err = recoverMonitorMediaTask(ctx, adapter, task)
			if err != nil {
				res.Status = MonitorStatusFailed
				res.Message = "generation: original task recovery unavailable; this availability probe failed without a user prompt; retry recovery on a later check; no resubmission"
				return res
			}
			if upstream.ID == "" {
				task.State = "unknown"
				task.AcceptanceUncertain = true
				res.Status = unresolvedMonitorTaskStatus(task, policy.ObservationTimeout)
				res.Message = unresolvedMonitorTaskMessage(res.Status)
				task.ResultStatus, task.Message = res.Status, res.Message
				if s.saveMonitorMediaTask(path, task) != nil {
					res.Status, res.Message = MonitorStatusError, "generation: task journal update failed; no resubmission"
				}
				return res
			}
			task.UpstreamID = upstream.ID
			task.State = "in_progress"
		}
		if (task.State == "blocked" && task.ResultStatus == MonitorStatusFailed) || task.UpstreamID == "" {
			if task.ResultStatus == MonitorStatusFailed {
				res.Status = MonitorStatusFailed
			}
			res.Message = task.Message
			if res.Message == "" {
				res.Status = MonitorStatusFailed
				res.Message = "generation: previous probe stopped; this availability probe failed; a later check will try again; no resubmission in this request"
			}
			return res
		}

		if upstream.ID == "" {
			upstream, err = adapter.Poll(ctx, media.StoredTask{UpstreamID: task.UpstreamID, Snapshot: media.Snapshot{Capability: task.Capability}}, task.Account)
		}
	}
	if err != nil {
		if submittedThisCheck {
			task.State = "blocked"
			task.ResultStatus = MonitorStatusFailed
			task.AcceptanceUncertain = true
			diagnostic := monitorMediaDiagnostic(media.UpstreamResult{Diagnostic: err.Error()}, m)
			task.Message = "generation: " + diagnostic + "; submission outcome is uncertain; this probe failed without a user prompt; keep checking the original task; no resubmission"
			task.Message = truncateMessage(task.Message)
			if s.saveMonitorMediaTask(path, task) != nil {
				res.Status, res.Message = MonitorStatusError, "generation: submission outcome uncertain and journal update failed; no resubmission"
				return res
			}
			res.Status, res.Message = task.ResultStatus, task.Message
			return res
		}
		res.Message = "generation: 原任务查询暂不可用；保留任务 " + task.UpstreamID + "，下次继续查询"
		return res
	}
	if upstream.ID != "" {
		task.UpstreamID = upstream.ID
	}
	switch upstream.Status {
	case "in_progress":
		task.State = "in_progress"
		if task.UpstreamID == "" {
			canRecover := task.Account.TaskAPI || task.Capability.Template != nil && task.Capability.Template.Recover != nil
			task.State = "blocked"
			if canRecover {
				task.State = "unknown"
			}
			task.AcceptanceUncertain = true
			res.Status = MonitorStatusFailed
			res.Message = "generation: accepted response missing task ID; submission outcome is uncertain; this availability probe failed without a user prompt; the original task will be recovered when supported; no resubmission"
			if canRecover {
				res.Status = unresolvedMonitorTaskStatus(task, policy.ObservationTimeout)
				res.Message = unresolvedMonitorTaskMessage(res.Status)
			}
			break
		}
		res.Status, res.Message = MonitorStatusPending, "generation: task in progress; 下次只查询原任务 "+task.UpstreamID
		if time.Since(task.StartedAt) > policy.ObservationTimeout {
			res.Status = MonitorStatusFailed
			res.Message = "generation: observation deadline exceeded; original task retained for recovery; no resubmission"
		}
	case "completed":
		task.AcceptanceUncertain = false
		completed := time.Now()
		task.CompletedAt = &completed
		if err := media.ValidateMonitorArtifacts(ctx, client, task.Capability, upstream.Artifacts, task.Account); err != nil {
			task.State, res.Status, res.Message = "blocked", MonitorStatusFailed, "generation: result is not a valid deliverable artifact; this availability probe failed; a later check will try again; no resubmission in this request"
		} else {
			task.State, res.Status, res.Message = "completed", MonitorStatusOperational, "generation: 已校验实际 "+task.Capability.MediaType+" 文件；任务 "+task.UpstreamID
		}
	case "failed":
		completed := time.Now()
		task.CompletedAt = &completed
		task.State, res.Status = "blocked", MonitorStatusFailed
		task.AcceptanceUncertain = submittedThisCheck && !upstream.Rejected
		res.Message = "generation: " + monitorMediaDiagnostic(upstream, m)
		if task.AcceptanceUncertain {
			res.Message += "; submission outcome is uncertain; this check failed without a user prompt; keep checking the original task; no resubmission"
		} else if submittedThisCheck && upstream.Rejected && upstream.Retryable {
			delay := upstream.RetryAfter
			if delay <= 0 {
				shift := min(task.RetryAttempts, 6)
				delay = 30 * time.Second * time.Duration(1<<shift)
			}
			if delay > 24*time.Hour {
				delay = 24 * time.Hour
			}
			task.ExplicitReject = true
			task.RetryAttempts++
			task.NextRetryAt = time.Now().Add(delay)
			res.Message += "; explicitly rejected; retry after " + task.NextRetryAt.UTC().Format(time.RFC3339) + " on a later check; no resubmission in this request"
		} else {
			res.Message += "; this availability probe failed; a later check will try again; no resubmission in this request"
		}
	default:
		// An unknown response is unresolved, not a terminal generation failure.
		// Keep it out of availability samples until the observation deadline,
		// and only query the original operation while acceptance is uncertain.
		canRecover := task.Account.TaskAPI || task.Capability.Template != nil && task.Capability.Template.Recover != nil
		task.AcceptanceUncertain = true
		if task.UpstreamID != "" || canRecover {
			task.State = "unknown"
			res.Status = unresolvedMonitorTaskStatus(task, policy.ObservationTimeout)
			res.Message = unresolvedMonitorTaskMessage(res.Status)
		} else {
			task.State = "blocked"
			res.Status = MonitorStatusFailed
			res.Message = "generation: " + monitorMediaDiagnostic(upstream, m) + "; submission outcome is uncertain; this availability probe failed without a user prompt; no resubmission"
		}
	}
	res.Message = truncateMessage(res.Message)
	task.ResultStatus, task.Message = res.Status, res.Message
	if s.saveMonitorMediaTask(path, task) != nil {
		res.Status, res.Message = MonitorStatusError, "generation: result journal could not be persisted; no resubmission"
	}
	res.Message = truncateMessage(res.Message)
	return res
}

func unresolvedMonitorTaskStatus(task monitorMediaTask, timeout time.Duration) string {
	if timeout > 0 && !task.StartedAt.IsZero() && time.Since(task.StartedAt) >= timeout {
		return MonitorStatusFailed
	}
	return MonitorStatusPending
}

func unresolvedMonitorTaskMessage(status string) string {
	if status == MonitorStatusFailed {
		return "generation: acceptance remains unresolved after the observation deadline; original task retained for read-only reconciliation; no resubmission"
	}
	return "generation: acceptance is unresolved; original task retained for read-only reconciliation; no resubmission"
}

func recoverMonitorMediaTask(ctx context.Context, adapter *media.Adapter, task monitorMediaTask) (media.UpstreamResult, error) {
	cap := task.Capability
	op := task.Operation
	if op == "" && len(cap.Operations) == 1 {
		op = cap.Operations[0]
	}
	if cap.Template == nil && task.Account.TaskAPI {
		// Read-only compatibility for journals written before templates existed.
		// This endpoint is never used to infer a protocol for a new submission.
		if op == "" {
			return media.UpstreamResult{Status: "unknown", Diagnostic: "Original operation was not recorded; no resubmission"}, nil
		}
		cap.Template = &media.ProtocolTemplate{Auth: media.TemplateAuth{Mode: "bearer"},
			Recover: &media.TemplateEndpoint{Method: http.MethodGet, Path: "/v1/media/tasks/recover",
				Query: map[string]string{"idempotency_key": "{idempotency_key}", "operation": op}},
			Response: media.TemplateResponse{TaskID: []string{"id", "task_id"}, Status: []string{"status", "state"},
				States: map[string]string{"queued": "in_progress", "pending": "in_progress", "running": "in_progress", "processing": "in_progress", "in_progress": "in_progress", "completed": "completed", "success": "completed", "succeeded": "completed", "failed": "failed", "error": "failed", "cancelled": "failed", "canceled": "failed"}}}
	}
	result, err := adapter.Recover(ctx, task.Account, cap, op)
	if err == nil && task.Capability.Template == nil && result.ID != "" && result.Status == "completed" {
		// The legacy recovery endpoint identifies the original task; fetch its
		// complete result with the original parser before validating artifacts.
		return adapter.Poll(ctx, media.StoredTask{UpstreamID: result.ID, Snapshot: media.Snapshot{Capability: task.Capability}}, task.Account)
	}
	return result, err
}

// Keep the upstream's actionable error instead of replacing a definite 4xx
// rejection with an ambiguous acceptance warning on the next check. Never put
// the complete response or credentials in the monitor history.
func monitorMediaDiagnostic(result media.UpstreamResult, m *ChannelMonitor) string {
	message := result.Diagnostic
	var payload struct {
		Message string          `json:"message"`
		Error   json.RawMessage `json:"error"`
	}
	if json.Unmarshal(result.Response, &payload) == nil {
		detail := payload.Message
		var nested struct {
			Message string `json:"message"`
		}
		if json.Unmarshal(payload.Error, &nested) == nil && nested.Message != "" {
			detail = nested.Message
		} else {
			var text string
			if json.Unmarshal(payload.Error, &text) == nil && text != "" {
				detail = text
			}
		}
		if detail != "" {
			message += ": " + detail
		}
	}
	if message == "" {
		message = "upstream generation failed"
	}
	for _, secret := range append([]string{m.APIKey}, monitorMediaHeaderValues(m.ExtraHeaders)...) {
		if secret != "" {
			message = strings.ReplaceAll(message, secret, "[redacted]")
		}
	}
	return truncateMessage(sanitizeErrorMessage(strings.Join(strings.Fields(message), " ")))
}

func monitorMediaHeaderValues(headers map[string]string) []string {
	values := make([]string, 0, len(headers))
	for _, value := range headers {
		values = append(values, value)
	}
	return values
}

func cloneMonitorMediaParameters(v map[string]any) map[string]any {
	out := make(map[string]any, len(v))
	for k, x := range v {
		out[k] = x
	}
	return out
}

// Poll accepted tasks independently of the paid generation interval. A terminal
// model is removed from the poll set so another model cannot resubmit it.
func (s *ChannelMonitorService) awaitMediaResults(ctx context.Context, m *ChannelMonitor, results []*CheckResult) ([]*CheckResult, error) {
	c, err := parseMonitorMediaConfig(m.BodyOverride)
	if err != nil {
		return results, err
	}
	if c.Mode != "generation" {
		return results, nil
	}
	intervals, nextPoll := map[string]time.Duration{}, map[string]time.Time{}
	pollable := map[string]bool{}
	isAcceptanceUnknown := func(model string) bool {
		b, e := os.ReadFile(s.monitorMediaStatePath(m.ID, model))
		if e != nil {
			return false
		}
		plain, e := s.encryptor.Decrypt(string(b))
		if e != nil {
			return false
		}
		var task monitorMediaTask
		return json.Unmarshal([]byte(plain), &task) == nil && task.State == "unknown"
	}
	for _, v := range results {
		cap := c.Models[v.Model].Capability
		// The frozen journal is authoritative after template edits or a restart.
		if b, e := os.ReadFile(s.monitorMediaStatePath(m.ID, v.Model)); e == nil {
			if plain, e := s.encryptor.Decrypt(string(b)); e == nil {
				var task monitorMediaTask
				if json.Unmarshal([]byte(plain), &task) == nil {
					cap = &task.Capability
				}
			}
		}
		seconds := 15
		if cap != nil {
			if cap.Delivery.PollSeconds > 0 {
				seconds = cap.Delivery.PollSeconds
			}
			if cap.Template != nil && cap.Template.PollSeconds > 0 {
				seconds = cap.Template.PollSeconds
			}
		}
		intervals[v.Model] = time.Duration(seconds) * time.Second
		nextPoll[v.Model] = time.Now().Add(intervals[v.Model])
		pollable[v.Model] = !isAcceptanceUnknown(v.Model)
	}
	for {
		pending := false
		var due time.Time
		for _, v := range results {
			if v.Status == MonitorStatusPending && pollable[v.Model] {
				pending = true
				if due.IsZero() || nextPoll[v.Model].Before(due) {
					due = nextPoll[v.Model]
				}
			}
		}
		if !pending {
			return results, nil
		}
		wait := time.Until(due)
		if wait < 0 {
			wait = 0
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return results, ctx.Err()
		case <-timer.C:
		}
		for i, v := range results {
			if v.Status != MonitorStatusPending || !pollable[v.Model] || time.Now().Before(nextPoll[v.Model]) {
				continue
			}
			single := *m
			single.PrimaryModel = v.Model
			single.ExtraModels = nil
			next := s.runMediaMonitor(ctx, &single)
			if len(next) > 0 {
				results[i] = next[0]
			}
			pollable[v.Model] = !isAcceptanceUnknown(v.Model)
			nextPoll[v.Model] = time.Now().Add(intervals[v.Model])
		}
		saveCtx, stop := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		err = s.persistCheckResults(saveCtx, m, results)
		stop()
		if err != nil {
			return results, err
		}
	}
}

// A successful database commit acknowledges the exact encrypted task receipt.
// A crash before this write replays the same sample without a billable POST.
func (s *ChannelMonitorService) acknowledgeMediaReceipts(m *ChannelMonitor, results []*CheckResult) error {
	if m.Provider != MonitorProviderImageVideo {
		return nil
	}
	for _, r := range results {
		if r.Status == MonitorStatusPending || r.SampleID == "" {
			continue
		}
		path := s.monitorMediaStatePath(m.ID, r.Model)
		b, err := os.ReadFile(path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		plain, err := s.encryptor.Decrypt(string(b))
		if err != nil {
			return err
		}
		var task monitorMediaTask
		if err = json.Unmarshal([]byte(plain), &task); err != nil {
			return err
		}
		if task.IdempotencyKey != r.SampleID || task.ReceiptVersion == 0 {
			continue
		}
		task.HistoryPersisted = true
		if err = s.saveMonitorMediaTask(path, task); err != nil {
			return err
		}
	}
	return nil
}
