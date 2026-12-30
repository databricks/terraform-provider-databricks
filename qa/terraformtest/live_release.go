package terraformtest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/databricks/databricks-sdk-go/config"
	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/hashicorp/hcl/v2/hclwrite"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/zclconf/go-cty/cty"

	"github.com/databricks/terraform-provider-databricks/internal/providers/pluginfw"
)

// releasedProviderSource is the registry address of released provider builds.
const releasedProviderSource = "databricks/databricks"

// exactProviderVersion accepts one version, never a constraint such as
// "~> 1.2", so a run always names the build it tested.
var exactProviderVersion = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)` +
	`(-(0|[1-9][0-9]*|[0-9]*[A-Za-z-][0-9A-Za-z-]*)(\.(0|[1-9][0-9]*|[0-9]*[A-Za-z-][0-9A-Za-z-]*))*)?$`)

// releasedProviderSettings are the provider block attributes that a journey may
// set for a released provider. The others choose the endpoint or credentials,
// which would take precedence over the target's host and token.
var releasedProviderSettings = []string{
	"account_id",
	"alias",
	"debug_headers",
	"debug_truncate_bytes",
	"http_timeout_seconds",
	"rate_limit",
	"retry_timeout_seconds",
	"workspace_id",
}

// releasedTerraformTypes are Terraform's built-in resource and data source
// types, which a released-provider journey may use beside databricks ones.
var releasedTerraformTypes = []string{"data terraform_remote_state", "resource terraform_data"}

// onlyDatabricksProvider explains why a released-provider journey may use no
// other provider: Terraform passes its environment, with the target's token,
// to every provider it starts, such as hashicorp/external, which runs commands.
const onlyDatabricksProvider = "a released provider journey may use only the databricks provider, since any other provider would get the target's token in its environment"

// errInvalidLiveProvider classifies a provider selection that the runner
// rejects, and errUnsupportedReleasedJourney a journey that a released
// provider can't run. Tests match them with errors.Is.
var (
	errInvalidLiveProvider        = errors.New("invalid live provider selection")
	errUnsupportedReleasedJourney = errors.New("journey unsupported by a released provider")
)

// classifiedError reports its kind to errors.Is and keeps its message as the
// caller reads it, without the kind in front.
type classifiedError struct {
	kind    error
	message string
	cause   error
}

func (e classifiedError) Error() string        { return e.message }
func (e classifiedError) Is(target error) bool { return target == e.kind }
func (e classifiedError) Unwrap() error        { return e.cause }

func liveProviderErrorf(format string, args ...any) error {
	return classifiedError{kind: errInvalidLiveProvider, message: fmt.Sprintf(format, args...)}
}

func releasedJourneyErrorf(format string, args ...any) error {
	return classifiedError{kind: errUnsupportedReleasedJourney, message: fmt.Sprintf(format, args...)}
}

// LiveProvider selects the provider build that [RunLive] runs. The zero value
// selects the provider built from this checkout, which runs in the test
// process and takes its client configuration from [LiveTarget].
type LiveProvider struct {
	// ReleaseVersion, when set, selects the released provider of this exact
	// version, such as "1.84.0". Terraform runs it as a separate process,
	// configured through its environment with the target's host and token.
	ReleaseVersion string
	// MirrorDirectory is a Terraform filesystem mirror directory that holds
	// ReleaseVersion of registry.terraform.io/databricks/databricks. It is
	// required with ReleaseVersion. Terraform installs the provider from this
	// directory only, so init never downloads a provider.
	MirrorDirectory string
}

func (p LiveProvider) released() bool { return p.ReleaseVersion != "" }

// String names the selection in the run's log.
func (p LiveProvider) String() string {
	if !p.released() {
		return "checkout"
	}
	return "release " + p.ReleaseVersion
}

// Version returns the version of the provider build that the selection runs:
// ReleaseVersion, or the version that the provider built from this checkout
// reports in its metadata.
func (p LiveProvider) Version() string {
	if p.released() {
		return p.ReleaseVersion
	}
	var metadata provider.MetadataResponse
	pluginfw.GetDatabricksProviderPluginFramework().Metadata(context.Background(), provider.MetadataRequest{}, &metadata)
	return metadata.Version
}

func (p LiveProvider) validate() error {
	if !p.released() {
		if p.MirrorDirectory != "" {
			return liveProviderErrorf("LiveProvider.MirrorDirectory requires ReleaseVersion")
		}
		return nil
	}
	if !exactProviderVersion.MatchString(p.ReleaseVersion) {
		return liveProviderErrorf("LiveProvider.ReleaseVersion must be an exact version such as 1.2.3, got %q", p.ReleaseVersion)
	}
	if p.MirrorDirectory == "" {
		return liveProviderErrorf("LiveProvider.MirrorDirectory is required with ReleaseVersion")
	}
	info, err := os.Stat(p.MirrorDirectory)
	if err != nil {
		return classifiedError{kind: errInvalidLiveProvider, message: "LiveProvider.MirrorDirectory: " + err.Error(), cause: err}
	}
	if !info.IsDir() {
		return liveProviderErrorf("LiveProvider.MirrorDirectory %s is not a directory", p.MirrorDirectory)
	}
	return nil
}

// validateReleasedFeatures rejects, before any input file is read, what the
// testing framework can't combine with an external provider: input files and
// seeded state need a configuration directory, and implementation selection
// needs the in-process provider.
func (d *testDefinition) validateReleasedFeatures() error {
	var unsupported []string
	for i, s := range d.Steps {
		if len(s.Files) != 0 {
			unsupported = append(unsupported, stepLabel(i, s.Name)+" files")
		}
		if len(s.ProviderImplementations) != 0 {
			unsupported = append(unsupported, stepLabel(i, s.Name)+" provider_implementations")
		}
	}
	if len(unsupported) != 0 {
		return releasedJourneyErrorf("a released provider does not support %s; run them with the checkout provider", strings.Join(unsupported, ", "))
	}
	return nil
}

// validateReleasedConfigs checks each step's final HCL, so it runs after a
// config_file is read into Config. The destroy step runs one of these configs
// or an empty provider block. A step's own required_providers must name the
// selected build, because the framework adds its requirement only to steps
// without one, and a provider block must not choose another endpoint or
// credential.
func (d *testDefinition) validateReleasedConfigs(version string) error {
	for i, s := range d.Steps {
		if err := checkReleasedProviderConfig(s.Config, version); err != nil {
			return fmt.Errorf("%s: %w", stepLabel(i, s.Name), err)
		}
	}
	return nil
}

// frameworkTerraformBlock is the text search by which the testing framework
// decides whether a step has its own terraform block.
var frameworkTerraformBlock = regexp.MustCompile(`terraform\s*{`)

// checkReleasedProviderConfig leaves configuration that doesn't parse to
// Terraform, which reports it in the step that runs it, where expect_error can
// match it. JSON configuration, which the testing framework also accepts, would
// skip these checks, so it is rejected.
func checkReleasedProviderConfig(source, version string) error {
	if json.Valid([]byte(source)) {
		return releasedJourneyErrorf("a released provider does not support JSON configuration; write the step in HCL")
	}
	file, diagnostics := hclsyntax.ParseConfig([]byte(source), "config.tf", hcl.InitialPos)
	if diagnostics.HasErrors() || file == nil {
		return nil
	}
	body, ok := file.Body.(*hclsyntax.Body)
	if !ok {
		return nil
	}
	hasTerraformBlock, declared := false, false
	for _, block := range body.Blocks {
		if err := checkReleasedProviderBlockType(block); err != nil {
			return err
		}
		switch {
		case block.Type == "provider" && len(block.Labels) == 1 && block.Labels[0] == "databricks":
			if err := checkReleasedProviderBlock(block.Body); err != nil {
				return err
			}
		case block.Type == "terraform":
			hasTerraformBlock = true
			found, err := checkRequiredProviders(block.Body, version)
			if err != nil {
				return err
			}
			declared = declared || found
		}
	}
	if hasTerraformBlock && !declared {
		return releasedJourneyErrorf("a terraform block must declare databricks in required_providers with source %q and version %q", releasedProviderSource, version)
	}
	if hasTerraformBlock && !frameworkTerraformBlock.MatchString(source) {
		return releasedJourneyErrorf(`write the terraform block's header as "terraform {", which the testing framework looks for`)
	}
	return nil
}

// checkReleasedProviderBlockType rejects blocks that would reach the target's
// token without the runner checking them: a module's own provider blocks,
// provisioners, whose commands inherit the provider's environment, and any
// other provider.
func checkReleasedProviderBlockType(block *hclsyntax.Block) error {
	for _, inner := range block.Body.Blocks {
		if inner.Type == "provisioner" {
			return releasedJourneyErrorf("a released provider does not support provisioners, whose commands would inherit the target's token")
		}
	}
	switch block.Type {
	case "module":
		return releasedJourneyErrorf("a released provider does not support module blocks; run them with the checkout provider")
	case "provider":
		if len(block.Labels) == 1 && block.Labels[0] != "databricks" {
			return releasedJourneyErrorf("provider %q: %s", block.Labels[0], onlyDatabricksProvider)
		}
	case "resource", "data", "ephemeral":
		return checkReleasedProviderObject(block)
	case "check":
		for _, inner := range block.Body.Blocks {
			if err := checkReleasedProviderBlockType(inner); err != nil {
				return err
			}
		}
	}
	return nil
}

// checkReleasedProviderObject rejects a resource or data source of another
// provider, whether its type names that provider or its provider argument
// does.
func checkReleasedProviderObject(block *hclsyntax.Block) error {
	if len(block.Labels) == 0 {
		return nil
	}
	name := block.Labels[0]
	if !strings.HasPrefix(name, "databricks_") && !slices.Contains(releasedTerraformTypes, block.Type+" "+name) {
		return releasedJourneyErrorf("%s %q: %s", block.Type, name, onlyDatabricksProvider)
	}
	attribute := block.Body.Attributes["provider"]
	if attribute == nil {
		return nil
	}
	if traversal, diagnostics := hcl.AbsTraversalForExpr(attribute.Expr); diagnostics.HasErrors() || traversal.RootName() != "databricks" {
		return releasedJourneyErrorf("%s %q: its provider argument must name databricks, since %s", block.Type, name, onlyDatabricksProvider)
	}
	return nil
}

func checkReleasedProviderBlock(body *hclsyntax.Body) error {
	var names []string
	for name := range body.Attributes {
		if !slices.Contains(releasedProviderSettings, name) {
			names = append(names, name)
		}
	}
	for _, block := range body.Blocks {
		names = append(names, block.Type)
	}
	if len(names) == 0 {
		return nil
	}
	slices.Sort(names)
	return releasedJourneyErrorf("a released provider takes its host and credentials from LiveTarget, so its provider block must not set %s", strings.Join(names, ", "))
}

// checkRequiredProviders also rejects every other provider, including another
// local name for the released provider, whose provider blocks the runner
// would not check.
func checkRequiredProviders(terraform *hclsyntax.Body, version string) (bool, error) {
	found := false
	for _, block := range terraform.Blocks {
		if block.Type != "required_providers" {
			continue
		}
		for name, attribute := range block.Body.Attributes {
			if name != "databricks" {
				return true, releasedJourneyErrorf("required_providers.%s: %s", name, onlyDatabricksProvider)
			}
			found = true
			if err := checkProviderRequirement(attribute.Expr, version); err != nil {
				return true, err
			}
		}
	}
	return found, nil
}

func isReleasedProviderSource(source string) bool {
	return strings.EqualFold(source, releasedProviderSource) || strings.EqualFold(source, "registry.terraform.io/"+releasedProviderSource)
}

// requirementItem reads one item of a required_providers entry. Other items,
// such as configuration_aliases, refer to providers and have no value here.
func requirementItem(expression hclsyntax.Expression, key string) string {
	object, ok := expression.(*hclsyntax.ObjectConsExpr)
	if !ok {
		return ""
	}
	for _, item := range object.Items {
		if literalString(item.KeyExpr) == key {
			return literalString(item.ValueExpr)
		}
	}
	return ""
}

func checkProviderRequirement(expression hclsyntax.Expression, version string) error {
	source, constraint := requirementItem(expression, "source"), requirementItem(expression, "version")
	if isReleasedProviderSource(source) && strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(constraint), "=")) == version {
		return nil
	}
	return releasedJourneyErrorf("required_providers.databricks must have source %q and version %q to run the released provider, got source %q and version %q", releasedProviderSource, version, source, constraint)
}

func literalString(expression hclsyntax.Expression) string {
	value, diagnostics := expression.Value(nil)
	if diagnostics.HasErrors() || value.IsNull() || !value.IsKnown() || value.Type() != cty.String {
		return ""
	}
	return value.AsString()
}

// useReleasedProvider removes every in-process factory, including the
// step-level ones that implementation selection and staged files install, so
// that Terraform can only run the released build, and pins its version in
// every step.
func useReleasedProvider(tc *resource.TestCase, version string) {
	tc.ProtoV6ProviderFactories = nil
	for i := range tc.Steps {
		tc.Steps[i].ProtoV6ProviderFactories = nil
		tc.Steps[i].Config = pinReleasedProvider(tc.Steps[i].Config, version)
	}
	tc.ExternalProviders = map[string]resource.ExternalProvider{
		"databricks": {Source: releasedProviderSource, VersionConstraint: version},
	}
}

// pinReleasedProvider adds the pinned requirement to a step without a
// terraform block. The testing framework would add one only when a text search
// finds no "terraform {", which a comment can match, and import steps already
// carry the unpinned block that checkpointConfig adds. A step with its own
// block was checked to pin the version, and one that doesn't parse is left
// for Terraform to report.
func pinReleasedProvider(source, version string) string {
	if rest, ok := strings.CutPrefix(source, providerRequirements("")); ok {
		return providerRequirements(version) + rest
	}
	file, diagnostics := hclsyntax.ParseConfig([]byte(source), "config.tf", hcl.InitialPos)
	if diagnostics.HasErrors() || file == nil {
		return source
	}
	body, ok := file.Body.(*hclsyntax.Body)
	if !ok || slices.ContainsFunc(body.Blocks, func(b *hclsyntax.Block) bool { return b.Type == "terraform" }) {
		return source
	}
	return providerRequirements(version) + source
}

// configureReleasedProvider gives Terraform and the provider process that it
// starts only the run's own settings. Ambient settings could select another
// credential, another installation source or data directory, or a read-only
// lock file. Terraform writes the lock file in each run's working directory,
// with the hash of the mirrored package. The returned function restores the
// environment, so the target's token doesn't outlive the run.
func configureReleasedProvider(t *testing.T, target LiveTarget) func() {
	t.Helper()
	mirror, err := filepath.Abs(target.Provider.MirrorDirectory)
	if err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	cliConfig, profiles := filepath.Join(home, "terraform.tfrc"), filepath.Join(home, "databrickscfg")
	if err := os.WriteFile(cliConfig, releasedProviderCLIConfig(mirror), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(profiles, nil, 0600); err != nil {
		t.Fatal(err)
	}
	cleared := ambientReleaseEnvironment(os.Environ(), sdkEnvironmentVariables())
	return isolateEnvironment(t, cleared, releasedProviderEnvironment(target, home, cliConfig, profiles))
}

// implementationSelectionVariables choose between the SDKv2 and Plugin
// Framework implementations in both provider builds. The runner clears them
// for either selection, so that a developer's shell doesn't change what a run
// exercises, and each build uses its default implementations. A checkout
// journey selects them with provider_implementations instead.
var implementationSelectionVariables = []string{
	"DATABRICKS_TF_ENABLED_PF_DATA_SOURCES",
	"DATABRICKS_TF_ENABLED_PF_RESOURCES",
	"USE_SDK_V2_DATA_SOURCES",
	"USE_SDK_V2_RESOURCES",
}

// isolateEnvironment unsets the cleared variables and applies the settings,
// and returns a function that restores them all.
func isolateEnvironment(t *testing.T, cleared []string, settings map[string]string) func() {
	t.Helper()
	restore := saveEnvironment(append(slices.Collect(maps.Keys(settings)), cleared...))
	for _, name := range cleared {
		// t.Setenv also fails a parallel test, whose environment this would race.
		t.Setenv(name, "")
		if err := os.Unsetenv(name); err != nil {
			t.Fatal(err)
		}
	}
	for name, value := range settings {
		t.Setenv(name, value)
	}
	return restore
}

// saveEnvironment returns a function that sets each named variable back to
// its current value, or unsets it.
func saveEnvironment(names []string) func() {
	saved := map[string]*string{}
	for _, name := range names {
		if value, set := os.LookupEnv(name); set {
			saved[name] = &value
		} else {
			saved[name] = nil
		}
	}
	return func() {
		for name, value := range saved {
			if value == nil {
				_ = os.Unsetenv(name)
			} else {
				_ = os.Setenv(name, *value)
			}
		}
	}
}

// sdkEnvironmentVariables lists every variable the SDK's client configuration
// reads, including those outside the DATABRICKS_ prefix, such as ARM_USE_MSI,
// and the Azure DevOps job token, which its OIDC token source reads directly.
func sdkEnvironmentVariables() []string {
	names := []string{"SYSTEM_ACCESSTOKEN"}
	for _, attribute := range config.ConfigAttributes {
		names = append(names, attribute.EnvVars...)
	}
	return names
}

// releasedProviderCLIConfig lists the mirror as the only installation method,
// which leaves out direct installation from the registry.
func releasedProviderCLIConfig(mirror string) []byte {
	file := hclwrite.NewEmptyFile()
	installation := file.Body().AppendNewBlock("provider_installation", nil)
	installation.Body().AppendNewBlock("filesystem_mirror", nil).Body().SetAttributeValue("path", cty.StringVal(mirror))
	return hclwrite.Format(file.Bytes())
}

// releasedProviderEnvironment is the only configuration the provider process
// reads besides the journey's HCL. An empty profile file and a fresh home keep
// a developer's profiles and CLI settings out. The testing framework links
// each directory of the test's working directory into Terraform's, so a fresh
// data directory keeps a .terraform there, with its selected workspace, out.
func releasedProviderEnvironment(target LiveTarget, home, cliConfig, profiles string) map[string]string {
	return map[string]string{
		"HOME":                   home,
		"TF_CLI_CONFIG_FILE":     cliConfig,
		"TF_DATA_DIR":            filepath.Join(home, "terraform-data"),
		"DATABRICKS_HOST":        target.Host,
		"DATABRICKS_TOKEN":       target.token(),
		"DATABRICKS_AUTH_TYPE":   "pat",
		"DATABRICKS_CONFIG_FILE": profiles,
	}
}

// ambientReleaseEnvironment names the variables to clear: every DATABRICKS_
// variable and each other variable the SDK reads, the TF_CLI_ARGS variables,
// which could add -lockfile=readonly to init, and the plugin cache settings.
// Names compare without case, as environment lookups do on Windows.
func ambientReleaseEnvironment(environ, sdkVariables []string) []string {
	var names []string
	for _, entry := range environ {
		name, _, _ := strings.Cut(entry, "=")
		upper := strings.ToUpper(name)
		if strings.HasPrefix(upper, "DATABRICKS_") || strings.HasPrefix(upper, "TF_CLI_ARGS") || strings.HasPrefix(upper, "TF_PLUGIN_CACHE_") ||
			slices.ContainsFunc(sdkVariables, func(v string) bool { return strings.EqualFold(v, name) }) {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names
}

// logLiveRun names the Terraform CLI and the provider build at the start of
// the run, so a failure can be matched to both.
func logLiveRun(t *testing.T, provider LiveProvider) {
	t.Helper()
	output, err := exec.CommandContext(t.Context(), os.Getenv("TF_ACC_TERRAFORM_PATH"), "version", "-json").Output()
	if err != nil {
		t.Fatalf("read the Terraform CLI version: %v", err)
	}
	var version struct {
		TerraformVersion string `json:"terraform_version"`
	}
	if err := json.Unmarshal(output, &version); err != nil {
		t.Fatalf("read the Terraform CLI version: %v", err)
	}
	t.Logf("Terraform CLI %s, provider %s", version.TerraformVersion, provider)
}
