package service

import (
	"context"
	"sort"
	"strings"
)

// MediaModelCandidate is a read-only union entry used by the admin model picker.
// It never writes the account model list. The caller can decide which entries to
// add to the current draft.
type MediaModelCandidate struct {
	ModelID        string   `json:"model_id"`
	Sources        []string `json:"sources"`
	MediaType      string   `json:"media_type,omitempty"`
	Configured     bool     `json:"configured"`
	Enabled        bool     `json:"enabled"`
	TemplateStatus string   `json:"template_status"`
	PricingStatus  string   `json:"pricing_status"`
	CannotEnable   string   `json:"cannot_enable_reason,omitempty"`
}

type MediaModelCandidatesResult struct {
	Items           []MediaModelCandidate      `json:"items"`
	DiscoverySource string                     `json:"discovery_source"`
	Warnings        []UpstreamModelSyncWarning `json:"warnings,omitempty"`
	EmptyReason     string                     `json:"empty_reason,omitempty"`
	// GroupID echoes the optional group scope requested by the caller. The
	// account service still supplies account and upstream candidates, while the
	// media effective-directory endpoint supplies group-specific entries.
	GroupID *int64 `json:"group_id,omitempty"`
}

func (s *AccountTestService) MediaModelCandidates(ctx context.Context, account *Account) (MediaModelCandidatesResult, error) {
	result := MediaModelCandidatesResult{DiscoverySource: "account"}
	if account == nil {
		return result, ErrAccountNotFound
	}
	catalog, err := s.SyncUpstreamModelCatalog(ctx, account)
	if err != nil {
		// Media providers frequently do not expose an OpenAI-compatible /models
		// endpoint. Existing account models remain valid candidates in that case.
		result.DiscoverySource = "configured_fallback"
		if syncErr, ok := err.(*UpstreamModelSyncError); ok {
			result.Warnings = append(result.Warnings, UpstreamModelSyncWarning{Code: "upstream_discovery_unavailable", Message: syncErr.SafeMessage()})
		} else {
			result.Warnings = append(result.Warnings, UpstreamModelSyncWarning{Code: "upstream_discovery_unavailable", Message: "上游未提供可用的模型列表，已使用账号现有模型"})
		}
	}
	configured, _ := accountMediaModels(account.Extra)
	byID := make(map[string]*MediaModelCandidate)
	add := func(id, source string) *MediaModelCandidate {
		id = strings.TrimSpace(id)
		if id == "" {
			return nil
		}
		candidate := byID[id]
		if candidate == nil {
			candidate = &MediaModelCandidate{ModelID: id, Sources: []string{}, TemplateStatus: "missing", PricingStatus: "unknown"}
			byID[id] = candidate
		}
		for _, current := range candidate.Sources {
			if current == source {
				return candidate
			}
		}
		candidate.Sources = append(candidate.Sources, source)
		return candidate
	}
	if catalog != nil {
		for _, id := range catalog.Models {
			add(id, "upstream")
		}
		if len(catalog.Models) > 0 {
			result.DiscoverySource = "upstream"
		}
	}
	for _, cap := range configured {
		candidate := add(cap.Model, "account")
		if candidate == nil {
			continue
		}
		candidate.Configured = true
		candidate.Enabled = cap.Enabled
		candidate.MediaType = cap.MediaType
		if cap.TemplateRef != nil {
			candidate.TemplateStatus = "bound"
		} else {
			candidate.TemplateStatus = "missing"
		}
		candidate.PricingStatus = "unknown"
		if !candidate.Enabled {
			candidate.CannotEnable = "model is disabled in the account draft"
		}
		if cap.TemplateRef == nil {
			candidate.CannotEnable = "published protocol template is required"
		}
		if len(cap.Operations) == 0 {
			candidate.CannotEnable = "at least one operation is required"
		}
	}
	out := make([]MediaModelCandidate, 0, len(byID))
	for _, candidate := range byID {
		sort.Strings(candidate.Sources)
		out = append(out, *candidate)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ModelID < out[j].ModelID })
	result.Items = out
	if len(out) == 0 {
		result.EmptyReason = "暂无上游模型列表、账号模型或分组候选模型，请使用手动添加。"
	}
	return result, nil
}
