package obo_token

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/databricks/databricks-sdk-go/apierr"
	"github.com/databricks/terraform-provider-databricks/common"
	"github.com/databricks/terraform-provider-databricks/qa"
	"github.com/databricks/terraform-provider-databricks/tokens"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
)

func TestResourceOboTokenRead(t *testing.T) {
	qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   "GET",
				Resource: "/api/2.0/token-management/tokens/abc",

				Response: tokens.TokenResponse{
					TokenInfo: &tokens.TokenInfo{
						Comment:    "Hello, world!",
						ExpiryTime: time.Now().UnixMilli() + 1000,
					},
				},
			},
		},
		Resource: ResourceOboToken(),
		Read:     true,
		New:      true,
		ID:       "abc",
	}.ApplyAndExpectData(t, map[string]any{
		"comment": "Hello, world!",
		"id":      "abc",
	})
}

func TestResourceOboTokenRead_NoExpire(t *testing.T) {
	qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   "GET",
				Resource: "/api/2.0/token-management/tokens/abc",

				Response: tokens.TokenResponse{
					TokenInfo: &tokens.TokenInfo{
						Comment:    "Hello, world!",
						ExpiryTime: -1,
					},
				},
			},
		},
		Resource: ResourceOboToken(),
		Read:     true,
		New:      true,
		ID:       "abc",
	}.ApplyAndExpectData(t, map[string]any{
		"comment": "Hello, world!",
		"id":      "abc",
	})
}

func TestResourceOboTokenRead_Expired(t *testing.T) {
	qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   "GET",
				Resource: "/api/2.0/token-management/tokens/abc",

				Response: tokens.TokenResponse{
					TokenInfo: &tokens.TokenInfo{
						Comment:    "Hello, world!",
						ExpiryTime: time.Now().UnixMilli() - 1000,
					},
				},
			},
		},
		Resource: ResourceOboToken(),
		Read:     true,
		Removed:  true,
		ID:       "abc",
	}.ApplyAndExpectData(t, map[string]any{
		"id": "",
	})
}

func TestResourceOboTokenRead_Error(t *testing.T) {
	qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   "GET",
				Resource: "/api/2.0/token-management/tokens/abc",
				Status:   500,
				Response: apierr.APIError{
					Message: "nope",
				},
			},
		},
		Resource: ResourceOboToken(),
		Read:     true,
		New:      true,
		ID:       "abc",
	}.ExpectError(t, "nope")

}
func TestResourceOboTokenRead_NotFound(t *testing.T) {
	qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   "GET",
				Resource: "/api/2.0/token-management/tokens/abc",
				Response: apierr.APIError{
					ErrorCode: "NOT_FOUND",
					Message:   "Token does not exist",
				},
				Status: 404,
			},
		},
		Resource: ResourceOboToken(),
		Read:     true,
		Removed:  true,
		ID:       "abc",
	}.ApplyAndExpectData(t, map[string]any{
		"id": "",
	})
}

func TestResourceOboTokenCreate_Error(t *testing.T) {
	qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   "POST",
				Resource: "/api/2.0/token-management/on-behalf-of/tokens",
				Status:   500,
				Response: apierr.APIError{
					Message: "nope",
				},
			},
		},
		Resource: ResourceOboToken(),
		Create:   true,
		New:      true,
	}.ExpectError(t, "nope")
}

func TestResourceOboTokenCreate(t *testing.T) {
	qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   "POST",
				Resource: "/api/2.0/token-management/on-behalf-of/tokens",
				ExpectedRequest: OboToken{
					ApplicationID:   "abc",
					LifetimeSeconds: 60,
					Comment:         "e",
				},
				Response: tokens.TokenResponse{
					TokenValue: "s#Cr3t!11",
					TokenInfo: &tokens.TokenInfo{
						TokenID:    "bcd",
						ExpiryTime: time.Now().UnixMilli() + 1000,
					},
				},
			},
			{
				Method:   "GET",
				Resource: "/api/2.0/token-management/tokens/bcd",
				Response: tokens.TokenResponse{
					TokenInfo: &tokens.TokenInfo{
						Comment:    "Hello, world!",
						ExpiryTime: time.Now().UnixMilli() + 1000,
					},
				},
			},
		},
		Resource: ResourceOboToken(),
		Create:   true,
		HCL: `
		application_id = "abc"
		comment = "e"
		lifetime_seconds = 60
		`,
		New: true,
	}.ApplyAndExpectData(t, map[string]any{
		"comment": "Hello, world!",
		"id":      "bcd",
	})
}

func TestResourceOboTokenDelete(t *testing.T) {
	qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   "DELETE",
				Resource: "/api/2.0/token-management/tokens/abc?",
			},
		},
		Resource: ResourceOboToken(),
		Delete:   true,
		New:      true,
		ID:       "abc",
	}.ApplyNoError(t)
}

func TestResourceOboTokenCreateNoLifetimeOrComment(t *testing.T) {
	qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   "POST",
				Resource: "/api/2.0/token-management/on-behalf-of/tokens",
				ExpectedRequest: OboToken{
					ApplicationID: "abc",
				},
				Response: tokens.TokenResponse{
					TokenValue: "s#Cr3t!11",
					TokenInfo: &tokens.TokenInfo{
						TokenID:    "bcd",
						ExpiryTime: time.Now().UnixMilli() + 1000,
					},
				},
			},
			{
				Method:   "GET",
				Resource: "/api/2.0/token-management/tokens/bcd",
				Response: tokens.TokenResponse{
					TokenInfo: &tokens.TokenInfo{
						TokenID:    "bcd",
						ExpiryTime: time.Now().UnixMilli() + 1000,
					},
				},
			},
		},
		Resource: ResourceOboToken(),
		Create:   true,
		HCL: `
		application_id = "abc"
		`,
		New: true,
	}.ApplyAndExpectData(t, map[string]any{
		"id": "bcd",
	})
}

func TestResourceOboTokenCreateScopes(t *testing.T) {
	runScopedTokenCreateCases(t, ResourceOboToken(), true, []scopedTokenCreateCase{
		{
			name:      "unconfigured scopes",
			config:    map[string]any{"application_id": "app"},
			request:   map[string]any{"application_id": "app"},
			wantState: map[string]string{"effective_scopes.#": "0", "application_id": "app", "comment": "", "id": "abc", "provider_config.#": "1", "provider_config.0.workspace_id": "12345", "scopes.#": "0", "token_value": "fixture-token"},
		},
		{
			name:      "unconfigured scopes with explicit empty response",
			config:    map[string]any{"application_id": "app"},
			request:   map[string]any{"application_id": "app"},
			response:  `{"token_value":"fixture-token","token_info":{"token_id":"abc","scopes":[]}}`,
			wantState: map[string]string{"effective_scopes.#": "0", "application_id": "app", "comment": "", "id": "abc", "provider_config.#": "1", "provider_config.0.workspace_id": "12345", "scopes.#": "0", "token_value": "fixture-token"},
		},
		{
			name:       "read returns scopes after unconfigured create",
			config:     map[string]any{"application_id": "app"},
			request:    map[string]any{"application_id": "app"},
			readScopes: []string{"a"},
			wantState:  map[string]string{"effective_scopes.#": "0", "application_id": "app", "comment": "", "id": "abc", "provider_config.#": "1", "provider_config.0.workspace_id": "12345", "scopes.#": "1", "scopes.2352259389": "a", "token_value": "fixture-token"},
			wantDiff:   map[string]*terraform.ResourceAttrDiff{"application_id": {Old: "app", New: "app"}, "effective_scopes.#": {Old: "0", NewComputed: true}, "provider_config.#": {Old: "1", NewComputed: true}, "scopes.#": {Old: "1", New: "0", RequiresNew: true}, "scopes.2352259389": {Old: "a", NewRemoved: true, RequiresNew: true}, "token_value": {Old: "fixture-token", NewComputed: true, Sensitive: true}},
		},
		{
			name:           "unconfigured scopes returned by workspace",
			config:         map[string]any{"application_id": "app"},
			request:        map[string]any{"application_id": "app"},
			responseScopes: []string{"a"},
			wantDeletes:    1,
			wantError:      `workspace stored scopes ["a"] on a token created without scopes; set scopes to the stored values`,
		},
		{
			name:           "configured scopes",
			config:         map[string]any{"application_id": "app", "scopes": []any{"a", "b"}},
			request:        map[string]any{"application_id": "app", "scopes": []string{"a", "b"}},
			responseScopes: []string{"a", "b"},
			readScopes:     []string{"a", "b"},
			wantState:      map[string]string{"effective_scopes.#": "0", "application_id": "app", "comment": "", "id": "abc", "provider_config.#": "1", "provider_config.0.workspace_id": "12345", "scopes.#": "2", "scopes.2352259389": "a", "scopes.2803495678": "b", "token_value": "fixture-token"},
		},
		{
			name:           "reordered scopes",
			config:         map[string]any{"application_id": "app", "scopes": []any{"b", "a"}},
			request:        map[string]any{"application_id": "app", "scopes": []string{"a", "b"}},
			responseScopes: []string{"b", "a"},
			readScopes:     []string{"a", "b"},
			wantState:      map[string]string{"effective_scopes.#": "0", "application_id": "app", "comment": "", "id": "abc", "provider_config.#": "1", "provider_config.0.workspace_id": "12345", "scopes.#": "2", "scopes.2352259389": "a", "scopes.2803495678": "b", "token_value": "fixture-token"},
		},
		{
			name:           "different scopes",
			config:         map[string]any{"application_id": "app", "scopes": []any{"a", "b"}},
			request:        map[string]any{"application_id": "app", "scopes": []string{"a", "b"}},
			responseScopes: []string{"c"},
			wantDeletes:    1,
			wantError:      `workspace did not apply the requested scopes: requested ["a" "b"], stored ["c"]; set scopes to the stored values`,
		},
		{
			name:           "canonical alias",
			config:         map[string]any{"application_id": "app", "scopes": []any{"sql:query"}},
			request:        map[string]any{"application_id": "app", "scopes": []string{"sql:query"}},
			responseScopes: []string{"sql:restricted-query"},
			wantDeletes:    1,
			wantError:      `workspace did not apply the requested scopes: requested ["sql:query"], stored ["sql:restricted-query"]; set scopes to the stored values`,
		},
		{
			name:        "workspace omits scopes",
			config:      map[string]any{"application_id": "app", "scopes": []any{"sql"}},
			request:     map[string]any{"application_id": "app", "scopes": []string{"sql"}},
			wantDeletes: 1,
			wantError:   `workspace did not apply the requested scopes: requested ["sql"], stored []; the workspace may not support scoped tokens`,
		},
		{
			name:        "workspace returns empty scopes",
			config:      map[string]any{"application_id": "app", "scopes": []any{"sql"}},
			request:     map[string]any{"application_id": "app", "scopes": []string{"sql"}},
			response:    `{"token_value":"fixture-token","token_info":{"token_id":"abc","scopes":[]}}`,
			wantDeletes: 1,
			wantError:   `workspace did not apply the requested scopes: requested ["sql"], stored []; the workspace may not support scoped tokens`,
		},
		{
			name:      "missing token info",
			config:    map[string]any{"application_id": "app", "scopes": []any{"sql"}},
			request:   map[string]any{"application_id": "app", "scopes": []string{"sql"}},
			response:  `{"token_value":"fixture-token"}`,
			wantError: `workspace did not return the created token ID; the token may need manual revocation`,
		},
		{
			name:      "missing token info without scopes",
			config:    map[string]any{"application_id": "app"},
			request:   map[string]any{"application_id": "app"},
			response:  `{"token_value":"fixture-token"}`,
			wantError: `workspace did not return the created token ID; the token may need manual revocation`,
		},
		{
			name:      "missing token id",
			config:    map[string]any{"application_id": "app"},
			request:   map[string]any{"application_id": "app"},
			response:  `{"token_value":"fixture-token","token_info":{}}`,
			wantError: `workspace did not return the created token ID; the token may need manual revocation`,
		},
		{
			name:           "delete fails",
			config:         map[string]any{"application_id": "app", "scopes": []any{"sql"}},
			request:        map[string]any{"application_id": "app", "scopes": []string{"sql"}},
			responseScopes: []string{"c"},
			deleteStatus:   400,
			wantDeletes:    1,
			wantError:      `workspace did not apply the requested scopes: requested ["sql"], stored ["c"]; set scopes to the stored values; delete token "abc": delete denied`,
		},
	})
}

func TestResourceOboTokenRefreshScopes(t *testing.T) {
	runScopedTokenReadCases(t, ResourceOboToken(), true, []scopedTokenReadCase{
		{name: "unchanged", config: map[string]any{"application_id": "app", "scopes": []any{"a", "b"}}, scopes: []string{"a", "b"}, wantState: map[string]string{"effective_scopes.#": "0", "application_id": "app", "comment": "", "id": "abc", "provider_config.#": "1", "provider_config.0.workspace_id": "12345", "scopes.#": "2", "scopes.2352259389": "a", "scopes.2803495678": "b"}},
		{name: "changed", config: map[string]any{"application_id": "app", "scopes": []any{"a", "b"}}, scopes: []string{"a", "c"}, wantState: map[string]string{"effective_scopes.#": "0", "application_id": "app", "comment": "", "id": "abc", "provider_config.#": "1", "provider_config.0.workspace_id": "12345", "scopes.#": "2", "scopes.2352259389": "a", "scopes.3187852223": "c"}, wantDiff: map[string]*terraform.ResourceAttrDiff{"effective_scopes.#": {Old: "0", NewComputed: true}, "application_id": {Old: "app", New: "app"}, "provider_config.#": {Old: "1", NewComputed: true}, "scopes.#": {Old: "2", New: "2"}, "scopes.2352259389": {Old: "a", New: "a"}, "scopes.2803495678": {New: "b", RequiresNew: true}, "scopes.3187852223": {Old: "c", NewRemoved: true, RequiresNew: true}, "token_value": {NewComputed: true, Sensitive: true}}},
		{name: "empty response", config: map[string]any{"application_id": "app", "scopes": []any{"a", "b"}}, wantState: map[string]string{"effective_scopes.#": "0", "application_id": "app", "comment": "", "id": "abc", "provider_config.#": "1", "provider_config.0.workspace_id": "12345", "scopes.#": "0"}, wantDiff: map[string]*terraform.ResourceAttrDiff{"effective_scopes.#": {Old: "0", NewComputed: true}, "application_id": {Old: "app", New: "app"}, "provider_config.#": {Old: "1", NewComputed: true}, "scopes.#": {Old: "0", New: "2", RequiresNew: true}, "scopes.2352259389": {New: "a", RequiresNew: true}, "scopes.2803495678": {New: "b", RequiresNew: true}, "token_value": {NewComputed: true, Sensitive: true}}},
		{name: "unconfigured empty response", legacyState: true, config: map[string]any{"application_id": "app"}, wantState: map[string]string{"effective_scopes.#": "0", "scopes.#": "0", "application_id": "app", "comment": "", "id": "abc", "provider_config.#": "1", "provider_config.0.workspace_id": "12345"}},
		{name: "effective scopes differ", config: map[string]any{"application_id": "app", "scopes": []any{"a", "b"}}, scopes: []string{"a", "b"}, effectiveScopes: []string{"c"}, wantState: map[string]string{"effective_scopes.#": "1", "effective_scopes.3187852223": "c", "application_id": "app", "comment": "", "id": "abc", "provider_config.#": "1", "provider_config.0.workspace_id": "12345", "scopes.#": "2", "scopes.2352259389": "a", "scopes.2803495678": "b"}},
		{name: "unconfigured with effective scopes", config: map[string]any{"application_id": "app"}, effectiveScopes: []string{"c"}, wantState: map[string]string{"effective_scopes.#": "1", "effective_scopes.3187852223": "c", "scopes.#": "0", "application_id": "app", "comment": "", "id": "abc", "provider_config.#": "1", "provider_config.0.workspace_id": "12345"}},
		{name: "effective scopes removed", config: map[string]any{"application_id": "app"}, previousEffectiveScopes: []string{"c"}, wantState: map[string]string{"effective_scopes.#": "0", "scopes.#": "0", "application_id": "app", "comment": "", "id": "abc", "provider_config.#": "1", "provider_config.0.workspace_id": "12345"}},
		{name: "unconfigured", legacyState: true, config: map[string]any{"application_id": "app"}, scopes: []string{"a", "b"}, wantState: map[string]string{"effective_scopes.#": "0", "application_id": "app", "comment": "", "id": "abc", "provider_config.#": "1", "provider_config.0.workspace_id": "12345", "scopes.#": "2", "scopes.2352259389": "a", "scopes.2803495678": "b"}, wantDiff: map[string]*terraform.ResourceAttrDiff{"application_id": {Old: "app", New: "app"}, "effective_scopes.#": {Old: "0", NewComputed: true}, "provider_config.#": {Old: "1", NewComputed: true}, "scopes.#": {Old: "2", New: "0", RequiresNew: true}, "scopes.2352259389": {Old: "a", NewRemoved: true, RequiresNew: true}, "scopes.2803495678": {Old: "b", NewRemoved: true, RequiresNew: true}, "token_value": {NewComputed: true, Sensitive: true}}},
	})
}

func TestResourceOboTokenCreateDisableAutoscoping(t *testing.T) {
	runScopedTokenCreateCases(t, ResourceOboToken(), true, []scopedTokenCreateCase{
		{name: "unset", config: map[string]any{"application_id": "app"}, request: map[string]any{"application_id": "app"}, wantState: map[string]string{"effective_scopes.#": "0", "application_id": "app", "comment": "", "id": "abc", "provider_config.#": "1", "provider_config.0.workspace_id": "12345", "scopes.#": "0", "token_value": "fixture-token"}},
		{name: "false", config: map[string]any{"application_id": "app", "disable_autoscoping": false}, request: map[string]any{"application_id": "app"}, wantState: map[string]string{"disable_autoscoping": "false", "effective_scopes.#": "0", "application_id": "app", "comment": "", "id": "abc", "provider_config.#": "1", "provider_config.0.workspace_id": "12345", "scopes.#": "0", "token_value": "fixture-token"}},
		{name: "true", config: map[string]any{"application_id": "app", "disable_autoscoping": true}, request: map[string]any{"application_id": "app", "disable_autoscoping": true}, wantState: map[string]string{"disable_autoscoping": "true", "effective_scopes.#": "0", "application_id": "app", "comment": "", "id": "abc", "provider_config.#": "1", "provider_config.0.workspace_id": "12345", "scopes.#": "0", "token_value": "fixture-token"}},
		{name: "scopes and true", config: map[string]any{"application_id": "app", "scopes": []any{"sql"}, "disable_autoscoping": true}, request: map[string]any{"application_id": "app", "scopes": []string{"sql"}, "disable_autoscoping": true}, responseScopes: []string{"sql"}, readScopes: []string{"sql"}, wantState: map[string]string{"disable_autoscoping": "true", "effective_scopes.#": "0", "application_id": "app", "comment": "", "id": "abc", "provider_config.#": "1", "provider_config.0.workspace_id": "12345", "scopes.#": "1", "scopes.1975394182": "sql", "token_value": "fixture-token"}},
		{name: "scopes and false", config: map[string]any{"application_id": "app", "scopes": []any{"sql"}, "disable_autoscoping": false}, request: map[string]any{"application_id": "app", "scopes": []string{"sql"}}, responseScopes: []string{"sql"}, readScopes: []string{"sql"}, wantState: map[string]string{"disable_autoscoping": "false", "effective_scopes.#": "0", "application_id": "app", "comment": "", "id": "abc", "provider_config.#": "1", "provider_config.0.workspace_id": "12345", "scopes.#": "1", "scopes.1975394182": "sql", "token_value": "fixture-token"}},
	})
}

func TestResourceOboTokenRefreshDisableAutoscoping(t *testing.T) {
	runScopedTokenReadCases(t, ResourceOboToken(), true, []scopedTokenReadCase{
		{name: "true unchanged", config: map[string]any{"application_id": "app", "disable_autoscoping": true}, wantState: map[string]string{"disable_autoscoping": "true", "effective_scopes.#": "0", "application_id": "app", "comment": "", "id": "abc", "provider_config.#": "1", "provider_config.0.workspace_id": "12345", "scopes.#": "0"}},
		{name: "true to false", config: map[string]any{"application_id": "app", "disable_autoscoping": true}, nextConfig: map[string]any{"application_id": "app", "disable_autoscoping": false}, wantState: map[string]string{"disable_autoscoping": "true", "effective_scopes.#": "0", "application_id": "app", "comment": "", "id": "abc", "provider_config.#": "1", "provider_config.0.workspace_id": "12345", "scopes.#": "0"}, wantDiff: map[string]*terraform.ResourceAttrDiff{"application_id": {Old: "app", New: "app"}, "disable_autoscoping": {Old: "true", New: "false", RequiresNew: true}, "effective_scopes.#": {Old: "0", NewComputed: true}, "provider_config.#": {Old: "1", NewComputed: true}, "token_value": {NewComputed: true, Sensitive: true}}},
		{name: "false to true", config: map[string]any{"application_id": "app", "disable_autoscoping": false}, nextConfig: map[string]any{"application_id": "app", "disable_autoscoping": true}, wantState: map[string]string{"disable_autoscoping": "false", "effective_scopes.#": "0", "application_id": "app", "comment": "", "id": "abc", "provider_config.#": "1", "provider_config.0.workspace_id": "12345", "scopes.#": "0"}, wantDiff: map[string]*terraform.ResourceAttrDiff{"application_id": {Old: "app", New: "app"}, "disable_autoscoping": {Old: "false", New: "true", RequiresNew: true}, "effective_scopes.#": {Old: "0", NewComputed: true}, "provider_config.#": {Old: "1", NewComputed: true}, "token_value": {NewComputed: true, Sensitive: true}}},
	})
}

type countedTokenResponse struct {
	calls *atomic.Int32
	body  string
}

func (r countedTokenResponse) MarshalJSON() ([]byte, error) {
	r.calls.Add(1)
	return []byte(r.body), nil
}

type scopedTokenCreateCase struct {
	name           string
	config         map[string]any
	request        map[string]any
	responseScopes []string
	response       any
	readScopes     []string
	deleteStatus   int
	wantDeletes    int32
	wantError      string
	wantState      map[string]string
	wantDiff       map[string]*terraform.ResourceAttrDiff
}

func runScopedTokenCreateCases(t *testing.T, resource common.Resource, obo bool, cases []scopedTokenCreateCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var deletes atomic.Int32
			info := &tokens.TokenInfo{TokenID: "abc", ExpiryTime: -1, Scopes: tc.responseScopes}
			readInfo := tokens.TokenInfo{TokenID: "abc", ExpiryTime: -1, Scopes: tc.readScopes}
			createPath := "/api/2.0/token/create"
			readPath := "/api/2.0/token/list"
			deletePath := "/api/2.0/token/delete"
			deleteMethod := "POST"
			var readResponse any = tokens.TokenList{TokenInfos: []tokens.TokenInfo{readInfo}}
			var deleteRequest any = map[string]string{"token_id": "abc"}
			if obo {
				createPath = "/api/2.0/token-management/on-behalf-of/tokens"
				readPath = "/api/2.0/token-management/tokens/abc"
				deletePath = "/api/2.0/token-management/tokens/abc?"
				deleteMethod = "DELETE"
				readResponse = tokens.TokenResponse{TokenInfo: &readInfo}
				deleteRequest = nil
			}
			deleteBody := `{}`
			if tc.deleteStatus != 0 {
				deleteBody = `{"message":"delete denied"}`
			}
			response := tc.response
			if response == nil {
				response = tokens.TokenResponse{TokenValue: "fixture-token", TokenInfo: info}
			}
			d, err := (qa.ResourceFixture{
				Resource: resource,
				State:    tc.config,
				Create:   true,
				Fixtures: []qa.HTTPFixture{
					{Method: "POST", Resource: createPath, ExpectedRequest: tc.request, Response: response},
					{Method: "GET", Resource: readPath, Response: readResponse},
					{Method: deleteMethod, Resource: deletePath, ExpectedRequest: deleteRequest, Status: tc.deleteStatus, Response: countedTokenResponse{calls: &deletes, body: deleteBody}},
				},
			}).Apply(t)
			if tc.wantError != "" {
				assert.EqualError(t, err, tc.wantError)
				if assert.NotNil(t, d) {
					assert.Equal(t, "", d.Id())
					assert.Nil(t, d.State())
				}
			} else {
				if !assert.NoError(t, err) || d == nil {
					return
				}
				assert.Equal(t, tc.wantState, d.State().Attributes)
				if tc.wantDiff != nil {
					client, server, err := qa.HttpFixtureClient(t, nil)
					if !assert.NoError(t, err) {
						return
					}
					defer server.Close()
					diff, err := resource.ToResource().Diff(context.Background(), d.State(), terraform.NewResourceConfigRaw(tc.config), client)
					if !assert.NoError(t, err) || !assert.NotNil(t, diff) {
						return
					}
					assert.Equal(t, tc.wantDiff, diff.Attributes)
				}
			}
			assert.Equal(t, tc.wantDeletes, deletes.Load(), "delete calls")
		})
	}
}

type scopedTokenReadCase struct {
	name                    string
	config                  map[string]any
	nextConfig              map[string]any
	scopes                  []string
	effectiveScopes         []string
	previousEffectiveScopes []string
	legacyState             bool
	wantState               map[string]string
	wantDiff                map[string]*terraform.ResourceAttrDiff
}

func runScopedTokenReadCases(t *testing.T, resource common.Resource, obo bool, cases []scopedTokenReadCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			info := map[string]any{"token_id": "abc", "expiry_time": -1, "scopes": tc.scopes, "effective_scopes": tc.effectiveScopes}
			path := "/api/2.0/token/list"
			var response any = map[string]any{"token_infos": []any{info}}
			if obo {
				path = "/api/2.0/token-management/tokens/abc"
				response = map[string]any{"token_info": info}
			}
			client, server, err := qa.HttpFixtureClient(t, []qa.HTTPFixture{{Method: "GET", Resource: path, Response: response}})
			if !assert.NoError(t, err) {
				return
			}
			defer server.Close()
			r := resource.ToResource()
			d := schema.TestResourceDataRaw(t, r.Schema, tc.config)
			d.SetId("abc")
			if tc.legacyState {
				assert.NotContains(t, d.State().Attributes, "scopes.#")
			}
			if tc.previousEffectiveScopes != nil {
				if !assert.NoError(t, d.Set("effective_scopes", tc.previousEffectiveScopes)) {
					return
				}
			}
			diags := r.ReadContext(context.Background(), d, client)
			if !assert.Empty(t, diags) {
				return
			}
			assert.Equal(t, tc.wantState, d.State().Attributes)
			config := tc.config
			if tc.nextConfig != nil {
				config = tc.nextConfig
			}
			diff, err := r.Diff(context.Background(), d.State(), terraform.NewResourceConfigRaw(config), client)
			if !assert.NoError(t, err) {
				return
			}
			var attributes map[string]*terraform.ResourceAttrDiff
			if diff != nil {
				attributes = diff.Attributes
			}
			assert.Equal(t, tc.wantDiff, attributes)
		})
	}
}

func TestTokenResourcesRejectEmptyScopes(t *testing.T) {
	cases := []struct {
		name     string
		resource common.Resource
		hcl      string
	}{
		{name: "on-behalf-of token", resource: ResourceOboToken(), hcl: `application_id = "app"
			scopes = []`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// The diagnostic tells users why the empty set is not allowed.
			d, err := (qa.ResourceFixture{
				Resource: tc.resource,
				Create:   true,
				HCL:      tc.hcl,
			}).Apply(t)
			assert.EqualError(t, err, "scopes must contain at least one scope; omit scopes to let the workspace determine the token scopes")
			assert.Nil(t, d, "empty scopes must fail during planning")
		})
	}
}

func TestTokenResourcesRejectEmptyScopesAtCreate(t *testing.T) {
	cases := []struct {
		name     string
		resource common.Resource
	}{
		{name: "on-behalf-of token", resource: ResourceOboToken()},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d, err := schema.InternalMap(tc.resource.Schema).Data(&terraform.InstanceState{
				RawConfig: cty.ObjectVal(map[string]cty.Value{"scopes": cty.SetValEmpty(cty.String)}),
			}, nil)
			if !assert.NoError(t, err) {
				return
			}
			// The error text is a user-facing diagnostic.
			assert.EqualError(t, tc.resource.Create(context.Background(), d, nil), "scopes must contain at least one scope; omit scopes to let the workspace determine the token scopes")
			assert.Empty(t, d.Id())
		})
	}
}
