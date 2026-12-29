// Package terraformtest runs Terraform lifecycles from YAML fixtures, either
// hermetically against recorded HTTP calls or against a live API endpoint.
package terraformtest

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/databricks/terraform-provider-databricks/qa/httpfixture"
)

type testDefinition struct {
	Version          int             `yaml:"version"`
	HostMetadata     map[string]any  `yaml:"host_metadata,omitempty"`
	InitialState     *initialState   `yaml:"initial_state,omitempty"`
	Recording        *recordingSetup `yaml:"recording,omitempty"`
	EnforceCallOrder bool            `yaml:"enforce_call_order,omitempty"`
	Steps            []step          `yaml:"steps"`
	Destroy          destroy         `yaml:"destroy"`
	checkpoint       []byte
}

// Setup is recorder-only. Replay never creates background resources or regenerates
// checkpoints; both templates are interpreted only by initial-state recording.
type recordingSetup struct {
	EnvironmentTemplate  string `yaml:"environment_template,omitempty"`
	InitialStateTemplate string `yaml:"initial_state_template,omitempty"`
}

type initialState struct {
	Checkpoint string `yaml:"checkpoint"`
}

type step struct {
	Name                    string                  `yaml:"name"`
	Config                  string                  `yaml:"config"`
	ProviderImplementations providerImplementations `yaml:"provider_implementations,omitempty"`
	// ConfigFile names HCL relative to the YAML. Loading reads it into Config,
	// so the rest of the runner sees an ordinary inline configuration.
	ConfigFile string `yaml:"config_file,omitempty"`
	// Files maps Terraform working-directory filenames to sources relative to
	// the YAML. HashiCorp runs Terraform in an isolated temporary directory,
	// where files beside the YAML are not automatically available.
	Files        map[string]string  `yaml:"files,omitempty"`
	Calls        []httpfixture.Call `yaml:"calls"`
	State        *expectedState     `yaml:"state,omitempty"`
	ExpectError  *string            `yaml:"expect_error,omitempty"`
	Plan         *expectedPlan      `yaml:"plan,omitempty"`
	PlanOnly     bool               `yaml:"plan_only,omitempty"`
	Import       *importStep        `yaml:"import,omitempty"`
	fileContents map[string][]byte
}

type destroy struct {
	Calls []httpfixture.Call `yaml:"calls"`
	// Refresh false skips the refresh before the delete, as -refresh=false does.
	Refresh *bool `yaml:"refresh,omitempty"`
	// ExpectError pins a destroy that fails. State then lists every resource left, which
	// the runner removes from state without calling the API.
	ExpectError *string        `yaml:"expect_error,omitempty"`
	State       *expectedState `yaml:"state,omitempty"`
}

// removableAddress matches the root-module managed resources that a removed block names.
var removableAddress = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]*\.[A-Za-z_][A-Za-z0-9_-]*$`)

func (d destroy) validate() error {
	if d.ExpectError == nil {
		if d.State != nil {
			return fmt.Errorf("destroy: state requires expect_error; a successful destroy always leaves empty state")
		}
		return nil
	}
	if err := validateErrorPattern(*d.ExpectError); err != nil {
		return fmt.Errorf("destroy: %w", err)
	}
	if d.State == nil || len(d.State.Resources) == 0 {
		return fmt.Errorf("destroy: expect_error requires state listing every resource the failed destroy leaves")
	}
	if err := validateState(d.State); err != nil {
		return fmt.Errorf("destroy: %w", err)
	}
	for address := range d.State.Resources {
		if !removableAddress.MatchString(address) {
			return fmt.Errorf("destroy: state resource %s must be a root-module managed resource without an index", address)
		}
	}
	return nil
}

type expectedState struct {
	Resources map[string]expectedResource `yaml:"resources,omitempty"`
}

type expectedResource struct {
	Attributes []expectedAttribute `yaml:"attributes"`
}

type expectedAttribute struct {
	Path []any `yaml:"path"`
	// A node distinguishes explicit null from an accidentally omitted expectation.
	Equals yaml.Node `yaml:"equals,omitempty"`
}

func loadDefinition(path string) (*testDefinition, error) {
	definition, err := decodeFile(path)
	if err != nil {
		return nil, err
	}
	if err := definition.loadFiles(filepath.Dir(path)); err != nil {
		return nil, err
	}
	if definition.InitialState == nil {
		return definition, nil
	}
	path = filepath.Join(filepath.Dir(path), definition.InitialState.Checkpoint)
	definition.checkpoint, err = os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("initial_state checkpoint %s: %w", path, err)
	}
	if len(strings.TrimSpace(string(definition.checkpoint))) == 0 {
		return nil, fmt.Errorf("initial_state checkpoint %s must not be empty", path)
	}
	return definition, nil
}

// loadLiveDefinition rejects fixture-server features before reading any
// checkpoint or input file, so a journey cannot pass against a live endpoint
// while ignoring the calls or seeded state it was written for. It also rejects
// what the selected provider build can't run.
func loadLiveDefinition(path string, provider LiveProvider) (*testDefinition, error) {
	definition, err := decodeFile(path)
	if err != nil {
		return nil, err
	}
	if err := definition.validateLive(); err != nil {
		return nil, err
	}
	if provider.released() {
		if err := definition.validateReleasedFeatures(); err != nil {
			return nil, err
		}
	}
	if err := definition.loadFiles(filepath.Dir(path)); err != nil {
		return nil, err
	}
	if provider.released() {
		if err := definition.validateReleasedConfigs(provider.ReleaseVersion); err != nil {
			return nil, err
		}
	}
	return definition, nil
}

func decodeFile(path string) (*testDefinition, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return decodeDefinition(file)
}

// validateLive names every unsupported feature at once, so a replay journey
// can be converted in one pass. Empty call lists are allowed.
func (d *testDefinition) validateLive() error {
	var unsupported []string
	if d.InitialState != nil {
		unsupported = append(unsupported, "initial_state")
	}
	if d.EnforceCallOrder {
		unsupported = append(unsupported, "enforce_call_order")
	}
	if d.HostMetadata != nil {
		unsupported = append(unsupported, "host_metadata")
	}
	if d.Recording != nil {
		unsupported = append(unsupported, "recording")
	}
	for i, s := range d.Steps {
		if len(s.Calls) != 0 {
			unsupported = append(unsupported, stepLabel(i, s.Name)+" calls")
		}
	}
	if len(d.Destroy.Calls) != 0 {
		unsupported = append(unsupported, "destroy calls")
	}
	if len(unsupported) == 0 {
		return nil
	}
	return fmt.Errorf("live endpoint mode does not support %s, which need the local fixture server", strings.Join(unsupported, ", "))
}

// decodeDefinition rejects misspelled or unsupported fields before Terraform
// runs; accepting them silently could skip the assertions a test intended.
func decodeDefinition(reader io.Reader) (*testDefinition, error) {
	decoder := yaml.NewDecoder(reader)
	decoder.KnownFields(true)
	var definition testDefinition
	if err := decoder.Decode(&definition); err != nil {
		return nil, fmt.Errorf("invalid or unsupported YAML field: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("expected a single YAML document")
	}
	if err := definition.validate(); err != nil {
		return nil, err
	}
	return &definition, nil
}

func (d *testDefinition) validate() error {
	if d.Version != 1 {
		return fmt.Errorf("unsupported version %d; expected 1", d.Version)
	}
	if len(d.Steps) == 0 {
		return fmt.Errorf("at least one step is required")
	}
	if d.InitialState != nil {
		if strings.TrimSpace(d.InitialState.Checkpoint) == "" || filepath.IsAbs(d.InitialState.Checkpoint) {
			return fmt.Errorf("initial_state.checkpoint must be a nonempty path relative to the YAML file")
		}
	}
	hasPriorState := d.InitialState != nil
	for i, s := range d.Steps {
		label := stepLabel(i, s.Name)
		if err := s.validateImport(hasPriorState); err != nil {
			return fmt.Errorf("%s: %w", label, err)
		}
		if err := s.validate(); err != nil {
			return fmt.Errorf("%s: %w", label, err)
		}
		if i == 0 && s.Import != nil && !s.hasConfig() {
			return fmt.Errorf("%s: config is required for the first import step", label)
		}
		if s.ExpectError == nil && !s.PlanOnly && (s.Import == nil || *s.Import.Persist) {
			hasPriorState = true
		}
	}
	if err := d.Destroy.validate(); err != nil {
		return err
	}
	return d.validateCalls()
}

func (s step) validate() error {
	if strings.TrimSpace(s.Name) == "" || (!s.hasConfig() && s.Import == nil) {
		return fmt.Errorf("name and config are required")
	}
	if err := s.validateConfigFile(); err != nil {
		return err
	}
	if err := s.ProviderImplementations.validate(); err != nil {
		return err
	}
	if err := validateFiles(s.Files); err != nil {
		return err
	}
	if err := validateState(s.State); err != nil {
		return err
	}
	if err := s.validateExpectedError(); err != nil {
		return err
	}
	return s.validatePlan()
}

// validateExpectedError prevents broad empty patterns and assertions that the
// testing framework would skip after an expected failure.
func (s step) validateExpectedError() error {
	if s.ExpectError == nil {
		return nil
	}
	if err := validateErrorPattern(*s.ExpectError); err != nil {
		return err
	}
	if s.State != nil {
		return fmt.Errorf("state checks on expected-error steps are not supported; check state in a subsequent successful step")
	}
	return nil
}

func validateErrorPattern(pattern string) error {
	if strings.TrimSpace(pattern) == "" {
		return fmt.Errorf("expect_error must be a nonempty regular expression")
	}
	if _, err := regexp.Compile(pattern); err != nil {
		return fmt.Errorf("invalid expect_error regular expression: %w", err)
	}
	return nil
}

func validateState(state *expectedState) error {
	if state == nil {
		return nil
	}
	for address, resource := range state.Resources {
		if address == "" {
			return fmt.Errorf("state resource address must not be empty")
		}
		for i, attribute := range resource.Attributes {
			if _, err := attribute.attributePath(); err != nil {
				return fmt.Errorf("%s: attribute check %d: %w", address, i+1, err)
			}
			if _, err := attribute.valueCheck(); err != nil {
				return fmt.Errorf("%s: attribute check %d: %w", address, i+1, err)
			}
		}
	}
	return nil
}

// validateCalls checks every fixture set up front, including later steps and
// destroy, so an invalid cleanup fixture cannot interrupt a running lifecycle.
func (d *testDefinition) validateCalls() error {
	metadataHandler := httpfixture.NewHandler()
	if err := metadataHandler.SetReusableFixtures(d.metadataCalls()); err != nil {
		return err
	}
	for i, s := range d.Steps {
		// Independent handlers validate the fixtures without requiring consumption.
		handler := httpfixture.NewHandler()
		if err := handler.StartStep(stepLabel(i, s.Name), s.Calls); err != nil {
			return err
		}
	}
	return httpfixture.NewHandler().StartStep("destroy", d.Destroy.Calls)
}

// metadataCalls keeps host discovery reusable because Terraform configures
// fresh provider clients multiple times within a single step.
func (d *testDefinition) metadataCalls() []httpfixture.Call {
	if d.HostMetadata == nil {
		return nil
	}
	return []httpfixture.Call{{
		Request:  httpfixture.Request{Method: "GET", Path: "/.well-known/databricks-config"},
		Response: httpfixture.Response{Status: 200, Body: &httpfixture.Body{JSON: d.HostMetadata}},
	}}
}

func stepLabel(index int, name string) string {
	return fmt.Sprintf("step %d (%s)", index+1, name)
}
