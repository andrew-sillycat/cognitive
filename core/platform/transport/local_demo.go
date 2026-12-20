package transport

import (
	"crypto/sha256"
	"encoding/hex"
	"net"
	"net/http"
	"net/url"

	"github.com/google/uuid"

	"dintal.io/harvest/platform/authn"
)

// Vite rewrites Host to the local backend port while retaining the browser's
// Origin. The page and API must still both be local.
func localCopilotRequest(r *http.Request) bool {
	local := func(host string) bool {
		return host == "localhost" || net.ParseIP(host).IsLoopback()
	}
	if !local((&url.URL{Host: r.Host}).Hostname()) {
		return false
	}
	if origin := r.Header.Get("Origin"); origin != "" {
		u, err := url.Parse(origin)
		if err != nil || !local(u.Hostname()) {
			return false
		}
	}
	return http.NewCrossOriginProtection().Check(r) == nil
}

// localDemoID isolates unauthenticated demo browsers without inventing an
// authenticated Principal. Never share this namespace with real tenants.
func (s *server) localDemoID(w http.ResponseWriter, r *http.Request) (string, bool) {
	if !s.deps.LocalBrowserDemo {
		return "", false
	}
	if _, ok := authn.PrincipalFromContext(r.Context()); ok {
		return "", false
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil || !net.ParseIP(host).IsLoopback() {
		return "", false
	}
	const name = "cognitive_demo_session"
	c, err := r.Cookie(name)
	if err != nil || uuid.Validate(c.Value) != nil {
		c = &http.Cookie{Name: name, Value: uuid.NewString(), Path: "/api/", HttpOnly: true, SameSite: http.SameSiteStrictMode, Secure: r.TLS != nil}
		http.SetCookie(w, c)
	}
	hash := sha256.Sum256([]byte(c.Value))
	return hex.EncodeToString(hash[:]), true
}
