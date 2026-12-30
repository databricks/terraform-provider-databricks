package terraformtest

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/hashicorp/hcl/v2/hclsyntax"
	testconfig "github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// importStep makes state ownership explicit: persistent imports adopt resources
// into the journey; nonpersistent imports use separate, discarded state.
type importStep struct {
	Resource string `yaml:"resource"`
	// A pointer distinguishes an explicit false from an omitted or null choice.
	Persist *bool  `yaml:"persist"`
	ID      string `yaml:"id,omitempty"`
	// IDVariable names a live run's input variable that holds the ID, for an
	// object that the caller creates before the run, whose ID the journey
	// can't spell as a literal. A pointer tells an explicit empty name, which
	// is rejected, from an omitted one.
	IDVariable          *string  `yaml:"id_variable,omitempty"`
	Verify              bool     `yaml:"verify,omitempty"`
	Ignore              []string `yaml:"ignore,omitempty"`
	IdentifierAttribute string   `yaml:"identifier_attribute,omitempty"`
}

func (s step) validateImport(hasPriorState bool) error {
	if s.Import == nil {
		return nil
	}
	if strings.TrimSpace(s.Import.Resource) == "" {
		return fmt.Errorf("import.resource is required")
	}
	if s.Import.Persist == nil {
		return fmt.Errorf("import.persist is required; set true to retain imported state or false to discard it")
	}
	if err := s.Import.validateID(hasPriorState); err != nil {
		return err
	}
	if s.Import.Verify && (*s.Import.Persist || !hasPriorState) {
		return fmt.Errorf("import.verify requires persist: false and prior state to compare against; check persistent imports in a following step")
	}
	if s.PlanOnly || s.Plan != nil || s.State != nil {
		return fmt.Errorf("import cannot be combined with plan_only, plan or state; check persistent imports in a following step or use import.verify with persist: false")
	}
	if !s.Import.Verify && (len(s.Import.Ignore) != 0 || s.Import.IdentifierAttribute != "") {
		return fmt.Errorf("import.ignore and import.identifier_attribute require import.verify: true")
	}
	if s.Import.Verify && s.ExpectError != nil {
		return fmt.Errorf("import.verify cannot be combined with expect_error")
	}
	for _, prefix := range s.Import.Ignore {
		if strings.TrimSpace(prefix) == "" {
			return fmt.Errorf("import.ignore must contain nonempty attribute prefixes")
		}
	}
	return nil
}

func (i importStep) validateID(hasPriorState bool) error {
	if i.IDVariable != nil {
		// Even a blank id conflicts, since resolving id_variable would replace it.
		if i.ID != "" {
			return fmt.Errorf("set import.id or import.id_variable, not both")
		}
		if !hclsyntax.ValidIdentifier(*i.IDVariable) {
			return fmt.Errorf("import.id_variable %q is not a Terraform variable name", *i.IDVariable)
		}
		return nil
	}
	if strings.TrimSpace(i.ID) == "" && (*i.Persist || !hasPriorState) {
		return fmt.Errorf("import.id is required for persistent imports or when no prior state exists, or import.id_variable in a live run")
	}
	return nil
}

// rejectImportIDVariables fails a replay or recording, which passes Terraform
// no input variables, so an import.id_variable could never resolve there.
func (d *testDefinition) rejectImportIDVariables() error {
	for i, s := range d.Steps {
		if s.Import != nil && s.Import.IDVariable != nil {
			return fmt.Errorf("%s: import.id_variable needs a live run's variables; replay and recording pass none, so set import.id", stepLabel(i, s.Name))
		}
	}
	return nil
}

// resolveImportIDs sets each import.id_variable step's ID before any request,
// so a missing or unusable value fails the run before Terraform starts. The
// value is the run's variable, else the TF_VAR_ environment variable that
// lookupEnv finds, which Terraform reads with lower precedence too.
func (d *testDefinition) resolveImportIDs(variables testconfig.Variables, lookupEnv func(string) (string, bool)) error {
	for i, s := range d.Steps {
		if s.Import == nil || s.Import.IDVariable == nil {
			continue
		}
		label, name := stepLabel(i, s.Name), *s.Import.IDVariable
		id, err := importIDVariable(variables, lookupEnv, name)
		if err != nil {
			return fmt.Errorf("%s: %w", label, err)
		}
		if strings.TrimSpace(id) == "" {
			return fmt.Errorf("%s: import.id_variable %s is empty", label, name)
		}
		// Terraform gets the ID as a process argument, which can't hold a NUL.
		if strings.ContainsRune(id, 0) {
			return fmt.Errorf("%s: import.id_variable %s holds a NUL", label, name)
		}
		s.Import.ID = id
	}
	return nil
}

func importIDVariable(variables testconfig.Variables, lookupEnv func(string) (string, bool), name string) (string, error) {
	variable, set := variables[name]
	if !set {
		if id, set := lookupEnv("TF_VAR_" + name); set {
			return id, nil
		}
		return "", fmt.Errorf("import.id_variable names %s, which neither the run's variables nor TF_VAR_%s set", name, name)
	}
	// Variables don't expose their values, so read a string one back from its JSON.
	raw, err := json.Marshal(variable)
	if err != nil {
		return "", fmt.Errorf("import.id_variable %s: %w", name, err)
	}
	var id string
	if json.Unmarshal(raw, &id) != nil {
		return "", fmt.Errorf("import.id_variable %s must be a string variable", name)
	}
	return id, nil
}

// configureImport delegates CLI execution to HashiCorp. Persist selects the
// journey's working directory; false selects a separate directory whose imported
// state is discarded without replacing the journey's state.
func configureImport(native *resource.TestStep, definition importStep, handler stepHTTP) error {
	// Native import installs raw configuration without the normal apply-time
	// provider-requirements injection, so supply the canonical provider address.
	hcl, err := checkpointConfig(native.Config)
	if err != nil {
		return err
	}
	native.Config = hcl
	native.ImportState = true
	native.ImportStatePersist = *definition.Persist
	native.ResourceName = definition.Resource
	native.ImportStateId = definition.ID
	native.ImportStateVerify = definition.Verify
	native.ImportStateVerifyIgnore = definition.Ignore
	native.ImportStateVerifyIdentifierAttribute = definition.IdentifierAttribute
	// Import steps do not invoke PostApplyFunc. Verify before HashiCorp checks
	// imported state so unused fixtures fail within the import step itself.
	native.PostApplyFunc = nil
	native.ImportStateCheck = func(_ []*terraform.InstanceState) error {
		return handler.Verify()
	}
	return nil
}
