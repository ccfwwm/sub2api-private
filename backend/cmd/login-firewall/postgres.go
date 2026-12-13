package main

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/netip"
	"os/exec"
	"time"
)

// Only the host agent resolves the address. Never give the application
// container access to the Docker socket or fall back to an old container IP.
type postgresDialer struct {
	container, network string
}

func (d *postgresDialer) Dial(network, addr string) (net.Conn, error) {
	return d.DialContext(context.Background(), network, addr)
}

func (d *postgresDialer) DialTimeout(network, addr string, timeout time.Duration) (net.Conn, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return d.DialContext(ctx, network, addr)
}

func (d *postgresDialer) DialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	var tcp net.Dialer
	if d.container != "" {
		// A removed bridge can leave an idle LISTEN socket open indefinitely.
		// Detect that loss even when no more notifications reach this process.
		tcp.KeepAliveConfig = net.KeepAliveConfig{
			Enable: true, Idle: 10 * time.Second, Interval: 5 * time.Second, Count: 3,
		}
		lookup, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		cmd := exec.CommandContext(lookup, "docker", "inspect", "--type", "container", "--format", "{{json .NetworkSettings.Networks}}", "--", d.container)
		cmd.Env = []string{"PATH=/usr/bin:/bin", "HOME=/"}
		data, err := cmd.Output()
		if err != nil {
			return nil, errors.New("could not inspect PostgreSQL container")
		}
		addr, err = containerAddress(data, d.network, addr)
		if err != nil {
			return nil, err
		}
	}
	return tcp.DialContext(ctx, network, addr)
}

func containerAddress(data []byte, network, addr string) (string, error) {
	var networks map[string]struct{ IPAddress string }
	if err := json.Unmarshal(data, &networks); err != nil {
		return "", errors.New("invalid Docker network response")
	}
	ip, err := netip.ParseAddr(networks[network].IPAddress)
	if err != nil || !ip.Is4() || !ip.IsPrivate() {
		return "", errors.New("PostgreSQL private network address unavailable")
	}
	_, port, err := net.SplitHostPort(addr)
	if err != nil {
		return "", errors.New("container discovery requires TCP PostgreSQL")
	}
	return net.JoinHostPort(ip.String(), port), nil
}
