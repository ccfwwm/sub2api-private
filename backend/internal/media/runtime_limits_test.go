package media

import (
	"context"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestRuntimeReservesAndResize(t *testing.T) {
	rt := newRuntime()
	record := RuntimeRecord{Values: RuntimeDefaults()}
	rt.apply(record)
	var releases []func()
	for index := 0; index < 100; index++ {
		_, done, reason := rt.admit("", "large", 4<<20)
		if index >= 64 {
			require.Equal(t, "waiting_submission", reason)
			continue
		}
		require.Empty(t, reason)
		releases = append(releases, done)
	}
	record.Values.Submissions = 96
	record.Values.Workers = 192
	record.Values.Budget = 2048
	rt.apply(record)
	_, done, reason := rt.admit("", "large", 8<<20)
	require.Empty(t, reason)
	done()
	record.Values.Submissions = 16
	record.Values.Budget = 128
	rt.apply(record)
	_, _, reason = rt.admit("", "large", 4<<20)
	require.Equal(t, "waiting_submission", reason)
	_, done, reason = rt.admit("", "small", 1)
	require.Empty(t, reason)
	done()
	for _, release := range releases {
		release()
		release()
	}
	release, done, reason := rt.admit("", "large", 160<<20)
	require.Empty(t, reason)
	_, _, reason = rt.admit("", "large", 4<<20)
	require.Equal(t, "waiting_memory", reason)
	release()
	require.Zero(t, rt.used["bytes"])
	require.EqualValues(t, 1, rt.used["workers"])
	done()
	record.Values = RuntimeDefaults()
	record.Values.Submissions = 256
	rt.apply(record)
	for index := 0; index < 114; index++ {
		_, _, reason = rt.admit("", "large", 1)
		require.Empty(t, reason)
	}
	_, _, reason = rt.admit("", "large", 1)
	require.Equal(t, "waiting_workers", reason)
	for index := 0; index < 24; index++ {
		_, _, reason = rt.admit("", "small", 1)
		require.Empty(t, reason)
	}
	_, _, reason = rt.admit("", "small", 1)
	require.Equal(t, "waiting_workers", reason)
	for index := 0; index < 12; index++ {
		_, _, reason = rt.admit("", "recovery", 0)
		require.Empty(t, reason)
	}
	require.EqualValues(t, 150, rt.used["workers"])
}
func TestIndependentMediaStagesAndCancellation(t *testing.T) {
	rt := newRuntime()
	rt.apply(RuntimeRecord{Values: RuntimeDefaults()})
	ctx, cancel := context.WithCancel(context.WithValue(context.Background(), runtimeKey{}, workContext{runtime: rt}))
	defer cancel()
	for _, pool := range []workSlots{transferSlots, imageSlots, probeSlots} {
		for index := 0; index < 32; index++ {
			finish, err := pool.start(ctx, "")
			require.NoError(t, err)
			defer finish(0)
		}
	}
	cancel()
	for _, pool := range []workSlots{transferSlots, imageSlots, probeSlots} {
		_, err := pool.start(ctx, "")
		require.ErrorIs(t, err, context.Canceled)
		require.Empty(t, rt.waiting[string(pool)])
	}
}

func TestTestRoutePinFiltersAccountsAndTemplates(t *testing.T) {
	ctx := WithAdminTest(context.Background(), 5, "image")
	caps := []Capability{
		{AccountIDs: []int64{4, 5}, Template: &ProtocolTemplate{ID: "image", Status: "enabled"}},
		{AccountIDs: []int64{5}, Template: &ProtocolTemplate{ID: "audio", Status: "enabled"}},
		{AccountIDs: []int64{8}, Template: &ProtocolTemplate{ID: "image", Status: "enabled"}},
	}
	selected := filterTestCaps(ctx, caps)
	require.Len(t, selected, 1)
	require.Equal(t, []int64{5}, selected[0].AccountIDs)
	require.Len(t, filterTestCaps(context.Background(), caps), 3)
	require.Equal(t, []int64{4, 5}, caps[0].AccountIDs)
	require.Empty(t, filterTestCaps(WithAdminTest(context.Background(), 10, "image"), caps))
}
