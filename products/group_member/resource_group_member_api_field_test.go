package group_member

import (
	"testing"

	"github.com/databricks/terraform-provider-databricks/qa"
	"github.com/databricks/terraform-provider-databricks/scim"
)

func TestResourceGroupMemberCreate_ApiFieldAccount(t *testing.T) {
	qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   "PATCH",
				Resource: "/api/2.0/accounts/acc-123/scim/v2/Groups/abc",
			},
			{
				Method:   "GET",
				Resource: "/api/2.0/accounts/acc-123/scim/v2/Groups/abc?attributes=members",
				Response: scim.Group{
					Members: []scim.ComplexValue{{Value: "def"}},
				},
			},
		},
		Resource:  ResourceGroupMember(),
		AccountID: "acc-123",
		HCL: `
			group_id = "abc"
			member_id = "def"
			api = "account"
		`,
		Create: true,
	}.ApplyNoError(t)
}

func TestResourceGroupMemberRead_ApiFieldAccount(t *testing.T) {
	globalGroupsCache = newGroupCache()
	qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   "GET",
				Resource: "/api/2.0/accounts/acc-123/scim/v2/Groups/abc?attributes=members",
				Response: scim.Group{
					Members: []scim.ComplexValue{{Value: "def"}},
				},
			},
		},
		Resource:  ResourceGroupMember(),
		AccountID: "acc-123",
		HCL: `
			group_id = "abc"
			member_id = "def"
			api = "account"
		`,
		New:  true,
		Read: true,
		ID:   "abc|def",
	}.ApplyNoError(t)
}
