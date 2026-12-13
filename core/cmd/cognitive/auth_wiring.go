package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path"
	"strings"

	"dintal.io/harvest/platform/authn"
)

func authDisabled(mode string) bool {
	mode = strings.ToLower(strings.TrimSpace(mode))
	return mode == "disabled" || mode == "off"
}

func splitOSDK(internal, data http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, req *http.Request) {
		clean := path.Clean(req.URL.Path)
		if clean == "/api/osdk/v2" || strings.HasPrefix(clean, "/api/osdk/v2/") {
			if clean != req.URL.Path {
				req = req.Clone(req.Context())
				req.URL.Path, req.URL.RawPath = clean, ""
			}
			data.ServeHTTP(writer, req)
			return
		}
		internal.ServeHTTP(writer, req)
	})
}

// Local cookie identities are confined to an explicitly unauthenticated
// loopback listener. A bridge missing its trusted headers never opts in.
func allowLocalBrowserDemo(addr, mode string) bool {
	host, _, err := net.SplitHostPort(addr)
	return err == nil && authDisabled(mode) && (host == "localhost" || net.ParseIP(host).IsLoopback())
}

const (
	envAuthMode       = "COGNITIVE_AUTH_MODE"
	envOIDCIssuer     = "COGNITIVE_OIDC_ISSUER"
	envOIDCAudience   = "COGNITIVE_OIDC_AUDIENCE"
	envAuthCookieName = "COGNITIVE_AUTH_COOKIE_NAME"
)

// configureAPIAuthentication protects every /api route at the outermost mux
// boundary. /healthz stays public and /mcp keeps its independent agent auth.
func configureAPIAuthentication(ctx context.Context, next http.Handler) (http.Handler, string, error) {
	mode := strings.ToLower(strings.TrimSpace(envOr(envAuthMode, "trusted_header")))
	switch mode {
	case "oidc":
		issuer := strings.TrimSpace(os.Getenv(envOIDCIssuer))
		audience := strings.TrimSpace(os.Getenv(envOIDCAudience))
		authenticator, err := authn.NewOIDCAuthenticator(ctx, authn.OIDCConfig{
			IssuerURL: issuer,
			Audience:  audience,
		})
		if err != nil {
			return nil, mode, err
		}
		cookieName := strings.TrimSpace(os.Getenv(envAuthCookieName))
		log.Printf("cognitive-server: API authentication enabled (oidc issuer=%s audience=%s)", issuer, audience)
		return authn.RequireForPrefix("/api/", authenticator, authn.MiddlewareOptions{
			CookieName: cookieName,
		})(next), mode, nil

	case "trusted_header", "trusted-header":
		log.Printf("warning: API auth mode trusted_header; expose only behind the authenticated Nexus bridge")
		return next, "trusted_header", nil

	case "disabled", "off":
		log.Printf("warning: API authentication disabled; use only for isolated tests")
		return next, "disabled", nil

	default:
		return nil, mode, fmt.Errorf("unsupported %s %q (want oidc|trusted_header|disabled)", envAuthMode, mode)
	}
}
