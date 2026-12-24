package terraformtest

import (
	"encoding/json"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/databricks/terraform-provider-databricks/qa/httpfixture"
)

const minimalDefinition = `version: 1
steps:
  - name: create
    config: |
      resource "databricks_group" "this" {
        display_name = "test"
      }
    calls: []
    state:
      resources:
        databricks_group.this:
          attributes:
            - path: [id]
              equals: group-id
destroy:
  calls: []
`

func TestDecodeDefinition(t *testing.T) {
	d, err := decodeDefinition(strings.NewReader(minimalDefinition))
	require.NoError(t, err)
	require.Equal(t, "create", d.Steps[0].Name)
	require.Equal(t, `resource "databricks_group" "this" {
  display_name = "test"
}
`, d.Steps[0].Config)
	attributes := d.Steps[0].State.Resources["databricks_group.this"].Attributes
	require.Len(t, attributes, 1)
	require.Equal(t, []any{"id"}, attributes[0].Path)
	require.Equal(t, "group-id", attributes[0].Equals.Value)
	require.Empty(t, d.Destroy.Calls)
}

func definitionWithAttributes(attributes string) string {
	return strings.Replace(minimalDefinition, "          attributes:\n            - path: [id]\n              equals: group-id\n",
		"          attributes: "+attributes+"\n", 1)
}

func TestDecodeNestedPrimitiveStateChecks(t *testing.T) {
	d, err := decodeDefinition(strings.NewReader(definitionWithAttributes(`[
            {path: [settings, enabled], equals: true},
            {path: [items, 0, name], equals: one},
            {path: [optional], equals: null},
            {path: [number], equals: 42},
            {path: [labels, "0"], equals: zero}
          ]`)))
	require.NoError(t, err)
	attributes := d.Steps[0].State.Resources["databricks_group.this"].Attributes
	require.Equal(t, []any{"items", 0, "name"}, attributes[1].Path)
	require.Equal(t, []any{"labels", "0"}, attributes[4].Path)
	check, err := attributes[2].valueCheck()
	require.NoError(t, err)
	require.NoError(t, check.CheckValue(nil))
	require.Error(t, check.CheckValue("set"))
	require.NoError(t, (stateAssertion{expected: *d.Steps[0].State}).check(groupState()))
}

func TestRejectInvalidStateAttributeChecks(t *testing.T) {
	for _, tc := range []struct {
		name, attributes, message string
	}{
		{"missing path", "[{equals: true}]", "path must start with an attribute name"},
		{"empty path", "[{path: [], equals: true}]", "path must start with an attribute name"},
		{"empty root key", "[{path: [''], equals: true}]", "path must start with an attribute name"},
		{"root index", "[{path: [0], equals: true}]", "path must start with an attribute name"},
		{"negative index", "[{path: [items, -1], equals: true}]", "path indices must be nonnegative"},
		{"fractional index", "[{path: [items, 0.5], equals: true}]", "path segments must be string keys"},
		{"boolean index", "[{path: [items, true], equals: true}]", "path segments must be string keys"},
		{"null index", "[{path: [items, null], equals: true}]", "path segments must be string keys"},
		{"overflow index", "[{path: [items, 18446744073709551615], equals: true}]", "path segments must be string keys"},
		{"object segment", "[{path: [items, {}], equals: true}]", "path segments must be string keys"},
		{"missing equals", "[{path: [id]}]", "equals is required"},
		{"object expectation", "[{path: [settings], equals: {enabled: true}}]", "collection assertions are not supported"},
		{"list expectation", "[{path: [members], equals: [one, two]}]", "collection assertions are not supported"},
		{"infinity", "[{path: [number], equals: .inf}]", "equals must be a JSON primitive or null"},
		{"NaN", "[{path: [number], equals: .nan}]", "equals must be a JSON primitive or null"},
		{"timestamp", "[{path: [id], equals: 2026-10-12}]", "equals must be a JSON primitive or null"},
		{"misspelled equals", "[{path: [id], equal: group-id}]", "field equal not found"},
		{"misspelled path", "[{paths: [id], equals: group-id}]", "field paths not found"},
		{"old attribute map", "{id: group-id}", "cannot unmarshal"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := decodeDefinition(strings.NewReader(definitionWithAttributes(tc.attributes)))
			require.ErrorContains(t, err, tc.message)
		})
	}
}

func TestStateChecksValidateLaterStepsBeforeTerraform(t *testing.T) {
	input := strings.Replace(minimalDefinition, "destroy:\n", `  - name: update
    config: |
      provider "databricks" {}
    state:
      resources:
        databricks_group.this:
          attributes:
            - path: [members, -1]
              equals: one
destroy:
`, 1)
	_, err := decodeDefinition(strings.NewReader(input))
	require.ErrorContains(t, err, "step 2 (update): databricks_group.this: attribute check 1: path indices must be nonnegative")
}

func TestDecodeStateNumbersPreservesPrecisionAndTypes(t *testing.T) {
	for _, tc := range []struct {
		name, expected, actual string
	}{
		{"large integer", "9007199254740993", "9007199254740993"},
		{"uint64", "18446744073709551615", "18446744073709551615"},
		{"fraction", "1.2", "1.2"},
		{"exponent", "1e20", "100000000000000000000"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d, err := decodeDefinition(strings.NewReader(definitionWithAttributes("[{path: [number], equals: " + tc.expected + "}]")))
			require.NoError(t, err)
			state := groupState()
			state.Values.RootModule.Resources[0].AttributeValues["number"] = json.Number(tc.actual)
			require.NoError(t, (stateAssertion{expected: *d.Steps[0].State}).check(state))
			state.Values.RootModule.Resources[0].AttributeValues["number"] = tc.actual
			require.ErrorContains(t, (stateAssertion{expected: *d.Steps[0].State}).check(state), "expected json.Number value")
		})
	}
}

func TestRejectInvalidDefinition(t *testing.T) {
	for _, tc := range []struct {
		name, yaml, message string
	}{
		{"version", strings.Replace(minimalDefinition, "version: 1", "version: 2", 1), "unsupported version 2"},
		{"unknown root field", minimalDefinition + "unknown_field: true\n", "field unknown_field not found"},
		{"no steps", "version: 1\nsteps: []", "at least one step"},
		{"unnamed step", strings.Replace(minimalDefinition, "name: create", "name: ''", 1), "name and config"},
		{"no HCL", "version: 1\nsteps: [{name: create}]", "name and config"},
		{"old HCL field", strings.Replace(minimalDefinition, "config:", "terraform:", 1), "field terraform not found"},
		{"multiple documents", minimalDefinition + "---\nversion: 1\n", "single YAML document"},
		{"empty resource address", strings.Replace(minimalDefinition, "databricks_group.this:", "'':", 1), "state resource address must not be empty"},
		{"destroy state override", minimalDefinition + "  state: {resources: {}}\n", "field state not found"},
		{"nonempty destroy override", minimalDefinition + "  state: {resources: {databricks_group.this: {}}}\n", "field state not found"},
		{"invalid second step", `version: 1
steps:
  - name: create
    config: |
      provider "databricks" {}
  - name: update
    config: |
      provider "databricks" {}
    calls:
      - request: {method: GET, path: /groups}
        response: {status: 0}
`, "step 2 (update): call 1: invalid response status"},
		{"invalid destroy", minimalDefinition + "  extra: true\n", "field extra not found"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := decodeDefinition(strings.NewReader(tc.yaml))
			require.ErrorContains(t, err, tc.message)
		})
	}
}

const minimalConfig = `    config: |
      resource "databricks_group" "this" {
        display_name = "test"
      }
`

const groupHCL = `resource "databricks_group" "this" {
  display_name = "from file"
}
`

func TestLoadConfigFile(t *testing.T) {
	for _, tc := range []struct {
		name, definition string
		files            map[string]string
		want             *testDefinition
		wantErr          string
		wantErrIs        error
	}{
		{name: "relative to the YAML", definition: withConfig("    config_file: configs/main.tf\n"),
			files: map[string]string{"journey/configs/main.tf": groupHCL},
			want: oneStepDefinition(step{Name: "create", Config: groupHCL, ConfigFile: "configs/main.tf",
				Calls: []httpfixture.Call{}, fileContents: map[string][]byte{}})},
		{name: "first import step", definition: withConfig("    config_file: configs/main.tf\n    import: {resource: databricks_group.this, persist: true, id: group-id}\n"),
			files: map[string]string{"journey/configs/main.tf": groupHCL},
			want: oneStepDefinition(step{Name: "create", Config: groupHCL, ConfigFile: "configs/main.tf",
				Import: &importStep{Resource: "databricks_group.this", Persist: new(true), ID: "group-id"},
				Calls:  []httpfixture.Call{}, fileContents: map[string][]byte{}})},
		{name: "both config and config_file", definition: withConfig(minimalConfig + "    config_file: configs/main.tf\n"),
			files: map[string]string{"journey/configs/main.tf": groupHCL}, wantErr: "step 1 (create): config and config_file are mutually exclusive"},
		{name: "absolute path", definition: withConfig("    config_file: /configs/main.tf\n"),
			wantErr: `step 1 (create): config_file "/configs/main.tf" must be a relative path inside the YAML file's directory`},
		{name: "parent directory", definition: withConfig("    config_file: ../main.tf\n"),
			files: map[string]string{"main.tf": groupHCL}, wantErr: `step 1 (create): config_file "../main.tf" must be a relative path inside the YAML file's directory`},
		{name: "escapes after cleaning", definition: withConfig("    config_file: configs/../../main.tf\n"),
			files: map[string]string{"main.tf": groupHCL}, wantErr: `step 1 (create): config_file "configs/../../main.tf" must be a relative path inside the YAML file's directory`},
		{name: "blank path", definition: withConfig("    config_file: ' '\n"),
			wantErr: `step 1 (create): config_file " " must be a relative path inside the YAML file's directory`},
		{name: "missing file", definition: withConfig("    config_file: configs/missing.tf\n"),
			wantErr: "step 1 (create): config_file: open ", wantErrIs: fs.ErrNotExist},
		{name: "empty file", definition: withConfig("    config_file: configs/main.tf\n"),
			files: map[string]string{"journey/configs/main.tf": "\n"}, wantErr: "step 1 (create): config_file configs/main.tf must not be empty"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			directory := t.TempDir()
			for name, content := range tc.files {
				writeDiscoveryFile(t, directory, name, content)
			}
			writeDiscoveryFile(t, directory, "journey/test.yaml", tc.definition)
			d, err := loadDefinition(filepath.Join(directory, "journey/test.yaml"))
			if tc.wantErr != "" {
				require.ErrorContains(t, err, tc.wantErr)
				if tc.wantErrIs != nil {
					require.ErrorIs(t, err, tc.wantErrIs)
				}
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.want, d)
		})
	}
}

// withConfig builds a one-step definition from the given step fields. It has
// no state checks, whose YAML nodes record line numbers, so a loaded definition
// can be compared whole.
func withConfig(fields string) string {
	return "version: 1\nsteps:\n  - name: create\n" + fields + "    calls: []\ndestroy:\n  calls: []\n"
}

func oneStepDefinition(s step) *testDefinition {
	return &testDefinition{Version: 1, Steps: []step{s}, Destroy: destroy{Calls: []httpfixture.Call{}}}
}

func TestDecodeOptionalStateChecks(t *testing.T) {
	for _, tc := range []struct {
		name, expectation string
	}{
		{"omitted", ""},
		{"empty state", "    state: {}\n"},
		{"empty resources", "    state: {resources: {}}\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d, err := decodeDefinition(strings.NewReader(`version: 1
steps:
  - name: read
    config: |
      provider "databricks" {}
` + tc.expectation))
			require.NoError(t, err)
			if tc.expectation == "" {
				require.Nil(t, d.Steps[0].State)
			} else {
				require.NotNil(t, d.Steps[0].State)
				require.Empty(t, d.Steps[0].State.Resources)
			}
		})
	}
}

func TestDecodeHTTPFixtureAndMetadata(t *testing.T) {
	d, err := decodeDefinition(strings.NewReader(`version: 1
host_metadata: {workspace_id: "12345"}
steps:
  - name: read
    config: |
      provider "databricks" {}
    calls:
      - request:
          method: GET
          path: /groups
          query: {attributes: [displayName]}
          body: null
        response:
          status: 200
          body:
            json: {id: group-id}
`))
	require.NoError(t, err)
	require.Equal(t, []string{"displayName"}, d.Steps[0].Calls[0].Request.Query["attributes"])
	require.Nil(t, d.Steps[0].Calls[0].Request.Body)
	require.Equal(t, map[string]any{"id": "group-id"}, d.Steps[0].Calls[0].Response.Body.JSON)
	metadata := d.metadataCalls()
	require.Len(t, metadata, 1)
	require.Equal(t, "/.well-known/databricks-config", metadata[0].Request.Path)
	require.Equal(t, map[string]any{"workspace_id": "12345"}, metadata[0].Response.Body.JSON)
}

func TestOptionalStateAndMalformedFixtureFields(t *testing.T) {
	d, err := decodeDefinition(strings.NewReader(`version: 1
steps:
  - name: read
    config: |
      provider "databricks" {}
`))
	require.NoError(t, err)
	require.Nil(t, d.Steps[0].State)
	_, err = decodeDefinition(strings.NewReader(`version: 1
steps:
  - name: read
    config: |
      provider "databricks" {}
    calls:
      - request: {method: GET, path: /groups, typo: true}
        response: {status: 200}
`))
	require.ErrorContains(t, err, "field typo not found")
}
