package terraformtest

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclwrite"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// seedInitialCheckpoint uses HashiCorp's directory-copy API to restore the
// original state before the first step. Only that step gets the checkpoint;
// later steps and destroy must see the state produced by preceding operations.
func seedInitialCheckpoint(t *testing.T, definition *testDefinition, testCase *resource.TestCase) {
	t.Helper()
	for i, s := range definition.Steps {
		if _, err := checkpointConfig(s.Config); err != nil {
			t.Fatalf("%s: %v", stepLabel(i, s.Name), err)
		}
	}
	directory := t.TempDir()
	if err := os.WriteFile(filepath.Join(directory, "terraform.tfstate"), definition.checkpoint, 0600); err != nil {
		t.Fatal(err)
	}
	first := &testCase.Steps[0]
	hcl, err := checkpointConfig(first.Config)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(directory, "main.tf"), []byte(hcl), 0600); err != nil {
		t.Fatal(err)
	}
	first.Config = ""
	first.ConfigDirectory = config.StaticDirectory(directory)
	if first.ImportState && !first.ImportStatePersist {
		excludeCheckpointFromImport(first, directory)
	}
	useStepProviderFactories(testCase)
}

// ConfigDirectory expects complete provider requirements, unlike Config where
// HashiCorp supplies them. Keep the same default without duplicating an author's
// explicit terraform block or modifying any checkpoint contents.
func checkpointConfig(source string) (string, error) {
	file, diagnostics := hclwrite.ParseConfig([]byte(source), "config.tf", hcl.InitialPos)
	if diagnostics.HasErrors() {
		return "", fmt.Errorf("directory step configuration: %s", diagnostics.Error())
	}
	hasTerraformBlock := false
	for _, block := range file.Body().Blocks() {
		if block.Type() == "terraform" {
			hasTerraformBlock = true
			for _, setting := range block.Body().Blocks() {
				if setting.Type() == "backend" || setting.Type() == "cloud" {
					return "", fmt.Errorf("initial_state requires the default local backend; backend and cloud blocks are not supported")
				}
			}
		}
	}
	if hasTerraformBlock {
		return source, nil
	}
	return providerRequirements("") + source, nil
}

// providerRequirements is the terraform block that checkpointConfig adds. A
// released provider replaces it with one that pins its version, since Terraform
// otherwise installs the newest version that it can find.
func providerRequirements(version string) string {
	requirement := `source = "databricks/databricks"`
	if version != "" {
		requirement += fmt.Sprintf(", version = %q", version)
	}
	return "terraform {\n  required_providers {\n    databricks = { " + requirement + " }\n  }\n}\n"
}

// excludeCheckpointFromImport removes only the staged copy after HashiCorp has
// loaded it into the lifecycle directory. Otherwise the fresh import directory
// would inherit that same state and reject an already-managed resource address.
func excludeCheckpointFromImport(first *resource.TestStep, directory string) {
	first.ImportStateIdFunc = func(state *terraform.State) (string, error) {
		if err := os.Remove(filepath.Join(directory, "terraform.tfstate")); err != nil {
			return "", err
		}
		if first.ImportStateId != "" {
			return first.ImportStateId, nil
		}
		target := state.RootModule().Resources[first.ResourceName]
		if target == nil || target.Primary == nil {
			return "", fmt.Errorf("import resource %s not found in initial_state", first.ResourceName)
		}
		return target.Primary.ID, nil
	}
}
