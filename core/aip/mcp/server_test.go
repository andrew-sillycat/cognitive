package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

// stubVerifier 模拟 keycloak 验签。
type stubVerifier struct {
	auth AuthContext
	err  error
}

func (v stubVerifier) Verify(_ context.Context, bearer string) (AuthContext, error) {
	if v.err != nil {
		return AuthContext{}, v.err
	}
	return v.auth, nil
}

func doRPC(t *testing.T, srv *Server, bearer, body string) Response {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewBufferString(body))
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	var resp Response
	if rec.Body.Len() > 0 {
		_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	}
	return resp
}

// AUTH-1：无 token 必须被拒（CodeUnauthenticated）。
func TestAuth_MissingToken_Rejected(t *testing.T) {
	srv := NewServer(ServerInfo{Name: "t"}, stubVerifier{auth: AuthContext{TenantID: "t1"}})
	resp := doRPC(t, srv, "", `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	if resp.Error == nil || resp.Error.Code != CodeUnauthenticated {
		t.Fatalf("want CodeUnauthenticated, got %+v", resp.Error)
	}
}

// AUTH-1：验签失败必须被拒。
func TestAuth_BadToken_Rejected(t *testing.T) {
	srv := NewServer(ServerInfo{Name: "t"}, stubVerifier{err: errors.New("bad sig")})
	resp := doRPC(t, srv, "x", `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	if resp.Error == nil || resp.Error.Code != CodeUnauthenticated {
		t.Fatalf("want CodeUnauthenticated, got %+v", resp.Error)
	}
}

// AUTH-4：claim 解不出 tenant 必须 fail-closed（CodeTenantMissing），绝不回退 default。
func TestAuth_NoTenant_FailClosed(t *testing.T) {
	srv := NewServer(ServerInfo{Name: "t"}, stubVerifier{auth: AuthContext{Subject: "u1"}}) // TenantID 空
	resp := doRPC(t, srv, "tok", `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	if resp.Error == nil || resp.Error.Code != CodeTenantMissing {
		t.Fatalf("want CodeTenantMissing (fail-closed), got %+v", resp.Error)
	}
}

// AUTH-1：未装配 verifier 视为 fail-closed，不允许匿名穿透。
func TestAuth_NoVerifier_FailClosed(t *testing.T) {
	srv := NewServer(ServerInfo{Name: "t"}, nil)
	resp := doRPC(t, srv, "tok", `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	if resp.Error == nil || resp.Error.Code != CodeUnauthenticated {
		t.Fatalf("want CodeUnauthenticated, got %+v", resp.Error)
	}
}

// initialize 无需认证（握手早于鉴权），且携带 instructions 时原样透出给 MCP client。
func TestInitialize_NoAuthNeeded(t *testing.T) {
	srv := NewServer(ServerInfo{Name: "harvest-mcp", Version: "v1", Instructions: "使用本体只读工具"}, nil)
	resp := doRPC(t, srv, "", `{"jsonrpc":"2.0","id":1,"method":"initialize"}`)
	if resp.Error != nil {
		t.Fatalf("initialize should not require auth, got %+v", resp.Error)
	}
	if resp.Result == nil {
		t.Fatal("initialize should return result")
	}
	b, _ := json.Marshal(resp.Result)
	if !bytes.Contains(b, []byte("使用本体只读工具")) {
		t.Fatalf("expected initialize instructions in result, got %s", b)
	}
}

func TestInitializedNotification_Returns202Accepted(t *testing.T) {
	srv := NewServer(ServerInfo{Name: "t"}, stubVerifier{auth: AuthContext{TenantID: "t1", Subject: "u1"}})
	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewBufferString(`{"jsonrpc":"2.0","method":"notifications/initialized"}`))
	req.Header.Set("Authorization", "Bearer tok")
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("expected 202 Accepted for MCP Streamable HTTP notification, got %d", rec.Code)
	}

	unauthReq := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewBufferString(`{"jsonrpc":"2.0","method":"notifications/initialized"}`))
	unauthRec := httptest.NewRecorder()
	srv.ServeHTTP(unauthRec, unauthReq)
	if unauthRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 Unauthorized for unauthenticated notification, got %d", unauthRec.Code)
	}
}

// AUTH-2：tool 参数里塞 tenant_id 不生效——server 用 claim 的 tenant，忽略参数。
func TestToolCall_TenantFromClaim_NotParams(t *testing.T) {
	var capturedTenant string
	srv := NewServer(ServerInfo{Name: "t"}, stubVerifier{auth: AuthContext{Subject: "u1", TenantID: "real-tenant"}})
	// 注册一个回显 tenant 的探针 tool。
	srv.Registry().addStatic(Tool{Name: "probe", InputSchema: json.RawMessage(`{"type":"object"}`)},
		func(ctx context.Context, _ json.RawMessage) ToolResult {
			a, _ := AuthFrom(ctx)
			capturedTenant = a.TenantID
			return textResult(map[string]string{"tenant": a.TenantID})
		})
	// 参数里恶意塞 tenant_id: "other-tenant"，应被忽略。
	body := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"probe","arguments":{"tenant_id":"other-tenant"}}}`
	resp := doRPC(t, srv, "tok", body)
	if resp.Error != nil {
		t.Fatalf("unexpected error: %+v", resp.Error)
	}
	if capturedTenant != "real-tenant" {
		t.Fatalf("AUTH-2 violated: tenant should come from claim (real-tenant), got %q", capturedTenant)
	}
}

// tools/list 在认证后返回已注册 tool。
func TestToolsList_AfterAuth(t *testing.T) {
	srv := NewServer(ServerInfo{Name: "t"}, stubVerifier{auth: AuthContext{TenantID: "t1"}})
	srv.Registry().addStatic(Tool{Name: "alpha", InputSchema: json.RawMessage(`{}`)}, nil)
	resp := doRPC(t, srv, "tok", `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	if resp.Error != nil {
		t.Fatalf("unexpected error: %+v", resp.Error)
	}
	b, _ := json.Marshal(resp.Result)
	if !bytes.Contains(b, []byte("alpha")) {
		t.Fatalf("tools/list should contain alpha, got %s", b)
	}
}

// 动态 tool 替换：装 model_pack 后 tool 清单变化。
func TestReplaceDynamic(t *testing.T) {
	reg := newRegistry()
	reg.ReplaceDynamic([]Tool{{Name: "ducha_task"}}, map[string]ToolHandler{
		"ducha_task": func(context.Context, json.RawMessage) ToolResult { return textResult("ok") },
	})
	if _, ok := reg.lookup("ducha_task"); !ok {
		t.Fatal("dynamic tool should be registered")
	}
	// 卸包：换成空集
	reg.ReplaceDynamic(nil, nil)
	if _, ok := reg.lookup("ducha_task"); ok {
		t.Fatal("dynamic tool should be gone after replace")
	}
}

func TestRegistryTools_ReturnsStablePublicSnapshotWithoutHandlers(t *testing.T) {
	reg := newRegistry()
	reg.addStatic(Tool{Name: "zeta", InputSchema: json.RawMessage(`{}`)}, func(context.Context, json.RawMessage) ToolResult { return ToolResult{} })
	reg.ReplaceDynamic([]Tool{{Name: "alpha", InputSchema: json.RawMessage(`{}`)}}, map[string]ToolHandler{
		"alpha": func(context.Context, json.RawMessage) ToolResult { return ToolResult{} },
	})
	tools := reg.Tools()
	if len(tools) != 2 || tools[0].Name != "alpha" || tools[1].Name != "zeta" {
		t.Fatalf("unexpected tool snapshot: %#v", tools)
	}
	tools[0].Name = "mutated"
	again := reg.Tools()
	if again[0].Name != "alpha" {
		t.Fatalf("public snapshot mutated registry: %#v", again)
	}
}
