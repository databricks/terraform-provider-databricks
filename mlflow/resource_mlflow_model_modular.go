package mlflow

import (
	"context"

	"github.com/databricks/databricks-sdk-go/service/ml"
	"github.com/databricks/sdk-go/modelregistry/v1"
	"github.com/databricks/sdk-go/options/call"
	"github.com/databricks/terraform-provider-databricks/common"
	"github.com/databricks/terraform-provider-databricks/sdk-go-utility"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type modularModelResource struct {
	schema  map[string]*schema.Schema
	factory sdkgoutility.ClientFactory
}

func modularMlflowModel(resource common.Resource, s map[string]*schema.Schema) common.Resource {
	impl := &modularModelResource{schema: s}
	resource.Create = impl.create
	resource.Read = impl.read
	resource.Update = impl.update
	resource.Delete = impl.delete
	return resource
}

func (m *modularModelResource) create(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient) error {
	registry, err := m.registry(ctx, d, c)
	if err != nil {
		return err
	}
	var req ml.CreateModelRequest
	common.DataToStructPointer(d, m.schema, &req)
	res, err := registry.CreateRegisteredModel(ctx, createRegisteredModelRequest(req), disableModularRetries())
	if err != nil {
		return sdkgoutility.ClassicError(err)
	}
	model := classicModel(res.RegisteredModel)
	d.SetId(model.Name)
	return nil
}

func (m *modularModelResource) read(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient) error {
	registry, err := m.registry(ctx, d, c)
	if err != nil {
		return err
	}
	var req ml.GetModelRequest
	common.DataToStructPointer(d, m.schema, &req)
	req.Name = d.Id()
	res, err := registry.GetRegisteredModelDatabricks(ctx, modelregistry.GetRegisteredModelDatabricksRequest{Name: new(req.Name)}, disableModularRetries())
	if err != nil {
		return sdkgoutility.ClassicError(err)
	}
	return setMlflowModelState(d, m.schema, classicDatabricksModel(res.RegisteredModelDatabricks))
}

func (m *modularModelResource) update(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient) error {
	registry, err := m.registry(ctx, d, c)
	if err != nil {
		return err
	}
	var req ml.UpdateModelRequest
	common.DataToStructPointer(d, m.schema, &req)
	_, err = registry.UpdateRegisteredModel(ctx, updateRegisteredModelRequest(req), disableModularRetries())
	return sdkgoutility.ClassicError(err)
}

func (m *modularModelResource) delete(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient) error {
	registry, err := m.registry(ctx, d, c)
	if err != nil {
		return err
	}
	var req ml.DeleteModelRequest
	common.DataToStructPointer(d, m.schema, &req)
	req.Name = d.Id()
	_, err = registry.DeleteRegisteredModel(ctx, modelregistry.DeleteRegisteredModelRequest{Name: new(req.Name)}, disableModularRetries())
	return sdkgoutility.ClassicError(err)
}

// The bridge already applies the classic client's retry policy.
func disableModularRetries() call.Option {
	return call.WithDisableRetry()
}

func (m *modularModelResource) registry(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient) (*modelregistry.Client, error) {
	w, err := c.WorkspaceClientUnifiedProvider(ctx, d)
	if err != nil {
		return nil, err
	}
	options, err := m.factory.Options(w.Config, normalizeModelResponse)
	if err != nil {
		return nil, err
	}
	return modelregistry.NewClient(ctx, options...)
}
