package notebook

import (
	"context"

	"github.com/databricks/terraform-provider-databricks/common"
	"github.com/databricks/terraform-provider-databricks/workspace"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// DataSourceNotebookPaths ...
func DataSourceNotebookPaths() common.Resource {
	s := map[string]*schema.Schema{
		"path": {
			Type:     schema.TypeString,
			Required: true,
			ForceNew: true,
		},
		"recursive": {
			Type:     schema.TypeBool,
			Required: true,
			ForceNew: true,
		},
		"notebook_path_list": {
			Type:     schema.TypeSet,
			Computed: true,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"language": {
						Type:     schema.TypeString,
						Optional: true,
					},
					"path": {
						Type:     schema.TypeString,
						Optional: true,
					},
				},
			},
			Set: workspace.PathListHash,
		},
	}
	common.AddNamespaceInSchema(s)
	common.NamespaceCustomizeSchemaMap(s)
	return common.Resource{
		Schema: s,
		Read: func(ctx context.Context, d *schema.ResourceData, m *common.DatabricksClient) error {
			newClient, err := m.DatabricksClientForUnifiedProvider(ctx, d)
			if err != nil {
				return err
			}
			path := d.Get("path").(string)
			recursive := d.Get("recursive").(bool)
			notebookList, err := workspace.NewNotebooksAPI(ctx, newClient).List(path, recursive, false)
			if err != nil {
				return err
			}
			d.SetId(path)
			var notebookPathList []map[string]string
			for _, v := range notebookList {
				if v.ObjectType == workspace.Notebook {
					notebookPathMap := map[string]string{}
					notebookPathMap["path"] = v.Path
					notebookPathMap["language"] = string(v.Language)
					notebookPathList = append(notebookPathList, notebookPathMap)
				}
			}
			// nolint
			d.Set("notebook_path_list", notebookPathList)
			return nil
		},
	}
}
