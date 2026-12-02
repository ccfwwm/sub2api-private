package service

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	"log/slog"
	"os"
)

type latencyCanary struct {
	Group       int64  `json:"group"`
	Model       string `json:"model"`
	Effort      string `json:"effort"`
	Source      int64  `json:"source"`
	Destination int64  `json:"destination"`
	Percent     int    `json:"percent"`
}

var newSessionCanary = loadLatencyCanary()

func loadLatencyCanary() *latencyCanary {
	raw := os.Getenv("SUB2API_TEXT_LATENCY_CANARY")
	if raw == "" {
		return nil
	}
	var rule latencyCanary
	if json.Unmarshal([]byte(raw), &rule) != nil || rule.Group <= 0 || rule.Source <= 0 || rule.Destination <= 0 || rule.Source == rule.Destination || rule.Model == "" || rule.Effort == "" || rule.Percent < 1 || rule.Percent > 100 {
		slog.Warn("invalid_text_latency_canary")
		return nil
	}
	return &rule
}

// Both accounts must already be eligible in the same cost and priority tier.
// A full destination or failed acquisition falls through the normal order.
func (r *latencyCanary) prefer(ctx context.Context, group *int64, model, session string, order []accountWithLoad, cost openAILegacyUpstreamRateOrder) {
	if r == nil || group == nil || *group != r.Group || session == "" || model != r.Model {
		return
	}
	effort := RequestedReasoningEffortFromContext(ctx)
	if effort == nil || *effort != r.Effort {
		return
	}
	digest := sha256.Sum256([]byte(session))
	if int(binary.BigEndian.Uint64(digest[:8])%100) >= r.Percent {
		return
	}
	source, target := -1, -1
	for i, v := range order {
		switch v.account.ID {
		case r.Source:
			source = i
		case r.Destination:
			target = i
		}
	}
	if source < 0 || target <= source {
		return
	}
	a, b := order[source].account, order[target].account
	if a.Priority != b.Priority || a.BillingRateMultiplier() != b.BillingRateMultiplier() || cost.compare(a, b) != 0 {
		return
	}
	order[source], order[target] = order[target], order[source]
	requestID, _ := ctx.Value(ctxkey.RequestID).(string)
	slog.InfoContext(ctx, "text_latency_canary_preferred", "group_id", *group, "model", model, "effort", *effort, "preferred_account", r.Destination, "request_id", requestID)
}
