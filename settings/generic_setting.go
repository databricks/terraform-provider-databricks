package settings

import (
	"context"
	"errors"
	"fmt"
	"reflect"

	"github.com/databricks/databricks-sdk-go"
	"github.com/databricks/databricks-sdk-go/apierr"
	"github.com/databricks/databricks-sdk-go/config"
	"github.com/databricks/terraform-provider-databricks/common"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

var (
	defaultSettingId = "global"
	etagAttrName     = "etag"
)

func retryOnEtagError[Req, Resp any](f func(req Req) (Resp, error), firstReq Req, updateReq func(req *Req, newEtag string), retriableErrors []error) (Resp, error) {
	req := firstReq
	// Retry once on etag error.
	res, err := f(req)
	if err == nil {
		return res, nil
	}
	if !isRetriableError(err, retriableErrors) {
		return res, err
	}
	etag, err := getEtagFromError(err)
	if err != nil {
		return res, err
	}
	updateReq(&req, etag)
	return f(req)
}

func isRetriableError(err error, retriableErrors []error) bool {
	for _, retriableError := range retriableErrors {
		if errors.Is(err, retriableError) {
			return true
		}
	}
	return false
}

func getEtagFromError(err error) (string, error) {
	errorInfos := apierr.GetErrorInfo(err)
	if len(errorInfos) > 0 {
		metadata := errorInfos[0].Metadata
		if etag, ok := metadata[etagAttrName]; ok {
			return etag, nil
		}
	}
	return "", fmt.Errorf("error fetching the settings: %w", err)
}

// Definition describes one setting: its struct, and how to read, update, and delete it
// with a client of type U. MakeSettingResource builds a Terraform resource from it.
type Definition[T, U any] interface {
	// Returns the struct corresponding to the setting. The schema of the Terraform resource will be generated from this struct.
	SettingStruct() T

	// Read the setting from the server. The etag is provided as the third argument.
	Read(ctx context.Context, c U, etag string) (*T, error)

	// Update the setting to the value specified by t, and return the new etag.
	Update(ctx context.Context, c U, t T) (string, error)

	// Delete the setting with the given etag, and return the new etag.
	Delete(ctx context.Context, c U, etag string) (string, error)

	// Get the etag from the setting.
	GetETag(t *T) string

	// Update the etag in the setting.
	SetETag(t *T, newEtag string)

	// Generate resource ID from settings instance
	GetId(t *T) string

	// Schema customization function
	GetCustomizeSchemaFunc() func(map[string]*schema.Schema) map[string]*schema.Schema
}

func getEtag[T any](t T) string {
	rv := reflect.ValueOf(t)
	if rv.Kind() == reflect.Ptr {
		rv = rv.Elem()
	}
	return rv.FieldByName("Etag").String()
}

func setEtag[T any](t T, newEtag string) {
	rv := reflect.ValueOf(t)
	if rv.Kind() == reflect.Ptr {
		rv = rv.Elem()
	}
	rv.FieldByName("Etag").SetString(newEtag)
}

type workspaceSettingDefinition[T any] Definition[T, *databricks.WorkspaceClient]

// WorkspaceSetting is a setting that is scoped to a workspace.
type WorkspaceSetting[T any] struct {
	// The struct corresponding to the setting. The schema of the Terraform resource will be generated from this struct.
	// This struct must have an Etag field of type string.
	Struct T

	// Read the setting from the server. The etag is provided as the third argument.
	ReadFunc func(ctx context.Context, w *databricks.WorkspaceClient, etag string) (*T, error)

	// Update the setting to the value specified by t, and return the new etag. If the setting name is user-settable,
	// it will be provided in the third argument. If not, you must set the SettingName field appropriately. You must
	// also set AllowMissing: true and the field mask to the field to update.
	UpdateFunc func(ctx context.Context, w *databricks.WorkspaceClient, setting T) (string, error)

	// Delete the setting with the given etag, and return the new etag.
	DeleteFunc func(ctx context.Context, w *databricks.WorkspaceClient, etag string) (string, error)

	// Optional function to generate resource ID from the settings. If not provided, will use predefined value `global`
	GenerateIdFunc func(setting *T) string

	// Optional function to customize the schema. If not provided, will use the default customization
	CustomizeSchemaFunc func(map[string]*schema.Schema) map[string]*schema.Schema
}

func (w WorkspaceSetting[T]) SettingStruct() T {
	return w.Struct
}
func (w WorkspaceSetting[T]) Read(ctx context.Context, c *databricks.WorkspaceClient, etag string) (*T, error) {
	return w.ReadFunc(ctx, c, etag)
}
func (w WorkspaceSetting[T]) Update(ctx context.Context, c *databricks.WorkspaceClient, t T) (string, error) {
	return w.UpdateFunc(ctx, c, t)
}
func (w WorkspaceSetting[T]) Delete(ctx context.Context, c *databricks.WorkspaceClient, etag string) (string, error) {
	if w.DeleteFunc == nil {
		tflog.Warn(ctx, "The `delete` function isn't defined for this resource. Most probably it's not supported.")
		return etag, nil
	}
	return w.DeleteFunc(ctx, c, etag)
}
func (w WorkspaceSetting[T]) GetETag(t *T) string {
	return getEtag(t)
}

func (w WorkspaceSetting[T]) GetId(t *T) string {
	id := defaultSettingId
	if w.GenerateIdFunc != nil {
		id = w.GenerateIdFunc(t)
	}
	return id
}

func (w WorkspaceSetting[T]) GetCustomizeSchemaFunc() func(map[string]*schema.Schema) map[string]*schema.Schema {
	return func(s map[string]*schema.Schema) map[string]*schema.Schema {
		s[etagAttrName].Computed = true
		// Note: this may not always be computed, but it is for the default namespace setting. If other settings
		// are added for which setting_name is not computed, we'll need to expose this somehow as part of the setting
		// definition.
		s["setting_name"].Computed = true
		if w.CustomizeSchemaFunc != nil {
			return w.CustomizeSchemaFunc(s)
		}
		return s
	}
}

func (w WorkspaceSetting[T]) SetETag(t *T, newEtag string) {
	setEtag(t, newEtag)
}

var _ workspaceSettingDefinition[struct{}] = WorkspaceSetting[struct{}]{}

type accountSettingDefinition[T any] Definition[T, *databricks.AccountClient]

// AccountSetting is a setting that is scoped to an account.
type AccountSetting[T any] struct {
	// The struct corresponding to the setting. The schema of the Terraform resource will be generated from this struct.
	// This struct must have an Etag field of type string.
	Struct T

	// Read the setting from the server. The etag is provided as the third argument.
	ReadFunc func(ctx context.Context, w *databricks.AccountClient, etag string) (*T, error)

	// Update the setting to the value specified by t, and return the new etag. If the setting name is user-settable,
	// it will be provided in the third argument. If not, you must set the SettingName field appropriately. You must
	// also set AllowMissing: true and the field mask to the field to update.
	UpdateFunc func(ctx context.Context, w *databricks.AccountClient, setting T) (string, error)

	// Delete the setting with the given etag, and return the new etag.
	DeleteFunc func(ctx context.Context, w *databricks.AccountClient, etag string) (string, error)

	// Optional function to generate resource ID from the settings. If not provided, will use predefined value `global`
	GenerateIdFunc func(setting *T) string

	// Optional function to customize the schema. If not provided, will use the default customization
	CustomizeSchemaFunc func(map[string]*schema.Schema) map[string]*schema.Schema
}

func (w AccountSetting[T]) SettingStruct() T {
	return w.Struct
}
func (w AccountSetting[T]) Read(ctx context.Context, c *databricks.AccountClient, etag string) (*T, error) {
	return w.ReadFunc(ctx, c, etag)
}
func (w AccountSetting[T]) Update(ctx context.Context, c *databricks.AccountClient, t T) (string, error) {
	return w.UpdateFunc(ctx, c, t)
}
func (w AccountSetting[T]) Delete(ctx context.Context, c *databricks.AccountClient, etag string) (string, error) {
	if w.DeleteFunc == nil {
		tflog.Warn(ctx, "The `delete` function isn't defined for this resource. Most probably it's not supported.")
		return etag, nil
	}
	return w.DeleteFunc(ctx, c, etag)
}
func (w AccountSetting[T]) GetETag(t *T) string {
	return getEtag(t)
}
func (w AccountSetting[T]) SetETag(t *T, newEtag string) {
	setEtag(t, newEtag)
}

func (w AccountSetting[T]) GetId(t *T) string {
	id := defaultSettingId
	if w.GenerateIdFunc != nil {
		id = w.GenerateIdFunc(t)
	}
	return id
}

func (w AccountSetting[T]) GetCustomizeSchemaFunc() func(map[string]*schema.Schema) map[string]*schema.Schema {
	return func(s map[string]*schema.Schema) map[string]*schema.Schema {
		s[etagAttrName].Computed = true
		// Note: this may not always be computed, but it is for the default namespace setting. If other settings
		// are added for which setting_name is not computed, we'll need to expose this somehow as part of the setting
		// definition.
		s["setting_name"].Computed = true
		if w.CustomizeSchemaFunc != nil {
			return w.CustomizeSchemaFunc(s)
		}
		return s
	}
}

var _ accountSettingDefinition[struct{}] = AccountSetting[struct{}]{}

type accountWorkspaceSettingDefinition[T any] Definition[T, *common.DatabricksClient]

// AccountWorkspaceSetting is a setting that can be scoped to either an account or a workspace.
type AccountWorkspaceSetting[T any] struct {
	// The struct corresponding to the setting. The schema of the Terraform resource will be generated from this struct.
	// This struct must have an Etag field of type string.
	Struct T

	// Read the setting from the server. The etag is provided as the third argument.
	ReadAccFunc func(ctx context.Context, acc *databricks.AccountClient, etag string) (*T, error)

	ReadWsFunc func(ctx context.Context, w *databricks.WorkspaceClient, etag string) (*T, error)

	// Update the setting to the value specified by t, and return the new etag. If the setting name is user-settable,
	// it will be provided in the third argument. If not, you must set the SettingName field appropriately. You must
	// also set AllowMissing: true and the field mask to the field to update.
	UpdateAccFunc func(ctx context.Context, w *databricks.AccountClient, setting T) (string, error)

	UpdateWsFunc func(ctx context.Context, w *databricks.WorkspaceClient, setting T) (string, error)

	// Delete the setting with the given etag, and return the new etag.
	DeleteAccFunc func(ctx context.Context, acc *databricks.AccountClient, etag string) (string, error)

	DeleteWsFunc func(ctx context.Context, w *databricks.WorkspaceClient, etag string) (string, error)

	// Optional function to generate resource ID from the settings. If not provided, will use predefined value `global`
	GenerateIdFunc func(setting *T) string

	// Optional function to customize the schema. If not provided, will use the default customization
	CustomizeSchemaFunc func(map[string]*schema.Schema) map[string]*schema.Schema
}

func (aw AccountWorkspaceSetting[T]) SettingStruct() T {
	return aw.Struct
}
func (aw AccountWorkspaceSetting[T]) Read(ctx context.Context, c *common.DatabricksClient, etag string) (*T, error) {
	if c.HostTypeForTerraform() == config.AccountHost {
		a, err := c.AccountClient()
		if err != nil {
			return nil, err
		}
		return aw.ReadAccFunc(ctx, a, etag)
	}
	ws, err := c.WorkspaceClient()
	if err != nil {
		return nil, err
	}
	return aw.ReadWsFunc(ctx, ws, etag)
}
func (aw AccountWorkspaceSetting[T]) Update(ctx context.Context, c *common.DatabricksClient, t T) (string, error) {
	if c.HostTypeForTerraform() == config.AccountHost {
		a, err := c.AccountClient()
		if err != nil {
			return "", err
		}
		return aw.UpdateAccFunc(ctx, a, t)
	}
	ws, err := c.WorkspaceClient()
	if err != nil {
		return "", err
	}
	return aw.UpdateWsFunc(ctx, ws, t)
}
func (aw AccountWorkspaceSetting[T]) Delete(ctx context.Context, c *common.DatabricksClient, etag string) (string, error) {
	if c.HostTypeForTerraform() == config.AccountHost {
		a, err := c.AccountClient()
		if err != nil {
			return "", err
		}
		return aw.DeleteAccFunc(ctx, a, etag)
	}
	ws, err := c.WorkspaceClient()
	if err != nil {
		return "", err
	}
	return aw.DeleteWsFunc(ctx, ws, etag)
}
func (aw AccountWorkspaceSetting[T]) GetETag(t *T) string {
	return getEtag(t)
}
func (aw AccountWorkspaceSetting[T]) SetETag(t *T, newEtag string) {
	setEtag(t, newEtag)
}

func (aw AccountWorkspaceSetting[T]) GetId(t *T) string {
	id := defaultSettingId
	if aw.GenerateIdFunc != nil {
		id = aw.GenerateIdFunc(t)
	}
	return id
}

func (aw AccountWorkspaceSetting[T]) GetCustomizeSchemaFunc() func(map[string]*schema.Schema) map[string]*schema.Schema {
	if aw.CustomizeSchemaFunc != nil {
		return aw.CustomizeSchemaFunc
	}
	return func(s map[string]*schema.Schema) map[string]*schema.Schema {
		s[etagAttrName].Computed = true
		// Note: this may not always be computed, but it is for the default namespace setting. If other settings
		// are added for which setting_name is not computed, we'll need to expose this somehow as part of the setting
		// definition.
		s["setting_name"].Computed = true
		return s
	}
}

var _ accountWorkspaceSettingDefinition[struct{}] = AccountWorkspaceSetting[struct{}]{}

// MakeSettingResource returns the Terraform resource that manages the setting that defn
// describes. The schema of the resource comes from the struct of the setting.
func MakeSettingResource[T, U any](defn Definition[T, U]) common.Resource {
	resourceSchema := common.StructToSchema(defn.SettingStruct(),
		defn.GetCustomizeSchemaFunc())
	common.AddNamespaceInSchema(resourceSchema)
	common.NamespaceCustomizeSchemaMap(resourceSchema)
	// Account-only settings have no workspace context; the post-Read
	// populateProviderConfigInState hook would try to resolve a workspace_id
	// that does not exist (account host) and fail. Mark these resources to
	// skip the hook and deprecate the auto-injected provider_config block.
	// See https://github.com/databricks/terraform-provider-databricks/issues/5672.
	var isAccountOnly bool
	switch defn.(type) {
	case accountSettingDefinition[T]:
		isAccountOnly = true
		common.DeprecateProviderConfigInSchema(resourceSchema)
	}
	createOrUpdateRetriableErrors := []error{apierr.ErrNotFound, apierr.ErrResourceConflict}
	deleteRetriableErrors := []error{apierr.ErrResourceConflict}
	createOrUpdate := func(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient, setting T) error {
		common.DataToStructPointer(d, resourceSchema, &setting)
		var res string
		switch defn := defn.(type) {
		case workspaceSettingDefinition[T]:
			w, err := c.WorkspaceClientUnifiedProvider(ctx, d)
			if err != nil {
				return err
			}
			res, err = retryOnEtagError[T, string](
				func(setting T) (string, error) {
					return defn.Update(ctx, w, setting)
				},
				setting,
				defn.SetETag,
				createOrUpdateRetriableErrors)
			if err != nil {
				return err
			}
		case accountSettingDefinition[T]:
			a, err := c.AccountClient()
			if err != nil {
				return err
			}
			res, err = retryOnEtagError(
				func(setting T) (string, error) {
					return defn.Update(ctx, a, setting)
				},
				setting,
				defn.SetETag,
				createOrUpdateRetriableErrors)
			if err != nil {
				return err
			}
		case accountWorkspaceSettingDefinition[T]:
			var err error
			res, err = retryOnEtagError(
				func(setting T) (string, error) {
					return defn.Update(ctx, c, setting)
				},
				setting,
				defn.SetETag,
				createOrUpdateRetriableErrors)
			if err != nil {
				return err
			}
		default:
			return fmt.Errorf("unexpected setting type: %T", defn)
		}
		d.Set(etagAttrName, res)
		d.SetId(defn.GetId(&setting))
		return nil
	}

	return common.Resource{
		Schema:                            resourceSchema,
		SkipProviderConfigStatePopulation: isAccountOnly,
		CustomizeDiff: func(ctx context.Context, d *schema.ResourceDiff, c *common.DatabricksClient) error {
			// Account-only settings have no workspace context, so skip the
			// workspace-tracking CustomizeDiff (ForceNew-on-workspace-change)
			// entirely for these resources.
			if isAccountOnly {
				return nil
			}
			return common.NamespaceCustomizeDiff(ctx, d, c)
		},
		Create: func(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient) error {
			var setting T
			return createOrUpdate(ctx, d, c, setting)
		},
		Read: func(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient) error {
			var res *T
			switch defn := defn.(type) {
			case workspaceSettingDefinition[T]:
				w, err := c.WorkspaceClientUnifiedProvider(ctx, d)
				if err != nil {
					return err
				}
				res, err = defn.Read(ctx, w, d.Get(etagAttrName).(string))
				if err != nil {
					return err
				}
			case accountSettingDefinition[T]:
				a, err := c.AccountClient()
				if err != nil {
					return err
				}
				res, err = defn.Read(ctx, a, d.Get(etagAttrName).(string))
				if err != nil {
					return err
				}
			case accountWorkspaceSettingDefinition[T]:
				var err error
				res, err = defn.Read(ctx, c, d.Get(etagAttrName).(string))
				if err != nil {
					return err
				}
			default:
				return fmt.Errorf("unexpected setting type: %T", defn)
			}
			err := common.StructToData(res, resourceSchema, d)
			if err != nil {
				return err
			}
			// Update the etag. The server will accept any etag and respond
			// with a response which is at least as recent as the etag.
			// Updating, while not always necessary, ensures that the
			// server responds with an updated response.
			d.Set(etagAttrName, defn.GetETag(res))
			return nil
		},
		Update: func(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient) error {
			var setting T
			defn.SetETag(&setting, d.Get(etagAttrName).(string))
			return createOrUpdate(ctx, d, c, setting)
		},
		Delete: func(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient) error {
			var etag string
			updateETag := func(req *string, newEtag string) { *req = newEtag }
			switch defn := defn.(type) {
			case workspaceSettingDefinition[T]:
				w, err := c.WorkspaceClientUnifiedProvider(ctx, d)
				if err != nil {
					return err
				}
				etag, err = retryOnEtagError(
					func(etag string) (string, error) {
						return defn.Delete(ctx, w, etag)
					},
					d.Get(etagAttrName).(string),
					updateETag,
					deleteRetriableErrors)
				if err != nil {
					return err
				}
			case accountSettingDefinition[T]:
				a, err := c.AccountClient()
				if err != nil {
					return err
				}
				etag, err = retryOnEtagError(
					func(etag string) (string, error) {
						return defn.Delete(ctx, a, etag)
					},
					d.Get(etagAttrName).(string),
					updateETag,
					deleteRetriableErrors)
				if err != nil {
					return err
				}
			case accountWorkspaceSettingDefinition[T]:
				var err error
				etag, err = retryOnEtagError(
					func(etag string) (string, error) {
						return defn.Delete(ctx, c, etag)
					},
					d.Get(etagAttrName).(string),
					updateETag,
					deleteRetriableErrors)
				if err != nil {
					return err
				}
			default:
				return fmt.Errorf("unexpected setting type: %T", defn)
			}
			d.Set(etagAttrName, etag)
			return nil
		},
	}
}
