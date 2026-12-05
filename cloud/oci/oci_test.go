package oci

import (
	"testing"

	"github.com/dirien/minectl-sdk/cloud"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGameIngressSecurityRules(t *testing.T) {
	tests := []struct {
		edition string
		want    []string
	}{
		{"bedrock", []string{"6", "17"}},
		{"nukkit", []string{"17"}},
		{"powernukkit", []string{"17"}},
		{"java", []string{"6"}},
	}
	for _, tt := range tests {
		t.Run(tt.edition, func(t *testing.T) {
			rules := gameIngressSecurityRules(cloud.GameProtocols(tt.edition), 19132)
			require.Len(t, rules, len(tt.want))
			for i, rule := range rules {
				assert.Equal(t, tt.want[i], *rule.Protocol)
				assert.True(t, *rule.IsStateless)
				switch *rule.Protocol {
				case "6":
					require.NotNil(t, rule.TcpOptions)
					assert.Nil(t, rule.UdpOptions)
					assert.Equal(t, 19132, *rule.TcpOptions.DestinationPortRange.Min)
					assert.Equal(t, 19132, *rule.TcpOptions.DestinationPortRange.Max)
				case "17":
					require.NotNil(t, rule.UdpOptions)
					assert.Nil(t, rule.TcpOptions)
					assert.Equal(t, 19132, *rule.UdpOptions.DestinationPortRange.Min)
					assert.Equal(t, 19132, *rule.UdpOptions.DestinationPortRange.Max)
				}
			}
		})
	}
}
