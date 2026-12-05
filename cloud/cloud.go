// Package cloud provides cloud provider utilities and SSH key helpers.
package cloud

import (
	"fmt"
	"os"
	"strings"

	"github.com/dirien/minectl-sdk/automation"
	"github.com/dirien/minectl-sdk/common"
)

// CloudProvider mapping cloud provider from short name to full name
var cloudProvider = map[string]string{
	"do":        "DigitalOcean",
	"civo":      "Civo",
	"scaleway":  "Scaleway",
	"hetzner":   "Hetzner",
	"akamai":    "Akamai Connected Cloud",
	"ovh":       "OVHcloud",
	"gce":       "Google Compute Engine",
	"vultr":     "vultr",
	"azure":     "Azure",
	"oci":       "Oracle Cloud Infrastructure",
	"aws":       "Amazon Web Services",
	"vexxhost":  "VEXXHOST",
	"exoscale":  "Exoscale",
	"multipass": "Ubuntu Multipass",
	"fuga":      "Fuga Cloud",
}

// GetCloudProviderFullName returns the full name for a cloud provider code.
func GetCloudProviderFullName(cloud string) string {
	return cloudProvider[cloud]
}

// GetCloudProviderCode returns the code for a cloud provider full name.
func GetCloudProviderCode(fullName string) string {
	for code, name := range cloudProvider {
		if name == fullName {
			return code
		}
	}
	return ""
}

// Network protocol names returned by GameProtocols.
const (
	ProtocolTCP = "tcp"
	ProtocolUDP = "udp"
)

// GameProtocols returns the lowercase network protocols that a firewall must
// open on the game port for the given edition.
//
// Bedrock 1.26+ uses the NetherNet transport: a TCP signaling handshake on the
// server port plus UDP for gameplay. Nukkit and PowerNukkit are third-party
// RakNet servers and only need UDP. All Java-based editions use TCP.
func GameProtocols(edition string) []string {
	switch edition {
	case "bedrock":
		return []string{ProtocolTCP, ProtocolUDP}
	case "nukkit", "powernukkit":
		return []string{ProtocolUDP}
	default:
		return []string{ProtocolTCP}
	}
}

// GetSSHPublicKey retrieves the SSH public key from server arguments.
func GetSSHPublicKey(args automation.ServerArgs) (*string, error) {
	var err error
	var pubKeyFile []byte
	if !strings.HasSuffix(args.MinecraftResource.GetSSHKeyFile(), ".pub") {
		return nil, fmt.Errorf("SSH key file must have .pub extension")
	}
	if len(args.MinecraftResource.GetSSHKeyFile()) > 0 {
		pubKeyFile, err = os.ReadFile(args.MinecraftResource.GetSSHKeyFile())
		if err != nil {
			return nil, err
		}
	} else if len(args.MinecraftResource.GetSSHPublicKey()) > 0 {
		pubKeyFile = []byte(args.MinecraftResource.GetSSHPublicKey())
	}
	return common.StringPtr(string(pubKeyFile)), nil
}
