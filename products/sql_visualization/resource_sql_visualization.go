package sql_visualization

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"strings"

	"github.com/databricks/terraform-provider-databricks/common"
	"github.com/databricks/terraform-provider-databricks/sql"
	"github.com/databricks/terraform-provider-databricks/sql/api"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// VisualizationEntity defines the parameters that can be set in the resource.
type VisualizationEntity struct {
	QueryID         string `json:"query_id" tf:"force_new"`
	VisualizationID string `json:"visualization_id,omitempty" tf:"computed,force_new"`

	Type        string `json:"type"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Options     string `json:"options"`
	QueryPlan   string `json:"query_plan,omitempty"`
}

func (v *VisualizationEntity) toAPIObject(schema map[string]*schema.Schema, data *schema.ResourceData) (*api.Visualization, error) {
	// Extract from ResourceData.
	common.DataToStructPointer(data, schema, v)

	// Transform to API object.
	var av api.Visualization

	av.QueryID = v.QueryID
	av.Type = strings.ToUpper(v.Type)
	av.Name = v.Name
	av.Description = v.Description
	av.Options = json.RawMessage(v.Options)
	if v.QueryPlan != "" {
		av.QueryPlan = json.RawMessage(v.QueryPlan)
	}
	return &av, nil
}

func (v *VisualizationEntity) fromAPIObject(av *api.Visualization, schema map[string]*schema.Schema, data *schema.ResourceData) error {
	// Copy from API object.
	v.QueryID = av.QueryID
	v.VisualizationID = av.ID.String()
	v.Type = strings.ToLower(av.Type)
	v.Name = av.Name
	v.Description = av.Description
	v.Options = string(av.Options)

	// If the query plan attribute is not set; it may come back as `null` from the API.
	if av.QueryPlan != nil && !bytes.Equal(av.QueryPlan, []byte("null")) {
		v.QueryPlan = string(av.QueryPlan)
	}

	// Transform to ResourceData.
	return common.StructToData(*v, schema, data)
}

func jsonRemarshal(in []byte) ([]byte, error) {
	var v any
	if len(in) == 0 {
		return in, nil
	}
	err := json.Unmarshal(in, &v)
	if err != nil {
		return nil, err
	}
	out, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func suppressWhitespaceChangesInJSON(_, old, new string, d *schema.ResourceData) bool {
	oldp, err := jsonRemarshal([]byte(old))
	if err != nil {
		log.Printf("[WARN] Unable to remarshal value %#v", old)
		return false
	}
	newp, err := jsonRemarshal([]byte(new))
	if err != nil {
		log.Printf("[WARN] Unable to remarshal value %#v", new)
		return false
	}
	return bytes.Equal(oldp, newp)
}

func ResourceSqlVisualization() common.Resource {
	p := common.NewPairSeparatedID("query_id", "visualization_id", "/")
	s := common.StructToSchema(
		VisualizationEntity{},
		func(m map[string]*schema.Schema) map[string]*schema.Schema {
			// We care only about logical changes to the JSON payload in `options` and `query_plan`.
			m["options"].DiffSuppressFunc = suppressWhitespaceChangesInJSON
			m["query_plan"].DiffSuppressFunc = suppressWhitespaceChangesInJSON
			return m
		})
	common.AddNamespaceInSchema(s)
	common.NamespaceCustomizeSchemaMap(s)

	return common.Resource{
		DeprecationMessage: "This resource is deprecated and will be removed in future. Please switch to databricks_dashboard to author new AI/BI dashboards using the latest tooling.",
		CustomizeDiff: func(ctx context.Context, d *schema.ResourceDiff, c *common.DatabricksClient) error {
			return common.NamespaceCustomizeDiff(ctx, d, c)
		},
		Create: func(ctx context.Context, data *schema.ResourceData, c *common.DatabricksClient) error {
			newClient, err := c.DatabricksClientForUnifiedProvider(ctx, data)
			if err != nil {
				return err
			}
			var v VisualizationEntity
			av, err := v.toAPIObject(s, data)
			if err != nil {
				return err
			}

			err = sql.NewVisualizationAPI(ctx, newClient).Create(av)
			if err != nil {
				return err
			}

			// Convert API object back to resource data.
			// This includes setting the `visualization_id`, which is
			// needed to synthesize the composite resource identifier.
			err = v.fromAPIObject(av, s, data)
			if err != nil {
				return err
			}

			// Set composite resource identifier.
			p.Pack(data)
			return nil
		},
		Read: func(ctx context.Context, data *schema.ResourceData, c *common.DatabricksClient) error {
			newClient, err := c.DatabricksClientForUnifiedProvider(ctx, data)
			if err != nil {
				return err
			}
			queryID, visualizationID, err := p.Unpack(data)
			if err != nil {
				return err
			}

			av, err := sql.NewVisualizationAPI(ctx, newClient).Read(queryID, visualizationID)
			if err != nil {
				return err
			}

			var v VisualizationEntity
			return v.fromAPIObject(av, s, data)
		},
		Update: func(ctx context.Context, data *schema.ResourceData, c *common.DatabricksClient) error {
			newClient, err := c.DatabricksClientForUnifiedProvider(ctx, data)
			if err != nil {
				return err
			}
			_, visualizationID, err := p.Unpack(data)
			if err != nil {
				return err
			}

			var v VisualizationEntity
			av, err := v.toAPIObject(s, data)
			if err != nil {
				return err
			}

			return sql.NewVisualizationAPI(ctx, newClient).Update(visualizationID, av)
		},
		Delete: func(ctx context.Context, data *schema.ResourceData, c *common.DatabricksClient) error {
			newClient, err := c.DatabricksClientForUnifiedProvider(ctx, data)
			if err != nil {
				return err
			}
			_, visualizationID, err := p.Unpack(data)
			if err != nil {
				return err
			}
			return sql.NewVisualizationAPI(ctx, newClient).Delete(visualizationID)
		},
		Schema: s,
	}
}
