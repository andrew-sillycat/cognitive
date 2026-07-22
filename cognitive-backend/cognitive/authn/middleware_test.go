package authn

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type fakeAuthenticator struct {
	wantToken string
	principal Principal
	err       error
}

func (fake fakeAuthenticator) Verify(_ context.Context, token string) (Principal, error) {
	if fake.err != nil {
		return Principal{}, fake.err
	}
	if token != fake.wantToken {
		return Principal{}, errors.New("unexpected token")
	}
	return fake.principal, nil
}

func TestRequireForPrefix(t *testing.T) {
	principal := Principal{Subject: "user-1", TenantID: "tenant-a", OrgID: "org-a"}
	authenticator := fakeAuthenticator{wantToken: "valid-token", principal: principal}
	called := false
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		got, ok := PrincipalFromContext(r.Context())
		if !ok || got.Subject != principal.Subject {
			t.Fatalf("verified principal missing: %+v, %v", got, ok)
		}
		w.WriteHeader(http.StatusNoContent)
	})
	handler := RequireForPrefix("/api/", authenticator, MiddlewareOptions{CookieName: "Authorization"})(inner)

	request := httptest.NewRequest(http.MethodGet, "/api/cognitive/objects", nil)
	request.Header.Set("Authorization", "Bearer valid-token")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusNoContent || !called {
		t.Fatalf("status=%d called=%v", response.Code, called)
	}
}

func TestRequireForPrefixRejectsMissingOrInvalidBearer(t *testing.T) {
	authenticator := fakeAuthenticator{wantToken: "valid-token", principal: Principal{Subject: "user-1", TenantID: "tenant-a", OrgID: "org-a"}}
	handler := RequireForPrefix("/api/", authenticator, MiddlewareOptions{CookieName: "Authorization"})(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("protected handler must not be called")
	}))

	// A malformed header must not fall back to a valid cookie.
	request := httptest.NewRequest(http.MethodGet, "/api/cognitive/objects", nil)
	request.Header.Set("Authorization", "Basic valid-token")
	request.AddCookie(&http.Cookie{Name: "Authorization", Value: "valid-token"})
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d, want 401", response.Code)
	}

	missing := httptest.NewRequest(http.MethodGet, "/api/cognitive/objects", nil)
	missingResponse := httptest.NewRecorder()
	handler.ServeHTTP(missingResponse, missing)
	if missingResponse.Code != http.StatusUnauthorized {
		t.Fatalf("missing status=%d, want 401", missingResponse.Code)
	}
}

func TestRequireForPrefixAcceptsLegacyCookieAndBypassesHealth(t *testing.T) {
	principal := Principal{Subject: "user-1", TenantID: "tenant-a", OrgID: "org-a"}
	authenticator := fakeAuthenticator{wantToken: "valid-token", principal: principal}
	handler := RequireForPrefix("/api/", authenticator, MiddlewareOptions{CookieName: "Authorization"})(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	cookieRequest := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	cookieRequest.AddCookie(&http.Cookie{Name: "Authorization", Value: "valid-token"})
	cookieResponse := httptest.NewRecorder()
	handler.ServeHTTP(cookieResponse, cookieRequest)
	if cookieResponse.Code != http.StatusNoContent {
		t.Fatalf("cookie status=%d", cookieResponse.Code)
	}

	healthResponse := httptest.NewRecorder()
	handler.ServeHTTP(healthResponse, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if healthResponse.Code != http.StatusNoContent {
		t.Fatalf("health status=%d", healthResponse.Code)
	}
}

func TestMeHandler(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	request = request.WithContext(WithPrincipal(request.Context(), Principal{
		Subject: "user-1", TenantID: "tenant-a", OrgID: "org-a", Roles: []string{"ROLE_USER"},
	}))
	response := httptest.NewRecorder()
	MeHandler().ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
	if body := response.Body.String(); body == "" || body[0] != '{' {
		t.Fatalf("unexpected body: %q", body)
	}
}
