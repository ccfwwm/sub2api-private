package service

import (
	"context"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestGPTImageAuthCache(t *testing.T) {
	s := new(APIKeyService)
	raw := "synthetic-test"
	stored := ImageDigest(raw)
	require.Equal(t, s.authCacheKey(raw), s.storedKeyCacheID(stored))
	require.Empty(t, DisplayImageKey(stored))
	require.Equal(t, raw, DisplayImageKey(raw))
	_, err := s.GetByKey(context.Background(), stored)
	require.ErrorIs(t, err, ErrAPIKeyNotFound)
	snapshot := s.snapshotFromAPIKey(context.Background(), &APIKey{ID: 10, User: &User{ID: 1}, LegacyImageCompat: true})
	require.True(t, s.snapshotToAPIKey(raw, snapshot).LegacyImageCompat)
}
