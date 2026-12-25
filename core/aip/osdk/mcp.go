package osdk

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"dintal.io/harvest/aip/mcp"
	"dintal.io/harvest/foundry/instances"
	scope "dintal.io/harvest/foundry/osdk"
	"github.com/andrew-sillycat/cognitive/core/ontology/oag"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
)

func (session *Session) MCP(appID, bearer string) (*mcp.Server, error) {
	if appID != session.App.ID || !session.Cred.Has("mcp:connect") || session.App.Status != "active" {
		return nil, scope.Denied
	}
	if !session.App.MCP {
		return nil, &scope.Error{Status: 404, Code: "OSDK_MCP_DISABLED", Message: "应用未启用 MCP"}
	}
	verifier := mcp.NewStaticTokenVerifier(bearer, session.Cred.Tenant, session.Cred.Subject)
	server := mcp.NewServer(mcp.ServerInfo{
		Name:         appID,
		Version:      "1.0",
		ModelDomain:  session.App.Domain,
		ModelVersion: session.Catalog.Version,
		Instructions: "Cognitive OSDK 受控本体与 OAG 认知图谱 MCP 网关：仅暴露本应用已授权对象、关系、证据与锁定契约函数。",
	}, verifier)
	tools := []mcp.Tool{}
	handlers := map[string]mcp.ToolHandler{}
	for _, tool := range session.Tools {
		if !session.Cred.Has(tool.Permission) {
			continue
		}
		if tool.Category == "oag_evidence" && !session.Cred.Has("objects:read") {
			continue
		}
		props := map[string]any{}
		required := []string{}
		kind := ""
		switch tool.Category {
		case "oag_schema":
			kind = "oag_schema"
			props["entity_type"] = map[string]string{
				"type":        "string",
				"description": "可选对象类型标识；留空返回当前应用获授的全部本体契约目录",
			}
		case "oag_object":
			kind = "oag_object"
			props["entity_type"] = map[string]string{
				"type":        "string",
				"description": "应用已获授的对象类型标识",
			}
			props["object_ids"] = map[string]any{
				"type":        "array",
				"items":       map[string]string{"type": "string"},
				"description": "可选对象主键 ID 列表",
			}
			props["text"] = map[string]string{
				"type":        "string",
				"description": "可选名称或属性值子串过滤",
			}
			props["limit"] = map[string]any{
				"type":        "integer",
				"minimum":     1,
				"maximum":     100,
				"description": "最大返回条数(1-100)",
			}
			required = append(required, "entity_type")
		case "oag_graph":
			kind = "oag_graph"
			props["query_type"] = map[string]any{
				"type":        "string",
				"enum":        []string{"neighborhood", "relation_lookup", "graph_traverse"},
				"description": "OAG 图查询模式（默认 neighborhood）",
			}
			props["object_ids"] = map[string]any{
				"type":        "array",
				"items":       map[string]string{"type": "string"},
				"description": "起点或锚点对象主键 ID 列表",
			}
			props["entity_types"] = map[string]any{
				"type":        "array",
				"items":       map[string]string{"type": "string"},
				"description": "可选起点对象类型过滤",
			}
			props["relation_types"] = map[string]any{
				"type":        "array",
				"items":       map[string]string{"type": "string"},
				"description": "可选关系类型过滤",
			}
			props["direction"] = map[string]any{
				"type":        "string",
				"enum":        []string{"out", "in", "both"},
				"description": "关系方向: out | in | both",
			}
			props["relation_filter"] = map[string]string{
				"type":        "string",
				"description": "可选对端对象类型过滤",
			}
			props["max_depth"] = map[string]any{
				"type":        "integer",
				"minimum":     1,
				"maximum":     6,
				"description": "多跳遍历最大深度",
			}
			props["limit"] = map[string]any{
				"type":        "integer",
				"minimum":     1,
				"maximum":     100,
				"description": "返回上限(1-100)",
			}
			props["include_evidence"] = map[string]string{
				"type":        "boolean",
				"description": "是否附带关系原件证据引用（需具备 evidence:read 权限）",
			}
			props["steps"] = map[string]any{
				"type":        "array",
				"items":       map[string]string{"type": "object"},
				"description": "多跳遍历步骤数组 [{step_id, direction, relation_type, target_type}]",
			}
		case "oag_evidence":
			kind = "oag_evidence"
			props["query_type"] = map[string]any{
				"type":        "string",
				"enum":        []string{"evidence_lookup", "explain"},
				"description": "原件证据溯源(evidence_lookup)或采信关系解释(explain)，默认 explain",
			}
			props["relation_ids"] = map[string]any{
				"type":        "array",
				"items":       map[string]string{"type": "string"},
				"description": "待溯源的关系实例 ID 列表",
			}
			props["object_ids"] = map[string]any{
				"type":        "array",
				"items":       map[string]string{"type": "string"},
				"description": "按主体/对象 ID 批量溯源其关联边的原件证据与缺证状态",
			}
			props["relation_types"] = map[string]any{
				"type":        "array",
				"items":       map[string]string{"type": "string"},
				"description": "配合 object_ids 使用的可选关系类型过滤",
			}
			props["direction"] = map[string]any{
				"type":        "string",
				"enum":        []string{"out", "in", "both"},
				"description": "配合 object_ids 使用的关系方向（默认 both）",
			}
			props["limit"] = map[string]any{
				"type":        "integer",
				"minimum":     1,
				"maximum":     100,
				"description": "最大返回条数(1-100)",
			}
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
		schemaObj := map[string]any{"type": "object", "additionalProperties": false, "properties": props}
		if len(required) > 0 {
			schemaObj["required"] = required
		}
		raw, _ := json.Marshal(schemaObj)
		tools = append(tools, mcp.Tool{Name: tool.Name, Description: tool.Description, InputSchema: raw, Annotations: map[string]any{"readOnlyHint": true}})
		toolCopy := tool
		kindCopy := kind
		propsCopy := props
		reqCopy := required
		handlers[tool.Name] = func(ctx context.Context, args json.RawMessage) mcp.ToolResult {
			auth, ok := mcp.AuthFrom(ctx)
			if !ok || auth.TenantID != session.Cred.Tenant {
				return toolResult(nil, scope.Denied)
			}
			if len(args) == 0 {
				args = json.RawMessage(`{}`)
			}
			var fields map[string]json.RawMessage
			if json.Unmarshal(args, &fields) != nil || fields == nil {
				return toolResult(nil, scope.Invalid("参数错误"))
			}
			for key := range fields {
				if propsCopy[key] == nil {
					return toolResult(nil, scope.Invalid("未声明参数"))
				}
			}
			for _, key := range reqCopy {
				if fields[key] == nil {
					return toolResult(nil, scope.Invalid("缺少参数: "+key))
				}
			}
			caller := *session
			caller.Cred.Tenant = auth.TenantID
			switch kindCopy {
			case "oag_schema":
				return toolResult(caller.callOAGSchema(args))
			case "oag_object":
				return toolResult(caller.callOAGObjects(ctx, args))
			case "oag_graph":
				return toolResult(caller.callOAGGraph(ctx, args))
			case "oag_evidence":
				return toolResult(caller.callOAGEvidence(ctx, args))
			}
			var req Request
			var dst any = &req
			if kindCopy == "execute_query" || kindCopy == "evaluate_rule" {
				dst = &req.Params
			}
			if json.Unmarshal(args, dst) != nil {
				return toolResult(nil, scope.Invalid("参数错误"))
			}
			req.Kind = kindCopy
			req.Mode = "VALIDATE_ONLY"
			req.Object = toolCopy.ID
			req.API = toolCopy.ID
			req.Action = toolCopy.ID
			req.Rule = toolCopy.ID
			req.Link = toolCopy.Link
			return toolResult(caller.Call(ctx, req))
		}
	}
	server.Registry().ReplaceDynamic(tools, handlers)
	return server, nil
}

func (session *Session) normalizeLinkNames(names []string) []string {
	if len(names) == 0 {
		return nil
	}
	out := make([]string, 0, len(names))
	for _, raw := range names {
		clean := strings.TrimSpace(raw)
		if clean == "" {
			continue
		}
		mapped := clean
		for _, lk := range session.Catalog.Links {
			if lk.Key == clean || lk.Forward == clean {
				mapped = lk.Key
				break
			}
		}
		if !slices.Contains(out, mapped) {
			out = append(out, mapped)
		}
	}
	return out
}

func (session *Session) callOAGSchema(raw json.RawMessage) (any, error) {
	if !session.Cred.Has("objects:read") {
		return nil, scope.Denied
	}
	var payload struct {
		EntityType string `json:"entity_type"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, scope.Invalid("参数错误")
	}
	et := strings.TrimSpace(payload.EntityType)
	if et == "" {
		return map[string]any{
			"data_scope": oag.DataScope{Origin: oag.OriginCentral, Range: oag.RangeApplication},
			"metadata":   session.Metadata(),
		}, nil
	}
	for _, obj := range session.Catalog.Objects {
		if obj.Key == et {
			items := make([]oag.SchemaItem, 0, len(obj.Properties))
			for _, p := range obj.Properties {
				items = append(items, oag.SchemaItem{
					Name:  p.Key,
					Alias: cmp.Or(p.Name, p.Key),
					Type:  p.Type,
					Extra: map[string]any{"required": p.Required},
				})
			}
			return &oag.OAGQueryResult{
				DataScope: oag.DataScope{Origin: oag.OriginCentral, Range: oag.RangeApplication},
				Schema: &oag.SchemaResult{
					Concept: "Features",
					Answer:  fmt.Sprintf("%s (%s): 授权暴露 %d 项对象特征", obj.Name, obj.Key, len(items)),
					Items:   items,
					Source:  "osdk_application_catalog",
				},
			}, nil
		}
	}
	return nil, scope.Denied
}

func (session *Session) callOAGObjects(ctx context.Context, raw json.RawMessage) (any, error) {
	var payload struct {
		EntityType string   `json:"entity_type"`
		ObjectIDs  []string `json:"object_ids"`
		Text       string   `json:"text"`
		Limit      int      `json:"limit"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, scope.Invalid("参数错误")
	}
	et := strings.TrimSpace(payload.EntityType)
	if !session.Cred.Has("objects:read") || !slices.Contains(session.App.Objects, et) {
		return nil, scope.Denied
	}
	limit := payload.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		return nil, scope.Invalid("limit 应为 1 到 100")
	}
	var objects []oag.BusinessObjectView
	partial := false
	kw := strings.ToLower(strings.TrimSpace(payload.Text))
	var idSet map[string]bool
	if len(payload.ObjectIDs) > 0 {
		idSet = make(map[string]bool, len(payload.ObjectIDs))
		for _, id := range payload.ObjectIDs {
			if strings.TrimSpace(id) != "" {
				idSet[strings.TrimSpace(id)] = true
			}
		}
	}
	after := ""
	const pageChunk = 100
	for pages := range 5 {
		chunkLimit := min(101, limit+1)
		if kw != "" || idSet != nil {
			chunkLimit = pageChunk + 1
		}
		rows, err := session.read(ctx, instances.Selection{Types: []string{et}, After: after, Limit: chunkLimit})
		if err != nil {
			return nil, err
		}
		hasMoreInDB := len(rows) == chunkLimit
		scanRows := rows
		if hasMoreInDB && chunkLimit == pageChunk+1 {
			scanRows = rows[:pageChunk]
		}
		for _, r := range scanRows {
			if idSet != nil && !idSet[r.ID] {
				continue
			}
			if kw != "" {
				matched := strings.Contains(strings.ToLower(r.ID), kw)
				if !matched {
					for _, v := range r.Properties {
						if strings.Contains(strings.ToLower(fmt.Sprint(v)), kw) {
							matched = true
							break
						}
					}
				}
				if !matched {
					continue
				}
			}
			if len(objects) >= limit {
				partial = true
				break
			}
			label := ""
			for _, lk := range []string{"legal_name", "masked_name", "name"} {
				if s, ok := r.Properties[lk].(string); ok && strings.TrimSpace(s) != "" {
					label = strings.TrimSpace(s)
					break
				}
			}
			objects = append(objects, oag.BusinessObjectView{
				ObjectID:       r.ID,
				ObjectType:     r.Type,
				Label:          cmp.Or(label, r.ID),
				Layer:          "L3_INSTANCE",
				LifecycleState: registry.LifecycleActive,
				PrimaryProps:   r.Properties,
			})
		}
		if partial || !hasMoreInDB || len(scanRows) == 0 {
			break
		}
		if pages == 4 {
			partial = true
			break
		}
		after = scanRows[len(scanRows)-1].ID
	}
	res := &oag.OAGQueryResult{
		DataScope: oag.DataScope{Origin: oag.OriginCentral, Range: oag.RangeApplication},
		Objects:   objects,
		Partial:   partial,
	}
	if partial {
		res.Warnings = []oag.Warning{{Code: "objects_truncated", Message: "object query reached application limit"}}
	}
	return res, nil
}

func (session *Session) callOAGGraph(ctx context.Context, raw json.RawMessage) (any, error) {
	var payload struct {
		QueryType       string              `json:"query_type"`
		ObjectIDs       []string            `json:"object_ids"`
		EntityTypes     []string            `json:"entity_types"`
		RelationTypes   []string            `json:"relation_types"`
		Direction       string              `json:"direction"`
		RelationFilter  string              `json:"relation_filter"`
		MaxDepth        int                 `json:"max_depth"`
		Limit           int                 `json:"limit"`
		IncludeEvidence bool                `json:"include_evidence"`
		Steps           []oag.TraversalStep `json:"steps"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, scope.Invalid("参数错误")
	}
	qt := oag.QueryType(strings.TrimSpace(payload.QueryType))
	if qt == "" {
		if len(payload.Steps) > 0 {
			qt = oag.QueryGraphTraverse
		} else {
			qt = oag.QueryNeighborhood
		}
	}
	if qt != oag.QueryNeighborhood && qt != oag.QueryRelationLookup && qt != oag.QueryGraphTraverse {
		return nil, scope.Invalid("不支持的 OAG 图查询类型")
	}
	relTypes := session.normalizeLinkNames(payload.RelationTypes)
	var plan *oag.TraversalPlan
	if qt == oag.QueryGraphTraverse {
		steps := slices.Clone(payload.Steps)
		if len(steps) == 0 {
			depth := max(1, min(cmp.Or(payload.MaxDepth, 2), 4))
			stepRel := ""
			if len(relTypes) == 1 {
				stepRel = relTypes[0]
			}
			for i := range depth {
				steps = append(steps, oag.TraversalStep{
					StepID:       fmt.Sprintf("hop_%d", i+1),
					Direction:    cmp.Or(strings.TrimSpace(payload.Direction), "both"),
					RelationType: stepRel,
					TargetType:   strings.TrimSpace(payload.RelationFilter),
				})
			}
		} else {
			for i := range steps {
				if steps[i].StepID == "" {
					steps[i].StepID = fmt.Sprintf("hop_%d", i+1)
				}
				if steps[i].Direction == "" {
					steps[i].Direction = cmp.Or(strings.TrimSpace(payload.Direction), "out")
				}
				if norm := session.normalizeLinkNames([]string{steps[i].RelationType}); len(norm) == 1 {
					steps[i].RelationType = norm[0]
				}
			}
		}
		var seedType string
		if len(payload.EntityTypes) > 0 {
			seedType = strings.TrimSpace(payload.EntityTypes[0])
		}
		plan = &oag.TraversalPlan{
			Seeds: []oag.TraversalSeed{{
				EntityType: seedType,
				ObjectIDs:  payload.ObjectIDs,
			}},
			Steps: steps,
		}
	}
	oagReq := oag.QueryRequest{
		QueryType: qt,
		Target: oag.Target{
			ObjectIDs:     payload.ObjectIDs,
			EntityTypes:   payload.EntityTypes,
			RelationTypes: relTypes,
			Direction:     strings.TrimSpace(payload.Direction),
		},
		Constraints: oag.Constraints{
			MaxDepth:       payload.MaxDepth,
			Limit:          payload.Limit,
			RelationFilter: strings.TrimSpace(payload.RelationFilter),
		},
		Output: oag.Output{
			IncludeEvidence: payload.IncludeEvidence,
		},
		Traversal: plan,
	}
	return session.Call(ctx, Request{Kind: "graph_query", Graph: &oagReq})
}

func (session *Session) callOAGEvidence(ctx context.Context, raw json.RawMessage) (any, error) {
	var payload struct {
		QueryType     string   `json:"query_type"`
		RelationIDs   []string `json:"relation_ids"`
		ObjectIDs     []string `json:"object_ids"`
		RelationTypes []string `json:"relation_types"`
		Direction     string   `json:"direction"`
		Limit         int      `json:"limit"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, scope.Invalid("参数错误")
	}
	if len(payload.RelationIDs) == 0 && len(payload.ObjectIDs) == 0 {
		return nil, scope.Invalid("请提供 relation_ids 或 object_ids")
	}
	qt := oag.QueryType(strings.TrimSpace(payload.QueryType))
	if qt == "" {
		qt = oag.QueryExplain
	}
	if qt != oag.QueryEvidenceLookup && qt != oag.QueryExplain {
		return nil, scope.Invalid("不支持的 OAG 证据查询类型")
	}
	includeExplain := qt == oag.QueryExplain
	effectiveQT := qt
	if len(payload.RelationIDs) == 0 {
		effectiveQT = oag.QueryRelationLookup
	}
	oagReq := oag.QueryRequest{
		QueryType: effectiveQT,
		Target: oag.Target{
			RelationIDs:   payload.RelationIDs,
			ObjectIDs:     payload.ObjectIDs,
			RelationTypes: session.normalizeLinkNames(payload.RelationTypes),
			Direction:     cmp.Or(strings.TrimSpace(payload.Direction), "both"),
		},
		Constraints: oag.Constraints{
			Limit: payload.Limit,
		},
		Output: oag.Output{
			IncludeEvidence:    true,
			IncludeExplanation: includeExplain,
		},
	}
	return session.Call(ctx, Request{Kind: "graph_query", Graph: &oagReq})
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
