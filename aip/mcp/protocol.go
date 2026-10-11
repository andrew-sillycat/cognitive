// Package mcp 把 harvest 认知能力暴露为 MCP (Model Context Protocol) Server。
//
// MCP 协议核心是 JSON-RPC 2.0。本包不引外部 SDK，原生实现 JSON-RPC 编解码 +
// MCP 方法分发，契合 harvest「纯 Go、零 CGo、容忍时延拒绝复杂」约束。
//
// 设计依据：architecture/30-interface/mcp/{README,tool-catalog,stateful-sessions}.md
//   - 认证三层：keycloak 验签(认证) / claim 解 tenant(租户) / 数据权限(Phase 2)
//   - 红线 AUTH-2：tenant_id 从认证上下文注入，绝不从 tool 参数取
//   - tool/resource 三分：自省做 resource，动作做 tool
//
// 本文件定义 JSON-RPC 2.0 线格式。
package mcp

import "encoding/json"

// JSONRPCVersion 是固定协议版本。
const JSONRPCVersion = "2.0"

// Request 是 JSON-RPC 2.0 请求。ID 为 nil 时表示通知(notification)，无需响应。
type Request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

// IsNotification 报告该请求是否为通知（无 ID，不需要响应）。
func (r Request) IsNotification() bool {
	return len(r.ID) == 0
}

// Response 是 JSON-RPC 2.0 响应。Result 与 Error 互斥。
type Response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *RPCError       `json:"error,omitempty"`
}

// RPCError 是 JSON-RPC 2.0 错误对象。
type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

func (e *RPCError) Error() string { return e.Message }

// 标准 JSON-RPC 错误码 + MCP/harvest 业务错误码。
// 鉴权失败 / 租户缺失 / 权限不足分别可辨（README 公共约定）。
const (
	CodeParseError     = -32700
	CodeInvalidRequest = -32600
	CodeMethodNotFound = -32601
	CodeInvalidParams  = -32602
	CodeInternalError  = -32603

	// 业务错误码（-32000 ~ -32099 server-defined 区间）
	CodeUnauthenticated  = -32001 // AUTH-1: token 缺失/验签失败
	CodeTenantMissing    = -32002 // AUTH-4: claim 解不出 tenant，fail-closed
	CodePermissionDenied = -32003 // AUTH-3: 权限不足
	CodeSessionNotFound  = -32010 // 有状态会话: sandbox_id/flow_id 不存在
	CodeSessionConflict  = -32011 // 有状态会话: 非法顺序(对未 fork 的 id deduce 等)
)

func newResult(id json.RawMessage, result any) Response {
	return Response{JSONRPC: JSONRPCVersion, ID: id, Result: result}
}

func newError(id json.RawMessage, code int, msg string, data any) Response {
	return Response{JSONRPC: JSONRPCVersion, ID: id, Error: &RPCError{Code: code, Message: msg, Data: data}}
}
