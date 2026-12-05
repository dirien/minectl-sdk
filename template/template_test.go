package template

import (
	"bytes"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/dirien/minectl-sdk/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var update = flag.Bool("update", false, "update golden files")

// loadGolden loads expected output from a golden file in testdata/
func loadGolden(t *testing.T, name string) string {
	t.Helper()
	path := filepath.Join("testdata", name+".golden")
	data, err := os.ReadFile(path) //nolint:gosec // path is constructed from test name, not user input
	require.NoError(t, err, "failed to read golden file: %s", path)
	return string(data)
}

// updateGolden writes the actual output to a golden file (only when -update flag is set)
func updateGolden(t *testing.T, name string, actual string) {
	t.Helper()
	if !*update {
		return
	}
	path := filepath.Join("testdata", name+".golden")
	err := os.WriteFile(path, []byte(actual), 0o644) //nolint:gosec // test golden files need to be readable
	require.NoError(t, err, "failed to update golden file: %s", path)
}

// assertGolden compares actual output against golden file, updating if -update flag is set
func assertGolden(t *testing.T, name string, actual string) {
	t.Helper()
	updateGolden(t, name, actual)
	expected := loadGolden(t, name)
	assert.Equal(t, expected, actual)
}

// Test fixture helpers

func makeBaseResource(edition string, port int, monitoring bool) model.MinecraftResource {
	return model.MinecraftResource{
		Spec: model.Spec{
			Server: model.Server{
				Port: port,
			},
			Minecraft: model.Minecraft{
				Edition:    edition,
				Properties: "level-seed=minectlrocks\nview-distance=10\nenable-jmx-monitoring=false\n",
				Eula:       true,
			},
			Monitoring: model.Monitoring{
				Enabled: monitoring,
			},
		},
	}
}

func makeJavaResource(edition, version string, openJDK int, monitoring bool) model.MinecraftResource {
	r := makeBaseResource(edition, 25565, monitoring)
	r.Spec.Minecraft.Version = version
	r.Spec.Minecraft.Java = model.Java{
		OpenJDK: openJDK,
		Xms:     "2G",
		Xmx:     "2G",
		Rcon: model.Rcon{
			Port:      2,
			Password:  "test",
			Enabled:   true,
			Broadcast: true,
		},
	}
	return r
}

func makeBedrockResource(version string, monitoring bool) model.MinecraftResource {
	r := makeBaseResource("bedrock", 19132, monitoring)
	r.Spec.Minecraft.Version = version
	r.Spec.Minecraft.Eula = false
	return r
}

// Pre-defined test fixtures
var (
	bedrock = makeBedrockResource("1.17.10.04", true)

	bedrockNoMon = makeBedrockResource("1.17.10.04", false)

	java = makeJavaResource("java", "1.17", 16, true)

	javaAdditionalOptions = func() model.MinecraftResource {
		r := makeJavaResource("java", "1.17", 16, true)
		r.Spec.Minecraft.Java.Options = []string{
			"-XX:+UseG1GC",
			"-XX:+ParallelRefProcEnabled",
		}
		return r
	}()

	papermc = makeJavaResource("papermc", "1.17.1-157", 16, true)

	craftbukkit = makeJavaResource("craftbukkit", "1.17.1-138", 16, true)

	fabric = makeJavaResource("fabric", "1.17.1-138", 16, true)

	fabricNoMon = makeJavaResource("fabric", "1.17.1-138", 16, false)

	forge = makeJavaResource("forge", "1.17.1-138", 16, true)

	spigot = makeJavaResource("spigot", "1.17.1-138", 16, true)

	nukkit = func() model.MinecraftResource {
		r := makeJavaResource("nukkit", "1.0-SNAPSHOT", 8, false)
		r.Spec.Server.Port = 19132
		return r
	}()

	powerNukkit = func() model.MinecraftResource {
		r := makeJavaResource("powernukkit", "1.5.1.0-PN", 8, false)
		r.Spec.Server.Port = 19132
		return r
	}()

	purpur = makeJavaResource("purpur", "1.19", 16, false)
)

// Table-driven tests for template generation
func TestBashTemplates(t *testing.T) {
	tests := []struct {
		name       string
		resource   *model.MinecraftResource
		mount      string
		goldenFile string
	}{
		{"BedrockBash", &bedrock, "", "bedrock_bash_want"},
		{"BedrockBashNoMon", &bedrockNoMon, "", "bedrock_bash_no_mon_want"},
		{"JavaBash", &java, "", "java_bash_want"},
		{"BedrockBashMount", &bedrock, "sdc", "bedrock_bash_mount_want"},
		{"JavaBashMount", &java, "sdc", "java_bash_mount_want"},
		{"JavaAdditionalOptionsMount", &javaAdditionalOptions, "sdc", "java_bash_additional_options_mount_want"},
		{"PaperMCBash", &papermc, "sdc", "paper_m_c_bash_mount_want"},
		{"CraftBukkitBash", &craftbukkit, "sda", "craftbukkit_bash_want"},
		{"FabricBash", &fabric, "sda", "fabric_bash_want"},
		{"FabricBashNoMon", &fabricNoMon, "sda", "fabric_bash_no_mon_want"},
		{"ForgeBash", &forge, "sda", "forge_bash_want"},
		{"SpigotBash", &spigot, "sda", "spigot_bash_want"},
		{"NukkitBash", &nukkit, "sda", "nukkit_bash_want"},
		{"PowerNukkitBash", &powerNukkit, "sda", "power_nukkit_bash_want"},
		{"PurpurBash", &purpur, "sda", "purpur_bash_want"},
	}

	tmpl, err := NewTemplateBash()
	require.NoError(t, err)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tmpl.GetTemplate(tt.resource, &CreateUpdateTemplateArgs{
				Mount: tt.mount,
				Name:  TemplateBash,
			})
			require.NoError(t, err)
			assertGolden(t, tt.goldenFile, got)
		})
	}
}

func TestCloudInitTemplates(t *testing.T) {
	tests := []struct {
		name       string
		resource   *model.MinecraftResource
		mount      string
		goldenFile string
	}{
		{"BedrockCloudInit", &bedrock, "sda", "bedrock_cloud_init_want"},
		{"JavaCloudInit", &java, "sda", "java_cloud_init_want"},
		{"PaperMCCloudInit", &papermc, "sda", "paper_m_c_cloud_init_want"},
		{"CraftBukkitCloudInit", &craftbukkit, "sda", "craftbukkit_cloud_init_want"},
		{"FabricCloudInit", &fabric, "sda", "fabric_cloud_init_want"},
		{"FabricCloudInitNoMon", &fabricNoMon, "sda", "fabric_cloud_init_no_mon_want"},
		{"ForgeCloudInit", &forge, "sda", "forge_cloud_init_want"},
		{"SpigotCloudInit", &spigot, "sda", "spigot_cloud_init_want"},
		{"NukkitCloudInit", &nukkit, "sda", "nukkit_cloud_init_want"},
		{"PowerNukkitCloudInit", &powerNukkit, "sda", "power_nukkit_cloud_init_want"},
		{"PurpurCloudInit", &purpur, "sda", "purpur_cloud_init_want"},
	}

	tmpl, err := NewTemplateCloudConfig()
	require.NoError(t, err)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tmpl.GetTemplate(tt.resource, &CreateUpdateTemplateArgs{
				Mount: tt.mount,
				Name:  TemplateCloudConfig,
			})
			require.NoError(t, err)
			assertGolden(t, tt.goldenFile, got)
		})
	}
}

// TestInstallStepChecks verifies that the Java and Bedrock install steps
// fail on version lookup errors, reject non-https download URLs, and no longer
// install the libssl1.1 package. The bash steps must not contain single quotes,
// because update/server.go wraps them in sudo bash -c '...'.
func TestInstallStepChecks(t *testing.T) {
	bashTmpl, err := NewTemplateBash()
	require.NoError(t, err)
	cloudInitTmpl, err := NewTemplateCloudConfig()
	require.NoError(t, err)

	tests := []struct {
		name     string
		tmpl     *Template
		resource *model.MinecraftResource
		template Name
		isBash   bool
		contains []string
	}{
		{"JavaBash", bashTmpl, &java, TemplateJavaBinary, true, []string{`curl -sLSf "$URL"`}},
		{"JavaCloudInit", cloudInitTmpl, &java, TemplateJavaBinary, false, []string{`curl -sLSf "$URL"`}},
		{"BedrockBash", bashTmpl, &bedrock, TemplateBedrockBinary, true, []string{`-A "minectl"`, "unzip -o /tmp/bedrock-server.zip -d /minecraft ||", "chmod +x /minecraft/bedrock_server ||"}},
		{"BedrockCloudInit", cloudInitTmpl, &bedrock, TemplateBedrockBinary, false, []string{`-A "minectl"`, "unzip -o /tmp/bedrock-server.zip -d /minecraft ||", "chmod +x /minecraft/bedrock_server ||"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.tmpl.GetTemplate(tt.resource, &CreateUpdateTemplateArgs{Name: tt.template})
			require.NoError(t, err)

			assert.Contains(t, got, "curl -sSf https://")
			assert.Contains(t, got, `case "$URL" in https://*) ;;`)
			assert.Contains(t, got, "exit 1")
			for _, want := range tt.contains {
				assert.Contains(t, got, want)
			}
			for _, unwanted := range []string{"libssl1.1", "wget", "dpkg"} {
				assert.NotContains(t, got, unwanted)
			}
			if tt.isBash {
				assert.NotContains(t, got, "'")
			}
		})
	}
}

// TestServerUDPPorts verifies that Bedrock pins the NetherNet gameplay UDP port
// to the server port with the public IP placeholder in both renderers, that a
// user value wins, and that other editions get no server-udp-ports line. It
// also checks that only safe values with the placeholder get the start script.
func TestServerUDPPorts(t *testing.T) {
	bashTmpl, err := NewTemplateBash()
	require.NoError(t, err)
	cloudInitTmpl, err := NewTemplateCloudConfig()
	require.NoError(t, err)

	renderers := []struct {
		name     string
		tmpl     *Template
		template Name
	}{
		{"Bash", bashTmpl, TemplateBash},
		{"CloudInit", cloudInitTmpl, TemplateCloudConfig},
	}

	const defaultUDPPorts = "server-udp-ports=<public_ip>:19132:19132"

	tests := []struct {
		name       string
		resource   *model.MinecraftResource
		want       string
		wantScript bool
	}{
		{"BedrockDefault", &bedrock, defaultUDPPorts, true},
		{"BedrockUserPlaceholder", bedrockWithProperty("server-udp-ports=<public_ip>:19140:19140"), "server-udp-ports=<public_ip>:19140:19140", true},
		{"BedrockUserLiteralIP", bedrockWithProperty("server-udp-ports=54.93.173.17:19132:19132"), "server-udp-ports=54.93.173.17:19132:19132", false},
		{"BedrockUserPort", bedrockWithProperty("server-udp-ports=19140"), "server-udp-ports=19140", false},
		{"BedrockUserUnsafeDollar", bedrockWithProperty("server-udp-ports=<public_ip>:$PORT:19132"), "server-udp-ports=<public_ip>:$PORT:19132", false},
		{"BedrockUserUnsafeSpace", bedrockWithProperty("server-udp-ports=<public_ip>:19132 :19132"), "server-udp-ports=<public_ip>:19132 :19132", false},
		{"BedrockMultipassDefault", bedrockOnCloud("multipass", ""), "server-udp-ports=19132", false},
		{"BedrockMultipassUserPlaceholder", bedrockOnCloud("multipass", defaultUDPPorts), defaultUDPPorts, true},
		{"BedrockAWSDefault", bedrockOnCloud("aws", ""), defaultUDPPorts, true},
		{"Java", &java, "", false},
		{"Nukkit", &nukkit, "", false},
		{"PowerNukkit", &powerNukkit, "", false},
	}

	for _, r := range renderers {
		for _, tt := range tests {
			t.Run(r.name+tt.name, func(t *testing.T) {
				got, err := r.tmpl.GetTemplate(tt.resource, &CreateUpdateTemplateArgs{Name: r.template})
				require.NoError(t, err)
				if tt.wantScript {
					assert.Contains(t, got, "ExecStartPre=/usr/local/bin/minectl-bedrock-public-ip\n")
					assert.Contains(t, got, "RAW=\""+strings.TrimPrefix(tt.want, "server-udp-ports=")+"\"\n")
					assert.Contains(t, got, "Wants=network-online.target\n")
					assert.Contains(t, got, "After=network-online.target\n")
					assert.Contains(t, got, "TimeoutStartSec=180\n")
				} else {
					assert.NotContains(t, got, "minectl-bedrock-public-ip")
					assert.NotContains(t, got, "ExecStartPre")
					assert.NotContains(t, got, "TimeoutStartSec")
				}
				if tt.want == "" {
					assert.NotContains(t, got, "server-udp-ports")
					return
				}
				assert.Contains(t, got, tt.want+"\n")
				// The properties line appears once. The script adds no other
				// line that starts with the key.
				assert.Equal(t, 1, strings.Count(got, tt.want+"\n"))
				assert.Equal(t, 1, strings.Count(got, "server-udp-ports="+strings.SplitN(tt.want, "=", 2)[1]))
			})
		}
	}
}

// bedrockWithProperty returns a Bedrock resource with an extra property line.
func bedrockWithProperty(line string) *model.MinecraftResource {
	r := makeBedrockResource("1.26.66.1", false)
	r.Spec.Minecraft.Properties += line + "\n"
	return &r
}

// bedrockOnCloud returns a Bedrock resource on the given cloud, with an
// optional extra property line.
func bedrockOnCloud(cloud, line string) *model.MinecraftResource {
	r := makeBedrockResource("1.26.66.1", false)
	r.Spec.Server.Cloud = cloud
	if line != "" {
		r.Spec.Minecraft.Properties += line + "\n"
	}
	return &r
}

// TestPublicIPScript runs the rendered start script with sh and a stub curl.
func TestPublicIPScript(t *testing.T) {
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sh is not available")
	}
	const (
		stubIP         = "203.0.113.7"
		stubFallbackIP = "198.51.100.1"
		defaultPorts   = "19132:19132"
		ports          = ":" + defaultPorts
		placeholder    = publicIPPlaceholder + ports
	)
	udp := func(value string) string { return serverUDPPortsKey + "=" + value + "\n" }

	script := publicIPScript("bedrock", []string{udp(placeholder)})
	require.NotEmpty(t, script)
	// update/server.go wraps scripts in sudo bash -c '...'.
	assert.NotContains(t, script, "'")

	tests := []struct {
		name       string
		ipify      string // stub output for api.ipify.org, empty means failure
		checkip    string // stub output for checkip.amazonaws.com, empty means failure
		urls       string // MINECTL_PUBLIC_IP_URLS, empty means unset
		failFirst  int    // number of curl calls that fail before the stubs answer
		rounds     string // MINECTL_PUBLIC_IP_ROUNDS, empty means unset
		properties string
		want       string // properties file after the run
		wantValue  string // logged server-udp-ports value
		warning    bool
	}{
		{"FirstLookup", stubIP, stubFallbackIP, "", 0, "", "level-name=x\n" + udp(placeholder) + "view-distance=10\n", "level-name=x\n" + udp(stubIP+ports) + "view-distance=10\n", stubIP + ports, false},
		{"Fallback", "", stubFallbackIP + "\n", "", 0, "", udp(defaultPorts), udp(stubFallbackIP + ports), stubFallbackIP + ports, false},
		{"FallbackAfterInvalid", "<html>error</html>", stubFallbackIP, "", 0, "", udp("1.2.3.4" + ports), udp(stubFallbackIP + ports), stubFallbackIP + ports, false},
		{"BothFail", "", "", "", 0, "", udp(placeholder), udp(defaultPorts), defaultPorts, true},
		{"BothInvalid", "999.1.1.1", "not-an-ip", "", 0, "", udp(placeholder), udp(defaultPorts), defaultPorts, true},
		{"MissingLine", stubIP, "", "", 0, "", "level-name=x\n", "level-name=x\n" + udp(stubIP+ports), stubIP + ports, false},
		{"OverrideURLs", stubIP, stubFallbackIP, "https://custom.example/ip https://checkip.amazonaws.com", 0, "", udp(placeholder), udp(stubFallbackIP + ports), stubFallbackIP + ports, false},
		{"OverrideURLsAllFail", stubIP, "", "https://custom.example/ip", 0, "", udp(placeholder), udp(defaultPorts), defaultPorts, true},
		{"RetryAfterNetworkUp", stubIP, stubFallbackIP, "", 4, "", udp(placeholder), udp(stubIP + ports), stubIP + ports, false},
		{"RetryAllRoundsFail", stubIP, stubFallbackIP, "", 6, "3", udp(placeholder), udp(defaultPorts), defaultPorts, true},
		{"RetryInvalidRounds", stubIP, stubFallbackIP, "", 12, "x", udp(placeholder), udp(defaultPorts), defaultPorts, true},
		{"MissingLineNoTrailingNewline", stubIP, "", "", 0, "", "level-name=x", "level-name=x\n" + udp(stubIP+ports), stubIP + ports, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			binDir := filepath.Join(dir, "bin")
			require.NoError(t, os.Mkdir(binDir, 0o755)) //nolint:gosec // test directory for the curl stub
			writeStub(t, binDir, "ipify", tt.ipify)
			writeStub(t, binDir, "checkip", tt.checkip)
			failCount := filepath.Join(binDir, "fail-count")
			writeStub(t, binDir, "fail-count", strconv.Itoa(tt.failFirst))
			curl := "#!/bin/sh\n" +
				"n=$(cat \"" + failCount + "\")\n" +
				"if [ \"$n\" -gt 0 ]; then echo $((n - 1)) >\"" + failCount + "\"; exit 6; fi\n" +
				"for a in \"$@\"; do url=\"$a\"; done\n" +
				"case \"$url\" in\n" +
				"*api.ipify.org*) f=\"" + binDir + "/ipify\" ;;\n" +
				"*checkip.amazonaws.com*) f=\"" + binDir + "/checkip\" ;;\n" +
				"*) exit 6 ;;\n" +
				"esac\n" +
				"[ -s \"$f\" ] || exit 22\n" +
				"cat \"$f\"\n"
			require.NoError(t, os.WriteFile(filepath.Join(binDir, "curl"), []byte(curl), 0o755)) //nolint:gosec // the stub must be executable

			props := filepath.Join(dir, "server.properties")
			require.NoError(t, os.WriteFile(props, []byte(tt.properties), 0o600))
			scriptPath := filepath.Join(dir, "minectl-bedrock-public-ip")
			require.NoError(t, os.WriteFile(scriptPath, []byte(script), 0o600))

			cmd := exec.Command("sh", scriptPath) //nolint:gosec // runs the test script from a temp directory
			cmd.Env = append(os.Environ(),
				"PATH="+binDir+string(os.PathListSeparator)+os.Getenv("PATH"),
				"MINECTL_SERVER_PROPERTIES="+props,
				"MINECTL_PUBLIC_IP_RETRY_DELAY=0",
			)
			if tt.rounds != "" {
				cmd.Env = append(cmd.Env, "MINECTL_PUBLIC_IP_ROUNDS="+tt.rounds)
			}
			if tt.urls != "" {
				cmd.Env = append(cmd.Env, "MINECTL_PUBLIC_IP_URLS="+tt.urls)
			}
			var stdout, stderr bytes.Buffer
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr
			require.NoError(t, cmd.Run(), "stderr: %s", stderr.String())

			got, err := os.ReadFile(props) //nolint:gosec // path is in a test temp directory
			require.NoError(t, err)
			assert.Equal(t, tt.want, string(got))

			assert.Equal(t, "minectl: server-udp-ports="+tt.wantValue+"\n", stdout.String())
			if tt.failFirst > 0 {
				assert.Contains(t, stderr.String(), "retrying in 0s")
			}
			switch {
			case tt.warning:
				assert.Contains(t, stderr.String(), "warning")
			case tt.failFirst > 0:
				assert.NotContains(t, stderr.String(), "warning")
			default:
				assert.Empty(t, stderr.String())
			}
		})
	}
}

// writeStub writes the output of a stubbed lookup service.
func writeStub(t *testing.T, dir, name, content string) {
	t.Helper()
	require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600))
}

// Helper for config template tests
func makeWizardMock() model.Wizard {
	return model.Wizard{
		Name:       "minecraft",
		Provider:   "DigitalOcean",
		Plan:       "xxx",
		Region:     "xxx",
		SSH:        "xxx",
		Features:   []string{"Monitoring", "RCON"},
		Java:       "8",
		Heap:       "2G",
		RconPw:     "xxx",
		Edition:    "java",
		Version:    "xx",
		Properties: "level-seed=minectlrocks\nview-distance=10\nenable-jmx-monitoring=false",
	}
}

func TestConfigTemplates(t *testing.T) {
	tests := []struct {
		name       string
		wizardMod  func(w model.Wizard) model.Wizard
		goldenFile string
	}{
		{
			name:       "FullFeatureJava",
			wizardMod:  func(w model.Wizard) model.Wizard { return w },
			goldenFile: "full_feature_java",
		},
		{
			name: "JavaWithoutRcon",
			wizardMod: func(w model.Wizard) model.Wizard {
				w.Features = []string{"Monitoring"}
				return w
			},
			goldenFile: "java_without_rcon",
		},
		{
			name: "PlainJavaNoThrill",
			wizardMod: func(w model.Wizard) model.Wizard {
				w.Features = []string{}
				return w
			},
			goldenFile: "plain_java_no_thrill",
		},
		{
			name: "BedrockConfig",
			wizardMod: func(w model.Wizard) model.Wizard {
				w.Edition = "bedrock"
				return w
			},
			goldenFile: "bedrock_config",
		},
		{
			name: "NukkitConfig",
			wizardMod: func(w model.Wizard) model.Wizard {
				w.Edition = "nukkit"
				return w
			},
			goldenFile: "nukkit_config",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wizard := tt.wizardMod(makeWizardMock())
			got, err := NewTemplateConfig(wizard)
			require.NoError(t, err)
			assertGolden(t, tt.goldenFile, got)
		})
	}
}
