package civo

import (
	"testing"

	"github.com/dirien/minectl-sdk/cloud"
	"github.com/stretchr/testify/assert"
)

func TestFirewallRules(t *testing.T) {
	type rule struct {
		protocol, start, end string
	}
	tests := []struct {
		edition string
		port    int
		want    []rule
	}{
		{"bedrock", 19132, []rule{{cloud.ProtocolTCP, "19132", "19132"}, {cloud.ProtocolUDP, "19132", "19132"}}},
		{"bedrock", 19140, []rule{{cloud.ProtocolTCP, "19140", "19140"}, {cloud.ProtocolUDP, "19140", "19140"}}},
		{"nukkit", 19132, []rule{{cloud.ProtocolUDP, "19132", "19133"}}},
		{"powernukkit", 19132, []rule{{cloud.ProtocolUDP, "19132", "19133"}}},
	}
	for _, tt := range tests {
		t.Run(tt.edition, func(t *testing.T) {
			var got []rule
			for _, r := range firewallRules(tt.edition, tt.port) {
				assert.Equal(t, []string{"0.0.0.0/0"}, r.Cidr)
				got = append(got, rule{r.Protocol, r.StartPort, r.EndPort})
			}
			assert.Equal(t, tt.want, got)
		})
	}
}
