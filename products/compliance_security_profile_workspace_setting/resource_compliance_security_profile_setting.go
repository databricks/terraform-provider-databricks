package compliance_security_profile_workspace_setting

import (
	"context"
	"strings"

	"github.com/databricks/databricks-sdk-go"
	"github.com/databricks/databricks-sdk-go/service/settings"
	"github.com/databricks/terraform-provider-databricks/common"
	tfsettings "github.com/databricks/terraform-provider-databricks/settings"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Enhanced Security Monitoring setting
var complianceSecurityProfileFieldMask = strings.Join([]string{
	"compliance_security_profile_workspace.is_enabled",
	"compliance_security_profile_workspace.compliance_standards",
}, ",")
var complianceSecurityProfileSetting = tfsettings.WorkspaceSetting[settings.ComplianceSecurityProfileSetting]{
	Struct: settings.ComplianceSecurityProfileSetting{},
	CustomizeSchemaFunc: func(s map[string]*schema.Schema) map[string]*schema.Schema {
		common.CustomizeSchemaPath(s, "compliance_security_profile_workspace", "compliance_standards").SetRequired()
		common.CustomizeSchemaPath(s, "compliance_security_profile_workspace", "is_enabled").SetRequired()
		return s
	},
	ReadFunc: func(ctx context.Context, w *databricks.WorkspaceClient, etag string) (*settings.ComplianceSecurityProfileSetting, error) {
		return w.Settings.ComplianceSecurityProfile().Get(ctx, settings.GetComplianceSecurityProfileSettingRequest{
			Etag: etag,
		})
	},
	UpdateFunc: func(ctx context.Context, w *databricks.WorkspaceClient, t settings.ComplianceSecurityProfileSetting) (string, error) {
		t.SettingName = "default"
		t.ComplianceSecurityProfileWorkspace.ForceSendFields = []string{"IsEnabled"}
		res, err := w.Settings.ComplianceSecurityProfile().Update(ctx, settings.UpdateComplianceSecurityProfileSettingRequest{
			AllowMissing: true,
			Setting:      t,
			FieldMask:    complianceSecurityProfileFieldMask,
		})
		if err != nil {
			return "", err
		}
		return res.Etag, err
	},
	DeleteFunc: func(ctx context.Context, w *databricks.WorkspaceClient, etag string) (string, error) {
		tflog.Warn(ctx, "databricks_compliance_security_profile_workspace_setting couldn't be disabled!")
		return etag, nil
	},
}

// ResourceComplianceSecurityProfileWorkspaceSetting returns the databricks_compliance_security_profile_workspace_setting resource.
func ResourceComplianceSecurityProfileWorkspaceSetting() common.Resource {
	return tfsettings.MakeSettingResource[settings.ComplianceSecurityProfileSetting, *databricks.WorkspaceClient](complianceSecurityProfileSetting)
}
