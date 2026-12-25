package transport

import (
	"cmp"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"mime"
	"net"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"dintal.io/harvest/aip/copilot"
	"dintal.io/harvest/aip/dshbridge"
	"dintal.io/harvest/aip/dshcompiler"
	aipfunction "dintal.io/harvest/aip/function"
	"dintal.io/harvest/aip/mcp"
	"dintal.io/harvest/foundry/functions"
	"dintal.io/harvest/foundry/graphreasoning"
	foundryoag "dintal.io/harvest/foundry/oag"
	"dintal.io/harvest/foundry/ontologydesign"
	scope "dintal.io/harvest/foundry/osdk"
	"dintal.io/harvest/foundry/sceneview"
	"dintal.io/harvest/platform/authn"
	"github.com/andrew-sillycat/cognitive/core/ontology/oag"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	graphpolicy "github.com/andrew-sillycat/cognitive/core/ontology/store/graph"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase"
)

type dshCallerIdentity struct {
	Owner      string
	Realm      string
	Tenant     string
	DataTenant string
	Org        string
	User       string
	Namespace  string
	GraphScope graphreasoning.Scope
}

type dshProposedActionCard struct {
	ActionID              string         `json:"action_id"`
	ActionName            string         `json:"action_name"`
	TargetEntity          string         `json:"target_entity,omitempty"`
	PrimaryKey            string         `json:"primary_key,omitempty"`
	Mode                  string         `json:"mode"`
	RequiresHumanApproval bool           `json:"requires_human_approval"`
	CanAutoSubmit         bool           `json:"can_auto_submit"`
	GateSummary           string         `json:"gate_summary,omitempty"`
	Parameters            map[string]any `json:"parameters,omitempty"`
}

type dshTurnCollector struct {
	mu               sync.Mutex
	preview          *copilot.GraphPreview
	scene            *copilot.SceneReport
	proposedActions  []dshProposedActionCard
	blueprintItems   []ontologydesign.BlueprintDiagnosticItem
	critiqueItems    []ontologydesign.SolutionCritiqueItem
	blueprintRev     int
	blueprintSummary string
}

type dshEphemeralGrant struct {
	Token     string
	ExpiresAt time.Time
	Caller    dshCallerIdentity
	GraphPage *copilot.GraphPage
	Collector *dshTurnCollector
}

type dshAgentTurn struct {
	ID                string                                   `json:"id"`
	Message           string                                   `json:"message"`
	Answer            string                                   `json:"answer"`
	Reasoning         string                                   `json:"reasoning,omitempty"`
	Runtime           string                                   `json:"runtime"`
	Engine            string                                   `json:"engine"`
	TurnMode          string                                   `json:"turn_mode"` // "dsh_agent_loop" | "dsh_mcp_direct"
	ModelRef          string                                   `json:"model_ref,omitempty"`
	TurnEndKind       string                                   `json:"turn_end_kind"`
	StepCount         int                                      `json:"step_count"`
	PageContext       string                                   `json:"page_context,omitempty"`
	Context           *copilot.Reference                       `json:"context,omitempty"`
	OntologyDomain    string                                   `json:"ontology_domain,omitempty"`
	OntologyVersion   string                                   `json:"ontology_version,omitempty"`
	ActivatedSkills   []string                                 `json:"activated_skills,omitempty"`
	MountedMCPCount   int                                      `json:"mounted_mcp_count"`
	Trajectory        []dshbridge.TrajectoryStep               `json:"trajectory"`
	ProposedActions   []dshProposedActionCard                  `json:"proposed_actions,omitempty"`
	Scene             *copilot.SceneReport                     `json:"scene,omitempty"`
	BlueprintItems    []ontologydesign.BlueprintDiagnosticItem `json:"blueprint_items,omitempty"`
	CritiqueItems     []ontologydesign.SolutionCritiqueItem    `json:"critique_items,omitempty"`
	BlueprintRevision int                                      `json:"blueprint_revision,omitempty"`
	Usage             dshbridge.TokenUsage                     `json:"usage"`
	DurationMS        int64                                    `json:"duration_ms"`
	CreatedAt         time.Time                                `json:"created_at"`
}

type dshAgentSessionSummary struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	ModelRef  string    `json:"model_ref,omitempty"`
	TurnCount int       `json:"turn_count"`
	UpdatedAt time.Time `json:"updated_at"`
}

type dshAgentConversation struct {
	Preview *copilot.GraphPreview `json:"preview,omitempty"`
	dshAgentSessionSummary
	Turns []dshAgentTurn `json:"turns"`
}

type dshRuntimeHub struct {
	mu             sync.Mutex
	grants         map[string]*dshEphemeralGrant
	sessions       map[string]map[string]*dshAgentConversation // owner -> sessionId -> convo
	dbInitDone     bool
	internalMCPURL string
	internalSrv    *http.Server
}

func newDSHRuntimeHub() *dshRuntimeHub {
	return &dshRuntimeHub{
		grants:   map[string]*dshEphemeralGrant{},
		sessions: map[string]map[string]*dshAgentConversation{},
	}
}

func (s *server) ensureDSHHub() *dshRuntimeHub {
	s.dshOnce.Do(func() {
		s.dshHub = newDSHRuntimeHub()
	})
	return s.dshHub
}

func (s *server) ensureInternalLoopbackMCP() (string, error) {
	hub := s.ensureDSHHub()
	hub.mu.Lock()
	defer hub.mu.Unlock()
	if hub.internalMCPURL != "" {
		return hub.internalMCPURL, nil
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/mcp", s.handleDSHMCP)
	srv := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		_ = srv.Serve(ln)
	}()
	hub.internalSrv = srv
	hub.internalMCPURL = "http://" + ln.Addr().String() + "/mcp"
	return hub.internalMCPURL, nil
}

func (s *server) mintDSHGrant(caller dshCallerIdentity, graphPage *copilot.GraphPage) *dshEphemeralGrant {
	hub := s.ensureDSHHub()
	var raw [24]byte
	_, _ = rand.Read(raw[:])
	tok := "dshgrant_" + hex.EncodeToString(raw[:])
	grant := &dshEphemeralGrant{
		Token:     tok,
		ExpiresAt: time.Now().Add(4 * time.Minute),
		Caller:    caller,
		GraphPage: graphPage,
		Collector: &dshTurnCollector{},
	}
	hub.mu.Lock()
	now := time.Now()
	for k, g := range hub.grants {
		if now.After(g.ExpiresAt) {
			delete(hub.grants, k)
		}
	}
	hub.grants[tok] = grant
	hub.mu.Unlock()
	return grant
}

func (s *server) revokeDSHGrant(token string) {
	hub := s.ensureDSHHub()
	hub.mu.Lock()
	delete(hub.grants, token)
	hub.mu.Unlock()
}

func (s *server) lookupDSHGrant(token string) (*dshEphemeralGrant, bool) {
	hub := s.ensureDSHHub()
	hub.mu.Lock()
	defer hub.mu.Unlock()
	g, ok := hub.grants[token]
	if !ok || time.Now().After(g.ExpiresAt) {
		if ok {
			delete(hub.grants, token)
		}
		return nil, false
	}
	return g, true
}

func (s *server) resolveDSHCaller(w http.ResponseWriter, r *http.Request) (dshCallerIdentity, bool) {
	fail := func(status int, code, message string) {
		writeJSONStatus(w, status, map[string]string{"code": code, "message": message})
	}
	ctx := r.Context()
	tenant := strings.TrimSpace(TenantID(ctx))
	org := strings.TrimSpace(OrgID(ctx))
	user := strings.TrimSpace(UserID(ctx))
	realm := "bridge"
	if _, ok := authn.PrincipalFromContext(ctx); ok {
		realm = "oidc"
	} else if tenant == "" && org == "" && user == "" {
		if id, ok := s.localDemoID(w, r); ok {
			realm, tenant, org, user = "demo", "local-demo:"+id, "demo", "demo:"+id
		}
	}
	if tenant == "" || org == "" || user == "" {
		fail(401, "identity_required", "请登录后使用 DeepSeek Harness 本体智能体。")
		return dshCallerIdentity{}, false
	}
	if !hasFactoryPermission(r, "factory:read") {
		fail(403, "forbidden", "当前账号没有本体读取权限。")
		return dshCallerIdentity{}, false
	}
	if realm == "demo" && !localCopilotRequest(r) {
		fail(403, "local_only", "请从本机的 Cognitive 页面使用本体智能体。")
		return dshCallerIdentity{}, false
	}

	ns, problem, code := resolveGroupNamespace(r)
	if problem != "" {
		if realm == "demo" {
			ns = "global"
		} else {
			fail(code, "invalid_namespace", problem)
			return dshCallerIdentity{}, false
		}
	}

	sc := sceneview.Scope{Tenant: tenant, Org: org, User: user}
	if realm == "demo" {
		sc.DemoTenant = cmp.Or(s.deps.OSDKDemoTenant, s.deps.PilotTenant)
	}
	gScope := objectScope(sc)
	dataTenant := gScope.DataTenant
	if dataTenant == "" {
		dataTenant = cmp.Or(s.deps.OSDKDemoTenant, s.deps.PilotTenant, tenant)
	}

	identityBytes, _ := json.Marshal([]string{realm, tenant, org, user})
	sum := sha256.Sum256(identityBytes)

	return dshCallerIdentity{
		Owner:      hex.EncodeToString(sum[:]),
		Realm:      realm,
		Tenant:     tenant,
		DataTenant: dataTenant,
		Org:        org,
		User:       user,
		Namespace:  ns,
		GraphScope: gScope,
	}, true
}

type dshGrantVerifier struct {
	srv *server
}

func (v dshGrantVerifier) Verify(_ context.Context, bearer string) (mcp.AuthContext, error) {
	grant, ok := v.srv.lookupDSHGrant(strings.TrimSpace(bearer))
	if !ok {
		return mcp.AuthContext{}, errors.New("invalid or expired DSH MCP session grant")
	}
	return mcp.AuthContext{
		TenantID: grant.Caller.DataTenant,
		Subject:  grant.Caller.User,
	}, nil
}

// handleDSHMCP serves the governed Streamable-HTTP MCP JSON-RPC 2.0 endpoint
// consumed by DeepSeek Harness (`@deepseek-ai/dsh`).
func (s *server) handleDSHMCP(w http.ResponseWriter, r *http.Request) {
	var activeGrant *dshEphemeralGrant
	if fields := strings.Fields(r.Header.Get("Authorization")); len(fields) == 2 && strings.EqualFold(fields[0], "Bearer") {
		if g, ok := s.lookupDSHGrant(fields[1]); ok {
			activeGrant = g
		}
	}
	mcpSrv := s.buildOntologyHarnessMCPServer(r.Context(), activeGrant)
	mcpSrv.ServeHTTP(w, r)
}

type dshMcpToolSummary struct {
	Name        string `json:"name"`
	DSHToolName string `json:"dsh_tool_name"`
	Category    string `json:"category"`
	Description string `json:"description"`
	ReadOnly    bool   `json:"read_only"`
}

func (s *server) currentOntologyIdentity() (string, string) {
	if s.deps.Snapshot != nil && s.deps.Snapshot.CurrentModel() != nil {
		m := s.deps.Snapshot.CurrentModel()
		return cmp.Or(m.Domain, s.deps.ModelDomain, "cognitive_ontology"), cmp.Or(m.Version, s.deps.ModelVersion, "1.0.0")
	}
	return cmp.Or(s.deps.ModelDomain, "cognitive_ontology"), cmp.Or(s.deps.ModelVersion, "1.0.0")
}

func (s *server) compileWorkspaceSkillBundles(ctx context.Context, ns, mcpURL string) ([]dshcompiler.DSHSkillBundle, []dshbridge.CompiledSkillPack) {
	if s.deps.Skills == nil || s.deps.Functions == nil {
		return nil, nil
	}
	domain, ontoVer := s.currentOntologyIdentity()
	defs, err := s.deps.Skills.List(ctx, ns)
	if err != nil {
		return nil, nil
	}
	var bundles []dshcompiler.DSHSkillBundle
	var packs []dshbridge.CompiledSkillPack
	for _, sk := range defs {
		if sk.FunctionPin.FunctionID == "" {
			continue
		}
		fnVer := strings.TrimSpace(sk.FunctionPin.FunctionVersion)
		var fn *functions.Definition
		if fnVer != "" {
			fn, _ = s.deps.Functions.Get(ctx, ns, sk.FunctionPin.FunctionID, fnVer)
		}
		if fn == nil {
			if allFns, lErr := s.deps.Functions.List(ctx, ns); lErr == nil {
				for i := range allFns {
					if allFns[i].Spec.ID == sk.FunctionPin.FunctionID {
						fn = &allFns[i]
						break
					}
				}
			}
		}
		if fn == nil {
			continue
		}
		b, cErr := dshcompiler.CompileSkillBundle(dshcompiler.SkillCompileInput{
			OntologyDomain:  domain,
			OntologyVersion: ontoVer,
			MCPEndpointURL:  mcpURL,
			AppID:           "cognitive-ontology-dsh",
			Skill:           sk,
			BoundFunction:   *fn,
		})
		if cErr != nil || b == nil {
			continue
		}
		bundles = append(bundles, *b)
		packs = append(packs, dshbridge.CompiledSkillPack{
			SkillID:      sk.ID,
			DSHSkillName: b.DSHSkillName,
			SkillMD:      b.SkillMarkdown,
			BundleDigest: b.BundleDigest,
		})
	}
	return bundles, packs
}

func (s *server) buildOntologyHarnessMCPServer(ctx context.Context, grant *dshEphemeralGrant) *mcp.Server {
	domain, ontoVer := s.currentOntologyIdentity()
	srv := mcp.NewServer(mcp.ServerInfo{
		Name:         "cognitive-ontology-mcp",
		Version:      ontoVer,
		ModelDomain:  domain,
		ModelVersion: ontoVer,
		Instructions: "Cognitive 本体平台 OAG 认知访问图谱与契约执行 MCP 服务：本体定义、活跃实例、多跳图谱遍历及双线原件证据均通过 oag_* 工具提供；所有金额以分(money_fen)存储、比率以基点(rate_bps)存储；零公式副本、零数据库直写，候选行动仅生成人工审批提案。",
	}, dshGrantVerifier{srv: s})

	var tools []mcp.Tool
	handlers := map[string]mcp.ToolHandler{}
	ns := "global"
	if grant != nil && grant.Caller.Namespace != "" {
		ns = grant.Caller.Namespace
	}

	addTool := func(name, desc string, schemaJSON string, fn func(context.Context, map[string]any) (any, error)) {
		tools = append(tools, mcp.Tool{
			Name:        name,
			Description: desc,
			InputSchema: json.RawMessage(schemaJSON),
			Annotations: map[string]any{"readOnlyHint": true},
		})
		handlers[name] = func(callCtx context.Context, raw json.RawMessage) mcp.ToolResult {
			if _, ok := mcp.AuthFrom(callCtx); !ok || grant == nil {
				return dshMCPResult(nil, errors.New("unauthenticated MCP session"))
			}
			args := map[string]any{}
			if len(raw) > 0 && string(raw) != "null" {
				if err := json.Unmarshal(raw, &args); err != nil {
					return dshMCPResult(nil, fmt.Errorf("invalid arguments JSON: %w", err))
				}
			}
			// AUTH-2: strictly drop any caller-supplied tenant_id / actor_kind
			delete(args, "tenant_id")
			delete(args, "actor_kind")
			val, err := fn(callCtx, args)
			return dshMCPResult(val, err)
		}
	}

	// 1. oag_schema_query (OAG TBox & Ontology Contract Plane)
	addTool(
		"oag_schema_query",
		"通过 OAG 认知访问图谱查询当前本体 Schema 元模型、实体对象特征与存储绑定，以及五层可执行契约定义（meta_concept 支持 Overview | EntityTypes | Relations | Features | BoundMappings | StorageBindings；传 entity_type 查单实体特征表；传 contract_kind 查 entity|relation|interface|struct|rule|function|action|skill|journey 详细契约）。",
		`{"type":"object","properties":{"query_type":{"type":"string","enum":["schema_meta","schema_lookup"],"description":"OAG Schema 查询类型（默认自动识别）"},"meta_concept":{"type":"string","description":"元本体概念: Overview | EntityTypes | Relations | Features | BoundMappings | StorageBindings"},"entity_type":{"type":"string","description":"指定实体类型 Key（如 Organization, NaturalPerson, CreditFacility, CollateralAsset, BusinessContract）执行 OAG schema_lookup"},"contract_kind":{"type":"string","description":"可选契约分类: entity | relation | interface | struct | rule | function | action | skill | journey"},"contract_id":{"type":"string","description":"配合 contract_kind 使用的可选契约 Key 或 ID"}}}`,
		func(callCtx context.Context, args map[string]any) (any, error) {
			return s.dshToolOAGSchemaQuery(callCtx, grant, args)
		},
	)

	// 2. oag_object_query (OAG ABox Scoped Active Instance & Federated Feature Plane)
	addTool(
		"oag_object_query",
		"通过 OAG 认知访问图谱在当前租户 agent_default 权限域检索已生效(active)本体对象实例与特征（例如传 text='青川制造' 检索唯一主体 ID 如 ORG-A，或传 object_ids=['ORG-A','FIN-A'] 精确读取属性特征，支持 entity_types 与 filters 过滤）。",
		`{"type":"object","properties":{"query_type":{"type":"string","enum":["object_search","object_lookup"],"description":"OAG 对象查询模式（传 object_ids 且无 text 时默认 object_lookup，否则 object_search）"},"entity_types":{"type":"array","items":{"type":"string"},"description":"可选实体类型列表，如 [\"Organization\"] 或 [\"CollateralAsset\"]"},"object_ids":{"type":"array","items":{"type":"string"},"description":"可选对象唯一主键 ID 列表，如 [\"ORG-A\",\"FIN-A\"]"},"text":{"type":"string","description":"可选关键字检索词（匹配名称、信用代码或内联特征）"},"filters":{"type":"object","description":"可选属性精确过滤键值对象"},"limit":{"type":"integer","description":"最大返回条数(1-100，默认 20)"},"include_query_plan":{"type":"boolean","description":"是否返回 OAG 联邦特征执行计划"}}}`,
		func(callCtx context.Context, args map[string]any) (any, error) {
			return s.dshToolOAGObjectQuery(callCtx, grant, args)
		},
	)

	// 3. oag_graph_traverse (OAG Multi-Hop Graph Traversal & Exact Measures Plane)
	addTool(
		"oag_graph_traverse",
		"通过 OAG 认知访问图谱执行邻居关系查询(neighborhood)、关系检索(relation_lookup)或声明式多跳图谱穿透(graph_traverse)，自动保留分/基点精确整数字符串(exact_properties)与边级缺证标记(evidence_missing)。",
		`{"type":"object","properties":{"query_type":{"type":"string","enum":["neighborhood","relation_lookup","graph_traverse"],"description":"OAG 图查询类型（传 steps 时自动使用 graph_traverse，否则默认 neighborhood）"},"object_ids":{"type":"array","items":{"type":"string"},"description":"起点或锚点主体 ID（或唯一名称，如 [\"ORG-A\"] 或 [\"青川制造\"]）"},"entity_types":{"type":"array","items":{"type":"string"},"description":"可选起点实体类型约束"},"relation_types":{"type":"array","items":{"type":"string"},"description":"可选关系类型过滤，如 [\"actual_control\",\"equity_ownership\",\"external_guarantee\",\"credit_obligation\",\"facility_mitigation\"]"},"direction":{"type":"string","enum":["out","in","both"],"description":"关系方向: out | in | both（默认 both）"},"relation_filter":{"type":"string","description":"可选对端目标实体类型过滤"},"max_depth":{"type":"integer","description":"遍历最大跳数(1-6，默认 2)"},"limit":{"type":"integer","description":"最大返回边/路径数(1-100，默认 30)"},"include_evidence":{"type":"boolean","description":"是否同时附带每条关系的原件证据摘要与缺证告警（默认 true）"},"steps":{"type":"array","items":{"type":"object"},"description":"多跳遍历步骤数组，每步形如 {\"step_id\":\"hop1\",\"direction\":\"out\",\"relation_type\":\"external_guarantee\",\"target_type\":\"Organization\"}"}}}`,
		func(callCtx context.Context, args map[string]any) (any, error) {
			return s.dshToolOAGGraphTraverse(callCtx, grant, args)
		},
	)

	// 4. oag_evidence_explain (OAG Dual-Line Original Document Provenance & Completeness Plane)
	addTool(
		"oag_evidence_explain",
		"通过 OAG 认知访问图谱执行双线原件证据溯源(evidence_lookup)与采信关系解释(explain)，返回关系绑定的原件编号(document_id)、页码段落定位(locator)、采信解释及缺证告警(relation_evidence_missing)。支持直接按 relation_ids 或按主体 object_ids 溯源。",
		`{"type":"object","properties":{"query_type":{"type":"string","enum":["explain","evidence_lookup"],"description":"证据解释(explain)或原件定位(evidence_lookup)，默认 explain"},"relation_ids":{"type":"array","items":{"type":"string"},"description":"可选关系实例 ID 列表"},"object_ids":{"type":"array","items":{"type":"string"},"description":"可选主体/对象 ID（或唯一名称，如 [\"ORG-A\"] 或 [\"青川制造\"]），批量溯源其关联关系的原件证据"},"relation_types":{"type":"array","items":{"type":"string"},"description":"配合 object_ids 使用的可选关系类型过滤"},"direction":{"type":"string","enum":["out","in","both"],"description":"配合 object_ids 使用的方向（默认 both）"},"limit":{"type":"integer","description":"最大返回条数(1-100，默认 30)"}}}`,
		func(callCtx context.Context, args map[string]any) (any, error) {
			return s.dshToolOAGEvidenceExplain(callCtx, grant, args)
		},
	)

	// 5. audit_ontology_governance
	addTool(
		"audit_ontology_governance",
		"执行本体跨层契约与治理合规审计（检查多态接口字段类型对齐、实体主键与规则覆盖盲区、L3 行动人工审批与前置门禁、函数与技能版本锁定齐套性）。",
		`{"type":"object","properties":{"focus":{"type":"string","description":"审计焦点: all | interfaces | rules | actions | functions | skills"}}}`,
		func(callCtx context.Context, args map[string]any) (any, error) {
			focus, _ := args["focus"].(string)
			return s.dshToolAuditGovernance(callCtx, grant, strings.TrimSpace(focus))
		},
	)

	// 6. query_graph_reasoning (Canvas Sync & Cycle/Shortest-Path Helper for Graph Explore Workbench)
	addTool(
		"query_graph_reasoning",
		"执行关系探索画布联动分析（mode: paths 查找两主体间最短关联路径 | expand 展开画布邻居 | penetrate 股权实控穿透 | cycles 担保/资金闭环检测），在关系探索页调用时自动同步高亮前端画布。",
		`{"type":"object","properties":{"mode":{"type":"string","description":"查询模式: paths | expand | penetrate | cycles"},"objects":{"type":"array","items":{"type":"string"},"description":"参与对象名称或唯一 ID（paths 传 [起点, 终点]，expand/penetrate 传 [目标主体]，cycles 可留空查全图）"},"maxHops":{"type":"integer","description":"最大跳数(1-6)"}},"required":["mode"]}`,
		func(callCtx context.Context, args map[string]any) (any, error) {
			mode, _ := args["mode"].(string)
			objs := stringSliceFromAny(args["objects"])
			hops := intFromAny(args["maxHops"], 4)
			return s.dshToolQueryGraph(callCtx, grant, strings.TrimSpace(mode), objs, hops)
		},
	)

	// 7. inspect_scene_record
	addTool(
		"inspect_scene_record",
		"核对已发布场景视图（SceneView）中指定业务记录的已核实字段、证据锚点与确定性规则提示。",
		`{"type":"object","properties":{"viewId":{"type":"string","description":"场景视图 ID"},"base":{"type":"string","description":"本体基线标识"},"revision":{"type":"integer","description":"已发布修订号"},"recordId":{"type":"string","description":"业务记录主键 ID"},"perspective":{"type":"string","description":"可选视角标识"}},"required":["viewId","base","revision","recordId"]}`,
		func(callCtx context.Context, args map[string]any) (any, error) {
			viewID, _ := args["viewId"].(string)
			base, _ := args["base"].(string)
			rev := intFromAny(args["revision"], 0)
			recID, _ := args["recordId"].(string)
			persp, _ := args["perspective"].(string)
			return s.dshToolInspectSceneRecord(callCtx, grant, viewID, base, rev, recID, persp)
		},
	)

	// 8. diagnose_solution_blueprint
	addTool(
		"diagnose_solution_blueprint",
		"对方案设计器中的业务蓝图执行只读确定性供数缺口诊断（mode=diagnose / KB02）或全栈架构就绪度评审（mode=critique / KB03），严禁自动绑表或自动发布。",
		`{"type":"object","properties":{"blueprintId":{"type":"string","description":"蓝图 ID（留空则自动选取当前首个蓝图）"},"mode":{"type":"string","description":"diagnose（供数缺口诊断）或 critique（AIP Critic 全栈架构评审）"}}}`,
		func(callCtx context.Context, args map[string]any) (any, error) {
			bpID, _ := args["blueprintId"].(string)
			mode, _ := args["mode"].(string)
			return s.dshToolDiagnoseBlueprint(callCtx, grant, strings.TrimSpace(bpID), strings.TrimSpace(mode))
		},
	)

	// 9. Dynamic Pinned Function Tools: query_<function_id>
	if s.deps.Functions != nil {
		if fnList, err := s.deps.Functions.List(ctx, ns); err == nil {
			seenFn := map[string]bool{}
			for _, fnDef := range fnList {
				fnID := strings.TrimSpace(fnDef.Spec.ID)
				if fnID == "" || seenFn[fnID] || !scope.Ready(fnDef) {
					continue
				}
				seenFn[fnID] = true
				defCopy := fnDef
				toolName := "query_" + fnID
				props := map[string]any{}
				var reqFields []string
				for _, port := range defCopy.Spec.Inputs {
					if port.Name == "tenant_id" || port.Name == "actor_kind" {
						continue
					}
					jType := jsonTypeForOntologyPort(port.Type)
					pDesc := fmt.Sprintf("参数 %s (本体类型: %s)", port.Name, port.Type)
					if strings.Contains(port.Name, "subject") {
						pDesc += "；请传入唯一主体 ID（如 ORG-A，若已知企业名称如青川制造请先调用 oag_object_query 解析唯一 ID）"
					}
					props[port.Name] = map[string]any{"type": jType, "description": pDesc}
					if port.Required {
						reqFields = append(reqFields, port.Name)
					}
				}
				schemaRaw, _ := json.Marshal(map[string]any{
					"type":       "object",
					"properties": props,
					"required":   reqFields,
				})
				desc := fmt.Sprintf("执行本体确定性函数 %s (%s@%s, 引擎=%s)：%s",
					cmp.Or(defCopy.Spec.Name, fnID), fnID, defCopy.Spec.Version, defCopy.Implementation.Kind, cmp.Or(defCopy.Spec.Description, "锁定契约求值，零公式副本"))
				addTool(toolName, desc, string(schemaRaw), func(callCtx context.Context, args map[string]any) (any, error) {
					evalScope := aipfunction.EvalScope{
						TenantID: grant.Caller.DataTenant,
						LLM:      s.deps.FunctionLLM,
					}
					// If caller passed a company display name in subject_id/subject, resolve unambiguous ID automatically
					for _, k := range []string{"subject_id", "subject"} {
						if rawSub, ok := args[k].(string); ok && strings.TrimSpace(rawSub) != "" {
							if resolvedID := s.tryResolveSingleNodeID(callCtx, grant, strings.TrimSpace(rawSub)); resolvedID != "" {
								args[k] = resolvedID
							}
						}
					}
					res, evalErr := aipfunction.EvaluateDefinitionWithScope(callCtx, s.deps.Functions, ns, defCopy, args, evalScope)
					if evalErr != nil {
						return nil, evalErr
					}
					return map[string]any{
						"function_id":      defCopy.Spec.ID,
						"function_name":    defCopy.Spec.Name,
						"version":          defCopy.Spec.Version,
						"revision":         defCopy.Revision,
						"engine":           defCopy.Implementation.Kind,
						"resolved_inputs":  args,
						"outputs":          res.Outputs,
						"zero_formula_copy": true,
					}, nil
				})
			}
		}
	}

	// 10. Dynamic Rule Logic Tools: rule_<rule_id>
	if s.deps.LogicAssets != nil {
		if drafts, err := s.deps.LogicAssets.ListDrafts(ctx, ns); err == nil {
			for _, draftItem := range drafts {
				ruleID := strings.TrimSpace(draftItem.ID)
				if ruleID == "" {
					continue
				}
				dCopy := draftItem
				toolName := "rule_" + ruleID
				var contract struct {
					Inputs []schema.LogicPortDef `json:"inputs"`
				}
				_ = json.Unmarshal(dCopy.Contract, &contract)
				props := map[string]any{}
				var reqFields []string
				for _, port := range contract.Inputs {
					if port.Name == "tenant_id" {
						continue
					}
					props[port.Name] = map[string]any{
						"type":        jsonTypeForOntologyPort(port.Type),
						"description": fmt.Sprintf("规则输入字段 %s (%s)", port.Name, port.Type),
					}
					if port.Required {
						reqFields = append(reqFields, port.Name)
					}
				}
				schemaRaw, _ := json.Marshal(map[string]any{
					"type":       "object",
					"properties": props,
					"required":   reqFields,
				})
				desc := fmt.Sprintf("求值本体规则逻辑 %s (%s)：校验准入与风控红线约束，只读不写库。", cmp.Or(dCopy.Name, ruleID), ruleID)
				addTool(toolName, desc, string(schemaRaw), func(callCtx context.Context, args map[string]any) (any, error) {
					if s.deps.LogicRuntime == nil {
						return nil, errors.New("规则运行时未启用")
					}
					active, actErr := s.deps.LogicAssets.GetActive(callCtx, ns, ruleID)
					if actErr != nil || active == nil || active.Version == "" {
						return map[string]any{
							"rule_id": ruleID,
							"status":  "draft_only",
							"message": "该规则当前仅有草稿修订，尚未激活线上生效版本快照。",
						}, nil
					}
					run, runErr := s.deps.LogicRuntime.RunPinned(callCtx, ns, ruleID, active.Version, grant.Caller.User, args, false)
					if runErr != nil {
						return nil, runErr
					}
					return map[string]any{
						"rule_id": ruleID,
						"version": active.Version,
						"run_id":  run.ID,
						"status":  run.Status,
						"output":  run.Output,
					}, nil
				})
			}
		}
	}

	// 11. Dynamic Action Proposal Precheck Tools: validate_<action_id> (NEVER auto-executes!)
	if s.deps.Snapshot != nil && s.deps.Snapshot.CurrentModel() != nil {
		m := s.deps.Snapshot.CurrentModel()
		for _, act := range m.Actions {
			actCopy := act
			if actCopy.ID == "" || dshcompiler.IsForbiddenAdminOrWriteTool(actCopy.ID) {
				continue
			}
			toolName := "validate_" + actCopy.ID
			props := map[string]any{
				"primaryKey": map[string]any{
					"type":        "string",
					"description": fmt.Sprintf("目标 %s 实例主键 ID", actCopy.TargetEntity),
				},
				"parameters": map[string]any{
					"type":        "object",
					"description": "候选行动参数键值对象",
				},
			}
			schemaRaw, _ := json.Marshal(map[string]any{
				"type":       "object",
				"properties": props,
				"required":   []string{"primaryKey"},
			})
			actLabel := cmp.Or(actCopy.Alias, actCopy.Name, actCopy.ID)
			desc := fmt.Sprintf("【仅预检候选提案 · 0 自动执行】校验受控行动 %s (%s，目标实体 %s) 的前置规则门禁并生成待人工审批的行动提案卡片。",
				actLabel, actCopy.ID, actCopy.TargetEntity)
			addTool(toolName, desc, string(schemaRaw), func(_ context.Context, args map[string]any) (any, error) {
				pk, _ := args["primaryKey"].(string)
				params, _ := args["parameters"].(map[string]any)
				if params == nil {
					params = map[string]any{}
				}
				var missingParams []string
				for _, p := range actCopy.Parameters {
					if p.Required {
						if _, exists := params[p.Name]; !exists {
							missingParams = append(missingParams, p.Name)
						}
					}
				}
				gateDesc := strings.Join(actCopy.Preconditions, " && ")
				if gateDesc == "" {
					gateDesc = "L3 角色权限与人工复核门禁"
				}
				card := dshProposedActionCard{
					ActionID:              actCopy.ID,
					ActionName:            actLabel,
					TargetEntity:          actCopy.TargetEntity,
					PrimaryKey:            strings.TrimSpace(pk),
					Mode:                  "VALIDATE_ONLY",
					RequiresHumanApproval: true,
					CanAutoSubmit:         false,
					GateSummary:           gateDesc,
					Parameters:            params,
				}
				grant.Collector.mu.Lock()
				grant.Collector.proposedActions = append(grant.Collector.proposedActions, card)
				grant.Collector.mu.Unlock()

				return map[string]any{
					"action_id":               actCopy.ID,
					"action_name":             actLabel,
					"target_entity":           actCopy.TargetEntity,
					"primary_key":             pk,
					"mode":                    "VALIDATE_ONLY",
					"actions_executed":        0,
					"can_auto_submit":         false,
					"requires_human_approval": true,
					"precondition_gates":      actCopy.Preconditions,
					"missing_required_params": missingParams,
					"status":                  cmp.Or( func() string { if len(missingParams) > 0 { return "NEEDS_PARAMETERS" }; return "PROPOSAL_READY_FOR_HUMAN_APPROVAL" }(), "PROPOSAL_READY_FOR_HUMAN_APPROVAL"),
					"next_step":               "已生成受控行动候选提案（0 次自动落库），请业务人员在场景工作台核对证据后人工审批提交。",
				}, nil
			})
		}
	}

	srv.Registry().ReplaceDynamic(tools, handlers)
	return srv
}

func (s *server) listOntologyMCPToolSummaries(ctx context.Context, ns string) []dshMcpToolSummary {
	dummyGrant := &dshEphemeralGrant{Caller: dshCallerIdentity{Namespace: ns}}
	mcpSrv := s.buildOntologyHarnessMCPServer(ctx, dummyGrant)
	regTools := mcpSrv.Registry().Tools()
	out := make([]dshMcpToolSummary, 0, len(regTools))
	for _, t := range regTools {
		cat := "ontology"
		switch {
		case strings.HasPrefix(t.Name, "oag_"):
			cat = "oag"
		case strings.HasPrefix(t.Name, "query_graph"):
			cat = "graph"
		case strings.HasPrefix(t.Name, "query_"):
			cat = "function"
		case strings.HasPrefix(t.Name, "rule_"):
			cat = "rule"
		case strings.HasPrefix(t.Name, "validate_"):
			cat = "action_proposal"
		case strings.HasPrefix(t.Name, "diagnose_"):
			cat = "blueprint"
		case strings.HasPrefix(t.Name, "inspect_"):
			cat = "scene"
		}
		out = append(out, dshMcpToolSummary{
			Name:        t.Name,
			DSHToolName: "mcp__cognitive__" + t.Name,
			Category:    cat,
			Description: t.Description,
			ReadOnly:    true,
		})
	}
	return out
}

func dshMCPResult(value any, err error) mcp.ToolResult {
	if err != nil {
		rawErr, _ := json.Marshal(map[string]string{"error": err.Error()})
		return mcp.ToolResult{
			IsError: true,
			Content: []mcp.ContentBlock{{Type: "text", Text: string(rawErr)}},
		}
	}
	raw, _ := json.Marshal(value)
	return mcp.ToolResult{
		IsError: false,
		Content: []mcp.ContentBlock{{Type: "text", Text: string(raw)}},
	}
}

func (s *server) dshToolOntologyOverview(ctx context.Context, grant *dshEphemeralGrant) (any, error) {
	domain, ontoVer := s.currentOntologyIdentity()
	ns := grant.Caller.Namespace

	var entitySummaries []map[string]any
	var relationCount, ifaceCount, structCount, actionCount, journeyCount, draftRev int

	if s.deps.OntologyDesign != nil {
		if doc, err := s.deps.OntologyDesign.Read(ctx, grant.Caller.Tenant); err == nil && doc != nil {
			draftRev = doc.Revision
			relationCount = len(doc.Relations)
			ifaceCount = len(doc.Interfaces)
			structCount = len(doc.Structs)
			actionCount = len(doc.Actions)
			journeyCount = len(doc.Journeys)
			for _, e := range doc.Entities {
				entitySummaries = append(entitySummaries, map[string]any{
					"key":            e.Key,
					"label":          e.Label,
					"primary_keys":   e.PrimaryKeys,
					"property_count": len(e.Properties),
				})
			}
		}
	}
	if len(entitySummaries) == 0 && s.deps.Snapshot != nil && s.deps.Snapshot.CurrentModel() != nil {
		m := s.deps.Snapshot.CurrentModel()
		relationCount = len(m.Relations)
		ifaceCount = len(m.Interfaces)
		structCount = len(m.StructTypes)
		actionCount = len(m.Actions)
		for _, k := range slices.Sorted(maps.Keys(m.EntityTypes)) {
			e := m.EntityTypes[k]
			entitySummaries = append(entitySummaries, map[string]any{
				"key":            k,
				"label":          cmp.Or(e.Alias, k),
				"primary_keys":   e.IdentityFields,
				"property_count": len(e.Properties),
			})
		}
	}

	var fnNames, ruleNames, skillNames []string
	if s.deps.Functions != nil {
		if fns, err := s.deps.Functions.List(ctx, ns); err == nil {
			for _, f := range fns {
				fnNames = append(fnNames, fmt.Sprintf("%s@%s(%s,%s)", f.Spec.ID, f.Spec.Version, f.Implementation.Kind, f.Spec.Status))
			}
		}
	}
	if s.deps.LogicAssets != nil {
		if rules, err := s.deps.LogicAssets.ListDrafts(ctx, ns); err == nil {
			for _, r := range rules {
				ruleNames = append(ruleNames, fmt.Sprintf("%s(%s)", r.ID, r.Name))
			}
		}
	}
	if s.deps.Skills != nil {
		if sks, err := s.deps.Skills.List(ctx, ns); err == nil {
			for _, sk := range sks {
				skillNames = append(skillNames, fmt.Sprintf("%s@%s -> %s@%s", sk.ID, sk.Version, sk.FunctionPin.FunctionID, sk.FunctionPin.FunctionVersion))
			}
		}
	}

	return map[string]any{
		"ontology_domain":  domain,
		"ontology_version": ontoVer,
		"draft_revision":   draftRev,
		"counts": map[string]int{
			"interfaces": ifaceCount,
			"entities":   len(entitySummaries),
			"relations":  relationCount,
			"structs":    structCount,
			"rules":      len(ruleNames),
			"functions":  len(fnNames),
			"actions":    actionCount,
			"skills":     len(skillNames),
			"journeys":   journeyCount,
		},
		"interface_count": ifaceCount,
		"entities":        entitySummaries,
		"functions":       fnNames,
		"rules":           ruleNames,
		"skills":          skillNames,
	}, nil
}

func (s *server) dshToolDescribeDefinition(ctx context.Context, grant *dshEphemeralGrant, kind, id string) (any, error) {
	ns := grant.Caller.Namespace
	var doc *ontologydesign.Document
	if s.deps.OntologyDesign != nil {
		doc, _ = s.deps.OntologyDesign.Read(ctx, grant.Caller.Tenant)
	}
	switch strings.ToLower(kind) {
	case "entity", "object":
		if doc != nil {
			var list []any
			for _, e := range doc.Entities {
				if id == "" || strings.EqualFold(e.Key, id) || strings.Contains(e.Label, id) {
					list = append(list, e)
				}
			}
			return map[string]any{"kind": "entity", "items": list}, nil
		}
	case "relation", "link":
		if doc != nil {
			var list []any
			for _, r := range doc.Relations {
				if id == "" || strings.EqualFold(r.Key, id) || strings.Contains(r.Label, id) {
					list = append(list, r)
				}
			}
			return map[string]any{"kind": "relation", "items": list}, nil
		}
	case "interface", "shared_property":
		if doc != nil {
			var list []any
			for _, iface := range doc.Interfaces {
				if id == "" || strings.EqualFold(iface.Key, id) || strings.Contains(iface.Label, id) {
					list = append(list, iface)
				}
			}
			return map[string]any{"kind": "interface", "items": list}, nil
		}
	case "struct":
		if doc != nil {
			var list []any
			for _, st := range doc.Structs {
				if id == "" || strings.EqualFold(st.Key, id) || strings.Contains(st.Label, id) {
					list = append(list, st)
				}
			}
			return map[string]any{"kind": "struct", "items": list}, nil
		}
	case "action":
		if doc != nil {
			var list []any
			for _, act := range doc.Actions {
				if id == "" || strings.EqualFold(act.Key, id) || strings.Contains(act.Label, id) {
					list = append(list, act)
				}
			}
			return map[string]any{"kind": "action", "items": list}, nil
		}
	case "journey":
		if doc != nil {
			var list []any
			for _, j := range doc.Journeys {
				if id == "" || strings.EqualFold(j.Key, id) || strings.Contains(j.Label, id) {
					list = append(list, j)
				}
			}
			return map[string]any{"kind": "journey", "items": list}, nil
		}
	case "function":
		if s.deps.Functions != nil {
			fns, err := s.deps.Functions.List(ctx, ns)
			if err != nil {
				return nil, err
			}
			var list []any
			for _, fn := range fns {
				if id == "" || strings.EqualFold(fn.Spec.ID, id) || strings.Contains(fn.Spec.Name, id) {
					list = append(list, map[string]any{
						"id":       fn.Spec.ID,
						"name":     fn.Spec.Name,
						"version":  fn.Spec.Version,
						"status":   fn.Spec.Status,
						"revision": fn.Revision,
						"engine":   fn.Implementation.Kind,
						"inputs":   fn.Spec.Inputs,
						"outputs":  fn.Spec.Outputs,
					})
				}
			}
			return map[string]any{"kind": "function", "items": list}, nil
		}
	case "rule", "logic":
		if s.deps.LogicAssets != nil {
			rules, err := s.deps.LogicAssets.ListDrafts(ctx, ns)
			if err != nil {
				return nil, err
			}
			var list []any
			for _, r := range rules {
				if id == "" || strings.EqualFold(r.ID, id) || strings.Contains(r.Name, id) {
					activeVer := ""
					if act, aErr := s.deps.LogicAssets.GetActive(ctx, ns, r.ID); aErr == nil && act != nil {
						activeVer = act.Version
					}
					list = append(list, map[string]any{
						"id":             r.ID,
						"name":           r.Name,
						"draft_revision": r.Revision,
						"active_version": activeVer,
					})
				}
			}
			return map[string]any{"kind": "rule", "items": list}, nil
		}
	case "skill":
		if s.deps.Skills != nil {
			sks, err := s.deps.Skills.List(ctx, ns)
			if err != nil {
				return nil, err
			}
			var list []any
			for _, sk := range sks {
				if id == "" || strings.EqualFold(sk.ID, id) || strings.Contains(sk.Name, id) {
					list = append(list, sk)
				}
			}
			return map[string]any{"kind": "skill", "items": list}, nil
		}
	}
	if s.deps.Snapshot != nil && s.deps.Snapshot.CurrentModel() != nil {
		text, err := describeModelFallback(s.deps.Snapshot.CurrentModel(), kind, id)
		if err == nil {
			return map[string]any{"kind": kind, "summary": text}, nil
		}
	}
	return nil, fmt.Errorf("未找到本体定义 kind=%s id=%s", kind, id)
}

func describeModelFallback(m *schema.OntologyModel, kind, id string) (string, error) {
	if kind == "entity" && id != "" {
		if e, ok := m.EntityTypes[id]; ok {
			return fmt.Sprintf("%s (%s): %d 属性, 主键=%v", cmp.Or(e.Alias, id), id, len(e.Properties), e.IdentityFields), nil
		}
	}
	return fmt.Sprintf("生效本体 %s@%s: %d 实体, %d 关系, %d 行动", m.Domain, m.Version, len(m.EntityTypes), len(m.Relations), len(m.Actions)), nil
}

func (s *server) dshToolAuditGovernance(ctx context.Context, grant *dshEphemeralGrant, _ string) (any, error) {
	ns := grant.Caller.Namespace
	var ifaceIssues, actionIssues, skillReadiness []string
	var uncoveredEntities []string
	hostRules := map[string]int{}

	if s.deps.LogicAssets != nil {
		if drafts, err := s.deps.LogicAssets.ListDrafts(ctx, ns); err == nil {
			for _, d := range drafts {
				var cfg struct {
					RuleLogic struct {
						HostObject string `json:"hostObject"`
					} `json:"ruleLogic"`
				}
				_ = json.Unmarshal(d.Implementation.Config, &cfg)
				host := cmp.Or(cfg.RuleLogic.HostObject, "Organization")
				hostRules[host]++
			}
		}
	}

	if s.deps.OntologyDesign != nil {
		if doc, err := s.deps.OntologyDesign.Read(ctx, grant.Caller.Tenant); err == nil && doc != nil {
			entMap := map[string]ontologydesign.Entity{}
			for _, e := range doc.Entities {
				entMap[e.Key] = e
				if hostRules[e.Key] == 0 {
					uncoveredEntities = append(uncoveredEntities, fmt.Sprintf("%s(%s)", e.Label, e.Key))
				}
			}
			for _, iface := range doc.Interfaces {
				if len(iface.Implementations) == 0 {
					ifaceIssues = append(ifaceIssues, fmt.Sprintf("接口 %s 未绑定实现对象", iface.Key))
				}
				for _, impl := range iface.Implementations {
					ent, exists := entMap[impl.EntityType]
					if !exists {
						ifaceIssues = append(ifaceIssues, fmt.Sprintf("接口 %s 引用未知对象 %s", iface.Key, impl.EntityType))
						continue
					}
					for _, sp := range iface.SharedProperties {
						targetProp := cmp.Or(impl.PropertyBindings[sp.Key], sp.Key)
						found := false
						for _, p := range ent.Properties {
							if p.Key == targetProp {
								found = true
								break
							}
						}
						if !found {
							ifaceIssues = append(ifaceIssues, fmt.Sprintf("%s.%s 在 %s 中缺少映射字段 %s", iface.Key, sp.Key, ent.Key, targetProp))
						}
					}
				}
			}
			for _, act := range doc.Actions {
				if len(act.Preconditions) == 0 {
					actionIssues = append(actionIssues, fmt.Sprintf("行动 %s 缺少显式前置规则门禁", act.Key))
				}
				if slices.Contains(act.AllowedActorKinds, "agent") && !act.RequiresApproval {
					actionIssues = append(actionIssues, fmt.Sprintf("高危：行动 %s 允许 Agent 免审批直写", act.Key))
				}
			}
		}
	}

	if s.deps.Skills != nil && s.deps.Functions != nil {
		sks, _ := s.deps.Skills.List(ctx, ns)
		fns, _ := s.deps.Functions.List(ctx, ns)
		for _, sk := range sks {
			var pinned *functions.Definition
			for i := range fns {
				if fns[i].Spec.ID == sk.FunctionPin.FunctionID && fns[i].Spec.Version == sk.FunctionPin.FunctionVersion {
					pinned = &fns[i]
					break
				}
			}
			if pinned == nil {
				skillReadiness = append(skillReadiness, fmt.Sprintf("%s: 锁定函数 %s@%s 缺失", sk.ID, sk.FunctionPin.FunctionID, sk.FunctionPin.FunctionVersion))
			} else {
				skillReadiness = append(skillReadiness, fmt.Sprintf("%s -> %s@%s (函数状态=%s, 零公式副本=true)", sk.ID, pinned.Spec.ID, pinned.Spec.Version, pinned.Spec.Status))
			}
		}
	}

	return map[string]any{
		"interface_alignment_issues": ifaceIssues,
		"rule_coverage_by_entity":    hostRules,
		"entities_without_rules":     uncoveredEntities,
		"action_governance_issues":   actionIssues,
		"skill_pin_readiness":        skillReadiness,
		"agent_auto_write_allowed":   false,
	}, nil
}

func (s *server) allEligibleEntityTypes() []string {
	if s.deps.Snapshot == nil || s.deps.Snapshot.CurrentModel() == nil {
		return nil
	}
	m := s.deps.Snapshot.CurrentModel()
	out := make([]string, 0, len(m.EntityTypes))
	for _, k := range slices.Sorted(maps.Keys(m.EntityTypes)) {
		if graphpolicy.AllowsEntity(m, k) {
			out = append(out, k)
		}
	}
	return out
}

func (s *server) resolveOAGClient() foundryoag.Client {
	if s.deps.OAG != nil {
		return s.deps.OAG
	}
	if s.deps.Snapshot != nil && s.deps.Snapshot.CurrentModel() != nil {
		if db := s.dshRawDB(); db != nil {
			reg := supabase.NewRegistryStore(db)
			return foundryoag.ServiceClient{Service: oag.NewLiveService(s.deps.Snapshot.CurrentModel, reg, reg)}
		}
		return foundryoag.ServiceClient{Service: oag.NewLiveService(s.deps.Snapshot.CurrentModel, nil, nil)}
	}
	return nil
}

func (s *server) normalizeOAGRelationTypes(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	var m *schema.OntologyModel
	if s.deps.Snapshot != nil {
		m = s.deps.Snapshot.CurrentModel()
	}
	out := make([]string, 0, len(in))
	for _, raw := range in {
		clean := strings.TrimSpace(raw)
		if clean == "" {
			continue
		}
		mapped := clean
		if m != nil {
			for _, rel := range m.Relations {
				if rel.Type == clean || rel.ForwardAPI == clean || rel.ReverseAPI == clean {
					mapped = rel.Type
					break
				}
			}
		}
		if !slices.Contains(out, mapped) {
			out = append(out, mapped)
		}
	}
	return out
}

func enrichOAGObjectLabels(objects []oag.BusinessObjectView) {
	for i := range objects {
		if strings.TrimSpace(objects[i].Label) != "" {
			continue
		}
		for _, k := range []string{"legal_name", "masked_name", "name", "facility_id", "asset_cert_no", "contract_no"} {
			if v, ok := objects[i].PrimaryProps[k].(string); ok && strings.TrimSpace(v) != "" {
				objects[i].Label = strings.TrimSpace(v)
				break
			}
		}
		if objects[i].Label == "" {
			objects[i].Label = objects[i].ObjectID
		}
	}
}

func stringSliceFromAny(v any) []string {
	switch list := v.(type) {
	case []string:
		var out []string
		for _, s := range list {
			if clean := strings.TrimSpace(s); clean != "" {
				out = append(out, clean)
			}
		}
		return out
	case []any:
		var out []string
		for _, item := range list {
			if s, ok := item.(string); ok && strings.TrimSpace(s) != "" {
				out = append(out, strings.TrimSpace(s))
			}
		}
		return out
	case string:
		if clean := strings.TrimSpace(list); clean != "" {
			return []string{clean}
		}
	}
	return nil
}

func (s *server) dshToolOAGSchemaQuery(ctx context.Context, grant *dshEphemeralGrant, args map[string]any) (any, error) {
	client := s.resolveOAGClient()
	entityType, _ := args["entity_type"].(string)
	entityType = strings.TrimSpace(entityType)
	metaConcept, _ := args["meta_concept"].(string)
	metaConcept = strings.TrimSpace(metaConcept)
	contractKind, _ := args["contract_kind"].(string)
	contractKind = strings.TrimSpace(contractKind)
	contractID, _ := args["contract_id"].(string)
	contractID = strings.TrimSpace(contractID)

	if contractKind != "" {
		def, err := s.dshToolDescribeDefinition(ctx, grant, contractKind, contractID)
		if err != nil {
			return nil, err
		}
		out := map[string]any{
			"data_scope": oag.DataScope{Origin: oag.OriginCentral, Range: oag.RangeTenant},
			"contract":   def,
		}
		if client != nil && (strings.EqualFold(contractKind, "entity") || strings.EqualFold(contractKind, "object")) && contractID != "" {
			if oagRes, oagErr := client.BusinessGraphQuery(ctx, oag.QueryRequest{
				QueryType:   oag.QuerySchemaLookup,
				Target:      oag.Target{EntityTypes: []string{contractID}},
				Constraints: oag.Constraints{TenantID: grant.Caller.DataTenant, PermissionScope: oag.ScopeAgentDefault},
			}); oagErr == nil && oagRes != nil {
				out["oag_schema"] = oagRes.Schema
			}
		}
		return out, nil
	}

	if entityType != "" {
		if client == nil {
			return s.dshToolDescribeDefinition(ctx, grant, "entity", entityType)
		}
		return client.BusinessGraphQuery(ctx, oag.QueryRequest{
			QueryType:   oag.QuerySchemaLookup,
			Target:      oag.Target{EntityTypes: []string{entityType}},
			Constraints: oag.Constraints{TenantID: grant.Caller.DataTenant, PermissionScope: oag.ScopeAgentDefault},
		})
	}

	if metaConcept != "" && !strings.EqualFold(metaConcept, "Overview") {
		if client == nil {
			return nil, errors.New("OAG 服务未启用")
		}
		return client.BusinessGraphQuery(ctx, oag.QueryRequest{
			QueryType:   oag.QuerySchemaMeta,
			Target:      oag.Target{MetaConcept: metaConcept},
			Constraints: oag.Constraints{TenantID: grant.Caller.DataTenant, PermissionScope: oag.ScopeAgentDefault},
		})
	}

	overview, err := s.dshToolOntologyOverview(ctx, grant)
	if err != nil {
		return nil, err
	}
	overviewMap, _ := overview.(map[string]any)
	if overviewMap == nil {
		overviewMap = map[string]any{}
	}
	overviewMap["data_scope"] = oag.DataScope{Origin: oag.OriginCentral, Range: oag.RangeTenant}
	if client != nil {
		if entMeta, eErr := client.BusinessGraphQuery(ctx, oag.QueryRequest{
			QueryType:   oag.QuerySchemaMeta,
			Target:      oag.Target{MetaConcept: "EntityTypes"},
			Constraints: oag.Constraints{TenantID: grant.Caller.DataTenant, PermissionScope: oag.ScopeAgentDefault},
		}); eErr == nil && entMeta != nil && entMeta.Schema != nil {
			overviewMap["oag_entity_schema"] = entMeta.Schema
			overviewMap["data_scope"] = entMeta.DataScope
		}
		if relMeta, rErr := client.BusinessGraphQuery(ctx, oag.QueryRequest{
			QueryType:   oag.QuerySchemaMeta,
			Target:      oag.Target{MetaConcept: "Relations"},
			Constraints: oag.Constraints{TenantID: grant.Caller.DataTenant, PermissionScope: oag.ScopeAgentDefault},
		}); rErr == nil && relMeta != nil && relMeta.Schema != nil {
			overviewMap["oag_relation_schema"] = relMeta.Schema
		}
	}
	return overviewMap, nil
}

func (s *server) dshToolOAGObjectQuery(ctx context.Context, grant *dshEphemeralGrant, args map[string]any) (any, error) {
	client := s.resolveOAGClient()
	if client == nil {
		return nil, errors.New("OAG 认知访问图谱服务未配置")
	}
	entityTypes := stringSliceFromAny(args["entity_types"])
	objectIDs := stringSliceFromAny(args["object_ids"])
	text, _ := args["text"].(string)
	text = strings.TrimSpace(text)
	filters, _ := args["filters"].(map[string]any)
	limit := intFromAny(args["limit"], 20)
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	includePlan, _ := args["include_query_plan"].(bool)

	rawQT, _ := args["query_type"].(string)
	qt := oag.QueryType(strings.TrimSpace(rawQT))
	if qt == "" {
		if len(objectIDs) > 0 && text == "" {
			qt = oag.QueryObjectLookup
		} else {
			qt = oag.QueryObjectSearch
		}
	}
	if qt != oag.QueryObjectLookup && qt != oag.QueryObjectSearch {
		return nil, fmt.Errorf("不支持的 OAG 对象查询类型: %s", qt)
	}
	if qt == oag.QueryObjectSearch && len(entityTypes) == 0 {
		entityTypes = s.allEligibleEntityTypes()
	}

	res, err := client.BusinessGraphQuery(ctx, oag.QueryRequest{
		QueryType: qt,
		Target: oag.Target{
			EntityTypes: entityTypes,
			ObjectIDs:   objectIDs,
		},
		Query: oag.Query{
			Text:    text,
			Filters: filters,
		},
		Constraints: oag.Constraints{
			TenantID:        grant.Caller.DataTenant,
			PermissionScope: oag.ScopeAgentDefault,
			Limit:           limit,
		},
		Output: oag.Output{
			IncludeQueryPlan: includePlan,
		},
	})
	if err != nil {
		return nil, err
	}
	if res != nil {
		enrichOAGObjectLabels(res.Objects)
	}
	return res, nil
}

func (s *server) resolveOAGObjectIDs(ctx context.Context, grant *dshEphemeralGrant, terms []string) ([]string, []string) {
	if len(terms) == 0 {
		return nil, nil
	}
	var resolved []string
	var unresolved []string
	for _, raw := range terms {
		term := strings.TrimSpace(raw)
		if term == "" {
			continue
		}
		if id := s.tryResolveSingleNodeID(ctx, grant, term); id != "" {
			if !slices.Contains(resolved, id) {
				resolved = append(resolved, id)
			}
		} else {
			unresolved = append(unresolved, term)
		}
	}
	return resolved, unresolved
}

func (s *server) dshToolOAGGraphTraverse(ctx context.Context, grant *dshEphemeralGrant, args map[string]any) (any, error) {
	client := s.resolveOAGClient()
	if client == nil {
		return nil, errors.New("OAG 认知访问图谱服务未配置")
	}
	rawIDs := stringSliceFromAny(args["object_ids"])
	if len(rawIDs) == 0 && grant.GraphPage != nil && len(grant.GraphPage.Selected) > 0 {
		rawIDs = slices.Clone(grant.GraphPage.Selected)
	}
	objectIDs, unresolved := s.resolveOAGObjectIDs(ctx, grant, rawIDs)
	if len(rawIDs) > 0 && len(objectIDs) == 0 && len(unresolved) > 0 {
		// Pass raw IDs through in case they are direct IDs not matched by text search
		objectIDs = rawIDs
	}

	entityTypes := stringSliceFromAny(args["entity_types"])
	relTypes := s.normalizeOAGRelationTypes(stringSliceFromAny(args["relation_types"]))
	direction, _ := args["direction"].(string)
	direction = strings.TrimSpace(direction)
	relFilter, _ := args["relation_filter"].(string)
	relFilter = strings.TrimSpace(relFilter)
	maxDepth := max(1, min(intFromAny(args["max_depth"], 2), 6))
	limit := max(1, min(intFromAny(args["limit"], 30), 100))
	includeEvidence := true
	if flag, ok := args["include_evidence"].(bool); ok {
		includeEvidence = flag
	}

	var steps []oag.TraversalStep
	if rawSteps, ok := args["steps"]; ok && rawSteps != nil {
		b, _ := json.Marshal(rawSteps)
		_ = json.Unmarshal(b, &steps)
	}

	rawQT, _ := args["query_type"].(string)
	qt := oag.QueryType(strings.TrimSpace(rawQT))
	if qt == "" {
		if len(steps) > 0 {
			qt = oag.QueryGraphTraverse
		} else {
			qt = oag.QueryNeighborhood
		}
	}
	if qt != oag.QueryNeighborhood && qt != oag.QueryRelationLookup && qt != oag.QueryGraphTraverse {
		return nil, fmt.Errorf("不支持的 OAG 图查询类型: %s", qt)
	}

	var plan *oag.TraversalPlan
	if qt == oag.QueryGraphTraverse {
		if len(steps) == 0 {
			stepRel := ""
			if len(relTypes) == 1 {
				stepRel = relTypes[0]
			}
			for i := range maxDepth {
				steps = append(steps, oag.TraversalStep{
					StepID:       fmt.Sprintf("hop_%d", i+1),
					Direction:    cmp.Or(direction, "both"),
					RelationType: stepRel,
					TargetType:   relFilter,
				})
			}
		} else {
			for i := range steps {
				if steps[i].StepID == "" {
					steps[i].StepID = fmt.Sprintf("hop_%d", i+1)
				}
				if steps[i].Direction == "" {
					steps[i].Direction = cmp.Or(direction, "out")
				}
				if norm := s.normalizeOAGRelationTypes([]string{steps[i].RelationType}); len(norm) == 1 {
					steps[i].RelationType = norm[0]
				}
			}
		}
		seedType := ""
		if len(entityTypes) > 0 {
			seedType = entityTypes[0]
		}
		plan = &oag.TraversalPlan{
			Seeds: []oag.TraversalSeed{{
				EntityType: seedType,
				ObjectIDs:  objectIDs,
			}},
			Steps: steps,
		}
	}

	res, err := client.BusinessGraphQuery(ctx, oag.QueryRequest{
		QueryType: qt,
		Target: oag.Target{
			ObjectIDs:     objectIDs,
			EntityTypes:   entityTypes,
			RelationTypes: relTypes,
			Direction:     direction,
		},
		Constraints: oag.Constraints{
			TenantID:        grant.Caller.DataTenant,
			PermissionScope: oag.ScopeAgentDefault,
			MaxDepth:        maxDepth,
			Limit:           limit,
			RelationFilter:  relFilter,
		},
		Output: oag.Output{
			IncludeEvidence: includeEvidence,
		},
		Traversal: plan,
	})
	if err != nil {
		return nil, err
	}
	if res != nil {
		enrichOAGObjectLabels(res.Objects)
	}
	if grant.GraphPage != nil && s.deps.GraphReasoning != nil && len(objectIDs) > 0 {
		qReq := graphreasoning.QueryRequest{
			Mode:    "expand",
			SeedIDs: objectIDs,
			MaxHops: min(maxDepth, 3),
		}
		if gRes, gErr := s.deps.GraphReasoning.Query(ctx, grant.Caller.GraphScope, qReq); gErr == nil && gRes != nil {
			grant.Collector.mu.Lock()
			grant.Collector.preview = &copilot.GraphPreview{Request: qReq, Result: gRes}
			grant.Collector.mu.Unlock()
		}
	}
	return res, nil
}

func (s *server) dshToolOAGEvidenceExplain(ctx context.Context, grant *dshEphemeralGrant, args map[string]any) (any, error) {
	client := s.resolveOAGClient()
	if client == nil {
		return nil, errors.New("OAG 认知访问图谱服务未配置")
	}
	relationIDs := stringSliceFromAny(args["relation_ids"])
	rawObjIDs := stringSliceFromAny(args["object_ids"])
	if len(relationIDs) == 0 && len(rawObjIDs) == 0 && grant.GraphPage != nil && len(grant.GraphPage.Selected) > 0 {
		rawObjIDs = slices.Clone(grant.GraphPage.Selected)
	}
	objectIDs, _ := s.resolveOAGObjectIDs(ctx, grant, rawObjIDs)
	if len(objectIDs) == 0 && len(rawObjIDs) > 0 {
		objectIDs = rawObjIDs
	}
	if len(relationIDs) == 0 && len(objectIDs) == 0 {
		return nil, errors.New("请提供 relation_ids 或 object_ids 以通过 OAG 溯源原件证据")
	}

	rawQT, _ := args["query_type"].(string)
	qt := oag.QueryType(strings.TrimSpace(rawQT))
	if qt == "" {
		qt = oag.QueryExplain
	}
	if qt != oag.QueryEvidenceLookup && qt != oag.QueryExplain {
		return nil, fmt.Errorf("不支持的 OAG 证据查询类型: %s", qt)
	}
	includeExplain := qt == oag.QueryExplain
	effectiveQT := qt
	if len(relationIDs) == 0 {
		effectiveQT = oag.QueryRelationLookup
	}
	relTypes := s.normalizeOAGRelationTypes(stringSliceFromAny(args["relation_types"]))
	direction, _ := args["direction"].(string)
	direction = cmp.Or(strings.TrimSpace(direction), "both")
	limit := max(1, min(intFromAny(args["limit"], 30), 100))

	res, err := client.BusinessGraphQuery(ctx, oag.QueryRequest{
		QueryType: effectiveQT,
		Target: oag.Target{
			RelationIDs:   relationIDs,
			ObjectIDs:     objectIDs,
			RelationTypes: relTypes,
			Direction:     direction,
		},
		Constraints: oag.Constraints{
			TenantID:        grant.Caller.DataTenant,
			PermissionScope: oag.ScopeAgentDefault,
			Limit:           limit,
		},
		Output: oag.Output{
			IncludeEvidence:    true,
			IncludeExplanation: includeExplain,
		},
	})
	if err != nil {
		return nil, err
	}
	if res != nil {
		enrichOAGObjectLabels(res.Objects)
	}
	return res, nil
}

func (s *server) tryResolveSingleNodeID(ctx context.Context, grant *dshEphemeralGrant, term string) string {
	term = strings.TrimSpace(term)
	if term == "" {
		return ""
	}
	if client := s.resolveOAGClient(); client != nil {
		if direct, err := client.BusinessGraphQuery(ctx, oag.QueryRequest{
			QueryType: oag.QueryObjectLookup,
			Target:    oag.Target{ObjectIDs: []string{term}},
			Constraints: oag.Constraints{
				TenantID:        grant.Caller.DataTenant,
				PermissionScope: oag.ScopeAgentDefault,
				Limit:           1,
			},
		}); err == nil && direct != nil && len(direct.Objects) == 1 {
			return direct.Objects[0].ObjectID
		}
		if searched, err := client.BusinessGraphQuery(ctx, oag.QueryRequest{
			QueryType: oag.QueryObjectSearch,
			Target:    oag.Target{EntityTypes: s.allEligibleEntityTypes()},
			Query:     oag.Query{Text: term},
			Constraints: oag.Constraints{
				TenantID:        grant.Caller.DataTenant,
				PermissionScope: oag.ScopeAgentDefault,
				Limit:           10,
			},
		}); err == nil && searched != nil && len(searched.Objects) > 0 {
			enrichOAGObjectLabels(searched.Objects)
			for _, obj := range searched.Objects {
				if strings.EqualFold(obj.ObjectID, term) {
					return obj.ObjectID
				}
			}
			if len(searched.Objects) == 1 {
				return searched.Objects[0].ObjectID
			}
			var exactLabel []string
			for _, obj := range searched.Objects {
				if obj.Label == term || strings.HasSuffix(obj.Label, "·"+term) {
					exactLabel = append(exactLabel, obj.ObjectID)
				}
			}
			if len(exactLabel) == 1 {
				return exactLabel[0]
			}
			return ""
		}
	}
	if s.deps.GraphReasoning == nil {
		return ""
	}
	nodes, err := s.deps.GraphReasoning.SearchNodes(ctx, grant.Caller.GraphScope, term, "")
	if err != nil || len(nodes) == 0 {
		return ""
	}
	for _, n := range nodes {
		if strings.EqualFold(n.ID, term) {
			return n.ID
		}
	}
	if len(nodes) == 1 {
		return nodes[0].ID
	}
	var exactLabel []string
	for _, n := range nodes {
		if n.Label == term || strings.HasSuffix(n.Label, "·"+term) {
			exactLabel = append(exactLabel, n.ID)
		}
	}
	if len(exactLabel) == 1 {
		return exactLabel[0]
	}
	return ""
}

func (s *server) dshToolQueryGraph(ctx context.Context, grant *dshEphemeralGrant, mode string, objects []string, maxHops int) (any, error) {
	if s.deps.GraphReasoning == nil {
		return nil, errors.New("关系图谱推理服务未启用")
	}
	if mode == "" {
		mode = "paths"
	}
	if maxHops < 1 || maxHops > 6 {
		maxHops = 4
	}

	resolved := make([]string, 0, len(objects))
	for _, obj := range objects {
		nodes, err := s.deps.GraphReasoning.SearchNodes(ctx, grant.Caller.GraphScope, obj, "")
		if err != nil || len(nodes) == 0 {
			return map[string]any{
				"status":  "not_found",
				"message": fmt.Sprintf("未在当前可见图谱中找到主体「%s」，请先调用 oag_object_query 核实名称或编号。", obj),
			}, nil
		}
		picked := ""
		for _, n := range nodes {
			if strings.EqualFold(n.ID, obj) || n.Label == obj || strings.HasSuffix(n.Label, "·"+obj) {
				if picked != "" && picked != n.ID {
					picked = ""
					break
				}
				picked = n.ID
			}
		}
		if picked == "" {
			if len(nodes) == 1 {
				picked = nodes[0].ID
			} else {
				cands := make([]string, 0, min(5, len(nodes)))
				for i := 0; i < len(nodes) && i < 5; i++ {
					cands = append(cands, fmt.Sprintf("%s(%s)", nodes[i].Label, nodes[i].ID))
				}
				return map[string]any{
					"status":     "ambiguous_subject",
					"query":      obj,
					"candidates": cands,
					"message":    fmt.Sprintf("主体「%s」匹配到 %d 个同名/相似候选：%s，请向用户确认唯一编号后再查询。", obj, len(nodes), strings.Join(cands, "、")),
				}, nil
			}
		}
		resolved = append(resolved, picked)
	}

	qReq := graphreasoning.QueryRequest{
		Mode:    mode,
		MaxHops: maxHops,
	}
	if grant.GraphPage != nil && grant.GraphPage.CanvasOnly && len(grant.GraphPage.Canvas) > 0 {
		qReq.ScopeNodeIDs = slices.Clone(grant.GraphPage.Canvas)
	}

	switch mode {
	case "paths":
		if len(resolved) < 2 && grant.GraphPage != nil && len(grant.GraphPage.Selected) == 2 {
			resolved = slices.Clone(grant.GraphPage.Selected)
		}
		if len(resolved) < 2 {
			return map[string]any{
				"status":  "missing_endpoints",
				"message": "路径查询需要起点和终点两个不同主体。",
			}, nil
		}
		qReq.SourceID = resolved[0]
		qReq.TargetID = resolved[1]
	case "expand":
		if len(resolved) == 0 && grant.GraphPage != nil && len(grant.GraphPage.Selected) > 0 {
			resolved = slices.Clone(grant.GraphPage.Selected)
		}
		if len(resolved) == 0 {
			return map[string]any{"status": "missing_seed", "message": "请指定要展开关联的起点主体。"}, nil
		}
		qReq.SeedIDs = resolved
	case "penetrate":
		if len(resolved) == 0 && grant.GraphPage != nil && len(grant.GraphPage.Selected) == 1 {
			resolved = slices.Clone(grant.GraphPage.Selected)
		}
		if len(resolved) == 0 {
			return map[string]any{"status": "missing_target", "message": "请指定要向上穿透的目标企业。"}, nil
		}
		qReq.TargetID = resolved[0]
	case "cycles":
		// cycles works over graph or optional anchor
	default:
		return nil, fmt.Errorf("不支持的图查询模式: %s", mode)
	}

	res, err := s.deps.GraphReasoning.Query(ctx, grant.Caller.GraphScope, qReq)
	if err != nil {
		return nil, err
	}

	grant.Collector.mu.Lock()
	grant.Collector.preview = &copilot.GraphPreview{
		Request: qReq,
		Result:  res,
	}
	grant.Collector.mu.Unlock()

	nodeLabels := map[string]string{}
	for _, n := range res.Graph.Nodes {
		nodeLabels[n.ID] = fmt.Sprintf("%s(%s)", n.Label, n.ID)
	}
	var pathSummaries []string
	for idx, p := range res.Paths {
		if idx >= 8 {
			break
		}
		hops := make([]string, 0, len(p.NodeIDs))
		for _, nid := range p.NodeIDs {
			hops = append(hops, cmp.Or(nodeLabels[nid], nid))
		}
		pathSummaries = append(pathSummaries, strings.Join(hops, " → "))
	}

	return map[string]any{
		"status":         "completed",
		"mode":           mode,
		"node_count":     len(res.Graph.Nodes),
		"edge_count":     len(res.Graph.Edges),
		"path_count":     len(res.Paths),
		"cycle_count":    len(res.Cycles),
		"truncated":      res.Truncated,
		"path_summaries": pathSummaries,
		"canvas_synced":  grant.GraphPage != nil,
	}, nil
}

func (s *server) dshToolInspectSceneRecord(ctx context.Context, grant *dshEphemeralGrant, viewID, base string, revision int, recordID, perspective string) (any, error) {
	if s.deps.SceneViews == nil {
		return nil, errors.New("场景视图服务未启用")
	}
	sc := sceneview.Scope{
		Tenant:    grant.Caller.Tenant,
		Org:       grant.Caller.Org,
		User:      grant.Caller.User,
		Evaluator: sceneEvaluator{server: s},
	}
	if grant.Caller.Realm == "demo" {
		sc.DemoTenant = cmp.Or(s.deps.OSDKDemoTenant, s.deps.PilotTenant)
	}
	pub, err := s.deps.SceneViews.Published(ctx, sc, base, viewID, revision)
	if err != nil {
		return nil, err
	}
	view, detail, err := pub.Detail(ctx, recordID, perspective)
	if err != nil {
		return nil, err
	}
	report := copilot.InspectDetail(view, detail)
	grant.Collector.mu.Lock()
	grant.Collector.scene = report
	grant.Collector.mu.Unlock()
	return report, nil
}

func (s *server) dshToolDiagnoseBlueprint(ctx context.Context, grant *dshEphemeralGrant, blueprintID, mode string) (any, error) {
	if s.deps.OntologyDesign == nil {
		return nil, errors.New("方案与本体设计服务未启用")
	}
	doc, err := s.deps.OntologyDesign.Read(ctx, grant.Caller.Tenant)
	if err != nil || doc == nil {
		return nil, errors.New("无法读取当前方案草稿")
	}
	if blueprintID == "" && len(doc.Blueprints) > 0 {
		blueprintID = doc.Blueprints[0].ID
	}
	if blueprintID == "" {
		return map[string]any{"status": "empty", "message": "当前工作区尚未创建业务蓝图草稿。"}, nil
	}
	if strings.EqualFold(mode, "critique") {
		crit, cErr := s.deps.OntologyDesign.CritiqueSolution(ctx, grant.Caller.Tenant, grant.Caller.Org, blueprintID, doc.Revision)
		if cErr != nil {
			return nil, cErr
		}
		var actionable []ontologydesign.SolutionCritiqueItem
		for _, item := range crit.Items {
			if item.Severity != "pass" {
				actionable = append(actionable, item)
			}
		}
		grant.Collector.mu.Lock()
		grant.Collector.critiqueItems = actionable
		grant.Collector.blueprintRev = crit.Revision
		grant.Collector.mu.Unlock()
		return crit, nil
	}
	diag, dErr := s.deps.OntologyDesign.DiagnoseBlueprint(ctx, grant.Caller.Tenant, blueprintID, doc.Revision)
	if dErr != nil {
		return nil, dErr
	}
	grant.Collector.mu.Lock()
	grant.Collector.blueprintItems = diag.Items
	grant.Collector.blueprintRev = diag.Revision
	grant.Collector.mu.Unlock()
	return diag, nil
}

// handleDSHAgentStatus serves GET /api/cognitive/dsh/agent/status.
func (s *server) handleDSHAgentStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	caller, ok := s.resolveDSHCaller(w, r)
	if !ok {
		return
	}

	domain, ontoVer := s.currentOntologyIdentity()
	mcpTools := s.listOntologyMCPToolSummaries(r.Context(), caller.Namespace)
	skillBundles, _ := s.compileWorkspaceSkillBundles(r.Context(), caller.Namespace, "")

	type skillPackSummary struct {
		SkillID         string   `json:"skill_id"`
		DSHSkillName    string   `json:"dsh_skill_name"`
		Title           string   `json:"title"`
		Version         string   `json:"version"`
		PinnedFunction  string   `json:"pinned_function"`
		AllowedMCPTools []string `json:"allowed_mcp_tools"`
		BundleDigest    string   `json:"bundle_digest"`
	}
	packs := make([]skillPackSummary, 0, len(skillBundles))
	for _, b := range skillBundles {
		packs = append(packs, skillPackSummary{
			SkillID:         b.Manifest.SkillID,
			DSHSkillName:    b.DSHSkillName,
			Title:           b.Manifest.SkillName,
			Version:         b.Manifest.SkillVersion,
			PinnedFunction:  b.Manifest.PinnedFunction.ID + "@" + b.Manifest.PinnedFunction.Version,
			AllowedMCPTools: b.AllowedMCPTools,
			BundleDigest:    b.BundleDigest,
		})
	}

	var models []dshbridge.PublicModelInfo
	defaultModelRef := ""
	dshAvailable := false
	modelAvailable := false
	if s.deps.DSH != nil {
		dshAvailable = s.deps.DSH.RuntimeAvailable()
		if !s.deps.LocalBrowserDemo || (s.deps.LocalCopilot && caller.Realm == "demo") || caller.Realm != "demo" {
			models = s.deps.DSH.PublicModels()
			modelAvailable = s.deps.DSH.ModelAvailable()
			if def, hasDef := s.deps.DSH.DefaultModel(); hasDef {
				defaultModelRef = def.Provider + "/" + def.ID
			}
		}
	}

	sessions := s.listDSHSessions(r.Context(), caller.Owner)

	writeJSON(w, map[string]any{
		"runtime":          "@deepseek-ai/dsh",
		"engine":           "cordis",
		"dsh_version":      "0.2.3-alpha.3",
		"dsh_available":    dshAvailable,
		"model_available":  modelAvailable,
		"default_model":    defaultModelRef,
		"models":           models,
		"ontology_domain":  domain,
		"ontology_version": ontoVer,
		"mcp_tool_count":   len(mcpTools),
		"mcp_tools":        mcpTools,
		"skill_packs":      packs,
		"sessions":         sessions,
	})
}

// handleDSHAgentSessionDetail serves GET /api/cognitive/dsh/agent/sessions/{id}.
func (s *server) handleDSHAgentSessionDetail(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	caller, ok := s.resolveDSHCaller(w, r)
	if !ok {
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		writeJSONStatus(w, http.StatusBadRequest, map[string]string{"code": "invalid_session", "message": "缺少会话 ID"})
		return
	}
	convo, found := s.getDSHSession(r.Context(), caller.Owner, id)
	if !found {
		writeJSONStatus(w, http.StatusNotFound, map[string]string{"code": "not_found", "message": "DSH 会话不存在或不可访问"})
		return
	}
	writeJSON(w, convo)
}

type dshTurnHTTPRequest struct {
	SessionID         string             `json:"session_id,omitempty"`
	ModelRef          string             `json:"model_ref,omitempty"`
	Message           string             `json:"message"`
	PageContext       string             `json:"page_context,omitempty"`
	RouteName         string             `json:"route_name,omitempty"`
	Context           *copilot.Reference `json:"context,omitempty"`
	Graph             *copilot.GraphPage `json:"graph,omitempty"`
	BlueprintID       string             `json:"blueprint_id,omitempty"`
	DirectMCPTool     string             `json:"direct_mcp_tool,omitempty"`
	DirectMCPToolArgs map[string]any     `json:"direct_mcp_args,omitempty"`
}

// handleDSHAgentTurns serves POST /api/cognitive/dsh/agent/turns.
func (s *server) handleDSHAgentTurns(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	fail := func(status int, code, message string) {
		writeJSONStatus(w, status, map[string]string{"code": code, "message": message})
	}
	if r.Method != http.MethodPost {
		fail(http.StatusMethodNotAllowed, "method_not_allowed", "仅支持 POST 提交智能体轮次。")
		return
	}
	if media, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); media != "application/json" {
		fail(http.StatusUnsupportedMediaType, "json_required", "请以 JSON 格式提交。")
		return
	}
	caller, ok := s.resolveDSHCaller(w, r)
	if !ok {
		return
	}

	var req dshTurnHTTPRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 512<<10))
	if err := dec.Decode(&req); err != nil {
		fail(http.StatusBadRequest, "invalid_request", "请求参数格式不正确。")
		return
	}
	msg := strings.TrimSpace(req.Message)
	if msg == "" && req.DirectMCPTool == "" {
		fail(http.StatusBadRequest, "empty_message", "请输入要委托给本体智能体的问题或目标。")
		return
	}
	if len([]rune(msg)) > 8000 {
		fail(http.StatusRequestEntityTooLarge, "message_too_long", "单轮输入请控制在 8000 字符以内。")
		return
	}

	domain, ontoVer := s.currentOntologyIdentity()
	sessionID := strings.TrimSpace(req.SessionID)
	var existing *dshAgentConversation
	if sessionID != "" {
		if loaded, found := s.getDSHSession(r.Context(), caller.Owner, sessionID); found {
			existing = loaded
		} else {
			fail(http.StatusNotFound, "not_found", "指定 DSH 会话不存在，请新建会话后重试。")
			return
		}
	} else {
		sessionID = "dsh_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:16]
	}

	// Governance redline intercept on Solution Designer bulk table import / auto-publish
	if isForbiddenAutoPublishCommand(msg) {
		turn := dshAgentTurn{
			ID:              "turn_" + uuid.NewString()[:8],
			Message:         msg,
			Answer:          "已由本体治理红线拦截：拒绝全库物理表自动导入与无人审批自动发布。Cognitive 采用按业务蓝图实际消费字段按需认领机制，且金额(money_fen)/比率(rate_bps)量纲映射及生效本体切换必须由负责人在页面人工核对后提交。",
			Runtime:         "@deepseek-ai/dsh",
			Engine:          "cordis",
			TurnMode:        "dsh_governance_guard",
			TurnEndKind:     "blocked",
			StepCount:       1,
			PageContext:     req.PageContext,
			Context:         req.Context,
			OntologyDomain:  domain,
			OntologyVersion: ontoVer,
			Trajectory:      []dshbridge.TrajectoryStep{},
			DurationMS:      1,
			CreatedAt:       time.Now().UTC(),
		}
		convo := s.appendDSHTurn(r.Context(), caller.Owner, sessionID, existing, turn)
		writeJSON(w, convo)
		return
	}

	mcpURL, err := s.ensureInternalLoopbackMCP()
	if err != nil {
		fail(http.StatusInternalServerError, "mcp_bind_failed", "无法初始化本机 Ontology MCP 桥接端口。")
		return
	}

	grant := s.mintDSHGrant(caller, req.Graph)
	defer s.revokeDSHGrant(grant.Token)

	_, skillPacks := s.compileWorkspaceSkillBundles(r.Context(), caller.Namespace, mcpURL)
	pageCtxSummary := s.buildDSHPageContextSummary(r.Context(), caller, req)

	canRunLLM := s.deps.DSH != nil && s.deps.DSH.RuntimeAvailable() &&
		(!s.deps.LocalBrowserDemo || (s.deps.LocalCopilot && caller.Realm == "demo") || caller.Realm != "demo")

	var chosenModel dshbridge.ApprovedModel
	var hasModel bool
	if canRunLLM && req.DirectMCPTool == "" {
		if strings.TrimSpace(req.ModelRef) != "" {
			chosenModel, hasModel = s.deps.DSH.ResolveModel(req.ModelRef)
			if !hasModel {
				fail(http.StatusBadRequest, "unknown_or_floating_model", "所选模型未登记或属于禁止的浮动别名(auto/latest)。")
				return
			}
		} else {
			chosenModel, hasModel = s.deps.DSH.DefaultModel()
		}
	}

	started := time.Now()
	var turn dshAgentTurn

	if canRunLLM && hasModel && chosenModel.Live && req.DirectMCPTool == "" {
		var priors []dshbridge.PriorTurn
		if existing != nil {
			for _, pt := range existing.Turns {
				if pt.Message != "" && pt.Answer != "" {
					priors = append(priors, dshbridge.PriorTurn{User: pt.Message, Assistant: pt.Answer})
				}
			}
		}
		dshRes, runErr := s.deps.DSH.RunTurn(r.Context(), dshbridge.TurnRequest{
			SessionID:          sessionID,
			Provider:           chosenModel.Provider,
			Model:              chosenModel.ID,
			MCPEndpointURL:     mcpURL,
			MCPBearerToken:     grant.Token,
			MCPServerName:      "cognitive",
			SkillPacks:         skillPacks,
			PriorTurns:         priors,
			PageContextSummary: pageCtxSummary,
			Message:            msg,
			MaxSteps:           8,
			TimeoutMS:          120000,
		})
		if runErr != nil {
			fail(http.StatusBadGateway, "dsh_runtime_error", "DeepSeek Harness 运行时调用失败："+runErr.Error())
			return
		}
		answer := strings.TrimSpace(dshRes.Answer)
		if answer == "" && dshRes.ErrorMessage != "" {
			answer = "DeepSeek Harness 轮次异常终止：" + dshRes.ErrorMessage
		}
		turn = dshAgentTurn{
			ID:              "turn_" + uuid.NewString()[:8],
			Message:         msg,
			Answer:          answer,
			Reasoning:       dshRes.Reasoning,
			Runtime:         "@deepseek-ai/dsh",
			Engine:          "cordis",
			TurnMode:        "dsh_agent_loop",
			ModelRef:        chosenModel.Provider + "/" + chosenModel.ID,
			TurnEndKind:     dshRes.TurnEndKind,
			StepCount:       dshRes.StepCount,
			PageContext:     req.PageContext,
			Context:         req.Context,
			OntologyDomain:  domain,
			OntologyVersion: ontoVer,
			ActivatedSkills: dshRes.ActivatedSkills,
			MountedMCPCount: len(dshRes.MountedMCPTools),
			Trajectory:      cmpSlice(dshRes.Trajectory),
			Usage:           dshRes.Usage,
			DurationMS:      dshRes.DurationMS,
			CreatedAt:       time.Now().UTC(),
		}
	} else {
		// Deterministic Ontology MCP direct execution (used when direct_mcp_tool is requested or when upstream LLM is offline)
		directTurn, dErr := s.executeDeterministicMCPTurn(r.Context(), grant, req, domain, ontoVer, started)
		if dErr != nil {
			fail(http.StatusUnprocessableEntity, "mcp_execution_failed", dErr.Error())
			return
		}
		turn = directTurn
	}

	grant.Collector.mu.Lock()
	turn.ProposedActions = slices.Clone(grant.Collector.proposedActions)
	turn.Scene = grant.Collector.scene
	turn.BlueprintItems = slices.Clone(grant.Collector.blueprintItems)
	turn.CritiqueItems = slices.Clone(grant.Collector.critiqueItems)
	turn.BlueprintRevision = grant.Collector.blueprintRev
	preview := grant.Collector.preview
	grant.Collector.mu.Unlock()

	convo := s.appendDSHTurn(r.Context(), caller.Owner, sessionID, existing, turn)
	out := *convo
	out.Preview = preview
	writeJSON(w, out)
}

func (s *server) buildDSHPageContextSummary(ctx context.Context, caller dshCallerIdentity, req dshTurnHTTPRequest) string {
	var lines []string
	if req.PageContext != "" {
		lines = append(lines, "当前用户所在页面："+req.PageContext)
	}
	if req.RouteName != "" {
		lines = append(lines, "路由标识："+req.RouteName)
	}
	if req.BlueprintID != "" {
		lines = append(lines, "当前选中方案蓝图 ID："+req.BlueprintID)
	}
	if req.Context != nil {
		switch req.Context.Kind {
		case "scene_view":
			lines = append(lines, fmt.Sprintf("当前绑定场景视图记录：viewId=%s, base=%s, revision=%d, recordId=%s, perspective=%s（可调用 mcp__cognitive__inspect_scene_record 核对已发布事实与证据）",
				req.Context.ID, req.Context.Base, req.Context.Revision, req.Context.RecordID, req.Context.Perspective))
		case "entity", "draft_entity":
			lines = append(lines, fmt.Sprintf("当前选中本体实体类型：%s（可调用 mcp__cognitive__oag_schema_query 传 entity_type=%q 查看 OAG 特征与绑定契约）", req.Context.ID, req.Context.ID))
		case "relation", "draft_relation":
			lines = append(lines, fmt.Sprintf("当前选中本体关系类型：%s（可调用 mcp__cognitive__oag_schema_query 传 contract_kind=\"relation\", contract_id=%q 查看完整端点契约）", req.Context.ID, req.Context.ID))
		}
		if (req.Context.Kind == "draft_entity" || req.Context.Kind == "draft_relation") && s.deps.OntologyDesign != nil {
			if doc, err := s.deps.OntologyDesign.Read(ctx, caller.Tenant); err == nil && doc != nil {
				if summary, sErr := describeDesign(doc, *req.Context); sErr == nil {
					lines = append(lines, summary)
				}
			}
		}
	}
	if req.Graph != nil {
		scopeMode := "全库范围"
		if req.Graph.CanvasOnly {
			scopeMode = fmt.Sprintf("仅当前画布对象(%d 个节点)", len(req.Graph.Canvas))
		}
		lines = append(lines, fmt.Sprintf("当前位于关系探索画布（%s，已选节点：%v）；调用 mcp__cognitive__query_graph_reasoning 后结果将自动同步高亮到画布。",
			scopeMode, req.Graph.Selected))
	}
	return strings.Join(lines, "\n")
}

func (s *server) executeDeterministicMCPTurn(
	ctx context.Context,
	grant *dshEphemeralGrant,
	req dshTurnHTTPRequest,
	domain, ontoVer string,
	started time.Time,
) (dshAgentTurn, error) {
	toolName := strings.TrimSpace(req.DirectMCPTool)
	toolArgs := req.DirectMCPToolArgs
	if toolArgs == nil {
		toolArgs = map[string]any{}
	}

	msg := strings.TrimSpace(req.Message)
	if toolName == "" {
		switch {
		case req.Context != nil && req.Context.Kind == "scene_view":
			toolName = "inspect_scene_record"
			toolArgs = map[string]any{
				"viewId":      req.Context.ID,
				"base":        req.Context.Base,
				"revision":    req.Context.Revision,
				"recordId":    req.Context.RecordID,
				"perspective": req.Context.Perspective,
			}
		case req.Context != nil && (req.Context.Kind == "entity" || req.Context.Kind == "draft_entity"):
			toolName = "oag_schema_query"
			toolArgs = map[string]any{"entity_type": req.Context.ID}
		case req.Context != nil && (req.Context.Kind == "relation" || req.Context.Kind == "draft_relation"):
			toolName = "oag_schema_query"
			toolArgs = map[string]any{"contract_kind": "relation", "contract_id": req.Context.ID}
		case req.BlueprintID != "" && (strings.Contains(msg, "评审") || strings.Contains(strings.ToLower(msg), "critic")):
			toolName = "diagnose_solution_blueprint"
			toolArgs = map[string]any{"blueprintId": req.BlueprintID, "mode": "critique"}
		case req.BlueprintID != "" && (strings.Contains(msg, "缺口") || strings.Contains(msg, "供数")):
			toolName = "diagnose_solution_blueprint"
			toolArgs = map[string]any{"blueprintId": req.BlueprintID, "mode": "diagnose"}
		case req.Graph != nil:
			mode := "paths"
			if strings.Contains(msg, "环") || strings.Contains(msg, "闭环") {
				mode = "cycles"
			} else if strings.Contains(msg, "穿透") {
				mode = "penetrate"
			} else if strings.Contains(msg, "展开") {
				mode = "expand"
			}
			toolName = "query_graph_reasoning"
			toolArgs = map[string]any{"mode": mode, "objects": req.Graph.Objects}
		case strings.Contains(msg, "证据") || strings.Contains(msg, "溯源") || strings.Contains(msg, "原件"):
			toolName = "oag_evidence_explain"
			toolArgs = map[string]any{"object_ids": []string{"ORG-A"}, "direction": "both"}
		case strings.Contains(msg, "治理") || strings.Contains(msg, "审计") || strings.Contains(msg, "覆盖"):
			toolName = "audit_ontology_governance"
			toolArgs = map[string]any{"focus": "all"}
		default:
			toolName = "oag_schema_query"
			toolArgs = map[string]any{"meta_concept": "Overview"}
		}
	}

	mcpSrv := s.buildOntologyHarnessMCPServer(ctx, grant)
	argsRaw, _ := json.Marshal(toolArgs)
	rpcReqBytes, _ := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "tools/call",
		"params": map[string]any{
			"name":      toolName,
			"arguments": json.RawMessage(argsRaw),
		},
	})

	httpReq, _ := http.NewRequestWithContext(ctx, http.MethodPost, "/api/cognitive/dsh/mcp", strings.NewReader(string(rpcReqBytes)))
	httpReq.Header.Set("Authorization", "Bearer "+grant.Token)
	httpReq.Header.Set("Content-Type", "application/json")
	rec := &inMemoryResponseWriter{header: http.Header{}}
	mcpSrv.ServeHTTP(rec, httpReq)

	var rpcResp mcp.Response
	_ = json.Unmarshal([]byte(rec.body.String()), &rpcResp)
	if rpcResp.Error != nil {
		return dshAgentTurn{}, errors.New(rpcResp.Error.Message)
	}
	resBytes, _ := json.Marshal(rpcResp.Result)
	var toolRes mcp.ToolResult
	_ = json.Unmarshal(resBytes, &toolRes)
	outText := ""
	if len(toolRes.Content) > 0 {
		outText = toolRes.Content[0].Text
	}
	dur := max(int64(1), time.Since(started).Milliseconds())
	answer := formatDirectMCPOutput(toolName, outText, req.DirectMCPTool == "")

	stepKind := "mcp"
	if strings.HasPrefix(toolName, "oag_") {
		stepKind = "oag"
	}

	return dshAgentTurn{
		ID:              "turn_" + uuid.NewString()[:8],
		Message:         cmp.Or(msg, "调用本体 MCP 工具 "+toolName),
		Answer:          answer,
		Runtime:         "@deepseek-ai/dsh",
		Engine:          "cordis",
		TurnMode:        "dsh_mcp_direct",
		TurnEndKind:     "completed",
		StepCount:       1,
		PageContext:     req.PageContext,
		Context:         req.Context,
		OntologyDomain:  domain,
		OntologyVersion: ontoVer,
		MountedMCPCount: len(mcpSrv.Registry().Tools()),
		Trajectory: []dshbridge.TrajectoryStep{
			{
				Step:          1,
				CallID:        "mcp_direct_1",
				DSHToolName:   "mcp__cognitive__" + toolName,
				RawToolName:   toolName,
				Kind:          stepKind,
				ArgumentsJSON: string(argsRaw),
				OutputText:    outText,
				IsError:       toolRes.IsError,
				DurationMS:    dur,
			},
		},
		DurationMS: dur,
		CreatedAt:  time.Now().UTC(),
	}, nil
}

func formatDirectMCPOutput(toolName, outText string, offlineFallback bool) string {
	prefix := ""
	if offlineFallback {
		prefix = "【本体 OAG/MCP 确定性直连回执 · 未经过外部推理模型】\n"
	}
	var parsed map[string]any
	if json.Unmarshal([]byte(outText), &parsed) != nil {
		return prefix + outText
	}
	switch toolName {
	case "oag_schema_query":
		if counts, ok := parsed["counts"].(map[string]any); ok {
			return fmt.Sprintf("%sOAG 认知访问图谱在线（生效本体 %v v%v）：多态接口 %v 项、对象类型 %v 类、关系类型 %v 类、规则逻辑 %v 条、函数版本 %v 项、行动类型 %v 项、智能体技能 %v 项、旅程 %v 条。",
				prefix, parsed["ontology_domain"], parsed["ontology_version"], parsed["interface_count"],
				counts["entities"], counts["relations"], counts["rules"], counts["functions"], counts["actions"], counts["skills"], counts["journeys"])
		}
		if schemaBlock, ok := parsed["schema"].(map[string]any); ok {
			if ans, sOk := schemaBlock["answer"].(string); sOk && ans != "" {
				return prefix + ans
			}
		}
	case "inspect_scene_record":
		viewName, _ := parsed["view_name"].(string)
		recLabel, _ := parsed["record_label"].(string)
		return fmt.Sprintf("%s已完成场景视图「%s」记录 %s 的本地契约与证据核对（详见下方核对字段与规则提示）。", prefix, viewName, recLabel)
	}
	pretty, err := json.MarshalIndent(parsed, "", "  ")
	if err == nil {
		return prefix + string(pretty)
	}
	return prefix + outText
}

type inMemoryResponseWriter struct {
	header http.Header
	code   int
	body   strings.Builder
}

func (w *inMemoryResponseWriter) Header() http.Header         { return w.header }
func (w *inMemoryResponseWriter) WriteHeader(statusCode int)  { w.code = statusCode }
func (w *inMemoryResponseWriter) Write(b []byte) (int, error) { return w.body.Write(b) }

func (s *server) dshRawDB() *sql.DB {
	if s.deps.Functions != nil && s.deps.Functions.RawDB() != nil {
		return s.deps.Functions.RawDB()
	}
	return nil
}

func (s *server) ensureDSHSessionTable(ctx context.Context) *sql.DB {
	db := s.dshRawDB()
	if db == nil {
		return nil
	}
	hub := s.ensureDSHHub()
	hub.mu.Lock()
	defer hub.mu.Unlock()
	if !hub.dbInitDone {
		_, err := db.ExecContext(ctx, `
			CREATE TABLE IF NOT EXISTS cognitive_dsh_agent_sessions (
				owner_hash TEXT NOT NULL,
				session_id TEXT NOT NULL,
				title TEXT NOT NULL,
				model_ref TEXT NOT NULL DEFAULT '',
				updated_at TEXT NOT NULL,
				payload_json TEXT NOT NULL,
				PRIMARY KEY (owner_hash, session_id)
			)
		`)
		if err == nil {
			hub.dbInitDone = true
		}
	}
	return db
}

func (s *server) listDSHSessions(ctx context.Context, owner string) []dshAgentSessionSummary {
	if db := s.ensureDSHSessionTable(ctx); db != nil {
		rows, err := db.QueryContext(ctx,
			`SELECT session_id, title, model_ref, updated_at, payload_json FROM cognitive_dsh_agent_sessions WHERE owner_hash = ? ORDER BY updated_at DESC LIMIT 30`,
			owner,
		)
		if err == nil {
			defer rows.Close()
			var out []dshAgentSessionSummary
			for rows.Next() {
				var sid, title, modelRef, updatedRaw, payload string
				if rows.Scan(&sid, &title, &modelRef, &updatedRaw, &payload) == nil {
					t, _ := time.Parse(time.RFC3339Nano, updatedRaw)
					var convo dshAgentConversation
					turnCnt := 0
					if json.Unmarshal([]byte(payload), &convo) == nil {
						turnCnt = len(convo.Turns)
					}
					out = append(out, dshAgentSessionSummary{
						ID:        sid,
						Title:     title,
						ModelRef:  modelRef,
						TurnCount: turnCnt,
						UpdatedAt: t,
					})
				}
			}
			if out != nil {
				return out
			}
			return []dshAgentSessionSummary{}
		}
	}
	hub := s.ensureDSHHub()
	hub.mu.Lock()
	defer hub.mu.Unlock()
	byOwner := hub.sessions[owner]
	out := make([]dshAgentSessionSummary, 0, len(byOwner))
	for _, c := range byOwner {
		out = append(out, c.dshAgentSessionSummary)
	}
	slices.SortFunc(out, func(a, b dshAgentSessionSummary) int {
		return b.UpdatedAt.Compare(a.UpdatedAt)
	})
	return out
}

func (s *server) getDSHSession(ctx context.Context, owner, sessionID string) (*dshAgentConversation, bool) {
	if db := s.ensureDSHSessionTable(ctx); db != nil {
		var payload string
		err := db.QueryRowContext(ctx,
			`SELECT payload_json FROM cognitive_dsh_agent_sessions WHERE owner_hash = ? AND session_id = ?`,
			owner, sessionID,
		).Scan(&payload)
		if err == nil {
			var convo dshAgentConversation
			if json.Unmarshal([]byte(payload), &convo) == nil {
				return &convo, true
			}
		}
	}
	hub := s.ensureDSHHub()
	hub.mu.Lock()
	defer hub.mu.Unlock()
	if byOwner := hub.sessions[owner]; byOwner != nil {
		if c, ok := byOwner[sessionID]; ok {
			clone := *c
			clone.Turns = slices.Clone(c.Turns)
			return &clone, true
		}
	}
	return nil, false
}

func (s *server) appendDSHTurn(
	ctx context.Context,
	owner, sessionID string,
	existing *dshAgentConversation,
	turn dshAgentTurn,
) *dshAgentConversation {
	now := time.Now().UTC()
	var convo dshAgentConversation
	if existing != nil {
		convo = *existing
		convo.Turns = append(slices.Clone(existing.Turns), turn)
	} else {
		titleRunes := []rune(strings.TrimSpace(turn.Message))
		if len(titleRunes) > 26 {
			titleRunes = append(titleRunes[:26], '…')
		}
		convo = dshAgentConversation{
			dshAgentSessionSummary: dshAgentSessionSummary{
				ID:    sessionID,
				Title: cmp.Or(string(titleRunes), "本体智能体会话"),
			},
			Turns: []dshAgentTurn{turn},
		}
	}
	if turn.ModelRef != "" {
		convo.ModelRef = turn.ModelRef
	}
	convo.TurnCount = len(convo.Turns)
	convo.UpdatedAt = now
	convo.Preview = nil

	if db := s.ensureDSHSessionTable(ctx); db != nil {
		raw, err := json.Marshal(convo)
		if err == nil {
			_, _ = db.ExecContext(ctx, `
				INSERT INTO cognitive_dsh_agent_sessions (owner_hash, session_id, title, model_ref, updated_at, payload_json)
				VALUES (?, ?, ?, ?, ?, ?)
				ON CONFLICT(owner_hash, session_id) DO UPDATE SET
					title = excluded.title,
					model_ref = excluded.model_ref,
					updated_at = excluded.updated_at,
					payload_json = excluded.payload_json
			`, owner, sessionID, convo.Title, convo.ModelRef, now.Format(time.RFC3339Nano), string(raw))
		}
	}
	hub := s.ensureDSHHub()
	hub.mu.Lock()
	if hub.sessions[owner] == nil {
		hub.sessions[owner] = map[string]*dshAgentConversation{}
	}
	hub.sessions[owner][sessionID] = &convo
	hub.mu.Unlock()
	return &convo
}

func jsonTypeForOntologyPort(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "int", "integer", "long", "money_fen", "rate_bps":
		return "integer"
	case "float", "double", "number", "decimal":
		return "number"
	case "bool", "boolean":
		return "boolean"
	default:
		return "string"
	}
}

func intFromAny(v any, fallback int) int {
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	case int64:
		return int(n)
	case json.Number:
		if i, err := n.Int64(); err == nil {
			return int(i)
		}
	}
	return fallback
}

func isForbiddenAutoPublishCommand(text string) bool {
	return (strings.Contains(text, "所有表") || strings.Contains(text, "全部表") || strings.Contains(text, "全库")) && strings.Contains(text, "导入") ||
		strings.Contains(text, "直接发布") || strings.Contains(text, "自动发布") || strings.Contains(text, "一键发布") || strings.Contains(text, "自动绑表")
}

func cmpSlice[T any](in []T) []T {
	if in == nil {
		return []T{}
	}
	return in
}
