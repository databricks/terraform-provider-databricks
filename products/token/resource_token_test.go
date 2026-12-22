package token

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

func TestResourceTokenRead(t *testing.T) {
	creationTime := time.Now().UnixMilli()
	expiryTime := time.Now().UnixMilli() + 10000
	d, err := qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   "GET",
				Resource: "/api/2.0/token/list",
				Response: tokens.TokenList{
					TokenInfos: []tokens.TokenInfo{
						{
							Comment:      "Hello, world!",
							CreationTime: creationTime,
							ExpiryTime:   expiryTime,
							TokenID:      "abc",
						},
					},
				},
			},
		},
		Resource: ResourceToken(),
		Read:     true,
		New:      true,
		ID:       "abc",
	}.Apply(t)
	assert.NoError(t, err)
	assert.Equal(t, "abc", d.Id(), "Id should not be empty")
	assert.Equal(t, "Hello, world!", d.Get("comment"))
	assert.Equal(t, creationTime, int64(d.Get("creation_time").(int)))
	assert.Equal(t, expiryTime, int64(d.Get("expiry_time").(int)))
	assert.Equal(t, "", d.Get("token_value"))
}

func TestResourceTokenRead_NoExpire(t *testing.T) {
	creationTime := time.Now().UnixMilli()
	d, err := qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   "GET",
				Resource: "/api/2.0/token/list",
				Response: tokens.TokenList{
					TokenInfos: []tokens.TokenInfo{
						{
							Comment:      "Hello, world!",
							CreationTime: creationTime,
							ExpiryTime:   -1,
							TokenID:      "abc",
						},
					},
				},
			},
		},
		Resource: ResourceToken(),
		Read:     true,
		New:      true,
		ID:       "abc",
	}.Apply(t)
	assert.NoError(t, err)
	assert.Equal(t, "abc", d.Id(), "Id should not be empty")
	assert.Equal(t, "Hello, world!", d.Get("comment"))
	assert.Equal(t, creationTime, int64(d.Get("creation_time").(int)))
	assert.Equal(t, int64(-1), int64(d.Get("expiry_time").(int)))
	assert.Equal(t, "", d.Get("token_value"))
}

func TestResourceTokenRead_NotFound(t *testing.T) {
	qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   "GET",
				Resource: "/api/2.0/token/list",
				Response: tokens.TokenList{
					TokenInfos: []tokens.TokenInfo{
						{
							Comment:      "Hello, world!",
							CreationTime: 10,
							ExpiryTime:   20,
							TokenID:      "bcd",
						},
					},
				},
			},
		},
		Resource: ResourceToken(),
		Read:     true,
		Removed:  true,
		New:      true,
		ID:       "abc",
	}.ApplyNoError(t)
}

func TestResourceTokenRead_Expired(t *testing.T) {
	qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   "GET",
				Resource: "/api/2.0/token/list",
				Response: tokens.TokenList{
					TokenInfos: []tokens.TokenInfo{
						{
							Comment:      "Hello, world!",
							CreationTime: 10,
							ExpiryTime:   20,
							TokenID:      "abc",
						},
					},
				},
			},
		},
		Resource: ResourceToken(),
		Read:     true,
		Removed:  true,
		New:      true,
		ID:       "abc",
	}.ApplyNoError(t)
}

func TestResourceTokenRead_Error(t *testing.T) {
	d, err := qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   "GET",
				Resource: "/api/2.0/token/list",
				Response: apierr.APIError{
					ErrorCode: "INVALID_REQUEST",
					Message:   "Internal error happened",
				},
				Status: 400,
			},
		},
		Resource: ResourceToken(),
		Read:     true,
		ID:       "abc",
	}.Apply(t)
	qa.AssertErrorStartsWith(t, err, "Internal error happened")
	assert.Equal(t, "abc", d.Id(), "Id should not be empty for error reads")
}

func TestResourceTokenCreate(t *testing.T) {
	creationTime := time.Now().UnixMilli()
	expiryTime := time.Now().UnixMilli() + 10000
	d, err := qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   "POST",
				Resource: "/api/2.0/token/create",
				ExpectedRequest: tokens.TokenRequest{
					LifetimeSeconds: 300,
					Comment:         "Hello world!",
				},
				Response: tokens.TokenResponse{
					TokenValue: "dapi...",
					TokenInfo: &tokens.TokenInfo{
						TokenID: "abc",
						// other fields may be irrelevant...
					},
				},
			},
			{
				Method:   "GET",
				Resource: "/api/2.0/token/list",
				Response: tokens.TokenList{
					TokenInfos: []tokens.TokenInfo{
						{
							Comment:      "Hello, world!",
							CreationTime: creationTime,
							ExpiryTime:   expiryTime,
							TokenID:      "abc",
						},
					},
				},
			},
		},
		Resource: ResourceToken(),
		State: map[string]any{
			"comment":          "Hello world!",
			"lifetime_seconds": 300,
		},
		Create: true,
	}.Apply(t)
	assert.NoError(t, err)
	assert.Equal(t, "abc", d.Id())
	assert.Equal(t, "dapi...", d.Get("token_value"))
}

func TestResourceTokenCreate_Error(t *testing.T) {
	d, err := qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   "POST",
				Resource: "/api/2.0/token/create",
				Response: apierr.APIError{
					ErrorCode: "INVALID_REQUEST",
					Message:   "Internal error happened",
				},
				Status: 400,
			},
		},
		Resource: ResourceToken(),
		State: map[string]any{
			"comment":          "Hello world!",
			"lifetime_seconds": 300,
		},
		Create: true,
	}.Apply(t)
	qa.AssertErrorStartsWith(t, err, "Internal error happened")
	assert.Equal(t, "", d.Id(), "Id should be empty for error creates")
}

func TestResourceTokenCreate_NoExpiration(t *testing.T) {
	creationTime := time.Now().UnixMilli()
	expiryTime := time.Now().UnixMilli() + 10000
	d, err := qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:          "POST",
				Resource:        "/api/2.0/token/create",
				ExpectedRequest: tokens.TokenRequest{},
				Response: tokens.TokenResponse{
					TokenValue: "dapi...",
					TokenInfo: &tokens.TokenInfo{
						TokenID:    "abc",
						Comment:    "",
						ExpiryTime: -1,
					},
				},
			},
			{
				Method:   "GET",
				Resource: "/api/2.0/token/list",
				Response: tokens.TokenList{
					TokenInfos: []tokens.TokenInfo{
						{
							Comment:      "",
							CreationTime: creationTime,
							ExpiryTime:   expiryTime,
							TokenID:      "abc",
						},
					},
				},
			},
		},
		Resource: ResourceToken(),
		State:    map[string]any{},
		Create:   true,
	}.Apply(t)
	assert.NoError(t, err)
	assert.Equal(t, "abc", d.Id())
	assert.Equal(t, expiryTime, int64(d.Get("expiry_time").(int)))
	assert.Equal(t, "dapi...", d.Get("token_value"))
}

func TestResourceTokenDelete(t *testing.T) {
	d, err := qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{ // read log output for better stub url...
				Method:   "POST",
				Resource: "/api/2.0/token/delete",
				ExpectedRequest: map[string]string{
					"token_id": "abc",
				},
			},
		},
		Resource: ResourceToken(),
		Delete:   true,
		ID:       "abc",
	}.Apply(t)
	assert.NoError(t, err)
	assert.Equal(t, "abc", d.Id())
}

func TestResourceTokenDelete_NotFoundNoError(t *testing.T) {
	_, err := qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   "POST",
				Resource: "/api/2.0/token/delete",
				Response: apierr.APIError{
					ErrorCode:  "NOT_FOUND",
					StatusCode: 404,
					Message:    "RESOURCE_DOES_NOT_EXIST secret not found",
				}, // per documentation this is the error response
				Status: 404,
			},
		},
		Resource: ResourceToken(),
		Delete:   true,
		ID:       "abc",
	}.Apply(t)
	assert.NoError(t, err)
}

func TestResourceTokenDelete_Error(t *testing.T) {
	d, err := qa.ResourceFixture{
		Fixtures: []qa.HTTPFixture{
			{
				Method:   "POST",
				Resource: "/api/2.0/token/delete",
				Response: apierr.APIError{
					ErrorCode: "NOT_FOUND",
					Message:   "Token does not exist",
				},
				Status: 400,
			},
		},
		Resource: ResourceToken(),
		Delete:   true,
		ID:       "abc",
	}.Apply(t)
	qa.AssertErrorStartsWith(t, err, "Internal error happened")
	assert.Equal(t, "abc", d.Id())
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

func TestResourceTokenCreateScopes(t *testing.T) {
	runScopedTokenCreateCases(t, ResourceToken(), false, []scopedTokenCreateCase{
		{
			name:      "unconfigured scopes",
			config:    map[string]any{},
			request:   map[string]any{},
			wantState: map[string]string{"effective_scopes.#": "0", "creation_time": "0", "expiry_time": "-1", "id": "abc", "provider_config.#": "1", "provider_config.0.workspace_id": "12345", "token_id": "abc", "scopes.#": "0", "token_value": "fixture-token"},
		},
		{
			name:      "unconfigured scopes with explicit empty response",
			config:    map[string]any{},
			request:   map[string]any{},
			response:  `{"token_value":"fixture-token","token_info":{"token_id":"abc","scopes":[]}}`,
			wantState: map[string]string{"effective_scopes.#": "0", "creation_time": "0", "expiry_time": "-1", "id": "abc", "provider_config.#": "1", "provider_config.0.workspace_id": "12345", "token_id": "abc", "scopes.#": "0", "token_value": "fixture-token"},
		},
		{
			name:       "read returns scopes after unconfigured create",
			config:     map[string]any{},
			request:    map[string]any{},
			readScopes: []string{"a"},
			wantState:  map[string]string{"effective_scopes.#": "0", "creation_time": "0", "expiry_time": "-1", "id": "abc", "provider_config.#": "1", "provider_config.0.workspace_id": "12345", "token_id": "abc", "scopes.#": "1", "scopes.2352259389": "a", "token_value": "fixture-token"},
			wantDiff:   map[string]*terraform.ResourceAttrDiff{"effective_scopes.#": {Old: "0", NewComputed: true}, "creation_time": {Old: "0", NewComputed: true}, "expiry_time": {Old: "-1", NewComputed: true}, "provider_config.#": {Old: "1", NewComputed: true}, "scopes.#": {Old: "1", New: "0", RequiresNew: true}, "scopes.2352259389": {Old: "a", NewRemoved: true, RequiresNew: true}, "token_id": {Old: "abc", NewComputed: true}, "token_value": {Old: "fixture-token", NewComputed: true, Sensitive: true}},
		},
		{
			name:           "unconfigured scopes returned by workspace",
			config:         map[string]any{},
			request:        map[string]any{},
			responseScopes: []string{"a"},
			wantDeletes:    1,
			wantError:      `workspace stored scopes ["a"] on a token created without scopes; set scopes to the stored values`,
		},
		{
			name:           "configured scopes",
			config:         map[string]any{"scopes": []any{"a", "b"}},
			request:        map[string]any{"scopes": []string{"a", "b"}},
			responseScopes: []string{"a", "b"},
			readScopes:     []string{"a", "b"},
			wantState:      map[string]string{"effective_scopes.#": "0", "creation_time": "0", "expiry_time": "-1", "id": "abc", "provider_config.#": "1", "provider_config.0.workspace_id": "12345", "token_id": "abc", "scopes.#": "2", "scopes.2352259389": "a", "scopes.2803495678": "b", "token_value": "fixture-token"},
		},
		{
			name:           "reordered scopes",
			config:         map[string]any{"scopes": []any{"b", "a"}},
			request:        map[string]any{"scopes": []string{"a", "b"}},
			responseScopes: []string{"b", "a"},
			readScopes:     []string{"a", "b"},
			wantState:      map[string]string{"effective_scopes.#": "0", "creation_time": "0", "expiry_time": "-1", "id": "abc", "provider_config.#": "1", "provider_config.0.workspace_id": "12345", "token_id": "abc", "scopes.#": "2", "scopes.2352259389": "a", "scopes.2803495678": "b", "token_value": "fixture-token"},
		},
		{
			name:           "different scopes",
			config:         map[string]any{"scopes": []any{"a", "b"}},
			request:        map[string]any{"scopes": []string{"a", "b"}},
			responseScopes: []string{"c"},
			wantDeletes:    1,
			wantError:      `workspace did not apply the requested scopes: requested ["a" "b"], stored ["c"]; set scopes to the stored values`,
		},
		{
			name:           "canonical alias",
			config:         map[string]any{"scopes": []any{"sql:query"}},
			request:        map[string]any{"scopes": []string{"sql:query"}},
			responseScopes: []string{"sql:restricted-query"},
			wantDeletes:    1,
			wantError:      `workspace did not apply the requested scopes: requested ["sql:query"], stored ["sql:restricted-query"]; set scopes to the stored values`,
		},
		{
			name:        "workspace omits scopes",
			config:      map[string]any{"scopes": []any{"sql"}},
			request:     map[string]any{"scopes": []string{"sql"}},
			wantDeletes: 1,
			wantError:   `workspace did not apply the requested scopes: requested ["sql"], stored []; the workspace may not support scoped tokens`,
		},
		{
			name:        "workspace returns empty scopes",
			config:      map[string]any{"scopes": []any{"sql"}},
			request:     map[string]any{"scopes": []string{"sql"}},
			response:    `{"token_value":"fixture-token","token_info":{"token_id":"abc","scopes":[]}}`,
			wantDeletes: 1,
			wantError:   `workspace did not apply the requested scopes: requested ["sql"], stored []; the workspace may not support scoped tokens`,
		},
		{
			name:      "missing token info",
			config:    map[string]any{"scopes": []any{"sql"}},
			request:   map[string]any{"scopes": []string{"sql"}},
			response:  `{"token_value":"fixture-token"}`,
			wantError: `workspace did not return the created token ID; the token may need manual revocation`,
		},
		{
			name:      "missing token info without scopes",
			config:    map[string]any{},
			request:   map[string]any{},
			response:  `{"token_value":"fixture-token"}`,
			wantError: `workspace did not return the created token ID; the token may need manual revocation`,
		},
		{
			name:      "missing token id",
			config:    map[string]any{},
			request:   map[string]any{},
			response:  `{"token_value":"fixture-token","token_info":{}}`,
			wantError: `workspace did not return the created token ID; the token may need manual revocation`,
		},
		{
			name:           "delete fails",
			config:         map[string]any{"scopes": []any{"sql"}},
			request:        map[string]any{"scopes": []string{"sql"}},
			responseScopes: []string{"c"},
			deleteStatus:   400,
			wantDeletes:    1,
			wantError:      `workspace did not apply the requested scopes: requested ["sql"], stored ["c"]; set scopes to the stored values; delete token "abc": delete denied`,
		},
	})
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

func TestResourceTokenRefreshScopes(t *testing.T) {
	runScopedTokenReadCases(t, ResourceToken(), false, []scopedTokenReadCase{
		{name: "unchanged", config: map[string]any{"scopes": []any{"a", "b"}}, scopes: []string{"a", "b"}, wantState: map[string]string{"effective_scopes.#": "0", "creation_time": "0", "expiry_time": "-1", "id": "abc", "provider_config.#": "1", "provider_config.0.workspace_id": "12345", "token_id": "abc", "scopes.#": "2", "scopes.2352259389": "a", "scopes.2803495678": "b"}},
		{name: "changed", config: map[string]any{"scopes": []any{"a", "b"}}, scopes: []string{"a", "c"}, wantState: map[string]string{"effective_scopes.#": "0", "creation_time": "0", "expiry_time": "-1", "id": "abc", "provider_config.#": "1", "provider_config.0.workspace_id": "12345", "token_id": "abc", "scopes.#": "2", "scopes.2352259389": "a", "scopes.3187852223": "c"}, wantDiff: map[string]*terraform.ResourceAttrDiff{"effective_scopes.#": {Old: "0", NewComputed: true}, "creation_time": {Old: "0", NewComputed: true}, "expiry_time": {Old: "-1", NewComputed: true}, "provider_config.#": {Old: "1", NewComputed: true}, "scopes.#": {Old: "2", New: "2"}, "scopes.2352259389": {Old: "a", New: "a"}, "scopes.2803495678": {New: "b", RequiresNew: true}, "scopes.3187852223": {Old: "c", NewRemoved: true, RequiresNew: true}, "token_id": {Old: "abc", NewComputed: true}, "token_value": {NewComputed: true, Sensitive: true}}},
		{name: "empty response", config: map[string]any{"scopes": []any{"a", "b"}}, wantState: map[string]string{"effective_scopes.#": "0", "creation_time": "0", "expiry_time": "-1", "id": "abc", "provider_config.#": "1", "provider_config.0.workspace_id": "12345", "token_id": "abc", "scopes.#": "0"}, wantDiff: map[string]*terraform.ResourceAttrDiff{"effective_scopes.#": {Old: "0", NewComputed: true}, "creation_time": {Old: "0", NewComputed: true}, "expiry_time": {Old: "-1", NewComputed: true}, "provider_config.#": {Old: "1", NewComputed: true}, "scopes.#": {Old: "0", New: "2", RequiresNew: true}, "scopes.2352259389": {New: "a", RequiresNew: true}, "scopes.2803495678": {New: "b", RequiresNew: true}, "token_id": {Old: "abc", NewComputed: true}, "token_value": {NewComputed: true, Sensitive: true}}},
		{name: "unconfigured empty response", legacyState: true, config: map[string]any{}, wantState: map[string]string{"effective_scopes.#": "0", "scopes.#": "0", "creation_time": "0", "expiry_time": "-1", "id": "abc", "provider_config.#": "1", "provider_config.0.workspace_id": "12345", "token_id": "abc"}},
		{name: "effective scopes differ", config: map[string]any{"scopes": []any{"a", "b"}}, scopes: []string{"a", "b"}, effectiveScopes: []string{"c"}, wantState: map[string]string{"effective_scopes.#": "1", "effective_scopes.3187852223": "c", "creation_time": "0", "expiry_time": "-1", "id": "abc", "provider_config.#": "1", "provider_config.0.workspace_id": "12345", "token_id": "abc", "scopes.#": "2", "scopes.2352259389": "a", "scopes.2803495678": "b"}},
		{name: "unconfigured with effective scopes", config: map[string]any{}, effectiveScopes: []string{"c"}, wantState: map[string]string{"effective_scopes.#": "1", "effective_scopes.3187852223": "c", "scopes.#": "0", "creation_time": "0", "expiry_time": "-1", "id": "abc", "provider_config.#": "1", "provider_config.0.workspace_id": "12345", "token_id": "abc"}},
		{name: "effective scopes removed", config: map[string]any{}, previousEffectiveScopes: []string{"c"}, wantState: map[string]string{"effective_scopes.#": "0", "scopes.#": "0", "creation_time": "0", "expiry_time": "-1", "id": "abc", "provider_config.#": "1", "provider_config.0.workspace_id": "12345", "token_id": "abc"}},
		{name: "unconfigured", legacyState: true, config: map[string]any{}, scopes: []string{"a", "b"}, wantState: map[string]string{"effective_scopes.#": "0", "creation_time": "0", "expiry_time": "-1", "id": "abc", "provider_config.#": "1", "provider_config.0.workspace_id": "12345", "token_id": "abc", "scopes.#": "2", "scopes.2352259389": "a", "scopes.2803495678": "b"}, wantDiff: map[string]*terraform.ResourceAttrDiff{"creation_time": {Old: "0", NewComputed: true}, "expiry_time": {Old: "-1", NewComputed: true}, "effective_scopes.#": {Old: "0", NewComputed: true}, "provider_config.#": {Old: "1", NewComputed: true}, "scopes.#": {Old: "2", New: "0", RequiresNew: true}, "scopes.2352259389": {Old: "a", NewRemoved: true, RequiresNew: true}, "scopes.2803495678": {Old: "b", NewRemoved: true, RequiresNew: true}, "token_id": {Old: "abc", NewComputed: true}, "token_value": {NewComputed: true, Sensitive: true}}},
	})
}

func TestTokenResourcesRejectEmptyScopes(t *testing.T) {
	cases := []struct {
		name     string
		resource common.Resource
		hcl      string
	}{
		{name: "personal token", resource: ResourceToken(), hcl: `scopes = []`},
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

func TestValidateTokenScopes(t *testing.T) {
	cases := []struct {
		name      string
		config    cty.Value
		wantError string
	}{
		{name: "nil config", config: cty.NilVal},
		{name: "null config", config: cty.NullVal(cty.DynamicPseudoType)},
		{name: "unknown config", config: cty.UnknownVal(cty.Object(map[string]cty.Type{"scopes": cty.Set(cty.String)}))},
		{name: "non-object config", config: cty.StringVal("invalid")},
		{name: "missing scopes", config: cty.EmptyObjectVal},
		{name: "null scopes", config: cty.ObjectVal(map[string]cty.Value{"scopes": cty.NullVal(cty.Set(cty.String))})},
		{name: "unknown scopes", config: cty.ObjectVal(map[string]cty.Value{"scopes": cty.UnknownVal(cty.Set(cty.String))})},
		{name: "unknown scope element", config: cty.ObjectVal(map[string]cty.Value{"scopes": cty.TupleVal([]cty.Value{cty.UnknownVal(cty.String)})})},
		{name: "invalid scopes type", config: cty.ObjectVal(map[string]cty.Value{"scopes": cty.StringVal("invalid")})},
		{name: "empty set", config: cty.ObjectVal(map[string]cty.Value{"scopes": cty.SetValEmpty(cty.String)}), wantError: "scopes must contain at least one scope; omit scopes to let the workspace determine the token scopes"},
		{name: "empty list", config: cty.ObjectVal(map[string]cty.Value{"scopes": cty.ListValEmpty(cty.String)}), wantError: "scopes must contain at least one scope; omit scopes to let the workspace determine the token scopes"},
		{name: "empty tuple", config: cty.ObjectVal(map[string]cty.Value{"scopes": cty.EmptyTupleVal}), wantError: "scopes must contain at least one scope; omit scopes to let the workspace determine the token scopes"},
		{name: "marked config", config: cty.ObjectVal(map[string]cty.Value{"scopes": cty.SetValEmpty(cty.String)}).Mark("sensitive"), wantError: "scopes must contain at least one scope; omit scopes to let the workspace determine the token scopes"},
		{name: "marked scopes", config: cty.ObjectVal(map[string]cty.Value{"scopes": cty.SetValEmpty(cty.String).Mark("sensitive")}), wantError: "scopes must contain at least one scope; omit scopes to let the workspace determine the token scopes"},
		{name: "configured scopes", config: cty.ObjectVal(map[string]cty.Value{"scopes": cty.SetVal([]cty.Value{cty.StringVal("sql")})})},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateScopes(tc.config)
			if tc.wantError == "" {
				assert.NoError(t, err)
				return
			}
			// The error text is a user-facing diagnostic.
			assert.EqualError(t, err, tc.wantError)
		})
	}
}

func TestTokenResourcesRejectEmptyScopesAtCreate(t *testing.T) {
	cases := []struct {
		name     string
		resource common.Resource
	}{
		{name: "personal token", resource: ResourceToken()},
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

func TestResourceTokenCreateDisableAutoscoping(t *testing.T) {
	runScopedTokenCreateCases(t, ResourceToken(), false, []scopedTokenCreateCase{
		{name: "unset", config: map[string]any{}, request: map[string]any{}, wantState: map[string]string{"effective_scopes.#": "0", "creation_time": "0", "expiry_time": "-1", "id": "abc", "provider_config.#": "1", "provider_config.0.workspace_id": "12345", "token_id": "abc", "scopes.#": "0", "token_value": "fixture-token"}},
		{name: "false", config: map[string]any{"disable_autoscoping": false}, request: map[string]any{}, wantState: map[string]string{"disable_autoscoping": "false", "effective_scopes.#": "0", "creation_time": "0", "expiry_time": "-1", "id": "abc", "provider_config.#": "1", "provider_config.0.workspace_id": "12345", "token_id": "abc", "scopes.#": "0", "token_value": "fixture-token"}},
		{name: "true", config: map[string]any{"disable_autoscoping": true}, request: map[string]any{"disable_autoscoping": true}, wantState: map[string]string{"disable_autoscoping": "true", "effective_scopes.#": "0", "creation_time": "0", "expiry_time": "-1", "id": "abc", "provider_config.#": "1", "provider_config.0.workspace_id": "12345", "token_id": "abc", "scopes.#": "0", "token_value": "fixture-token"}},
		{name: "scopes and true", config: map[string]any{"scopes": []any{"sql"}, "disable_autoscoping": true}, request: map[string]any{"scopes": []string{"sql"}, "disable_autoscoping": true}, responseScopes: []string{"sql"}, readScopes: []string{"sql"}, wantState: map[string]string{"disable_autoscoping": "true", "effective_scopes.#": "0", "creation_time": "0", "expiry_time": "-1", "id": "abc", "provider_config.#": "1", "provider_config.0.workspace_id": "12345", "token_id": "abc", "scopes.#": "1", "scopes.1975394182": "sql", "token_value": "fixture-token"}},
		{name: "scopes and false", config: map[string]any{"scopes": []any{"sql"}, "disable_autoscoping": false}, request: map[string]any{"scopes": []string{"sql"}}, responseScopes: []string{"sql"}, readScopes: []string{"sql"}, wantState: map[string]string{"disable_autoscoping": "false", "effective_scopes.#": "0", "creation_time": "0", "expiry_time": "-1", "id": "abc", "provider_config.#": "1", "provider_config.0.workspace_id": "12345", "token_id": "abc", "scopes.#": "1", "scopes.1975394182": "sql", "token_value": "fixture-token"}},
	})
}

func TestResourceTokenRefreshDisableAutoscoping(t *testing.T) {
	runScopedTokenReadCases(t, ResourceToken(), false, []scopedTokenReadCase{
		{name: "true unchanged", config: map[string]any{"disable_autoscoping": true}, wantState: map[string]string{"disable_autoscoping": "true", "effective_scopes.#": "0", "creation_time": "0", "expiry_time": "-1", "id": "abc", "provider_config.#": "1", "provider_config.0.workspace_id": "12345", "token_id": "abc", "scopes.#": "0"}},
		{name: "true to false", config: map[string]any{"disable_autoscoping": true}, nextConfig: map[string]any{"disable_autoscoping": false}, wantState: map[string]string{"disable_autoscoping": "true", "effective_scopes.#": "0", "creation_time": "0", "expiry_time": "-1", "id": "abc", "provider_config.#": "1", "provider_config.0.workspace_id": "12345", "token_id": "abc", "scopes.#": "0"}, wantDiff: map[string]*terraform.ResourceAttrDiff{"disable_autoscoping": {Old: "true", New: "false", RequiresNew: true}, "effective_scopes.#": {Old: "0", NewComputed: true}, "creation_time": {Old: "0", NewComputed: true}, "expiry_time": {Old: "-1", NewComputed: true}, "provider_config.#": {Old: "1", NewComputed: true}, "token_id": {Old: "abc", NewComputed: true}, "token_value": {NewComputed: true, Sensitive: true}}},
		{name: "false to true", config: map[string]any{"disable_autoscoping": false}, nextConfig: map[string]any{"disable_autoscoping": true}, wantState: map[string]string{"disable_autoscoping": "false", "effective_scopes.#": "0", "creation_time": "0", "expiry_time": "-1", "id": "abc", "provider_config.#": "1", "provider_config.0.workspace_id": "12345", "token_id": "abc", "scopes.#": "0"}, wantDiff: map[string]*terraform.ResourceAttrDiff{"disable_autoscoping": {Old: "false", New: "true", RequiresNew: true}, "effective_scopes.#": {Old: "0", NewComputed: true}, "creation_time": {Old: "0", NewComputed: true}, "expiry_time": {Old: "-1", NewComputed: true}, "provider_config.#": {Old: "1", NewComputed: true}, "token_id": {Old: "abc", NewComputed: true}, "token_value": {NewComputed: true, Sensitive: true}}},
	})
}
