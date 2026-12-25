package mws_credentials

import (
	"context"

	"github.com/databricks/terraform-provider-databricks/common"
)

func DataSourceMwsCredentials() common.Resource {
	type mwsCredentialsData struct {
		Ids map[string]string `json:"ids,omitempty" tf:"computed"`
	}
	r := common.DataResource(mwsCredentialsData{}, func(ctx context.Context, e any, c *common.DatabricksClient) error {
		data := e.(*mwsCredentialsData)
		credentials, err := NewCredentialsAPI(ctx, c).List(c.Config.AccountID)
		if err != nil {
			return err
		}
		data.Ids = make(map[string]string)
		for _, v := range credentials {
			data.Ids[v.CredentialsName] = v.CredentialsID
		}
		return nil
	})
	r.SkipProviderConfigStatePopulation = true
	common.DeprecateProviderConfigInSchema(r.Schema)
	return r
}
