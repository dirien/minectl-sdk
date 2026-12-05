package cloud

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGameProtocols(t *testing.T) {
	tests := []struct {
		edition string
		want    []string
	}{
		{"bedrock", []string{ProtocolTCP, ProtocolUDP}},
		{"nukkit", []string{ProtocolUDP}},
		{"powernukkit", []string{ProtocolUDP}},
		{"java", []string{ProtocolTCP}},
		{"papermc", []string{ProtocolTCP}},
	}
	for _, tt := range tests {
		t.Run(tt.edition, func(t *testing.T) {
			assert.Equal(t, tt.want, GameProtocols(tt.edition))
		})
	}
}
