package scim

import (
	"context"
	"fmt"
	"net/http"

	"github.com/databricks/terraform-provider-databricks/common"
)

// NewServicePrincipalsAPI creates ServicePrincipalsAPI instance from provider meta.
// apiLevel controls whether account-level or workspace-level SCIM endpoints are used.
// Pass "" to infer from the provider host.
func NewServicePrincipalsAPI(ctx context.Context, m any, apiLevel string) ServicePrincipalsAPI {
	return ServicePrincipalsAPI{client: m.(*common.DatabricksClient), context: ctx, ApiLevel: apiLevel}
}

// ServicePrincipalsAPI exposes the scim servicePrincipal API
type ServicePrincipalsAPI struct {
	client   *common.DatabricksClient
	context  context.Context
	ApiLevel string
}

// CreateR ..
func (a ServicePrincipalsAPI) Create(rsp User) (sp User, err error) {
	if rsp.Schemas == nil {
		rsp.Schemas = []URN{ServicePrincipalSchema}
	}
	err = a.client.Scim(a.context, "POST", "/preview/scim/v2/ServicePrincipals", rsp, &sp, a.ApiLevel)
	return sp, err
}

func (a ServicePrincipalsAPI) Read(servicePrincipalID string, attributes string) (sp User, err error) {
	attrs := ""
	if attributes != "" {
		attrs = "?attributes=" + attributes
	}
	servicePrincipalPath := fmt.Sprintf("/preview/scim/v2/ServicePrincipals/%v%s", servicePrincipalID, attrs)
	err = a.client.Scim(a.context, "GET", servicePrincipalPath, nil, &sp, a.ApiLevel)
	return
}

func (a ServicePrincipalsAPI) Filter(filter string, excludeRoles bool) (u []User, err error) {
	var sps UserList
	req := map[string]string{}
	if filter != "" {
		req["filter"] = filter
	}
	// We exclude roles to reduce load on the scim service
	if excludeRoles {
		req["excludedAttributes"] = "roles"
	}
	err = a.client.Scim(a.context, http.MethodGet, "/preview/scim/v2/ServicePrincipals", req, &sps, a.ApiLevel)
	if err != nil {
		return
	}
	u = sps.Resources
	return
}

// Patch updates resource-friendly entity
func (a ServicePrincipalsAPI) Patch(servicePrincipalID string, r patchRequest) error {
	return a.client.Scim(a.context, http.MethodPatch, fmt.Sprintf("/preview/scim/v2/ServicePrincipals/%v", servicePrincipalID), r, nil, a.ApiLevel)
}

// Update replaces resource-friendly-entity
func (a ServicePrincipalsAPI) Update(servicePrincipalID string, updateRequest User) error {
	servicePrincipal, err := a.Read(servicePrincipalID, "groups,roles")
	if err != nil {
		return err
	}
	if updateRequest.Schemas == nil {
		updateRequest.Schemas = []URN{ServicePrincipalSchema}
	}
	updateRequest.Groups = servicePrincipal.Groups
	updateRequest.Roles = servicePrincipal.Roles
	return a.client.Scim(a.context, "PUT",
		fmt.Sprintf("/preview/scim/v2/ServicePrincipals/%v", servicePrincipalID),
		updateRequest, nil, a.ApiLevel)
}

func (a ServicePrincipalsAPI) UpdateEntitlements(servicePrincipalID string, entitlements patchRequest) error {
	return a.client.Scim(a.context, http.MethodPatch,
		fmt.Sprintf("/preview/scim/v2/ServicePrincipals/%v", servicePrincipalID), entitlements, nil, a.ApiLevel)
}

// Delete will delete the servicePrincipal given the servicePrincipal id
func (a ServicePrincipalsAPI) Delete(servicePrincipalID string) error {
	servicePrincipalPath := fmt.Sprintf("/preview/scim/v2/ServicePrincipals/%v", servicePrincipalID)
	return a.client.Scim(a.context, "DELETE", servicePrincipalPath, nil, nil, a.ApiLevel)
}
