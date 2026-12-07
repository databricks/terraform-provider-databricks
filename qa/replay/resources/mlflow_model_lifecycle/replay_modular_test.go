package mlflow_model_lifecycle_test

import (
	"testing"

	"github.com/databricks/terraform-provider-databricks/qa/terraformtest"
)

func TestReplayModularSDK(t *testing.T) {
	t.Run("modular", func(t *testing.T) {
		t.Setenv("DATABRICKS_TF_MODULAR_SDK_RESOURCES", "databricks_mlflow_model")
		terraformtest.Run(t, "testdata")
	})
}
