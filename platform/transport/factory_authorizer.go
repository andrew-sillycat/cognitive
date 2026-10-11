package transport

import (
	"context"
	"fmt"
	"strings"

	fderuntime "dintal.io/harvest/fde/runtime"
	"dintal.io/harvest/platform/authn"
)

// FactoryPrincipalActionAuthorizer adapts verified Keycloak claims to the
// runtime Action execution seam. Route permissions answer "may enter this
// endpoint"; this adapter answers "may execute this Action on this object in
// this tenant". Claims are optional in local trusted-header mode, but once an
// OIDC Principal is present the adapter fails closed.
type FactoryPrincipalActionAuthorizer struct{}

func NewFactoryPrincipalActionAuthorizer() FactoryPrincipalActionAuthorizer {
	return FactoryPrincipalActionAuthorizer{}
}

func (FactoryPrincipalActionAuthorizer) Authorize(ctx context.Context, _ string, record fderuntime.FactoryRuntimeRunRecord, proposal fderuntime.FactoryRuntimeActionProposal) error {
	principal, verified := authn.PrincipalFromContext(ctx)
	if !verified {
		// Local development uses trusted headers and is intentionally wired
		// without a verified Principal. The route-level permission boundary
		// remains active in authenticated deployments.
		return nil
	}
	if principal.HasRole("ROLE_ADMIN") || principal.HasRole("ROLE_COGNITIVE_ADMIN") {
		return nil
	}
	if strings.TrimSpace(record.TenantID) == "" || strings.TrimSpace(record.OrgID) == "" {
		return fmt.Errorf("runtime run has no verified tenant/org binding")
	}
	if principal.TenantID != record.TenantID || principal.OrgID != record.OrgID {
		return fmt.Errorf("principal tenant/org is outside runtime scope")
	}
	if !scopeMatches(principal.ActionScopes, proposal.ActionID) {
		return fmt.Errorf("action %s is outside principal action scope", proposal.ActionID)
	}
	if target := strings.TrimSpace(proposal.TargetObjectRef); target != "" && !scopeMatches(principal.ObjectScopes, target) {
		return fmt.Errorf("object %s is outside principal object scope", target)
	}
	return nil
}

func scopeMatches(scopes []string, value string) bool {
	value = strings.TrimSpace(value)
	if value == "" {
		return true
	}
	for _, raw := range scopes {
		scope := strings.TrimSpace(raw)
		if scope == "" || scope == "*" || scope == value {
			return true
		}
		if scope == value+":*" {
			return true
		}
		if strings.HasSuffix(scope, ":*") && strings.HasPrefix(value, strings.TrimSuffix(scope, "*")) {
			return true
		}
		// An object scope may be declared for a type/namespace and match a
		// concrete reference such as Contract:C-001.
		if strings.HasPrefix(value, scope+":") {
			return true
		}
	}
	return false
}
