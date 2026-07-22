package transport

import (
	"context"
	"net/http"
	"strings"

	"dintal.io/harvest/cognitive/authn"
)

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
