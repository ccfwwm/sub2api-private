package repository

import (
	"context"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func TestAccountWithoutCapacityRejectsRequestsEvenInLimitedGroup(t *testing.T) {
	srv := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: srv.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	cache := NewConcurrencyCache(client, 15, 900)
	ctx := service.WithConcurrencyGroup(context.Background(), &service.Group{ID: 11, UserConcurrencyLimit: 1})
	for _, limit := range []int{0, -1} {
		ok, err := cache.AcquireAccountSlot(ctx, 7, limit, "request")
		require.NoError(t, err)
		require.False(t, ok)
	}
	n, err := cache.GetAccountConcurrency(ctx, 7)
	require.NoError(t, err)
	require.Zero(t, n)
}

func TestUserGroupConcurrencyLimitSharesAcrossAPIKeys(t *testing.T) {
	redisServer := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: redisServer.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	cache := NewConcurrencyCache(client, 15, 900)
	ctx := service.WithConcurrencyGroup(context.Background(), &service.Group{ID: 11, UserConcurrencyLimit: 1})

	first, err := cache.AcquireUserSlot(ctx, 42, 5, "request-a")
	require.NoError(t, err)
	require.True(t, first)

	second, err := cache.AcquireUserSlot(ctx, 42, 5, "request-b")
	require.NoError(t, err)
	require.False(t, second)

	require.NoError(t, cache.ReleaseUserSlot(ctx, 42, "request-a"))
	second, err = cache.AcquireUserSlot(ctx, 42, 5, "request-b")
	require.NoError(t, err)
	require.True(t, second)

	groupCache, ok := cache.(interface {
		GetUserGroupConcurrency(context.Context, int64, int64) (int, error)
	})
	require.True(t, ok)
	count, err := groupCache.GetUserGroupConcurrency(context.Background(), 42, 11)
	require.NoError(t, err)
	require.Equal(t, 1, count)
}

func TestUserGroupConcurrencyLimitKeepsUserLimitIndependent(t *testing.T) {
	redisServer := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: redisServer.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	cache := NewConcurrencyCache(client, 15, 900)
	ctx := service.WithConcurrencyGroup(context.Background(), &service.Group{ID: 12, UserConcurrencyLimit: 2})

	for _, requestID := range []string{"request-a", "request-b"} {
		acquired, err := cache.AcquireUserSlot(ctx, 7, 1, requestID)
		require.NoError(t, err)
		if requestID == "request-a" {
			require.True(t, acquired)
		} else {
			// The existing user-level limit remains the smaller effective limit.
			require.False(t, acquired)
		}
	}
}

func TestUserGroupGlobalAndLiveIsolation(t *testing.T) {
	srv := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: srv.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	c, valid := NewConcurrencyCache(client, 15, 900).(*concurrencyCache)
	require.True(t, valid)
	ctx := context.Background()
	group := func(id int64, n int) context.Context {
		return service.WithConcurrencyGroup(ctx, &service.Group{ID: id, UserConcurrencyLimit: n})
	}
	a, b := group(11, 1), group(22, 2)
	take := func(scope context.Context, uid int64, max int, req string, expected bool) {
		ok, err := c.AcquireUserSlot(scope, uid, max, req)
		require.NoError(t, err)
		require.Equal(t, expected, ok, req)
	}
	take(a, 1, 2, "first", true)
	take(a, 1, 2, "first", true)
	take(a, 1, 2, "second", false)
	take(a, 2, 2, "another-user", true)
	take(b, 1, 2, "other-group", true)
	take(b, 1, 2, "global-limit", false)
	n, err := c.GetUserGroupConcurrency(ctx, 1, 22)
	require.NoError(t, err)
	require.Equal(t, 1, n)
	take(a, 3, 0, "unlimited-user", true)
	take(a, 3, 0, "still-group-limited", false)
	take(group(11, 0), 3, 0, "disabled", true)
	ok, err := c.AcquireLiveLease(a, 5, 10, 1, 2, 4, "live", true)
	require.NoError(t, err)
	require.True(t, ok)
	require.NoError(t, c.ReleaseUserSlot(a, 1, "first"))
	ok, err = c.RefreshLiveLease(a, 5, 1, 4, "live")
	require.NoError(t, err)
	require.True(t, ok)
	take(a, 1, 3, "blocked-by-live", false)
	require.NoError(t, c.ReleaseLiveLease(a, 5, 1, 4, "live"))
	take(a, 1, 2, "freed", true)
}

func TestGroupSlotIncludesDurableJobsAndReleasesOnError(t *testing.T) {
	srv := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: srv.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	c, valid := NewConcurrencyCache(client, 15, 900).(*concurrencyCache)
	require.True(t, valid)
	slots := service.NewConcurrencyService(c)
	ctx := service.WithConcurrencyGroup(context.Background(), &service.Group{ID: 7, UserConcurrencyLimit: 2})
	jobs := 1
	var counterErr error
	slots.SetGroupTaskCounter(func(_ context.Context, uid, gid int64) (int, error) {
		require.EqualValues(t, 42, uid)
		require.EqualValues(t, 7, gid)
		return jobs, counterErr
	})
	first, err := slots.AcquireUserSlot(ctx, 42, 5)
	require.NoError(t, err)
	require.True(t, first.Acquired)
	blocked, err := slots.AcquireUserSlot(ctx, 42, 5)
	require.NoError(t, err)
	require.False(t, blocked.Acquired)
	first.ReleaseFunc()
	first.ReleaseFunc()
	jobs = 0
	counterErr = context.Canceled
	_, err = slots.AcquireUserSlot(ctx, 42, 5)
	require.ErrorIs(t, err, context.Canceled)
	n, err := c.GetUserConcurrency(ctx, 42)
	require.NoError(t, err)
	require.Zero(t, n)
	n, err = c.GetUserGroupConcurrency(ctx, 42, 7)
	require.NoError(t, err)
	require.Zero(t, n)
	unscoped, err := slots.AcquireUserSlot(context.Background(), 42, 5)
	require.NoError(t, err)
	require.True(t, unscoped.Acquired)
	unscoped.ReleaseFunc()
}
