package mcp

import (
	"context"
	"crypto/subtle"
	"errors"
	"strings"
)

// StaticTokenVerifier 是匹配当前 claw 认证现实的 TokenVerifier。
//
// 现实（2026-06-30 核实 dintalclaw-masters）：
//   - 栈里没有 keycloak，没有多租户身份基础设施。
//   - claw 与下游用「单个静态共享 bearer token」通信（channel.http.bearer_token）。
//   - 没有 tenant claim —— 单租户本地 Agent，UserID 硬编码 local-user。
//
// 因此租户不来自 token claim（没有），而来自「部署配置」（单租户部署）。
// 但安全红线一条不松：
//   - AUTH-1：bearer 必须匹配配置 secret，否则拒（恒定时间比较，防时序侧信道）。
//   - AUTH-2：tenant 来自本 verifier 的配置，绝不取自 tool 参数。
//   - AUTH-4：secret 或 tenant 未配 → 拒（fail-closed），绝不回退 "default"。
//
// 将来上真正的多租户身份（keycloak / 带 tenant 的 JWT）时，换一个 TokenVerifier
// 实现即可，Server 与 tool 代码不变。
type StaticTokenVerifier struct {
	secret  string // 共享 bearer token；空 => fail-closed
	tenant  string // 部署租户；空 => fail-closed
	subject string // 操作者标识，审计用（AUTH-5）；默认 "claw"
}

// NewStaticTokenVerifier 构造静态 token verifier。
// secret/tenant 任一为空都不会让认证通过（fail-closed）。
func NewStaticTokenVerifier(secret, tenant, subject string) *StaticTokenVerifier {
	if subject == "" {
		subject = "claw"
	}
	return &StaticTokenVerifier{secret: secret, tenant: tenant, subject: subject}
}

func (v *StaticTokenVerifier) Verify(_ context.Context, bearer string) (AuthContext, error) {
	if strings.TrimSpace(v.secret) == "" {
		// AUTH-4：未配 secret，不允许穿透。
		return AuthContext{}, errors.New("mcp auth: shared secret not configured (fail-closed)")
	}
	if strings.TrimSpace(v.tenant) == "" {
		// AUTH-4：未配租户，fail-closed。
		return AuthContext{}, errors.New("mcp auth: tenant not configured (fail-closed)")
	}
	// AUTH-1：恒定时间比较，匹配才放行。
	if subtle.ConstantTimeCompare([]byte(bearer), []byte(v.secret)) != 1 {
		return AuthContext{}, errors.New("mcp auth: bearer token mismatch")
	}
	// AUTH-2：tenant 来自配置，不来自任何请求参数。
	return AuthContext{Subject: v.subject, TenantID: v.tenant}, nil
}
