package permissions

import (
	"context"
	"testing"

	"github.com/databricks/databricks-sdk-go/apierr"
	"github.com/databricks/databricks-sdk-go/experimental/mocks"
	"github.com/databricks/databricks-sdk-go/service/compute"
	"github.com/databricks/databricks-sdk-go/service/iam"
	"github.com/databricks/terraform-provider-databricks/qa"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

const (
	testInteractiveComputeID = "708f8c89-dcbc-3cc4-b8da-4c638a21994c"
	testAutomatedComputeID   = "42d14549-3223-342b-a48b-ec54edf27df2"

	serverlessComputeType = "serverless-compute"
	computePolicyType     = "compute-policy"
)

// computeACL is what the Permissions API returns for a serverless compute or compute policy after
// the provider grants a group CAN_USE: the group, the applying user, and the inherited admins grant.
func computeACL(objectType, id, group string) *iam.ObjectPermissions {
	return &iam.ObjectPermissions{
		ObjectId:   "/" + objectType + "/" + id,
		ObjectType: objectType,
		AccessControlList: []iam.AccessControlResponse{
			{
				GroupName:      group,
				AllPermissions: []iam.Permission{{PermissionLevel: "CAN_USE"}},
			},
			{
				UserName:       TestingAdminUser,
				AllPermissions: []iam.Permission{{PermissionLevel: "CAN_MANAGE"}},
			},
			{
				GroupName: "admins",
				AllPermissions: []iam.Permission{{
					PermissionLevel:     "CAN_MANAGE",
					Inherited:           true,
					InheritedFromObject: []string{"/" + objectType},
				}},
			},
		},
	}
}

// expectSetAndGet mocks the Permissions API calls made by create or update: a full-replace Set of
// the group grant plus the applying user as CAN_MANAGE, then a Get to read the result back.
func expectSetAndGet(mwc *mocks.MockWorkspaceClient, objectType, id, group string) {
	mwc.GetMockCurrentUserAPI().EXPECT().Me(mock.Anything, mock.Anything).Return(&iam.User{UserName: TestingAdminUser}, nil)
	e := mwc.GetMockPermissionsAPI().EXPECT()
	e.Set(mock.Anything, iam.SetObjectPermissions{
		RequestObjectId:   id,
		RequestObjectType: objectType,
		AccessControlList: []iam.AccessControlRequest{
			{GroupName: group, PermissionLevel: "CAN_USE"},
			{UserName: TestingAdminUser, PermissionLevel: "CAN_MANAGE"},
		},
	}).Return(nil, nil)
	e.Get(mock.Anything, iam.GetPermissionRequest{
		RequestObjectId:   id,
		RequestObjectType: objectType,
	}).Return(computeACL(objectType, id, group), nil)
}

// expectGet mocks the Permissions API calls made by a read: the current user, then a Get.
func expectGet(mwc *mocks.MockWorkspaceClient, objectType, id, group string) {
	mwc.GetMockCurrentUserAPI().EXPECT().Me(mock.Anything, mock.Anything).Return(&iam.User{UserName: TestingAdminUser}, nil)
	mwc.GetMockPermissionsAPI().EXPECT().Get(mock.Anything, iam.GetPermissionRequest{
		RequestObjectId:   id,
		RequestObjectType: objectType,
	}).Return(computeACL(objectType, id, group), nil)
}

func expectListServerlessComputes(mwc *mocks.MockWorkspaceClient, computes ...compute.ServerlessCompute) {
	mwc.GetMockServerlessComputeServiceAPI().EXPECT().ListAll(mock.Anything, compute.ListServerlessComputesRequest{}).Return(computes, nil)
}

func expectListComputePolicies(mwc *mocks.MockWorkspaceClient, policies ...compute.ComputePolicy) {
	mwc.GetMockServerlessComputeServiceAPI().EXPECT().ListComputePoliciesAll(mock.Anything, compute.ListComputePoliciesRequest{}).Return(policies, nil)
}

var (
	defaultInteractiveCompute = compute.ServerlessCompute{
		ServerlessComputeId: testInteractiveComputeID, Name: "Default Interactive Compute", IsDefault: true,
	}
	// The default Lakebase policy is also a default, but doesn't allow automated compute.
	defaultLakebasePolicy = compute.ComputePolicy{
		ComputePolicyId:        "lakebase-default",
		IsDefault:              true,
		AllowedComputeProducts: &compute.AllowedComputeProducts{Lakebase: &compute.LakebaseConstraints{}},
	}
	customAutomatedPolicy = compute.ComputePolicy{
		ComputePolicyId:        "custom-automated",
		AllowedComputeProducts: &compute.AllowedComputeProducts{Automated: &compute.AutomatedConstraints{}},
	}
	defaultAutomatedPolicy = compute.ComputePolicy{
		ComputePolicyId:        testAutomatedComputeID,
		DisplayName:            "Default Automated Compute",
		IsDefault:              true,
		AllowedComputeProducts: &compute.AllowedComputeProducts{Automated: &compute.AutomatedConstraints{}},
	}
)

// groupCanUse is the access_control block for a group with CAN_USE. As the expected state, it also
// checks that the applying user and the inherited admins grant stay out of the state.
func groupCanUse(group string) []any {
	return []any{
		map[string]any{
			"group_name":       group,
			"permission_level": "CAN_USE",
		},
	}
}

// groupCanUseHCL is the configuration for a resource that grants a group CAN_USE through a lookup
// field such as default_compute_policy.
func groupCanUseHCL(field, value, group string) string {
	return field + ` = "` + value + `"
	access_control {
		group_name       = "` + group + `"
		permission_level = "CAN_USE"
	}
	`
}

func TestResourcePermissionsCreate_ByID(t *testing.T) {
	for _, tc := range []struct {
		name, field, objectType, id string
	}{
		{name: "serverless compute", field: "serverless_compute_id", objectType: serverlessComputeType, id: testInteractiveComputeID},
		{name: "compute policy", field: "compute_policy_id", objectType: computePolicyType, id: testAutomatedComputeID},
	} {
		t.Run(tc.name, func(t *testing.T) {
			qa.ResourceFixture{
				MockWorkspaceClientFunc: func(mwc *mocks.MockWorkspaceClient) {
					expectSetAndGet(mwc, tc.objectType, tc.id, "data-science")
				},
				Resource: ResourcePermissions(),
				State: map[string]any{
					tc.field:         tc.id,
					"access_control": groupCanUse("data-science"),
				},
				Create: true,
			}.ApplyAndExpectData(t, map[string]any{
				"id":             "/" + tc.objectType + "/" + tc.id,
				tc.field:         tc.id,
				"object_type":    tc.objectType,
				"access_control": groupCanUse("data-science"),
			})
		})
	}
}

func TestResourcePermissionsCreate_ByDefaultLookup(t *testing.T) {
	for _, tc := range []struct {
		name, field, value, idField, objectType, id string
		expectList                                  func(*mocks.MockWorkspaceClient)
	}{
		{
			name: "interactive compute", field: "default_serverless_compute", value: "INTERACTIVE",
			idField: "serverless_compute_id", objectType: serverlessComputeType, id: testInteractiveComputeID,
			expectList: func(mwc *mocks.MockWorkspaceClient) {
				expectListServerlessComputes(mwc, defaultInteractiveCompute)
			},
		},
		{
			name: "automated compute policy", field: "default_compute_policy", value: "AUTOMATED",
			idField: "compute_policy_id", objectType: computePolicyType, id: testAutomatedComputeID,
			// The lookup skips the default Lakebase policy and the custom automated policy.
			expectList: func(mwc *mocks.MockWorkspaceClient) {
				expectListComputePolicies(mwc, defaultLakebasePolicy, customAutomatedPolicy, defaultAutomatedPolicy)
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			qa.ResourceFixture{
				MockWorkspaceClientFunc: func(mwc *mocks.MockWorkspaceClient) {
					tc.expectList(mwc)
					expectSetAndGet(mwc, tc.objectType, tc.id, "data-science")
				},
				Resource: ResourcePermissions(),
				HCL:      groupCanUseHCL(tc.field, tc.value, "data-science"),
				Create:   true,
			}.ApplyAndExpectData(t, map[string]any{
				"id":     "/" + tc.objectType + "/" + tc.id,
				tc.field: tc.value,
				// Configured by lookup, so the ID attribute must stay empty to avoid a diff on the
				// next plan.
				tc.idField:       "",
				"object_type":    tc.objectType,
				"access_control": groupCanUse("data-science"),
			})
		})
	}
}

func TestResourcePermissionsCreate_DefaultLookupErrors(t *testing.T) {
	for _, tc := range []struct {
		name, field, value, err string
		expectList              func(*mocks.MockWorkspaceClient)
	}{
		{
			name: "no default interactive compute", field: "default_serverless_compute", value: "INTERACTIVE",
			err: "default interactive serverless compute not found in this workspace, or the caller doesn't have access to it",
			expectList: func(mwc *mocks.MockWorkspaceClient) {
				expectListServerlessComputes(mwc, compute.ServerlessCompute{ServerlessComputeId: "custom", Name: "custom"})
			},
		},
		{
			name: "no default automated compute policy", field: "default_compute_policy", value: "AUTOMATED",
			err: "default automated compute policy not found in this workspace, or the caller doesn't have access to it",
			expectList: func(mwc *mocks.MockWorkspaceClient) {
				expectListComputePolicies(mwc, defaultLakebasePolicy, customAutomatedPolicy)
			},
		},
		{
			name: "compute policy list fails", field: "default_compute_policy", value: "AUTOMATED",
			err: "cannot list compute policies: serverless compute is not enabled",
			expectList: func(mwc *mocks.MockWorkspaceClient) {
				mwc.GetMockServerlessComputeServiceAPI().EXPECT().ListComputePoliciesAll(mock.Anything, compute.ListComputePoliciesRequest{}).Return(nil, &apierr.APIError{
					ErrorCode:  "PERMISSION_DENIED",
					Message:    "serverless compute is not enabled",
					StatusCode: 403,
				})
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			qa.ResourceFixture{
				MockWorkspaceClientFunc: tc.expectList,
				Resource:                ResourcePermissions(),
				State: map[string]any{
					tc.field:         tc.value,
					"access_control": groupCanUse("data-science"),
				},
				Create: true,
			}.ExpectError(t, tc.err)
		})
	}
}

func TestResourcePermissions_DefaultLookupInvalidValues(t *testing.T) {
	for _, tc := range []struct {
		field, value, err string
	}{
		{field: "default_serverless_compute", value: "AUTOMATED", err: "invalid config supplied. [default_serverless_compute] expected default_serverless_compute to be one of [INTERACTIVE], got AUTOMATED"},
		// Values are case-sensitive.
		{field: "default_compute_policy", value: "automated", err: "invalid config supplied. [default_compute_policy] expected default_compute_policy to be one of [AUTOMATED], got automated"},
	} {
		t.Run(tc.field, func(t *testing.T) {
			qa.ResourceFixture{
				Resource: ResourcePermissions(),
				HCL:      groupCanUseHCL(tc.field, tc.value, "data-science"),
				Create:   true,
			}.ExpectError(t, tc.err)
		})
	}
}

func TestGetDefaultIDs_UnsupportedValues(t *testing.T) {
	_, err := getDefaultServerlessComputeID(context.Background(), nil, "AUTOMATED")
	assert.EqualError(t, err, `unsupported default_serverless_compute "AUTOMATED"; allowed values: INTERACTIVE`)
	_, err = getDefaultComputePolicyID(context.Background(), nil, "LAKEBASE")
	assert.EqualError(t, err, `unsupported default_compute_policy "LAKEBASE"; allowed values: AUTOMATED`)
}

func TestResourcePermissionsUpdate_DefaultComputePolicy(t *testing.T) {
	qa.ResourceFixture{
		MockWorkspaceClientFunc: func(mwc *mocks.MockWorkspaceClient) {
			// Update works from the stored ID, so the default policy isn't looked up again.
			expectSetAndGet(mwc, computePolicyType, testAutomatedComputeID, "users")
		},
		InstanceState: map[string]string{
			"default_compute_policy": "AUTOMATED",
		},
		HCL:      groupCanUseHCL("default_compute_policy", "AUTOMATED", "users"),
		Resource: ResourcePermissions(),
		Update:   true,
		ID:       "/compute-policy/" + testAutomatedComputeID,
	}.ApplyAndExpectData(t, map[string]any{
		"id":                     "/compute-policy/" + testAutomatedComputeID,
		"default_compute_policy": "AUTOMATED",
		"compute_policy_id":      "",
		"object_type":            computePolicyType,
		"access_control":         groupCanUse("users"),
	})
}

func TestResourcePermissionsRead_DefaultServerlessComputeInState(t *testing.T) {
	qa.ResourceFixture{
		MockWorkspaceClientFunc: func(mwc *mocks.MockWorkspaceClient) {
			expectGet(mwc, serverlessComputeType, testInteractiveComputeID, "data-science")
		},
		InstanceState: map[string]string{
			"default_serverless_compute": "INTERACTIVE",
		},
		HCL:      groupCanUseHCL("default_serverless_compute", "INTERACTIVE", "data-science"),
		Resource: ResourcePermissions(),
		Read:     true,
		ID:       "/serverless-compute/" + testInteractiveComputeID,
	}.ApplyAndExpectData(t, map[string]any{
		// A refresh of a resource configured by type keeps the type and doesn't add the ID.
		"id":                         "/serverless-compute/" + testInteractiveComputeID,
		"default_serverless_compute": "INTERACTIVE",
		"serverless_compute_id":      "",
		"object_type":                serverlessComputeType,
		"access_control":             groupCanUse("data-science"),
	})
}

func TestResourcePermissionsRead_Import(t *testing.T) {
	for _, tc := range []struct {
		objectType, field string
	}{
		{objectType: serverlessComputeType, field: "serverless_compute_id"},
		{objectType: computePolicyType, field: "compute_policy_id"},
	} {
		t.Run(tc.objectType, func(t *testing.T) {
			qa.ResourceFixture{
				MockWorkspaceClientFunc: func(mwc *mocks.MockWorkspaceClient) {
					expectGet(mwc, tc.objectType, "abc", "data-science")
				},
				Resource: ResourcePermissions(),
				Read:     true,
				New:      true,
				ID:       "/" + tc.objectType + "/abc",
			}.ApplyAndExpectData(t, map[string]any{
				// Imports resolve to the ID field for the object type.
				"id":             "/" + tc.objectType + "/abc",
				tc.field:         "abc",
				"object_type":    tc.objectType,
				"access_control": groupCanUse("data-science"),
			})
		})
	}
}

func TestResourcePermissionsDelete_ComputePolicy(t *testing.T) {
	qa.ResourceFixture{
		MockWorkspaceClientFunc: func(mwc *mocks.MockWorkspaceClient) {
			expectGet(mwc, computePolicyType, testAutomatedComputeID, "data-science")
			// Deleting leaves only the inherited admins grant and the applying user.
			mwc.GetMockPermissionsAPI().EXPECT().Set(mock.Anything, iam.SetObjectPermissions{
				RequestObjectId:   testAutomatedComputeID,
				RequestObjectType: computePolicyType,
				AccessControlList: []iam.AccessControlRequest{
					{UserName: TestingAdminUser, PermissionLevel: "CAN_MANAGE"},
				},
			}).Return(nil, nil)
		},
		Resource: ResourcePermissions(),
		Delete:   true,
		ID:       "/compute-policy/" + testAutomatedComputeID,
	}.ApplyNoError(t)
}
