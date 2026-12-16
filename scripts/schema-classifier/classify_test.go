package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

const testProvider = "registry.terraform.io/databricks/databricks"

// rawType is a tiny helper to build a cty type literal.
func rawType(t string) json.RawMessage { return json.RawMessage(`"` + t + `"`) }

// providerWith wraps a single resource into a full ProviderSchemas for the table-driven tests.
func providerWith(resource string, s Schema) *ProviderSchemas {
	return &ProviderSchemas{
		ProviderSchemas: map[string]ProviderSchema{
			testProvider: {
				ResourceSchemas: map[string]Schema{resource: s},
			},
		},
	}
}

// emptyProvider is a provider with no resources, data sources or configuration attributes.
func emptyProvider() *ProviderSchemas {
	return &ProviderSchemas{ProviderSchemas: map[string]ProviderSchema{testProvider: {}}}
}

// schemaWith returns a single-attribute schema for table-driven tests.
func schemaWith(attr string, a Attribute) Schema {
	return Schema{Block: Block{Attributes: map[string]Attribute{attr: a}}}
}

func schemaWithBlock(blockName string, bt BlockType) Schema {
	return Schema{Block: Block{BlockTypes: map[string]BlockType{blockName: bt}}}
}

func TestClassify_RuleTaxonomy(t *testing.T) {
	tests := []struct {
		name        string
		base        *ProviderSchemas
		head        *ProviderSchemas
		wantKind    string // expected change kind to be present (empty if no changes expected)
		wantSev     Severity
		wantNoOther bool // when true, fail if any OTHER kind is detected
		// want, when set, is the whole expected output of Classify, structured fields included.
		want []Change
	}{
		// Provider-level
		{
			name:     "remove provider is breaking",
			base:     providerWith("r", schemaWith("a", Attribute{Type: rawType("string"), Optional: true})),
			head:     &ProviderSchemas{},
			wantKind: "ProviderRemoved",
			wantSev:  Breaking,
			want: []Change{{
				Path:         testProvider,
				Kind:         "ProviderRemoved",
				Severity:     Breaking,
				Message:      `Provider "registry.terraform.io/databricks/databricks" removed`,
				Provider:     testProvider,
				ArtifactKind: ArtifactProvider,
				Artifact:     testProvider,
				Element:      ElementArtifact,
			}},
		},
		{
			name: "add provider configuration attribute is non-breaking",
			base: emptyProvider(),
			head: &ProviderSchemas{ProviderSchemas: map[string]ProviderSchema{
				testProvider: {Provider: schemaWith("host", Attribute{Type: rawType("string"), Optional: true})},
			}},
			wantKind: "OptionalAttributeAdded",
			wantSev:  NonBreaking,
			want: []Change{{
				Path:          testProvider + ".provider.attributes.host",
				Kind:          "OptionalAttributeAdded",
				Severity:      NonBreaking,
				Message:       `New optional attribute "host" added`,
				Provider:      testProvider,
				ArtifactKind:  ArtifactProvider,
				Artifact:      testProvider,
				Element:       ElementAttribute,
				AttributePath: "host",
			}},
		},
		// Resource-level
		{
			name:     "remove resource is breaking",
			base:     providerWith("databricks_foo", schemaWith("x", Attribute{Type: rawType("string"), Optional: true})),
			head:     providerWith("databricks_bar", schemaWith("x", Attribute{Type: rawType("string"), Optional: true})),
			wantKind: "ResourceRemoved",
			wantSev:  Breaking,
			want: []Change{{
				Path:         testProvider + ".resource.databricks_bar",
				Kind:         "ResourceAdded",
				Severity:     NonBreaking,
				Message:      `Resource "databricks_bar" added`,
				Provider:     testProvider,
				ArtifactKind: ArtifactResource,
				Artifact:     "databricks_bar",
				Element:      ElementArtifact,
			}, {
				Path:         testProvider + ".resource.databricks_foo",
				Kind:         "ResourceRemoved",
				Severity:     Breaking,
				Message:      `Resource "databricks_foo" removed`,
				Provider:     testProvider,
				ArtifactKind: ArtifactResource,
				Artifact:     "databricks_foo",
				Element:      ElementArtifact,
			}},
		},
		{
			name: "add resource is non-breaking",
			base: &ProviderSchemas{ProviderSchemas: map[string]ProviderSchema{
				testProvider: {ResourceSchemas: map[string]Schema{}},
			}},
			head:     providerWith("databricks_foo", schemaWith("x", Attribute{Type: rawType("string"), Optional: true})),
			wantKind: "ResourceAdded",
			wantSev:  NonBreaking,
			want: []Change{{
				Path:         testProvider + ".resource.databricks_foo",
				Kind:         "ResourceAdded",
				Severity:     NonBreaking,
				Message:      `Resource "databricks_foo" added`,
				Provider:     testProvider,
				ArtifactKind: ArtifactResource,
				Artifact:     "databricks_foo",
				Element:      ElementArtifact,
			}},
		},
		{
			name: "add data source is non-breaking",
			base: emptyProvider(),
			head: &ProviderSchemas{ProviderSchemas: map[string]ProviderSchema{
				testProvider: {DataSourceSchemas: map[string]Schema{
					"databricks_widget": schemaWith("x", Attribute{Type: rawType("string"), Computed: true}),
				}},
			}},
			wantKind: "DataSourceAdded",
			wantSev:  NonBreaking,
			want: []Change{{
				Path:         testProvider + ".data_source.databricks_widget",
				Kind:         "DataSourceAdded",
				Severity:     NonBreaking,
				Message:      `DataSource "databricks_widget" added`,
				Provider:     testProvider,
				ArtifactKind: ArtifactDataSource,
				Artifact:     "databricks_widget",
				Element:      ElementArtifact,
			}},
		},
		// Attribute add/remove
		{
			name:     "remove attribute is breaking",
			base:     providerWith("r", schemaWith("a", Attribute{Type: rawType("string"), Optional: true})),
			head:     providerWith("r", Schema{Block: Block{Attributes: map[string]Attribute{}}}),
			wantKind: "AttributeRemoved",
			wantSev:  Breaking,
			want: []Change{{
				Path:          testProvider + ".resource.r.attributes.a",
				Kind:          "AttributeRemoved",
				Severity:      Breaking,
				Message:       `Attribute "a" removed`,
				Provider:      testProvider,
				ArtifactKind:  ArtifactResource,
				Artifact:      "r",
				Element:       ElementAttribute,
				AttributePath: "a",
			}},
		},
		{
			name:     "add required attribute is breaking",
			base:     providerWith("r", Schema{}),
			head:     providerWith("r", schemaWith("a", Attribute{Type: rawType("string"), Required: true})),
			wantKind: "RequiredAttributeAdded",
			wantSev:  Breaking,
		},
		{
			name:     "add optional attribute is non-breaking",
			base:     providerWith("r", Schema{}),
			head:     providerWith("r", schemaWith("a", Attribute{Type: rawType("string"), Optional: true})),
			wantKind: "OptionalAttributeAdded",
			wantSev:  NonBreaking,
			want: []Change{{
				Path:          testProvider + ".resource.r.attributes.a",
				Kind:          "OptionalAttributeAdded",
				Severity:      NonBreaking,
				Message:       `New optional attribute "a" added`,
				Provider:      testProvider,
				ArtifactKind:  ArtifactResource,
				Artifact:      "r",
				Element:       ElementAttribute,
				AttributePath: "a",
			}},
		},
		{
			name: "add optional attribute inside nested block is non-breaking",
			base: providerWith("r", schemaWithBlock("b", BlockType{NestingMode: "list", Block: Block{
				Attributes: map[string]Attribute{"x": {Type: rawType("string"), Optional: true}},
			}})),
			head: providerWith("r", schemaWithBlock("b", BlockType{NestingMode: "list", Block: Block{
				Attributes: map[string]Attribute{
					"x": {Type: rawType("string"), Optional: true},
					"y": {Type: rawType("string"), Optional: true},
				},
			}})),
			wantKind: "OptionalAttributeAdded",
			wantSev:  NonBreaking,
			want: []Change{{
				Path:          testProvider + ".resource.r.block_types.b.attributes.y",
				Kind:          "OptionalAttributeAdded",
				Severity:      NonBreaking,
				Message:       `New optional attribute "y" added`,
				Provider:      testProvider,
				ArtifactKind:  ArtifactResource,
				Artifact:      "r",
				Element:       ElementAttribute,
				AttributePath: "b.y",
			}},
		},
		{
			name:     "add computed-only attribute is non-breaking",
			base:     providerWith("r", Schema{}),
			head:     providerWith("r", schemaWith("a", Attribute{Type: rawType("string"), Computed: true})),
			wantKind: "ComputedAttributeAdded",
			wantSev:  NonBreaking,
		},
		// Required <-> Optional
		{
			name:     "optional to required is breaking",
			base:     providerWith("r", schemaWith("a", Attribute{Type: rawType("string"), Optional: true})),
			head:     providerWith("r", schemaWith("a", Attribute{Type: rawType("string"), Required: true})),
			wantKind: "OptionalToRequired",
			wantSev:  Breaking,
			want: []Change{{
				Path:          testProvider + ".resource.r.attributes.a",
				Kind:          "OptionalToRequired",
				Severity:      Breaking,
				Message:       `Attribute "a" became required (existing configs missing it now error)`,
				Provider:      testProvider,
				ArtifactKind:  ArtifactResource,
				Artifact:      "r",
				Element:       ElementAttribute,
				AttributePath: "a",
			}},
		},
		{
			name:     "required to optional is non-breaking",
			base:     providerWith("r", schemaWith("a", Attribute{Type: rawType("string"), Required: true})),
			head:     providerWith("r", schemaWith("a", Attribute{Type: rawType("string"), Optional: true})),
			wantKind: "RequiredToOptional",
			wantSev:  NonBreaking,
		},
		{
			name:     "computed-only to required is breaking",
			base:     providerWith("r", schemaWith("a", Attribute{Type: rawType("string"), Computed: true})),
			head:     providerWith("r", schemaWith("a", Attribute{Type: rawType("string"), Required: true})),
			wantKind: "ComputedOnlyToRequired",
			wantSev:  Breaking,
		},
		{
			name:     "computed-only to required+computed is breaking",
			base:     providerWith("r", schemaWith("a", Attribute{Type: rawType("string"), Computed: true})),
			head:     providerWith("r", schemaWith("a", Attribute{Type: rawType("string"), Required: true, Computed: true})),
			wantKind: "ComputedOnlyToRequired",
			wantSev:  Breaking,
		},
		// Computed transitions
		{
			name:     "adding computed to settable attr is non-breaking",
			base:     providerWith("r", schemaWith("a", Attribute{Type: rawType("string"), Optional: true})),
			head:     providerWith("r", schemaWith("a", Attribute{Type: rawType("string"), Optional: true, Computed: true})),
			wantKind: "ComputedAdded",
			wantSev:  NonBreaking,
		},
		{
			name:     "removing computed from settable attr is breaking",
			base:     providerWith("r", schemaWith("a", Attribute{Type: rawType("string"), Optional: true, Computed: true})),
			head:     providerWith("r", schemaWith("a", Attribute{Type: rawType("string"), Optional: true})),
			wantKind: "ComputedRemoved",
			wantSev:  Breaking,
		},
		{
			name:     "settable becomes computed-only is breaking",
			base:     providerWith("r", schemaWith("a", Attribute{Type: rawType("string"), Optional: true})),
			head:     providerWith("r", schemaWith("a", Attribute{Type: rawType("string"), Computed: true})),
			wantKind: "BecameComputedOnly",
			wantSev:  Breaking,
		},
		// Sensitive
		{
			name:     "adding sensitive is non-breaking",
			base:     providerWith("r", schemaWith("a", Attribute{Type: rawType("string"), Optional: true})),
			head:     providerWith("r", schemaWith("a", Attribute{Type: rawType("string"), Optional: true, Sensitive: true})),
			wantKind: "SensitiveAdded",
			wantSev:  NonBreaking,
		},
		{
			name:     "removing sensitive is breaking",
			base:     providerWith("r", schemaWith("a", Attribute{Type: rawType("string"), Optional: true, Sensitive: true})),
			head:     providerWith("r", schemaWith("a", Attribute{Type: rawType("string"), Optional: true})),
			wantKind: "SensitiveRemoved",
			wantSev:  Breaking,
		},
		// Type changes
		{
			name:     "type change (string to number) is breaking",
			base:     providerWith("r", schemaWith("a", Attribute{Type: rawType("string"), Optional: true})),
			head:     providerWith("r", schemaWith("a", Attribute{Type: rawType("number"), Optional: true})),
			wantKind: "TypeChanged",
			wantSev:  Breaking,
			want: []Change{{
				Path:          testProvider + ".resource.r.attributes.a",
				Kind:          "TypeChanged",
				Severity:      Breaking,
				Message:       `Attribute "a" type changed (any type delta is breaking)`,
				Provider:      testProvider,
				ArtifactKind:  ArtifactResource,
				Artifact:      "r",
				Element:       ElementAttribute,
				AttributePath: "a",
			}},
		},
		{
			name: "tighten element type (list string to list number) is breaking",
			base: providerWith("r", schemaWith("a", Attribute{
				Type: json.RawMessage(`["list","string"]`), Optional: true,
			})),
			head: providerWith("r", schemaWith("a", Attribute{
				Type: json.RawMessage(`["list","number"]`), Optional: true,
			})),
			wantKind: "TypeChanged",
			wantSev:  Breaking,
		},
		// Nested-type (Plugin Framework structured attribute) transitions
		{
			name: "replacing type with nested_type is one breaking TypeChanged",
			base: providerWith("r", schemaWith("a", Attribute{Type: rawType("string"), Optional: true})),
			head: providerWith("r", schemaWith("a", Attribute{
				Optional: true,
				NestedType: &NestedType{
					NestingMode: "single",
					Attributes:  map[string]Attribute{"x": {Type: rawType("string"), Optional: true}},
				},
			})),
			wantKind: "TypeChanged",
			wantSev:  Breaking,
			want: []Change{{
				Path:          testProvider + ".resource.r.attributes.a",
				Kind:          "TypeChanged",
				Severity:      Breaking,
				Message:       `Attribute "a" nested-type shape changed (nested_type added or removed)`,
				Provider:      testProvider,
				ArtifactKind:  ArtifactResource,
				Artifact:      "r",
				Element:       ElementAttribute,
				AttributePath: "a",
			}},
		},
		{
			name: "adding optional sub-attribute to nested type is non-breaking",
			base: providerWith("r", schemaWith("a", Attribute{
				Optional: true,
				NestedType: &NestedType{
					NestingMode: "single",
					Attributes: map[string]Attribute{
						"x": {Type: rawType("string"), Optional: true},
					},
				},
			})),
			head: providerWith("r", schemaWith("a", Attribute{
				Optional: true,
				NestedType: &NestedType{
					NestingMode: "single",
					Attributes: map[string]Attribute{
						"x": {Type: rawType("string"), Optional: true},
						"y": {Type: rawType("string"), Optional: true},
					},
				},
			})),
			wantKind: "OptionalAttributeAdded",
			wantSev:  NonBreaking,
			want: []Change{{
				Path:          testProvider + ".resource.r.attributes.a.attributes.y",
				Kind:          "OptionalAttributeAdded",
				Severity:      NonBreaking,
				Message:       `New optional attribute "y" added`,
				Provider:      testProvider,
				ArtifactKind:  ArtifactResource,
				Artifact:      "r",
				Element:       ElementAttribute,
				AttributePath: "a.y",
			}},
		},
		{
			name: "removing sub-attribute from nested type is breaking",
			base: providerWith("r", schemaWith("a", Attribute{
				Optional: true,
				NestedType: &NestedType{
					NestingMode: "single",
					Attributes: map[string]Attribute{
						"x": {Type: rawType("string"), Optional: true},
						"y": {Type: rawType("string"), Optional: true},
					},
				},
			})),
			head: providerWith("r", schemaWith("a", Attribute{
				Optional: true,
				NestedType: &NestedType{
					NestingMode: "single",
					Attributes: map[string]Attribute{
						"x": {Type: rawType("string"), Optional: true},
					},
				},
			})),
			wantKind: "AttributeRemoved",
			wantSev:  Breaking,
		},
		{
			name: "sub-attribute optional to required in nested type is breaking",
			base: providerWith("r", schemaWith("a", Attribute{
				Optional: true,
				NestedType: &NestedType{
					NestingMode: "single",
					Attributes: map[string]Attribute{
						"x": {Type: rawType("string"), Optional: true},
					},
				},
			})),
			head: providerWith("r", schemaWith("a", Attribute{
				Optional: true,
				NestedType: &NestedType{
					NestingMode: "single",
					Attributes: map[string]Attribute{
						"x": {Type: rawType("string"), Required: true},
					},
				},
			})),
			wantKind: "OptionalToRequired",
			wantSev:  Breaking,
		},
		{
			name: "nested-type nesting_mode change is breaking",
			base: providerWith("r", schemaWith("a", Attribute{
				Optional: true,
				NestedType: &NestedType{
					NestingMode: "single",
					Attributes:  map[string]Attribute{"x": {Type: rawType("string"), Optional: true}},
				},
			})),
			head: providerWith("r", schemaWith("a", Attribute{
				Optional: true,
				NestedType: &NestedType{
					NestingMode: "list",
					Attributes:  map[string]Attribute{"x": {Type: rawType("string"), Optional: true}},
				},
			})),
			wantKind: "NestingModeChanged",
			wantSev:  Breaking,
			want: []Change{{
				Path:          testProvider + ".resource.r.attributes.a",
				Kind:          "NestingModeChanged",
				Severity:      Breaking,
				Message:       `Attribute "a" nesting_mode changed: single -> list`,
				Provider:      testProvider,
				ArtifactKind:  ArtifactResource,
				Artifact:      "r",
				Element:       ElementAttribute,
				AttributePath: "a",
			}},
		},
		{
			name: "identical nested type emits no change",
			base: providerWith("r", schemaWith("a", Attribute{
				Optional: true,
				NestedType: &NestedType{
					NestingMode: "single",
					Attributes:  map[string]Attribute{"x": {Type: rawType("string"), Optional: true}},
				},
			})),
			head: providerWith("r", schemaWith("a", Attribute{
				Optional: true,
				NestedType: &NestedType{
					NestingMode: "single",
					Attributes:  map[string]Attribute{"x": {Type: rawType("string"), Optional: true}},
				},
			})),
			wantKind:    "",
			wantNoOther: true,
		},
		// Description-only change is silent
		{
			name: "description change is non-breaking and emits no change",
			base: providerWith("r", schemaWith("a", Attribute{
				Type: rawType("string"), Optional: true, Description: "old",
			})),
			head: providerWith("r", schemaWith("a", Attribute{
				Type: rawType("string"), Optional: true, Description: "new",
			})),
			wantKind:    "",
			wantNoOther: true,
		},
		// block_types
		{
			name:     "remove nested block is breaking",
			base:     providerWith("r", schemaWithBlock("b", BlockType{NestingMode: "list"})),
			head:     providerWith("r", Schema{}),
			wantKind: "BlockTypeRemoved",
			wantSev:  Breaking,
		},
		{
			name:     "add optional nested block is non-breaking",
			base:     providerWith("r", Schema{}),
			head:     providerWith("r", schemaWithBlock("b", BlockType{NestingMode: "list"})),
			wantKind: "BlockTypeAdded",
			wantSev:  NonBreaking,
			want: []Change{{
				Path:          testProvider + ".resource.r.block_types.b",
				Kind:          "BlockTypeAdded",
				Severity:      NonBreaking,
				Message:       `New optional nested block "b" added`,
				Provider:      testProvider,
				ArtifactKind:  ArtifactResource,
				Artifact:      "r",
				Element:       ElementBlock,
				AttributePath: "b",
			}},
		},
		{
			name:     "add required nested block (min_items>0) is breaking",
			base:     providerWith("r", Schema{}),
			head:     providerWith("r", schemaWithBlock("b", BlockType{NestingMode: "list", MinItems: 1})),
			wantKind: "RequiredBlockTypeAdded",
			wantSev:  Breaking,
		},
		{
			name:     "nesting mode change is breaking",
			base:     providerWith("r", schemaWithBlock("b", BlockType{NestingMode: "list"})),
			head:     providerWith("r", schemaWithBlock("b", BlockType{NestingMode: "set"})),
			wantKind: "NestingModeChanged",
			wantSev:  Breaking,
			want: []Change{{
				Path:          testProvider + ".resource.r.block_types.b",
				Kind:          "NestingModeChanged",
				Severity:      Breaking,
				Message:       `Nested block "b" nesting_mode changed: list -> set`,
				Provider:      testProvider,
				ArtifactKind:  ArtifactResource,
				Artifact:      "r",
				Element:       ElementBlock,
				AttributePath: "b",
			}},
		},
		{
			name:     "min_items increase is breaking",
			base:     providerWith("r", schemaWithBlock("b", BlockType{NestingMode: "list", MinItems: 0})),
			head:     providerWith("r", schemaWithBlock("b", BlockType{NestingMode: "list", MinItems: 1})),
			wantKind: "MinItemsIncreased",
			wantSev:  Breaking,
		},
		{
			name:     "max_items decrease is breaking",
			base:     providerWith("r", schemaWithBlock("b", BlockType{NestingMode: "list", MaxItems: 5})),
			head:     providerWith("r", schemaWithBlock("b", BlockType{NestingMode: "list", MaxItems: 2})),
			wantKind: "MaxItemsDecreased",
			wantSev:  Breaking,
		},
		{
			name:     "max_items relaxed (5 to 10) is non-breaking",
			base:     providerWith("r", schemaWithBlock("b", BlockType{NestingMode: "list", MaxItems: 5})),
			head:     providerWith("r", schemaWithBlock("b", BlockType{NestingMode: "list", MaxItems: 10})),
			wantKind: "MaxItemsRelaxed",
			wantSev:  NonBreaking,
		},
		{
			name:     "max_items removed (capped to unbounded) is non-breaking",
			base:     providerWith("r", schemaWithBlock("b", BlockType{NestingMode: "list", MaxItems: 5})),
			head:     providerWith("r", schemaWithBlock("b", BlockType{NestingMode: "list"})),
			wantKind: "MaxItemsRelaxed",
			wantSev:  NonBreaking,
		},
		// No change
		{
			name:        "identical schemas produce no changes",
			base:        providerWith("r", schemaWith("a", Attribute{Type: rawType("string"), Optional: true})),
			head:        providerWith("r", schemaWith("a", Attribute{Type: rawType("string"), Optional: true})),
			wantKind:    "",
			wantNoOther: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Classify(tc.base, tc.head)
			if tc.want != nil {
				if diff := cmp.Diff(tc.want, got); diff != "" {
					t.Errorf("Classify() mismatch (-want +got):\n%s", diff)
				}
			}
			if tc.wantKind == "" {
				if tc.wantNoOther && len(got) != 0 {
					t.Fatalf("expected no changes, got: %+v", got)
				}
				return
			}
			var found *Change
			for i := range got {
				if got[i].Kind == tc.wantKind {
					found = &got[i]
					break
				}
			}
			if found == nil {
				t.Fatalf("expected kind %q in changes, got: %+v", tc.wantKind, got)
			}
			if found.Severity != tc.wantSev {
				t.Errorf("kind %q severity = %s, want %s", tc.wantKind, found.Severity, tc.wantSev)
			}
		})
	}
}

func TestHasBreaking(t *testing.T) {
	cases := []struct {
		in   []Change
		want bool
	}{
		{nil, false},
		{[]Change{{Severity: NonBreaking}}, false},
		{[]Change{{Severity: NonBreaking}, {Severity: Breaking}}, true},
	}
	for _, c := range cases {
		if got := HasBreaking(c.in); got != c.want {
			t.Errorf("HasBreaking(%+v) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestWriteMarkdown_EscapesPipes(t *testing.T) {
	var sb strings.Builder
	writeMarkdown(&sb, []Change{{Path: "p", Kind: "K", Severity: Breaking, Message: "a|b"}})
	if !strings.Contains(sb.String(), `a\|b`) {
		t.Fatalf("pipe not escaped: %q", sb.String())
	}
}

func TestRun_ExitsOnBreaking(t *testing.T) {
	dir := t.TempDir()
	base := mustWrite(t, dir, "base.json", providerWith("r", schemaWith("a", Attribute{Type: rawType("string"), Optional: true})))
	head := mustWrite(t, dir, "head.json", providerWith("r", Schema{}))

	var out, errOut strings.Builder
	err := run([]string{"--base", base, "--head", head}, &out, &errOut)
	if _, ok := err.(errBreaking); !ok {
		t.Fatalf("expected errBreaking, got %v", err)
	}
	if !strings.Contains(out.String(), "AttributeRemoved") {
		t.Errorf("expected AttributeRemoved in output, got: %s", out.String())
	}
}

func TestRun_AllowBreakingFlag(t *testing.T) {
	dir := t.TempDir()
	base := mustWrite(t, dir, "base.json", providerWith("r", schemaWith("a", Attribute{Type: rawType("string"), Optional: true})))
	head := mustWrite(t, dir, "head.json", providerWith("r", Schema{}))

	var out, errOut strings.Builder
	err := run([]string{"--base", base, "--head", head, "--allow-breaking"}, &out, &errOut)
	if err != nil {
		t.Fatalf("expected nil error with --allow-breaking, got %v", err)
	}
}

func TestRun_FormatOutputAndExitCode(t *testing.T) {
	oneAttr := providerWith("databricks_widget", schemaWith("b", Attribute{Type: rawType("string"), Optional: true}))
	// Adds the non-breaking "a" and removes the breaking "b", so json's path
	// order and text's breaking-first order differ.
	swappedAttr := providerWith("databricks_widget", schemaWith("a", Attribute{Type: rawType("string"), Optional: true}))
	swappedText := `BREAKING CHANGES (1):
  - [AttributeRemoved] registry.terraform.io/databricks/databricks.resource.databricks_widget.attributes.b
      Attribute "b" removed

Non-breaking changes (1):
  - [OptionalAttributeAdded] registry.terraform.io/databricks/databricks.resource.databricks_widget.attributes.a
      New optional attribute "a" added
`
	unsupportedMajor := &ProviderSchemas{FormatVersion: "2.0", ProviderSchemas: oneAttr.ProviderSchemas}
	planHead := `{"format_version":"1.2","terraform_version":"1.9.0","planned_values":{"root_module":{}},"resource_changes":[]}`
	tests := []struct {
		name     string
		base     *ProviderSchemas
		head     *ProviderSchemas
		rawHead  string   // the contents of RAW_HEAD
		args     []string // BASE, HEAD, RAW_HEAD and NOT_JSON stand for the written files
		wantOut  string
		wantExit int
	}{
		{
			name:    "json with no changes prints an empty list",
			base:    oneAttr,
			head:    oneAttr,
			args:    []string{"--base", "BASE", "--head", "HEAD", "--format", "json"},
			wantOut: "{\n  \"changes\": []\n}\n",
		},
		{
			name: "json prints breaking and non-breaking changes and exits 0",
			base: oneAttr,
			head: swappedAttr,
			args: []string{"--base", "BASE", "--head", "HEAD", "--format", "json"},
			wantOut: `{
  "changes": [
    {
      "kind": "OptionalAttributeAdded",
      "severity": "non-breaking",
      "provider": "registry.terraform.io/databricks/databricks",
      "artifact_kind": "resource",
      "artifact": "databricks_widget",
      "element": "attribute",
      "attribute_path": "a",
      "path": "registry.terraform.io/databricks/databricks.resource.databricks_widget.attributes.a",
      "message": "New optional attribute \"a\" added"
    },
    {
      "kind": "AttributeRemoved",
      "severity": "breaking",
      "provider": "registry.terraform.io/databricks/databricks",
      "artifact_kind": "resource",
      "artifact": "databricks_widget",
      "element": "attribute",
      "attribute_path": "b",
      "path": "registry.terraform.io/databricks/databricks.resource.databricks_widget.attributes.b",
      "message": "Attribute \"b\" removed"
    }
  ]
}
`,
		},
		{
			name:     "text with breaking changes exits 1",
			base:     oneAttr,
			head:     swappedAttr,
			args:     []string{"--base", "BASE", "--head", "HEAD", "--format", "text"},
			wantOut:  swappedText,
			wantExit: 1,
		},
		{
			name:     "json without --head is an invocation error",
			base:     oneAttr,
			head:     oneAttr,
			args:     []string{"--base", "BASE", "--format", "json"},
			wantExit: 2,
		},
		{
			name:     "json with a head that is not JSON is an invocation error",
			base:     oneAttr,
			head:     oneAttr,
			args:     []string{"--base", "BASE", "--head", "NOT_JSON", "--format", "json"},
			wantExit: 2,
		},
		{
			name:     "json with a null head is an invocation error",
			base:     oneAttr,
			head:     oneAttr,
			rawHead:  "null",
			args:     []string{"--base", "BASE", "--head", "RAW_HEAD", "--format", "json"},
			wantExit: 2,
		},
		{
			name:     "text with a null head is an invocation error",
			base:     oneAttr,
			head:     oneAttr,
			rawHead:  "null",
			args:     []string{"--base", "BASE", "--head", "RAW_HEAD", "--format", "text"},
			wantExit: 2,
		},
		{
			name:     "json with an empty object head is an invocation error",
			base:     oneAttr,
			head:     oneAttr,
			rawHead:  "{}",
			args:     []string{"--base", "BASE", "--head", "RAW_HEAD", "--format", "json"},
			wantExit: 2,
		},
		{
			name:     "text with an empty object head is an invocation error",
			base:     oneAttr,
			head:     oneAttr,
			rawHead:  "{}",
			args:     []string{"--base", "BASE", "--head", "RAW_HEAD", "--format", "text"},
			wantExit: 2,
		},
		{
			name:     "json with a plan head is an invocation error",
			base:     oneAttr,
			head:     oneAttr,
			rawHead:  planHead,
			args:     []string{"--base", "BASE", "--head", "RAW_HEAD", "--format", "json"},
			wantExit: 2,
		},
		{
			name:     "text with a plan head is an invocation error",
			base:     oneAttr,
			head:     oneAttr,
			rawHead:  planHead,
			args:     []string{"--base", "BASE", "--head", "RAW_HEAD", "--format", "text"},
			wantExit: 2,
		},
		{
			name:     "json with an unsupported major format_version is an invocation error",
			base:     oneAttr,
			head:     unsupportedMajor,
			args:     []string{"--base", "BASE", "--head", "HEAD", "--format", "json"},
			wantExit: 2,
		},
		{
			name:     "text with an unsupported major format_version is an invocation error",
			base:     oneAttr,
			head:     unsupportedMajor,
			args:     []string{"--base", "BASE", "--head", "HEAD", "--format", "text"},
			wantExit: 2,
		},
		{
			name:     "json with a null provider schema is an invocation error",
			base:     oneAttr,
			head:     oneAttr,
			rawHead:  `{"format_version":"1.0","provider_schemas":{"registry.terraform.io/databricks/databricks":null}}`,
			args:     []string{"--base", "BASE", "--head", "RAW_HEAD", "--format", "json"},
			wantExit: 2,
		},
		{
			name:    "json with dumps of no providers prints an empty list",
			base:    &ProviderSchemas{},
			head:    oneAttr,
			rawHead: `{"format_version":"1.0"}`,
			args:    []string{"--base", "BASE", "--head", "RAW_HEAD", "--format", "json"},
			wantOut: "{\n  \"changes\": []\n}\n",
		},
		{
			name:    "text with dumps of no providers reports no changes",
			base:    &ProviderSchemas{},
			head:    oneAttr,
			rawHead: `{"format_version":"1.0"}`,
			args:    []string{"--base", "BASE", "--head", "RAW_HEAD", "--format", "text"},
			wantOut: "No schema changes detected.\n",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			paths := map[string]string{
				"BASE":     mustWrite(t, dir, "base.json", tc.base),
				"HEAD":     mustWrite(t, dir, "head.json", tc.head),
				"RAW_HEAD": dir + "/raw_head.json",
				"NOT_JSON": dir + "/not.json",
			}
			if err := os.WriteFile(paths["RAW_HEAD"], []byte(tc.rawHead), 0o644); err != nil {
				t.Fatalf("write: %v", err)
			}
			if err := os.WriteFile(paths["NOT_JSON"], []byte("not json"), 0o644); err != nil {
				t.Fatalf("write: %v", err)
			}
			args := make([]string, len(tc.args))
			for i, a := range tc.args {
				if p, ok := paths[a]; ok {
					a = p
				}
				args[i] = a
			}
			var out, errOut strings.Builder
			err := run(args, &out, &errOut)
			if got := exitCode(err); got != tc.wantExit {
				t.Errorf("run(%q) exit code = %d, want %d (err: %v)", tc.args, got, tc.wantExit, err)
			}
			if diff := cmp.Diff(tc.wantOut, out.String()); diff != "" {
				t.Errorf("run(%q) stdout mismatch (-want +got):\n%s", tc.args, diff)
			}
		})
	}
}

// mustWrite writes ps as a schema dump, with the format_version that Terraform
// always writes and loadSchema requires, unless ps sets its own.
func mustWrite(t *testing.T, dir, name string, ps *ProviderSchemas) string {
	t.Helper()
	path := dir + "/" + name
	dump := *ps
	if dump.FormatVersion == "" {
		dump.FormatVersion = "1.0"
	}
	b, err := json.Marshal(dump)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if err := os.WriteFile(path, b, 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	return path
}
