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
		Schema: s,
		CustomizeDiff: func(ctx context.Context, d *schema.ResourceDiff, c *common.DatabricksClient) error {
			return common.NamespaceCustomizeDiff(ctx, d, c)
		},
		Create: func(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient) error {
			newClient, err := c.DatabricksClientForUnifiedProvider(ctx, d)
			if err != nil {
				return err
			}
			comment := d.Get("comment").(string)
			lifeTimeSeconds := d.Get("lifetime_seconds").(int)
			tokenDuration := time.Duration(lifeTimeSeconds) * time.Second
			tokenResp, err := tokens.NewTokensAPI(ctx, newClient).Create(tokenDuration, comment)
			if err != nil {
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
			err = common.StructToData(tokenInfo, s, d)
			if err != nil {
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
