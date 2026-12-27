package default_namespace_setting

import (
	"context"

	"github.com/databricks/databricks-sdk-go"
	"github.com/databricks/databricks-sdk-go/service/settings"
	"github.com/databricks/terraform-provider-databricks/common"
	tfsettings "github.com/databricks/terraform-provider-databricks/settings"
)

// Default Namespace Setting
var defaultNamespaceSetting = tfsettings.WorkspaceSetting[settings.DefaultNamespaceSetting]{
	Struct: settings.DefaultNamespaceSetting{},
	ReadFunc: func(ctx context.Context, w *databricks.WorkspaceClient, etag string) (*settings.DefaultNamespaceSetting, error) {
		return w.Settings.DefaultNamespace().Get(ctx, settings.GetDefaultNamespaceSettingRequest{
			Etag: etag,
		})
	},
	UpdateFunc: func(ctx context.Context, w *databricks.WorkspaceClient, t settings.DefaultNamespaceSetting) (string, error) {
		t.SettingName = "default"
		res, err := w.Settings.DefaultNamespace().Update(ctx, settings.UpdateDefaultNamespaceSettingRequest{
			AllowMissing: true,
			Setting:      t,
			FieldMask:    "namespace.value",
		})
		if err != nil {
			return "", err
		}
		return res.Etag, err
	},
	DeleteFunc: func(ctx context.Context, w *databricks.WorkspaceClient, etag string) (string, error) {
		res, err := w.Settings.DefaultNamespace().Delete(ctx, settings.DeleteDefaultNamespaceSettingRequest{
			Etag: etag,
		})
		if err != nil {
			return "", err
		}
		return res.Etag, err
	},
}

// ResourceDefaultNamespaceSetting returns the databricks_default_namespace_setting resource.
func ResourceDefaultNamespaceSetting() common.Resource {
	return tfsettings.MakeSettingResource[settings.DefaultNamespaceSetting, *databricks.WorkspaceClient](defaultNamespaceSetting)
}
