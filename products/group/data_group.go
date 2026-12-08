package group

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/databricks/terraform-provider-databricks/common"
	"github.com/databricks/terraform-provider-databricks/scim"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

// DataSourceGroup returns information about group specified by display name
func DataSourceGroup() common.Resource {
	type entity struct {
		DisplayName       string   `json:"display_name"`
		Recursive         bool     `json:"recursive,omitempty"`
		Members           []string `json:"members,omitempty" tf:"slice_set,computed"`
		Users             []string `json:"users,omitempty" tf:"slice_set,computed"`
		ServicePrincipals []string `json:"service_principals,omitempty" tf:"slice_set,computed"`
		ChildGroups       []string `json:"child_groups,omitempty" tf:"slice_set,computed"`
		Groups            []string `json:"groups,omitempty" tf:"slice_set,computed"`
		Roles             []string `json:"roles,omitempty" tf:"slice_set,computed"`
		InstanceProfiles  []string `json:"instance_profiles,omitempty" tf:"slice_set,computed"`
		ExternalID        string   `json:"external_id,omitempty" tf:"computed"`
		AclPrincipalID    string   `json:"acl_principal_id,omitempty" tf:"computed"`
	}

	s := common.StructToSchema(entity{}, func(
		s map[string]*schema.Schema) map[string]*schema.Schema {
		// nolint once SDKv2 has Diagnostics-returning validators, change
		s["display_name"].ValidateFunc = validation.StringIsNotEmpty
		s["recursive"].Default = true
		s["members"].Deprecated = "Please use `users`, `service_principals`, and `child_groups` instead"
		s["instance_profiles"].Deprecated = "Please use `roles` instead"
		scim.AddEntitlementsToSchema(s)
		common.AddApiField(s)
		return s
	})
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
			var this entity
			var group scim.Group
			common.DataToStructPointer(d, s, &this)
			groupsAPI := scim.NewGroupsAPI(ctx, newClient, common.GetApiLevel(d))
			groupAttributes := "displayName,members,roles,entitlements,externalId,groups"
			if common.IsAccountLevel(d, newClient) {
				group, err = groupsAPI.ReadByDisplayName(this.DisplayName, "id")
				if err != nil {
					return err
				}
				group, err = groupsAPI.Read(group.ID, groupAttributes)
			} else {
				// For workspace level we rely on default attributes as explicit attributes, likes `externalId`
				// may not work for non-admin users
				group, err = groupsAPI.ReadByDisplayName(this.DisplayName, "")
			}
			if err != nil {
				return err
			}
			d.SetId(group.ID)
			queue := []scim.Group{group}
			for len(queue) > 0 {
				current := queue[0]
				queue = queue[1:]
				for _, x := range current.Members {
					this.Members = append(this.Members, x.Value)
					if strings.HasPrefix(x.Ref, "Users/") {
						this.Users = append(this.Users, x.Value)
					}
					if strings.HasPrefix(x.Ref, "Groups/") {
						this.ChildGroups = append(this.ChildGroups, x.Value)
						if this.Recursive {
							childGroup, err := groupsAPI.Read(x.Value, groupAttributes)
							if err != nil {
								return err
							}
							queue = append(queue, childGroup)
						}
					}
					if strings.HasPrefix(x.Ref, "ServicePrincipals/") {
						this.ServicePrincipals = append(this.ServicePrincipals, x.Value)
					}
				}
				for _, x := range current.Roles {
					this.Roles = append(this.Roles, x.Value)
					this.InstanceProfiles = append(this.InstanceProfiles, x.Value)
				}
				current.Entitlements.ReadIntoData(d)
				for _, x := range current.Groups {
					this.Groups = append(this.Groups, x.Value)
				}
			}
			this.ExternalID = group.ExternalID
			this.AclPrincipalID = fmt.Sprintf("groups/%s", this.DisplayName)
			slices.Sort(this.Groups)
			slices.Sort(this.Members)
			slices.Sort(this.Users)
			slices.Sort(this.ChildGroups)
			slices.Sort(this.ServicePrincipals)
			slices.Sort(this.Roles)
			slices.Sort(this.InstanceProfiles)
			err = common.StructToData(this, s, d)
			if err != nil {
				return err
			}
			return nil
		},
	}
}
