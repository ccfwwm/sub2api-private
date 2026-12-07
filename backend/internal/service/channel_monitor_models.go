package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

// DiscoverModels reads the catalogue using either the supplied key or the
// credentials of an unchanged saved monitor. The key never enters the result.
func (s *ChannelMonitorService) DiscoverModels(ctx context.Context, provider, endpoint, key string, monitorID int64) ([]string, error) {
	endpoint = normalizeEndpoint(endpoint)
	key = strings.TrimSpace(key)
	if key == "" && monitorID > 0 {
		monitor, err := s.Get(ctx, monitorID)
		if err != nil {
			return nil, err
		}
		if provider == monitor.Provider && endpoint == normalizeEndpoint(monitor.Endpoint) && !monitor.APIKeyDecryptFailed {
			key = monitor.APIKey
		}
	}
	if key == "" {
		return nil, ErrChannelMonitorMissingAPIKey
	}
	if err := validateEndpoint(endpoint); err != nil {
		return nil, err
	}
	base, err := url.Parse(endpoint)
	if err != nil || base.User != nil || base.ForceQuery {
		return nil, ErrChannelMonitorInvalidEndpoint
	}
	path := "/v1/models"
	headers := map[string]string{"Authorization": "Bearer " + key}
	switch provider {
	case MonitorProviderAnthropic:
		headers = map[string]string{"x-api-key": key, "anthropic-version": "2023-06-01"}
	case MonitorProviderGemini:
		headers = map[string]string{"x-goog-api-key": key}
		if strings.HasSuffix(base.Path, "/v1beta") || base.Hostname() == "generativelanguage.googleapis.com" {
			path = "/v1beta/models"
		}
	case MonitorProviderZhipu:
		if strings.HasSuffix(base.Path, "/paas/v4") {
			path = "/models"
		} else if isZhipuOfficialHost(base) {
			path = "/api/paas/v4/models"
		}
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return readMonitorModelList(ctx, monitorHTTPClient, joinURL(endpoint, path), headers)
}

func readMonitorModelList(ctx context.Context, client *http.Client, endpoint string, headers map[string]string) ([]string, error) {
	const maxBytes = 4 << 20
	raw, status, err := doMonitorRequestWithClient(ctx, client, http.MethodGet, endpoint, nil, headers, maxBytes)
	if err != nil || status < 200 || status >= 300 {
		return nil, infraerrors.New(http.StatusBadGateway, "CHANNEL_MONITOR_MODELS_UNAVAILABLE", "Unable to read the upstream model list")
	}
	var payload struct {
		Data   []struct{ ID string }   `json:"data"`
		Models []struct{ Name string } `json:"models"`
	}
	if json.Unmarshal(raw, &payload) != nil || (payload.Data == nil && payload.Models == nil) {
		return nil, infraerrors.New(http.StatusBadGateway, "CHANNEL_MONITOR_MODELS_UNAVAILABLE", "Invalid upstream model list")
	}
	models := make([]string, 0, len(payload.Data)+len(payload.Models))
	for _, item := range payload.Data {
		models = append(models, item.ID)
	}
	for _, item := range payload.Models {
		models = append(models, strings.TrimPrefix(item.Name, "models/"))
	}
	return normalizeModels(models), nil
}
