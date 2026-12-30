package permissions

import (
	"testing"

	"github.com/databricks/databricks-sdk-go/experimental/mocks"
	"github.com/databricks/databricks-sdk-go/service/iam"
	"github.com/databricks/terraform-provider-databricks/qa"
	"github.com/stretchr/testify/mock"
)

const testAppSpaceID = "00000000-0000-0000-0000-000000000001"

var testAppSpaceGrants = []any{
	map[string]any{"group_name": "app-builders", "permission_level": "CAN_CREATE_APP"},
	map[string]any{"user_name": TestingUser, "permission_level": "CAN_READ"},
}

func directGrant(level string) []iam.Permission {
	return []iam.Permission{{PermissionLevel: iam.PermissionLevel(level)}}
}

// appSpacePermissionsResponse is what the Permissions API returns for a space: the grants, the
// caller's CAN_MANAGE and the CAN_MANAGE that admins inherit from /app-spaces.
func appSpacePermissionsResponse() *iam.ObjectPermissions {
	return &iam.ObjectPermissions{
		ObjectId:   "/app-spaces/" + testAppSpaceID,
		ObjectType: "app-spaces",
		AccessControlList: []iam.AccessControlResponse{
			{
				GroupName: "admins",
				AllPermissions: []iam.Permission{{
					PermissionLevel:     "CAN_MANAGE",
					Inherited:           true,
					InheritedFromObject: []string{"/app-spaces"},
				}},
			},
			{UserName: TestingAdminUser, AllPermissions: directGrant("CAN_MANAGE")},
			{GroupName: "app-builders", AllPermissions: directGrant("CAN_CREATE_APP")},
			{UserName: TestingUser, AllPermissions: directGrant("CAN_READ")},
		},
	}
}

func expectAppSpacePermissionsGet(mwc *mocks.MockWorkspaceClient) {
	mwc.GetMockPermissionsAPI().EXPECT().Get(mock.Anything, iam.GetPermissionRequest{
		RequestObjectId:   testAppSpaceID,
		RequestObjectType: "app-spaces",
	}).Return(appSpacePermissionsResponse(), nil)
}

func TestResourcePermissions_AppSpace(t *testing.T) {
	expectedState := map[string]any{
		"id":             "/app-spaces/" + testAppSpaceID,
		"app_space_id":   testAppSpaceID,
		"object_type":    "app-spaces",
		"access_control": testAppSpaceGrants,
	}
	for _, tc := range []struct {
		name    string
		fixture qa.ResourceFixture
	}{
		{
			// The caller keeps CAN_MANAGE so that it can still manage the space.
			name: "create",
			fixture: qa.ResourceFixture{
				MockWorkspaceClientFunc: func(mwc *mocks.MockWorkspaceClient) {
					mwc.GetMockCurrentUserAPI().EXPECT().Me(mock.Anything, mock.Anything).Return(&iam.User{UserName: TestingAdminUser}, nil)
					mwc.GetMockPermissionsAPI().EXPECT().Set(mock.Anything, iam.SetObjectPermissions{
						RequestObjectId:   testAppSpaceID,
						RequestObjectType: "app-spaces",
						AccessControlList: []iam.AccessControlRequest{
							{UserName: TestingUser, PermissionLevel: "CAN_READ"},
							{GroupName: "app-builders", PermissionLevel: "CAN_CREATE_APP"},
							{UserName: TestingAdminUser, PermissionLevel: "CAN_MANAGE"},
						},
					}).Return(nil, nil)
					expectAppSpacePermissionsGet(mwc)
				},
				Resource: ResourcePermissions(),
				State: map[string]any{
					"app_space_id":   testAppSpaceID,
					"access_control": testAppSpaceGrants,
				},
				Create: true,
			},
		},
		{
			// Import: the inherited admins grant and the caller's CAN_MANAGE stay out of state.
			name: "read",
			fixture: qa.ResourceFixture{
				MockWorkspaceClientFunc: func(mwc *mocks.MockWorkspaceClient) {
					mwc.GetMockCurrentUserAPI().EXPECT().Me(mock.Anything, mock.Anything).Return(&iam.User{UserName: TestingAdminUser}, nil)
					expectAppSpacePermissionsGet(mwc)
				},
				Resource: ResourcePermissions(),
				Read:     true,
				New:      true,
				ID:       "/app-spaces/" + testAppSpaceID,
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.fixture.ApplyAndExpectData(t, expectedState)
		})
	}
}

func TestResourcePermissionsDelete_AppSpace(t *testing.T) {
	qa.ResourceFixture{
		MockWorkspaceClientFunc: func(mwc *mocks.MockWorkspaceClient) {
			mwc.GetMockCurrentUserAPI().EXPECT().Me(mock.Anything, mock.Anything).Return(&iam.User{UserName: TestingAdminUser}, nil)
			e := mwc.GetMockPermissionsAPI().EXPECT()
			e.Get(mock.Anything, iam.GetPermissionRequest{
				RequestObjectId:   testAppSpaceID,
				RequestObjectType: "app-spaces",
			}).Return(appSpacePermissionsResponse(), nil)
			// Removing the resource drops every grant but the caller's CAN_MANAGE.
			e.Set(mock.Anything, iam.SetObjectPermissions{
				RequestObjectId:   testAppSpaceID,
				RequestObjectType: "app-spaces",
				AccessControlList: []iam.AccessControlRequest{
					{UserName: TestingAdminUser, PermissionLevel: "CAN_MANAGE"},
				},
			}).Return(nil, nil)
		},
		Resource: ResourcePermissions(),
		Delete:   true,
		ID:       "/app-spaces/" + testAppSpaceID,
	}.ApplyAndExpectData(t, map[string]any{"id": "/app-spaces/" + testAppSpaceID})
}

func TestResourcePermissionsCreate_AppSpace_InvalidLevel(t *testing.T) {
	qa.ResourceFixture{
		Resource: ResourcePermissions(),
		Create:   true,
		HCL: `
		app_space_id = "` + testAppSpaceID + `"
		access_control {
			group_name       = "app-builders"
			permission_level = "CAN_USE"
		}
		`,
	}.ExpectError(t, "permission_level CAN_USE is not supported with app_space_id objects; allowed levels: CAN_CREATE_APP, CAN_MANAGE, CAN_READ")
}
