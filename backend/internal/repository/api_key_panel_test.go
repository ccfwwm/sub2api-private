package repository

import (
	"context"
	"fmt"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestAPIKeyPanelQueries(t *testing.T) {
	repo, client := newAPIKeyRepoSQLite(t)
	ctx := context.Background()
	owner := mustCreateAPIKeyRepoUser(t, ctx, client, "owner@example.com")
	other := mustCreateAPIKeyRepoUser(t, ctx, client, "other@example.com")
	group := client.Group.Create().SetName("batch").SetPlatform(service.PlatformGemini).
		SetAllowBatchImageGeneration(true).SaveX(ctx)
	serviceUnderTest := service.NewAPIKeyService(repo, nil, nil, nil, nil, nil, nil)
	addKey := func(userID int64, name, status string, groupID *int64) int64 {
		key := &service.APIKey{UserID: userID, Key: "test-secret-" + name, Name: name, Status: status, GroupID: groupID}
		require.NoError(t, repo.Create(ctx, key))
		return key.ID
	}
	addKey(other.ID, "hidden", service.StatusActive, &group.ID)
	first := addKey(owner.ID, "earliest", "inactive", &group.ID)
	for i := 0; i < 99; i++ {
		addKey(owner.ID, fmt.Sprintf("name-%d", i), service.StatusActive, nil)
	}
	allowed, err := serviceUnderTest.HasBatchImageKey(ctx, owner.ID)
	require.NoError(t, err)
	require.False(t, allowed)
	last := addKey(owner.ID, "last", service.StatusActive, &group.ID)
	allowed, err = serviceUnderTest.HasBatchImageKey(ctx, owner.ID)
	require.NoError(t, err)
	require.True(t, allowed)
	page, next, err := serviceUnderTest.ListKeyOptions(ctx, owner.ID, 0, "")
	require.NoError(t, err)
	require.Len(t, page, 100)
	require.Equal(t, last, page[0].ID)
	require.Equal(t, page[99].ID, next)
	remaining, next, err := serviceUnderTest.ListKeyOptions(ctx, owner.ID, next, "")
	require.NoError(t, err)
	require.Zero(t, next)
	require.Equal(t, []service.APIKeyOption{{ID: first, Name: "earliest"}}, remaining)
	search, _, err := serviceUnderTest.ListKeyOptions(ctx, owner.ID, 0, "EARL")
	require.NoError(t, err)
	require.Equal(t, remaining, search)
	search, _, err = serviceUnderTest.ListKeyOptions(ctx, owner.ID, 0, "test-secret")
	require.NoError(t, err)
	require.Empty(t, search)
	require.NoError(t, repo.Delete(ctx, last))
	allowed, err = serviceUnderTest.HasBatchImageKey(ctx, owner.ID)
	require.NoError(t, err)
	require.False(t, allowed)
	page, next, err = serviceUnderTest.ListKeyOptions(ctx, owner.ID, 0, "")
	require.NoError(t, err)
	require.Len(t, page, 100)
	require.Zero(t, next)
}
