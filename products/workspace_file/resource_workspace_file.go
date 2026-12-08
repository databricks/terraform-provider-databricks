package workspace_file

import (
	"bytes"
	"context"
	"log"
	"path/filepath"

	"github.com/databricks/databricks-sdk-go/apierr"
	"github.com/databricks/databricks-sdk-go/service/workspace"
	"github.com/databricks/terraform-provider-databricks/common"
	tfworkspace "github.com/databricks/terraform-provider-databricks/workspace"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func workspaceFileUploadOptionFunc(i *workspace.Import) {
	i.Format = "RAW"
	i.Overwrite = true
	i.ForceSendFields = []string{"Content"}
}

// ResourceWorkspaceFile manages files in workspace
func ResourceWorkspaceFile() common.Resource {
	s := tfworkspace.FileContentSchema(map[string]*schema.Schema{
		"url": {
			Type:     schema.TypeString,
			Computed: true,
		},
		"object_id": {
			Type:     schema.TypeInt,
			Optional: true,
			Computed: true,
		},
		"workspace_path": {
			Type:     schema.TypeString,
			Computed: true,
		},
	})
	common.AddNamespaceInSchema(s)
	common.NamespaceCustomizeSchemaMap(s)
	return common.Resource{
		Schema:        s,
		SchemaVersion: 1,
		CustomizeDiff: func(ctx context.Context, d *schema.ResourceDiff, c *common.DatabricksClient) error {
			return common.NamespaceCustomizeDiff(ctx, d, c)
		},
		Create: func(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient) error {
			content, err := tfworkspace.ReadContent(d)
			if err != nil {
				return err
			}
			client, err := c.WorkspaceClientUnifiedProvider(ctx, d)
			if err != nil {
				return err
			}
			path := d.Get("path").(string)
			err = client.Workspace.Upload(ctx, path, bytes.NewReader(content), workspaceFileUploadOptionFunc)
			if err != nil {
				// If upload failed, check if the parent folder is missing and create it.
				parent := filepath.ToSlash(filepath.Dir(path))
				_, errStatus := client.Workspace.GetStatusByPath(ctx, parent)
				if errStatus != nil && apierr.IsMissing(errStatus) {
					log.Printf("[DEBUG] Parent folder '%s' doesn't exist, creating...", parent)
					if errStatus = client.Workspace.MkdirsByPath(ctx, parent); errStatus != nil {
						return errStatus
					}
					err = client.Workspace.Upload(ctx, path, bytes.NewReader(content), workspaceFileUploadOptionFunc)
				}
				if err != nil {
					return err
				}
			}
			d.SetId(path)
			return nil
		},
		Read: func(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient) error {
			client, err := c.WorkspaceClientUnifiedProvider(ctx, d)
			if err != nil {
				return err
			}
			objectStatus, err := common.RetryOnTimeout(ctx, func(ctx context.Context) (*workspace.ObjectInfo, error) {
				return client.Workspace.GetStatusByPath(ctx, d.Id())
			})
			if err != nil {
				return err
			}
			tfworkspace.SetWorkspaceObjectComputedProperties(d, c)
			return common.StructToData(objectStatus, s, d)
		},
		Update: func(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient) error {
			client, err := c.WorkspaceClientUnifiedProvider(ctx, d)
			if err != nil {
				return err
			}
			content, err := tfworkspace.ReadContent(d)
			if err != nil {
				return err
			}
			return client.Workspace.Upload(ctx, d.Id(), bytes.NewReader(content), workspaceFileUploadOptionFunc)
		},
		Delete: func(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient) error {
			client, err := c.WorkspaceClientUnifiedProvider(ctx, d)
			if err != nil {
				return err
			}
			return client.Workspace.Delete(ctx, workspace.Delete{Path: d.Id(), Recursive: false})
		},
	}
}
