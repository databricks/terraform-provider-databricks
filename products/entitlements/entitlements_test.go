package entitlements

import (
	"fmt"
	"strings"
	"testing"

	"github.com/databricks/terraform-provider-databricks/qa"
	"github.com/databricks/terraform-provider-databricks/scim"
)

// entitlementMapping gives the Terraform attribute of each entitlement that the SCIM API knows.
var entitlementMapping = map[string]string{
	"allow-cluster-create":       "allow_cluster_create",
	"allow-instance-pool-create": "allow_instance_pool_create",
	"databricks-sql-access":      "databricks_sql_access",
	"workspace-access":           "workspace_access",
	"workspace-consume":          "workspace_consume",
}

// possibleEntitlements lists the entitlements in the order that the test configurations use.
var possibleEntitlements = []string{
	"allow-cluster-create",
	"allow-instance-pool-create",
	"databricks-sql-access",
	"workspace-access",
	"workspace-consume",
}

type entitlementScenario struct {
	name          string
	create        bool
	initialValues map[string]bool
	values        map[string]bool
	// patchValues are the entitlement values that the PATCH request sends, in order.
	patchValues []string
}

type entitlementEntity struct {
	name     string
	idField  string
	idPrefix string
	endpoint string
}

var entitlementScenarios = []entitlementScenario{
	{
		name:   "add_to_empty",
		values: allEntitlementValues(true),
		patchValues: []string{
			"allow-cluster-create", "allow-instance-pool-create", "databricks-sql-access", "workspace-access",
		},
	},
	{
		name:          "remove_existing",
		initialValues: allEntitlementValues(true),
		values:        allEntitlementValues(false),
		patchValues:   []string{""},
	},
	{
		name:        "set_explicitly_to_false",
		create:      true,
		values:      allEntitlementValues(false),
		patchValues: []string{""},
	},
	{
		name:   "some_true_some_false",
		create: true,
		values: map[string]bool{
			"allow_cluster_create":       false,
			"allow_instance_pool_create": false,
			"databricks_sql_access":      true,
			"workspace_access":           true,
		},
		patchValues: []string{"databricks-sql-access", "workspace-access"},
	},
	{
		name:        "workspace_consume_only",
		create:      true,
		values:      map[string]bool{"workspace_consume": true},
		patchValues: []string{"workspace-consume"},
	},
	{
		name:        "workspace_access_only",
		create:      true,
		values:      map[string]bool{"workspace_access": true},
		patchValues: []string{"workspace-access"},
	},
	{
		name:        "databricks_sql_access_only",
		create:      true,
		values:      map[string]bool{"databricks_sql_access": true},
		patchValues: []string{"databricks-sql-access"},
	},
	{
		name:        "workspace_consume_and_workspace_access",
		create:      true,
		values:      map[string]bool{"workspace_consume": true, "workspace_access": true},
		patchValues: []string{"workspace-access", "workspace-consume"},
	},
	{
		name:        "workspace_consume_and_databricks_sql_access",
		create:      true,
		values:      map[string]bool{"workspace_consume": true, "databricks_sql_access": true},
		patchValues: []string{"databricks-sql-access", "workspace-consume"},
	},
	{
		name:   "workspace_consume_workspace_access_and_databricks_sql_access",
		create: true,
		values: map[string]bool{
			"workspace_consume":     true,
			"workspace_access":      true,
			"databricks_sql_access": true,
		},
		patchValues: []string{"databricks-sql-access", "workspace-access", "workspace-consume"},
	},
}

var entitlementEntities = []entitlementEntity{
	{
		name:     "group",
		idField:  "group_id",
		idPrefix: "group",
		endpoint: "/api/2.0/preview/scim/v2/Groups/abc",
	},
	{
		name:     "user",
		idField:  "user_id",
		idPrefix: "user",
		endpoint: "/api/2.0/preview/scim/v2/Users/abc",
	},
	{
		name:     "service_principal",
		idField:  "service_principal_id",
		idPrefix: "spn",
		endpoint: "/api/2.0/preview/scim/v2/ServicePrincipals/abc",
	},
}

func allEntitlementValues(value bool) map[string]bool {
	return map[string]bool{
		"allow_cluster_create":       value,
		"allow_instance_pool_create": value,
		"databricks_sql_access":      value,
		"workspace_access":           value,
	}
}

func complexValues(values []string) []scim.ComplexValue {
	result := make([]scim.ComplexValue, 0, len(values))
	for _, value := range values {
		result = append(result, scim.ComplexValue{Value: value})
	}
	return result
}

func entitlementHCL(entity entitlementEntity, values map[string]bool) string {
	var hcl strings.Builder
	fmt.Fprintf(&hcl, "%s = \"abc\"\n", entity.idField)
	for _, entitlement := range possibleEntitlements {
		field := entitlementMapping[entitlement]
		if value, ok := values[field]; ok {
			fmt.Fprintf(&hcl, "%s = %t\n", field, value)
		}
	}
	return hcl.String()
}

func entitlementState(entity entitlementEntity, values map[string]bool) map[string]string {
	state := map[string]string{entity.idField: "abc"}
	for field, value := range values {
		state[field] = fmt.Sprintf("%t", value)
	}
	return state
}

func TestResourceEntitlementsLifecycleScenarios(t *testing.T) {
	for _, scenario := range entitlementScenarios {
		for _, entity := range entitlementEntities {
			t.Run(scenario.name+"/"+entity.name, func(t *testing.T) {
				var remoteEntitlements []scim.ComplexValue
				if scenario.patchValues[0] != "" {
					remoteEntitlements = complexValues(scenario.patchValues)
				}
				fixture := qa.ResourceFixture{
					Fixtures: []qa.HTTPFixture{
						{
							Method:   "PATCH",
							Resource: entity.endpoint,
							ExpectedRequest: scim.PatchRequestComplexValue([]scim.PatchOperation{{
								Op: "replace", Path: "entitlements", Value: complexValues(scenario.patchValues),
							}}),
							Response: map[string]any{"id": "abc"},
						},
						{
							Method:   "GET",
							Resource: entity.endpoint + "?attributes=entitlements",
							Response: map[string]any{
								"id":           "abc",
								"entitlements": remoteEntitlements,
							},
						},
					},
					Resource:      ResourceEntitlements(),
					HCL:           entitlementHCL(entity, scenario.values),
					Create:        scenario.create,
					Update:        !scenario.create,
					InstanceState: entitlementState(entity, scenario.initialValues),
				}
				if !scenario.create {
					fixture.ID = entity.idPrefix + "/abc"
				}
				expected := map[string]any{"id": entity.idPrefix + "/abc"}
				for _, field := range entitlementMapping {
					expected[field] = scenario.values[field]
				}
				fixture.ApplyAndExpectData(t, expected)
			})
		}
	}
}
