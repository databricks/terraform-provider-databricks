package mlflow

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestModularSDKEnabled(t *testing.T) {
	cases := []struct {
		name      string
		resources string
		want      bool
	}{
		{name: "unset", resources: "", want: false},
		{name: "exact", resources: "databricks_mlflow_model", want: true},
		{name: "trim and drop empty", resources: " , other,  databricks_mlflow_model \t, ", want: true},
		{name: "different resource", resources: "other,databricks_mlflow_models", want: false},
		{name: "case sensitive", resources: "DATABRICKS_MLFLOW_MODEL", want: false},
		{name: "no partial match", resources: "prefix_databricks_mlflow_model_suffix", want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if diff := cmp.Diff(tc.want, modularSDKEnabled(tc.resources)); diff != "" {
				t.Errorf("modularSDKEnabled(%q) mismatch (-want +got):\n%s", tc.resources, diff)
			}
		})
	}
}
