package mws_ncc_private_endpoint_rule

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/databricks/databricks-sdk-go/service/settings"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/require"
)

func TestGcpCreateKeepsUnusedSelectorsAsConfigured(t *testing.T) {
	ctx := context.Background()
	const pscURI = "projects/p/regions/r/forwardingRules/endpoint"
	for _, tt := range []struct {
		name        string
		config      gcpEndpointModel
		api         settings.GcpEndpoint
		wantRequest settings.CreatePrivateEndpointRuleRequest
		wantState   model
	}{
		{
			name: "Google APIs",
			config: gcpEndpointModel{GoogleApiEndpoints: []googleApiEndpointsModel{{
				Endpoints: types.ListValueMust(types.StringType, []attr.Value{types.StringValue("storage.googleapis.com")}),
			}}},
			api: settings.GcpEndpoint{GoogleApiEndpoints: &settings.GoogleApiEndpoints{Endpoints: []string{"storage.googleapis.com"}}},
			wantRequest: settings.CreatePrivateEndpointRuleRequest{
				NetworkConnectivityConfigId: "ncc_id",
				PrivateEndpointRule: settings.CreatePrivateEndpointRule{
					GcpEndpoint: &settings.GcpEndpoint{
						GoogleApiEndpoints: &settings.GoogleApiEndpoints{Endpoints: []string{"storage.googleapis.com"}},
					},
				},
			},
			wantState: model{
				ID:                          types.StringValue("ncc_id/rule_id"),
				NetworkConnectivityConfigId: types.StringValue("ncc_id"),
				RuleId:                      types.StringValue("rule_id"),
				AccountId:                   types.StringValue(""),
				EndpointService:             types.StringNull(),
				GroupId:                     types.StringNull(),
				ResourceId:                  types.StringNull(),
				DomainNames:                 types.ListNull(types.StringType),
				ResourceNames:               types.ListNull(types.StringType),
				Enabled:                     types.BoolValue(false),
				EndpointName:                types.StringValue(""),
				VpcEndpointId:               types.StringValue(""),
				ConnectionState:             types.StringValue("ESTABLISHED"),
				CreationTime:                types.Int64Value(0),
				UpdatedTime:                 types.Int64Value(0),
				Deactivated:                 types.BoolValue(false),
				DeactivatedAt:               types.Int64Value(0),
				ErrorMessage:                types.StringValue(""),
				GcpEndpoint: []gcpEndpointModel{{
					AllVpcScServices: types.BoolNull(),
					GoogleApiEndpoints: []googleApiEndpointsModel{{
						Endpoints: types.ListValueMust(types.StringType, []attr.Value{types.StringValue("storage.googleapis.com")}),
					}},
					PscEndpointUri:    types.StringValue("projects/p/regions/r/forwardingRules/endpoint"),
					ServiceAttachment: types.StringNull(),
				}},
			},
		},
		{
			name: "Google APIs with explicit unused selectors",
			config: gcpEndpointModel{
				AllVpcScServices:  types.BoolValue(false),
				ServiceAttachment: types.StringValue(""),
				GoogleApiEndpoints: []googleApiEndpointsModel{{
					Endpoints: types.ListValueMust(types.StringType, []attr.Value{types.StringValue("storage.googleapis.com")}),
				}},
			},
			api: settings.GcpEndpoint{GoogleApiEndpoints: &settings.GoogleApiEndpoints{Endpoints: []string{"storage.googleapis.com"}}},
			wantRequest: settings.CreatePrivateEndpointRuleRequest{
				NetworkConnectivityConfigId: "ncc_id",
				PrivateEndpointRule: settings.CreatePrivateEndpointRule{
					GcpEndpoint: &settings.GcpEndpoint{
						GoogleApiEndpoints: &settings.GoogleApiEndpoints{Endpoints: []string{"storage.googleapis.com"}},
					},
				},
			},
			wantState: model{
				ID:                          types.StringValue("ncc_id/rule_id"),
				NetworkConnectivityConfigId: types.StringValue("ncc_id"),
				RuleId:                      types.StringValue("rule_id"),
				AccountId:                   types.StringValue(""),
				EndpointService:             types.StringNull(),
				GroupId:                     types.StringNull(),
				ResourceId:                  types.StringNull(),
				DomainNames:                 types.ListNull(types.StringType),
				ResourceNames:               types.ListNull(types.StringType),
				Enabled:                     types.BoolValue(false),
				EndpointName:                types.StringValue(""),
				VpcEndpointId:               types.StringValue(""),
				ConnectionState:             types.StringValue("ESTABLISHED"),
				CreationTime:                types.Int64Value(0),
				UpdatedTime:                 types.Int64Value(0),
				Deactivated:                 types.BoolValue(false),
				DeactivatedAt:               types.Int64Value(0),
				ErrorMessage:                types.StringValue(""),
				GcpEndpoint: []gcpEndpointModel{{
					AllVpcScServices: types.BoolValue(false),
					GoogleApiEndpoints: []googleApiEndpointsModel{{
						Endpoints: types.ListValueMust(types.StringType, []attr.Value{types.StringValue("storage.googleapis.com")}),
					}},
					PscEndpointUri:    types.StringValue("projects/p/regions/r/forwardingRules/endpoint"),
					ServiceAttachment: types.StringValue(""),
				}},
			},
		},
		{
			name:   "all VPC-SC services",
			config: gcpEndpointModel{AllVpcScServices: types.BoolValue(true)},
			api:    settings.GcpEndpoint{AllVpcScServices: true},
			wantRequest: settings.CreatePrivateEndpointRuleRequest{
				NetworkConnectivityConfigId: "ncc_id",
				PrivateEndpointRule: settings.CreatePrivateEndpointRule{
					GcpEndpoint: &settings.GcpEndpoint{AllVpcScServices: true},
				},
			},
			wantState: model{
				ID:                          types.StringValue("ncc_id/rule_id"),
				NetworkConnectivityConfigId: types.StringValue("ncc_id"),
				RuleId:                      types.StringValue("rule_id"),
				AccountId:                   types.StringValue(""),
				EndpointService:             types.StringNull(),
				GroupId:                     types.StringNull(),
				ResourceId:                  types.StringNull(),
				DomainNames:                 types.ListNull(types.StringType),
				ResourceNames:               types.ListNull(types.StringType),
				Enabled:                     types.BoolValue(false),
				EndpointName:                types.StringValue(""),
				VpcEndpointId:               types.StringValue(""),
				ConnectionState:             types.StringValue("ESTABLISHED"),
				CreationTime:                types.Int64Value(0),
				UpdatedTime:                 types.Int64Value(0),
				Deactivated:                 types.BoolValue(false),
				DeactivatedAt:               types.Int64Value(0),
				ErrorMessage:                types.StringValue(""),
				GcpEndpoint: []gcpEndpointModel{{
					AllVpcScServices:  types.BoolValue(true),
					PscEndpointUri:    types.StringValue("projects/p/regions/r/forwardingRules/endpoint"),
					ServiceAttachment: types.StringNull(),
				}},
			},
		},
		{
			name:   "service attachment",
			config: gcpEndpointModel{ServiceAttachment: types.StringValue("projects/p/regions/r/serviceAttachments/a")},
			api:    settings.GcpEndpoint{ServiceAttachment: "projects/p/regions/r/serviceAttachments/a"},
			wantRequest: settings.CreatePrivateEndpointRuleRequest{
				NetworkConnectivityConfigId: "ncc_id",
				PrivateEndpointRule: settings.CreatePrivateEndpointRule{
					GcpEndpoint: &settings.GcpEndpoint{ServiceAttachment: "projects/p/regions/r/serviceAttachments/a"},
				},
			},
			wantState: model{
				ID:                          types.StringValue("ncc_id/rule_id"),
				NetworkConnectivityConfigId: types.StringValue("ncc_id"),
				RuleId:                      types.StringValue("rule_id"),
				AccountId:                   types.StringValue(""),
				EndpointService:             types.StringNull(),
				GroupId:                     types.StringNull(),
				ResourceId:                  types.StringNull(),
				DomainNames:                 types.ListNull(types.StringType),
				ResourceNames:               types.ListNull(types.StringType),
				Enabled:                     types.BoolValue(false),
				EndpointName:                types.StringValue(""),
				VpcEndpointId:               types.StringValue(""),
				ConnectionState:             types.StringValue("ESTABLISHED"),
				CreationTime:                types.Int64Value(0),
				UpdatedTime:                 types.Int64Value(0),
				Deactivated:                 types.BoolValue(false),
				DeactivatedAt:               types.Int64Value(0),
				ErrorMessage:                types.StringValue(""),
				GcpEndpoint: []gcpEndpointModel{{
					AllVpcScServices:  types.BoolNull(),
					PscEndpointUri:    types.StringValue("projects/p/regions/r/forwardingRules/endpoint"),
					ServiceAttachment: types.StringValue("projects/p/regions/r/serviceAttachments/a"),
				}},
			},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			apiTarget := tt.api
			apiTarget.PscEndpointUri = pscURI
			rule := &settings.NccPrivateEndpointRule{RuleId: "rule_id", GcpEndpoint: &apiTarget, ConnectionState: "ESTABLISHED"}
			r := &resourcePrivateEndpointRule{backoff: tightBackoff, api: &fakeAPI{
				create: func(_ context.Context, req settings.CreatePrivateEndpointRuleRequest) (*settings.NccPrivateEndpointRule, error) {
					require.Equal(t, tt.wantRequest, req)
					return rule, nil
				},
				get: func(context.Context, settings.GetPrivateEndpointRuleRequest) (*settings.NccPrivateEndpointRule, error) {
					return rule, nil
				},
			}}
			plan := model{NetworkConnectivityConfigId: types.StringValue("ncc_id"), GcpEndpoint: []gcpEndpointModel{tt.config}}
			created := resource.CreateResponse{State: emptyState()}
			r.Create(ctx, resource.CreateRequest{Plan: rawPlan(t, ctx, plan)}, &created)
			fatalIfDiag(t, created.Diagnostics)
			require.Equal(t, tt.wantState, readModel(t, ctx, created.State))
		})
	}
}

func TestGcpUpdateRequestsExcludeReadOnlyFields(t *testing.T) {
	ctx := context.Background()
	googleAPIs := gcpEndpointModel{GoogleApiEndpoints: []googleApiEndpointsModel{{
		Endpoints: types.ListValueMust(types.StringType, []attr.Value{types.StringValue("storage.googleapis.com")}),
	}}}
	allServices := gcpEndpointModel{AllVpcScServices: types.BoolValue(true)}
	for _, tt := range []struct {
		name        string
		before      gcpEndpointModel
		after       gcpEndpointModel
		wantRequest settings.UpdateNccPrivateEndpointRuleRequest
		wantPayload string
	}{
		{
			name:   "APIs to all services",
			before: googleAPIs,
			after:  allServices,
			wantRequest: settings.UpdateNccPrivateEndpointRuleRequest{
				NetworkConnectivityConfigId: "ncc_id",
				PrivateEndpointRuleId:       "rule_id",
				UpdateMask:                  "gcp_endpoint",
				PrivateEndpointRule: settings.UpdatePrivateEndpointRule{
					GcpEndpoint: &settings.GcpEndpoint{AllVpcScServices: true},
				},
			},
			wantPayload: `{"gcp_endpoint":{"all_vpc_sc_services":true}}`,
		},
		{
			name:   "all services to APIs",
			before: allServices,
			after:  googleAPIs,
			wantRequest: settings.UpdateNccPrivateEndpointRuleRequest{
				NetworkConnectivityConfigId: "ncc_id",
				PrivateEndpointRuleId:       "rule_id",
				UpdateMask:                  "gcp_endpoint",
				PrivateEndpointRule: settings.UpdatePrivateEndpointRule{
					GcpEndpoint: &settings.GcpEndpoint{
						GoogleApiEndpoints: &settings.GoogleApiEndpoints{Endpoints: []string{"storage.googleapis.com"}},
					},
				},
			},
			wantPayload: `{"gcp_endpoint":{"google_api_endpoints":{"endpoints":["storage.googleapis.com"]}}}`,
		},
		{
			name:   "read-only PSC URI change",
			before: gcpEndpointModel{AllVpcScServices: types.BoolValue(true), PscEndpointUri: types.StringValue("old")},
			after:  allServices,
			wantRequest: settings.UpdateNccPrivateEndpointRuleRequest{
				NetworkConnectivityConfigId: "ncc_id",
				PrivateEndpointRuleId:       "rule_id",
			},
			wantPayload: `{}`,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			previous := model{ID: types.StringValue("ncc_id/rule_id"), GcpEndpoint: []gcpEndpointModel{tt.before}}
			fillListDefaults(&previous)
			plan := previous
			tt.after.PscEndpointUri = types.StringValue("projects/p/regions/r/forwardingRules/endpoint")
			plan.GcpEndpoint = []gcpEndpointModel{tt.after}
			req, diags := plan.toUpdateRequest(ctx, previous)
			fatalIfDiag(t, diags)
			require.Equal(t, &tt.wantRequest, req)
			payload, err := json.Marshal(req.PrivateEndpointRule)
			require.NoError(t, err)
			require.JSONEq(t, tt.wantPayload, string(payload))
		})
	}
}
