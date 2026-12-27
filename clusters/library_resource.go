package clusters

import (
	"github.com/databricks/databricks-sdk-go/service/compute"
	"github.com/databricks/terraform-provider-databricks/common"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type LibraryResource struct {
	compute.Library
	common.Namespace
}

func (LibraryResource) CustomizeSchemaResourceSpecific(s *common.CustomizableSchema) *common.CustomizableSchema {
	s.AddNewField("cluster_id", &schema.Schema{
		Type:     schema.TypeString,
		Required: true,
	})
	return s
}

const EggDeprecationWarning = "The `egg` library type is deprecated. Please use `whl` or `pypi` instead."

func (LibraryResource) CustomizeSchema(s *common.CustomizableSchema) *common.CustomizableSchema {
	common.NamespaceCustomizeSchema(s)
	s.SchemaPath("egg").SetDeprecated(EggDeprecationWarning)
	return s
}
