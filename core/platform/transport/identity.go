package transport

import (
	"context"
	"net/http"
	"strings"

	"dintal.io/harvest/platform/authn"
)

// factoryPermissionOK applies the Factory authorization boundary after the
// authentication middleware has verified an OIDC Principal. The local
// trusted-header mode intentionally remains compatible for development and
// tests; it has no verified Principal and therefore cannot accidentally claim
// to have Keycloak permissions.
func factoryPermissionOK(w http.ResponseWriter, r *http.Request, permission string) bool {
	if hasFactoryPermission(r, permission) {
		return true
	}
	http.Error(w, "factory permission required: "+permission, http.StatusForbidden)
	return false
}

func hasFactoryPermission(r *http.Request, permission string) bool {
	principal, verified := authn.PrincipalFromContext(r.Context())
	if !verified {
		return true
	}
	if principal.HasRole("ROLE_ADMIN") || principal.HasRole("ROLE_COGNITIVE_ADMIN") {
		return true
	}
	for _, candidate := range principal.Permissions {
		candidate = strings.TrimSpace(candidate)
		if candidate == "factory:*" || candidate == permission {
			return true
		}
		// Keep the existing ontology permission names useful while the
		// Keycloak realm is migrated to the more specific Factory scopes.
		if permission == "factory:read" && candidate == "ontology:read" {
			return true
		}
		if permission == "factory:write" && candidate == "ontology:write" {
			return true
		}
	}
	return false
}

// X-User-Id / X-Org-Id 只用于 trusted_header 兼容模式。OIDC 模式必须从
// authn 中间件已经验签的 Principal 取身份，浏览器传入的同名 Header 会被忽略。
const (
	headerUserID = "X-User-Id"
	headerOrgID  = "X-Org-Id"
)

type identityCtxKey int

const (
	ctxKeyUserID identityCtxKey = iota
	ctxKeyOrgID
	ctxKeyTenantID
)

// withIdentity 将可信身份投影为 transport 层的稳定访问器。是否强制认证由宿主的
// authn.RequireForPrefix 决定；因此测试和可信反向代理模式仍可显式使用旧 Header。
func withIdentity(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		if principal, ok := authn.PrincipalFromContext(ctx); ok {
			ctx = context.WithValue(ctx, ctxKeyUserID, principal.Subject)
			ctx = context.WithValue(ctx, ctxKeyOrgID, principal.OrgID)
			ctx = context.WithValue(ctx, ctxKeyTenantID, principal.TenantID)
		} else {
			orgID := strings.TrimSpace(r.Header.Get(headerOrgID))
			ctx = context.WithValue(ctx, ctxKeyUserID, strings.TrimSpace(r.Header.Get(headerUserID)))
			ctx = context.WithValue(ctx, ctxKeyOrgID, orgID)
			// 旧链路没有独立 tenant claim，历史上组织就是租户隔离键。
			ctx = context.WithValue(ctx, ctxKeyTenantID, orgID)
		}
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// UserID 返回当前请求的用户 id;上游未注入时返回空字符串。
func UserID(ctx context.Context) string {
	v, _ := ctx.Value(ctxKeyUserID).(string)
	return v
}

// OrgID 返回当前请求的组织 id;上游未注入时返回空字符串。
func OrgID(ctx context.Context) string {
	v, _ := ctx.Value(ctxKeyOrgID).(string)
	return v
}

// TenantID 返回已验证 token 的 tenant_id；trusted_header 兼容模式回退到组织 id。
func TenantID(ctx context.Context) string {
	v, _ := ctx.Value(ctxKeyTenantID).(string)
	return v
}
