package mcp

import (
	"context"
	"encoding/json"
	"fmt"
)

// AskRequest is the transport-neutral input for the common ask tool.
type AskRequest struct {
	TenantID string
	UserID   string
	Query    string
}

// AskService is intentionally expressed with any output: MCP serializes the
// response and must not import a business service DTO package.
type AskService interface {
	Ask(context.Context, AskRequest) (any, error)
}

// AskFunc adapts a function to AskService at the composition root.
type AskFunc func(context.Context, AskRequest) (any, error)

func (f AskFunc) Ask(ctx context.Context, req AskRequest) (any, error) {
	return f(ctx, req)
}

// MetaModelService exposes only the read resources MCP publishes.
type MetaModelService interface {
	ListMetaModels(context.Context) (any, error)
	GetMetaModelTopology(context.Context) (any, error)
}

// MetaModelReader adapts two read functions without importing Foundry's
// projection DTOs into the protocol package.
type MetaModelReader struct {
	ListFunc     func(context.Context) (any, error)
	TopologyFunc func(context.Context) (any, error)
}

func (r MetaModelReader) ListMetaModels(ctx context.Context) (any, error) {
	return r.ListFunc(ctx)
}

func (r MetaModelReader) GetMetaModelTopology(ctx context.Context) (any, error) {
	return r.TopologyFunc(ctx)
}

// Deps 是 MCP 通用 tool / resource 绑定的 harvest 服务依赖。
// 由装配层（cmd）构造后传入 RegisterCommon。任一为 nil 则对应 tool 不注册。
type Deps struct {
	Ask       AskService
	MetaModel MetaModelService
}

// RegisterCommon 注册所有 model_pack 都有的通用 tool 与 resource。
//
// 红线：
//   - tool inputSchema 不含 tenant_id；执行时从 AuthContext 注入（AUTH-2）
//   - 自省类 meta-models 注册为 resource，不是 tool（tool-catalog 原语三分）
func RegisterCommon(s *Server, deps Deps) {
	reg := s.Registry()

	if deps.Ask != nil {
		reg.addStatic(Tool{
			Name:        "harvest_ask",
			Description: "基于本体推理回答业务问题（带溯源）。tenant 由认证上下文注入，勿在参数中传。",
			InputSchema: schemaAsk(),
			Annotations: map[string]any{"readOnlyHint": true},
		}, toolAsk(deps.Ask))
	}

	if deps.MetaModel != nil {
		reg.addResource(Resource{
			URI:         "harvest://meta-models",
			Name:        "元模型清单",
			Description: "本体元模型清单 + 各自实例数（只读自省）",
			MIMEType:    "application/json",
		}, resourceMetaModels(deps.MetaModel))

		reg.addResource(Resource{
			URI:         "harvest://meta-models-topology",
			Name:        "元模型拓扑",
			Description: "元模型引用拓扑图（只读自省）",
			MIMEType:    "application/json",
		}, resourceMetaTopology(deps.MetaModel))
	}
}

// schemaAsk 是 harvest_ask 的 inputSchema —— 注意：无 tenant_id（AUTH-2）。
func schemaAsk() json.RawMessage {
	return json.RawMessage(`{
		"type": "object",
		"properties": {
			"query": {"type": "string", "description": "自然语言业务问题"}
		},
		"required": ["query"]
	}`)
}

type askArgs struct {
	Query string `json:"query"`
}

func toolAsk(svc AskService) ToolHandler {
	return func(ctx context.Context, raw json.RawMessage) ToolResult {
		auth, ok := AuthFrom(ctx)
		if !ok {
			return errResult("unauthenticated")
		}
		var a askArgs
		if err := json.Unmarshal(raw, &a); err != nil {
			return errResult("invalid arguments: " + err.Error())
		}
		if a.Query == "" {
			return errResult("query is required")
		}
		// AUTH-2：tenant/user 从认证上下文注入，绝不取自 tool 参数。
		resp, err := svc.Ask(ctx, AskRequest{
			TenantID: auth.TenantID,
			UserID:   auth.Subject,
			Query:    a.Query,
		})
		if err != nil {
			return errResult(fmt.Sprintf("ask failed: %v", err))
		}
		return textResult(resp)
	}
}

func resourceMetaModels(svc MetaModelService) ResourceHandler {
	return func(ctx context.Context) (string, error) {
		list, err := svc.ListMetaModels(ctx)
		if err != nil {
			return "", err
		}
		b, err := json.Marshal(map[string]any{"meta_models": list})
		return string(b), err
	}
}

func resourceMetaTopology(svc MetaModelService) ResourceHandler {
	return func(ctx context.Context) (string, error) {
		topo, err := svc.GetMetaModelTopology(ctx)
		if err != nil {
			return "", err
		}
		b, err := json.Marshal(topo)
		return string(b), err
	}
}
