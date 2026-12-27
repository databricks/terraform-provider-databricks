package entitlements

import (
	"context"
	"fmt"
	"strings"

	"github.com/databricks/terraform-provider-databricks/common"
	"github.com/databricks/terraform-provider-databricks/scim"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// ResourceGroup manages user groups
func ResourceEntitlements() common.Resource {
	type entity struct {
		GroupId string `json:"group_id,omitempty" tf:"force_new"`
		UserId  string `json:"user_id,omitempty" tf:"force_new"`
		SpnId   string `json:"service_principal_id,omitempty" tf:"force_new"`
	}
	entitlementSchema := common.StructToSchema(entity{},
		func(m map[string]*schema.Schema) map[string]*schema.Schema {
			scim.AddEntitlementsToSchema(m)
			alof := []string{"group_id", "user_id", "service_principal_id"}
			for _, field := range alof {
				m[field].AtLeastOneOf = alof
			}
			return m
		})
	scim.AddEntitlementsToSchema(entitlementSchema)
	common.AddNamespaceInSchema(entitlementSchema)
	common.NamespaceCustomizeSchemaMap(entitlementSchema)
	return common.Resource{
		CustomizeDiff: func(ctx context.Context, d *schema.ResourceDiff, c *common.DatabricksClient) error {
			return common.NamespaceCustomizeDiff(ctx, d, c)
		},
		Create: func(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient) error {
			newClient, err := c.DatabricksClientForUnifiedProvider(ctx, d)
			if err != nil {
				return err
			}
			err = patchEntitlements(ctx, d, newClient, "replace")
			if err != nil {
				return err
			}
			d.SetId(getId(d))
			return nil
		},
		Read: func(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient) error {
			newClient, err := c.DatabricksClientForUnifiedProvider(ctx, d)
			if err != nil {
				return err
			}
			split := strings.SplitN(d.Id(), "/", 2)
			if len(split) != 2 {
				return fmt.Errorf("ID must be two elements: %s", d.Id())
			}
			switch strings.ToLower(split[0]) {
			case "group":
				group, err := scim.NewGroupsAPI(ctx, newClient, "").Read(split[1], "entitlements")
				if err != nil {
					return err
				}
				d.Set("group_id", split[1])
				group.Entitlements.GenerateEmpty(d)
				return group.Entitlements.ReadIntoData(d)
			case "user":
				user, err := scim.NewUsersAPI(ctx, newClient, "").Read(split[1], "entitlements")
				if err != nil {
					return err
				}
				d.Set("user_id", split[1])
				user.Entitlements.GenerateEmpty(d)
				return user.Entitlements.ReadIntoData(d)
			case "spn":
				spn, err := scim.NewServicePrincipalsAPI(ctx, newClient, "").Read(split[1], "entitlements")
				if err != nil {
					return err
				}
				d.Set("service_principal_id", split[1])
				spn.Entitlements.GenerateEmpty(d)
				return spn.Entitlements.ReadIntoData(d)
			}
			return nil
		},
		Update: func(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient) error {
			newClient, err := c.DatabricksClientForUnifiedProvider(ctx, d)
			if err != nil {
				return err
			}
			return patchEntitlements(ctx, d, newClient, "replace")
		},
		Delete: func(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient) error {
			newClient, err := c.DatabricksClientForUnifiedProvider(ctx, d)
			if err != nil {
				return err
			}
			return patchEntitlements(ctx, d, newClient, "remove")
		},
		Schema: entitlementSchema,
	}
}

func getId(d *schema.ResourceData) string {
	groupId := d.Get("group_id").(string)
	userId := d.Get("user_id").(string)
	spnId := d.Get("service_principal_id").(string)
	if groupId != "" {
		return "group/" + groupId
	}
	if userId != "" {
		return "user/" + userId
	}
	if spnId != "" {
		return "spn/" + spnId
	}
	return ""
}

func patchEntitlements(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient, op string) error {
	groupId := d.Get("group_id").(string)
	userId := d.Get("user_id").(string)
	spnId := d.Get("service_principal_id").(string)
	entitlements := scim.ReadEntitlementsFromData(d)
	if len(entitlements) == 1 && entitlements[0].Value == "" && op == "remove" {
		// No updates are needed, so return early
		return nil
	}
	request := scim.PatchRequestComplexValue([]scim.PatchOperation{
		{
			Op:    op,
			Path:  "entitlements",
			Value: entitlements,
		},
	})
	if groupId != "" {
		groupsAPI := scim.NewGroupsAPI(ctx, c, "")
		err := groupsAPI.UpdateEntitlements(groupId, request)
		if err != nil && !isNoEntitlementsError(err) {
			return err
		}
	}
	if userId != "" {
		usersAPI := scim.NewUsersAPI(ctx, c, "")
		err := usersAPI.UpdateEntitlements(userId, request)
		if err != nil && !isNoEntitlementsError(err) {
			return err
		}
	}
	if spnId != "" {
		spnAPI := scim.NewServicePrincipalsAPI(ctx, c, "")
		err := spnAPI.UpdateEntitlements(spnId, request)
		if err != nil && !isNoEntitlementsError(err) {
			return err
		}
	}
	return nil
}

// isNoEntitlementsError reports whether err is the SCIM API error for an
// entitlements patch on a principal that has no entitlements.
func isNoEntitlementsError(err error) bool {
	return err != nil && strings.Contains(err.Error(), "invalidPath No such attribute with the name : entitlements in the current resource")
}
