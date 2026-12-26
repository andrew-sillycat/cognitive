package authn

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// Authenticator verifies an access token and returns trusted identity claims.
type Authenticator interface {
	Verify(ctx context.Context, bearer string) (Principal, error)
}

type recheckKey struct{}
type principalCheck func(context.Context) (Principal, error)

// Recheck reuses the host verifier without forwarding user credentials to MCP.
func Recheck(ctx context.Context) (Principal, error) {
	if verify, ok := ctx.Value(recheckKey{}).(principalCheck); ok {
		return verify(ctx)
	}
	p, ok := PrincipalFromContext(ctx)
	if !ok {
		return p, errors.New("no principal")
	}
	return p, nil
}

// MiddlewareOptions controls transitional token transport behavior.
type MiddlewareOptions struct {
	// CookieName optionally accepts a token cookie for legacy web deployments.
	// Authorization headers always take precedence. New clients should use the
	// standard Bearer header because cookie transport also requires CSRF policy.
	CookieName string
}

// RequireForPrefix authenticates requests under prefix and leaves health/MCP
// or other unrelated routes untouched.
func RequireForPrefix(prefix string, authenticator Authenticator, options MiddlewareOptions) func(http.Handler) http.Handler {
	prefix = strings.TrimSpace(prefix)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !matchesPrefix(r.URL.Path, prefix) {
				next.ServeHTTP(w, r)
				return
			}
			if authenticator == nil {
				writeUnauthorized(w, "invalid_token")
				return
			}
			bearer, err := bearerFromRequest(r, options.CookieName)
			if err != nil || bearer == "" {
				writeUnauthorized(w, "invalid_request")
				return
			}
			principal, err := authenticator.Verify(r.Context(), bearer)
			if err != nil {
				writeUnauthorized(w, "invalid_token")
				return
			}
			check := principalCheck(func(ctx context.Context) (Principal, error) { return authenticator.Verify(ctx, bearer) })
			ctx := context.WithValue(r.Context(), recheckKey{}, check)
			next.ServeHTTP(w, r.WithContext(WithPrincipal(ctx, principal)))
		})
	}
}

func matchesPrefix(path, prefix string) bool {
	if prefix == "" {
		return true
	}
	if strings.HasSuffix(prefix, "/") && path == strings.TrimSuffix(prefix, "/") {
		return true
	}
	return strings.HasPrefix(path, prefix)
}

func bearerFromRequest(r *http.Request, cookieName string) (string, error) {
	values := r.Header.Values("Authorization")
	if len(values) > 1 {
		return "", errors.New("multiple authorization headers")
	}
	if len(values) == 1 && strings.TrimSpace(values[0]) != "" {
		return parseBearerValue(values[0], true)
	}

	cookieName = strings.TrimSpace(cookieName)
	if cookieName == "" {
		return "", nil
	}
	cookie, err := r.Cookie(cookieName)
	if errors.Is(err, http.ErrNoCookie) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read token cookie: %w", err)
	}
	return parseBearerValue(cookie.Value, false)
}

func parseBearerValue(value string, requireScheme bool) (string, error) {
	fields := strings.Fields(value)
	if len(fields) == 2 && strings.EqualFold(fields[0], "Bearer") && fields[1] != "" {
		return fields[1], nil
	}
	if !requireScheme && len(fields) == 1 && fields[0] != "" {
		return fields[0], nil
	}
	return "", errors.New("authorization value must be Bearer <token>")
}

func writeUnauthorized(w http.ResponseWriter, oauthError string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("WWW-Authenticate", fmt.Sprintf(`Bearer realm="cognitive", error="%s"`, oauthError))
	w.WriteHeader(http.StatusUnauthorized)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"error":   "unauthorized",
		"message": "a valid Cognitive access token is required",
	})
}

// MeHandler exposes the verified identity needed by the Cognitive shell. It
// deliberately returns no raw token and no unverified request fields.
func MeHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		principal, ok := PrincipalFromContext(r.Context())
		if !ok {
			writeUnauthorized(w, "invalid_token")
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(principal)
	})
}
