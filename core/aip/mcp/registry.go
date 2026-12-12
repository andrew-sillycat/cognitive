package mcp

import (
	"context"
	"encoding/json"
	"sort"
)

// Tool 是一个 MCP tool 定义。
// InputSchema 是 JSON Schema；按红线，绝不含 tenant_id 字段（AUTH-2 由 server 注入）。
type Tool struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	InputSchema json.RawMessage `json:"inputSchema"`
	// Annotations 标注副作用等元信息（如 destructive）。
	Annotations map[string]any `json:"annotations,omitempty"`
}

// ToolResult 是 tools/call 的返回。
// IsError 为 true 时 Content 承载错误说明（MCP 约定：工具级错误不走 JSON-RPC error）。
type ToolResult struct {
	Content []ContentBlock `json:"content"`
	IsError bool           `json:"isError,omitempty"`
}

// ContentBlock 是 MCP 内容块。当前只用 text；structured 放进 text 的 JSON。
type ContentBlock struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
}

// textResult 把任意值序列化成单个 text content 块。
func textResult(v any) ToolResult {
	b, err := json.Marshal(v)
	if err != nil {
		return ToolResult{Content: []ContentBlock{{Type: "text", Text: err.Error()}}, IsError: true}
	}
	return ToolResult{Content: []ContentBlock{{Type: "text", Text: string(b)}}}
}

func errResult(msg string) ToolResult {
	return ToolResult{Content: []ContentBlock{{Type: "text", Text: msg}}, IsError: true}
}

// ToolHandler 执行一个 tool。ctx 已注入 AuthContext（tenant 已解出）。
// args 是 tool 入参（不含 tenant_id）。
type ToolHandler func(ctx context.Context, args json.RawMessage) ToolResult

// Resource 是只读 MCP resource（自省类，如 meta-models）。
type Resource struct {
	URI         string `json:"uri"`
	Name        string `json:"name"`
	Description string `json:"description"`
	MIMEType    string `json:"mimeType,omitempty"`
}

// ResourceHandler 读取一个 resource。ctx 已注入 AuthContext。
type ResourceHandler func(ctx context.Context) (string, error)

// registration 内部登记一个 tool 及其处理器。
type registration struct {
	tool    Tool
	handler ToolHandler
}

type resourceReg struct {
	res     Resource
	handler ResourceHandler
}

// Registry 持有 tool 与 resource 的登记。
// 通用 tool 在 NewServer 时静态注册；model_pack 动态 tool 由 ReplaceDynamic 替换。
type Registry struct {
	static    map[string]registration // 通用 tool（所有 model_pack 都有）
	dynamic   map[string]registration // model_pack 动态 tool（随安装变）
	resources map[string]resourceReg
}

func newRegistry() *Registry {
	return &Registry{
		static:    map[string]registration{},
		dynamic:   map[string]registration{},
		resources: map[string]resourceReg{},
	}
}

func (reg *Registry) addStatic(t Tool, h ToolHandler) {
	reg.static[t.Name] = registration{tool: t, handler: h}
}

func (reg *Registry) addResource(res Resource, h ResourceHandler) {
	reg.resources[res.URI] = resourceReg{res: res, handler: h}
}

// ReplaceDynamic 用一组 model_pack 动态 tool 替换现有动态集合。
// 装/卸 model_pack 后调用；调用方随后应向 client 发 tools/list_changed 通知。
func (reg *Registry) ReplaceDynamic(tools []Tool, handlers map[string]ToolHandler) {
	next := map[string]registration{}
	for _, t := range tools {
		if h, ok := handlers[t.Name]; ok {
			next[t.Name] = registration{tool: t, handler: h}
		}
	}
	reg.dynamic = next
}

// lookup 找 tool 处理器，static 优先。
func (reg *Registry) lookup(name string) (registration, bool) {
	if r, ok := reg.static[name]; ok {
		return r, true
	}
	r, ok := reg.dynamic[name]
	return r, ok
}

// listTools 返回通用 + 动态的全部 tool 定义。
func (reg *Registry) listTools() []Tool {
	out := make([]Tool, 0, len(reg.static)+len(reg.dynamic))
	for _, r := range reg.static {
		out = append(out, r.tool)
	}
	for _, r := range reg.dynamic {
		out = append(out, r.tool)
	}
	return out
}

// Tools 返回当前通用 + 动态工具的稳定只读快照，供宿主做显式适配校验。
// 返回值不暴露 handler，调用方不能借此绕过 MCP 认证与 tools/call 门禁。
func (reg *Registry) Tools() []Tool {
	out := reg.listTools()
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func (reg *Registry) listResources() []Resource {
	out := make([]Resource, 0, len(reg.resources))
	for _, r := range reg.resources {
		out = append(out, r.res)
	}
	return out
}
