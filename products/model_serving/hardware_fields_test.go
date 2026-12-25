package model_serving

import (
	"testing"

	"github.com/databricks/databricks-sdk-go/service/serving"
	"github.com/hashicorp/go-cty/cty"
	"github.com/stretchr/testify/assert"

	"github.com/databricks/terraform-provider-databricks/common"
)

// fakeServedEntity has both hardware fields, so these tests cover a compute_type the generated
// serving.ServedEntityInput doesn't have yet.
type fakeServedEntity struct {
	Name            string   `json:"name,omitempty"`
	EntityName      string   `json:"entity_name,omitempty"`
	WorkloadType    string   `json:"workload_type,omitempty"`
	ComputeType     string   `json:"compute_type,omitempty"`
	ForceSendFields []string `json:"-" url:"-"`
}

const null = "<null>"

// rawEntity is a configuration block as written; null leaves an attribute unset.
func rawEntity(name, workloadType, computeType string) cty.Value {
	attr := func(v string) cty.Value {
		if v == null {
			return cty.NullVal(cty.String)
		}
		return cty.StringVal(v)
	}
	return cty.ObjectVal(map[string]cty.Value{
		"name":          attr(name),
		"entity_name":   cty.StringVal("main.default.model"),
		"workload_type": attr(workloadType),
		"compute_type":  attr(computeType),
	})
}

func TestDropUnconfiguredWorkloadTypeOfItems(t *testing.T) {
	for _, tc := range []struct {
		name string
		raw  []cty.Value
		// The request items as built from the plan, which carries the API's last workload_type.
		planned  []fakeServedEntity
		expected []fakeServedEntity
	}{
		{
			name:     "compute_type only drops the planned workload_type",
			raw:      []cty.Value{rawEntity("a", null, "GPU_1xA10")},
			planned:  []fakeServedEntity{{Name: "a", WorkloadType: "GPU_SMALL", ComputeType: "GPU_1xA10", ForceSendFields: []string{"WorkloadType", "Name"}}},
			expected: []fakeServedEntity{{Name: "a", ComputeType: "GPU_1xA10", ForceSendFields: []string{"Name"}}},
		},
		{
			name:     "an empty workload_type is not configured",
			raw:      []cty.Value{rawEntity("a", "", "GPU_1xA10")},
			planned:  []fakeServedEntity{{Name: "a", WorkloadType: "GPU_SMALL", ComputeType: "GPU_1xA10"}},
			expected: []fakeServedEntity{{Name: "a", ComputeType: "GPU_1xA10"}},
		},
		{
			name:     "compute_type with no workload_type on the cloud",
			raw:      []cty.Value{rawEntity("a", null, "GPU_1xA100")},
			planned:  []fakeServedEntity{{Name: "a", ComputeType: "GPU_1xA100"}},
			expected: []fakeServedEntity{{Name: "a", ComputeType: "GPU_1xA100"}},
		},
		{
			// The API rejects a mismatch; dropping workload_type would hide it and leave drift.
			name:     "both configured are sent as planned",
			raw:      []cty.Value{rawEntity("a", "GPU_LARGE", "GPU_1xA10")},
			planned:  []fakeServedEntity{{Name: "a", WorkloadType: "GPU_LARGE", ComputeType: "GPU_1xA10"}},
			expected: []fakeServedEntity{{Name: "a", WorkloadType: "GPU_LARGE", ComputeType: "GPU_1xA10"}},
		},
		{
			name:     "workload_type only is sent as planned",
			raw:      []cty.Value{rawEntity("a", "GPU_SMALL", null)},
			planned:  []fakeServedEntity{{Name: "a", WorkloadType: "GPU_SMALL"}},
			expected: []fakeServedEntity{{Name: "a", WorkloadType: "GPU_SMALL"}},
		},
		{
			name:     "neither is sent as planned",
			raw:      []cty.Value{rawEntity("a", null, null)},
			planned:  []fakeServedEntity{{Name: "a", WorkloadType: "GPU_SMALL"}},
			expected: []fakeServedEntity{{Name: "a", WorkloadType: "GPU_SMALL"}},
		},
		{
			// ignore_changes on compute_type: the plan carries the state's value, set outside Terraform.
			name:     "a planned compute_type the configuration doesn't set keeps the planned values",
			raw:      []cty.Value{rawEntity("a", null, null)},
			planned:  []fakeServedEntity{{Name: "a", WorkloadType: "GPU_MEDIUM", ComputeType: "GPU_1xA10"}},
			expected: []fakeServedEntity{{Name: "a", WorkloadType: "GPU_MEDIUM", ComputeType: "GPU_1xA10"}},
		},
		{
			name:     "a planned compute_type that differs from the configured one keeps the planned values",
			raw:      []cty.Value{rawEntity("a", null, "GPU_1xH100")},
			planned:  []fakeServedEntity{{Name: "a", WorkloadType: "GPU_MEDIUM", ComputeType: "GPU_1xA10"}},
			expected: []fakeServedEntity{{Name: "a", WorkloadType: "GPU_MEDIUM", ComputeType: "GPU_1xA10"}},
		},
		{
			// ignore_changes on the blocks: the plan keeps the state's order while the configuration is reordered.
			name: "a request item pairs with the configuration block of the same name, not the same position",
			raw:  []cty.Value{rawEntity("b", null, "GPU_1xA10"), rawEntity("a", "GPU_SMALL", null)},
			planned: []fakeServedEntity{
				{Name: "a", WorkloadType: "GPU_SMALL"},
				{Name: "b", WorkloadType: "GPU_SMALL", ComputeType: "GPU_1xA10"},
			},
			expected: []fakeServedEntity{
				{Name: "a", WorkloadType: "GPU_SMALL"},
				{Name: "b", ComputeType: "GPU_1xA10"},
			},
		},
		{
			name:     "an unnamed item pairs with the block at its position for the same entity",
			raw:      []cty.Value{rawEntity(null, null, "GPU_1xA10")},
			planned:  []fakeServedEntity{{Name: "a", EntityName: "main.default.model", WorkloadType: "GPU_SMALL", ComputeType: "GPU_1xA10"}},
			expected: []fakeServedEntity{{Name: "a", EntityName: "main.default.model", ComputeType: "GPU_1xA10"}},
		},
		{
			name:     "a request item with no matching configuration block keeps its planned values",
			raw:      []cty.Value{rawEntity("other", null, "GPU_1xA10")},
			planned:  []fakeServedEntity{{Name: "a", WorkloadType: "GPU_SMALL", ComputeType: "GPU_1xA10"}},
			expected: []fakeServedEntity{{Name: "a", WorkloadType: "GPU_SMALL", ComputeType: "GPU_1xA10"}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dropUnconfiguredWorkloadTypeOfItems(tc.raw, tc.planned, "entity_name")
			assert.Equal(t, tc.expected, tc.planned)
		})
	}
}

func TestDropUnconfiguredWorkloadTypeOfItemsWithTheSDKStruct(t *testing.T) {
	entities := []serving.ServedEntityInput{{Name: "a", WorkloadType: "GPU_SMALL"}}
	dropUnconfiguredWorkloadTypeOfItems([]cty.Value{rawEntity("a", null, "GPU_1xT4")}, entities, "entity_name")
	assert.Equal(t, []serving.ServedEntityInput{{Name: "a", WorkloadType: "GPU_SMALL"}}, entities)
}

// The API returns compute_type only if the user set it (AIP-129), so it must not be computed: a computed
// compute_type would keep a value the configuration removed. workload_type stays computed, as before.
func TestModelServingHardwareFieldsSchema(t *testing.T) {
	s := ResourceModelServing().Schema
	for _, block := range []string{"served_entities", "served_models"} {
		assert.True(t, common.MustSchemaPath(s, "config", block, "workload_type").Computed, block)
		if computeType, err := common.SchemaPath(s, "config", block, "compute_type"); err == nil {
			assert.True(t, computeType.Optional, block)
			assert.False(t, computeType.Computed, block)
			assert.Empty(t, computeType.ConflictsWith, block)
		}
	}
}
