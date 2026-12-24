// Package authn verifies external identities and exposes only verified claims
// to Cognitive's HTTP application layer.
package authn

import (
	"context"
	"strings"
)

// Principal is the authenticated caller derived from a verified OIDC token.
// TenantID, OrgID and Subject are security boundaries and must never be filled
// from request query parameters, JSON bodies or browser-controlled headers.
type Principal struct {
	Subject     string   `json:"subject"`
	Username    string   `json:"username,omitempty"`
	Email       string   `json:"email,omitempty"`
	TenantID    string   `json:"tenant_id"`
	OrgID       string   `json:"org_id"`
	Groups      []string `json:"groups,omitempty"`
	Roles       []string `json:"roles,omitempty"`
	Permissions []string `json:"permissions,omitempty"`
	// ActionScopes and ObjectScopes are optional Keycloak claims used by the
	// Factory per-action authorizer. They are deliberately separate from route
	// permissions: a user may enter the runtime route but still be denied a
	// particular Action or object instance.
	ActionScopes []string `json:"action_scopes,omitempty"`
	ObjectScopes []string `json:"object_scopes,omitempty"`
}

// AllowsAction applies optional resource restrictions in addition to route
// permissions, tenant, branch and reviewer checks. Empty claims are unrestricted.
func (p Principal) AllowsAction(action, kind, id string) bool {
	matches := func(scopes []string, ref string) bool {
		if len(scopes) == 0 {
			return true
		}
		for _, scope := range scopes {
			scope = strings.TrimSpace(scope)
			if scope == "*" || scope == ref || strings.HasSuffix(scope, ":*") && strings.HasPrefix(ref, strings.TrimSuffix(scope, "*")) {
				return true
			}
		}
		return false
	}
	return action != "" && kind != "" && id != "" && matches(p.ActionScopes, action) && matches(p.ObjectScopes, kind+":"+id)
}

// HasRole reports whether the verified principal has a Keycloak realm role.
func (p Principal) HasRole(role string) bool {
	for _, candidate := range p.Roles {
		if candidate == role {
			return true
		}
	}
	return false
}

type principalContextKey struct{}

// WithPrincipal attaches a verified principal to a request context.
func WithPrincipal(ctx context.Context, principal Principal) context.Context {
	return context.WithValue(ctx, principalContextKey{}, principal)
}

// PrincipalFromContext returns the verified caller, if authentication ran.
func PrincipalFromContext(ctx context.Context) (Principal, bool) {
	principal, ok := ctx.Value(principalContextKey{}).(Principal)
	return principal, ok
}
