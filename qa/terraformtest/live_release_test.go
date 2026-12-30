package terraformtest

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/databricks/databricks-sdk-go/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/require"
)

const releaseVersion = "1.2.3"

// providerWiring is what Terraform can run in a case: in-process factories at
// the case and at each step, the destroy step included, external providers,
// and the configuration of the import step.
type providerWiring struct {
	CaseFactories bool
	StepFactories []bool
	External      map[string]resource.ExternalProvider
	ImportConfig  string
}

func caseProviderWiring(tc resource.TestCase) providerWiring {
	wiring := providerWiring{CaseFactories: tc.ProtoV6ProviderFactories != nil, External: tc.ExternalProviders}
	for _, s := range tc.Steps {
		wiring.StepFactories = append(wiring.StepFactories, s.ProtoV6ProviderFactories != nil)
		if s.ImportState {
			wiring.ImportConfig = s.Config
		}
	}
	return wiring
}

func TestLiveCaseProviderSelection(t *testing.T) {
	// Implementation selection moves the factories to every step, which a
	// released provider must also remove. The live loader rejects it, so the
	// journey loads with the replay loader here.
	implementations := strings.Replace(liveJourneyWithImport, "  - name: rename\n", "  - name: rename\n    provider_implementations:\n      databricks_group: sdkv2\n", 1)
	released := map[string]resource.ExternalProvider{"databricks": {Source: "databricks/databricks", VersionConstraint: "1.2.3"}}
	for _, tc := range []struct {
		name, journey string
		provider      LiveProvider
		want          providerWiring
	}{
		{
			name:    "checkout",
			journey: liveJourneyWithImport,
			want:    providerWiring{CaseFactories: true, StepFactories: []bool{false, false, false, false}, ImportConfig: unpinnedImportConfig},
		},
		{
			name:    "checkout with implementation selection",
			journey: implementations,
			want:    providerWiring{StepFactories: []bool{true, true, true, true}, ImportConfig: unpinnedImportConfig},
		},
		{
			name:     "release",
			journey:  liveJourneyWithImport,
			provider: LiveProvider{ReleaseVersion: releaseVersion, MirrorDirectory: t.TempDir()},
			want:     providerWiring{StepFactories: []bool{false, false, false, false}, External: released, ImportConfig: pinnedImportConfig},
		},
		{
			name:     "release with implementation selection",
			journey:  implementations,
			provider: LiveProvider{ReleaseVersion: releaseVersion, MirrorDirectory: t.TempDir()},
			want:     providerWiring{StepFactories: []bool{false, false, false, false}, External: released, ImportConfig: pinnedImportConfig},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "live.yaml")
			require.NoError(t, os.WriteFile(path, []byte(tc.journey), 0600))
			definition, err := loadDefinition(path)
			require.NoError(t, err)
			target := LiveTarget{Host: "https://example.com", Provider: tc.provider}
			testCase := terraformCase(t, definition, liveBoundary{t: t}, target.clientConfig, target.configureCase(nil, nil))
			require.Equal(t, tc.want, caseProviderWiring(testCase))
		})
	}
}

// liveJourneyWithImport has three steps, so its case has four with destroy.
const liveJourneyWithImport = `version: 1
steps:
  - name: create
    config: 'resource "databricks_group" "this" { display_name = "a" }'
  - name: rename
    config: 'resource "databricks_group" "this" { display_name = "b" }'
  - name: import
    config: 'resource "databricks_group" "this" { display_name = "b" }'
    import:
      resource: databricks_group.this
      persist: false
      id: group-1
`

const (
	unpinnedImportConfig = `terraform {
  required_providers {
    databricks = { source = "databricks/databricks" }
  }
}
resource "databricks_group" "this" { display_name = "b" }`
	pinnedImportConfig = `terraform {
  required_providers {
    databricks = { source = "databricks/databricks", version = "1.2.3" }
  }
}
resource "databricks_group" "this" { display_name = "b" }`
)

func TestPinReleasedProvider(t *testing.T) {
	const group = `resource "databricks_group" "this" { display_name = "a" }`
	const pinned = "terraform {\n  required_providers {\n    databricks = { source = \"databricks/databricks\", version = \"1.2.3\" }\n  }\n}\n"
	const own = "terraform {\n  required_providers {\n    databricks = { source = \"databricks/databricks\", version = \"1.2.3\" }\n  }\n}\n" + group
	for _, tc := range []struct {
		name, source, want string
	}{
		{name: "no terraform block", source: group, want: pinned + group},
		{name: "commented terraform block", source: "# terraform {\n" + group, want: pinned + "# terraform {\n" + group},
		{name: "unpinned import requirements", source: providerRequirements("") + group, want: pinned + group},
		{name: "own terraform block", source: own, want: own},
		{name: "configuration that doesn't parse", source: "terraform {\n" + group, want: "terraform {\n" + group},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, pinReleasedProvider(tc.source, releaseVersion))
		})
	}
}

func TestReleasedProviderCLIConfig(t *testing.T) {
	want := `provider_installation {
  filesystem_mirror {
    path = "/opt/provider mirror"
  }
}
`
	require.Equal(t, want, string(releasedProviderCLIConfig("/opt/provider mirror")))
}

func TestReleasedProviderEnvironment(t *testing.T) {
	for _, tc := range []struct {
		name, token, wantToken string
	}{
		{name: "target token", token: "run-token", wantToken: "run-token"},
		{name: "placeholder token", wantToken: "live-token"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			target := LiveTarget{Host: "http://127.0.0.1:8080", Token: tc.token}
			require.Equal(t, map[string]string{
				"HOME":                   "/home",
				"TF_CLI_CONFIG_FILE":     "/home/terraform.tfrc",
				"TF_DATA_DIR":            "/home/terraform-data",
				"DATABRICKS_HOST":        "http://127.0.0.1:8080",
				"DATABRICKS_TOKEN":       tc.wantToken,
				"DATABRICKS_AUTH_TYPE":   "pat",
				"DATABRICKS_CONFIG_FILE": "/home/databrickscfg",
			}, releasedProviderEnvironment(target, "/home", "/home/terraform.tfrc", "/home/databrickscfg"))
		})
	}
}

func TestAmbientReleaseEnvironment(t *testing.T) {
	environ := []string{
		"PATH=/bin",
		"DATABRICKS_TOKEN=ambient",
		"DATABRICKS_CONFIG_PROFILE=dev",
		"TF_CLI_ARGS_init=-lockfile=readonly",
		"TF_CLI_ARGS=-no-color",
		"tf_cli_args_plan=-refresh=false",
		"TF_PLUGIN_CACHE_DIR=/cache",
		"TF_DATA_DIR=/shared/.terraform",
		"TF_ACC_TERRAFORM_PATH=/bin/terraform",
		"ARM_USE_MSI=maybe",
		"ARM_SUBSCRIPTION_ID=unread",
	}
	want := []string{
		"ARM_USE_MSI",
		"DATABRICKS_CONFIG_PROFILE",
		"DATABRICKS_TOKEN",
		"TF_CLI_ARGS",
		"TF_CLI_ARGS_init",
		"TF_PLUGIN_CACHE_DIR",
		"tf_cli_args_plan",
	}
	require.Equal(t, want, ambientReleaseEnvironment(environ, []string{"ARM_USE_MSI", "DATABRICKS_HOST"}))
}

func TestSDKEnvironmentVariablesIncludeOtherPrefixes(t *testing.T) {
	require.Subset(t, sdkEnvironmentVariables(), []string{"DATABRICKS_HOST", "ARM_USE_MSI", "GOOGLE_CREDENTIALS", "SYSTEM_ACCESSTOKEN"})
}

func TestSaveEnvironmentRestoresValues(t *testing.T) {
	t.Setenv("TERRAFORMTEST_SAVED_SET", "before")
	t.Setenv("TERRAFORMTEST_SAVED_UNSET", "")
	require.NoError(t, os.Unsetenv("TERRAFORMTEST_SAVED_UNSET"))
	restore := saveEnvironment([]string{"TERRAFORMTEST_SAVED_SET", "TERRAFORMTEST_SAVED_UNSET"})
	t.Setenv("TERRAFORMTEST_SAVED_SET", "during")
	t.Setenv("TERRAFORMTEST_SAVED_UNSET", "during")
	restore()
	set, setExists := os.LookupEnv("TERRAFORMTEST_SAVED_SET")
	_, unsetExists := os.LookupEnv("TERRAFORMTEST_SAVED_UNSET")
	require.Equal(t, []any{"before", true, false}, []any{set, setExists, unsetExists})
}

func TestLiveProviderVersion(t *testing.T) {
	require.Equal(t, "1.2.3-beta.1", LiveProvider{ReleaseVersion: "1.2.3-beta.1", MirrorDirectory: "/mirror"}.Version())
	// The checkout's version changes with each release, so the test checks its form.
	require.Regexp(t, exactProviderVersion, LiveProvider{}.Version())
}

func TestLiveTargetValidateProvider(t *testing.T) {
	mirror := t.TempDir()
	file := filepath.Join(mirror, "file")
	require.NoError(t, os.WriteFile(file, nil, 0600))
	// Every rejection is an errInvalidLiveProvider. wantIs names its cause too.
	for _, tc := range []struct {
		name    string
		target  LiveTarget
		wantErr string
		wantIs  error
	}{
		{name: "checkout", target: LiveTarget{}},
		{name: "release", target: LiveTarget{Provider: LiveProvider{ReleaseVersion: "1.2.3", MirrorDirectory: mirror}}},
		{name: "prerelease", target: LiveTarget{Provider: LiveProvider{ReleaseVersion: "1.2.3-beta.1", MirrorDirectory: mirror}}},
		{
			name:    "leading zero",
			target:  LiveTarget{Provider: LiveProvider{ReleaseVersion: "01.2.3", MirrorDirectory: mirror}},
			wantErr: `LiveProvider.ReleaseVersion must be an exact version such as 1.2.3, got "01.2.3"`,
		},
		{
			name:    "prerelease with a leading zero",
			target:  LiveTarget{Provider: LiveProvider{ReleaseVersion: "1.2.3-beta.01", MirrorDirectory: mirror}},
			wantErr: `LiveProvider.ReleaseVersion must be an exact version such as 1.2.3, got "1.2.3-beta.01"`,
		},
		{
			name:    "prerelease with an empty identifier",
			target:  LiveTarget{Provider: LiveProvider{ReleaseVersion: "1.2.3-beta..1", MirrorDirectory: mirror}},
			wantErr: `LiveProvider.ReleaseVersion must be an exact version such as 1.2.3, got "1.2.3-beta..1"`,
		},
		{
			name:    "mirror without version",
			target:  LiveTarget{Provider: LiveProvider{MirrorDirectory: mirror}},
			wantErr: "LiveProvider.MirrorDirectory requires ReleaseVersion",
		},
		{
			name:    "version constraint",
			target:  LiveTarget{Provider: LiveProvider{ReleaseVersion: "~> 1.2", MirrorDirectory: mirror}},
			wantErr: `LiveProvider.ReleaseVersion must be an exact version such as 1.2.3, got "~> 1.2"`,
		},
		{
			name:    "version with a leading v",
			target:  LiveTarget{Provider: LiveProvider{ReleaseVersion: "v1.2.3", MirrorDirectory: mirror}},
			wantErr: `LiveProvider.ReleaseVersion must be an exact version such as 1.2.3, got "v1.2.3"`,
		},
		{
			name:    "version without mirror",
			target:  LiveTarget{Provider: LiveProvider{ReleaseVersion: "1.2.3"}},
			wantErr: "LiveProvider.MirrorDirectory is required with ReleaseVersion",
		},
		{
			// The operating system words the cause, so only its kind is checked.
			name:   "missing mirror",
			target: LiveTarget{Provider: LiveProvider{ReleaseVersion: "1.2.3", MirrorDirectory: filepath.Join(mirror, "missing")}},
			wantIs: fs.ErrNotExist,
		},
		{
			name:    "mirror is a file",
			target:  LiveTarget{Provider: LiveProvider{ReleaseVersion: "1.2.3", MirrorDirectory: file}},
			wantErr: "LiveProvider.MirrorDirectory " + file + " is not a directory",
		},
		{
			name: "release with a client customizer",
			target: LiveTarget{
				Provider:  LiveProvider{ReleaseVersion: "1.2.3", MirrorDirectory: mirror},
				Configure: noClientChanges,
			},
			wantErr: "LiveTarget.Configure applies only to the checkout provider; a released provider reads Host and Token from its environment",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.target.validateProvider()
			if tc.wantErr == "" && tc.wantIs == nil {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, errInvalidLiveProvider)
			if tc.wantIs != nil {
				require.ErrorIs(t, err, tc.wantIs)
			}
			if tc.wantErr != "" {
				require.EqualError(t, err, tc.wantErr)
			}
		})
	}
}

func TestLoadLiveDefinitionForReleasedProvider(t *testing.T) {
	step := func(hcl string) string {
		return "version: 1\nsteps:\n  - name: create\n    config: |\n" + indent(hcl, "      ")
	}
	const group = `resource "databricks_group" "this" { display_name = "a" }`
	required := func(attributes string) string {
		return step("terraform {\n  required_providers {\n    databricks = { " + attributes + " }\n  }\n}\n" + group)
	}
	// A config_file step's HCL is checked as an inline step's is. The second
	// step's file also becomes the destroy step's configuration.
	configFile := func(name string) string {
		return step(group) + "  - name: update\n    config_file: configs/" + name + "\n"
	}
	// Every rejection but liveModeError's is an errUnsupportedReleasedJourney,
	// and the whole message is checked too.
	for _, tc := range []struct {
		name, journey, wantErr string
		configs                map[string]string
		liveModeError          bool
	}{
		{name: "no terraform block", journey: step(group)},
		{
			name:    "config_file",
			journey: configFile("update.tf"),
			configs: map[string]string{"update.tf": group},
		},
		{
			name:    "config_file with endpoint and credentials",
			journey: configFile("other_host.tf"),
			configs: map[string]string{"other_host.tf": "provider \"databricks\" {\n  host = \"https://other.example.com\"\n}\n" + group},
			wantErr: "step 2 (update): a released provider takes its host and credentials from LiveTarget, so its provider block must not set host",
		},
		{name: "matching requirement", journey: required(`source = "databricks/databricks", version = "1.2.3"`)},
		{name: "matching requirement with operator", journey: required(`source = "registry.terraform.io/databricks/databricks", version = "= 1.2.3"`)},
		{
			name:    "other version",
			journey: required(`source = "databricks/databricks", version = "1.2.4"`),
			wantErr: `step 1 (create): required_providers.databricks must have source "databricks/databricks" and version "1.2.3" to run the released provider, got source "databricks/databricks" and version "1.2.4"`,
		},
		{
			name:    "version constraint",
			journey: required(`source = "databricks/databricks", version = ">= 1.2.3"`),
			wantErr: `step 1 (create): required_providers.databricks must have source "databricks/databricks" and version "1.2.3" to run the released provider, got source "databricks/databricks" and version ">= 1.2.3"`,
		},
		{
			name:    "other source",
			journey: required(`source = "example/databricks", version = "1.2.3"`),
			wantErr: `step 1 (create): required_providers.databricks must have source "databricks/databricks" and version "1.2.3" to run the released provider, got source "example/databricks" and version "1.2.3"`,
		},
		{
			name:    "requirement with configuration aliases",
			journey: required(`source = "databricks/databricks", version = "1.2.3", configuration_aliases = [databricks.workspace]`),
		},
		{name: "configuration that doesn't parse", journey: step("terraform {\n" + group)},
		{name: "provider block with allowed settings", journey: step("provider \"databricks\" {\n  account_id = \"abc\"\n  http_timeout_seconds = 30\n}\n" + group)},
		{
			name:    "provider block with endpoint and credentials",
			journey: step("provider \"databricks\" {\n  host = \"https://other.example.com\"\n  token = \"t\"\n  account_id = \"abc\"\n}\n" + group),
			wantErr: "step 1 (create): a released provider takes its host and credentials from LiveTarget, so its provider block must not set host, token",
		},
		{
			name:    "JSON configuration",
			journey: step(`{"resource": {"databricks_group": {"this": {"display_name": "a"}}}}`),
			wantErr: "step 1 (create): a released provider does not support JSON configuration; write the step in HCL",
		},
		{
			name:    "provisioner",
			journey: step("resource \"databricks_group\" \"this\" {\n  display_name = \"a\"\n  provisioner \"local-exec\" {\n    command = \"env\"\n  }\n}\n"),
			wantErr: "step 1 (create): a released provider does not support provisioners, whose commands would inherit the target's token",
		},
		{
			name:    "another local name for the provider",
			journey: step("terraform {\n  required_providers {\n    databricks = { source = \"databricks/databricks\", version = \"1.2.3\" }\n    other = { source = \"databricks/databricks\" }\n  }\n}\nprovider \"other\" {\n  host = \"https://other.example.com\"\n}\n" + group),
			wantErr: "step 1 (create): required_providers.other: " + onlyDatabricksProvider,
		},
		{
			name:    "another provider in required_providers",
			journey: step("terraform {\n  required_providers {\n    databricks = { source = \"databricks/databricks\", version = \"1.2.3\" }\n    external = { source = \"hashicorp/external\" }\n  }\n}\n" + group),
			wantErr: "step 1 (create): required_providers.external: " + onlyDatabricksProvider,
		},
		{
			name:    "data source of an implicit provider",
			journey: step("data \"external\" \"env\" {\n  program = [\"env\"]\n}\n" + group),
			wantErr: `step 1 (create): data "external": ` + onlyDatabricksProvider,
		},
		{
			name:    "data source of an implicit provider in a check block",
			journey: step("check \"env\" {\n  data \"external\" \"env\" {\n    program = [\"env\"]\n  }\n  assert {\n    condition = true\n    error_message = \"unused\"\n  }\n}\n" + group),
			wantErr: `step 1 (create): data "external": ` + onlyDatabricksProvider,
		},
		{
			name:    "provider block of another provider",
			journey: step("provider \"external\" {}\n" + group),
			wantErr: `step 1 (create): provider "external": ` + onlyDatabricksProvider,
		},
		{
			name:    "provider argument naming another provider",
			journey: step("resource \"databricks_group\" \"this\" {\n  provider = other.alias\n  display_name = \"a\"\n}\n"),
			wantErr: `step 1 (create): resource "databricks_group": its provider argument must name databricks, since ` + onlyDatabricksProvider,
		},
		{
			name:    "provisioner in a removed block",
			journey: step("removed {\n  from = databricks_group.old\n  provisioner \"local-exec\" {\n    when = destroy\n    command = \"env\"\n  }\n}\n" + group),
			wantErr: "step 1 (create): a released provider does not support provisioners, whose commands would inherit the target's token",
		},
		{
			name:    "built-in Terraform types and a databricks alias",
			journey: step("resource \"terraform_data\" \"marker\" {}\nresource \"databricks_group\" \"this\" {\n  provider = databricks.workspace\n  display_name = \"a\"\n}\n"),
		},
		{
			name:    "terraform header the framework can't find",
			journey: step("terraform /* pinned */ {\n  required_providers {\n    databricks = { source = \"databricks/databricks\", version = \"1.2.3\" }\n  }\n}\n" + group),
			wantErr: `step 1 (create): write the terraform block's header as "terraform {", which the testing framework looks for`,
		},
		{
			name:    "module",
			journey: step("module \"groups\" {\n  source = \"./groups\"\n}\n" + group),
			wantErr: "step 1 (create): a released provider does not support module blocks; run them with the checkout provider",
		},
		{
			name:    "terraform block without databricks",
			journey: step("terraform {\n  required_version = \">= 1.0\"\n}\n" + group),
			wantErr: `step 1 (create): a terraform block must declare databricks in required_providers with source "databricks/databricks" and version "1.2.3"`,
		},
		{
			name:    "files",
			journey: step(group) + "    files:\n      script.py: script.py\n",
			wantErr: "a released provider does not support step 1 (create) files; run them with the checkout provider",
		},
		{
			name:    "implementation selection",
			journey: step(group) + "    provider_implementations:\n      databricks_group: sdkv2\n",
			wantErr: "a released provider does not support step 1 (create) provider_implementations; run them with the checkout provider",
		},
		{
			// Live mode rejects this for both provider builds, before the
			// released-provider checks, with its own error.
			name:          "initial state",
			journey:       step(group) + "initial_state:\n  checkpoint: missing.tfstate\n",
			wantErr:       "live endpoint mode does not support initial_state, which need the local fixture server",
			liveModeError: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			directory := t.TempDir()
			path := filepath.Join(directory, "live.yaml")
			require.NoError(t, os.WriteFile(path, []byte(tc.journey), 0600))
			for name, hcl := range tc.configs {
				require.NoError(t, os.MkdirAll(filepath.Join(directory, "configs"), 0700))
				require.NoError(t, os.WriteFile(filepath.Join(directory, "configs", name), []byte(hcl), 0600))
			}
			_, err := loadLiveDefinition(path, LiveProvider{ReleaseVersion: releaseVersion, MirrorDirectory: t.TempDir()})
			if tc.wantErr == "" {
				require.NoError(t, err)
				return
			}
			if !tc.liveModeError {
				require.ErrorIs(t, err, errUnsupportedReleasedJourney)
			}
			require.EqualError(t, err, tc.wantErr)
		})
	}
}

func noClientChanges(*config.Config) error { return nil }

func indent(text, prefix string) string {
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	return prefix + strings.Join(lines, "\n"+prefix) + "\n"
}

// A version that the mirror lacks must stop the run at init, before the
// provider can send any request. The run fails with t.Fatal, so it runs in a
// subprocess.
func TestRunLiveReleasedProviderMissingFromMirror(t *testing.T) {
	output, err := liveSubprocess(t, liveJourney, "", "TERRAFORMTEST_LIVE_RELEASE="+releaseVersion, "TERRAFORMTEST_LIVE_MIRROR="+t.TempDir())
	require.Error(t, err, output)
	require.Contains(t, output, "provider release 1.2.3")
	requireTerraformInitMissedProvider(t, output)
	require.Contains(t, output, "live server requests: 0")
}

// requireTerraformInitMissedProvider matches the text that the testing
// framework and the Terraform CLI print when init can't install the provider,
// since the subprocess reports that failure only as output.
func requireTerraformInitMissedProvider(t *testing.T, output string) {
	t.Helper()
	require.Contains(t, output, "TestCase error running init")
	require.Contains(t, output, "registry.terraform.io/databricks/databricks")
}
