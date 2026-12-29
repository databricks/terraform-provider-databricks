package group_member

import (
	"context"
	"fmt"
	"sync"

	"github.com/databricks/databricks-sdk-go/apierr"
	"github.com/databricks/terraform-provider-databricks/common"
	"github.com/databricks/terraform-provider-databricks/scim"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// groupMembersInfo is the set of members that belong to a group. Read and write access
// to the underlying members map must be protected by the lock.
type groupMembersInfo struct {
	initialized bool
	members     map[string]struct{}
	lock        sync.Mutex
}

// groupCache is a cache of groups to their members by their ID. Access to the cache
// must be protected by the lock.
type groupCache struct {
	// The mapping of cached members for this group. The cache key is the group ID.
	// TODO: add workspace ID to the cache key when account-level and workspace-level providers are unified.
	cache map[string]*groupMembersInfo
	lock  sync.Mutex
}

func newGroupCache() *groupCache {
	return &groupCache{
		cache: make(map[string]*groupMembersInfo),
		lock:  sync.Mutex{},
	}
}

func (gc *groupCache) getOrCreateGroupInfo(groupID string) *groupMembersInfo {
	gc.lock.Lock()
	defer gc.lock.Unlock()

	groupInfo, exists := gc.cache[groupID]
	if !exists {
		groupInfo = &groupMembersInfo{
			initialized: false,
			members:     make(map[string]struct{}),
			lock:        sync.Mutex{},
		}
		gc.cache[groupID] = groupInfo
	}
	return groupInfo
}

func (gc *groupCache) getMembers(api scim.GroupsAPI, groupID string) (map[string]struct{}, error) {
	groupInfo := gc.getOrCreateGroupInfo(groupID)
	groupInfo.lock.Lock()
	defer groupInfo.lock.Unlock()

	if !groupInfo.initialized {
		tflog.Debug(api.Context(), fmt.Sprintf("Getting members for group %s", groupID))
		group, err := api.Read(groupID, "members")
		if err != nil {
			return nil, err
		}
		tflog.Debug(api.Context(), fmt.Sprintf("Group %s has %d members", groupID, len(group.Members)))
		for _, member := range group.Members {
			groupInfo.members[member.Value] = struct{}{}
		}
		groupInfo.initialized = true
		tflog.Debug(api.Context(), fmt.Sprintf("Group %s has %d members (initialized)", groupID, len(groupInfo.members)))
	} else {
		tflog.Debug(api.Context(), fmt.Sprintf("Group %s has %d members (cached)", groupID, len(groupInfo.members)))
	}
	membersCopy := make(map[string]struct{}, len(groupInfo.members))
	for k, v := range groupInfo.members {
		membersCopy[k] = v
	}
	return membersCopy, nil
}

func (gc *groupCache) removeMember(api scim.GroupsAPI, groupID string, memberID string) error {
	groupInfo := gc.getOrCreateGroupInfo(groupID)
	groupInfo.lock.Lock()
	defer groupInfo.lock.Unlock()

	err := api.Patch(groupID, scim.PatchRequest(
		"remove", fmt.Sprintf(`members[value eq "%s"]`, memberID)))
	if err != nil {
		return err
	}

	if groupInfo.initialized {
		delete(groupInfo.members, memberID)
	}
	return nil
}

func (gc *groupCache) addMember(api scim.GroupsAPI, groupID string, memberID string) error {
	groupInfo := gc.getOrCreateGroupInfo(groupID)
	groupInfo.lock.Lock()
	defer groupInfo.lock.Unlock()

	err := api.Patch(groupID, scim.PatchRequestWithValue("add", "members", memberID))
	if err != nil {
		return err
	}
	if groupInfo.initialized {
		groupInfo.members[memberID] = struct{}{}
	}
	return nil
}

func hasMember(members map[string]struct{}, memberID string) bool {
	_, ok := members[memberID]
	return ok
}

var globalGroupsCache = newGroupCache()

// ResourceGroupMember bind group with member
func ResourceGroupMember() common.Resource {
	r := common.NewPairID("group_id", "member_id").Schema(func(m map[string]*schema.Schema) map[string]*schema.Schema {
		common.AddApiField(m)
		common.AddNamespaceInSchema(m)
		common.NamespaceCustomizeSchemaMap(m)
		return m
	}).BindResource(common.BindResource{
		CreateContext: func(ctx context.Context, groupID, memberID string, c *common.DatabricksClient, d *schema.ResourceData) error {
			c, err := c.DatabricksClientForDualResource(ctx, d)
			if err != nil {
				return err
			}
			return globalGroupsCache.addMember(scim.NewGroupsAPI(ctx, c, common.GetApiLevel(d)), groupID, memberID)
		},
		ReadContext: func(ctx context.Context, groupID, memberID string, c *common.DatabricksClient, d *schema.ResourceData) error {
			c, err := c.DatabricksClientForDualResource(ctx, d)
			if err != nil {
				return err
			}
			members, err := globalGroupsCache.getMembers(scim.NewGroupsAPI(ctx, c, common.GetApiLevel(d)), groupID)
			if err == nil && !hasMember(members, memberID) {
				return &apierr.APIError{
					ErrorCode:  "NOT_FOUND",
					StatusCode: 404,
					Message:    "Group has no member",
				}
			}
			return err
		},
		DeleteContext: func(ctx context.Context, groupID, memberID string, c *common.DatabricksClient, d *schema.ResourceData) error {
			c, err := c.DatabricksClientForDualResource(ctx, d)
			if err != nil {
				return err
			}
			return globalGroupsCache.removeMember(scim.NewGroupsAPI(ctx, c, common.GetApiLevel(d)), groupID, memberID)
		},
	})
	r.CustomizeDiff = func(ctx context.Context, d *schema.ResourceDiff, c *common.DatabricksClient) error {
		return common.CustomizeDiffDualResources(ctx, d, c)
	}
	r.IsDual = true
	return r
}
