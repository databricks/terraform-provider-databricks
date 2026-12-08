package exporter

import (
	"fmt"
	"log"
	"regexp"
	"sort"
	"strings"
	"sync"

	"github.com/databricks/terraform-provider-databricks/common"

	"github.com/hashicorp/hcl/v2/hclwrite"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type regexFix struct {
	Regex       *regexp.Regexp
	Replacement string
}

type instanceApproximation struct {
	// not really interested in other than strings...
	Attributes map[string]any `json:"attributes"`
}

type resourceApproximation struct {
	Type      string                  `json:"type"`
	Name      string                  `json:"name"`
	Mode      string                  `json:"mode"`
	Instances []instanceApproximation `json:"instances"`
	Resource  *resource
}

func (ra *resourceApproximation) Get(attr string) (any, bool) {
	for _, i := range ra.Instances {
		v, found := i.Attributes[attr]
		if found {
			return v, found
		}
	}
	return nil, false
}

// TODO: think if something like trie may help here...
type resourceApproximationHolder struct {
	mutex      sync.RWMutex
	resources  []*resourceApproximation
	attributes map[string]*resourceApproximation
}

func makeMatchPair(k, v string) string {
	return k + "/" + v
}

func (h *resourceApproximationHolder) Has(r *resource) bool {
	k, v := r.MatchPair()
	matchPairKey := makeMatchPair(k, v)
	// log.Printf("[DEBUG] resourceApproximationHolder.Has is called for %s/%s", k, v)
	h.mutex.RLock()
	defer h.mutex.RUnlock()
	_, exists := h.attributes[matchPairKey]
	// log.Printf("[DEBUG] resourceApproximationHolder.Has is finished. Resource found? %v", exists)
	return exists
}

func (h *resourceApproximationHolder) Get(attr, value string) *resourceApproximation {
	matchPairKey := makeMatchPair(attr, value)
	h.mutex.RLock()
	defer h.mutex.RUnlock()
	ra := h.attributes[matchPairKey]
	return ra
}

func (h *resourceApproximationHolder) Append(ra resourceApproximation) {
	// log.Printf("[DEBUG] resourceApproximationHolder.Append: %v. Instances count=%d", ra, len(ra.Instances))
	h.mutex.Lock()
	defer h.mutex.Unlock()
	h.resources = append(h.resources, &ra)
	for _, i := range ra.Instances {
		for k, v := range i.Attributes {
			tv, ok := v.(string)
			if ok {
				h.attributes[makeMatchPair(k, tv)] = &ra
			}
		}
	}
}

type stateApproximation struct {
	rmap map[string]*resourceApproximationHolder
}

func newStateApproximation(suppported_resources []string) *stateApproximation {
	sa := stateApproximation{rmap: map[string]*resourceApproximationHolder{}}
	for _, k := range suppported_resources {
		sa.rmap[k] = &resourceApproximationHolder{attributes: map[string]*resourceApproximation{}}
	}
	return &sa
}

func (s *stateApproximation) Resources(resource_type string) *[]*resourceApproximation {
	rah := s.rmap[resource_type]
	if rah != nil {
		return &rah.resources
	}
	panic(fmt.Sprintf("There is no support for resource type %s", resource_type))
}

func (s *stateApproximation) Has(r *resource) bool {
	rah, exist := s.rmap[r.Resource]
	if !exist {
		panic(fmt.Sprintf("There is no support for resource type %s", r.Resource))
	}
	return rah.Has(r)
}

func (s *stateApproximation) Get(resource_type, attr, value string) *resourceApproximation {
	rah, exist := s.rmap[resource_type]
	if !exist {
		panic(fmt.Sprintf("There is no support for resource type %s", resource_type))
	}
	return rah.Get(attr, value)
}

func (s *stateApproximation) Append(ra resourceApproximation) {
	rah, exist := s.rmap[ra.Type]
	if !exist {
		panic(fmt.Sprintf("There is no support for resource type %s", ra.Type))
	}
	rah.Append(ra)
}

type importable struct {
	// Logical (file) group that resources belong to
	Service string
	// Indicates this resource uses Terraform Plugin Framework instead of SDKv2
	PluginFramework bool
	// Indicates that objects are generated only as data sources because there is no corresponding
	// resource in the provider (for example, built-in objects provided by Databricks). Such objects
	// aren't read from the provider, so they must be emitted with a pre-populated DataWrapper (see
	// newDataSourceData), and the importable must define the Body function.
	DataSourceOnly bool
	// Semantic resource block name (SDKv2 signature - deprecated for Plugin Framework resources)
	Name func(ic *importContext, d *schema.ResourceData) string
	// Unified semantic resource block name (works with both SDKv2 and Plugin Framework)
	NameUnified func(ic *importContext, wrapper ResourceDataWrapper) string
	// Method to perform depth-first search and emit resources
	List func(ic *importContext) error
	// Search resource by non-ID attribute
	Search func(ic *importContext, r *resource) error
	// Emit additional resources after Resource.ReadContext is called
	Import func(ic *importContext, r *resource) error
	// Define logical dependencies between resources
	Depends []reference
	// Custom HCL writer for resource body
	Body func(ic *importContext, body *hclwrite.Body, r *resource) error
	// Function to detect if the given resource should be ignored or not
	Ignore func(ic *importContext, r *resource) bool
	// Function to check if the field in the given resource should be omitted or not (SDKv2 signature - deprecated)
	ShouldOmitField func(ic *importContext, pathString string, as *schema.Schema, d *schema.ResourceData, r *resource) bool
	// Function to check if the field in the given resource should be generated or not independently of the value (SDKv2 signature - deprecated)
	ShouldGenerateField func(ic *importContext, pathString string, as *schema.Schema, d *schema.ResourceData, r *resource) bool
	// Unified function to check if field should be omitted (works with both SDKv2 and Plugin Framework)
	ShouldOmitFieldUnified func(ic *importContext, pathString string, fieldSchema FieldSchema, wrapper ResourceDataWrapper, r *resource) bool
	// Unified function to check if field should be generated (works with both SDKv2 and Plugin Framework)
	ShouldGenerateFieldUnified func(ic *importContext, pathString string, fieldSchema FieldSchema, wrapper ResourceDataWrapper, r *resource) bool
	// Defines which API version should be used for this specific resource
	ApiVersion common.ApiVersion
	// Defines if specific service is account level resource
	AccountLevel bool
	// Defines if specific service is workspace level resource
	WorkspaceLevel bool
}

type MatchType string

const (
	// MatchExact is to specify that whole value should match
	MatchExact = "exact"
	// MatchDefault - same meaning as MatchExact
	MatchDefault = ""
	// MatchCaseInsensitive is to specify that whole value should match, but case-insensitive
	MatchCaseInsensitive = "caseinsensitive"
	// MatchPrefix is to specify that prefix of value should match
	MatchPrefix = "prefix"
	// MatchLongestPrefix is to specify that prefix of value should match, and select the longest value from list of candidates
	MatchLongestPrefix = "longestprefix"
	// MatchRegexp is to specify that the group extracted from value should match
	MatchRegexp = "regexp"
)

type valueTransformFunc func(string) string
type multiMatchCaptureFunc func(value string, match []int) (start, end int, lookupValue string, ok bool)
type isValidAproximationFunc func(ic *importContext, res *resource, sr *resourceApproximation, origPath string) bool

type reference struct {
	// path to a given field, like, `cluster_id`, `access_control.user_name``, ... For references blocks/arrays, the `.N` component isn't required
	Path string
	// resource type: databricks_directory, ...
	Resource string
	// on what field in the target resource to match
	Match string
	// type of match, `prefix` - reference is embedded into string, `` (or `exact`) - full match, ...
	MatchType MatchType
	// true if given reference denote a variable
	Variable bool
	// VariableName, if set, is used as the name of the generated variable instead
	// of a unique per-field name. This lets multiple references (across resources)
	// share a single variable, e.g. `databricks_account_id`.
	VariableName string
	// ContinueMatch, when true, tells the reference resolver not to stop after this
	// reference matches: subsequent references for the same field are also evaluated
	// and their (non-overlapping) substitutions are combined into a single value.
	// Used, for example, to substitute both the account ID and a resource reference
	// within one attribute like `accounts/<id>/budgetPolicies/<policy>/ruleSets/default`.
	ContinueMatch bool
	// MultiMatch, when true together with MatchType == MatchRegexp, tells the
	// reference resolver to substitute every occurrence of the regexp in the value
	// (not just the first), resolving each captured group independently to its own
	// target resource. Used for values that embed several references to different
	// objects, such as multiple `{{secrets/scope/key}}` tokens inside a cluster
	// policy definition. Only supported on the ContinueMatch (combine) path.
	MultiMatch bool
	// MultiMatchCaptureFunc, if set for a MultiMatch reference, computes from a regexp match
	// (as returned by FindAllStringSubmatchIndex) the span of the value to substitute and the
	// value to look up in the target resources. It returns ok=false to skip the match. By
	// default, the first capture group is used for both.
	MultiMatchCaptureFunc multiMatchCaptureFunc
	// true if given reference denote a reference to a generated file
	File bool
	// true if the attribute contains a content that was saved into a generated file. The value is
	// the relative path of that file, and it's loaded with the `file` function in generated code.
	FileContent bool
	// regular expression (if MatchType == "regexp") must define a group that will be used to extract value to match
	Regexp *regexp.Regexp
	// functions to transform match and current search value
	MatchValueTransformFunc  valueTransformFunc
	SearchValueTransformFunc valueTransformFunc
	// function to evaluate fit of the resource approximation found to the resource...
	IsValidApproximation isValidAproximationFunc
	// if we should skip direct lookups (for example, we need it for UC schemas matching)
	SkipDirectLookup bool
	// Extra Lookup key - if we need to search for the resource in a different way
	ExtraLookupKey string
}

func (r reference) MatchAttribute() string {
	if r.Match != "" {
		return r.Match
	}
	return "id"
}

func (r reference) MatchTypeValue() MatchType {
	if r.MatchType == "" {
		return MatchExact
	}
	return r.MatchType
}

type resource struct {
	// Name of the resource: `databricks_cluster`, `databricks_job`, etc.
	Resource string
	// ID of the resource (could be omitted - then we need to perform search by Attribute/Value)
	ID string
	// Name of the attribute to search by
	Attribute string
	// Value of a given attribute to search by
	Value string
	// Terraform resource name
	Name string
	// If not specified, then we generate a normal resource block, or we can generate a data block if it's set to "data"
	Mode        string
	Incremental bool
	// Actual Terraform data (SDKv2 only)
	Data *schema.ResourceData
	// Data wrapper for both SDKv2 and Plugin Framework resources
	DataWrapper ResourceDataWrapper
	// Arbitrary data to be used by importable
	ExtraData map[string]any
	// References to dependencies - it could be fully resolved resource, with Data, etc., or it could be just resource type + ID
	DependsOn []*resource
}

func (r *resource) AddExtraData(key string, value any) {
	if r.ExtraData == nil {
		r.ExtraData = map[string]any{}
	}
	r.ExtraData[key] = value
}

func (r *resource) AddDependsOn(dep *resource) {
	r.DependsOn = append(r.DependsOn, dep)
}

func (r *resource) GetExtraData(key string) (any, bool) {
	if r.ExtraData == nil {
		return nil, false
	}
	v, ok := r.ExtraData[key]
	return v, ok
}

func (r *resource) MatchPair() (string, string) {
	k := "id"
	v := r.ID
	if r.ID == "" && r.Attribute != "" && r.Value != "" {
		k = r.Attribute
		v = r.Value
	}
	return k, v
}

// String doubles its use as "hashcode"
func (r *resource) String() string {
	n := r.Name
	if n == "" {
		n = "<unknown>"
	}
	k, v := r.MatchPair()
	return fmt.Sprintf("%s[%s] (%s: %s)", r.Resource, n, k, v)
}

// shellQuote wraps s in POSIX single quotes so that a shell treats it as a
// literal string. This prevents command substitution ($(...), backticks),
// variable expansion (${...}) and interpretation of any other metacharacters
// when the generated import.sh is executed. Embedded single quotes are escaped
// as '\”. Attacker-controlled values (e.g. workspace object paths) end up in
// r.ID, so the ID must always be quoted before it is written to import.sh.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func (r *resource) ImportCommand(ic *importContext) string {
	m := ""
	if ic.Module != "" {
		m = ic.Module + "."
	}
	// r.Resource and r.Name are normalized identifiers (see nameNormalizationRegex),
	// so only r.ID is attacker-controlled and needs shell escaping. Keeping the
	// resource address unquoted also preserves the whitespace-split parsing in
	// writeShellImports used for incremental/deleted-resource handling.
	return fmt.Sprintf("terraform import %s%s.%s %s", m, r.Resource, r.Name, shellQuote(r.ID))
}

func (r *resource) ImportResource(ic *importContext) {
	defer ic.waitGroup.Done()
	if ic.getListErr() != nil {
		// The run returns the list error, so importing more resources would only repeat it.
		return
	}
	ir, ok := ic.Importables[r.Resource]
	if !ok {
		log.Printf("[ERROR] %s is not available for import", r)
		return
	}
	// Check if resource is available in the appropriate provider
	if ir.DataSourceOnly {
		if r.DataWrapper == nil {
			log.Printf("[ERROR] %s is a data source and must be emitted with data", r)
			return
		}
		r.Mode = "data"
	} else if ir.PluginFramework {
		if _, ok := ic.PluginFrameworkResources[r.Resource]; !ok {
			log.Printf("[ERROR] %s is not available in Plugin Framework provider", r)
			return
		}
	} else {
		if _, ok := ic.Resources[r.Resource]; !ok {
			log.Printf("[ERROR] %s is not available in SDKv2 provider", r)
			return
		}
	}
	rString := r.String()
	ic.importingMutex.Lock()
	isAdded, ok := ic.importing[rString]
	if ok && isAdded {
		ic.importingMutex.Unlock()
		log.Printf("[DEBUG] %s already imported", r)
		return
	}
	ic.importingMutex.Unlock()
	if r.ID == "" {
		if ir.Search == nil {
			log.Printf("[ERROR] Searching %s is not available", r)
			return
		}
		err := runWithRetries(func() error {
			return ir.Search(ic, r)
		},
			fmt.Sprintf("searching of %v", r))
		if err != nil {
			log.Printf("[ERROR] Error searching %s#%s: %v", r.Resource, r.ID, err)
			return
		}
		if r.ID == "" {
			log.Printf("[WARN] Cannot find %s", r)
			ic.addIgnoredResource(fmt.Sprintf("%s: %s=%s", r.Resource, r.Attribute, r.Value))
			return
		}
	}
	if r.Data == nil && r.DataWrapper == nil {
		// Check if this is a Plugin Framework resource
		if ir.PluginFramework {
			// Use Plugin Framework read path
			wrapper := ic.readPluginFrameworkResource(r, ir)
			if wrapper == nil {
				return
			}
			r.DataWrapper = wrapper
		} else {
			// SDKv2 resource path - use helper function
			wrapper := ic.readSDKv2Resource(r, ir)
			if wrapper == nil {
				return
			}
			r.DataWrapper = wrapper
			// Extract the SDKv2 data from the wrapper for backward compatibility
			if sdkWrapper, ok := wrapper.(*SDKv2ResourceData); ok {
				r.Data = sdkWrapper.data
			} else {
				log.Printf("[ERROR] Expected SDKv2ResourceData wrapper for %s", r.Resource)
				return
			}
		}
	}
	// Convert cloud attributes if target cloud is specified
	if r.DataWrapper != nil {
		ic.convertResourceDataCloudAttributes(r.DataWrapper, r.Resource)
	}
	r.Name = ic.ResourceName(r)
	if ir.Import != nil {
		err := runWithRetries(func() error {
			return ir.Import(ic, r)
		},
			fmt.Sprintf("importing of %s#%s", r.Resource, r.ID))
		if err != nil {
			log.Printf("[ERROR] Failed custom import of %s: %s", r, err)
			return
		}
	}
	ic.Add(r)
}

// TODO: split resources into a map of resource type -> list of resources (guarded by RW locks)
type resourcesList []*resource

type importedResources struct {
	resources resourcesList
	mutex     sync.RWMutex
}

func (a *importedResources) Append(r *resource) {
	defer a.mutex.Unlock()
	a.mutex.Lock()
	a.resources = append(a.resources, r)
}

func (a *importedResources) Len() int {
	defer a.mutex.RUnlock()
	a.mutex.RLock()
	return len(a.resources)
}

func (a resourcesList) Len() int {
	return len(a)
}

func (a resourcesList) Swap(i, j int) {
	a[i], a[j] = a[j], a[i]
}
func (a resourcesList) Less(i, j int) bool {
	return a[i].Name < a[j].Name
}

func (a *importedResources) Sorted() []*resource {
	defer a.mutex.Unlock()
	a.mutex.Lock()
	c := make(resourcesList, len(a.resources))
	copy(c, a.resources)
	sort.Sort(c)
	return c
}

func (a *importedResources) FindById(resourceType, id string) *resource {
	defer a.mutex.RUnlock()
	a.mutex.RLock()
	for _, r := range a.resources {
		if r.Resource == resourceType && r.ID == id {
			return r
		}
	}

	return nil
}
