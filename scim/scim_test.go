package scim

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
)

// TestAddEntitlementsToSchemaAcceptsAnyCombination checks the schema shared by databricks_user,
// databricks_group, databricks_service_principal and databricks_entitlements: workspace_consume,
// workspace_access and databricks_sql_access are valid alone and in any combination.
func TestAddEntitlementsToSchemaAcceptsAnyCombination(t *testing.T) {
	s := map[string]*schema.Schema{}
	AddEntitlementsToSchema(s)
	resource := &schema.Resource{Schema: s}
	for mask := 0; mask < 8; mask++ {
		config := map[string]any{
			"workspace_consume":     mask&1 != 0,
			"workspace_access":      mask&2 != 0,
			"databricks_sql_access": mask&4 != 0,
		}
		t.Run(fmt.Sprintf("%v", config), func(t *testing.T) {
			diags := resource.Validate(terraform.NewResourceConfigRaw(config))
			assert.False(t, diags.HasError(), "%v", diags)
		})
	}
}
