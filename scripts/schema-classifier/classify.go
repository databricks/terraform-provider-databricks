// Rule taxonomy: see scripts/schema-classifier/README.md for the full
// human-readable table of every rule, its verdict, and the rationale.
// classify_test.go pins each rule with a passing test row.

package main

import (
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
)

type Severity int

const (
	NonBreaking Severity = iota
	Breaking
)

func (s Severity) String() string {
	if s == Breaking {
		return "BREAKING"
	}
	return "non-breaking"
}

// ArtifactKind names the schema map an artifact comes from.
type ArtifactKind string

const (
	// ArtifactProvider is the provider itself: its configuration schema, or
	// the provider appearing in or disappearing from the dump.
	ArtifactProvider   ArtifactKind = "provider"
	ArtifactResource   ArtifactKind = "resource"
	ArtifactDataSource ArtifactKind = "data_source"
)

// Element says what part of an artifact a change is to.
type Element string

const (
	ElementArtifact  Element = "artifact"
	ElementAttribute Element = "attribute"
	ElementBlock     Element = "block"
)

// Change is one schema delta. Path is the full location in the dump; the
// Provider, ArtifactKind, Artifact, Element and AttributePath fields carry the
// same location in parts, so consumers never parse Path.
type Change struct {
	Path     string
	Kind     string
	Severity Severity
	Message  string

	// Provider is the provider's source address, such as
	// "registry.terraform.io/databricks/databricks".
	Provider     string
	ArtifactKind ArtifactKind
	// Artifact is the resource or data source type name, or the provider's
	// source address when ArtifactKind is ArtifactProvider.
	Artifact string
	Element  Element
	// AttributePath is the dotted path of the attribute or block inside the
	// artifact, such as "spec.max_workers". It is empty when Element is
	// ElementArtifact.
	AttributePath string
}

// location is where in the dump a change happens, carried down the recursion
// so each Change gets its structured fields without parsing Path.
type location struct {
	path          string
	provider      string
	artifactKind  ArtifactKind
	artifact      string
	attributePath string
}

// child returns the location of the attribute or block name under section
// ("attributes" or "block_types") of l.
func (l location) child(section, name string) location {
	c := l
	c.path = l.path + "." + section + "." + name
	if l.attributePath == "" {
		c.attributePath = name
	} else {
		c.attributePath = l.attributePath + "." + name
	}
	return c
}

func (l location) change(element Element, kind string, sev Severity, msg string) Change {
	return Change{
		Path:          l.path,
		Kind:          kind,
		Severity:      sev,
		Message:       msg,
		Provider:      l.provider,
		ArtifactKind:  l.artifactKind,
		Artifact:      l.artifact,
		Element:       element,
		AttributePath: l.attributePath,
	}
}

// Classify walks base and head provider schemas and returns all detected
// changes, ordered by path. Severity == Breaking is what gates the CI check.
func Classify(base, head *ProviderSchemas) []Change {
	var out []Change
	baseProvs := keys(base.ProviderSchemas)
	headProvs := keys(head.ProviderSchemas)
	for _, p := range union(baseProvs, headProvs) {
		b, bok := base.ProviderSchemas[p]
		h, hok := head.ProviderSchemas[p]
		loc := location{path: p, provider: p, artifactKind: ArtifactProvider, artifact: p}
		switch {
		case !bok:
			out = append(out, loc.change(ElementArtifact, "ProviderAdded", NonBreaking,
				fmt.Sprintf("Provider %q added", p)))
		case !hok:
			out = append(out, loc.change(ElementArtifact, "ProviderRemoved", Breaking,
				fmt.Sprintf("Provider %q removed", p)))
		default:
			out = append(out, diffProvider(p, b, h)...)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
}

func diffProvider(prov string, base, head ProviderSchema) []Change {
	var out []Change
	providerLoc := location{path: prov + ".provider", provider: prov, artifactKind: ArtifactProvider, artifact: prov}
	out = append(out, diffSchema(providerLoc, base.Provider, head.Provider)...)
	out = append(out, diffSchemaMap(prov, ArtifactResource, base.ResourceSchemas, head.ResourceSchemas, "Resource")...)
	out = append(out, diffSchemaMap(prov, ArtifactDataSource, base.DataSourceSchemas, head.DataSourceSchemas, "DataSource")...)
	return out
}

func diffSchemaMap(prov string, artifactKind ArtifactKind, base, head map[string]Schema, kindLabel string) []Change {
	var out []Change
	for _, name := range union(keys(base), keys(head)) {
		loc := location{
			path:         prov + "." + string(artifactKind) + "." + name,
			provider:     prov,
			artifactKind: artifactKind,
			artifact:     name,
		}
		b, bok := base[name]
		h, hok := head[name]
		switch {
		case !bok:
			out = append(out, loc.change(ElementArtifact, kindLabel+"Added", NonBreaking,
				fmt.Sprintf("%s %q added", kindLabel, name)))
		case !hok:
			out = append(out, loc.change(ElementArtifact, kindLabel+"Removed", Breaking,
				fmt.Sprintf("%s %q removed", kindLabel, name)))
		default:
			out = append(out, diffSchema(loc, b, h)...)
		}
	}
	return out
}

func diffSchema(loc location, base, head Schema) []Change {
	return diffBlock(loc, base.Block, head.Block)
}

func diffBlock(loc location, base, head Block) []Change {
	var out []Change
	out = append(out, diffAttributes(loc, base.Attributes, head.Attributes)...)
	out = append(out, diffBlockTypes(loc, base.BlockTypes, head.BlockTypes)...)
	return out
}

func diffAttributes(parent location, base, head map[string]Attribute) []Change {
	var out []Change
	for _, name := range union(keys(base), keys(head)) {
		loc := parent.child("attributes", name)
		b, bok := base[name]
		h, hok := head[name]
		switch {
		case !bok:
			out = append(out, classifyAttributeAdded(loc, name, h))
		case !hok:
			out = append(out, loc.change(ElementAttribute, "AttributeRemoved", Breaking,
				fmt.Sprintf("Attribute %q removed", name)))
		default:
			out = append(out, classifyAttributeChanged(loc, name, b, h)...)
		}
	}
	return out
}

func classifyAttributeAdded(loc location, name string, a Attribute) Change {
	switch {
	case a.Required:
		return loc.change(ElementAttribute, "RequiredAttributeAdded", Breaking,
			fmt.Sprintf("New required attribute %q added (existing configs become invalid)", name))
	case a.IsComputedOnly():
		return loc.change(ElementAttribute, "ComputedAttributeAdded", NonBreaking,
			fmt.Sprintf("New computed-only attribute %q added", name))
	default:
		return loc.change(ElementAttribute, "OptionalAttributeAdded", NonBreaking,
			fmt.Sprintf("New optional attribute %q added", name))
	}
}

func classifyAttributeChanged(loc location, name string, base, head Attribute) []Change {
	var out []Change
	add := func(kind string, sev Severity, msg string) {
		out = append(out, loc.change(ElementAttribute, kind, sev, msg))
	}

	// Swapping `type` for `nested_type` also changes `type`; diffNestedType
	// reports that swap once, so skip the raw comparison then.
	nestedTypeSwapped := (base.NestedType == nil) != (head.NestedType == nil)
	if !nestedTypeSwapped && !jsonEqual(base.Type, head.Type) {
		add("TypeChanged", Breaking, fmt.Sprintf("Attribute %q type changed (any type delta is breaking)", name))
	}

	// `nested_type` is a structured object — recurse into its attributes instead
	// of comparing raw JSON. A naive equality check would mis-flag benign deltas
	// (e.g. adding an optional sub-attribute) as TypeChanged.
	out = append(out, diffNestedType(loc, name, base.NestedType, head.NestedType)...)

	switch {
	case base.Optional && head.Required:
		add("OptionalToRequired", Breaking, fmt.Sprintf("Attribute %q became required (existing configs missing it now error)", name))
	case base.IsComputedOnly() && head.Required:
		add("ComputedOnlyToRequired", Breaking, fmt.Sprintf("Attribute %q was computed-only and is now required (users must now set it; existing configs error)", name))
	case base.Required && head.Optional:
		add("RequiredToOptional", NonBreaking, fmt.Sprintf("Attribute %q became optional (strictly looser)", name))
	}

	switch {
	case !base.Computed && head.Computed:
		add("ComputedAdded", NonBreaking, fmt.Sprintf("Attribute %q became computed", name))
	case base.Computed && !head.Computed && base.IsSettable() && head.IsSettable():
		add("ComputedRemoved", Breaking, fmt.Sprintf("Attribute %q is no longer computed (drift behavior changes)", name))
	}

	// Settable -> computed-only is effectively a removal of the user-facing attribute.
	if base.IsSettable() && head.IsComputedOnly() {
		add("BecameComputedOnly", Breaking, fmt.Sprintf("Attribute %q is no longer user-settable", name))
	}

	switch {
	case !base.Sensitive && head.Sensitive:
		add("SensitiveAdded", NonBreaking, fmt.Sprintf("Attribute %q became sensitive (output now masked)", name))
	case base.Sensitive && !head.Sensitive:
		add("SensitiveRemoved", Breaking, fmt.Sprintf("Attribute %q is no longer sensitive (un-masks previously hidden values)", name))
	}

	return out
}

// diffNestedType compares two `nested_type` blocks structurally — like diffBlock
// for BlockTypes, but for Plugin Framework's NestedType (no child block_types).
// Recurses into the attributes so that benign sub-attribute changes (e.g.,
// adding an optional sub-attribute) are classified by their own rules instead
// of being lumped under TypeChanged.
func diffNestedType(loc location, name string, base, head *NestedType) []Change {
	if base == nil && head == nil {
		return nil
	}
	if base == nil || head == nil {
		return []Change{loc.change(ElementAttribute, "TypeChanged", Breaking,
			fmt.Sprintf("Attribute %q nested-type shape changed (nested_type added or removed)", name))}
	}
	var out []Change
	add := func(kind string, sev Severity, msg string) {
		out = append(out, loc.change(ElementAttribute, kind, sev, msg))
	}
	if base.NestingMode != head.NestingMode {
		add("NestingModeChanged", Breaking, fmt.Sprintf("Attribute %q nesting_mode changed: %s -> %s", name, base.NestingMode, head.NestingMode))
	}
	if head.MinItems > base.MinItems {
		add("MinItemsIncreased", Breaking, fmt.Sprintf("Attribute %q min_items increased: %d -> %d", name, base.MinItems, head.MinItems))
	} else if head.MinItems < base.MinItems {
		add("MinItemsDecreased", NonBreaking, fmt.Sprintf("Attribute %q min_items decreased: %d -> %d", name, base.MinItems, head.MinItems))
	}
	baseMax, headMax := base.MaxItems, head.MaxItems
	if baseMax != 0 && (headMax == 0 || headMax > baseMax) {
		add("MaxItemsRelaxed", NonBreaking, fmt.Sprintf("Attribute %q max_items relaxed: %d -> %d", name, baseMax, headMax))
	} else if headMax != 0 && (baseMax == 0 || headMax < baseMax) {
		add("MaxItemsDecreased", Breaking, fmt.Sprintf("Attribute %q max_items decreased: %d -> %d", name, baseMax, headMax))
	}
	// Recurse into the nested attributes. Sub-attribute add/remove/change is
	// classified by the same rules as top-level attributes.
	out = append(out, diffAttributes(loc, base.Attributes, head.Attributes)...)
	return out
}

func diffBlockTypes(parent location, base, head map[string]BlockType) []Change {
	var out []Change
	for _, name := range union(keys(base), keys(head)) {
		loc := parent.child("block_types", name)
		b, bok := base[name]
		h, hok := head[name]
		switch {
		case !bok:
			sev := NonBreaking
			msg := fmt.Sprintf("New optional nested block %q added", name)
			kind := "BlockTypeAdded"
			if h.MinItems > 0 {
				sev = Breaking
				msg = fmt.Sprintf("New required nested block %q added (min_items=%d)", name, h.MinItems)
				kind = "RequiredBlockTypeAdded"
			}
			out = append(out, loc.change(ElementBlock, kind, sev, msg))
		case !hok:
			out = append(out, loc.change(ElementBlock, "BlockTypeRemoved", Breaking,
				fmt.Sprintf("Nested block %q removed", name)))
		default:
			out = append(out, classifyBlockTypeChanged(loc, name, b, h)...)
		}
	}
	return out
}

func classifyBlockTypeChanged(loc location, name string, base, head BlockType) []Change {
	var out []Change
	add := func(kind string, sev Severity, msg string) {
		out = append(out, loc.change(ElementBlock, kind, sev, msg))
	}
	if base.NestingMode != head.NestingMode {
		add("NestingModeChanged", Breaking, fmt.Sprintf("Nested block %q nesting_mode changed: %s -> %s", name, base.NestingMode, head.NestingMode))
	}
	if head.MinItems > base.MinItems {
		add("MinItemsIncreased", Breaking, fmt.Sprintf("Nested block %q min_items increased: %d -> %d", name, base.MinItems, head.MinItems))
	} else if head.MinItems < base.MinItems {
		add("MinItemsDecreased", NonBreaking, fmt.Sprintf("Nested block %q min_items decreased: %d -> %d", name, base.MinItems, head.MinItems))
	}
	// max_items==0 means "unbounded" in this schema dump.
	baseMax, headMax := base.MaxItems, head.MaxItems
	if baseMax != 0 && (headMax == 0 || headMax > baseMax) {
		add("MaxItemsRelaxed", NonBreaking, fmt.Sprintf("Nested block %q max_items relaxed: %d -> %d", name, baseMax, headMax))
	} else if headMax != 0 && (baseMax == 0 || headMax < baseMax) {
		add("MaxItemsDecreased", Breaking, fmt.Sprintf("Nested block %q max_items decreased: %d -> %d", name, baseMax, headMax))
	}
	out = append(out, diffBlock(loc, base.Block, head.Block)...)
	return out
}

func jsonEqual(a, b json.RawMessage) bool {
	if len(a) == 0 && len(b) == 0 {
		return true
	}
	var av, bv any
	if err := json.Unmarshal(a, &av); err != nil {
		return false
	}
	if err := json.Unmarshal(b, &bv); err != nil {
		return false
	}
	return reflect.DeepEqual(av, bv)
}

func keys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func union(a, b []string) []string {
	seen := make(map[string]struct{}, len(a)+len(b))
	for _, s := range a {
		seen[s] = struct{}{}
	}
	for _, s := range b {
		seen[s] = struct{}{}
	}
	out := make([]string, 0, len(seen))
	for s := range seen {
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}

// HasBreaking returns true when any change in the slice is BREAKING.
func HasBreaking(changes []Change) bool {
	for _, c := range changes {
		if c.Severity == Breaking {
			return true
		}
	}
	return false
}
