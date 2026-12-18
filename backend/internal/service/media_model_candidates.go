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

func (s *AccountTestService) MediaModelCandidates(ctx context.Context, account *Account) ([]MediaModelCandidate, error) {
	if account == nil {
		return nil, ErrAccountNotFound
	}
	catalog, err := s.SyncUpstreamModelCatalog(ctx, account)
	if err != nil {
		return nil, err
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
	for _, id := range catalog.Models {
		add(id, "upstream")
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
	return out, nil
}
