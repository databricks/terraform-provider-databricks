package model_serving_test

import (
	"testing"

	"github.com/databricks/terraform-provider-databricks/common"
	"github.com/databricks/terraform-provider-databricks/products/model_serving"
	"github.com/databricks/terraform-provider-databricks/qa/terraformtest"
)

func TestReplay(t *testing.T) {
	terraformtest.Run(t, "testdata")
}

// The generated schema gets compute_type when the API publishes it. Until then, configurations that set
// it don't parse, and the journeys without it pin how today's provider reads an endpoint that has one.
func schemaHasComputeType() bool {
	_, err := common.SchemaPath(model_serving.ResourceModelServing().Schema, "config", "served_entities", "compute_type")
	return err == nil
}

func TestReplayComputeType(t *testing.T) {
	if !schemaHasComputeType() {
		t.Skip("the generated schema has no compute_type yet")
	}
	terraformtest.Run(t, "testdata_compute_type")
}

func TestReplayWithoutComputeType(t *testing.T) {
	if schemaHasComputeType() {
		t.Skip("the generated schema has compute_type")
	}
	terraformtest.Run(t, "testdata_without_compute_type")
}
