package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"maps"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/loginprotection"
)

const nftTable = "inet sub2api_login"

type hostPolicy struct {
	geo        string
	allowed    *loginprotection.AddressPolicy
	nginxAddrs map[netip.Addr]struct{}
	command    func(context.Context, string, string, ...string) error
	readKernel func(context.Context) (map[netip.Addr]struct{}, error)
}

type ingressResult struct {
	firewall string
	nginx    string
}

func openHostPolicy(geo string, allowed *loginprotection.AddressPolicy) (*hostPolicy, error) {
	file, err := os.Open(geo)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	entries := make(map[netip.Addr]struct{})
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 2 || fields[1] != "1;" {
			return nil, fmt.Errorf("invalid entry in managed Nginx rules")
		}
		addr, err := netip.ParseAddr(fields[0])
		if err != nil || addr.Zone() != "" || addr.Is4In6() {
			return nil, fmt.Errorf("invalid address in managed Nginx rules")
		}
		entries[addr] = struct{}{}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return &hostPolicy{geo: geo, allowed: allowed, nginxAddrs: entries, command: runCommand, readKernel: readKernel}, nil
}

func readKernel(ctx context.Context) (map[netip.Addr]struct{}, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "nft", "-j", "list", "table", "inet", "sub2api_login").Output()
	if err != nil {
		return nil, err
	}
	return kernelMembers(out)
}

func kernelMembers(out []byte) (map[netip.Addr]struct{}, error) {
	var table struct {
		Nftables []struct {
			Set *struct {
				Name string
				Elem []string
			}
			Chain *struct{ Name, Hook string }
			Rule  *struct{ Chain string }
		}
	}
	if err := json.Unmarshal(out, &table); err != nil {
		return nil, err
	}
	members := make(map[netip.Addr]struct{})
	var ipv4, ipv6, input bool
	rules := 0
	for _, item := range table.Nftables {
		if item.Chain != nil && item.Chain.Name == "web" && item.Chain.Hook == "input" {
			input = true
		}
		if item.Rule != nil && item.Rule.Chain == "web" {
			rules++
		}
		set := item.Set
		if set == nil || (set.Name != "ipv4" && set.Name != "ipv6") {
			continue
		}
		ipv4 = ipv4 || set.Name == "ipv4"
		ipv6 = ipv6 || set.Name == "ipv6"
		for _, value := range set.Elem {
			addr, err := netip.ParseAddr(value)
			if err != nil || family(addr) != set.Name {
				return nil, errors.New("invalid login firewall member")
			}
			members[addr] = struct{}{}
		}
	}
	if !ipv4 || !ipv6 || !input || rules < 2 {
		return nil, errors.New("incomplete login firewall table")
	}
	return members, nil
}

func runCommand(ctx context.Context, input, name string, args ...string) error {
	commandCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(commandCtx, name, args...)
	cmd.Stdin = strings.NewReader(input)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s %s: %w: %.1000s", name, strings.Join(args, " "), err, out)
	}
	return nil
}

func (p *hostPolicy) restore(ctx context.Context) error {
	desired := maps.Clone(p.nginxAddrs)
	for addr := range desired {
		if !p.allowed.AllowsBan(addr) {
			delete(desired, addr)
		}
	}
	var script strings.Builder
	fmt.Fprintf(&script, "add table %s\ndelete table %s\nadd table %s\n", nftTable, nftTable, nftTable)
	fmt.Fprintf(&script, "add set %s ipv4 { type ipv4_addr; }\nadd set %s ipv6 { type ipv6_addr; }\n", nftTable, nftTable)
	fmt.Fprintf(&script, "add chain %s web { type filter hook input priority -10; policy accept; }\n", nftTable)
	fmt.Fprintf(&script, "add rule %s web ip saddr @ipv4 tcp dport { 80, 443 } counter drop\n", nftTable)
	fmt.Fprintf(&script, "add rule %s web ip6 saddr @ipv6 tcp dport { 80, 443 } counter drop\n", nftTable)
	for _, addr := range sortedAddresses(desired) {
		fmt.Fprintf(&script, "add element %s %s { %s }\n", nftTable, family(addr), addr)
	}
	if err := p.command(ctx, script.String(), "nft", "-f", "-"); err != nil {
		return err
	}
	return p.updateNginx(ctx, desired)
}

func family(addr netip.Addr) string {
	if addr.Is4() {
		return "ipv4"
	}
	return "ipv6"
}

func (p *hostPolicy) updateKernel(ctx context.Context, addr netip.Addr, active bool) error {
	membership := fmt.Sprintf("%s %s { %s }", nftTable, family(addr), addr)
	if active {
		return p.command(ctx, "add element "+membership+"\n", "nft", "-f", "-")
	}
	err := p.command(ctx, "delete element "+membership+"\n", "nft", "-f", "-")
	if err != nil && strings.Contains(err.Error(), "No such file or directory") {
		// A missing element is already unbanned. A missing set is an error.
		return p.command(ctx, "", "nft", "list", "set", "inet", "sub2api_login", family(addr))
	}
	return err
}

func (p *hostPolicy) apply(ctx context.Context, bans []loginprotection.Ban) []ingressResult {
	result := make([]ingressResult, len(bans))
	desired := maps.Clone(p.nginxAddrs)
	for i, ban := range bans {
		addr, err := netip.ParseAddr(ban.IP)
		if err != nil || addr.Zone() != "" || addr.Is4In6() || (ban.Active && !p.allowed.AllowsBan(addr)) {
			log.Printf("rejected protected or invalid firewall address %s", ban.IP)
			result[i] = ingressResult{"failed", "failed"}
			continue
		}
		// Restore may have rebuilt nftables from an older Nginx file when
		// only one layer succeeded. Reassert both layers on every retry.
		result[i].firewall = "applied"
		if err := p.updateKernel(ctx, addr, ban.Active); err != nil {
			log.Print(err)
			result[i].firewall = "failed"
		}
		result[i].nginx = "applied"
		if ban.Active {
			desired[addr] = struct{}{}
		} else {
			delete(desired, addr)
		}
	}
	members, readErr := p.readKernel(ctx)
	if readErr != nil {
		log.Printf("could not verify login firewall: %v", readErr)
	}
	for i, ban := range bans {
		addr, _ := netip.ParseAddr(ban.IP)
		if _, listed := members[addr]; readErr != nil || listed != ban.Active {
			result[i].firewall = "failed"
		}
	}
	if err := p.updateNginx(ctx, desired); err != nil {
		log.Print(err)
		for i, ban := range bans {
			if result[i].nginx != "applied" {
				continue
			}
			addr, _ := netip.ParseAddr(ban.IP)
			_, listed := p.nginxAddrs[addr]
			if ban.NginxStatus != "applied" || listed != ban.Active {
				result[i].nginx = "failed"
			}
		}
	}
	return result
}

func sortedAddresses(addresses map[netip.Addr]struct{}) []netip.Addr {
	return slices.SortedFunc(maps.Keys(addresses), netip.Addr.Compare)
}

func (p *hostPolicy) updateNginx(ctx context.Context, desired map[netip.Addr]struct{}) error {
	previous, err := os.ReadFile(p.geo)
	if err != nil {
		return err
	}
	var buffer bytes.Buffer
	_, _ = buffer.WriteString("# Managed Sub2API login firewall rules.\n")
	for _, addr := range sortedAddresses(desired) {
		fmt.Fprintf(&buffer, "%s 1;\n", addr)
	}
	updated := buffer.Bytes()
	receipt := p.geo + ".loaded"
	hash := fmt.Appendf(nil, "%x\n", sha256.Sum256(updated))
	current, readErr := os.ReadFile(receipt)
	if readErr == nil && bytes.Equal(current, hash) && bytes.Equal(previous, updated) {
		return nil
	}
	if !bytes.Equal(previous, updated) {
		if err := replaceFile(p.geo, updated); err != nil {
			return err
		}
	}
	reload := func() error {
		if err := p.command(ctx, "", "nginx", "-t"); err != nil {
			return err
		}
		return p.command(ctx, "", "systemctl", "reload", "nginx")
	}
	if err := reload(); err != nil {
		if !bytes.Equal(previous, updated) {
			err = errors.Join(err, replaceFile(p.geo, previous))
		}
		return err
	}
	p.nginxAddrs = desired
	return replaceFile(receipt, hash)
}

func replaceFile(path string, content []byte) error {
	temp, err := os.CreateTemp(filepath.Dir(path), ".login-firewall-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(temp.Name()) }()
	if _, err := temp.Write(content); err != nil {
		_ = temp.Close()
		return err
	}
	if err := temp.Sync(); err != nil {
		_ = temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	if err := os.Rename(temp.Name(), path); err != nil {
		return err
	}
	dir, err := os.Open(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer func() { _ = dir.Close() }()
	return dir.Sync()
}
