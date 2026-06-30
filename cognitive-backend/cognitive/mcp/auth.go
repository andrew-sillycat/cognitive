package mcp

import (
	"context"
	"net/http"
	"strings"
)

// AuthContext 是从 keycloak token 解出的调用者身份。
// 它由 TokenVerifier 在 MCP Server 入口产生，注入到 context，下游 tool 执行时取用。
//
// 红线（architecture/30-interface/mcp/README.md 认证三层）：
//   - TenantID 来自 token claim，绝不来自 tool 参数（AUTH-2）
//   - 解不出 TenantID 必须 fail-closed（AUTH-4）
type AuthContext struct {
	Subject     string   // keycloak sub，操作者身份（AUTH-5 审计用）
	TenantID    string   // 从 claim 解出的租户，server 注入查询上下文
	Permissions []string // permission_scope，权限轴过滤用（AUTH-3，Phase 2）
}

type authCtxKey struct{}

// WithAuth 把 AuthContext 注入 context。
func WithAuth(ctx context.Context, a AuthContext) context.Context {
	return context.WithValue(ctx, authCtxKey{}, a)
}

// AuthFrom 从 context 取 AuthContext。ok=false 表示未认证。
func AuthFrom(ctx context.Context) (AuthContext, bool) {
	a, ok := ctx.Value(authCtxKey{}).(AuthContext)
	return a, ok
}

// TokenVerifier 验证 Bearer token 并解出调用者身份。
// 实现方对接 keycloak（验签 + 过期 + 受众）。harvest 不持有 keycloak 实现细节，
// 由宿主在装配时注入满足本接口的实现，保持 harvest -> 外部认证 单向依赖。
type TokenVerifier interface {
	// Verify 校验 token，成功返回 AuthContext。
	// 失败（验签/过期/受众不符）返回 error，由入口转 CodeUnauthenticated。
	Verify(ctx context.Context, bearer string) (AuthContext, error)
}

// authenticate 从 HTTP 请求提取 Bearer token 并验证。
// 返回的 context 已注入 AuthContext。失败返回业务错误码。
//
// 三层中的前两层在此落地：
//   ① 验 token（AUTH-1）：无 token 或验签失败 -> CodeUnauthenticated
//   ② 解 tenant（AUTH-2/4）：claim 无 tenant -> CodeTenantMissing (fail-closed)
func authenticate(ctx context.Context, r *http.Request, verifier TokenVerifier) (context.Context, *RPCError) {
	if verifier == nil {
		// 未装配 verifier 视为 fail-closed：不允许匿名穿透。
		return ctx, &RPCError{Code: CodeUnauthenticated, Message: "token verifier not configured"}
	}
	bearer := extractBearer(r)
	if bearer == "" {
		return ctx, &RPCError{Code: CodeUnauthenticated, Message: "missing bearer token"}
	}
	auth, err := verifier.Verify(ctx, bearer)
	if err != nil {
		return ctx, &RPCError{Code: CodeUnauthenticated, Message: "token verification failed: " + err.Error()}
	}
	if strings.TrimSpace(auth.TenantID) == "" {
		// AUTH-4 fail-closed：解不出租户，拒绝，绝不回退 "default"。
		return ctx, &RPCError{Code: CodeTenantMissing, Message: "tenant claim missing; refused (fail-closed)"}
	}
	return WithAuth(ctx, auth), nil
}

func extractBearer(r *http.Request) string {
	h := r.Header.Get("Authorization")
	const p = "Bearer "
	if len(h) > len(p) && strings.EqualFold(h[:len(p)], p) {
		return strings.TrimSpace(h[len(p):])
	}
	return ""
}
