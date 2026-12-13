package osdk

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"dintal.io/harvest/aip/mcp"
	scope "dintal.io/harvest/foundry/osdk"
)

func (session *Session) MCP(appID, bearer string) (*mcp.Server, error) {
	if appID != session.App.ID || !session.Cred.Has("mcp:connect") || session.App.Status != "active" {
		return nil, scope.Denied
	}
	if !session.App.MCP {
		return nil, &scope.Error{Status: 404, Code: "OSDK_MCP_DISABLED", Message: "应用未启用 MCP"}
	}
	verifier := mcp.NewStaticTokenVerifier(bearer, session.Cred.Tenant, session.Cred.Subject)
	server := mcp.NewServer(mcp.ServerInfo{Name: appID, Version: "1.0", ModelDomain: session.App.Domain, ModelVersion: session.Catalog.Version}, verifier)
	tools := []mcp.Tool{}
	handlers := map[string]mcp.ToolHandler{}
	for _, tool := range session.Tools {
		if !session.Cred.Has(tool.Permission) {
			continue
		}
		props := map[string]any{}
		required := []string{}
		kind := ""
		switch tool.Category {
		case "object":
			kind = "list_objects"
			if strings.HasPrefix(tool.Name, "get_") {
				kind = "get_object"
			}
		case "link":
			kind = "traverse_link"
		case "function":
			kind = "execute_query"
		case "rule":
			kind = "evaluate_rule"
		case "action":
			kind = "validate_action"
		}
		if kind == "get_object" || kind == "traverse_link" || kind == "validate_action" {
			props["primaryKey"] = map[string]string{"type": "string"}
			required = append(required, "primaryKey")
		}
		if kind == "traverse_link" || kind == "list_objects" {
			props["pageSize"] = map[string]any{"type": "integer", "minimum": 1, "maximum": 100}
			props["pageToken"] = map[string]string{"type": "string"}
		}
		if kind == "validate_action" {
			props["parameters"] = map[string]string{"type": "object"}
			required = append(required, "parameters")
		}
		input := func(name, typ string, mandatory bool) {
			if name == "tenant_id" || name == "actor_kind" {
				return
			}
			jsonType := "string"
			switch strings.ToLower(typ) {
			case "integer", "long":
				jsonType = "integer"
			case "number", "double":
				jsonType = "number"
			case "bool", "boolean":
				jsonType = "boolean"
			}
			props[name] = map[string]string{"type": jsonType}
			if mandatory {
				required = append(required, name)
			}
		}
		if kind == "execute_query" {
			for _, fn := range session.Catalog.Functions {
				if fn.API == tool.ID {
					for _, port := range fn.Inputs {
						input(port.Name, port.Type, port.Required)
					}
				}
			}
		}
		if kind == "evaluate_rule" {
			for _, rule := range session.Catalog.Rules {
				if rule.ID == tool.ID {
					for _, port := range rule.Inputs {
						input(port.Name, port.Type, port.Required)
					}
				}
			}
		}
		raw, _ := json.Marshal(map[string]any{"type": "object", "additionalProperties": false, "properties": props, "required": required})
		tools = append(tools, mcp.Tool{Name: tool.Name, Description: tool.Description, InputSchema: raw, Annotations: map[string]any{"readOnlyHint": true}})
		handlers[tool.Name] = func(ctx context.Context, args json.RawMessage) mcp.ToolResult {
			auth, ok := mcp.AuthFrom(ctx)
			if !ok || auth.TenantID != session.Cred.Tenant {
				return toolResult(nil, scope.Denied)
			}
			if len(args) == 0 {
				args = json.RawMessage(`{}`)
			}
			var fields map[string]json.RawMessage
			var req Request
			var dst any = &req
			if kind == "execute_query" || kind == "evaluate_rule" {
				dst = &req.Params
			}
			if json.Unmarshal(args, &fields) != nil || fields == nil || json.Unmarshal(args, dst) != nil {
				return toolResult(nil, scope.Invalid("参数错误"))
			}
			for key := range fields {
				if props[key] == nil {
					return toolResult(nil, scope.Invalid("未声明参数"))
				}
			}
			for _, key := range required {
				if fields[key] == nil {
					return toolResult(nil, scope.Invalid("缺少参数: "+key))
				}
			}
			req.Kind = kind
			req.Mode = "VALIDATE_ONLY"
			req.Object = tool.ID
			req.API = tool.ID
			req.Action = tool.ID
			req.Rule = tool.ID
			req.Link = tool.Link
			caller := *session
			caller.Cred.Tenant = auth.TenantID
			return toolResult(caller.Call(ctx, req))
		}
	}
	server.Registry().ReplaceDynamic(tools, handlers)
	return server, nil
}
func toolResult(value any, err error) mcp.ToolResult {
	if err != nil {
		var problem *scope.Error
		if errors.As(err, &problem) {
			value = problem
		} else {
			value = map[string]string{"errorCode": "OSDK_INTERNAL"}
		}
	}
	raw, _ := json.Marshal(value)
	return mcp.ToolResult{IsError: err != nil, Content: []mcp.ContentBlock{{Type: "text", Text: string(raw)}}}
}
