package loginprotection

import (
	"context"
	"net/netip"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func TestCooldownTiersAndReset(t *testing.T) {
	ctx := context.Background()
	fixture := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: fixture.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	now := time.Now().Truncate(time.Second)
	fixture.SetTime(now)
	advance := func(d time.Duration) {
		now = now.Add(d)
		fixture.FastForward(d)
		fixture.SetTime(now)
	}
	cooldown := NewCooldown(client, "test-key")
	settings := DefaultSettings()
	source := netip.MustParseAddr("8.8.4.4")
	key := cooldown.Key(" Account@Example.com ", source)
	require.Equal(t, key, cooldown.Key("account@example.com", source))
	require.NotEqual(t, key, cooldown.Key("account@example.com", netip.MustParseAddr("8.8.8.8")))
	require.Equal(t,
		cooldown.Key("account@example.com", netip.MustParseAddr("2001:4860:1:1::1")),
		cooldown.Key("account@example.com", netip.MustParseAddr("2001:4860:1:1::2")))

	begin := func() Attempt {
		t.Helper()
		attempt, wait, err := cooldown.Begin(ctx, key)
		require.NoError(t, err)
		require.Zero(t, wait)
		return attempt
	}
	failRound := func(expected time.Duration) {
		t.Helper()
		for i := 0; i < 3; i++ {
			wait, _, err := cooldown.Finish(ctx, begin(), PasswordFailure, settings)
			require.NoError(t, err)
			if i < 2 {
				require.Zero(t, wait)
			} else {
				require.Equal(t, expected, wait)
			}
		}
	}

	for _, tier := range []time.Duration{5 * time.Minute, time.Hour, 6 * time.Hour, 24 * time.Hour, 24 * time.Hour} {
		failRound(tier)
		advance(time.Minute)
		_, wait, err := cooldown.Begin(ctx, key)
		require.NoError(t, err)
		require.Equal(t, tier-time.Minute, wait)
		advance(tier - time.Minute)
	}
	_, session, err := cooldown.Finish(ctx, begin(), TwoFactorPending, settings)
	require.NoError(t, err)
	require.NotNil(t, session)
	// First-factor success alone leaves the tier intact.
	failRound(24 * time.Hour)
	require.NoError(t, cooldown.ResetAfterTwoFactor(ctx, session))
	failRound(5 * time.Minute)
	advance(5*time.Minute + 7*24*time.Hour)
	failRound(5 * time.Minute)
	advance(5 * time.Minute)
	_, _, err = cooldown.Finish(ctx, begin(), LoginSuccess, settings)
	require.NoError(t, err)
	settings.CooldownMinutes[0] = 10
	failRound(10 * time.Minute)
	settings.CooldownMinutes[0] = 20
	_, wait, err := cooldown.Begin(ctx, key)
	require.NoError(t, err)
	require.Equal(t, 10*time.Minute, wait)
}

func TestCooldownSerializesAttemptsAndExpiresAbandonedLease(t *testing.T) {
	ctx := context.Background()
	fixture := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: fixture.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	cooldown := NewCooldown(client, "test-key")
	key := cooldown.Key("a@example.com", netip.MustParseAddr("8.8.4.4"))
	var winners atomic.Int32
	attempts := make(chan Attempt, 20)
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Go(func() {
			attempt, wait, err := cooldown.Begin(ctx, key)
			if err != nil {
				t.Error(err)
			} else if wait == 0 {
				winners.Add(1)
				attempts <- attempt
			}
		})
	}
	wg.Wait()
	require.EqualValues(t, 1, winners.Load())
	abandoned := <-attempts
	fixture.FastForward(16 * time.Second)
	next, wait, err := cooldown.Begin(ctx, key)
	require.NoError(t, err)
	require.Zero(t, wait)
	_, _, err = cooldown.Finish(ctx, abandoned, PasswordFailure, DefaultSettings())
	require.ErrorIs(t, err, ErrAttemptExpired)
	_, _, err = cooldown.Finish(ctx, next, ReleaseAttempt, DefaultSettings())
	require.NoError(t, err)
}
