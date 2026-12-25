package token

import (
	"context"
	"log"
	"time"

	"github.com/databricks/terraform-provider-databricks/common"
	"github.com/databricks/terraform-provider-databricks/tokens"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// ResourceToken refreshes token in case it's expired
func ResourceToken() common.Resource {
	s := map[string]*schema.Schema{
		"lifetime_seconds": {
			Type:     schema.TypeInt,
			Optional: true,
			ForceNew: true,
		},
		"comment": {
			Type:     schema.TypeString,
			Optional: true,
			ForceNew: true,
		},
		"scopes": {
			Type:     schema.TypeSet,
			Elem:     &schema.Schema{Type: schema.TypeString},
			Optional: true,
			ForceNew: true,
		},
		"disable_autoscoping": {
			Type:     schema.TypeBool,
			Optional: true,
			ForceNew: true,
		},
		"effective_scopes": {
			Type:     schema.TypeSet,
			Elem:     &schema.Schema{Type: schema.TypeString},
			Computed: true,
		},
		"token_value": {
			Type:      schema.TypeString,
			Computed:  true,
			Sensitive: true,
		},
		"creation_time": {
			Type:     schema.TypeInt,
			Optional: true,
			Computed: true,
		},
		"expiry_time": {
			Type:     schema.TypeInt,
			Optional: true,
			Computed: true,
		},
		"token_id": {
			Type:     schema.TypeString,
			Optional: true,
			Computed: true,
		},
	}
	common.AddNamespaceInSchema(s)
	common.NamespaceCustomizeSchemaMap(s)
	return common.Resource{
		Schema:        s,
		CustomizeDiff: CustomizeDiff,
		Create: func(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient) error {
			if err := ValidateScopes(d.GetRawConfig()); err != nil {
				return err
			}
			newClient, err := c.DatabricksClientForUnifiedProvider(ctx, d)
			if err != nil {
				return err
			}
			lifeTimeSeconds := d.Get("lifetime_seconds").(int)
			tokenDuration := time.Duration(lifeTimeSeconds) * time.Second
			request := tokens.TokenRequest{
				Comment:            d.Get("comment").(string),
				Scopes:             ConfiguredScopes(d),
				DisableAutoscoping: d.Get("disable_autoscoping").(bool),
			}
			if seconds := int32(tokenDuration.Seconds()); seconds > 0 {
				request.LifetimeSeconds = seconds
			}
			api := tokens.NewTokensAPI(ctx, newClient)
			tokenResp, err := api.CreateWithRequest(request)
			if err != nil {
				return err
			}
			if err := CheckCreatedScopes(request.Scopes, tokenResp.TokenInfo, api.Delete); err != nil {
				return err
			}
			d.SetId(tokenResp.TokenInfo.TokenID)
			return d.Set("token_value", tokenResp.TokenValue)
		},
		Read: func(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient) error {
			newClient, err := c.DatabricksClientForUnifiedProvider(ctx, d)
			if err != nil {
				return err
			}
			tokenInfo, err := tokens.NewTokensAPI(ctx, newClient).Read(d.Id())
			if err != nil {
				err = common.IgnoreNotFoundError(err)
				if err != nil {
					return err
				}
				log.Printf("[INFO] token with id %s not found, recreating it", d.Id())
				d.SetId("")
				return nil
			}
			if err := common.StructToData(tokenInfo, s, d); err != nil {
				return err
			}
			// StructToData skips empty and unconfigured optional fields, which would hide scope drift.
			if err := d.Set("scopes", tokenInfo.Scopes); err != nil {
				return err
			}
			if tokenInfo.ExpiryTime > 0 && time.Now().UnixMilli() > tokenInfo.ExpiryTime {
				log.Printf("[INFO] token with id %s is expired, recreating it", d.Id())
				d.SetId("")
			}
			return nil
		},
		Delete: func(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient) error {
			newClient, err := c.DatabricksClientForUnifiedProvider(ctx, d)
			if err != nil {
				return err
			}
			return tokens.NewTokensAPI(ctx, newClient).Delete(d.Id())
		},
	}
}
