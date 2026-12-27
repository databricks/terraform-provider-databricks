package disable_legacy_features_setting

import (
	"context"

	"github.com/databricks/databricks-sdk-go"
	"github.com/databricks/databricks-sdk-go/service/settings"
	"github.com/databricks/terraform-provider-databricks/common"
	tfsettings "github.com/databricks/terraform-provider-databricks/settings"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Disable Legacy Features setting
var disableLegacyFeatures = tfsettings.AccountSetting[settings.DisableLegacyFeatures]{
	Struct: settings.DisableLegacyFeatures{},
	CustomizeSchemaFunc: func(s map[string]*schema.Schema) map[string]*schema.Schema {
		common.CustomizeSchemaPath(s, "disable_legacy_features", "value").SetRequired()
		return s
	},
	ReadFunc: func(ctx context.Context, w *databricks.AccountClient, etag string) (*settings.DisableLegacyFeatures, error) {
		return w.Settings.DisableLegacyFeatures().Get(ctx, settings.GetDisableLegacyFeaturesRequest{
			Etag: etag,
		})
	},
	UpdateFunc: func(ctx context.Context, w *databricks.AccountClient, t settings.DisableLegacyFeatures) (string, error) {
		t.SettingName = "disable_legacy_features"
		res, err := w.Settings.DisableLegacyFeatures().Update(ctx, settings.UpdateDisableLegacyFeaturesRequest{
			AllowMissing: true,
			Setting:      t,
			FieldMask:    "disable_legacy_features.value",
		})
		if err != nil {
			return "", err
		}
		return res.Etag, nil
	},
	DeleteFunc: func(ctx context.Context, w *databricks.AccountClient, etag string) (string, error) {
		res, err := w.Settings.DisableLegacyFeatures().Delete(ctx, settings.DeleteDisableLegacyFeaturesRequest{
			Etag: etag,
		})
		if err != nil {
			return "", err
		}
		return res.Etag, err
	},
}

// ResourceDisableLegacyFeaturesSetting returns the databricks_disable_legacy_features_setting resource.
func ResourceDisableLegacyFeaturesSetting() common.Resource {
	return tfsettings.MakeSettingResource[settings.DisableLegacyFeatures, *databricks.AccountClient](disableLegacyFeatures)
}
