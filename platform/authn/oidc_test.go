package authn

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestPrincipalFromClaims(t *testing.T) {
	var claims oidcClaims
	payload := []byte(`{
		"sub":"user-1",
		"preferred_username":"alice",
		"email":"alice@example.test",
		"tenant_id":"tenant-a",
		"org_id":"org-a",
		"groups":["/研发部","/研发部",""],
		"permissions":"ontology:read",
		"action_scopes":["contract-review:*"],
		"object_scopes":["Contract:C-001"],
		"realm_access":{"roles":["ROLE_USER","ROLE_USER","ROLE_REVIEWER"]}
	}`)
	if err := json.Unmarshal(payload, &claims); err != nil {
		t.Fatalf("decode claims: %v", err)
	}
	principal, err := principalFromClaims(claims)
	if err != nil {
		t.Fatalf("principalFromClaims: %v", err)
	}
	if principal.Subject != "user-1" || principal.TenantID != "tenant-a" || principal.OrgID != "org-a" {
		t.Fatalf("unexpected principal: %+v", principal)
	}
	if !reflect.DeepEqual(principal.Groups, []string{"/研发部"}) {
		t.Fatalf("groups = %#v", principal.Groups)
	}
	if !reflect.DeepEqual(principal.Roles, []string{"ROLE_USER", "ROLE_REVIEWER"}) {
		t.Fatalf("roles = %#v", principal.Roles)
	}
	if !reflect.DeepEqual(principal.Permissions, []string{"ontology:read"}) {
		t.Fatalf("permissions = %#v", principal.Permissions)
	}
	if !reflect.DeepEqual(principal.ActionScopes, []string{"contract-review:*"}) || !reflect.DeepEqual(principal.ObjectScopes, []string{"Contract:C-001"}) {
		t.Fatalf("scopes = actions=%#v objects=%#v", principal.ActionScopes, principal.ObjectScopes)
	}
}

func TestPrincipalFromClaimsFailsClosed(t *testing.T) {
	tests := []struct {
		name   string
		claims oidcClaims
	}{
		{name: "subject missing", claims: oidcClaims{TenantID: "tenant-a", OrgID: "org-a"}},
		{name: "tenant missing", claims: oidcClaims{Subject: "user-1", OrgID: "org-a"}},
		{name: "org missing", claims: oidcClaims{Subject: "user-1", TenantID: "tenant-a"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := principalFromClaims(test.claims); err == nil {
				t.Fatal("expected missing security-boundary claim to fail")
			}
		})
	}
}
