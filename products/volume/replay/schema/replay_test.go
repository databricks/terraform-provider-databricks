// Package volume_schema_test runs the databricks_volume journeys that pin how configured
// arguments are validated, sent and diffed. They are a separate package from the parent so
// that each package stays within the go test timeout and CI balances them across replay
// shards.
package volume_schema_test

import (
	"testing"

	"github.com/databricks/terraform-provider-databricks/qa/terraformtest"
)

func TestReplay(t *testing.T) {
	terraformtest.Run(t, "testdata")
}
