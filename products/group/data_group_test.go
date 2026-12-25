package group

import (
	"testing"

	"github.com/databricks/terraform-provider-databricks/qa"
	"github.com/databricks/terraform-provider-databricks/scim"
)

func TestDataSourceGroup(t *testing.T) {
	qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   "GET",
				Resource: `/api/2.0/preview/scim/v2/Groups?filter=displayName%20eq%20%22ds%22`,
				Response: scim.GroupList{
					Resources: []scim.Group{
						{
							DisplayName: "ds",
							ID:          "eerste",
							Entitlements: []scim.ComplexValue{
								{
									Value: "allow-cluster-create",
								},
							},
							Members: []scim.ComplexValue{
								{
									Ref:   "Users/1112",
									Value: "1112",
								},
								{
									Ref:   "ServicePrincipals/1113",
									Value: "1113",
								},
								{
									Ref:   "Groups/1114",
									Value: "1114",
								},
							},
							Groups: []scim.ComplexValue{
								{
									Value: "abc",
								},
							},
							Roles: []scim.ComplexValue{
								{
									Value: "a",
								},
							},
						},
					},
				},
			},
			{
				// Recursive: read child group 1114 to get its members
				Method:   "GET",
				Resource: "/api/2.0/preview/scim/v2/Groups/1114?attributes=displayName,members,roles,entitlements,externalId,groups",
				Response: scim.Group{
					DisplayName: "child-group",
					ID:          "1114",
					Members: []scim.ComplexValue{
						{
							Ref:   "Users/2001",
							Value: "2001",
						},
					},
				},
			},
		},
		Read:        true,
		NonWritable: true,
		Resource:    DataSourceGroup(),
		ID:          ".",
		State: map[string]any{
			"display_name": "ds",
		},
	}.ApplyAndExpectData(t, map[string]any{
		"acl_principal_id":     "groups/ds",
		"roles":                []string{"a"},
		"instance_profiles":    []string{"a"},
		"members":              []string{"1112", "1113", "1114", "2001"},
		"groups":               []string{"abc"},
		"allow_cluster_create": true,
		"users":                []string{"1112", "2001"},
		"service_principals":   []string{"1113"},
		"child_groups":         []string{"1114"},
		"id":                   "eerste",
	})
}

func TestDataSourceGroup_ApiFieldAccount(t *testing.T) {
	qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   "GET",
				Resource: `/api/2.0/accounts/acc-123/scim/v2/Groups?attributes=id&filter=displayName%20eq%20%22ds%22`,
				Response: scim.GroupList{
					Resources: []scim.Group{
						{
							DisplayName: "ds",
							ID:          "eerste",
						},
					},
				},
			},
			{
				Method:   "GET",
				Resource: "/api/2.0/accounts/acc-123/scim/v2/Groups/eerste?attributes=displayName,members,roles,entitlements,externalId,groups",
				Response: scim.Group{
					DisplayName: "ds",
					ID:          "eerste",
				},
			},
		},
		Read:        true,
		NonWritable: true,
		Resource:    DataSourceGroup(),
		AccountID:   "acc-123",
		ID:          ".",
		State: map[string]any{
			"display_name": "ds",
			"api":          "account",
		},
	}.ApplyAndExpectData(t, map[string]any{
		"id": "eerste",
	})
}

func TestDataSourceGroup_ApiFieldWorkspace(t *testing.T) {
	// api = "workspace" routes to workspace SCIM even with AccountID set
	qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   "GET",
				Resource: `/api/2.0/preview/scim/v2/Groups?filter=displayName%20eq%20%22ds%22`,
				Response: scim.GroupList{
					Resources: []scim.Group{
						{
							DisplayName: "ds",
							ID:          "eerste",
						},
					},
				},
			},
		},
		Read:        true,
		NonWritable: true,
		Resource:    DataSourceGroup(),
		AccountID:   "acc-123",
		ID:          ".",
		State: map[string]any{
			"display_name": "ds",
			"api":          "workspace",
		},
	}.ApplyAndExpectData(t, map[string]any{
		"id": "eerste",
	})
}

func TestDataSourceGroupAccountClient(t *testing.T) {
	qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   "GET",
				Resource: `/api/2.0/accounts/1234567890/scim/v2/Groups?attributes=id&filter=displayName%20eq%20%22ds%22`,
				Response: scim.GroupList{
					Resources: []scim.Group{
						{
							DisplayName: "ds",
							ID:          "eerste",
						},
					},
				},
			},
			{
				Method:   "GET",
				Resource: "/api/2.0/accounts/1234567890/scim/v2/Groups/eerste?attributes=displayName,members,roles,entitlements,externalId,groups",
				Response: scim.Group{
					DisplayName: "ds",
					ID:          "eerste",
					Members: []scim.ComplexValue{
						{
							Ref:   "Users/1112",
							Value: "1112",
						},
						{
							Ref:   "ServicePrincipals/1113",
							Value: "1113",
						},
						{
							Ref:   "Groups/1114",
							Value: "1114",
						},
					},
					Groups: []scim.ComplexValue{
						{
							Value: "abc",
						},
					},
				},
			},
			{
				// Recursive: read child group 1114 to get its members
				Method:   "GET",
				Resource: "/api/2.0/accounts/1234567890/scim/v2/Groups/1114?attributes=displayName,members,roles,entitlements,externalId,groups",
				Response: scim.Group{
					DisplayName: "child-group",
					ID:          "1114",
					Members: []scim.ComplexValue{
						{
							Ref:   "Users/2001",
							Value: "2001",
						},
					},
				},
			},
		},
		Read:        true,
		NonWritable: true,
		Resource:    DataSourceGroup(),
		AccountID:   "1234567890",
		ID:          ".",
		State: map[string]any{
			"display_name": "ds",
			"api":          "account",
		},
	}.ApplyAndExpectData(t, map[string]any{
		"acl_principal_id":   "groups/ds",
		"members":            []string{"1112", "1113", "1114", "2001"},
		"groups":             []string{"abc"},
		"users":              []string{"1112", "2001"},
		"service_principals": []string{"1113"},
		"child_groups":       []string{"1114"},
		"id":                 "eerste",
	})

}
