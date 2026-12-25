package mcp

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"sort"
)

// ServerInfo 是 MCP initialize 返回的服务端信息。
type ServerInfo struct {
	Name         string `json:"name"`
	Version      string `json:"version"`
	ModelDomain  string `json:"modelDomain,omitempty"`
	ModelVersion string `json:"modelVersion,omitempty"`
	Instructions string `json:"-"`
}

// Server 是 Harvest MCP Server。它把 JSON-RPC 2.0 over HTTP 分发到 MCP 方法，
// 实现 initialize / tools.list / tools.call / resources.list / resources.read。
//
// 认证在每次 RPC 分发前执行（authenticate）：验 token + 注入 tenant（AUTH-1/2/4）。
type Server struct {
	info     ServerInfo
	registry *Registry
	verifier TokenVerifier
}

// NewServer 构造 MCP Server。verifier 对接 keycloak；nil 时所有调用 fail-closed。
func NewServer(info ServerInfo, verifier TokenVerifier) *Server {
	if info.Name == "" {
		info.Name = "harvest-mcp"
	}
	return &Server{info: info, registry: newRegistry(), verifier: verifier}
}

// Registry 暴露登记表，供装配层注册通用 tool / resource / 动态 tool。
func (s *Server) Registry() *Registry { return s.registry }

// ServeHTTP 实现 http.Handler。MCP over HTTP：单端点收 JSON-RPC 请求。
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "mcp endpoint accepts POST only", http.StatusMethodNotAllowed)
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 8<<20))
	if err != nil {
		writeRPC(w, newError(nil, CodeParseError, "read body: "+err.Error(), nil))
		return
	}
	var req Request
	if err := json.Unmarshal(body, &req); err != nil {
		writeRPC(w, newError(nil, CodeParseError, "parse json-rpc: "+err.Error(), nil))
		return
	}
	if req.JSONRPC != JSONRPCVersion {
		writeRPC(w, newError(req.ID, CodeInvalidRequest, "jsonrpc version must be 2.0", nil))
		return
	}

	if req.IsNotification() {
		if _, rpcErr := authenticate(r.Context(), r, s.verifier); rpcErr != nil {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusUnauthorized)
			_ = json.NewEncoder(w).Encode(Response{JSONRPC: JSONRPCVersion, Error: rpcErr})
			return
		}
		// MCP Streamable HTTP 规范：通知返回 202 Accepted 无响应体。
		w.WriteHeader(http.StatusAccepted)
		return
	}

	resp := s.dispatch(r.Context(), r, req)
	writeRPC(w, resp)
}

// dispatch 路由 MCP 方法。除 initialize 外，业务方法都先认证。
func (s *Server) dispatch(ctx context.Context, r *http.Request, req Request) Response {
	switch req.Method {
	case "initialize":
		return s.handleInitialize(req)
	case "ping":
		return newResult(req.ID, map[string]any{})
	}

	// 业务方法：先认证 + 注入 tenant（AUTH-1/2/4）。
	authedCtx, rpcErr := authenticate(ctx, r, s.verifier)
	if rpcErr != nil {
		return Response{JSONRPC: JSONRPCVersion, ID: req.ID, Error: rpcErr}
	}

	switch req.Method {
	case "tools/list":
		return s.handleToolsList(req)
	case "tools/call":
		return s.handleToolsCall(authedCtx, req)
	case "resources/list":
		return s.handleResourcesList(req)
	case "resources/templates/list":
		return newResult(req.ID, map[string]any{"resourceTemplates": []any{}})
	case "resources/read":
		return s.handleResourcesRead(authedCtx, req)
	default:
		return newError(req.ID, CodeMethodNotFound, "unknown method: "+req.Method, nil)
	}
}

func (s *Server) handleInitialize(req Request) Response {
	protoVer := "2024-11-05"
	if len(req.Params) > 0 {
		var initParams struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		if json.Unmarshal(req.Params, &initParams) == nil {
			switch initParams.ProtocolVersion {
			case "2024-11-05", "2025-03-26", "2025-06-18", "2025-11-25":
				protoVer = initParams.ProtocolVersion
			}
		}
	}
	result := map[string]any{
		"protocolVersion": protoVer,
		"serverInfo":      s.info,
		"capabilities": map[string]any{
			"tools":     map[string]any{"listChanged": true},
			"resources": map[string]any{},
		},
	}
	if s.info.Instructions != "" {
		result["instructions"] = s.info.Instructions
	}
	return newResult(req.ID, result)
}

func (s *Server) handleToolsList(req Request) Response {
	tools := s.registry.listTools()
	sort.Slice(tools, func(i, j int) bool { return tools[i].Name < tools[j].Name })
	return newResult(req.ID, map[string]any{"tools": tools})
}

type callParams struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments,omitempty"`
}

func (s *Server) handleToolsCall(ctx context.Context, req Request) Response {
	var p callParams
	if err := json.Unmarshal(req.Params, &p); err != nil {
		return newError(req.ID, CodeInvalidParams, "parse params: "+err.Error(), nil)
	}
	reg, ok := s.registry.lookup(p.Name)
	if !ok {
		return newError(req.ID, CodeMethodNotFound, "unknown tool: "+p.Name, nil)
	}
	result := reg.handler(ctx, p.Arguments)
	return newResult(req.ID, result)
}

func (s *Server) handleResourcesList(req Request) Response {
	res := s.registry.listResources()
	sort.Slice(res, func(i, j int) bool { return res[i].URI < res[j].URI })
	return newResult(req.ID, map[string]any{"resources": res})
}

type readParams struct {
	URI string `json:"uri"`
}

func (s *Server) handleResourcesRead(ctx context.Context, req Request) Response {
	var p readParams
	if err := json.Unmarshal(req.Params, &p); err != nil {
		return newError(req.ID, CodeInvalidParams, "parse params: "+err.Error(), nil)
	}
	rr, ok := s.registry.resources[p.URI]
	if !ok {
		return newError(req.ID, CodeMethodNotFound, "unknown resource: "+p.URI, nil)
	}
	text, err := rr.handler(ctx)
	if err != nil {
		return newError(req.ID, CodeInternalError, err.Error(), nil)
	}
	return newResult(req.ID, map[string]any{
		"contents": []map[string]any{{
			"uri":      p.URI,
			"mimeType": rr.res.MIMEType,
			"text":     text,
		}},
	})
}

func writeRPC(w http.ResponseWriter, resp Response) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(resp)
}
