package loginprotection

import (
	"fmt"
	"net/netip"
	"strings"
)

const ExcludedNetworksEnv = "SUB2API_LOGIN_PROTECTED_CIDRS"

type AddressPolicy struct {
	excluded []netip.Prefix
}

func NewAddressPolicy(networks []string) (*AddressPolicy, error) {
	policy := &AddressPolicy{}
	for _, value := range networks {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if addr, err := netip.ParseAddr(value); err == nil && addr.Zone() == "" {
			addr = addr.Unmap()
			policy.excluded = append(policy.excluded, netip.PrefixFrom(addr, addr.BitLen()))
			continue
		}
		prefix, err := netip.ParsePrefix(value)
		if err != nil || prefix.Addr().Is4In6() {
			return nil, fmt.Errorf("invalid protected network %q", value)
		}
		policy.excluded = append(policy.excluded, prefix.Masked())
	}
	return policy, nil
}

var specialNetworks = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"), netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"), netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"), netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"), netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("2001:db8::/32"), netip.MustParsePrefix("3fff::/20"),
}

var publicV6 = netip.MustParsePrefix("2000::/3")

func (p *AddressPolicy) AllowsBan(addr netip.Addr) bool {
	addr = addr.Unmap()
	if p == nil || addr.Zone() != "" || !addr.IsGlobalUnicast() || addr.IsPrivate() ||
		(addr.Is6() && !publicV6.Contains(addr)) {
		return false
	}
	for _, exclusions := range [][]netip.Prefix{specialNetworks, p.excluded} {
		for _, prefix := range exclusions {
			if prefix.Contains(addr) {
				return false
			}
		}
	}
	return true
}
