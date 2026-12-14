package scim

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Ordered as in possibleEntitlements, which ReadEntitlementsFromData follows.
var workspaceEntitlements = []string{
	"databricks-sql-access",
	"workspace-access",
	"workspace-consume",
}

func entitlementsTestResource() *schema.Resource {
	s := map[string]*schema.Schema{}
	AddEntitlementsToSchema(s)
	return &schema.Resource{Schema: s}
}

func TestAddEntitlementsToSchema_WorkspaceConsumeCombinations(t *testing.T) {
	r := entitlementsTestResource()
	// Every subset of the three workspace entitlements, encoded as a bit mask.
	for mask := 1; mask < 1<<len(workspaceEntitlements); mask++ {
		raw := map[string]any{}
		expected := Entitlements{}
		for i, entitlement := range workspaceEntitlements {
			if mask&(1<<i) != 0 {
				raw[entitlementMapping[entitlement]] = true
				expected = append(expected, ComplexValue{Value: entitlement})
			}
		}
		t.Run(fmt.Sprintf("%v", raw), func(t *testing.T) {
			diags := r.Validate(terraform.NewResourceConfigRaw(raw))
			require.False(t, diags.HasError(), "unexpected validation error: %v", diags)

			d := schema.TestResourceDataRaw(t, r.Schema, raw)
			assert.Equal(t, expected, ReadEntitlementsFromData(d))
		})
	}
}

func TestAddEntitlementsToSchema_NoConflicts(t *testing.T) {
	r := entitlementsTestResource()
	for _, entitlement := range workspaceEntitlements {
		field := entitlementMapping[entitlement]
		assert.Empty(t, r.Schema[field].ConflictsWith, field)
	}
}
