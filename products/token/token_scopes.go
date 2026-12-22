package token

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/databricks/terraform-provider-databricks/common"
	"github.com/databricks/terraform-provider-databricks/tokens"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// ValidateScopes rejects an explicitly empty set, which the API can treat as unrestricted.
func ValidateScopes(config cty.Value) error {
	config, _ = config.Unmark()
	if config.IsNull() || !config.IsKnown() || !config.Type().IsObjectType() || !config.Type().HasAttribute("scopes") {
		return nil
	}
	scopes, _ := config.GetAttr("scopes").Unmark()
	if scopes.IsNull() || !scopes.IsKnown() {
		return nil
	}
	scopeType := scopes.Type()
	if (scopeType.IsSetType() || scopeType.IsListType() || scopeType.IsTupleType()) && scopes.LengthInt() == 0 {
		return errors.New("scopes must contain at least one scope; omit scopes to let the workspace determine the token scopes")
	}
	return nil
}

// CustomizeDiff rejects empty scopes and prevents an update for computed effective scopes.
func CustomizeDiff(ctx context.Context, d *schema.ResourceDiff, c *common.DatabricksClient) error {
	if err := ValidateScopes(d.GetRawConfig()); err != nil {
		return err
	}
	// Old state lacks this field, which would plan an unsupported update.
	if d.Id() != "" {
		if err := d.Clear("effective_scopes"); err != nil {
			return err
		}
	}
	return common.NamespaceCustomizeDiff(ctx, d, c)
}

// ConfiguredScopes returns the configured scopes in sorted order.
func ConfiguredScopes(d *schema.ResourceData) []string {
	var scopes []string
	for _, scope := range d.Get("scopes").(*schema.Set).List() {
		scopes = append(scopes, scope.(string))
	}
	slices.Sort(scopes)
	return scopes
}

// CheckCreatedScopes deletes the created token when the workspace stored
// other scopes than requested. requested must be sorted and free of duplicates.
func CheckCreatedScopes(requested []string, tokenInfo *tokens.TokenInfo, deleteToken func(string) error) error {
	if tokenInfo == nil || tokenInfo.TokenID == "" {
		return errors.New("workspace did not return the created token ID; the token may need manual revocation")
	}
	stored := slices.Compact(slices.Sorted(slices.Values(tokenInfo.Scopes)))
	if slices.Equal(requested, stored) {
		return nil
	}
	var mismatch error
	switch {
	case len(requested) == 0:
		mismatch = fmt.Errorf("workspace stored scopes %q on a token created without scopes; set scopes to the stored values", stored)
	case len(stored) == 0:
		mismatch = fmt.Errorf("workspace did not apply the requested scopes: requested %q, stored %q; the workspace may not support scoped tokens", requested, stored)
	default:
		mismatch = fmt.Errorf("workspace did not apply the requested scopes: requested %q, stored %q; set scopes to the stored values", requested, stored)
	}
	if err := deleteToken(tokenInfo.TokenID); err != nil {
		return fmt.Errorf("%w; delete token %q: %v", mismatch, tokenInfo.TokenID, err)
	}
	return mismatch
}
