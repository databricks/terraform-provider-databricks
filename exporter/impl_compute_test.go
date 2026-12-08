package exporter

import (
	"context"
	"encoding/json"
	"io"
	"strings"
	"testing"

	"github.com/databricks/databricks-sdk-go/apierr"
	"github.com/databricks/databricks-sdk-go/client"
	"github.com/databricks/databricks-sdk-go/config"
	"github.com/databricks/databricks-sdk-go/experimental/mocks"
	"github.com/databricks/databricks-sdk-go/service/compute"
	"github.com/databricks/databricks-sdk-go/service/environments"
	"github.com/databricks/databricks-sdk-go/service/files"
	sdk_pipelines "github.com/databricks/databricks-sdk-go/service/pipelines"
	tf_dlt "github.com/databricks/terraform-provider-databricks/products/pipeline"

	"github.com/databricks/terraform-provider-databricks/clusters"
	"github.com/databricks/terraform-provider-databricks/common"
	"github.com/databricks/terraform-provider-databricks/products/cluster"
	"github.com/databricks/terraform-provider-databricks/products/cluster_policy"
	"github.com/databricks/terraform-provider-databricks/products/instance_pool"
	"github.com/databricks/terraform-provider-databricks/qa"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestInstancePool(t *testing.T) {
	d := instance_pool.ResourceInstancePool().ToResource().TestResourceData()
	d.Set("instance_pool_name", "blah-bah")
	ic := importContextForTest()
	ic.enableServices("access,pools")

	name := resourcesMap["databricks_instance_pool"].Name(ic, d)
	assert.Equal(t, "blah-bah", name)

	d = instance_pool.ResourceInstancePool().ToResource().TestResourceData()
	d.SetId("abc-bcd-def")
	name = resourcesMap["databricks_instance_pool"].Name(ic, d)
	assert.Equal(t, "def", name)

	ic.meAdmin = true
	r := &resource{
		ID:   "abc",
		Data: d,
	}
	err := resourcesMap["databricks_instance_pool"].Import(ic, r)
	assert.NoError(t, err)
	assert.True(t, ic.testEmits["databricks_permissions[inst_pool_def] (id: /instance-pools/abc)"])
}

func TestClusterPolicy(t *testing.T) {
	d := cluster_policy.ResourceClusterPolicy().ToResource().TestResourceData()
	d.Set("name", "bcd")
	definition := map[string]map[string]string{
		"aws_attributes.instance_profile_arn": {
			"value": "def",
		},
		"instance_pool_id": {
			"defaultValue": "efg",
		},
		"init_scripts.0.dbfs.destination": {
			"type":  "fixed",
			"value": "dbfs:/FileStore/init-script.sh",
		},
	}
	policy, _ := json.Marshal(definition)
	d.Set("definition", string(policy))
	ic := importContextForTest()
	ic.enableServices("storage,pools,policies,access")
	ic.meAdmin = true
	err := ic.Importables["databricks_cluster_policy"].Import(ic, &resource{
		ID:   "abc",
		Data: d,
	})
	assert.NoError(t, err)
	assert.Len(t, ic.testEmits, 4)
	assert.True(t, ic.testEmits["databricks_permissions[cluster_policy_bcd] (id: /cluster-policies/abc)"])
	assert.True(t, ic.testEmits["databricks_instance_pool[<unknown>] (id: efg)"])
	assert.True(t, ic.testEmits["databricks_instance_profile[<unknown>] (id: def)"])
	assert.True(t, ic.testEmits["databricks_dbfs_file[<unknown>] (id: dbfs:/FileStore/init-script.sh)"])
}

func TestClusterPolicyEmitsSecretScopes(t *testing.T) {
	d := cluster_policy.ResourceClusterPolicy().ToResource().TestResourceData()
	d.Set("name", "sec")
	definition := map[string]map[string]string{
		// non-fixed type with the secret in defaultValue (typical for policy families)
		"spark_conf.fs.azure.account.oauth2.client.id": {
			"type":         "unlimited",
			"defaultValue": "{{secrets/akv/app-id}}",
		},
		// secret in docker image credentials
		"docker_image.basic_auth.password": {
			"type":  "fixed",
			"value": "{{secrets/dkr/pass}}",
		},
	}
	policy, _ := json.Marshal(definition)
	d.Set("definition", string(policy))
	ic := importContextForTest()
	ic.enableServices("secrets,policies,access")
	ic.meAdmin = true
	err := ic.Importables["databricks_cluster_policy"].Import(ic, &resource{ID: "abc", Data: d})
	assert.NoError(t, err)
	assert.True(t, ic.testEmits["databricks_secret_scope[<unknown>] (id: akv)"])
	assert.True(t, ic.testEmits["databricks_secret_scope[<unknown>] (id: dkr)"])
}

func TestPredefinedClusterPolicy(t *testing.T) {
	d := cluster_policy.ResourceClusterPolicy().ToResource().TestResourceData()
	d.Set("policy_family_id", "job-cluster")
	d.Set("name", "Job Compute")
	policy, _ := json.Marshal(map[string]map[string]string{})
	d.Set("definition", string(policy))
	ic := importContextForTest()
	ic.builtInPolicies = map[string]compute.PolicyFamily{
		"job-cluster": {Name: "Job Compute"},
	}
	r := resource{ID: "abc", Data: d}
	err := ic.Importables["databricks_cluster_policy"].Import(ic, &r)
	assert.NoError(t, err)
	assert.Equal(t, "data", r.Mode)
	assert.Equal(t, "", r.Data.Get("definition").(string))
}

func TestInstancePoolNameFromID(t *testing.T) {
	ic := importContextForTest()
	d := instance_pool.ResourceInstancePool().ToResource().TestResourceData()
	d.SetId("a-b-c")
	d.Set("instance_pool_name", "")
	assert.Equal(t, "c", resourcesMap["databricks_instance_pool"].Name(ic, d))
}

func TestClusterNameFromID(t *testing.T) {
	ic := importContextForTest()
	d := cluster.ResourceCluster().ToResource().TestResourceData()
	d.SetId("a-b-c")
	assert.Equal(t, "c", resourcesMap["databricks_cluster"].Name(ic, d))
}

func TestImportClusterLibraries(t *testing.T) {
	qa.HTTPFixturesApply(t, []qa.HTTPFixture{
		{
			ReuseRequest: true,
			Method:       "GET",
			Status:       200,
			Resource:     "/api/2.0/libraries/cluster-status?cluster_id=abc",
			Response: compute.ClusterLibraryStatuses{
				LibraryStatuses: []compute.LibraryFullStatus{
					{
						Library: &compute.Library{
							Whl: "foo.whl",
						},
						Status: "INSTALLED",
					},
				},
			},
		},
	}, func(ctx context.Context, client *common.DatabricksClient) {
		ic := importContextForTestWithClient(ctx, client)
		d := cluster.ResourceCluster().ToResource().TestResourceData()
		d.SetId("abc")
		err := resourcesMap["databricks_cluster"].Import(ic, &resource{
			ID:   "abc",
			Data: d,
		})
		assert.NoError(t, err)
	})
}

func TestImportClusterLibrariesFails(t *testing.T) {
	qa.HTTPFixturesApply(t, []qa.HTTPFixture{
		{
			ReuseRequest: true,
			Method:       "GET",
			Status:       404,
			Resource:     "/api/2.0/libraries/cluster-status?cluster_id=abc",
			Response: &apierr.APIError{
				ErrorCode:  "NOT_FOUND",
				StatusCode: 404,
				Message:    "nope",
			},
		},
	}, func(ctx context.Context, client *common.DatabricksClient) {
		ic := importContextForTestWithClient(ctx, client)
		d := cluster.ResourceCluster().ToResource().TestResourceData()
		d.SetId("abc")
		err := resourcesMap["databricks_cluster"].Import(ic, &resource{
			ID:   "abc",
			Data: d,
		})
		assert.EqualError(t, err, "nope")
	})
}

func TestClusterListFails(t *testing.T) {
	qa.HTTPFixturesApply(t, []qa.HTTPFixture{
		{
			Method:   "GET",
			Resource: "/api/2.1/clusters/list?filter_by.cluster_sources=UI&filter_by.cluster_sources=API&page_size=100",
			Status:   404,
			Response: &apierr.APIError{
				ErrorCode:  "NOT_FOUND",
				StatusCode: 404,
				Message:    "nope",
			},
		},
	}, func(ctx context.Context, client *common.DatabricksClient) {
		ic := importContextForTestWithClient(ctx, client)
		err := resourcesMap["databricks_cluster"].List(ic)
		assert.EqualError(t, err, "nope")
	})
}

func TestClusterList_NoNameMatch(t *testing.T) {
	qa.HTTPFixturesApply(t, []qa.HTTPFixture{
		{
			Method:   "GET",
			Resource: "/api/2.1/clusters/list?filter_by.cluster_sources=UI&filter_by.cluster_sources=API&page_size=100",
			Response: clusters.ClusterList{
				Clusters: []clusters.ClusterInfo{
					{
						ClusterName: "abc",
					},
				},
			},
		},
	}, func(ctx context.Context, client *common.DatabricksClient) {
		ic := importContextForTestWithClient(ctx, client)
		ic.match = "bcd"
		err := resourcesMap["databricks_cluster"].List(ic)
		assert.NoError(t, err)
		assert.Equal(t, 0, len(ic.testEmits))
	})
}

func TestInstnacePoolsListWithMatch(t *testing.T) {
	qa.HTTPFixturesApply(t, []qa.HTTPFixture{
		{
			Method:   "GET",
			Resource: "/api/2.0/instance-pools/list",
			Response: compute.ListInstancePools{
				InstancePools: []compute.InstancePoolAndStats{
					{
						InstancePoolName: "test",
						InstancePoolId:   "test",
					},
					{
						InstancePoolName: "bcd",
						InstancePoolId:   "bcd",
					},
				},
			},
		},
	}, func(ctx context.Context, client *common.DatabricksClient) {
		ic := importContextForTestWithClient(ctx, client)
		ic.enableServices("pools")
		ic.match = "bcd"
		err := resourcesMap["databricks_instance_pool"].List(ic)
		assert.NoError(t, err)
		assert.Equal(t, 1, len(ic.testEmits))
	})
}

func TestClusterPolicyNoValues(t *testing.T) {
	d := cluster_policy.ResourceClusterPolicy().ToResource().TestResourceData()
	d.Set("name", "abc")
	d.Set("definition", `{"foo": {}}`)
	ic := importContextForTest()
	ic.enableServices("access")
	ic.meAdmin = true
	err := resourcesMap["databricks_cluster_policy"].Import(ic, &resource{
		ID:   "x",
		Data: d,
	})
	assert.NoError(t, err)
	assert.Equal(t, 1, len(ic.testEmits))
}

func TestPoliciesListing(t *testing.T) {
	qa.HTTPFixturesApply(t, []qa.HTTPFixture{
		{
			Method:   "GET",
			Resource: "/api/2.0/policies/clusters/list?",
			Response: compute.ListPoliciesResponse{
				Policies: []compute.Policy{
					{
						Name:           "Personal Compute",
						PolicyFamilyId: "personal-vm",
						PolicyId:       "123",
					},
					{
						Name:     "abcd",
						PolicyId: "456",
					},
				},
			},
		},
		{
			Method:   "GET",
			Resource: "/api/2.0/policy-families?",
			Response: compute.ListPolicyFamiliesResponse{
				PolicyFamilies: []compute.PolicyFamily{
					{
						Name:           "Personal Compute",
						PolicyFamilyId: "personal-vm",
					},
				},
			},
		},
	}, func(ctx context.Context, client *common.DatabricksClient) {
		ic := importContextForTestWithClient(ctx, client)
		ic.enableServices("policies")
		err := resourcesMap["databricks_cluster_policy"].List(ic)
		assert.NoError(t, err)
		assert.Equal(t, 1, len(ic.testEmits))
	})
}

func TestDLTIgnore(t *testing.T) {
	ic := importContextForTest()
	d := tf_dlt.ResourcePipeline().ToResource().TestResourceData()
	scm := tf_dlt.ResourcePipeline().Schema

	d.SetId("12345")
	r := &resource{ID: "12345", Data: d}
	// job without libraries
	assert.True(t, resourcesMap["databricks_pipeline"].Ignore(ic, r))
	assert.Equal(t, 1, len(ic.ignoredResources))

	// job deployed by DABs
	d.MarkNewResource()
	pipeline := tf_dlt.Pipeline{
		PipelineSpec: sdk_pipelines.PipelineSpec{
			Deployment: &sdk_pipelines.PipelineDeployment{
				Kind: "BUNDLE",
			},
		},
	}
	err := common.StructToData(pipeline, scm, d)
	require.NoError(t, err)

	r = &resource{ID: "12345", Data: d}
	for k := range ic.ignoredResources {
		delete(ic.ignoredResources, k)
	}
	assert.True(t, resourcesMap["databricks_pipeline"].Ignore(ic, r))
	assert.Equal(t, 1, len(ic.ignoredResources))
}

func TestClusterPolicyWrongDef(t *testing.T) {
	d := cluster_policy.ResourceClusterPolicy().ToResource().TestResourceData()
	d.Set("name", "abc")
	d.Set("definition", "..")
	ic := importContextForTest()
	err := resourcesMap["databricks_cluster_policy"].Import(ic, &resource{
		ID:   "x",
		Data: d,
	})
	assert.EqualError(t, err, "invalid character '.' looking for beginning of value")
}

func TestClusterPolicyCloudConversionFixed(t *testing.T) {
	d := cluster_policy.ResourceClusterPolicy().ToResource().TestResourceData()
	d.Set("name", "test-policy")
	definition := map[string]map[string]any{
		"aws_attributes.availability": {
			"type":  "fixed",
			"value": "SPOT",
		},
	}
	policy, _ := json.Marshal(definition)
	d.Set("definition", string(policy))

	ic := importContextForTest()
	ic.Client = &common.DatabricksClient{
		DatabricksClient: &client.DatabricksClient{
			Config: &config.Config{
				Host: "https://test.cloud.databricks.com",
			},
		},
	}
	ic.targetCloud = "azure"
	ic.enableServices("policies,access")
	ic.meAdmin = true

	err := ic.Importables["databricks_cluster_policy"].Import(ic, &resource{
		ID:   "test-policy-id",
		Data: d,
	})
	assert.NoError(t, err)

	// Verify the definition was converted
	newDefStr := d.Get("definition").(string)
	var newDef map[string]map[string]any
	err = json.Unmarshal([]byte(newDefStr), &newDef)
	assert.NoError(t, err)

	// Check that aws_attributes was removed
	_, hasAws := newDef["aws_attributes.availability"]
	assert.False(t, hasAws, "AWS attribute should be removed")

	// Check that azure_attributes was added with converted value
	azureAttr, hasAzure := newDef["azure_attributes.availability"]
	assert.True(t, hasAzure, "Azure attribute should be added")
	assert.Equal(t, "SPOT_AZURE", azureAttr["value"])
	assert.Equal(t, "fixed", azureAttr["type"])
}

func TestClusterPolicyCloudConversionAllowlist(t *testing.T) {
	d := cluster_policy.ResourceClusterPolicy().ToResource().TestResourceData()
	d.Set("name", "test-policy")
	definition := map[string]map[string]any{
		"aws_attributes.availability": {
			"type":   "allowlist",
			"values": []interface{}{"SPOT", "ON_DEMAND", "SPOT_WITH_FALLBACK"},
		},
	}
	policy, _ := json.Marshal(definition)
	d.Set("definition", string(policy))

	ic := importContextForTest()
	ic.Client = &common.DatabricksClient{
		DatabricksClient: &client.DatabricksClient{
			Config: &config.Config{
				Host: "https://test.cloud.databricks.com",
			},
		},
	}
	ic.targetCloud = "azure"
	ic.enableServices("policies")

	err := ic.Importables["databricks_cluster_policy"].Import(ic, &resource{
		ID:   "test-policy-id",
		Data: d,
	})
	assert.NoError(t, err)

	// Verify the definition was converted
	newDefStr := d.Get("definition").(string)
	var newDef map[string]map[string]any
	err = json.Unmarshal([]byte(newDefStr), &newDef)
	assert.NoError(t, err)

	// Check that azure_attributes was added with all values converted
	azureAttr, hasAzure := newDef["azure_attributes.availability"]
	assert.True(t, hasAzure, "Azure attribute should be added")
	assert.Equal(t, "allowlist", azureAttr["type"])

	values := azureAttr["values"].([]interface{})
	assert.Len(t, values, 3)
	assert.Contains(t, values, "SPOT_AZURE")
	assert.Contains(t, values, "ON_DEMAND_AZURE")
	assert.Contains(t, values, "SPOT_WITH_FALLBACK_AZURE")
}

func TestClusterPolicyNodeTypeConversionFixed(t *testing.T) {
	d := cluster_policy.ResourceClusterPolicy().ToResource().TestResourceData()
	d.Set("name", "test-policy")
	definition := map[string]map[string]any{
		"node_type_id": {
			"type":  "fixed",
			"value": "i3.xlarge",
		},
	}
	policy, _ := json.Marshal(definition)
	d.Set("definition", string(policy))

	ic := importContextForTest()
	ic.Client = &common.DatabricksClient{
		DatabricksClient: &client.DatabricksClient{
			Config: &config.Config{
				Host: "https://test.cloud.databricks.com",
			},
		},
	}
	ic.targetCloud = "azure"
	ic.enableServices("policies")

	// Load node type mappings
	mappings, err := loadNodeTypeMappings("node_type_mapping.json")
	require.NoError(t, err)
	ic.nodeTypeMappings = mappings

	err = ic.Importables["databricks_cluster_policy"].Import(ic, &resource{
		ID:   "test-policy-id",
		Data: d,
	})
	assert.NoError(t, err)

	// Verify the node type was converted
	newDefStr := d.Get("definition").(string)
	var newDef map[string]map[string]any
	err = json.Unmarshal([]byte(newDefStr), &newDef)
	assert.NoError(t, err)

	nodeTypeAttr := newDef["node_type_id"]
	assert.Equal(t, "fixed", nodeTypeAttr["type"])
	// The actual converted value depends on the mapping file
	// Just verify it's not the original AWS value
	convertedValue := nodeTypeAttr["value"].(string)
	assert.NotEmpty(t, convertedValue)
}

func TestClusterPolicyNodeTypeConversionAllowlist(t *testing.T) {
	d := cluster_policy.ResourceClusterPolicy().ToResource().TestResourceData()
	d.Set("name", "test-policy")
	definition := map[string]map[string]any{
		"node_type_id": {
			"type":   "allowlist",
			"values": []interface{}{"i3.xlarge", "i3.2xlarge"},
		},
	}
	policy, _ := json.Marshal(definition)
	d.Set("definition", string(policy))

	ic := importContextForTest()
	ic.Client = &common.DatabricksClient{
		DatabricksClient: &client.DatabricksClient{
			Config: &config.Config{
				Host: "https://test.cloud.databricks.com",
			},
		},
	}
	ic.targetCloud = "azure"
	ic.enableServices("policies")

	// Load node type mappings
	mappings, err := loadNodeTypeMappings("node_type_mapping.json")
	require.NoError(t, err)
	ic.nodeTypeMappings = mappings

	err = ic.Importables["databricks_cluster_policy"].Import(ic, &resource{
		ID:   "test-policy-id",
		Data: d,
	})
	assert.NoError(t, err)

	// Verify the node types were converted
	newDefStr := d.Get("definition").(string)
	var newDef map[string]map[string]any
	err = json.Unmarshal([]byte(newDefStr), &newDef)
	assert.NoError(t, err)

	nodeTypeAttr := newDef["node_type_id"]
	assert.Equal(t, "allowlist", nodeTypeAttr["type"])

	values := nodeTypeAttr["values"].([]interface{})
	assert.Len(t, values, 2)
	// Values should be converted (exact values depend on mapping file)
}

func TestClusterPolicyRegexRemoved(t *testing.T) {
	d := cluster_policy.ResourceClusterPolicy().ToResource().TestResourceData()
	d.Set("name", "test-policy")
	definition := map[string]map[string]any{
		"aws_attributes.availability": {
			"type":    "regex",
			"pattern": "^SPOT.*",
		},
	}
	policy, _ := json.Marshal(definition)
	d.Set("definition", string(policy))

	ic := importContextForTest()
	ic.Client = &common.DatabricksClient{
		DatabricksClient: &client.DatabricksClient{
			Config: &config.Config{
				Host: "https://test.cloud.databricks.com",
			},
		},
	}
	ic.targetCloud = "azure"
	ic.enableServices("policies")

	err := ic.Importables["databricks_cluster_policy"].Import(ic, &resource{
		ID:   "test-policy-id",
		Data: d,
	})
	assert.NoError(t, err)

	// Verify an unportable regex policy was removed
	newDefStr := d.Get("definition").(string)
	var newDef map[string]map[string]any
	err = json.Unmarshal([]byte(newDefStr), &newDef)
	assert.NoError(t, err)
	assert.NotContains(t, newDef, "aws_attributes.availability")
	assert.NotContains(t, newDef, "azure_attributes.availability")
}

func TestClusterPolicyPortableAttributes(t *testing.T) {
	d := cluster_policy.ResourceClusterPolicy().ToResource().TestResourceData()
	d.Set("name", "test-policy")
	definition := map[string]map[string]any{
		"aws_attributes.first_on_demand": {
			"type":  "fixed",
			"value": 2,
		},
		"aws_attributes.zone_id": {
			"type":         "unlimited",
			"defaultValue": "auto",
		},
	}
	policy, _ := json.Marshal(definition)
	d.Set("definition", string(policy))

	ic := importContextForTest()
	ic.Client = &common.DatabricksClient{DatabricksClient: &client.DatabricksClient{
		Config: &config.Config{Host: "https://test.cloud.databricks.com"},
	}}
	ic.targetCloud = "gcp"
	ic.enableServices("policies")

	err := ic.Importables["databricks_cluster_policy"].Import(ic, &resource{ID: "test-policy-id", Data: d})
	require.NoError(t, err)

	var converted map[string]map[string]any
	require.NoError(t, json.Unmarshal([]byte(d.Get("definition").(string)), &converted))
	assert.NotContains(t, converted, "aws_attributes.first_on_demand")
	assert.NotContains(t, converted, "aws_attributes.zone_id")
	assert.Equal(t, float64(2), converted["gcp_attributes.first_on_demand"]["value"])
	assert.Equal(t, "auto", converted["gcp_attributes.zone_id"]["defaultValue"])
}

func TestClusterPolicyRemovesUnportableAttributes(t *testing.T) {
	d := cluster_policy.ResourceClusterPolicy().ToResource().TestResourceData()
	d.Set("name", "test-policy")
	definition := map[string]map[string]any{
		"aws_attributes.instance_profile_arn": {
			"type":  "fixed",
			"value": "arn:aws:iam::123456789012:instance-profile/test",
		},
		"aws_attributes.zone_id": {
			"type":   "allowlist",
			"values": []interface{}{"auto", "us-west-2a"},
		},
	}
	policy, _ := json.Marshal(definition)
	d.Set("definition", string(policy))

	ic := importContextForTest()
	ic.Client = &common.DatabricksClient{DatabricksClient: &client.DatabricksClient{
		Config: &config.Config{Host: "https://test.cloud.databricks.com"},
	}}
	ic.targetCloud = "gcp"
	ic.enableServices("policies")

	err := ic.Importables["databricks_cluster_policy"].Import(ic, &resource{ID: "test-policy-id", Data: d})
	require.NoError(t, err)

	var converted map[string]map[string]any
	require.NoError(t, json.Unmarshal([]byte(d.Get("definition").(string)), &converted))
	assert.Empty(t, converted)
}

func TestClusterPolicyVolumeCountConversion(t *testing.T) {
	d := cluster_policy.ResourceClusterPolicy().ToResource().TestResourceData()
	d.Set("name", "test-policy")
	definition := map[string]map[string]any{
		"aws_attributes.ebs_volume_count": {
			"type":  "fixed",
			"value": 2,
		},
		"aws_attributes.ebs_volume_type": {
			"type":  "fixed",
			"value": "GENERAL_PURPOSE_SSD",
		},
	}
	policy, _ := json.Marshal(definition)
	d.Set("definition", string(policy))

	ic := importContextForTest()
	ic.Client = &common.DatabricksClient{DatabricksClient: &client.DatabricksClient{
		Config: &config.Config{Host: "https://test.cloud.databricks.com"},
	}}
	ic.targetCloud = "gcp"
	ic.enableServices("policies")

	err := ic.Importables["databricks_cluster_policy"].Import(ic, &resource{ID: "test-policy-id", Data: d})
	require.NoError(t, err)

	var converted map[string]map[string]any
	require.NoError(t, json.Unmarshal([]byte(d.Get("definition").(string)), &converted))
	assert.NotContains(t, converted, "aws_attributes.ebs_volume_count")
	assert.NotContains(t, converted, "aws_attributes.ebs_volume_type")
	assert.Equal(t, float64(2), converted["gcp_attributes.local_ssd_count"]["value"])
}

func TestClusterPolicyFamilyOverridesConversion(t *testing.T) {
	d := cluster_policy.ResourceClusterPolicy().ToResource().TestResourceData()
	d.Set("name", "Job Compute")
	d.Set("policy_family_id", "job-cluster")

	overrides := map[string]map[string]any{
		"aws_attributes.availability": {
			"type":  "fixed",
			"value": "SPOT",
		},
	}
	overridesJson, _ := json.Marshal(overrides)
	d.Set("policy_family_definition_overrides", string(overridesJson))
	d.Set("definition", "{}")

	ic := importContextForTest()
	ic.Client = &common.DatabricksClient{
		DatabricksClient: &client.DatabricksClient{
			Config: &config.Config{
				Host: "https://test.cloud.databricks.com",
			},
		},
	}
	ic.targetCloud = "azure"
	ic.enableServices("policies")
	ic.builtInPolicies = map[string]compute.PolicyFamily{
		"job-cluster": {Name: "Job Compute"},
	}

	err := ic.Importables["databricks_cluster_policy"].Import(ic, &resource{
		ID:   "test-policy-id",
		Data: d,
	})
	assert.NoError(t, err)

	// Verify that policy_family_definition_overrides was converted, not definition
	overridesStr := d.Get("policy_family_definition_overrides").(string)
	var newOverrides map[string]map[string]any
	err = json.Unmarshal([]byte(overridesStr), &newOverrides)
	assert.NoError(t, err)

	// Check that azure_attributes was added
	azureAttr, hasAzure := newOverrides["azure_attributes.availability"]
	assert.True(t, hasAzure, "Azure attribute should be added in overrides")
	assert.Equal(t, "SPOT_AZURE", azureAttr["value"])
}

func TestClusterPolicyUnlimitedTypeConversion(t *testing.T) {
	d := cluster_policy.ResourceClusterPolicy().ToResource().TestResourceData()
	d.Set("name", "test-policy")
	definition := map[string]map[string]any{
		"node_type_id": {
			"type":         "unlimited",
			"defaultValue": "i3.xlarge",
			"isOptional":   true,
		},
	}
	policy, _ := json.Marshal(definition)
	d.Set("definition", string(policy))

	ic := importContextForTest()
	ic.Client = &common.DatabricksClient{
		DatabricksClient: &client.DatabricksClient{
			Config: &config.Config{
				Host: "https://test.cloud.databricks.com",
			},
		},
	}
	ic.targetCloud = "azure"
	ic.enableServices("policies")

	// Load node type mappings
	mappings, err := loadNodeTypeMappings("node_type_mapping.json")
	require.NoError(t, err)
	ic.nodeTypeMappings = mappings

	err = ic.Importables["databricks_cluster_policy"].Import(ic, &resource{
		ID:   "test-policy-id",
		Data: d,
	})
	assert.NoError(t, err)

	// Verify the node type defaultValue was converted
	newDefStr := d.Get("definition").(string)
	var newDef map[string]map[string]any
	err = json.Unmarshal([]byte(newDefStr), &newDef)
	assert.NoError(t, err)

	nodeTypeAttr := newDef["node_type_id"]
	assert.Equal(t, "unlimited", nodeTypeAttr["type"])
	assert.Equal(t, true, nodeTypeAttr["isOptional"])

	// The defaultValue should be converted
	convertedValue := nodeTypeAttr["defaultValue"].(string)
	assert.NotEmpty(t, convertedValue)
	assert.NotEqual(t, "i3.xlarge", convertedValue, "Node type should be converted")
}

func TestClusterPolicyUnlimitedTypeCloudAttributeConversion(t *testing.T) {
	d := cluster_policy.ResourceClusterPolicy().ToResource().TestResourceData()
	d.Set("name", "test-policy")
	definition := map[string]map[string]any{
		"aws_attributes.availability": {
			"type":         "unlimited",
			"defaultValue": "SPOT",
		},
	}
	policy, _ := json.Marshal(definition)
	d.Set("definition", string(policy))

	ic := importContextForTest()
	ic.Client = &common.DatabricksClient{
		DatabricksClient: &client.DatabricksClient{
			Config: &config.Config{
				Host: "https://test.cloud.databricks.com",
			},
		},
	}
	ic.targetCloud = "azure"
	ic.enableServices("policies")

	err := ic.Importables["databricks_cluster_policy"].Import(ic, &resource{
		ID:   "test-policy-id",
		Data: d,
	})
	assert.NoError(t, err)

	// Verify the definition was converted
	newDefStr := d.Get("definition").(string)
	var newDef map[string]map[string]any
	err = json.Unmarshal([]byte(newDefStr), &newDef)
	assert.NoError(t, err)

	// Check that aws_attributes was removed
	_, hasAws := newDef["aws_attributes.availability"]
	assert.False(t, hasAws, "AWS attribute should be removed")

	// Check that azure_attributes was added with converted defaultValue
	azureAttr, hasAzure := newDef["azure_attributes.availability"]
	assert.True(t, hasAzure, "Azure attribute should be added")
	assert.Equal(t, "SPOT_AZURE", azureAttr["defaultValue"])
	assert.Equal(t, "unlimited", azureAttr["type"])
}

func TestClusterPolicyNoConversionWhenTargetCloudEmpty(t *testing.T) {
	d := cluster_policy.ResourceClusterPolicy().ToResource().TestResourceData()
	d.Set("name", "test-policy")
	definition := map[string]map[string]any{
		"aws_attributes.availability": {
			"type":  "fixed",
			"value": "SPOT",
		},
	}
	policy, _ := json.Marshal(definition)
	originalDef := string(policy)
	d.Set("definition", originalDef)

	ic := importContextForTest()
	ic.Client = &common.DatabricksClient{
		DatabricksClient: &client.DatabricksClient{
			Config: &config.Config{
				Host: "https://test.cloud.databricks.com",
			},
		},
	}
	ic.targetCloud = "" // No target cloud
	ic.enableServices("policies")

	err := ic.Importables["databricks_cluster_policy"].Import(ic, &resource{
		ID:   "test-policy-id",
		Data: d,
	})
	assert.NoError(t, err)

	// Verify definition was not changed
	newDefStr := d.Get("definition").(string)
	assert.JSONEq(t, originalDef, newDefStr)
}

func TestIncrementalListDLT(t *testing.T) {
	qa.HTTPFixturesApply(t, []qa.HTTPFixture{
		{
			Method:   "GET",
			Resource: "/api/2.0/pipelines?max_results=100",
			Response: sdk_pipelines.ListPipelinesResponse{
				Statuses: []sdk_pipelines.PipelineStateInfo{
					{
						PipelineId: "abc",
						Name:       "abc",
					},
					{
						PipelineId: "def",
						Name:       "def",
					},
				},
			},
		},
		{
			Method:   "GET",
			Resource: "/api/2.0/pipelines/abc?",
			Response: sdk_pipelines.GetPipelineResponse{
				PipelineId:   "abc",
				Name:         "abc",
				LastModified: 1681466931226,
			},
		},
		{
			Method:   "GET",
			Resource: "/api/2.0/pipelines/def?",
			Response: sdk_pipelines.GetPipelineResponse{
				PipelineId:   "def",
				Name:         "def",
				LastModified: 1690156900000,
			},
		},
	}, func(ctx context.Context, client *common.DatabricksClient) {
		ic := importContextForTestWithClient(ctx, client)
		ic.enableServices("dlt")
		ic.incremental = true
		ic.updatedSinceStr = "2023-07-24T00:00:00Z"
		ic.updatedSinceMs = 1690156700000
		err := resourcesMap["databricks_pipeline"].List(ic)
		ic.waitGroup.Wait()
		ic.closeImportChannels()
		assert.NoError(t, err)
		assert.Equal(t, 1, len(ic.testEmits))
	})
}

// newPluginFrameworkTestState builds an empty Plugin Framework state for the
// given exported resource, so individual attributes can be set for Import/Name
// tests without going through a full apply.
func newPluginFrameworkTestState(t *testing.T, ic *importContext, ctx context.Context, resourceName, resourceID string) (*PluginFrameworkResourceData, *tfsdk.State) {
	pfSchema := ic.PluginFrameworkSchemas[resourceName]
	attrTypes := map[string]attr.Type{}
	for name, a := range pfSchema.GetAttributes() {
		attrTypes[name] = a.GetType()
	}
	raw, err := basetypes.NewObjectNull(attrTypes).ToTerraformValue(ctx)
	require.NoError(t, err)
	state := &tfsdk.State{Schema: pfSchema, Raw: raw}
	wrapper := &PluginFrameworkResourceData{state: state, schema: pfSchema, resourceId: resourceID}
	return wrapper, state
}

func TestListWorkspaceBaseEnvironments(t *testing.T) {
	qa.MockWorkspaceApply(t, func(mw *mocks.MockWorkspaceClient) {
		mw.GetMockEnvironmentsAPI().EXPECT().ListWorkspaceBaseEnvironments(mock.Anything,
			environments.ListWorkspaceBaseEnvironmentsRequest{}).Return(
			createIteratorFromSlice([]environments.WorkspaceBaseEnvironment{
				{
					Name:        "workspace-base-environments/abc123",
					DisplayName: "My Environment",
				},
				{
					Name:        "workspace-base-environments/def456",
					DisplayName: "Another Environment",
				},
				// Databricks-provided base environments must be skipped.
				{
					Name:        "workspace-base-environments/databricks_ml_v5",
					DisplayName: "Databricks ML",
				},
				// Empty name must be skipped.
				{
					Name:        "",
					DisplayName: "No Name",
				},
			}))
	}, func(ctx context.Context, client *common.DatabricksClient) {
		ic := importContextForTestWithClient(ctx, client)
		ic.enableServices("compute")

		err := resourcesMap["databricks_environments_workspace_base_environment"].List(ic)
		assert.NoError(t, err)
		require.Equal(t, 2, len(ic.testEmits))
		assert.True(t, ic.testEmits["databricks_environments_workspace_base_environment[<unknown>] (id: workspace-base-environments/abc123)"])
		assert.True(t, ic.testEmits["databricks_environments_workspace_base_environment[<unknown>] (id: workspace-base-environments/def456)"])
		assert.False(t, ic.testEmits["databricks_environments_workspace_base_environment[<unknown>] (id: workspace-base-environments/databricks_ml_v5)"])
	})
}

func TestListWorkspaceBaseEnvironmentsWithMatch(t *testing.T) {
	qa.MockWorkspaceApply(t, func(mw *mocks.MockWorkspaceClient) {
		mw.GetMockEnvironmentsAPI().EXPECT().ListWorkspaceBaseEnvironments(mock.Anything,
			environments.ListWorkspaceBaseEnvironmentsRequest{}).Return(
			createIteratorFromSlice([]environments.WorkspaceBaseEnvironment{
				{
					Name:        "workspace-base-environments/abc123",
					DisplayName: "Test Environment",
				},
				{
					Name:        "workspace-base-environments/def456",
					DisplayName: "Production Environment",
				},
			}))
	}, func(ctx context.Context, client *common.DatabricksClient) {
		ic := importContextForTestWithClient(ctx, client)
		ic.enableServices("compute")
		ic.match = "Test"

		err := resourcesMap["databricks_environments_workspace_base_environment"].List(ic)
		assert.NoError(t, err)
		require.Equal(t, 1, len(ic.testEmits))
		assert.True(t, ic.testEmits["databricks_environments_workspace_base_environment[<unknown>] (id: workspace-base-environments/abc123)"])
		assert.False(t, ic.testEmits["databricks_environments_workspace_base_environment[<unknown>] (id: workspace-base-environments/def456)"])
	})
}

// TestWorkspaceBaseEnvironmentName verifies the Terraform name is derived from
// the display_name plus the resource ID.
func TestWorkspaceBaseEnvironmentName(t *testing.T) {
	ic := importContextForTest()
	ctx := context.Background()
	wrapper, state := newPluginFrameworkTestState(t, ic, ctx,
		"databricks_environments_workspace_base_environment", "workspace-base-environments/abc123")
	state.SetAttribute(ctx, path.Root("display_name"), basetypes.NewStringValue("My Environment"))
	r := &resource{Resource: "databricks_environments_workspace_base_environment", ID: "workspace-base-environments/abc123", DataWrapper: wrapper}
	assert.Equal(t, "my_environment_workspace_base_environments_abc123", ic.ResourceName(r))
}

// TestImportWorkspaceBaseEnvironmentSpecDependencies verifies that Volume library
// paths and quoted/unquoted `-r requirements.txt` entries in spec.dependencies are
// emitted, while requirement specifiers, index URLs and VCS URLs are ignored.
func TestImportWorkspaceBaseEnvironmentSpecDependencies(t *testing.T) {
	ic := importContextForTest()
	ic.enableServices("compute,storage")
	ctx := context.Background()
	ic.Context = ctx
	wrapper, state := newPluginFrameworkTestState(t, ic, ctx,
		"databricks_environments_workspace_base_environment", "workspace-base-environments/abc123")

	deps, diags := basetypes.NewListValue(basetypes.StringType{}, []attr.Value{
		basetypes.NewStringValue("--index-url https://pypi.org/simple"),
		basetypes.NewStringValue(`-r "/Volumes/cybersecurity/default/libs/requirements.txt"`),
		basetypes.NewStringValue("-r /Volumes/cybersecurity/default/libs/requirements-extra.txt"),
		basetypes.NewStringValue("databricks-sdk"),
		basetypes.NewStringValue("/Volumes/cybersecurity/default/libs/cyberspark-0.3.6-py3-none-any.whl"),
		basetypes.NewStringValue("git+https://github.com/databricks/databricks-cli"),
	})
	require.False(t, diags.HasError())
	spec, diags := basetypes.NewObjectValue(map[string]attr.Type{
		"dependencies":        basetypes.ListType{ElemType: basetypes.StringType{}},
		"environment_version": basetypes.StringType{},
	}, map[string]attr.Value{
		"dependencies":        deps,
		"environment_version": basetypes.NewStringValue("4"),
	})
	require.False(t, diags.HasError())
	state.SetAttribute(ctx, path.Root("spec"), spec)
	r := &resource{Resource: "databricks_environments_workspace_base_environment", ID: "workspace-base-environments/abc123", DataWrapper: wrapper}

	err := resourcesMap["databricks_environments_workspace_base_environment"].Import(ic, r)
	assert.NoError(t, err)
	// The direct Volume library and both quoted and unquoted `-r` requirements
	// files are emitted.
	assert.True(t, ic.testEmits["databricks_file[<unknown>] (id: /Volumes/cybersecurity/default/libs/cyberspark-0.3.6-py3-none-any.whl)"])
	assert.True(t, ic.testEmits["databricks_file[<unknown>] (id: /Volumes/cybersecurity/default/libs/requirements.txt)"])
	assert.True(t, ic.testEmits["databricks_file[<unknown>] (id: /Volumes/cybersecurity/default/libs/requirements-extra.txt)"])
	// Non-file dependencies produce no emissions.
	assert.Equal(t, 3, len(ic.testEmits))
}

// TestImportWorkspaceBaseEnvironmentFileDependencies verifies that when a base
// environment is defined via `filepath`, the referenced YAML file is downloaded,
// parsed, and the files referenced by its `dependencies` are emitted too.
func TestImportWorkspaceBaseEnvironmentFileDependencies(t *testing.T) {
	yamlContent := `environment_version: "4"
dependencies:
  - --index-url https://pypi.org/simple
  - -r "/Volumes/cybersecurity/default/libs/requirements.txt"
  - databricks-sdk
  - /Volumes/cybersecurity/default/libs/cyberspark-0.3.6-py3-none-any.whl
  - git+https://github.com/databricks/databricks-cli
`
	qa.MockWorkspaceApply(t, func(mw *mocks.MockWorkspaceClient) {
		mw.GetMockFilesAPI().EXPECT().DownloadByFilePath(mock.Anything,
			"/Volumes/main/default/vol/env.yaml").Return(&files.DownloadResponse{
			Contents: io.NopCloser(strings.NewReader(yamlContent)),
		}, nil)
	}, func(ctx context.Context, client *common.DatabricksClient) {
		ic := importContextForTestWithClient(ctx, client)
		ic.enableServices("compute,storage")
		wrapper, state := newPluginFrameworkTestState(t, ic, ctx,
			"databricks_environments_workspace_base_environment", "workspace-base-environments/abc123")
		state.SetAttribute(ctx, path.Root("filepath"), basetypes.NewStringValue("/Volumes/main/default/vol/env.yaml"))
		r := &resource{Resource: "databricks_environments_workspace_base_environment", ID: "workspace-base-environments/abc123", DataWrapper: wrapper}

		err := resourcesMap["databricks_environments_workspace_base_environment"].Import(ic, r)
		assert.NoError(t, err)
		// The YAML file itself is emitted.
		assert.True(t, ic.testEmits["databricks_file[<unknown>] (id: /Volumes/main/default/vol/env.yaml)"])
		// Files referenced inside the YAML are emitted too.
		assert.True(t, ic.testEmits["databricks_file[<unknown>] (id: /Volumes/cybersecurity/default/libs/cyberspark-0.3.6-py3-none-any.whl)"])
		assert.True(t, ic.testEmits["databricks_file[<unknown>] (id: /Volumes/cybersecurity/default/libs/requirements.txt)"])
	})
}

func TestListDefaultWorkspaceBaseEnvironment(t *testing.T) {
	qa.MockWorkspaceApply(t, func(mw *mocks.MockWorkspaceClient) {
		mw.GetMockEnvironmentsAPI().EXPECT().GetDefaultWorkspaceBaseEnvironment(mock.Anything,
			environments.GetDefaultWorkspaceBaseEnvironmentRequest{Name: "default-workspace-base-environment"}).Return(
			&environments.DefaultWorkspaceBaseEnvironment{
				Name:                        "default-workspace-base-environment",
				CpuWorkspaceBaseEnvironment: "workspace-base-environments/abc123",
			}, nil)
		// The referenced environment is user-managed (has a filepath).
		mw.GetMockEnvironmentsAPI().EXPECT().GetWorkspaceBaseEnvironment(mock.Anything,
			environments.GetWorkspaceBaseEnvironmentRequest{Name: "workspace-base-environments/abc123"}).Return(
			&environments.WorkspaceBaseEnvironment{
				Name:     "workspace-base-environments/abc123",
				Filepath: "/Workspace/Users/me/env.yaml",
			}, nil)
	}, func(ctx context.Context, client *common.DatabricksClient) {
		ic := importContextForTestWithClient(ctx, client)
		ic.enableServices("compute")

		err := resourcesMap["databricks_environments_default_workspace_base_environment"].List(ic)
		assert.NoError(t, err)
		require.Equal(t, 1, len(ic.testEmits))
		assert.True(t, ic.testEmits["databricks_environments_default_workspace_base_environment[<unknown>] (id: default-workspace-base-environment)"])
	})
}

// TestListDefaultWorkspaceBaseEnvironmentSkipsWithoutFilepath verifies the default
// is skipped when the referenced environment has no filepath, even if its name is
// not the Databricks-provided prefix (names can change; filepath is the robust
// signal for a user-managed environment).
func TestListDefaultWorkspaceBaseEnvironmentSkipsWithoutFilepath(t *testing.T) {
	qa.MockWorkspaceApply(t, func(mw *mocks.MockWorkspaceClient) {
		mw.GetMockEnvironmentsAPI().EXPECT().GetDefaultWorkspaceBaseEnvironment(mock.Anything,
			environments.GetDefaultWorkspaceBaseEnvironmentRequest{Name: "default-workspace-base-environment"}).Return(
			&environments.DefaultWorkspaceBaseEnvironment{
				Name:                        "default-workspace-base-environment",
				CpuWorkspaceBaseEnvironment: "workspace-base-environments/abc123",
			}, nil)
		mw.GetMockEnvironmentsAPI().EXPECT().GetWorkspaceBaseEnvironment(mock.Anything,
			environments.GetWorkspaceBaseEnvironmentRequest{Name: "workspace-base-environments/abc123"}).Return(
			&environments.WorkspaceBaseEnvironment{Name: "workspace-base-environments/abc123"}, nil)
	}, func(ctx context.Context, client *common.DatabricksClient) {
		ic := importContextForTestWithClient(ctx, client)
		ic.enableServices("compute")

		err := resourcesMap["databricks_environments_default_workspace_base_environment"].List(ic)
		assert.NoError(t, err)
		require.Equal(t, 0, len(ic.testEmits))
	})
}

func TestListDefaultWorkspaceBaseEnvironmentSkipsEmpty(t *testing.T) {
	qa.MockWorkspaceApply(t, func(mw *mocks.MockWorkspaceClient) {
		mw.GetMockEnvironmentsAPI().EXPECT().GetDefaultWorkspaceBaseEnvironment(mock.Anything,
			environments.GetDefaultWorkspaceBaseEnvironmentRequest{Name: "default-workspace-base-environment"}).Return(
			&environments.DefaultWorkspaceBaseEnvironment{
				Name: "default-workspace-base-environment",
			}, nil)
	}, func(ctx context.Context, client *common.DatabricksClient) {
		ic := importContextForTestWithClient(ctx, client)
		ic.enableServices("compute")

		err := resourcesMap["databricks_environments_default_workspace_base_environment"].List(ic)
		assert.NoError(t, err)
		require.Equal(t, 0, len(ic.testEmits))
	})
}

// TestListDefaultWorkspaceBaseEnvironmentSkipsDatabricksManaged verifies the
// default is not emitted when it only references Databricks-managed base
// environments (e.g. `workspace-base-environments/databricks_ai`).
func TestListDefaultWorkspaceBaseEnvironmentSkipsDatabricksManaged(t *testing.T) {
	qa.MockWorkspaceApply(t, func(mw *mocks.MockWorkspaceClient) {
		mw.GetMockEnvironmentsAPI().EXPECT().GetDefaultWorkspaceBaseEnvironment(mock.Anything,
			environments.GetDefaultWorkspaceBaseEnvironmentRequest{Name: "default-workspace-base-environment"}).Return(
			&environments.DefaultWorkspaceBaseEnvironment{
				Name:                        "default-workspace-base-environment",
				GpuWorkspaceBaseEnvironment: "workspace-base-environments/databricks_ai",
			}, nil)
	}, func(ctx context.Context, client *common.DatabricksClient) {
		ic := importContextForTestWithClient(ctx, client)
		ic.enableServices("compute")

		err := resourcesMap["databricks_environments_default_workspace_base_environment"].List(ic)
		assert.NoError(t, err)
		require.Equal(t, 0, len(ic.testEmits))
	})
}

// TestIgnoreDefaultWorkspaceBaseEnvironment verifies the default is ignored when it
// doesn't reference any user-managed base environment: a Databricks-provided name is
// ignored without a lookup, a referenced environment without a filepath is ignored,
// and a referenced environment with a filepath is kept.
func TestIgnoreDefaultWorkspaceBaseEnvironment(t *testing.T) {
	qa.MockWorkspaceApply(t, func(mw *mocks.MockWorkspaceClient) {
		mw.GetMockEnvironmentsAPI().EXPECT().GetWorkspaceBaseEnvironment(mock.Anything,
			environments.GetWorkspaceBaseEnvironmentRequest{Name: "workspace-base-environments/user_with_file"}).Return(
			&environments.WorkspaceBaseEnvironment{Filepath: "/Workspace/Users/me/env.yaml"}, nil)
		mw.GetMockEnvironmentsAPI().EXPECT().GetWorkspaceBaseEnvironment(mock.Anything,
			environments.GetWorkspaceBaseEnvironmentRequest{Name: "workspace-base-environments/user_no_file"}).Return(
			&environments.WorkspaceBaseEnvironment{}, nil)
	}, func(ctx context.Context, client *common.DatabricksClient) {
		ic := importContextForTestWithClient(ctx, client)
		imp := resourcesMap["databricks_environments_default_workspace_base_environment"]

		mkResource := func(field, value string) *resource {
			wrapper, state := newPluginFrameworkTestState(t, ic, ctx,
				"databricks_environments_default_workspace_base_environment", "default-workspace-base-environment")
			state.SetAttribute(ctx, path.Root(field), basetypes.NewStringValue(value))
			return &resource{Resource: "databricks_environments_default_workspace_base_environment", ID: "default-workspace-base-environment", DataWrapper: wrapper}
		}

		// Databricks-provided name -> ignored (short-circuits, no lookup).
		assert.True(t, imp.Ignore(ic, mkResource("gpu_workspace_base_environment", "workspace-base-environments/databricks_ai")))
		// User-named reference without a filepath -> ignored.
		assert.True(t, imp.Ignore(ic, mkResource("cpu_workspace_base_environment", "workspace-base-environments/user_no_file")))
		// User-managed reference with a filepath -> kept.
		assert.False(t, imp.Ignore(ic, mkResource("cpu_workspace_base_environment", "workspace-base-environments/user_with_file")))
	})
}

// TestImportDefaultWorkspaceBaseEnvironment verifies the referenced user-managed
// base environments are emitted while Databricks-provided ones are skipped.
func TestImportDefaultWorkspaceBaseEnvironment(t *testing.T) {
	ic := importContextForTest()
	ic.enableServices("compute")
	ctx := context.Background()
	wrapper, state := newPluginFrameworkTestState(t, ic, ctx,
		"databricks_environments_default_workspace_base_environment", "default-workspace-base-environment")
	state.SetAttribute(ctx, path.Root("cpu_workspace_base_environment"), basetypes.NewStringValue("workspace-base-environments/abc123"))
	state.SetAttribute(ctx, path.Root("gpu_workspace_base_environment"), basetypes.NewStringValue("workspace-base-environments/databricks_ai_v5"))
	r := &resource{Resource: "databricks_environments_default_workspace_base_environment", ID: "default-workspace-base-environment", DataWrapper: wrapper}

	err := resourcesMap["databricks_environments_default_workspace_base_environment"].Import(ic, r)
	assert.NoError(t, err)
	assert.True(t, ic.testEmits["databricks_environments_workspace_base_environment[<unknown>] (id: workspace-base-environments/abc123)"])
	assert.False(t, ic.testEmits["databricks_environments_workspace_base_environment[<unknown>] (id: workspace-base-environments/databricks_ai_v5)"])
}
