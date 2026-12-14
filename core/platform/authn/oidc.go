package authn

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/coreos/go-oidc/v3/oidc"
)

// OIDCConfig configures JWT validation against a Keycloak realm.
type OIDCConfig struct {
	IssuerURL string
	Audience  string
}

// OIDCAuthenticator validates signature, issuer, audience and expiry through
// the provider's discovery document and rotating JWKS.
type OIDCAuthenticator struct {
	verifier *oidc.IDTokenVerifier
}

// NewOIDCAuthenticator discovers the issuer and creates a caching JWT verifier.
// Startup fails if the issuer is unavailable or configuration is incomplete;
// an OIDC-enabled server must never silently fall back to anonymous access.
func NewOIDCAuthenticator(ctx context.Context, config OIDCConfig) (*OIDCAuthenticator, error) {
	issuer := strings.TrimSpace(config.IssuerURL)
	audience := strings.TrimSpace(config.Audience)
	if issuer == "" {
		return nil, fmt.Errorf("oidc issuer is required")
	}
	if audience == "" {
		return nil, fmt.Errorf("oidc audience is required")
	}
	parsed, err := url.Parse(issuer)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return nil, fmt.Errorf("oidc issuer must be an absolute URL")
	}

	provider, err := oidc.NewProvider(ctx, issuer)
	if err != nil {
		return nil, fmt.Errorf("discover oidc issuer %q: %w", issuer, err)
	}
	return &OIDCAuthenticator{
		verifier: provider.Verifier(&oidc.Config{ClientID: audience}),
	}, nil
}

type stringList []string

func (list *stringList) UnmarshalJSON(data []byte) error {
	var values []string
	if err := json.Unmarshal(data, &values); err == nil {
		*list = values
		return nil
	}
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return fmt.Errorf("claim must be a string or string array")
	}
	if strings.TrimSpace(value) == "" {
		*list = nil
	} else {
		*list = []string{value}
	}
	return nil
}

type oidcClaims struct {
	Subject           string     `json:"sub"`
	PreferredUsername string     `json:"preferred_username"`
	Email             string     `json:"email"`
	TenantID          string     `json:"tenant_id"`
	OrgID             string     `json:"org_id"`
	Groups            stringList `json:"groups"`
	Permissions       stringList `json:"permissions"`
	ActionScopes      stringList `json:"action_scopes"`
	ObjectScopes      stringList `json:"object_scopes"`
	RealmAccess       struct {
		Roles stringList `json:"roles"`
	} `json:"realm_access"`
}

// Verify validates a bearer token and maps trusted claims into a Principal.
func (authenticator *OIDCAuthenticator) Verify(ctx context.Context, bearer string) (Principal, error) {
	if authenticator == nil || authenticator.verifier == nil {
		return Principal{}, fmt.Errorf("oidc verifier is not configured")
	}
	token, err := authenticator.verifier.Verify(ctx, strings.TrimSpace(bearer))
	if err != nil {
		return Principal{}, fmt.Errorf("verify oidc token: %w", err)
	}
	var claims oidcClaims
	if err := token.Claims(&claims); err != nil {
		return Principal{}, fmt.Errorf("decode oidc claims: %w", err)
	}
	return principalFromClaims(claims)
}

func principalFromClaims(claims oidcClaims) (Principal, error) {
	principal := Principal{
		Subject:      strings.TrimSpace(claims.Subject),
		Username:     strings.TrimSpace(claims.PreferredUsername),
		Email:        strings.TrimSpace(claims.Email),
		TenantID:     strings.TrimSpace(claims.TenantID),
		OrgID:        strings.TrimSpace(claims.OrgID),
		Groups:       normalizedStrings(claims.Groups),
		Roles:        normalizedStrings(claims.RealmAccess.Roles),
		Permissions:  normalizedStrings(claims.Permissions),
		ActionScopes: normalizedStrings(claims.ActionScopes),
		ObjectScopes: normalizedStrings(claims.ObjectScopes),
	}
	if principal.Subject == "" {
		return Principal{}, fmt.Errorf("required sub claim is missing")
	}
	if principal.TenantID == "" {
		return Principal{}, fmt.Errorf("required tenant_id claim is missing")
	}
	if strings.HasPrefix(principal.TenantID, "local-demo:") {
		return Principal{}, fmt.Errorf("reserved tenant_id claim prefix")
	}
	if principal.OrgID == "" {
		return Principal{}, fmt.Errorf("required org_id claim is missing")
	}
	return principal, nil
}

func normalizedStrings(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	result := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, exists := seen[value]; exists {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}
