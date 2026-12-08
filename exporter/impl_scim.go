package exporter

import (
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/databricks/terraform-provider-databricks/products/mws_permission_assignment"
	"github.com/databricks/terraform-provider-databricks/products/permission_assignment"
	"github.com/databricks/terraform-provider-databricks/scim"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"golang.org/x/exp/maps"
)

func listGroups(ic *importContext) error {
	if err := ic.cacheGroups(); err != nil {
		return err
	}
	for offset, g := range ic.allGroups {
		if !ic.MatchesName(g.DisplayName) {
			log.Printf("[INFO] Group %s doesn't match %s filter", g.DisplayName, ic.match)
			continue
		}
		ic.Emit(&resource{
			Resource: "databricks_group",
			ID:       g.ID,
		})
		log.Printf("[INFO] Scanned %d of %d groups", offset+1, len(ic.allGroups))
	}
	return nil
}

func searchGroup(ic *importContext, r *resource) error {
	if r.Attribute != "display_name" {
		return fmt.Errorf("wrong search attribute '%s' for databricks_group", r.Attribute)
	}
	if err := ic.cacheGroups(); err != nil {
		return err
	}
	for _, g := range ic.allGroups {
		if g.DisplayName == r.Value {
			r.ID = g.ID
			return nil
		}
	}
	return nil
}

func setDataForDataScimBlock(r *resource) {
	r.Mode = "data"
	r.Data.Set("workspace_access", false)
	r.Data.Set("workspace_consume", false)
	r.Data.Set("databricks_sql_access", false)
	r.Data.Set("allow_instance_pool_create", false)
	r.Data.Set("allow_cluster_create", false)
	r.Data.Set("external_id", "")
}

func importGroup(ic *importContext, r *resource) error {
	groupName := r.Data.Get("display_name").(string)
	if err := ic.cacheGroups(); err != nil {
		return err
	}
	var group *scim.Group
	for _, g := range ic.allGroups {
		if r.ID == g.ID {
			group = &g
			break
		}
	}
	if group == nil {
		return fmt.Errorf("group %s not found", r.ID)
	}
	isAccountLevelGroup := ic.currentMetastore != nil && group.Meta != nil && group.Meta.ResourceType == "Group"
	if (!ic.accountLevel && (isAccountLevelGroup || groupName == "admins" || groupName == "users")) ||
		(ic.accountLevel && groupName == "account users") {
		// Workspace admins & users or Account users are to be imported through "data block"
		setDataForDataScimBlock(r)
		r.Data.State().Set(&terraform.InstanceState{
			ID: r.ID,
			Attributes: map[string]string{
				"display_name": r.Name,
			},
		})
	} else if r.Data != nil {
		r.Data.Set("force", true)
	}
	// process group data
	ic.emitRoles("group", group.ID, group.Roles)
	builtInUserGroup := (ic.accountLevel && group.DisplayName == "account users") || (!ic.accountLevel && group.DisplayName == "users")
	if builtInUserGroup && !ic.importAllUsers {
		log.Printf("[INFO] Skipping import of entire user directory ...")
		return nil
	}
	// process group members only if they are on account level or is not an account level group
	if ic.accountLevel || !isAccountLevelGroup {
		if len(group.Members) > 10 {
			log.Printf("[INFO] Importing %d members of %s", len(group.Members), group.DisplayName)
		}
		for _, parent := range group.Groups {
			ic.Emit(&resource{
				Resource: "databricks_group",
				ID:       parent.Value,
			})
			if parent.Type == "direct" {
				id := fmt.Sprintf("%s|%s", parent.Value, group.ID)
				ic.Emit(&resource{
					Resource: "databricks_group_member",
					ID:       id,
					Name:     fmt.Sprintf("%s_%s_%s", parent.Display, parent.Value, group.DisplayName),
					Data:     ic.makeGroupMemberData(id, parent.Value, group.ID),
				})
			}
		}
		for i, x := range group.Members {
			if strings.HasPrefix(x.Ref, "Users/") {
				ic.Emit(&resource{
					Resource: "databricks_user",
					ID:       x.Value,
				})
				if !builtInUserGroup {
					id := fmt.Sprintf("%s|%s", group.ID, x.Value)
					ic.Emit(&resource{
						Resource: "databricks_group_member",
						ID:       id,
						Name:     fmt.Sprintf("%s_%s_%s_%s", group.DisplayName, group.ID, x.Display, x.Value),
						Data:     ic.makeGroupMemberData(id, group.ID, x.Value),
					})
				}
			}
			if strings.HasPrefix(x.Ref, "ServicePrincipals/") {
				ic.Emit(&resource{
					Resource: "databricks_service_principal",
					ID:       x.Value,
				})
				if !builtInUserGroup {
					id := fmt.Sprintf("%s|%s", group.ID, x.Value)
					ic.Emit(&resource{
						Resource: "databricks_group_member",
						ID:       id,
						Name:     fmt.Sprintf("%s_%s_%s_%s", group.DisplayName, group.ID, x.Display, x.Value),
						Data:     ic.makeGroupMemberData(id, group.ID, x.Value),
					})
				}
			}
			if strings.HasPrefix(x.Ref, "Groups/") {
				ic.Emit(&resource{
					Resource: "databricks_group",
					ID:       x.Value,
				})
				if !builtInUserGroup {
					id := fmt.Sprintf("%s|%s", group.ID, x.Value)
					// TODO: emit group_member only if it's a workspace-level group
					ic.Emit(&resource{
						Resource: "databricks_group_member",
						ID:       id,
						Name:     fmt.Sprintf("%s_%s_%s_%s", group.DisplayName, group.ID, x.Display, x.Value),
						Data:     ic.makeGroupMemberData(id, group.ID, x.Value),
					})
				}
			}
			if len(group.Members) > 10 {
				log.Printf("[INFO] Imported %d of %d members of %s", i+1, len(group.Members), group.DisplayName)
			}
		}
	}

	if ic.accountLevel {
		ic.Emit(&resource{
			Resource: "databricks_access_control_rule_set",
			ID: fmt.Sprintf("accounts/%s/groups/%s/ruleSets/default",
				ic.Client.Config.AccountID, r.ID),
		})
	}

	return nil
}

func listUsers(ic *importContext) error {
	if err := ic.getUsersMapping(); err != nil {
		return err
	}
	ic.allUsersMutex.RLock()
	userMapping := maps.Clone(ic.allUsersMapping)
	ic.allUsersMutex.RUnlock()
	for userName, userScimId := range userMapping {
		log.Printf("[TRACE] Emitting user %s, SCIM id=%s", userName, userScimId)
		ic.Emit(&resource{
			Resource: "databricks_user",
			ID:       userScimId,
		})
	}
	return nil
}

func searchUser(ic *importContext, r *resource) error {
	u, err := ic.findUserByName(r.Value, false)
	if err != nil {
		return err
	}
	r.ID = u.ID
	return nil
}

func importUser(ic *importContext, r *resource) error {
	username := r.Data.Get("user_name").(string)
	if ic.currentMetastore != nil {
		// Users are maintained on account level and are referenced via data sources
		setDataForDataScimBlock(r)
		r.Data.Set("display_name", "")
		r.Data.State().Set(&terraform.InstanceState{
			ID: r.ID,
			Attributes: map[string]string{
				"user_name": username,
			},
		})
	} else if r.Data != nil {
		r.Data.Set("force", true)
	}
	u, err := ic.findUserByName(username, false)
	if err != nil {
		return err
	}
	ic.emitGroups(*u)
	ic.emitRoles("user", u.ID, u.Roles)
	return nil
}

func listServicePrincipals(ic *importContext) error {
	if err := ic.getSpsMapping(); err != nil {
		return err
	}
	ic.spsMutex.RLock()
	spsMapping := maps.Clone(ic.allSpsMapping)
	ic.spsMutex.RUnlock()
	for applicationId, appScimId := range spsMapping {
		log.Printf("[TRACE] Emitting service principal %s, SCIM id=%s", applicationId, appScimId)
		ic.Emit(&resource{
			Resource: "databricks_service_principal",
			ID:       appScimId,
		})
	}
	return nil
}

func searchServicePrincipal(ic *importContext, r *resource) error {
	u, err := ic.findSpnByAppID(r.Value, false)
	if err != nil {
		return err
	}
	r.ID = u.ID
	return nil
}

func importServicePrincipal(ic *importContext, r *resource) error {
	applicationID := r.Data.Get("application_id").(string)
	if ic.currentMetastore != nil && ic.targetCloud == "" {
		// Users are maintained on account level and are referenced via data sources
		setDataForDataScimBlock(r)
		r.Data.Set("display_name", "")
		r.Data.State().Set(&terraform.InstanceState{
			ID: r.ID,
			Attributes: map[string]string{
				"application_id": applicationID,
			},
		})
	} else if r.Data != nil {
		r.Data.Set("force", true)
	}
	u, err := ic.findSpnByAppID(applicationID, false)
	if err != nil {
		return err
	}
	ic.emitGroups(*u)
	ic.emitRoles("service_principal", u.ID, u.Roles)
	if ic.accountLevel {
		ic.Emit(&resource{
			Resource: "databricks_access_control_rule_set",
			ID: fmt.Sprintf("accounts/%s/servicePrincipals/%s/ruleSets/default",
				ic.Client.Config.AccountID, applicationID),
		})
	}
	if ic.accountLevel {
		err = emitServicePrincipalFederationPolicies(ic, u.ID)
		if err != nil {
			return err
		}
	}
	return nil
}

func isWorkspaceLevelGroup(ic *importContext, groupName string) bool {
	if ic.accountLevel {
		return false
	}
	err := ic.cacheGroups()
	if err != nil {
		return false
	}
	for _, g := range ic.allGroups {
		if g.DisplayName == groupName {
			return g.Meta != nil && g.Meta.ResourceType == "WorkspaceGroup"
		}
	}
	return false
}

func listWorkspacePermissionAssignments(ic *importContext) error {
	log.Printf("[DEBUG] Listing workspace-level permission assignments")
	api := permission_assignment.NewPermissionAssignmentAPI(ic.Context, ic.Client)
	paList, err := api.List()
	if err != nil {
		log.Printf("[ERROR] listing workspace permission assignments: %s", err.Error())
		return err
	}
	for _, pa := range paList.PermissionAssignments {
		perm := "unknown"
		if len(pa.Permissions) > 0 {
			perm = pa.Permissions[0]
		}
		nm := fmt.Sprintf("pa_%s_%s", pa.Principal.DisplayName, perm)
		// We generate Data directly to avoid calling APIs
		data := permission_assignment.ResourcePermissionAssignment().ToResource().TestResourceData()
		data = ic.generateNewData(data, "databricks_permission_assignment", strconv.FormatInt(pa.Principal.PrincipalID, 10), pa)
		// Set the appropriate name field instead of principal_id
		if pa.Principal.ServicePrincipalName != "" {
			data.Set("service_principal_name", pa.Principal.ServicePrincipalName)
		} else if pa.Principal.UserName != "" {
			data.Set("user_name", pa.Principal.UserName)
		} else if pa.Principal.GroupName != "" {
			if isWorkspaceLevelGroup(ic, pa.Principal.GroupName) {
				log.Printf("[DEBUG] Skipping workspace-level group %s", pa.Principal.GroupName)
				continue
			}
			data.Set("group_name", pa.Principal.GroupName)
		}
		data.Set("permissions", pa.Permissions)
		data.SetId(strconv.FormatInt(pa.Principal.PrincipalID, 10))
		paResource := &resource{
			Resource: "databricks_permission_assignment",
			ID:       strconv.FormatInt(pa.Principal.PrincipalID, 10),
			Name:     nameNormalizationRegex.ReplaceAllString(nm, "_"),
			Data:     data,
		}
		ic.Emit(paResource)
		dependsOn := []*resource{paResource}
		// Emit principals by name
		if pa.Principal.ServicePrincipalName != "" {
			ic.Emit(&resource{
				Resource:  "databricks_service_principal",
				Attribute: "application_id",
				Value:     pa.Principal.ServicePrincipalName,
				DependsOn: dependsOn,
			})
		} else if pa.Principal.UserName != "" {
			ic.Emit(&resource{
				Resource:  "databricks_user",
				Attribute: "user_name",
				Value:     pa.Principal.UserName,
				DependsOn: dependsOn,
			})
		} else if pa.Principal.GroupName != "" {
			ic.Emit(&resource{
				Resource:  "databricks_group",
				Attribute: "display_name",
				Value:     pa.Principal.GroupName,
				DependsOn: dependsOn,
			})
		}
	}

	return nil
}

func emitIdfedAndUsersSpsGroups(ic *importContext, workspaceId int64) error {
	log.Printf("[DEBUG] Emitting permission assignments for workspace %d", workspaceId)
	pas, err := ic.accountClient.WorkspaceAssignment.ListByWorkspaceId(ic.Context, workspaceId)
	if err != nil {
		log.Printf("[ERROR] listing workspace permission assignments for workspace %d: %s",
			workspaceId, err.Error())
		return err
	}
	for _, pa := range pas.PermissionAssignments {
		perm := "unknown"
		if len(pa.Permissions) > 0 {
			perm = pa.Permissions[0].String()
		}
		nm := fmt.Sprintf("mws_pa_%d_%s_%s_%d", workspaceId, pa.Principal.DisplayName,
			perm, pa.Principal.PrincipalId)
		// We  generate Data directly to avoid calling APIs
		data := mws_permission_assignment.ResourceMwsPermissionAssignment().ToResource().TestResourceData()
		paId := fmt.Sprintf("%d|%d", workspaceId, pa.Principal.PrincipalId)
		data = ic.generateNewData(data, "databricks_mws_permission_assignment", paId, pa)
		data.Set("workspace_id", workspaceId)
		data.Set("principal_id", pa.Principal.PrincipalId)
		ic.Emit(&resource{
			Resource: "databricks_mws_permission_assignment",
			ID:       paId,
			Name:     nameNormalizationRegex.ReplaceAllString(nm, "_"),
			Data:     data,
		})
		// Emit principals
		strPrincipalId := strconv.FormatInt(pa.Principal.PrincipalId, 10)
		if pa.Principal.ServicePrincipalName != "" {
			ic.Emit(&resource{
				Resource: "databricks_service_principal",
				ID:       strPrincipalId,
			})
		} else if pa.Principal.UserName != "" {
			ic.Emit(&resource{
				Resource: "databricks_user",
				ID:       strPrincipalId,
			})
		} else if pa.Principal.GroupName != "" {
			ic.Emit(&resource{
				Resource: "databricks_group",
				ID:       strPrincipalId,
			})
		}
	}

	return nil
}

func listMwsPermissionAssignments(ic *importContext) error {
	workspaces, err := ic.accountClient.Workspaces.List(ic.Context)
	if err != nil {
		return err
	}
	for _, ws := range workspaces {
		if ws.WorkspaceStatus != "RUNNING" {
			log.Printf("[DEBUG] skipping workspace '%s' that is not running", ws.WorkspaceName)
			continue
		}
		// list only specific workspaces if ic.match is set
		if !ic.MatchesName(strconv.FormatInt(ws.WorkspaceId, 10)) {
			log.Printf("[DEBUG] Skipping workspace %d because it doesn't match to the filter", ws.WorkspaceId)
			continue
		}
		wsIdString := strconv.FormatInt(ws.WorkspaceId, 10)
		ic.Emit(&resource{
			Resource: "databricks_mws_workspaces",
			ID:       ic.accountClient.Config.AccountID + "/" + wsIdString,
			Name:     ws.WorkspaceName + "_" + wsIdString,
		})
		err = emitIdfedAndUsersSpsGroups(ic, ws.WorkspaceId)
		if err != nil {
			log.Printf("[ERROR] listing workspace permission assignments for workspace %d: %s",
				ws.WorkspaceId, err.Error())
			continue
		}
	}
	return nil
}
