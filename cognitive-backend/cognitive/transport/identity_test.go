package transport

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"dintal.io/harvest/cognitive/authn"
)

// TestWithIdentity 验证:上游注入的 X-User-Id / X-Org-Id 能经中间件写入 context 并被读取。
func TestWithIdentity(t *testing.T) {
	var gotUser, gotOrg, gotTenant string
	inner := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		gotUser = UserID(r.Context())
		gotOrg = OrgID(r.Context())
		gotTenant = TenantID(r.Context())
	})
	h := withIdentity(inner)

	req := httptest.NewRequest(http.MethodGet, "/api/cognitive/whatever", nil)
	req.Header.Set(headerUserID, "u-123")
	req.Header.Set(headerOrgID, "org-9")
	h.ServeHTTP(httptest.NewRecorder(), req)

	if gotUser != "u-123" {
		t.Errorf("UserID = %q, want u-123", gotUser)
	}
	if gotOrg != "org-9" {
		t.Errorf("OrgID = %q, want org-9", gotOrg)
	}
	if gotTenant != "org-9" {
		t.Errorf("TenantID = %q, want legacy org-9", gotTenant)
	}
}

// TestWithIdentity_Missing 验证:上游未注入身份时读到空字符串,不 panic、不拒绝。
func TestWithIdentity_Missing(t *testing.T) {
	var gotUser, gotOrg string
	inner := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		gotUser = UserID(r.Context())
		gotOrg = OrgID(r.Context())
	})
	h := withIdentity(inner)

	req := httptest.NewRequest(http.MethodGet, "/api/cognitive/whatever", nil)
	h.ServeHTTP(httptest.NewRecorder(), req)

	if gotUser != "" || gotOrg != "" {
		t.Errorf("missing identity should yield empty, got user=%q org=%q", gotUser, gotOrg)
	}
}

func TestWithIdentityVerifiedPrincipalOverridesHeaders(t *testing.T) {
	var gotUser, gotOrg, gotTenant string
	inner := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		gotUser = UserID(r.Context())
		gotOrg = OrgID(r.Context())
		gotTenant = TenantID(r.Context())
	})

	req := httptest.NewRequest(http.MethodGet, "/api/cognitive/whatever", nil)
	req.Header.Set(headerUserID, "spoofed-user")
	req.Header.Set(headerOrgID, "spoofed-org")
	req = req.WithContext(authn.WithPrincipal(req.Context(), authn.Principal{
		Subject: "verified-user", TenantID: "verified-tenant", OrgID: "verified-org",
	}))
	withIdentity(inner).ServeHTTP(httptest.NewRecorder(), req)

	if gotUser != "verified-user" || gotOrg != "verified-org" || gotTenant != "verified-tenant" {
		t.Fatalf("verified identity not used: user=%q org=%q tenant=%q", gotUser, gotOrg, gotTenant)
	}
}
