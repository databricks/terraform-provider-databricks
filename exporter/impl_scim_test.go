package exporter

import (
	"context"
	"maps"
	"os"
	"testing"
	"time"

	"github.com/databricks/databricks-sdk-go/apierr"
	"github.com/databricks/databricks-sdk-go/service/iam"
	"github.com/databricks/terraform-provider-databricks/common"
	"github.com/databricks/terraform-provider-databricks/products/group"
	"github.com/databricks/terraform-provider-databricks/products/service_principal"
	"github.com/databricks/terraform-provider-databricks/products/user"
	"github.com/databricks/terraform-provider-databricks/qa"
	"github.com/databricks/terraform-provider-databricks/scim"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGroup(t *testing.T) {
	ic := importContextForTest()
	ic.enableServices("groups,access")
	ic.allGroups = []scim.Group{
		{
			DisplayName: "foo",
			ID:          "123",
			Roles: []scim.ComplexValue{
				{
					Value: "abc",
					Type:  "direct",
				},
			},
			Members: []scim.ComplexValue{
				// this is just for log line printing
				{Value: "a001"},
				{Value: "a002"},
				{Value: "a003"},
				{Value: "a004"},
				{Value: "a005"},
				{Value: "a006"},
				{Value: "a007"},
				{Value: "a008"},
				{Value: "a009"},
				{Value: "a010"},
				{Value: "a011"},
			},
			Groups: []scim.ComplexValue{
				{
					Value: "parent-group",
					Type:  "direct",
				},
			},
		},
	}
	d := group.ResourceGroup().ToResource().TestResourceData()
	d.Set("display_name", "foo")
	r := &resource{
		Value:     "foo",
		Attribute: "display_name",
		Data:      d,
	}
	err := ic.Importables["databricks_group"].Search(ic, r)
	assert.NoError(t, err)
	assert.Equal(t, "123", r.ID)

	err = ic.Importables["databricks_group"].Import(ic, r)
	assert.NoError(t, err)
	assert.Len(t, ic.testEmits, 4)
	assert.True(t, ic.testEmits["databricks_group_role[<unknown>] (id: 123|abc)"])
	assert.True(t, ic.testEmits["databricks_instance_profile[<unknown>] (id: abc)"])
	assert.True(t, ic.testEmits["databricks_group[<unknown>] (id: parent-group)"])
	assert.True(t, ic.testEmits["databricks_group_member[_parent-group_foo] (id: parent-group|123)"])
}

func TestGroupCacheAndSearchError(t *testing.T) {
	qa.HTTPFixturesApply(t, []qa.HTTPFixture{
		{
			ReuseRequest: true,
			Method:       "GET",
			Resource:     "/api/2.0/preview/scim/v2/Groups?attributes=id&count=10000&startIndex=1",
			Status:       404,
			Response: &apierr.APIError{
				ErrorCode:  "NOT_FOUND",
				StatusCode: 404,
				Message:    "nope",
			},
		},
	}, func(ctx context.Context, client *common.DatabricksClient) {
		ic := importContextForTestWithClient(ctx, client)
		ic.enableServices("groups")
		err := resourcesMap["databricks_group"].List(ic)
		assert.EqualError(t, err, "nope")

		err = resourcesMap["databricks_group"].Search(ic, &resource{
			Attribute: "display_name",
		})
		assert.EqualError(t, err, "nope")

		err = resourcesMap["databricks_group"].Search(ic, &resource{
			Attribute: "nonsense",
		})
		assert.EqualError(t, err, "wrong search attribute 'nonsense' for databricks_group")
		d := group.ResourceGroup().ToResource().TestResourceData()
		d.Set("display_name", "nonsense")
		err = resourcesMap["databricks_group"].Import(ic, &resource{
			ID:   "nonsense",
			Data: d,
		})
		assert.EqualError(t, err, "nope")
	})
}

func TestGroupListNoNameMatch(t *testing.T) {
	ic := importContextForTest()
	ic.match = "bcd"
	ic.allGroups = []scim.Group{
		{
			DisplayName: "abc",
		},
	}
	err := resourcesMap["databricks_group"].List(ic)
	assert.NoError(t, err)
	assert.Equal(t, 0, len(ic.testEmits))
}

func TestGroupSearchNoMatch(t *testing.T) {
	ic := importContextForTest()
	ic.allGroups = []scim.Group{
		{
			DisplayName: "abc",
		},
	}
	r := &resource{
		Attribute: "display_name",
		Value:     "dbc",
	}
	err := resourcesMap["databricks_group"].Search(ic, r)
	assert.NoError(t, err)
	assert.Equal(t, "", r.ID)
}

func TestUserSearchFails(t *testing.T) {
	userFixture := qa.ListUsersFixtures([]iam.User{})
	qa.HTTPFixturesApply(t, []qa.HTTPFixture{
		userFixture[0],
	}, func(ctx context.Context, client *common.DatabricksClient) {
		ic := importContextForTestWithClient(ctx, client)
		d := user.ResourceUser().ToResource().TestResourceData()
		d.Set("user_name", "dbc")
		r := &resource{
			Attribute: "display_name",
			Value:     "dbc",
			Data:      d,
		}
		err := resourcesMap["databricks_user"].Search(ic, r)
		assert.EqualError(t, err, "there is no user 'dbc'")

		err = resourcesMap["databricks_user"].Import(ic, r)
		assert.EqualError(t, err, "user dbc is not found")
	})
}

func TestSpnSearchFails(t *testing.T) {
	qa.HTTPFixturesApply(t, []qa.HTTPFixture{
		qa.ListServicePrincipalsFixtures([]iam.ServicePrincipal{})[0],
	}, func(ctx context.Context, client *common.DatabricksClient) {
		ic := importContextForTestWithClient(ctx, client)
		d := service_principal.ResourceServicePrincipal().ToResource().TestResourceData()
		d.Set("application_id", "dbc")
		r := &resource{
			Attribute: "application_id",
			Value:     "dbc",
			Data:      d,
		}
		err := resourcesMap["databricks_service_principal"].Search(ic, r)
		assert.EqualError(t, err, "there is no service principal 'dbc'")

		err = resourcesMap["databricks_service_principal"].Import(ic, r)
		assert.EqualError(t, err, "service principal dbc is not found")
	})
}

func TestSpnSearchSuccess(t *testing.T) {
	spFixture := qa.ListServicePrincipalsFixtures([]iam.ServicePrincipal{
		{
			Id: "321", DisplayName: "spn", ApplicationId: "dbc",
		},
	})
	qa.HTTPFixturesApply(t, []qa.HTTPFixture{
		spFixture[0],
		spFixture[1],
		{
			ReuseRequest: true,
			Method:       "GET",
			Resource:     "/api/2.0/preview/scim/v2/ServicePrincipals/321?attributes=userName,displayName,active,externalId,entitlements,groups,roles",
			Response:     scim.User{ID: "321", DisplayName: "spn", ApplicationID: "dbc"},
		},
	}, func(ctx context.Context, client *common.DatabricksClient) {
		ic := importContextForTestWithClient(ctx, client)
		d := service_principal.ResourceServicePrincipal().ToResource().TestResourceData()
		d.Set("application_id", "dbc")
		d.Set("display_name", "dbc")
		r := &resource{
			Attribute: "application_id",
			Value:     "dbc",
			Data:      d,
		}
		err := resourcesMap["databricks_service_principal"].Search(ic, r)
		assert.NoError(t, err)

		err = resourcesMap["databricks_service_principal"].Import(ic, r)
		assert.NoError(t, err)

		assert.True(t, resourcesMap["databricks_service_principal"].ShouldOmitField(ic, "application_id",
			service_principal.ResourceServicePrincipal().Schema["application_id"], d, r))
		ic.Client.Config.Host = "https://abc.azuredatabricks.net"
		// We shouldn't omit display_name for Databricks-managed SPs
		assert.False(t, resourcesMap["databricks_service_principal"].ShouldOmitField(ic, "display_name",
			service_principal.ResourceServicePrincipal().Schema["display_name"], d, r))
		assert.True(t, resourcesMap["databricks_service_principal"].ShouldOmitField(ic, "application_id",
			service_principal.ResourceServicePrincipal().Schema["application_id"], d, r))
		// We shouldn't omit application_id for Azure-managed SPs, but omit display_name
		d.Set("external_id", "60622399-fd3f-4faf-8810-bf08b225cf3b")
		assert.False(t, resourcesMap["databricks_service_principal"].ShouldOmitField(ic, "application_id",
			service_principal.ResourceServicePrincipal().Schema["application_id"], d, r))
		assert.True(t, resourcesMap["databricks_service_principal"].ShouldOmitField(ic, "display_name",
			service_principal.ResourceServicePrincipal().Schema["display_name"], d, r))

		// test for different branches in Name function
		// test for different branches in Name function
		d2 := service_principal.ResourceServicePrincipal().ToResource().TestResourceData()
		d2.SetId("123")
		d2.Set("application_id", "dbc")
		assert.Equal(t, "dbc_123", resourcesMap["databricks_service_principal"].Name(ic, d2))
		d2.Set("application_id", "60622399-fd3f-4faf-8810-bf08b225cf3b")
		assert.Equal(t, "60622399_123", resourcesMap["databricks_service_principal"].Name(ic, d2))

		d2.Set("display_name", "abc")
		assert.Equal(t, "abc_123", resourcesMap["databricks_service_principal"].Name(ic, d2))
	})
}

func TestShouldOmitForUsers(t *testing.T) {
	d := user.ResourceUser().ToResource().TestResourceData()
	d.SetId("user1")
	d.Set("user_name", "user@domain.com")
	d.Set("display_name", "")
	r := &resource{
		Attribute: "databricks_user",
		Value:     "user@domain.com",
		Data:      d,
	}
	assert.True(t, resourcesMap["databricks_user"].ShouldOmitField(nil, "display_name",
		user.ResourceUser().Schema["display_name"], d, r))
	d.Set("display_name", "user@domain.com")
	assert.True(t, resourcesMap["databricks_user"].ShouldOmitField(nil, "display_name",
		user.ResourceUser().Schema["display_name"], d, r))
	d.Set("display_name", "Some user")
	assert.False(t, resourcesMap["databricks_user"].ShouldOmitField(nil, "display_name",
		user.ResourceUser().Schema["display_name"], d, r))
}

func TestUserImportSkipNonDirectGroups(t *testing.T) {
	userFixture := qa.ListUsersFixtures([]iam.User{
		{
			UserName: "dbc",
			Id:       "321",
		},
	})
	qa.HTTPFixturesApply(t, []qa.HTTPFixture{
		userFixture[0],
		userFixture[1],
		{
			ReuseRequest: true,
			Method:       "GET",
			Resource:     "/api/2.0/preview/scim/v2/Users/321?attributes=id,userName,displayName,active,externalId,entitlements,groups,roles",
			Response: scim.UserList{
				Resources: []scim.User{
					{
						Groups: []scim.ComplexValue{
							{
								Display: "x",
								Value:   "y",
							},
						},
					},
				},
			},
		},
	}, func(ctx context.Context, client *common.DatabricksClient) {
		ic := importContextForTestWithClient(ctx, client)
		d := user.ResourceUser().ToResource().TestResourceData()
		d.Set("user_name", "dbc")
		r := &resource{
			Attribute: "display_name",
			Value:     "dbc",
			Data:      d,
		}
		err := resourcesMap["databricks_user"].Import(ic, r)
		assert.NoError(t, err)
		assert.Equal(t, 0, len(ic.testEmits))
	})
}

const failingUserListResource = "/api/2.0/preview/scim/v2/Users?attributes=id%2CuserName&count=10000&startIndex=1"
const failingSpListResource = "/api/2.0/preview/scim/v2/ServicePrincipals?attributes=id%2CuserName&count=10000&startIndex=1"

var listBoom = &apierr.APIError{ErrorCode: "INVALID_PARAMETER_VALUE", StatusCode: 400, Message: "boom"}

func TestListFailureReturnsError(t *testing.T) {
	cases := []struct {
		name     string
		resource string
		list     func(*importContext) error
	}{
		{name: "service principals", resource: failingSpListResource, list: listServicePrincipals},
		{name: "users", resource: failingUserListResource, list: listUsers},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			qa.HTTPFixturesApply(t, []qa.HTTPFixture{
				{ReuseRequest: true, Method: "GET", Resource: tc.resource, Status: 400, Response: listBoom},
			}, func(ctx context.Context, client *common.DatabricksClient) {
				ic := importContextForTestWithClient(ctx, client)
				assert.ErrorIs(t, tc.list(ic), errListUnavailable)
			})
		})
	}
}

func TestSpnLookupAfterFailedListReturnsError(t *testing.T) {
	spFixture := qa.ListServicePrincipalsFixtures([]iam.ServicePrincipal{
		{Id: "321", DisplayName: "spn", ApplicationId: "dbc"},
	})
	// The list would succeed on a second request. The run must not make it.
	qa.HTTPFixturesApply(t, append([]qa.HTTPFixture{
		{Method: "GET", Resource: failingSpListResource, Status: 400, Response: listBoom},
	}, spFixture...), func(ctx context.Context, client *common.DatabricksClient) {
		ic := importContextForTestWithClient(ctx, client)
		_, err := ic.findSpnByAppID("dbc", true)
		assert.Error(t, err)
		_, err = ic.findSpnByAppID("dbc", true)
		assert.Error(t, err)
	})
}

func TestRunStopsWhenUserListFails(t *testing.T) {
	fixtures := append([]qa.HTTPFixture{
		meAdminFixture,
		noCurrentMetastoreAttached,
		{ReuseRequest: true, Method: "GET", Resource: failingUserListResource, Status: 400, Response: listBoom},
	}, qa.ListServicePrincipalsFixtures([]iam.ServicePrincipal{})...)
	qa.HTTPFixturesApply(t, fixtures, func(ctx context.Context, client *common.DatabricksClient) {
		dir := t.TempDir()
		statsFileName := dir + "/exporter-run-stats.json"
		const previous = `{"startTime":"2026-01-01T00:00:00Z"}`
		require.NoError(t, os.WriteFile(statsFileName, []byte(previous), 0o644))

		ic := newImportContext(client)
		ic.enableServices("users")
		ic.enableListing("users")
		ic.Directory = dir
		ic.noFormat = true
		assert.Error(t, ic.Run())

		content, err := os.ReadFile(statsFileName)
		require.NoError(t, err)
		assert.Equal(t, previous, string(content))
		_, err = os.Stat(dir + "/users.tf")
		assert.True(t, os.IsNotExist(err))
	})
}

func TestImportFileWriteStopsAfterFailedList(t *testing.T) {
	qa.HTTPFixturesApply(t, []qa.HTTPFixture{
		{ReuseRequest: true, Method: "GET", Resource: failingUserListResource, Status: 400, Response: listBoom},
	}, func(ctx context.Context, client *common.DatabricksClient) {
		ic := importContextForTestWithClient(ctx, client)
		ic.Directory = t.TempDir()
		assert.Error(t, listUsers(ic))
		_, _, err := ic.createFileIn("files", "notebook.py")
		assert.Error(t, err)
		_, statErr := os.Stat(ic.Directory + "/files/notebook.py")
		assert.True(t, os.IsNotExist(statErr))
	})
}

func TestRunReturnsWhenListFailsDuringStalledCall(t *testing.T) {
	fixtures := append([]qa.HTTPFixture{
		meAdminFixture,
		noCurrentMetastoreAttached,
		{ReuseRequest: true, Method: "GET", Resource: failingUserListResource, Status: 400, Response: listBoom},
	}, qa.ListServicePrincipalsFixtures([]iam.ServicePrincipal{})...)
	qa.HTTPFixturesApply(t, fixtures, func(ctx context.Context, client *common.DatabricksClient) {
		ic := newImportContext(client)
		ic.Directory = t.TempDir()
		ic.noFormat = true
		ic.Importables = maps.Clone(ic.Importables)
		// The stalled call waits on the run context, as an SDK call in flight would.
		ic.Importables["databricks_stalled"] = importable{
			Service:        "stalled",
			WorkspaceLevel: true,
			List: func(ic *importContext) error {
				<-ic.Context.Done()
				return ic.Context.Err()
			},
		}
		ic.enableServices("stalled,users")
		ic.enableListing("stalled,users")

		done := make(chan error, 1)
		go func() { done <- ic.Run() }()
		select {
		case err := <-done:
			assert.Error(t, err)
		case <-time.After(10 * time.Second):
			t.Fatal("Run did not return after a list failed while a call was in flight")
		}
	})
}
