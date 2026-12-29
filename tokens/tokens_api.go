// Package tokens holds the client of the Token API that the token and OBO
// token products and the workspace resource share.
package tokens

import (
	"context"
	"fmt"
	"time"

	"github.com/databricks/databricks-sdk-go/apierr"
	"github.com/databricks/terraform-provider-databricks/common"
)

// TokenRequest asks for a token
type TokenRequest struct {
	LifetimeSeconds    int32    `json:"lifetime_seconds,omitempty"`
	Comment            string   `json:"comment,omitempty"`
	Scopes             []string `json:"scopes,omitempty"`
	DisableAutoscoping bool     `json:"disable_autoscoping,omitempty"`
}

// TokenResponse is a struct that contains information about token that is created from the create tokens api
type TokenResponse struct {
	TokenValue string     `json:"token_value,omitempty"`
	TokenInfo  *TokenInfo `json:"token_info,omitempty"`
}

// TokenInfo is a struct that contains metadata about a given token.
// Read responses omit disable_autoscoping, so StructToData must not map it.
type TokenInfo struct {
	TokenID      string   `json:"token_id,omitempty"`
	CreationTime int64    `json:"creation_time,omitempty"`
	ExpiryTime   int64    `json:"expiry_time,omitempty"`
	Comment      string   `json:"comment,omitempty"`
	Scopes       []string `json:"scopes,omitempty"`
	// StructToData rejects omitempty on computed-only fields.
	EffectiveScopes []string `json:"effective_scopes"`
}

// TokenList ...
type TokenList struct {
	TokenInfos []TokenInfo `json:"token_infos,omitempty"`
}

// NewTokensAPI creates TokensAPI instance from provider meta
func NewTokensAPI(ctx context.Context, m any) TokensAPI {
	return TokensAPI{m.(*common.DatabricksClient), ctx}
}

// TokensAPI exposes the Secrets API
type TokensAPI struct {
	client  *common.DatabricksClient
	context context.Context
}

// Create creates a api token given a expiration duration and a comment
func (a TokensAPI) Create(tokenLifetime time.Duration, comment string) (r TokenResponse, err error) {
	request := TokenRequest{}
	seconds := int32(tokenLifetime.Seconds())
	if seconds > 0 {
		request.LifetimeSeconds = seconds
	}
	if comment != "" {
		request.Comment = comment
	}

	return a.create(request)
}

// CreateWithRequest creates a token with the supplied request fields.
func (a TokensAPI) CreateWithRequest(request TokenRequest) (TokenResponse, error) {
	return a.create(request)
}

func (a TokensAPI) create(request TokenRequest) (r TokenResponse, err error) {
	err = a.client.Post(a.context, "/token/create", request, &r, a.client.AddWorkspaceIdHeader)
	return
}

// List will list all the token metadata and not the content of the tokens in the workspace
func (a TokensAPI) List() ([]TokenInfo, error) {
	var tokenListResult TokenList
	err := a.client.Get(a.context, "/token/list", nil, &tokenListResult, a.client.AddWorkspaceIdHeader)
	return tokenListResult.TokenInfos, err
}

// Read will return the token metadata and not the content of the token
func (a TokensAPI) Read(tokenID string) (TokenInfo, error) {
	var tokenInfo TokenInfo
	tokenList, err := a.List()
	if err != nil {
		return tokenInfo, err
	}
	for _, tokenInfoRecord := range tokenList {
		if tokenInfoRecord.TokenID == tokenID {
			return tokenInfoRecord, nil
		}
	}
	return tokenInfo, &apierr.APIError{
		ErrorCode:  "NOT_FOUND",
		StatusCode: 404,
		Message:    fmt.Sprintf("Unable to locate token: %s", tokenID),
	}
}

// Delete will delete the token given a token id
func (a TokensAPI) Delete(tokenID string) error {
	err := a.client.Post(a.context, "/token/delete", map[string]string{
		"token_id": tokenID,
	}, nil, a.client.AddWorkspaceIdHeader)
	return common.IgnoreNotFoundError(err) // ignore not found error on delete, as it is idempotent
}
