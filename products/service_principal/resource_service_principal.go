package service_principal

import (
	"context"
	"fmt"
	"strings"

	"github.com/databricks/databricks-sdk-go/apierr"
	"github.com/databricks/terraform-provider-databricks/common"
	"golang.org/x/exp/slices"

	"github.com/databricks/terraform-provider-databricks/scim"
	"github.com/databricks/terraform-provider-databricks/workspace"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// ResourceServicePrincipal manages service principals within workspace
func ResourceServicePrincipal() common.Resource {
	type entity struct {
		ApplicationID string `json:"application_id,omitempty" tf:"computed,force_new"`
		DisplayName   string `json:"display_name,omitempty" tf:"computed"`
		Active        bool   `json:"active,omitempty"`
		ExternalID    string `json:"external_id,omitempty" tf:"suppress_diff"`
	}
	servicePrincipalSchema := common.StructToSchema(entity{},
		func(m map[string]*schema.Schema) map[string]*schema.Schema {
			scim.AddEntitlementsToSchema(m)
			common.AddApiField(m)
			m["active"].Default = true
			m["force"] = &schema.Schema{
				Type:     schema.TypeBool,
				Optional: true,
			}
			m["home"] = &schema.Schema{
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			}
			m["repos"] = &schema.Schema{
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			}
			m["force_delete_repos"] = &schema.Schema{
				Type:     schema.TypeBool,
				Optional: true,
			}
			m["force_delete_home_dir"] = &schema.Schema{
				Type:     schema.TypeBool,
				Optional: true,
			}
			m["disable_as_user_deletion"] = &schema.Schema{
				Type:     schema.TypeBool,
				Optional: true,
			}
			m["acl_principal_id"] = &schema.Schema{
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			}
			m["application_id"].AtLeastOneOf = []string{"application_id", "display_name"}
			m["display_name"].AtLeastOneOf = []string{"application_id", "display_name"}
			return m
		})
	common.AddNamespaceInSchema(servicePrincipalSchema)
	common.NamespaceCustomizeSchemaMap(servicePrincipalSchema)
	spFromData := func(d *schema.ResourceData) scim.User {
		var u entity
		common.DataToStructPointer(d, servicePrincipalSchema, &u)
		return scim.User{
			ApplicationID: u.ApplicationID,
			DisplayName:   u.DisplayName,
			Active:        u.Active,
			Entitlements:  scim.ReadEntitlementsFromData(d),
			ExternalID:    u.ExternalID,
		}
	}
	return common.Resource{
		IsDual: true,
		Schema: servicePrincipalSchema,
		CustomizeDiff: func(ctx context.Context, d *schema.ResourceDiff, c *common.DatabricksClient) error {
			return common.CustomizeDiffDualResources(ctx, d, c)
		},
		Create: func(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient) error {
			c, err := c.DatabricksClientForDualResource(ctx, d)
			if err != nil {
				return err
			}
			sp := spFromData(d)
			spAPI := scim.NewServicePrincipalsAPI(ctx, c, common.GetApiLevel(d))
			servicePrincipal, err := spAPI.Create(sp)
			if err != nil {
				return createForceOverridesManuallyAddedServicePrincipal(err, d, spAPI, sp)
			}
			d.SetId(servicePrincipal.ID)
			return nil
		},
		Read: func(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient) error {
			c, err := c.DatabricksClientForDualResource(ctx, d)
			if err != nil {
				return err
			}
			spAPI := scim.NewServicePrincipalsAPI(ctx, c, common.GetApiLevel(d))
			sp, err := spAPI.Read(d.Id(), scim.UserAttributes)
			if err != nil {
				return err
			}
			scim.SetCommonUserFields(d, sp, sp.ApplicationID)
			d.Set("acl_principal_id", fmt.Sprintf("servicePrincipals/%s", sp.ApplicationID))
			d.Set("application_id", sp.ApplicationID)
			return sp.Entitlements.ReadIntoData(d)
		},
		Update: func(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient) error {
			c, err := c.DatabricksClientForDualResource(ctx, d)
			if err != nil {
				return err
			}
			var applicationId string
			if c.IsAzure() {
				applicationId = d.Get("application_id").(string)
			}
			spAPI := scim.NewServicePrincipalsAPI(ctx, c, common.GetApiLevel(d))
			return spAPI.Update(d.Id(), scim.User{
				DisplayName:   d.Get("display_name").(string),
				Active:        d.Get("active").(bool),
				Entitlements:  scim.ReadEntitlementsFromData(d),
				ExternalID:    d.Get("external_id").(string),
				ApplicationID: applicationId,
			})
		},
		Delete: func(ctx context.Context, d *schema.ResourceData, c *common.DatabricksClient) error {
			c, err := c.DatabricksClientForDualResource(ctx, d)
			if err != nil {
				return err
			}
			spAPI := scim.NewServicePrincipalsAPI(ctx, c, common.GetApiLevel(d))
			appId := d.Get("application_id").(string)
			isAccount := common.IsAccountLevel(d, c)
			isForceDeleteRepos := d.Get("force_delete_repos").(bool)
			isForceDeleteHomeDir := d.Get("force_delete_home_dir").(bool)
			// Determine if disable or delete
			var isDisable bool
			if isDisableP, exists := d.GetOkExists("disable_as_user_deletion"); exists {
				isDisable = isDisableP.(bool)
			} else {
				// Default is true for Account SCIM, false otherwise
				isDisable = isAccount
			}
			// Validate input
			if !isAccount && isDisable && isForceDeleteRepos {
				return fmt.Errorf("force_delete_repos: cannot force delete if disable_as_user_deletion is set")
			}
			if !isAccount && isDisable && isForceDeleteHomeDir {
				return fmt.Errorf("force_delete_home_dir: cannot force delete if disable_as_user_deletion is set")
			}
			// Disable or delete
			if isDisable {
				r := scim.PatchRequestWithValue("replace", "active", "false")
				err = spAPI.Patch(d.Id(), r)
			} else {
				err = spAPI.Delete(d.Id())
			}
			if err != nil {
				return err
			}
			// Handle force delete flags
			if !isAccount && !isDisable {
				if isForceDeleteRepos {
					err = workspace.NewNotebooksAPI(ctx, c).Delete(fmt.Sprintf("/Repos/%v", appId), true)
					if err != nil && !apierr.IsMissing(err) {
						return fmt.Errorf("force_delete_repos: %s", err.Error())
					}
				}
				if isForceDeleteHomeDir {
					err = workspace.NewNotebooksAPI(ctx, c).Delete(fmt.Sprintf("/Users/%v", appId), true)
					if err != nil && !apierr.IsMissing(err) {
						return fmt.Errorf("force_delete_home_dir: %s", err.Error())
					}
				}
			}
			return nil
		},
	}
}

func createForceOverridesManuallyAddedServicePrincipal(err error, d *schema.ResourceData, spAPI scim.ServicePrincipalsAPI, u scim.User) error {
	forceCreate := d.Get("force").(bool)
	if !forceCreate {
		return err
	}
	// corner-case for overriding manually provisioned service principals
	knownErrs := []string{
		fmt.Sprintf("Service principal with application ID %s already exists.", u.ApplicationID),
		fmt.Sprintf("User with email %s already exists in this account", u.ApplicationID),
	}
	if !slices.Contains(knownErrs, err.Error()) {
		return err
	}
	spList, err := spAPI.Filter(fmt.Sprintf(`applicationId eq "%s"`, strings.ReplaceAll(u.ApplicationID, "'", "")), true)
	if err != nil {
		return err
	}
	if len(spList) == 0 {
		return fmt.Errorf("cannot find SP with ID %s for force import", u.ApplicationID)
	}
	sp := spList[0]
	d.SetId(sp.ID)
	return spAPI.Update(d.Id(), u)
}
