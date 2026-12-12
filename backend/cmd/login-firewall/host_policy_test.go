package main

import (
	"context"
	"errors"
	"net/netip"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/loginprotection"
	"github.com/stretchr/testify/require"
)

func TestContainerAddress(t *testing.T) {
	const addr = "stale:5433"
	for _, ip := range []string{"172.19.0.2", "172.19.0.5"} {
		got, err := containerAddress([]byte(`{"db":{"IPAddress":"`+ip+`"},"other":{"IPAddress":"10.0.0.1"}}`), "db", addr)
		require.NoError(t, err)
		require.Equal(t, ip+":5433", got)
	}
	for _, raw := range []string{`{}`, `{"other":{"IPAddress":"10.0.0.1"}}`, `{"db":{"IPAddress":"8.8.8.8"}}`, `not-json`} {
		_, err := containerAddress([]byte(raw), "db", addr)
		require.Error(t, err)
	}
}

func TestKernelReadback(t *testing.T) {
	members, err := kernelMembers([]byte(`{"nftables":[
        {"chain":{"name":"web","hook":"input"}},
        {"set":{"name":"ipv4","elem":["192.0.2.5"]}},
        {"set":{"name":"ipv6","elem":["2001:db8::4"]}},
        {"rule":{"chain":"web"}},{"rule":{"chain":"web"}}
    ]}`))
	require.NoError(t, err)
	require.Contains(t, members, netip.MustParseAddr("192.0.2.5"))
	require.Contains(t, members, netip.MustParseAddr("2001:db8::4"))
	_, err = kernelMembers([]byte(`{"nftables":[{"set":{"name":"ipv4"}}]}`))
	require.Error(t, err)
}

func TestApplyAndRevoke(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("the host agent requires Linux directory fsync")
	}
	ctx := context.Background()
	policy, err := loginprotection.NewAddressPolicy([]string{"11.0.0.2"})
	require.NoError(t, err)
	path := filepath.Join(t.TempDir(), "banned.geo")
	require.NoError(t, os.WriteFile(path, nil, 0600))
	host, err := openHostPolicy(path, policy)
	require.NoError(t, err)
	addr := netip.MustParseAddr("11.0.0.1")
	members := map[netip.Addr]struct{}{}
	host.readKernel = func(context.Context) (map[netip.Addr]struct{}, error) { return members, nil }
	failNginx := false
	writes := 0
	host.command = func(_ context.Context, _ string, name string, _ ...string) error {
		if name == "nft" {
			writes++
		}
		if name == "nginx" && failNginx {
			return errors.New("invalid nginx configuration")
		}
		return nil
	}
	apply := func(b loginprotection.Ban) ingressResult { return host.apply(ctx, []loginprotection.Ban{b})[0] }
	require.Equal(t, ingressResult{"failed", "failed"}, apply(loginprotection.Ban{IP: "11.0.0.2", Active: true}))
	require.Zero(t, writes)
	ban := loginprotection.Ban{IP: addr.String(), Active: true, FirewallStatus: "pending", NginxStatus: "pending"}
	require.Equal(t, ingressResult{"failed", "applied"}, apply(ban))
	members[addr] = struct{}{}
	require.Equal(t, ingressResult{"applied", "applied"}, apply(ban))
	ban.Active = false
	failNginx = true
	delete(members, addr)
	require.Equal(t, ingressResult{"applied", "failed"}, apply(ban))
	contents, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Contains(t, string(contents), addr.String())
	failNginx = false
	ban.FirewallStatus = "applied"
	require.Equal(t, ingressResult{"applied", "applied"}, apply(ban))
	require.Equal(t, 4, writes)
	contents, err = os.ReadFile(path)
	require.NoError(t, err)
	require.NotContains(t, string(contents), addr.String())
}
