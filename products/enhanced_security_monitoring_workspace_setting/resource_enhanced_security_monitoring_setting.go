package enhanced_security_monitoring_workspace_setting

import (
	"context"
	"strings"

	"github.com/databricks/databricks-sdk-go"
	"github.com/databricks/databricks-sdk-go/service/settings"
	"github.com/databricks/terraform-provider-databricks/common"
	tfsettings "github.com/databricks/terraform-provider-databricks/settings"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Enhanced Security Monitoring setting
var enhancedSecurityMonitoringFieldMask = strings.Join([]string{
	"enhanced_security_monitoring_workspace.is_enabled",
}, ",")
var enhancedSecurityMonitoringSetting = tfsettings.WorkspaceSetting[settings.EnhancedSecurityMonitoringSetting]{
	Struct: settings.EnhancedSecurityMonitoringSetting{},
	CustomizeSchemaFunc: func(s map[string]*schema.Schema) map[string]*schema.Schema {
		common.CustomizeSchemaPath(s, "enhanced_security_monitoring_workspace", "is_enabled").SetRequired()
		return s
	},
	ReadFunc: func(ctx context.Context, w *databricks.WorkspaceClient, etag string) (*settings.EnhancedSecurityMonitoringSetting, error) {
		return w.Settings.EnhancedSecurityMonitoring().Get(ctx, settings.GetEnhancedSecurityMonitoringSettingRequest{
			Etag: etag,
		})
	},
	UpdateFunc: func(ctx context.Context, w *databricks.WorkspaceClient, t settings.EnhancedSecurityMonitoringSetting) (string, error) {
		t.SettingName = "default"
		t.EnhancedSecurityMonitoringWorkspace.ForceSendFields = []string{"IsEnabled"}
		res, err := w.Settings.EnhancedSecurityMonitoring().Update(ctx, settings.UpdateEnhancedSecurityMonitoringSettingRequest{
			AllowMissing: true,
			Setting:      t,
			FieldMask:    enhancedSecurityMonitoringFieldMask,
		})
		if err != nil {
			return "", err
		}
		return res.Etag, err
	},
	DeleteFunc: func(ctx context.Context, w *databricks.WorkspaceClient, etag string) (string, error) {
		res, err := w.Settings.EnhancedSecurityMonitoring().Update(ctx, settings.UpdateEnhancedSecurityMonitoringSettingRequest{
			AllowMissing: true,
			Setting: settings.EnhancedSecurityMonitoringSetting{
				Etag:        etag,
				SettingName: "default",
				EnhancedSecurityMonitoringWorkspace: settings.EnhancedSecurityMonitoring{
					IsEnabled:       false,
					ForceSendFields: []string{"IsEnabled"},
				},
			},
			FieldMask: enhancedSecurityMonitoringFieldMask,
		})
		if err != nil {
			return "", err
		}
		return res.Etag, err
	},
}

// ResourceEnhancedSecurityMonitoringWorkspaceSetting returns the databricks_enhanced_security_monitoring_workspace_setting resource.
func ResourceEnhancedSecurityMonitoringWorkspaceSetting() common.Resource {
	return tfsettings.MakeSettingResource[settings.EnhancedSecurityMonitoringSetting, *databricks.WorkspaceClient](enhancedSecurityMonitoringSetting)
}
