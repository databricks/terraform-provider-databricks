package disable_legacy_access_setting

import (
	"context"

	"github.com/databricks/databricks-sdk-go"
	"github.com/databricks/databricks-sdk-go/service/settings"
	"github.com/databricks/terraform-provider-databricks/common"
	tfsettings "github.com/databricks/terraform-provider-databricks/settings"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Disable Legacy Access setting
var disableLegacyAccess = tfsettings.WorkspaceSetting[settings.DisableLegacyAccess]{
	Struct: settings.DisableLegacyAccess{},
	CustomizeSchemaFunc: func(s map[string]*schema.Schema) map[string]*schema.Schema {
		common.CustomizeSchemaPath(s, "disable_legacy_access", "value").SetRequired()
		return s
	},
	ReadFunc: func(ctx context.Context, w *databricks.WorkspaceClient, etag string) (*settings.DisableLegacyAccess, error) {
		return w.Settings.DisableLegacyAccess().Get(ctx, settings.GetDisableLegacyAccessRequest{
			Etag: etag,
		})
	},
	UpdateFunc: func(ctx context.Context, w *databricks.WorkspaceClient, t settings.DisableLegacyAccess) (string, error) {
		t.SettingName = "disable_legacy_access"
		res, err := w.Settings.DisableLegacyAccess().Update(ctx, settings.UpdateDisableLegacyAccessRequest{
			AllowMissing: true,
			Setting:      t,
			FieldMask:    "disable_legacy_access.value",
		})
		if err != nil {
			return "", err
		}
		return res.Etag, nil
	},
	DeleteFunc: func(ctx context.Context, w *databricks.WorkspaceClient, etag string) (string, error) {
		res, err := w.Settings.DisableLegacyAccess().Delete(ctx, settings.DeleteDisableLegacyAccessRequest{
			Etag: etag,
		})
		if err != nil {
			return "", err
		}
		return res.Etag, err
	},
}

// ResourceDisableLegacyAccessSetting returns the databricks_disable_legacy_access_setting resource.
func ResourceDisableLegacyAccessSetting() common.Resource {
	return tfsettings.MakeSettingResource[settings.DisableLegacyAccess, *databricks.WorkspaceClient](disableLegacyAccess)
}
