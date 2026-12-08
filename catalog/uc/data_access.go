package uc

import (
	"github.com/databricks/terraform-provider-databricks/common"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type GcpServiceAccountKey struct {
	Email        string `json:"email"`
	PrivateKeyId string `json:"private_key_id"`
	PrivateKey   string `json:"private_key" tf:"sensitive"`
}

var alofCred = []string{"aws_iam_role", "azure_service_principal", "azure_managed_identity",
	"gcp_service_account_key", "databricks_gcp_service_account", "cloudflare_api_token"}

func SuppressGcpSAKeyDiff(k, old, new string, d *schema.ResourceData) bool {
	//ignore changes in private_key
	return !d.HasChanges("gcp_service_account_key.0.email", "gcp_service_account_key.0.private_key_id")
}

// AdjustDataAccessSchema applies to m the schema customizations that the storage credential and
// metastore data access resources share, and returns m.
func AdjustDataAccessSchema(m map[string]*schema.Schema) map[string]*schema.Schema {
	for _, cred := range alofCred {
		common.CustomizeSchemaPath(m, cred).SetAtLeastOneOf(alofCred)
	}

	// suppress changes for private_key
	m["gcp_service_account_key"].DiffSuppressFunc = SuppressGcpSAKeyDiff

	common.MustSchemaPath(m, "aws_iam_role", "external_id").Computed = true
	common.MustSchemaPath(m, "aws_iam_role", "unity_catalog_iam_arn").Computed = true
	common.MustSchemaPath(m, "azure_managed_identity", "credential_id").Computed = true
	common.MustSchemaPath(m, "databricks_gcp_service_account", "email").Computed = true
	common.MustSchemaPath(m, "databricks_gcp_service_account", "credential_id").Computed = true
	common.MustSchemaPath(m, "azure_service_principal", "client_secret").Sensitive = true
	common.MustSchemaPath(m, "cloudflare_api_token", "secret_access_key").Sensitive = true

	m["force_destroy"] = &schema.Schema{
		Type:     schema.TypeBool,
		Optional: true,
	}

	m["force_update"] = &schema.Schema{
		Type:     schema.TypeBool,
		Optional: true,
	}

	m["skip_validation"].DiffSuppressFunc = func(k, old, new string, d *schema.ResourceData) bool {
		return old == "false" && new == "true"
	}

	m["name"].DiffSuppressFunc = common.EqualFoldDiffSuppress

	return m
}
