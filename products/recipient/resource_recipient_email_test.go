package recipient

import (
	"testing"

	"github.com/databricks/databricks-sdk-go/experimental/mocks"
	"github.com/databricks/databricks-sdk-go/service/sharing"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/mock"

	"github.com/databricks/terraform-provider-databricks/qa"
)

func TestCreateEmailRecipient(t *testing.T) {
	ipAccessList := &sharing.IpAccessList{AllowedIpAddresses: []string{"192.0.2.0/24"}}
	for _, tc := range []struct {
		name      string
		hcl       string
		recipient sharing.RecipientInfo
		wantData  map[string]any
	}{
		{
			name: "every invite setting",
			hcl: `
			name = "a"
			comment = "b"
			authentication_type = "EMAIL"
			email = "partner@example.com"
			allowed_acceptance_types = ["DATABRICKS", "TOKEN"]
			allowed_data_recipient_global_metastore_ids = ["aws:us-west-2:11111111-1111-1111-1111-111111111111"]
			ip_access_list {
				allowed_ip_addresses = ["192.0.2.0/24"]
			}
			`,
			recipient: sharing.RecipientInfo{
				Name:               "a",
				Comment:            "b",
				AuthenticationType: sharing.AuthenticationTypeEmail,
				Email:              "partner@example.com",
				AllowedAcceptanceTypes: []sharing.AuthenticationType{
					sharing.AuthenticationTypeDatabricks,
					sharing.AuthenticationTypeToken,
				},
				AllowedDataRecipientGlobalMetastoreIds: []string{"aws:us-west-2:11111111-1111-1111-1111-111111111111"},
				IpAccessList:                           ipAccessList,
			},
			wantData: map[string]any{
				"authentication_type":      "EMAIL",
				"email":                    "partner@example.com",
				"allowed_acceptance_types": []string{"DATABRICKS", "TOKEN"},
				"allowed_data_recipient_global_metastore_ids": []string{"aws:us-west-2:11111111-1111-1111-1111-111111111111"},
				"ip_access_list.0.allowed_ip_addresses":       []any{"192.0.2.0/24"},
			},
		},
		{
			// An empty allowed_acceptance_types allows TOKEN, which an IP access list needs.
			name: "IP access list with the default acceptance types",
			hcl: `
			name = "a"
			authentication_type = "EMAIL"
			email = "partner@example.com"
			ip_access_list {
				allowed_ip_addresses = ["192.0.2.0/24"]
			}
			`,
			recipient: sharing.RecipientInfo{
				Name:               "a",
				AuthenticationType: sharing.AuthenticationTypeEmail,
				Email:              "partner@example.com",
				IpAccessList:       ipAccessList,
			},
			wantData: map[string]any{
				"authentication_type":      "EMAIL",
				"email":                    "partner@example.com",
				"allowed_acceptance_types": []string{},
				"allowed_data_recipient_global_metastore_ids": []string{},
				"ip_access_list.0.allowed_ip_addresses":       []any{"192.0.2.0/24"},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			qa.ResourceFixture{
				MockWorkspaceClientFunc: func(w *mocks.MockWorkspaceClient) {
					e := w.GetMockRecipientsAPI().EXPECT()
					e.Create(mock.Anything, sharing.CreateRecipient{
						Name:                                   tc.recipient.Name,
						Comment:                                tc.recipient.Comment,
						AuthenticationType:                     tc.recipient.AuthenticationType,
						Email:                                  tc.recipient.Email,
						AllowedAcceptanceTypes:                 tc.recipient.AllowedAcceptanceTypes,
						AllowedDataRecipientGlobalMetastoreIds: tc.recipient.AllowedDataRecipientGlobalMetastoreIds,
						IpAccessList:                           tc.recipient.IpAccessList,
					}).Return(&tc.recipient, nil)
					e.GetByName(mock.Anything, "a").Return(&tc.recipient, nil)
				},
				Resource: ResourceRecipient(),
				Create:   true,
				HCL:      tc.hcl,
			}.ApplyAndExpectData(t, tc.wantData)
		})
	}
}

func TestEmailRecipientInviteSettingsDiff(t *testing.T) {
	// Set elements are keyed by their hash, as Terraform stores them.
	emailRecipientState := map[string]string{
		"id":                                  "a",
		"name":                                "a",
		"authentication_type":                 "EMAIL",
		"email":                               "partner@example.com",
		"allowed_acceptance_types.#":          "2",
		"allowed_acceptance_types.2753945795": "DATABRICKS",
		"allowed_acceptance_types.432750434":  "TOKEN",
		"allowed_data_recipient_global_metastore_ids.#":          "2",
		"allowed_data_recipient_global_metastore_ids.2325842600": "aws:us-west-2:11111111-1111-1111-1111-111111111111",
		"allowed_data_recipient_global_metastore_ids.2967724350": "aws:us-east-1:22222222-2222-2222-2222-222222222222",
		"provider_config.#": "0",
		"tokens.#":          "0",
	}
	for _, tc := range []struct {
		name                   string
		email                  string
		allowedAcceptanceTypes string
		allowedMetastoreIDs    string
		want                   map[string]*terraform.ResourceAttrDiff
	}{
		{
			name:                   "reordered allowlists",
			email:                  "partner@example.com",
			allowedAcceptanceTypes: `["TOKEN", "DATABRICKS"]`,
			allowedMetastoreIDs:    `["aws:us-east-1:22222222-2222-2222-2222-222222222222", "aws:us-west-2:11111111-1111-1111-1111-111111111111"]`,
			want:                   map[string]*terraform.ResourceAttrDiff{},
		},
		{
			name:                   "email case changed",
			email:                  "Partner@Example.com",
			allowedAcceptanceTypes: `["DATABRICKS", "TOKEN"]`,
			allowedMetastoreIDs:    `["aws:us-west-2:11111111-1111-1111-1111-111111111111", "aws:us-east-1:22222222-2222-2222-2222-222222222222"]`,
			want:                   map[string]*terraform.ResourceAttrDiff{},
		},
		{
			name:                   "acceptance type removed",
			email:                  "partner@example.com",
			allowedAcceptanceTypes: `["DATABRICKS"]`,
			allowedMetastoreIDs:    `["aws:us-west-2:11111111-1111-1111-1111-111111111111", "aws:us-east-1:22222222-2222-2222-2222-222222222222"]`,
			// A replacement diff lists every attribute; the removed TOKEN entry forces it.
			want: map[string]*terraform.ResourceAttrDiff{
				"activated":                                              {NewComputed: true},
				"activation_url":                                         {NewComputed: true},
				"allowed_acceptance_types.#":                             {Old: "2", New: "1", RequiresNew: true},
				"allowed_acceptance_types.2753945795":                    {Old: "DATABRICKS", New: "DATABRICKS"},
				"allowed_acceptance_types.432750434":                     {Old: "TOKEN", NewRemoved: true, RequiresNew: true},
				"allowed_data_recipient_global_metastore_ids.#":          {Old: "2", New: "2"},
				"allowed_data_recipient_global_metastore_ids.2325842600": {Old: "aws:us-west-2:11111111-1111-1111-1111-111111111111", New: "aws:us-west-2:11111111-1111-1111-1111-111111111111"},
				"allowed_data_recipient_global_metastore_ids.2967724350": {Old: "aws:us-east-1:22222222-2222-2222-2222-222222222222", New: "aws:us-east-1:22222222-2222-2222-2222-222222222222"},
				"authentication_type":                                    {Old: "EMAIL", New: "EMAIL"},
				"cloud":                                                  {NewComputed: true},
				"created_at":                                             {NewComputed: true},
				"created_by":                                             {NewComputed: true},
				"email":                                                  {Old: "partner@example.com", New: "partner@example.com"},
				"id":                                                     {Old: "a", NewComputed: true},
				"metastore_id":                                           {NewComputed: true},
				"name":                                                   {Old: "a", New: "a"},
				"provider_config.#":                                      {Old: "0", NewComputed: true},
				"region":                                                 {NewComputed: true},
				"tokens.#":                                               {Old: "0", NewComputed: true},
				"updated_at":                                             {NewComputed: true},
				"updated_by":                                             {NewComputed: true},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			qa.ResourceFixture{
				Resource:      ResourceRecipient(),
				ID:            "a",
				InstanceState: emailRecipientState,
				HCL: `
				name = "a"
				authentication_type = "EMAIL"
				email = "` + tc.email + `"
				allowed_acceptance_types = ` + tc.allowedAcceptanceTypes + `
				allowed_data_recipient_global_metastore_ids = ` + tc.allowedMetastoreIDs + `
				`,
				ExpectedDiff: tc.want,
			}.ApplyNoError(t)
		})
	}
}

func TestRecipientInviteFieldsMatchAuthenticationType(t *testing.T) {
	for _, tc := range []struct {
		name    string
		state   map[string]string
		hcl     string
		wantErr string
	}{
		{
			name: "email on a TOKEN recipient",
			hcl: `
			name = "a"
			authentication_type = "TOKEN"
			email = "partner@example.com"
			`,
			wantErr: "email is only supported when authentication_type is EMAIL",
		},
		{
			name:  "email added to an existing TOKEN recipient",
			state: map[string]string{"id": "a", "name": "a", "authentication_type": "TOKEN"},
			hcl: `
			name = "a"
			authentication_type = "TOKEN"
			email = "partner@example.com"
			`,
			wantErr: "email is only supported when authentication_type is EMAIL",
		},
		{
			name: "allowed_acceptance_types on a TOKEN recipient",
			hcl: `
			name = "a"
			authentication_type = "TOKEN"
			allowed_acceptance_types = ["TOKEN"]
			`,
			wantErr: "allowed_acceptance_types is only supported when authentication_type is EMAIL",
		},
		{
			name: "allowed_data_recipient_global_metastore_ids on a DATABRICKS recipient",
			hcl: `
			name = "a"
			authentication_type = "DATABRICKS"
			data_recipient_global_metastore_id = "aws:us-west-2:11111111-1111-1111-1111-111111111111"
			allowed_data_recipient_global_metastore_ids = ["aws:us-east-1:22222222-2222-2222-2222-222222222222"]
			`,
			wantErr: "allowed_data_recipient_global_metastore_ids is only supported when authentication_type is EMAIL",
		},
		{
			name: "EMAIL recipient without email",
			hcl: `
			name = "a"
			authentication_type = "EMAIL"
			`,
			wantErr: "email is required when authentication_type is EMAIL",
		},
		{
			name: "data_recipient_global_metastore_id on an EMAIL recipient",
			hcl: `
			name = "a"
			authentication_type = "EMAIL"
			email = "partner@example.com"
			data_recipient_global_metastore_id = "aws:us-west-2:11111111-1111-1111-1111-111111111111"
			`,
			wantErr: "data_recipient_global_metastore_id is not supported when authentication_type is EMAIL; use allowed_data_recipient_global_metastore_ids",
		},
		{
			name: "data_recipient_global_metastore_id added to an existing EMAIL recipient",
			state: map[string]string{
				"id":                  "a",
				"name":                "a",
				"authentication_type": "EMAIL",
				"email":               "partner@example.com",
			},
			hcl: `
			name = "a"
			authentication_type = "EMAIL"
			email = "partner@example.com"
			data_recipient_global_metastore_id = "aws:us-west-2:11111111-1111-1111-1111-111111111111"
			`,
			wantErr: "data_recipient_global_metastore_id is not supported when authentication_type is EMAIL; use allowed_data_recipient_global_metastore_ids",
		},
		{
			name: "ip_access_list on an EMAIL recipient without TOKEN acceptance",
			hcl: `
			name = "a"
			authentication_type = "EMAIL"
			email = "partner@example.com"
			allowed_acceptance_types = ["DATABRICKS"]
			ip_access_list {
				allowed_ip_addresses = ["192.0.2.0/24"]
			}
			`,
			wantErr: "ip_access_list is only supported when allowed_acceptance_types allows TOKEN",
		},
		{
			name: "ip_access_list added in place to an existing EMAIL recipient without TOKEN acceptance",
			// Set elements are keyed by their hash, as Terraform stores them.
			state: map[string]string{
				"id":                                  "a",
				"name":                                "a",
				"authentication_type":                 "EMAIL",
				"email":                               "partner@example.com",
				"allowed_acceptance_types.#":          "1",
				"allowed_acceptance_types.2753945795": "DATABRICKS",
			},
			hcl: `
			name = "a"
			authentication_type = "EMAIL"
			email = "partner@example.com"
			allowed_acceptance_types = ["DATABRICKS"]
			ip_access_list {
				allowed_ip_addresses = ["192.0.2.0/24"]
			}
			`,
			wantErr: "ip_access_list is only supported when allowed_acceptance_types allows TOKEN",
		},
		{
			// The default, empty allowed_acceptance_types allows TOKEN.
			name: "TOKEN acceptance removed from an existing EMAIL recipient with an ip_access_list",
			state: map[string]string{
				"id":                  "a",
				"name":                "a",
				"authentication_type": "EMAIL",
				"email":               "partner@example.com",
				"ip_access_list.#":    "1",
				"ip_access_list.0.allowed_ip_addresses.#": "1",
				"ip_access_list.0.allowed_ip_addresses.0": "192.0.2.0/24",
			},
			hcl: `
			name = "a"
			authentication_type = "EMAIL"
			email = "partner@example.com"
			allowed_acceptance_types = ["DATABRICKS"]
			ip_access_list {
				allowed_ip_addresses = ["192.0.2.0/24"]
			}
			`,
			wantErr: "ip_access_list is only supported when allowed_acceptance_types allows TOKEN",
		},
		{
			name: "unknown acceptance type",
			hcl: `
			name = "a"
			authentication_type = "EMAIL"
			email = "partner@example.com"
			allowed_acceptance_types = ["token"]
			`,
			wantErr: "invalid config supplied. [allowed_acceptance_types] expected allowed_acceptance_types.0 to be one of [TOKEN DATABRICKS], got token",
		},
		{
			name: "upper-case metastore UUID",
			hcl: `
			name = "a"
			authentication_type = "EMAIL"
			email = "partner@example.com"
			allowed_data_recipient_global_metastore_ids = ["aws:us-west-2:ABCDEF00-1111-1111-1111-111111111111"]
			`,
			wantErr: "invalid config supplied. [allowed_data_recipient_global_metastore_ids] invalid value for allowed_data_recipient_global_metastore_ids.0 (the metastore UUID must be lower case)",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			qa.ResourceFixture{
				Resource:      ResourceRecipient(),
				Create:        tc.state == nil,
				Update:        tc.state != nil,
				ID:            tc.state["id"],
				InstanceState: tc.state,
				HCL:           tc.hcl,
			}.ExpectError(t, tc.wantErr)
		})
	}
}
