[![OpenSSF Scorecard](https://api.securityscorecards.dev/projects/github.com/dirien/minectl-sdk/badge)](https://api.securityscorecards.dev/projects/github.com/dirien/minectl-sdk)
[![Quality Gate Status](https://sonarcloud.io/api/project_badges/measure?project=dirien_minectl-sdk&metric=alert_status)](https://sonarcloud.io/summary/new_code?id=dirien_minectl-sdk)
[![Go Reference](https://pkg.go.dev/badge/github.com/dirien/minectl-sdk.svg)](https://pkg.go.dev/github.com/dirien/minectl-sdk)
[![Go Report Card](https://goreportcard.com/badge/github.com/dirien/minectl-sdk)](https://goreportcard.com/report/github.com/dirien/minectl-sdk)

# The minectl-sdk

SDK for every minectl product

## Breaking changes

### v0.24.0

- **Removed Ubuntu Multipass provider**: The `cloud/multipass` package and the `model.ProviderMultipass` constant are removed.
  - `"multipass"` is no longer a valid `spec.server.cloud` value
  - `cloud.GetCloudProviderFullName("multipass")` now returns an empty string
  - The `SSHPublicKey` field of `template.CreateUpdateTemplateArgs` is removed. Only the Multipass cloud-init branch read it. Other providers still pass the SSH key through their own APIs
  - **Migration**: Move Multipass servers to another provider. Remove `SSHPublicKey` from any `template.CreateUpdateTemplateArgs` literal and remove references to `model.ProviderMultipass` and `cloud/multipass`

- **Bedrock `server.properties`**: The default `server-udp-ports` value changed from `<server port>` to `<public_ip>:<server port>:<server port>`.
  - A `server-udp-ports` value that you set yourself is kept
  - You can use the `<public_ip>` placeholder in your own `server-udp-ports` value too
  - The placeholder is resolved on the server before every start. The script `/usr/local/bin/minectl-bedrock-public-ip` runs as `ExecStartPre` of `minecraft.service` and writes the result to `server.properties`
  - **External dependency**: The script gets the public IPv4 address from third-party services. On every start it sends an outbound HTTPS request, first to `https://api.ipify.org` and then to `https://checkip.amazonaws.com` if the first one fails. Each request has a 5 second timeout
  - To use other services, set `MINECTL_PUBLIC_IP_URLS` to a space-separated list of URLs that return the plain IPv4 address. The URLs are tried in order. For example, with a systemd drop-in: `Environment="MINECTL_PUBLIC_IP_URLS=https://ifconfig.me/ip https://api.ipify.org"`
  - The script sends a plain GET with no headers. Metadata endpoints that need a token do not work. For example, the AWS endpoint `http://169.254.169.254/latest/meta-data/public-ipv4` returns `401` on instances that require IMDSv2 (`HttpTokens=required`). If you list such an endpoint, keep a public service after it as a fallback
  - The script rewrites the `server-udp-ports` line from the value set at provisioning on every start, so hand edits to that line in `/minecraft/server.properties` are lost on the next restart. To change it, edit the `RAW=` line in `/usr/local/bin/minectl-bedrock-public-ip`, or reprovision with a new `server-udp-ports` value
  - When every service fails, the script waits and tries again, up to 6 rounds 5 seconds apart. This covers a reboot where the network is not fully up yet. `MINECTL_PUBLIC_IP_ROUNDS` and `MINECTL_PUBLIC_IP_RETRY_DELAY` override the round count and the delay in seconds. With the script, `minecraft.service` waits for `network-online.target` and sets `TimeoutStartSec=180`; raise it with a drop-in if you raise the retry settings
  - If no lookup returns an IPv4 address, the script drops the placeholder, logs a warning, and starts the server with `server-udp-ports=<server port>:<server port>`
  - The lookup returns the address that the server uses for outgoing traffic. This matches the player-facing IP on every cloud provider that minectl creates. With a separate NAT gateway or egress IP, set `server-udp-ports` yourself
  - **Migration**: To keep the v0.23.0 behavior, set `server-udp-ports=<server port>` in your server properties. A value without the `<public_ip>` placeholder installs no lookup script and sends no outbound requests

### v0.23.0

- **Bedrock firewall**: Bedrock servers on Civo now get a TCP rule and a UDP rule on the configured server port instead of the fixed UDP range `19132-19133`.
  - Port `19133` (the default Bedrock IPv6 port) is no longer opened on Civo for Bedrock
  - Nukkit and PowerNukkit keep the old UDP range
  - New helper `cloud.GameProtocols(edition)` with the constants `cloud.ProtocolTCP` and `cloud.ProtocolUDP` returns the protocols to open on the game port

- **Bedrock `server.properties`**: The rendered file now includes `server-udp-ports=<server port>` by default.
  - A `server-udp-ports` value that you set yourself is kept

### v0.22.0

- **Renamed exported identifiers**:
  - `template.TemplateName` changed to `template.Name`. `GetTemplateCloudConfigName` and `GetTemplateBashName` now return `template.Name`
  - `model.PROVIDER_*` constants changed to CamelCase, for example `model.PROVIDER_HETZNER` to `model.ProviderHetzner` and `model.PROVIDER_GCE` to `model.ProviderGce`

- **GCE**: The credential struct JSON tags changed from snake_case to camelCase.
  - `project_id` changed to `projectId`
  - `client_email` changed to `clientEmail`
  - `client_id` changed to `clientId`

- **Go version**: The minimum Go version is now 1.25.10. Go 1.24 is no longer supported.

### v0.21.0

- **GCE**: Refactored authentication to use Application Default Credentials (ADC) instead of JSON keyfile.
  - `NewGCE(keyfile, zone string)` changed to `NewGCE(zone string)`
  - `GCE_KEY` environment variable is no longer used
  - New required environment variables: `GOOGLE_PROJECT` and `GOOGLE_SERVICE_ACCOUNT_EMAIL`
  - Optional: `GOOGLE_APPLICATION_CREDENTIALS` for service account JSON (if not using `gcloud auth application-default login`)

- **Azure**: Removed unused `authFile` parameter from `NewAzure()` function.
  - `NewAzure(authFile string)` changed to `NewAzure()`
  - `AZURE_AUTH_LOCATION` environment variable is no longer used
  - No changes needed if already using `AZURE_SUBSCRIPTION_ID` with `az login`

### v0.8.0

- Rename `Linode` to `Akamai Connected Cloud` and all related files. See this [blog post](https://www.linode.com/blog/linode/a-bold-new-approach-to-the-cloud/) for more information.

### v0.4.0

- Rename of the field `keyFolder` to `publickeyfile` in the [SSH Struct](/model/model.go)
- Add new field `publickey` in the [SSH Struct](/model/model.go)
- Both fields are optional, but at least one of them must be set.

## Todo

- [ ] Add tests
