package mlflow_model_test

import (
	"os"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/databricks/databricks-sdk-go/config"
	"github.com/databricks/terraform-provider-databricks/qa/terraformtest"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestModelStateAcrossSDKModes(t *testing.T) {
	const envName = "DATABRICKS_TF_MODULAR_SDK_RESOURCES"
	const modular = "databricks_mlflow_model"
	for _, tc := range []struct {
		name  string
		modes [3]string
	}{
		{name: "classic modular classic", modes: [3]string{"", modular, ""}},
		{name: "modular classic modular", modes: [3]string{modular, "", modular}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv(envName, "")
			var lock sync.Mutex
			var factories [3]atomic.Int32
			terraformtest.RunNative(t, "native_testdata/user_agent.yaml", func(testCase *resource.TestCase, customize func(*config.Config) error) {
				if len(testCase.Steps) != len(tc.modes) {
					t.Fatalf("got %d replay steps, want %d", len(testCase.Steps), len(tc.modes))
				}
				base := terraformtest.ProviderFactories(customize)["databricks"]
				testCase.ProtoV6ProviderFactories = nil
				for i, mode := range tc.modes {
					testCase.Steps[i].ProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
						"databricks": func() (tfprotov6.ProviderServer, error) {
							lock.Lock()
							defer lock.Unlock()
							if err := os.Setenv(envName, mode); err != nil {
								return nil, err
							}
							factories[i].Add(1)
							return base()
						},
					}
				}
			})
			for i := range factories {
				if factories[i].Load() == 0 {
					t.Errorf("step %d did not construct its provider", i)
				}
			}
		})
	}
}
