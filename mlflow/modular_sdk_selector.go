package mlflow

import "strings"

func modularSDKEnabled(resources string) bool {
	for _, resource := range strings.Split(resources, ",") {
		if strings.TrimSpace(resource) == "databricks_mlflow_model" {
			return true
		}
	}
	return false
}
