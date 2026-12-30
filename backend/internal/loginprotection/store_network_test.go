package loginprotection

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNormalizeNetwork(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "IPv4 address", input: " 192.0.2.10 ", want: "192.0.2.10/32"},
		{name: "IPv4 CIDR is masked", input: "192.0.2.129/24", want: "192.0.2.0/24"},
		{name: "IPv6 address", input: "2001:db8::10", want: "2001:db8::10/128"},
		{name: "IPv6 CIDR is masked", input: "2001:db8:1234:5678::/56", want: "2001:db8:1234:5600::/56"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NormalizeNetwork(tt.input)
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestNormalizeNetworkRejectsInvalidOrScopedInputs(t *testing.T) {
	for _, input := range []string{
		"",
		"not-an-ip",
		"192.0.2.1/33",
		"2001:db8::1/129",
		"fe80::1%eth0",
		"fe80::/64%eth0",
	} {
		t.Run(input, func(t *testing.T) {
			_, err := NormalizeNetwork(input)
			require.Error(t, err)
		})
	}
}
