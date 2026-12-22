package secret_scope_test

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/databricks/databricks-sdk-go/service/iam"
	"github.com/databricks/databricks-sdk-go/service/workspace"
	"github.com/databricks/terraform-provider-databricks/internal/acceptance"
	"github.com/databricks/terraform-provider-databricks/qa"

	"github.com/databricks/terraform-provider-databricks/common"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAccSecretScopeResource(t *testing.T) {
	scope := qa.RandomName("tf-")
	acceptance.WorkspaceLevel(t, acceptance.Step{
		Template: fmt.Sprintf(`
		resource "databricks_secret_scope" "my_scope" {
			name = "%s"
		}`, scope),
		Check: resource.ComposeTestCheckFunc(
			// verify local values
			resource.TestCheckResourceAttr("databricks_secret_scope.my_scope", "name", scope),
			resource.TestCheckResourceAttr("databricks_secret_scope.my_scope", "backend_type", "DATABRICKS"),
			acceptance.ResourceCheck("databricks_secret_scope.my_scope",
				func(ctx context.Context, client *common.DatabricksClient, id string) error {
					w, err := client.WorkspaceClient()
					require.NoError(t, err)
					acls_resp, err := w.Secrets.ListAclsByScope(ctx, id)
					require.NoError(t, err)
					acls := acls_resp.Items
					me, err := w.CurrentUser.Me(ctx, iam.MeRequest{ExcludedAttributes: "entitlements"})
					require.NoError(t, err)
					assert.Equal(t, 1, len(acls))
					assert.Equal(t, me.UserName, acls[0].Principal)

					err = w.Secrets.DeleteScope(ctx, workspace.DeleteScope{Scope: scope})
					assert.NoError(t, err)
					return nil
				}),
		),
		ExpectNonEmptyPlan: true,
	}, acceptance.Step{
		Template: fmt.Sprintf(`
		resource "databricks_secret_scope" "my_scope" {
			name = "%s"
		}`, scope),
		// compose a basic test, checking both remote and local values
		Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr("databricks_secret_scope.my_scope", "name", scope),
			resource.TestCheckResourceAttr("databricks_secret_scope.my_scope", "backend_type", "DATABRICKS"),
		),
	})
}

func TestAccSecretScopeResourceAkvWithSp(t *testing.T) {
	if os.Getenv("ARM_CLIENT_ID") == "" {
		t.Skipf("service principal isn't defined")
	}

	acceptance.WorkspaceLevel(t, acceptance.Step{
		Template: `
		resource "databricks_secret_scope" "my_scope" {
			name = "tf-{var.RANDOM}"
			keyvault_metadata {
				resource_id = "{env.TEST_KEY_VAULT_RESOURCE_ID}"
				dns_name    = "{env.TEST_KEY_VAULT_DNS_NAME}"
			}
		}`,
	})
}
