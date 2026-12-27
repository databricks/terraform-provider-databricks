package restrict_workspace_admins_setting

import (
	"context"

	"github.com/databricks/databricks-sdk-go"
	"github.com/databricks/databricks-sdk-go/service/settings"
	"github.com/databricks/terraform-provider-databricks/common"
	tfsettings "github.com/databricks/terraform-provider-databricks/settings"
)

// Restrict Workspace Admins setting
var restrictWsAdminsSetting = tfsettings.WorkspaceSetting[settings.RestrictWorkspaceAdminsSetting]{
	Struct: settings.RestrictWorkspaceAdminsSetting{},
	ReadFunc: func(ctx context.Context, w *databricks.WorkspaceClient, etag string) (*settings.RestrictWorkspaceAdminsSetting, error) {
		return w.Settings.RestrictWorkspaceAdmins().Get(ctx, settings.GetRestrictWorkspaceAdminsSettingRequest{
			Etag: etag,
		})
	},
	UpdateFunc: func(ctx context.Context, w *databricks.WorkspaceClient, t settings.RestrictWorkspaceAdminsSetting) (string, error) {
		t.SettingName = "default"
		res, err := w.Settings.RestrictWorkspaceAdmins().Update(ctx, settings.UpdateRestrictWorkspaceAdminsSettingRequest{
			AllowMissing: true,
			Setting:      t,
			FieldMask:    "restrict_workspace_admins.status",
		})
		if err != nil {
			return "", err
		}
		return res.Etag, err
	},
	DeleteFunc: func(ctx context.Context, w *databricks.WorkspaceClient, etag string) (string, error) {
		res, err := w.Settings.RestrictWorkspaceAdmins().Delete(ctx, settings.DeleteRestrictWorkspaceAdminsSettingRequest{
			Etag: etag,
		})
		if err != nil {
			return "", err
		}
		return res.Etag, err
	},
}

// ResourceRestrictWorkspaceAdminsSetting returns the databricks_restrict_workspace_admins_setting resource.
func ResourceRestrictWorkspaceAdminsSetting() common.Resource {
	return tfsettings.MakeSettingResource[settings.RestrictWorkspaceAdminsSetting, *databricks.WorkspaceClient](restrictWsAdminsSetting)
}
