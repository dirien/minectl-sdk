// Package template provides templates for cloud-init and bash scripts.
package template

import (
	"bytes"
	"embed"
	"fmt"
	"strings"
	"text/template"

	"github.com/Masterminds/sprig/v3"
	"github.com/dirien/minectl-sdk/cloud"
	"github.com/dirien/minectl-sdk/model"
)

// Template wraps a text/template for generating scripts.
type Template struct {
	Template *template.Template
	Values   *templateValues
}

type templateValues struct {
	*model.MinecraftResource
	Mount        string
	SSHPublicKey string
	Properties   []string
	// PublicIPScript is the Bedrock start script that resolves the
	// <public_ip> placeholder in server-udp-ports. It is empty when the
	// server does not need the script.
	PublicIPScript string
}

// Name represents the name of a template.
type Name string

// Template name constants for different server editions.
const (
	TemplateBash               Name = "bash"
	TemplateCloudConfig        Name = "cloud-config"
	TemplateJavaBinary         Name = "java-binary"
	TemplateBedrockBinary      Name = "bedrock-binary"
	TemplateSpigotBukkitBinary Name = "spigotbukkit-binary"
	TemplateFabricBinary       Name = "fabric-binary"
	TemplateForgeBinary        Name = "forge-binary"
	TemplatePaperMCBinary      Name = "papermc-binary"
	TemplatePurpurBinary       Name = "purpur-binary"
	TemplateProxyCloudConfig   Name = "proxy-cloud-config"
	TemplateProxyBash          Name = "proxy-bash"
	TemplateBungeeCordBinary   Name = "bungeecord-binary"
	TemplateWaterfallBinary    Name = "waterfall-binary"
	TemplateVelocityBinary     Name = "velocity-binary"
	TemplateNukkitBinary       Name = "nukkit-binary"
	TemplatePowerNukkitBinary  Name = "powernukkit-binary"
)

// GetUpdateTemplate returns a template for update operations.
func GetUpdateTemplate() *Template {
	bash := template.Must(template.New("base").Funcs(sprig.TxtFuncMap()).ParseFS(templateFS, "templates/bash/*"))
	return &Template{
		Template: bash,
		Values:   &templateValues{},
	}
}

// DoUpdate executes the update template.
func (t *Template) DoUpdate(model *model.MinecraftResource, args *CreateUpdateTemplateArgs) (string, error) {
	return t.GetTemplate(model, args)
}

// CreateUpdateTemplateArgs contains arguments for template execution.
type CreateUpdateTemplateArgs struct {
	Mount        string
	SSHPublicKey string
	Name         Name
}

// GetTemplate executes the named template with the given model.
func (t *Template) GetTemplate(model *model.MinecraftResource, args *CreateUpdateTemplateArgs) (string, error) {
	var buff bytes.Buffer

	t.Values.MinecraftResource = model
	t.Values.Properties = serverProperties(model)
	t.Values.PublicIPScript = publicIPScript(model.GetEdition(), t.Values.Properties)

	t.Values.Mount = args.Mount
	t.Values.SSHPublicKey = args.SSHPublicKey

	err := t.Template.ExecuteTemplate(&buff, string(args.Name), t.Values)
	if err != nil {
		return "", err
	}
	return buff.String(), nil
}

// serverUDPPortsKey is the Bedrock server.properties key that sets the
// NetherNet gameplay UDP ports.
const serverUDPPortsKey = "server-udp-ports"

// publicIPPlaceholder is replaced with the public IPv4 address of the server
// in the server-udp-ports value. The replacement happens on the server before
// every start, because the public IP can change after a stop and start.
const publicIPPlaceholder = "<public_ip>"

// serverProperties returns the server.properties lines for the resource.
// For Bedrock, it pins the NetherNet gameplay UDP port to the server port
// unless the user already set server-udp-ports. Without this key, the server
// picks random UDP ports that no firewall rule opens. The default value
// advertises the public IP, so clients can join on clouds that NAT it.
// Multipass keeps the plain port: the VM IP is on the interface, and the
// public IP of a local VM is the IP of the router, which LAN clients cannot
// reach without hairpin NAT.
func serverProperties(m *model.MinecraftResource) []string {
	properties := strings.Split(m.GetProperties(), "\n")
	if m.GetEdition() != "bedrock" || hasProperty(properties, serverUDPPortsKey) {
		return properties
	}
	if m.GetCloud() == model.ProviderMultipass {
		return append(properties, fmt.Sprintf("%s=%d", serverUDPPortsKey, m.GetPort()))
	}
	return append(properties, fmt.Sprintf("%s=%s:%d:%d", serverUDPPortsKey, publicIPPlaceholder, m.GetPort(), m.GetPort()))
}

// hasProperty reports whether a properties line sets the given key.
func hasProperty(properties []string, key string) bool {
	_, found := propertyValue(properties, key)
	return found
}

// propertyValue returns the trimmed value of the last properties line that
// sets the given key.
func propertyValue(properties []string, key string) (string, bool) {
	value, found := "", false
	for _, line := range properties {
		name, v, ok := strings.Cut(strings.TrimSpace(line), "=")
		if ok && strings.TrimSpace(name) == key {
			value, found = strings.TrimSpace(v), true
		}
	}
	return value, found
}

// publicIPScriptBody is a POSIX sh script that runs as ExecStartPre of the
// Bedrock service. The templates install it at
// /usr/local/bin/minectl-bedrock-public-ip. It resolves the <public_ip>
// placeholder in RAW and writes the result to server-udp-ports in
// server.properties. It asks the services in MINECTL_PUBLIC_IP_URLS (a
// space-separated list, default api.ipify.org then checkip.amazonaws.com)
// in order, with a 5 second timeout each. When every service fails, it
// waits MINECTL_PUBLIC_IP_RETRY_DELAY seconds (default 5) and tries again,
// up to MINECTL_PUBLIC_IP_ROUNDS rounds (default 6). The retries cover a
// reboot where the network is not fully up yet. When every round fails,
// it drops the placeholder and keeps the port mapping, so the server still
// starts. The script must not contain single quotes, and the bash template
// writes it with a quoted heredoc so that $ is not expanded.
const publicIPScriptBody = `PROPERTIES="${MINECTL_SERVER_PROPERTIES:-/minecraft/server.properties}"
KEY="server-udp-ports"
OCTET="(25[0-5]|2[0-4][0-9]|1[0-9][0-9]|[1-9]?[0-9])"
lookup() {
  curl -4 -sf -m 5 "$1" 2>/dev/null | tr -d "[:space:]"
}
is_ipv4() {
  printf "%s\n" "$1" | grep -Eq "^${OCTET}(\.${OCTET}){3}\$"
}
ROUNDS="${MINECTL_PUBLIC_IP_ROUNDS:-6}"
case "$ROUNDS" in
  "" | *[!0-9]*) ROUNDS=6 ;;
esac
DELAY="${MINECTL_PUBLIC_IP_RETRY_DELAY:-5}"
case "$DELAY" in
  "" | *[!0-9]*) DELAY=5 ;;
esac
IP=""
ROUND=1
while :; do
  set -f
  for URL in ${MINECTL_PUBLIC_IP_URLS:-https://api.ipify.org https://checkip.amazonaws.com}; do
    IP=$(lookup "$URL")
    if is_ipv4 "$IP"; then
      break
    fi
    IP=""
  done
  set +f
  if is_ipv4 "$IP" || [ "$ROUND" -ge "$ROUNDS" ]; then
    break
  fi
  echo "minectl: cannot resolve the public IPv4 address (round ${ROUND}/${ROUNDS}), retrying in ${DELAY}s" >&2
  ROUND=$((ROUND + 1))
  sleep "$DELAY"
done
if is_ipv4 "$IP"; then
  VALUE=$(printf "%s\n" "$RAW" | sed "s|<public_ip>|${IP}|g")
else
  VALUE=$(printf "%s\n" "$RAW" | sed -e "s|<public_ip>:||g" -e "s|<public_ip>||g")
  echo "minectl: warning: cannot resolve the public IPv4 address, using ${KEY}=${VALUE}" >&2
fi
if grep -Eq "^[[:space:]]*${KEY}[[:space:]]*=" "$PROPERTIES" 2>/dev/null; then
  sed -i "s|^[[:space:]]*${KEY}[[:space:]]*=.*|${KEY}=${VALUE}|" "$PROPERTIES" ||
    echo "minectl: warning: cannot update ${PROPERTIES}" >&2
else
  if [ -s "$PROPERTIES" ] && [ -n "$(tail -c 1 "$PROPERTIES")" ]; then
    echo >>"$PROPERTIES"
  fi
  echo "${KEY}=${VALUE}" >>"$PROPERTIES" ||
    echo "minectl: warning: cannot update ${PROPERTIES}" >&2
fi
echo "minectl: ${KEY}=${VALUE}"
exit 0
`

// publicIPStartTimeout is the TimeoutStartSec of the Bedrock service when it
// runs the start script. The default lookup worst case is 6 rounds of two
// 5 second requests plus 5 waits of 5 seconds, so 85 seconds.
const publicIPStartTimeout = 180

// PublicIPStartTimeout returns the TimeoutStartSec value for the templates.
func (*templateValues) PublicIPStartTimeout() int {
	return publicIPStartTimeout
}

// publicIPScript returns the script that resolves the <public_ip> placeholder
// in server-udp-ports, or an empty string. It returns the script only for
// Bedrock, when the effective value contains the placeholder and every
// character of the value is safe to embed in a double-quoted shell string.
func publicIPScript(edition string, properties []string) string {
	if edition != "bedrock" {
		return ""
	}
	value, found := propertyValue(properties, serverUDPPortsKey)
	if !found || !strings.Contains(value, publicIPPlaceholder) || !isSafeScriptValue(value) {
		return ""
	}
	return "#!/bin/sh\n" +
		"# Generated by minectl. Resolves " + publicIPPlaceholder + " in " + serverUDPPortsKey + " before every start.\n" +
		"RAW=\"" + value + "\"\n" +
		publicIPScriptBody
}

// isSafeScriptValue reports whether every character of value is an ASCII
// letter, a digit, or one of . : - _ [ ] < >.
func isSafeScriptValue(value string) bool {
	for _, c := range value {
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
		case strings.ContainsRune(".:-_[]<>", c):
		default:
			return false
		}
	}
	return true
}

// GetTemplateCloudConfigName returns the appropriate cloud-config template name.
func GetTemplateCloudConfigName(isProxy bool) Name {
	if isProxy {
		return TemplateProxyCloudConfig
	}
	return TemplateCloudConfig
}

// GetTemplateBashName returns the appropriate bash template name.
func GetTemplateBashName(isProxy bool) Name {
	if isProxy {
		return TemplateProxyBash
	}
	return TemplateBash
}

//go:embed templates
var templateFS embed.FS

// NewTemplateBash creates a new bash template.
func NewTemplateBash() (*Template, error) {
	bash := template.Must(template.New("base").Funcs(sprig.TxtFuncMap()).ParseFS(templateFS, "templates/bash/*"))
	return &Template{
		Template: bash,
		Values:   &templateValues{},
	}, nil
}

// NewTemplateCloudConfig creates a new cloud-config template.
func NewTemplateCloudConfig() (*Template, error) {
	cloudInit := template.Must(template.New("base").Funcs(sprig.TxtFuncMap()).ParseFS(templateFS, "templates/cloud-init/*"))
	return &Template{
		Template: cloudInit,
		Values:   &templateValues{},
	}, nil
}

// NewTemplateConfig generates a configuration file from a wizard.
func NewTemplateConfig(value model.Wizard) (string, error) {
	var buff bytes.Buffer
	value.Provider = cloud.GetCloudProviderCode(value.Provider)
	config := template.Must(template.New("config").Funcs(sprig.TxtFuncMap()).ParseFS(templateFS, "templates/config/*"))
	err := config.ExecuteTemplate(&buff, "config", value)
	if err != nil {
		return "", err
	}
	return buff.String(), nil
}
