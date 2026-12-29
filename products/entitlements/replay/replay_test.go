package entitlements_test

import (
	"testing"

	"github.com/databricks/terraform-provider-databricks/qa/terraformtest"
)

func TestEntitlements(t *testing.T) {
	terraformtest.Run(t, "testdata")
}
