package obo_token

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/databricks/terraform-provider-databricks/common"
	"github.com/databricks/terraform-provider-databricks/products/token"
	"github.com/databricks/terraform-provider-databricks/tokens"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type OboToken struct {
	ApplicationID      string   `json:"application_id"`
	LifetimeSeconds    int32    `json:"lifetime_seconds,omitempty"`
	Comment            string   `json:"comment,omitempty"`
	Scopes             []string `json:"scopes,omitempty" tf:"slice_set,force_new"`
	DisableAutoscoping bool     `json:"disable_autoscoping,omitempty" tf:"force_new"`
}

func NewTokenManagementAPI(ctx context.Context, m any) TokenManagementAPI {
	return TokenManagementAPI{m.(*common.DatabricksClient), ctx}
}

type TokenManagementAPI struct {
	client  *common.DatabricksClient
	context context.Context
}

func (a TokenManagementAPI) CreateTokenOnBehalfOfServicePrincipal(request OboToken) (token tokens.TokenResponse, err error) {
	err = a.client.Post(a.context, "/token-management/on-behalf-of/tokens", request, &token, a.client.AddWorkspaceIdHeader)
	return
}

func (a TokenManagementAPI) Delete(tokenID string) error {
	err := a.client.Delete(a.context, fmt.Sprintf("/token-management/tokens/%s", tokenID), map[string]any{}, a.client.AddWorkspaceIdHeader)
	return common.IgnoreNotFoundError(err) // ignore not found error on delete, as it is idempotent
}

func (a TokenManagementAPI) Read(tokenID string) (ti tokens.TokenResponse, err error) {
	err = a.client.Get(a.context, fmt.Sprintf("/token-management/tokens/%s", tokenID), nil, &ti, a.client.AddWorkspaceIdHeader)
	return
}

func ResourceOboToken() common.Resource {
	oboTokenSchema := common.StructToSchema(OboToken{},
		func(m map[string]*schema.Schema) map[string]*schema.Schema {
			m["effective_scopes"] = &schema.Schema{
				Type:     schema.TypeSet,
				Elem:     &schema.Schema{Type: schema.TypeString},
				Computed: true,
			}
			m["token_value"] = &schema.Schema{
				Type:      schema.TypeString,
				Computed:  true,
				Sensitive: true,
			}
			return m
		})
	common.AddNamespaceInSchema(oboTokenSchema)
	common.NamespaceCustomizeSchemaMap(oboTokenSchema)
	return common.Resource{
		Schema:        oboTokenSchema,
		CustomizeDiff: token.CustomizeDiff,
		Create: func(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient) error {
			if err := token.ValidateScopes(d.GetRawConfig()); err != nil {
				return err
			}
			newClient, err := c.DatabricksClientForUnifiedProvider(ctx, d)
			if err != nil {
				return err
			}
			var request OboToken
			common.DataToStructPointer(d, oboTokenSchema, &request)
			request.Scopes = token.ConfiguredScopes(d)
			api := NewTokenManagementAPI(ctx, newClient)
			ot, err := api.CreateTokenOnBehalfOfServicePrincipal(request)
			if err != nil {
				return err
			}
			if err := token.CheckCreatedScopes(request.Scopes, ot.TokenInfo, api.Delete); err != nil {
				return err
			}
			d.SetId(ot.TokenInfo.TokenID)
			return d.Set("token_value", ot.TokenValue)
		},
		Read: func(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient) error {
			newClient, err := c.DatabricksClientForUnifiedProvider(ctx, d)
			if err != nil {
				return err
			}
			ot, err := NewTokenManagementAPI(ctx, newClient).Read(d.Id())
			if err != nil {
				err = common.IgnoreNotFoundError(err)
				if err != nil {
					return err
				}
				log.Printf("[INFO] OBO token with id %s not found, recreating it", d.Id())
				d.SetId("")
			} else { // check if token is expired
				if ot.TokenInfo.ExpiryTime > 0 && time.Now().UnixMilli() > ot.TokenInfo.ExpiryTime {
					log.Printf("[INFO] OBO token with id %s is expired, recreating it", d.Id())
					d.SetId("")
				}
			}
			if d.Id() != "" {
				// set comment only if token exists
				d.Set("comment", ot.TokenInfo.Comment)
				if err := d.Set("scopes", ot.TokenInfo.Scopes); err != nil {
					return err
				}
				return d.Set("effective_scopes", ot.TokenInfo.EffectiveScopes)
			}
			return nil
		},
		Delete: func(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient) error {
			newClient, err := c.DatabricksClientForUnifiedProvider(ctx, d)
			if err != nil {
				return err
			}
			return NewTokenManagementAPI(ctx, newClient).Delete(d.Id())
		},
	}
}
