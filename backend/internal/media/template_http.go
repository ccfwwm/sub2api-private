package media

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"strings"
	"sync"
)

func (a *Adapter) submitTemplate(ctx context.Context, cap Capability, req Request, account Account) (UpstreamResult, error) {
	wire := req.Wire
	if wire == nil {
		return UpstreamResult{}, fail(409, "prepared_request_missing", "A template submission requires the priced frozen request")
	}
	var body io.Reader
	contentType := "application/json"
	var raw []byte
	var err error
	var pieces multipartBody
	switch wire.Encoding {
	case "multipart":
		buffer := &bytes.Buffer{}
		writer := multipart.NewWriter(buffer)
		for field, value := range wire.Body {
			values := []any{value}
			if list, ok := value.([]any); ok {
				values = list
			}
			for _, v := range values {
				text, ok := v.(string)
				if !ok {
					encoded, e := json.Marshal(v)
					if e != nil {
						return UpstreamResult{}, e
					}
					text = string(encoded)
				}
				if e := writer.WriteField(field, text); e != nil {
					return UpstreamResult{}, e
				}
			}
		}
		for _, file := range wire.Files {
			header := textproto.MIMEHeader{}
			header.Set("Content-Disposition", fmt.Sprintf(`form-data; name=%q; filename=%q`, file.Field, file.Name))
			header.Set("Content-Type", file.MIME)
			_, e := writer.CreatePart(header)
			if e != nil {
				return UpstreamResult{}, e
			}
			pieces.addFile(buffer, file.Data)
		}
		if err = writer.Close(); err != nil {
			return UpstreamResult{}, err
		}
		contentType = writer.FormDataContentType()
		pieces.append(buffer.Bytes())
		body = &pieces
	case "form":
		values := url.Values{}
		for field, value := range wire.Body {
			if list, ok := value.([]any); ok {
				for _, item := range list {
					values.Add(field, stringValue(item))
				}
			} else {
				values.Set(field, stringValue(value))
			}
		}
		raw = []byte(values.Encode())
		contentType = "application/x-www-form-urlencoded"
	default:
		raw, err = json.Marshal(wire.Body)
		if err != nil {
			return UpstreamResult{}, err
		}
	}
	size := pieces.size
	if body == nil {
		size = int64(len(raw))
		body = bytes.NewReader(raw)
	}
	if size > 256<<20 {
		return UpstreamResult{}, fail(413, "request_too_large", "Encoded request exceeds transport limit")
	}
	if cap.Limits.MaxRequestBytes != nil && size > *cap.Limits.MaxRequestBytes {
		return UpstreamResult{}, fail(413, "request_too_large", "Encoded request exceeds configured limit")
	}
	if observe := account.ObserveSubmission; observe != nil {
		var receipt Submission
		if wire.Encoding == "multipart" {
			receipt = adminSubmissionWithHash(wire.Path, pieces.hash(), wire.Body, wire.Files, req.MaterialRefs, account.Key)
		} else {
			receipt = NewAdminSubmissionWithFiles(wire.Path, raw, wire.Body, wire.Files, req.MaterialRefs, account.Key)
		}
		receipt.Method = wire.Method
		receipt.Encoding = wire.Encoding
		if err = observe(receipt); err != nil {
			return UpstreamResult{}, err
		}
		var receiptMu sync.Mutex
		account.ObserveSubmission = func(update Submission) error {
			receiptMu.Lock()
			defer receiptMu.Unlock()
			receipt.Stage = update.Stage
			if update.ResponseStatusCode != 0 {
				receipt.ResponseStatusCode = update.ResponseStatusCode
			}
			if update.ResponseContentType != "" {
				receipt.ResponseContentType = update.ResponseContentType
			}
			if update.Response != nil {
				receipt.Response = update.Response
			}
			return observe(receipt)
		}
	}
	return a.call(ctx, account, cap, wire.Method, wire.Path, body, contentType, true)
}

func (a *Adapter) pollTemplate(ctx context.Context, task StoredTask, account Account) (UpstreamResult, error) {
	cap := task.Snapshot.Capability
	t := cap.Template
	if t.Query == nil {
		return UpstreamResult{Status: "unknown", Diagnostic: "No read-only query configured; do not resubmit"}, nil
	}
	vars := map[string]string{"task_id": task.UpstreamID, "model": cap.UpstreamModel, "idempotency_key": account.IdempotencyKey}
	path, err := expandTemplateEndpoint(*t.Query, vars)
	if err != nil {
		return UpstreamResult{}, err
	}
	result, err := a.call(ctx, account, cap, t.Query.Method, path, nil, "", false)
	if err == nil && result.Status == "completed" && len(result.Artifacts) == 0 && t.ArtifactList != nil {
		path, err = expandTemplateEndpoint(*t.ArtifactList, vars)
		if err != nil {
			return result, err
		}
		artifacts, err := a.call(ctx, account, cap, t.ArtifactList.Method, path, nil, "", false)
		if err != nil || artifacts.Status == "failed" || len(artifacts.Artifacts) == 0 {
			// The generation succeeded. A result-list failure should only
			// retry delivery of the existing job.
			return UpstreamResult{}, fmt.Errorf("media artifact list is unavailable")
		}
		artifacts.ID = result.ID
		var object map[string]any
		_ = json.Unmarshal(artifacts.Response, &object)
		explicit := false
		for _, p := range t.Response.Status {
			if len(extractValues(object, p)) > 0 {
				explicit = true
			}
		}
		if !explicit {
			artifacts.Status = "completed"
			artifacts.Accepted = true
		}
		result = artifacts
	}
	return result, err
}

// Discovery never publishes models, creates tasks or alters pricing.
func (a *Adapter) DiscoverTemplate(ctx context.Context, t ProtocolTemplate, account Account) ([]string, error) {
	if t.Discovery == nil {
		return nil, fail(422, "discovery_not_configured", "No discovery endpoint configured")
	}
	path, err := expandTemplateEndpoint(*t.Discovery, map[string]string{})
	if err != nil {
		return nil, err
	}
	endpoint, err := originURL(account, path)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	applyTemplateAuth(req, t.Auth, account.Key)
	resp, err := a.Client.Do(protectMediaCredentials(req, account.Key))
	if err != nil {
		return nil, fmt.Errorf("model discovery unavailable")
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("discovery HTTP %d", resp.StatusCode)
	}
	var object map[string]any
	if err = json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&object); err != nil {
		return nil, fmt.Errorf("invalid discovery response")
	}
	out := []string{}
	seen := map[string]bool{}
	for _, p := range t.ModelIDs {
		for _, v := range extractValues(object, p) {
			s, ok := v.(string)
			if ok && s != "" && !strings.ContainsAny(s, "\r\n") && !seen[s] {
				out = append(out, s)
				seen[s] = true
			}
		}
	}
	return out, nil
}
