package vector_search_index

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/databricks/databricks-sdk-go"
	"github.com/databricks/terraform-provider-databricks/common"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/databricks/databricks-sdk-go/apierr"
	"github.com/databricks/databricks-sdk-go/service/vectorsearch"
)

const defaultIndexProvisionTimeout = 75 * time.Minute
const defaultIndexDeletionTimeout = 15 * time.Minute

// deleteCallTimeout is the part of the create timeout that stays free for the
// delete call that follows a failed creation.
const deleteCallTimeout = 10 * time.Second

func waitForVectorSearchIndexDeletion(ctx context.Context, w *databricks.WorkspaceClient, searchIndexName string) error {
	return retry.RetryContext(ctx, defaultIndexDeletionTimeout, func() *retry.RetryError {
		_, err := w.VectorSearchIndexes.GetIndexByIndexName(ctx, searchIndexName)
		if err == nil {
			return retry.RetryableError(fmt.Errorf("vector search index %s is still not deleted", searchIndexName))
		}
		if errors.Is(err, apierr.ErrResourceDoesNotExist) || errors.Is(err, apierr.ErrNotFound) {
			return nil
		}
		return retry.NonRetryableError(fmt.Errorf("vector search index %w", err))
	})
}

func waitForSearchIndexCreation(ctx context.Context, w *databricks.WorkspaceClient, searchIndexName string, timeout time.Duration) error {
	return retry.RetryContext(ctx, timeout-deleteCallTimeout, func() *retry.RetryError {
		index, err := w.VectorSearchIndexes.GetIndexByIndexName(ctx, searchIndexName)
		if err != nil {
			return retry.NonRetryableError(err)
		}
		// We really need to depend on the detailed status of the index, but it's not available in the API yet
		if index.Status != nil && (index.Status.Ready || index.Status.IndexedRowCount > 0) {
			return nil
		}
		return retry.RetryableError(fmt.Errorf("vector search index %s is still pending", searchIndexName))
	})
}

type VectorSearchIndexSchemaStruct struct {
	vectorsearch.VectorIndex
	common.Namespace
}

func ResourceVectorSearchIndex() common.Resource {
	s := common.StructToSchema(
		VectorSearchIndexSchemaStruct{},
		func(s map[string]*schema.Schema) map[string]*schema.Schema {
			common.MustSchemaPath(s, "delta_sync_index_spec", "embedding_vector_columns").MinItems = 1
			exof := []string{"delta_sync_index_spec", "direct_access_index_spec"}
			s["delta_sync_index_spec"].ExactlyOneOf = exof
			s["direct_access_index_spec"].ExactlyOneOf = exof
			s["name"].DiffSuppressFunc = common.EqualFoldDiffSuppress
			common.CustomizeSchemaPath(s, "delta_sync_index_spec", "source_table").SetCustomSuppressDiff(common.EqualFoldDiffSuppress)
			common.CustomizeSchemaPath(s, "endpoint_name").SetRequired()
			common.CustomizeSchemaPath(s, "primary_key").SetRequired()
			common.CustomizeSchemaPath(s, "status").SetReadOnly()
			common.CustomizeSchemaPath(s, "creator").SetReadOnly()
			common.CustomizeSchemaPath(s, "name").SetRequired()
			common.CustomizeSchemaPath(s, "index_type").SetRequired()
			common.CustomizeSchemaPath(s, "delta_sync_index_spec", "pipeline_id").SetReadOnly()
			common.NamespaceCustomizeSchemaMap(s)
			return s
		})

	return common.Resource{
		CustomizeDiff: func(ctx context.Context, d *schema.ResourceDiff, c *common.DatabricksClient) error {
			return common.NamespaceCustomizeDiff(ctx, d, c)
		},
		Create: func(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient) error {
			w, err := c.WorkspaceClientUnifiedProvider(ctx, d)
			if err != nil {
				return err
			}
			var req vectorsearch.CreateVectorIndexRequest
			common.DataToStructPointer(d, s, &req)
			_, err = w.VectorSearchIndexes.CreateIndex(ctx, req)
			if err != nil {
				return err
			}
			err = waitForSearchIndexCreation(ctx, w, req.Name, d.Timeout(schema.TimeoutCreate))
			if err != nil {
				nestedErr := w.VectorSearchIndexes.DeleteIndexByIndexName(ctx, req.Name)
				if nestedErr != nil {
					log.Printf("[ERROR] Error cleaning up search index: %s", nestedErr.Error())
				}
				return err
			}
			d.SetId(req.Name)
			return nil
		},
		Read: func(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient) error {
			w, err := c.WorkspaceClientUnifiedProvider(ctx, d)
			if err != nil {
				return err
			}
			index, err := w.VectorSearchIndexes.GetIndexByIndexName(ctx, d.Id())
			if err != nil {
				return err
			}
			return common.StructToData(*index, s, d)
		},
		Delete: func(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient) error {
			w, err := c.WorkspaceClientUnifiedProvider(ctx, d)
			if err != nil {
				return err
			}
			err = w.VectorSearchIndexes.DeleteIndexByIndexName(ctx, d.Id())
			if err != nil {
				return err
			}
			return waitForVectorSearchIndexDeletion(ctx, w, d.Id())
		},
		Schema:        s,
		SchemaVersion: 0,
		Timeouts: &schema.ResourceTimeout{
			Create: schema.DefaultTimeout(defaultIndexProvisionTimeout),
		},
	}
}
