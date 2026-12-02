package service

import (
	"context"
	"fmt"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestNewSessionLatencyCanaryKeepsCapacityCostAndCohort(t *testing.T) {
	group := int64(71)
	rule := latencyCanary{Group: group, Model: "test", Effort: "high", Percent: 10, Source: 1, Destination: 2}
	ctx := WithRequestedReasoningEffort(context.Background(), "high")
	count := 0
	for i := 0; i < 1000; i++ {
		order := []accountWithLoad{{account: &Account{ID: 1}}, {account: &Account{ID: 2}}}
		rule.prefer(ctx, &group, "test", fmt.Sprint(i), order, openAILegacyUpstreamRateOrder{})
		if order[0].account.ID == 2 {
			count++
		}
	}
	require.InDelta(t, 100, count, 25)
	rule.Percent = 100
	order := []accountWithLoad{{account: &Account{ID: 1}}, {account: &Account{ID: 2, Priority: 1}}}
	rule.prefer(ctx, &group, "test", "session", order, openAILegacyUpstreamRateOrder{})
	require.Equal(t, int64(1), order[0].account.ID)
	rule.prefer(ctx, &group, "test", "session", order[:1], openAILegacyUpstreamRateOrder{})
}
