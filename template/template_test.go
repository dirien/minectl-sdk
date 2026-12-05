package template

import (
	"flag"
	"os"
	"path/filepath"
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

// TestBedrockTransportDefault verifies that Bedrock servers get
// transport=raknet in server.properties when the user did not set a transport.
// Bedrock 1.26.x defaults to nethernet, which does not accept RakNet clients
// on the server port. A transport set by the user must always win.
func TestBedrockTransportDefault(t *testing.T) {
	const nethernet = "transport=nethernet"
	withProperties := func(r model.MinecraftResource, properties string) *model.MinecraftResource {
		r.Spec.Minecraft.Properties = properties
		return &r
	}

	tests := []struct {
		name     string
		resource *model.MinecraftResource
		want     string
		count    int
	}{
		{"BedrockWithoutTransport", &bedrock, defaultBedrockTransport, 1},
		{"BedrockWithNethernet", withProperties(bedrock, "level-seed=minectlrocks\n"+nethernet+"\n"), nethernet, 1},
		{"BedrockWithRaknet", withProperties(bedrock, defaultBedrockTransport+"\nlevel-seed=minectlrocks\n"), defaultBedrockTransport, 1},
		{"BedrockWithSpacedTransport", withProperties(bedrock, "transport = nethernet"), "transport = nethernet", 1},
		{"Java", &java, "", 0},
	}

	renderers := []struct {
		name string
		new  func() (*Template, error)
		tmpl Name
	}{
		{"Bash", NewTemplateBash, TemplateBash},
		{"CloudInit", NewTemplateCloudConfig, TemplateCloudConfig},
	}

	for _, r := range renderers {
		tmpl, err := r.new()
		require.NoError(t, err)
		for _, tt := range tests {
			t.Run(r.name+"/"+tt.name, func(t *testing.T) {
				got, err := tmpl.GetTemplate(tt.resource, &CreateUpdateTemplateArgs{Name: r.tmpl})
				require.NoError(t, err)

				transportLines := 0
				for _, line := range strings.Split(got, "\n") {
					if strings.HasPrefix(strings.TrimSpace(line), "transport") {
						transportLines++
					}
				}
				assert.Equal(t, tt.count, transportLines)
				if tt.want != "" {
					assert.Contains(t, got, tt.want)
				}
				if tt.want != defaultBedrockTransport {
					assert.NotContains(t, got, defaultBedrockTransport)
				}
			})
		}
	}
}

func TestServerProperties(t *testing.T) {
	const (
		property  = "a=1\n"
		nethernet = "transport=nethernet"
	)
	tests := []struct {
		name       string
		edition    string
		properties string
		want       string
	}{
		{"BedrockEmpty", bedrockEdition, "", defaultBedrockTransport},
		{"BedrockTrailingNewline", bedrockEdition, property, property + defaultBedrockTransport + "\n"},
		{"BedrockNoTrailingNewline", bedrockEdition, "a=1", property + defaultBedrockTransport},
		{"BedrockCommentedTransport", bedrockEdition, "# " + nethernet + "\n", "# " + nethernet + "\n" + defaultBedrockTransport + "\n"},
		{"BedrockTransportSet", bedrockEdition, nethernet, nethernet},
		{"BedrockSimilarKey", bedrockEdition, "transport-mode=x", "transport-mode=x\n" + defaultBedrockTransport},
		{"JavaUnchanged", "java", property, property},
		{"NukkitUnchanged", "nukkit", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &model.MinecraftResource{Spec: model.Spec{Minecraft: model.Minecraft{
				Edition:    tt.edition,
				Properties: tt.properties,
			}}}
			assert.Equal(t, tt.want, serverProperties(m))
			assert.Equal(t, tt.properties, m.Spec.Minecraft.Properties)
		})
	}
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
