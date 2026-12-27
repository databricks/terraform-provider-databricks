package aibi_dashboard_embedding_access_policy_setting

import (
	"context"

	"github.com/databricks/databricks-sdk-go"
	"github.com/databricks/databricks-sdk-go/service/settings"
	"github.com/databricks/terraform-provider-databricks/common"
	tfsettings "github.com/databricks/terraform-provider-databricks/settings"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Automatic Cluster Update setting
var aibiDashboardEmbeddingAccessPolicySettingFieldMask = "aibi_dashboard_embedding_access_policy.access_policy_type"

var aibiDashboardEmbeddingAccessPolicySetting = tfsettings.WorkspaceSetting[settings.AibiDashboardEmbeddingAccessPolicySetting]{
	Struct: settings.AibiDashboardEmbeddingAccessPolicySetting{},
	CustomizeSchemaFunc: func(s map[string]*schema.Schema) map[string]*schema.Schema {
		common.CustomizeSchemaPath(s, "aibi_dashboard_embedding_access_policy", "access_policy_type").SetRequired()
		return s
	},
	ReadFunc: func(ctx context.Context, w *databricks.WorkspaceClient, etag string) (*settings.AibiDashboardEmbeddingAccessPolicySetting, error) {
		return w.Settings.AibiDashboardEmbeddingAccessPolicy().Get(ctx, settings.GetAibiDashboardEmbeddingAccessPolicySettingRequest{
			Etag: etag,
		})
	},
	UpdateFunc: func(ctx context.Context, w *databricks.WorkspaceClient, t settings.AibiDashboardEmbeddingAccessPolicySetting) (string, error) {
		t.SettingName = "default"
		res, err := w.Settings.AibiDashboardEmbeddingAccessPolicy().Update(ctx, settings.UpdateAibiDashboardEmbeddingAccessPolicySettingRequest{
			AllowMissing: true,
			Setting:      t,
			FieldMask:    aibiDashboardEmbeddingAccessPolicySettingFieldMask,
		})
		if err != nil {
			return "", err
		}
		return res.Etag, err
	},
	DeleteFunc: func(ctx context.Context, w *databricks.WorkspaceClient, etag string) (string, error) {
		res, err := w.Settings.AibiDashboardEmbeddingAccessPolicy().Delete(ctx, settings.DeleteAibiDashboardEmbeddingAccessPolicySettingRequest{
			Etag: etag,
		})
		if err != nil {
			return "", err
		}
		return res.Etag, err
	},
}

// ResourceAibiDashboardEmbeddingAccessPolicySetting returns the databricks_aibi_dashboard_embedding_access_policy_setting resource.
func ResourceAibiDashboardEmbeddingAccessPolicySetting() common.Resource {
	return tfsettings.MakeSettingResource[settings.AibiDashboardEmbeddingAccessPolicySetting, *databricks.WorkspaceClient](aibiDashboardEmbeddingAccessPolicySetting)
}
