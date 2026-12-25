package node_type

import (
	"context"
	"log"

	"github.com/databricks/databricks-sdk-go"
	"github.com/databricks/terraform-provider-databricks/clusters"
	"github.com/databricks/terraform-provider-databricks/common"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// DataSourceNodeType returns smallest node depedning on the cloud
func DataSourceNodeType() common.Resource {
	return common.WorkspaceDataWithCustomizeFunc(func(ctx context.Context, data *clusters.NodeTypeRequest, w *databricks.WorkspaceClient) error {
		nodeType, err := clusters.SmallestNodeType(ctx, *data, w)
		if err != nil {
			return err
		}
		data.Id = nodeType
		log.Printf("[DEBUG] smallest node: %s", data.Id)
		return nil
	}, func(s map[string]*schema.Schema) map[string]*schema.Schema {
		common.CustomizeSchemaPath(s, "graviton").SetDeprecated("Use `arm` instead")
		common.NamespaceCustomizeSchemaMap(s)
		return s
	})
}
