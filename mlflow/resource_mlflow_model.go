package mlflow

import (
	"context"
	"os"

	"github.com/databricks/databricks-sdk-go/service/ml"
	"github.com/databricks/terraform-provider-databricks/common"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type MlflowModelSchemaStruct struct {
	ml.CreateModelRequest
	common.Namespace
}

func setMlflowModelState(d *schema.ResourceData, s map[string]*schema.Schema, model *ml.ModelDatabricks) error {
	if err := common.StructToData(model, s, d); err != nil {
		return err
	}
	d.Set("registered_model_id", model.Id) // alias
	return nil
}

func ResourceMlflowModel() common.Resource {
	s := common.StructToSchema(
		MlflowModelSchemaStruct{},
		func(s map[string]*schema.Schema) map[string]*schema.Schema {
			s["name"].ForceNew = true
			s["registered_model_id"] = &schema.Schema{
				Computed: true,
				Type:     schema.TypeString,
			}
			common.NamespaceCustomizeSchemaMap(s)
			return s
		})

	resource := common.Resource{
		CustomizeDiff: func(ctx context.Context, d *schema.ResourceDiff, c *common.DatabricksClient) error {
			return common.NamespaceCustomizeDiff(ctx, d, c)
		},
		Create: func(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient) error {
			w, err := c.WorkspaceClientUnifiedProvider(ctx, d)
			if err != nil {
				return err
			}
			var req ml.CreateModelRequest
			common.DataToStructPointer(d, s, &req)
			res, err := w.ModelRegistry.CreateModel(ctx, req)
			if err != nil {
				return err
			}
			d.SetId(res.RegisteredModel.Name)
			return nil
		},
		Read: func(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient) error {
			w, err := c.WorkspaceClientUnifiedProvider(ctx, d)
			if err != nil {
				return err
			}
			var req ml.GetModelRequest
			common.DataToStructPointer(d, s, &req)
			req.Name = d.Id()
			res, err := w.ModelRegistry.GetModel(ctx, req)
			if err != nil {
				return err
			}
			return setMlflowModelState(d, s, res.RegisteredModelDatabricks)
		},
		Update: func(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient) error {
			w, err := c.WorkspaceClientUnifiedProvider(ctx, d)
			if err != nil {
				return err
			}
			var req ml.UpdateModelRequest
			common.DataToStructPointer(d, s, &req)
			_, err = w.ModelRegistry.UpdateModel(ctx, req)
			if err != nil {
				return err
			}
			return nil
		},
		Delete: func(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient) error {
			w, err := c.WorkspaceClientUnifiedProvider(ctx, d)
			if err != nil {
				return err
			}
			var req ml.DeleteModelRequest
			common.DataToStructPointer(d, s, &req)
			req.Name = d.Id()
			return w.ModelRegistry.DeleteModel(ctx, req)
		},
		Schema: s,
	}
	if modularSDKEnabled(os.Getenv("DATABRICKS_TF_MODULAR_SDK_RESOURCES")) {
		return modularMlflowModel(resource, s)
	}
	return resource
}
