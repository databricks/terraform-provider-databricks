package aws

// IamPolicy is an AWS IAM policy document. The policy data sources render it as JSON.
type IamPolicy struct {
	Version    string                `json:"Version,omitempty"`
	ID         string                `json:"Id,omitempty"`
	Statements []*IamPolicyStatement `json:"Statement"`
}

// IamPolicyStatement is one statement of an IamPolicy. Actions, NotActions, Resources,
// and NotResources hold a string or a list of strings, as IAM accepts both forms.
type IamPolicyStatement struct {
	Sid          string                       `json:"Sid,omitempty"`
	Effect       string                       `json:"Effect,omitempty"`
	Actions      any                          `json:"Action,omitempty"`
	NotActions   any                          `json:"NotAction,omitempty"`
	Resources    any                          `json:"Resource,omitempty"`
	NotResources any                          `json:"NotResource,omitempty"`
	Principal    map[string]string            `json:"Principal,omitempty"`
	Condition    map[string]map[string]string `json:"Condition,omitempty"`
}
