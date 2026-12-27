package user

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/databricks/terraform-provider-databricks/common"
	"github.com/databricks/terraform-provider-databricks/scim"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// nonAlphanumeric matches each character of a user name that the alphanumeric
// attribute replaces with an underscore.
var nonAlphanumeric = regexp.MustCompile(`\W`)

func getUser(usersAPI scim.UsersAPI, id, name string) (user scim.User, err error) {
	if id != "" {
		return usersAPI.Read(id, "userName,displayName,externalId,applicationId,active")
	}
	userList, err := usersAPI.Filter(fmt.Sprintf(`userName eq "%s"`, name), true)
	if err != nil {
		return
	}
	if len(userList) == 0 {
		err = fmt.Errorf("cannot find user %s", name)
		return
	}
	user = userList[0]
	return
}

// DataSourceUser returns information about user specified by user name
func DataSourceUser() common.Resource {
	s := map[string]*schema.Schema{
		"user_name": {
			Type:         schema.TypeString,
			ExactlyOneOf: []string{"user_name", "user_id"},
			Optional:     true,
		},
		"user_id": {
			Type:         schema.TypeString,
			ExactlyOneOf: []string{"user_name", "user_id"},
			Optional:     true,
		},
		"home": {
			Type:     schema.TypeString,
			Computed: true,
		},
		"repos": {
			Type:     schema.TypeString,
			Computed: true,
		},
		"display_name": {
			Type:     schema.TypeString,
			Computed: true,
		},
		"alphanumeric": {
			Type:     schema.TypeString,
			Computed: true,
		},
		"external_id": {
			Type:     schema.TypeString,
			Computed: true,
		},
		"application_id": {
			Type:     schema.TypeString,
			Computed: true,
		},
		"acl_principal_id": {
			Type:     schema.TypeString,
			Computed: true,
		},
		"active": {
			Type:     schema.TypeBool,
			Computed: true,
		},
	}
	common.AddApiField(s)
	common.AddNamespaceInSchema(s)
	common.NamespaceCustomizeSchemaMap(s)
	return common.Resource{
		IsDual: true,
		Schema: s,
		Read: func(ctx context.Context, d *schema.ResourceData, m *common.DatabricksClient) error {
			if err := common.ValidateApiLevelForUnifiedHostFromData(d, m); err != nil {
				return err
			}
			newClient, err := m.DatabricksClientForDualResource(ctx, d)
			if err != nil {
				return err
			}
			usersAPI := scim.NewUsersAPI(ctx, newClient, common.GetApiLevel(d))
			user, err := getUser(usersAPI, d.Get("user_id").(string), d.Get("user_name").(string))
			if err != nil {
				return err
			}
			d.Set("user_name", user.UserName)
			d.Set("display_name", user.DisplayName)
			d.Set("home", fmt.Sprintf("/Users/%s", user.UserName))
			d.Set("repos", fmt.Sprintf("/Repos/%s", user.UserName))
			d.Set("acl_principal_id", fmt.Sprintf("users/%s", user.UserName))
			d.Set("external_id", user.ExternalID)
			d.Set("application_id", user.ApplicationID)
			d.Set("active", user.Active)
			splits := strings.Split(user.UserName, "@")
			norm := nonAlphanumeric.ReplaceAllLiteralString(splits[0], "_")
			norm = strings.ToLower(norm)
			d.Set("alphanumeric", norm)
			d.SetId(user.ID)
			return nil
		},
	}
}
