package factory

import (
	"context"
	"errors"
	"fmt"

	capabilityruntime "dintal.io/harvest/aip/capability"
	"dintal.io/harvest/aip/recommend"
	"dintal.io/harvest/foundry/snapshot"
	platformcard "dintal.io/harvest/platform/card"
	"dintal.io/harvest/platform/pagination"
)

// AIWorkbenchService 实现熔炉坊（AI Forge）应用服务，契约见 30-interface/ai-workbench.md v1.0。
//
// 熔炉坊是 FDE 的设计态应用服务，本身不拥有领域事实：它编排语义层能力（ontology/intent/km），
// 写操作一律生成 ChangeProposal，经确认后由 owning context 执行写入。
//
// 红线（spec §Red Lines + 契约 §禁止）：
//   - confirm 是唯一写入口且只翻转内存提案状态，绝不写本体主线——本 service 结构上不持有
//     OAGClient/Registry，从源头杜绝（Acceptance A12）。
//   - discover-metrics 候选不直接落库，必须经 confirm 写入术语库。
//   - dry_run / publish_check 卡片标 phase=2，不作为 Phase 1 必需链路（Acceptance A13）。
type AIWorkbenchService struct {
	snapshot snapshot.Provider
	store    *MemAIWorkbenchStore
	router   CardIntentRouter                           // 语义匹配:应用描述 → Capability(可选,nil 时 GenerateCards 不可用)
	dryRun   *capabilityruntime.CapabilityDryRunService // 引擎投影:Capability → capabilityruntime.CapabilityTrace
	engine   *recommend.Engine                          // 推荐引擎(指标探查等);nil 时 lazy 构建默认引擎
	vocab    recommend.TermLookup                       // 已有术语/指标(L1 类比);可选,nil 时 L1 降级
	cache    recommend.RecommendationStore              // L2 数据画像缓存(调度器预计算);nil 时 L2 无结果
}

// WithVocab 注入术语库适配器，使指标探查的 L1 类比探针可用。返回自身以便链式装配。
func (s *AIWorkbenchService) WithVocab(v recommend.TermLookup) *AIWorkbenchService {
	s.vocab = v
	return s
}

// WithRecommendCache 注入 L2 数据画像缓存（调度器预计算写入，实时读）。返回自身。
func (s *AIWorkbenchService) WithRecommendCache(c recommend.RecommendationStore) *AIWorkbenchService {
	s.cache = c
	return s
}

// WithEngine 注入已装配好的推荐引擎（含 L3 Refiner）。
// 不注入时 metricEngine() lazy 构建 NewDefaultEngine(nil)，退化到 L0/L1/L2 确定性结果。
// 注入后熔炉坊指标探查与平台能力清单看同一引擎，L3 语义精修生效。返回自身。
func (s *AIWorkbenchService) WithEngine(e *recommend.Engine) *AIWorkbenchService {
	s.engine = e
	return s
}

// CardIntentRouter 语义匹配抽象:把一段应用描述匹配到本体已定义的 Capability。
// 用接口包一层,real adapter 包 intent.Router(L0/L2/L3),测试可 mock。
type CardIntentRouter interface {
	Route(query string) CardRouteResult
}

// CardRouteResult 语义匹配结果,带可追溯字段。
type CardRouteResult struct {
	CapabilityID string // 命中的能力(空=未匹配)
	Confidence   float64
	ResolvedBy   string // rule/embedding/llm —— 可追溯:哪层匹配的
}

func NewAIWorkbenchService(snap snapshot.Provider, store *MemAIWorkbenchStore, router CardIntentRouter, dryRun *capabilityruntime.CapabilityDryRunService) *AIWorkbenchService {
	return &AIWorkbenchService{snapshot: snap, store: store, router: router, dryRun: dryRun}
}

// --- Sentinel 错误（transport 层按类映射 HTTP 状态码）---

var (
	ErrWorkbenchNotFound      = errors.New("ai-workbench: not found")              // → 404
	ErrWorkbenchConflict      = errors.New("ai-workbench: conflict")               // → 409
	ErrWorkbenchBadRequest    = errors.New("ai-workbench: bad request")            // → 400
	ErrWorkbenchUnprocessable = errors.New("ai-workbench: unprocessable document") // → 422
)

// --- scenario ---

// Scenario 会话场景大类，创建会话时确定，不可中途切换（契约 §场景）。
type Scenario string

const (
	ScenarioOntologyModeling Scenario = "ontology_modeling"
	ScenarioMetricDesign     Scenario = "metric_design"
	ScenarioAppConfig        Scenario = "app_config"
	ScenarioExploration      Scenario = "exploration"
)

// validScenario 校验 scenario 是否为契约枚举之一。
func validScenario(s Scenario) bool {
	switch s {
	case ScenarioOntologyModeling, ScenarioMetricDesign, ScenarioAppConfig, ScenarioExploration:
		return true
	}
	return false
}

// scenarioToolScope 由 scenario 派生底部工具栏（契约 §1/§2 tool_scope）。
func scenarioToolScope(s Scenario) []string {
	switch s {
	case ScenarioMetricDesign:
		return []string{"upload_table", "view_terms"}
	case ScenarioOntologyModeling:
		return []string{"data_scan", "ontology_proposal", "view_terms"}
	case ScenarioAppConfig:
		return []string{"view_capabilities", "configure_app"}
	case ScenarioExploration:
		return []string{"view_terms", "diagnose"}
	default:
		return []string{}
	}
}

// scenarioOpening 由 scenario 派生开场白（契约 §1 opening_message）。
func scenarioOpening(s Scenario) string {
	switch s {
	case ScenarioMetricDesign:
		return "📊 指标设计模式。请拖入原始数据表，或描述你要设计的指标体系。"
	case ScenarioOntologyModeling:
		return "🧱 本体建模模式。请选择或扫描原始数据源，我会从中梳理对象、关系与逻辑候选。"
	case ScenarioAppConfig:
		return "🛠 应用配置模式。描述你要发布到展览坊的应用，我会基于已定义能力配置。"
	case ScenarioExploration:
		return "🔍 探索诊断模式（只读）。描述你想了解的业务问题，我会诊断本体缺口。"
	default:
		return "请描述你的工作目标。"
	}
}

// --- DTO（契约形态）---

// WorkbenchSession 是熔炉坊会话聚合根（契约 §1/§2）。
type WorkbenchSession struct {
	SessionID        string              `json:"session_id"`
	Scenario         Scenario            `json:"scenario"`
	Title            string              `json:"title"`
	ModelPack        WorkbenchModelPack  `json:"model_pack"`
	Status           string              `json:"status"` // active | archived
	OpeningMessage   string              `json:"opening_message,omitempty"`
	ToolScope        []string            `json:"tool_scope"`
	Context          WorkbenchSessionCtx `json:"context"`
	PendingProposals int                 `json:"pending_proposals"`
	Stats            WorkbenchStats      `json:"stats"`
	CreatedAt        string              `json:"created_at"`
}

type WorkbenchModelPack struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Version string `json:"version"`
}

// WorkbenchSessionCtx 是会话信息接口里的上下文摘要（契约 §2 context.loaded）。
type WorkbenchSessionCtx struct {
	Loaded []WorkbenchCtxSummary `json:"loaded"`
}

type WorkbenchCtxSummary struct {
	Type    string `json:"type"`
	ID      string `json:"id"`
	Summary string `json:"summary,omitempty"`
}

type WorkbenchStats struct {
	Cards  int `json:"cards"`
	Tokens int `json:"tokens"`
}

// CreateSessionRequest 新建会话请求（契约 §1）。
type CreateSessionRequest struct {
	Scenario    Scenario `json:"scenario"`
	Title       string   `json:"title"`
	ModelPackID string   `json:"model_pack_id"`
}

// PostMessageRequest 发消息请求（契约 §3）。
type PostMessageRequest struct {
	Content     string   `json:"content"`
	Attachments []string `json:"attachments,omitempty"`
}

// PostMessageResponse 发消息响应：消息 + 子意图 + 编排卡片（契约 §3）。
type PostMessageResponse struct {
	Message WorkbenchMessage    `json:"message"`
	Intent  WorkbenchIntent     `json:"intent"`
	Cards   []platformcard.Card `json:"cards"`
}

type WorkbenchMessage struct {
	ID      string `json:"id"`
	Role    string `json:"role"` // ai | user
	Content string `json:"content"`
}

// WorkbenchIntent 会话内子意图（供卡片编排，非用户可见，契约 §3）。
type WorkbenchIntent struct {
	Type       string  `json:"type"` // diagnose|generate_proposal|discover_metrics|config_app|lookup|chitchat
	Confidence float64 `json:"confidence"`
}

// WorkbenchEntity 会话可用实体（消费 Ontology Model，契约 §4）。
type WorkbenchEntity struct {
	ID            string `json:"id"`
	Label         string `json:"label"`
	Domain        string `json:"domain"`
	PropertyCount int    `json:"property_count"`
	RelationCount int    `json:"relation_count"`
}

// ConfirmProposalRequest 提案确认请求（契约 §7）。
type ConfirmProposalRequest struct {
	Decision           string   `json:"decision"` // confirm | reject | revise
	SelectedCandidates []string `json:"selected_candidates,omitempty"`
}

// ConfirmProposalResponse 提案确认响应（契约 §7）。
type ConfirmProposalResponse struct {
	Status           string                    `json:"status"` // written | rejected | pending
	ChangeRecord     *WorkbenchChangeRecord    `json:"change_record,omitempty"`
	Candidates       []MetricCandidate         `json:"candidates,omitempty"` // revise 时返回
	ValidationResult WorkbenchValidationResult `json:"validation_result"`
}

type WorkbenchChangeRecord struct {
	ProposalID string                 `json:"proposal_id"`
	Written    []WorkbenchWrittenTerm `json:"written"`
}

type WorkbenchWrittenTerm struct {
	Term     string `json:"term"`
	TermType string `json:"term_type"`
	Target   string `json:"target"`
}

type WorkbenchValidationResult struct {
	Passed   bool     `json:"passed"`
	Warnings []string `json:"warnings"`
}

// --- 会话生命周期 ---

// CreateSession 新建会话（契约 §1）。scenario 非法返回 ErrWorkbenchBadRequest。
func (s *AIWorkbenchService) CreateSession(ctx context.Context, req CreateSessionRequest) (*WorkbenchSession, error) {
	if !validScenario(req.Scenario) {
		return nil, fmt.Errorf("%w: scenario %q invalid", ErrWorkbenchBadRequest, req.Scenario)
	}
	sess := &WorkbenchSession{
		SessionID:      newWorkbenchID("sess"),
		Scenario:       req.Scenario,
		Title:          req.Title,
		ModelPack:      s.currentModelPack(),
		Status:         "active",
		OpeningMessage: scenarioOpening(req.Scenario),
		ToolScope:      scenarioToolScope(req.Scenario),
		Context:        WorkbenchSessionCtx{Loaded: []WorkbenchCtxSummary{}},
		Stats:          WorkbenchStats{Cards: 0, Tokens: 0},
		CreatedAt:      nowRFC3339(),
	}
	// model_pack 默认加载进上下文（契约 §2 context.loaded 含 model_pack）。
	if sess.ModelPack.ID != "" {
		sess.Context.Loaded = append(sess.Context.Loaded, WorkbenchCtxSummary{
			Type: "model_pack", ID: sess.ModelPack.ID,
			Summary: s.modelPackSummary(),
		})
	}
	s.store.PutSession(sess)
	return sess, nil
}

// GetSession 返回会话信息（契约 §2）。model_pack 取自当前本体快照，不硬编码行业包。
func (s *AIWorkbenchService) GetSession(ctx context.Context, id string) (*WorkbenchSession, error) {
	sess, ok := s.store.GetSession(id)
	if !ok {
		return nil, fmt.Errorf("%w: session %q", ErrWorkbenchNotFound, id)
	}
	sess.ModelPack = s.currentModelPack()
	sess.PendingProposals = s.store.PendingProposalCount(id)
	sess.Stats.Cards = s.store.CardCount(id)
	return sess, nil
}

func (s *AIWorkbenchService) currentModelPack() WorkbenchModelPack {
	mp := WorkbenchModelPack{}
	if model := s.snapshot.CurrentModel(); model != nil {
		mp.ID = model.Domain
		mp.Version = model.Version
		mp.Name = model.DomainLabel(model.Domain)
		if mp.Name == "" || mp.Name == model.Domain {
			mp.Name = model.Domain
		}
	}
	return mp
}

func (s *AIWorkbenchService) modelPackSummary() string {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return ""
	}
	return fmt.Sprintf("对象 %d / 关系 %d", len(model.EntityTypes), len(model.Relations))
}

// --- 发消息（对话闭环核心，契约 §3）---

// PostMessage 接收 FDE 自由输入，识别会话内子意图，编排返回消息 + 卡片。
// 子意图识别为确定性关键词规则（不调 LLM），规则在代码内可追溯。
func (s *AIWorkbenchService) PostMessage(ctx context.Context, id string, req PostMessageRequest) (*PostMessageResponse, error) {
	sess, ok := s.store.GetSession(id)
	if !ok {
		return nil, fmt.Errorf("%w: session %q", ErrWorkbenchNotFound, id)
	}
	if sess.Status == "archived" {
		return nil, fmt.Errorf("%w: session %q archived", ErrWorkbenchConflict, id)
	}

	intent := detectSubIntent(sess.Scenario, req.Content)
	resp := &PostMessageResponse{
		Intent: intent,
		Cards:  []platformcard.Card{},
	}

	switch intent.Type {
	case "discover_metrics":
		resp.Message = WorkbenchMessage{ID: newWorkbenchID("msg"), Role: "ai",
			Content: "我已理解你的指标设计意图。请选择参与编排的实体并上传数据表，然后点「发现指标口径」生成候选。"}
		card := newAnnotationHintCard()
		s.store.AppendCard(id, card)
		resp.Cards = append(resp.Cards, card)
	case "diagnose":
		resp.Message = WorkbenchMessage{ID: newWorkbenchID("msg"), Role: "ai",
			Content: "我会从当前本体诊断缺口。诊断为只读分析，不会写入主线。"}
		card := newDiagnosisHintCard()
		s.store.AppendCard(id, card)
		resp.Cards = append(resp.Cards, card)
	case "generate_proposal":
		resp.Message = WorkbenchMessage{ID: newWorkbenchID("msg"), Role: "ai",
			Content: "我会把建模建议整理成 ChangeProposal，确认后才写入业务版图。"}
	case "config_app":
		resp.Message = WorkbenchMessage{ID: newWorkbenchID("msg"), Role: "ai",
			Content: "请描述要发布的应用，我会基于已定义业务能力配置。"}
	case "lookup":
		resp.Message = WorkbenchMessage{ID: newWorkbenchID("msg"), Role: "ai",
			Content: "我可以查询当前本体的统计与溯源信息。"}
	default: // chitchat
		resp.Message = WorkbenchMessage{ID: newWorkbenchID("msg"), Role: "ai",
			Content: "我是熔炉坊助手。请描述你的建模 / 指标 / 应用 / 诊断目标。"}
	}
	return resp, nil
}

// detectSubIntent 确定性子意图识别：scenario 约束候选，关键词决定具体意图（契约 §3 intent.type 表）。
func detectSubIntent(scenario Scenario, content string) WorkbenchIntent {
	switch {
	case containsAny(content, "指标", "口径", "逾期", "度量", "维度", "完成率", "达标"):
		if scenario == ScenarioMetricDesign {
			return WorkbenchIntent{Type: "discover_metrics", Confidence: 0.88}
		}
		return WorkbenchIntent{Type: "lookup", Confidence: 0.6}
	case containsAny(content, "诊断", "缺口", "问题", "覆盖"):
		if scenario == ScenarioOntologyModeling || scenario == ScenarioExploration {
			return WorkbenchIntent{Type: "diagnose", Confidence: 0.82}
		}
		return WorkbenchIntent{Type: "lookup", Confidence: 0.6}
	case containsAny(content, "新增", "建模", "对象", "关系", "提案"):
		if scenario == ScenarioOntologyModeling {
			return WorkbenchIntent{Type: "generate_proposal", Confidence: 0.8}
		}
		return WorkbenchIntent{Type: "lookup", Confidence: 0.6}
	case containsAny(content, "应用", "发布", "配置", "展览"):
		if scenario == ScenarioAppConfig {
			return WorkbenchIntent{Type: "config_app", Confidence: 0.8}
		}
		return WorkbenchIntent{Type: "lookup", Confidence: 0.6}
	case containsAny(content, "统计", "多少", "查询", "溯源", "数量"):
		return WorkbenchIntent{Type: "lookup", Confidence: 0.7}
	default:
		return WorkbenchIntent{Type: "chitchat", Confidence: 0.5}
	}
}

// --- 会话可用实体（消费 Ontology Model，契约 §4）---

// ListEntities 投影当前模型包里可参与编排的 EntityType（非新定义，仅查询投影）。
func (s *AIWorkbenchService) ListEntities(ctx context.Context, id string, params pagination.PageParams) (*pagination.Paginated[WorkbenchEntity], error) {
	if _, ok := s.store.GetSession(id); !ok {
		return nil, fmt.Errorf("%w: session %q", ErrWorkbenchNotFound, id)
	}
	model := s.snapshot.CurrentModel()
	entities := []WorkbenchEntity{}
	if model != nil {
		// relation_count：以该实体为 source 的关系条数（参考 business_map 的口径）。
		relCount := map[string]int{}
		for _, rel := range model.Relations {
			relCount[rel.SourceEntity]++
		}
		for name, et := range model.EntityTypes {
			label := et.Alias
			if label == "" {
				label = name
			}
			entities = append(entities, WorkbenchEntity{
				ID:            name,
				Label:         label,
				Domain:        model.DomainLabel(et.CognitiveDomain),
				PropertyCount: len(et.Properties),
				RelationCount: relCount[name],
			})
		}
	}
	sortEntitiesByID(entities) // 稳定顺序，便于分页与测试
	page := pagination.Paginate(entities, params)
	return &page, nil
}

// --- 卡片流（契约 §8）---

// GetCards 分页返回会话卡片流（会话恢复时拉取已有卡片）。
func (s *AIWorkbenchService) GetCards(ctx context.Context, id string, params pagination.PageParams) (*pagination.Paginated[platformcard.Card], error) {
	if _, ok := s.store.GetSession(id); !ok {
		return nil, fmt.Errorf("%w: session %q", ErrWorkbenchNotFound, id)
	}
	cards := s.store.Cards(id)
	page := pagination.Paginate(cards, params)
	return &page, nil
}

// --- 上下文管理（契约 §9）---

// WorkbenchContextResponse 上下文返回结构（契约 §9）。
type WorkbenchContextResponse struct {
	Categories []ContextCategory `json:"categories"`
	ToolScope  []string          `json:"tool_scope"`
}

type ContextCategory struct {
	Key    string            `json:"key"`
	Label  string            `json:"label"`
	Loaded []ContextLoadItem `json:"loaded"`
}

type ContextLoadItem struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// contextCategoryLabels 6 分类固定顺序与中文标签（契约 §9）。
var contextCategoryOrder = []struct{ Key, Label string }{
	{"model_pack", "解决方案模型包"},
	{"data_link", "数据链接"},
	{"skills", "工具 / Skills"},
	{"docs", "文档"},
	{"ontology", "我的本体"},
	{"functions", "函数"},
}

func validContextCategory(key string) bool {
	for _, c := range contextCategoryOrder {
		if c.Key == key {
			return true
		}
	}
	return false
}

// GetContext 返回 6 分类已加载项（契约 §9）。
func (s *AIWorkbenchService) GetContext(ctx context.Context, id string) (*WorkbenchContextResponse, error) {
	sess, ok := s.store.GetSession(id)
	if !ok {
		return nil, fmt.Errorf("%w: session %q", ErrWorkbenchNotFound, id)
	}
	return s.buildContextResponse(id, sess), nil
}

// LoadContext 加载一个上下文项（契约 §9 POST）。
func (s *AIWorkbenchService) LoadContext(ctx context.Context, id, category, refID string) (*WorkbenchContextResponse, error) {
	sess, ok := s.store.GetSession(id)
	if !ok {
		return nil, fmt.Errorf("%w: session %q", ErrWorkbenchNotFound, id)
	}
	if !validContextCategory(category) {
		return nil, fmt.Errorf("%w: context category %q invalid", ErrWorkbenchBadRequest, category)
	}
	if refID == "" {
		return nil, fmt.Errorf("%w: ref_id required", ErrWorkbenchBadRequest)
	}
	s.store.LoadContext(id, category, refID)
	sess, _ = s.store.GetSession(id)
	return s.buildContextResponse(id, sess), nil
}

// UnloadContext 卸载一个上下文项（契约 §9 DELETE）。
func (s *AIWorkbenchService) UnloadContext(ctx context.Context, id, refID string) (*WorkbenchContextResponse, error) {
	sess, ok := s.store.GetSession(id)
	if !ok {
		return nil, fmt.Errorf("%w: session %q", ErrWorkbenchNotFound, id)
	}
	s.store.UnloadContext(id, refID)
	sess, _ = s.store.GetSession(id)
	return s.buildContextResponse(id, sess), nil
}

func (s *AIWorkbenchService) buildContextResponse(id string, sess *WorkbenchSession) *WorkbenchContextResponse {
	loaded := s.store.ContextItems(id) // map[category][]ContextLoadItem
	resp := &WorkbenchContextResponse{
		Categories: make([]ContextCategory, 0, len(contextCategoryOrder)),
		ToolScope:  sess.ToolScope,
	}
	for _, c := range contextCategoryOrder {
		items := loaded[c.Key]
		if items == nil {
			items = []ContextLoadItem{}
		}
		resp.Categories = append(resp.Categories, ContextCategory{Key: c.Key, Label: c.Label, Loaded: items})
	}
	return resp
}

// --- 提案确认（唯一写入口，契约 §7）---

// ConfirmProposal 处理 confirm / reject / revise（契约 §7）。
//
// 红线 A12：confirm 只翻转内存提案状态并记录 change_record，绝不触本体主线
// （本 service 无 OAGClient/Registry 依赖）。owning context 的真实写入待 Phase 2 落地。
func (s *AIWorkbenchService) ConfirmProposal(ctx context.Context, proposalID string, req ConfirmProposalRequest) (*ConfirmProposalResponse, error) {
	candidates, status, ok := s.store.GetProposal(proposalID)
	if !ok {
		return nil, fmt.Errorf("%w: proposal %q", ErrWorkbenchNotFound, proposalID)
	}
	if status == "confirmed" || status == "rejected" {
		return nil, fmt.Errorf("%w: proposal %q already %s", ErrWorkbenchConflict, proposalID, status)
	}

	decision := req.Decision
	if decision == "" {
		decision = "confirm"
	}
	switch decision {
	case "reject":
		_ = s.store.SetProposalStatus(proposalID, "rejected")
		return &ConfirmProposalResponse{
			Status:           "rejected",
			ValidationResult: WorkbenchValidationResult{Passed: true, Warnings: []string{}},
		}, nil

	case "revise":
		// 保持 pending，返回候选供前端修改。
		return &ConfirmProposalResponse{
			Status:           "pending",
			Candidates:       candidates,
			ValidationResult: WorkbenchValidationResult{Passed: true, Warnings: []string{}},
		}, nil

	case "confirm":
		selected := req.SelectedCandidates
		written := []WorkbenchWrittenTerm{}
		for _, c := range candidates {
			if len(selected) > 0 && !containsString(selected, c.Name) {
				continue
			}
			written = append(written, WorkbenchWrittenTerm{
				Term: c.Name, TermType: c.TermType, Target: "term_registry",
			})
		}
		_ = s.store.SetProposalStatus(proposalID, "confirmed")
		return &ConfirmProposalResponse{
			Status: "written",
			ChangeRecord: &WorkbenchChangeRecord{
				ProposalID: proposalID,
				Written:    written,
			},
			ValidationResult: WorkbenchValidationResult{Passed: true, Warnings: []string{}},
		}, nil

	default:
		return nil, fmt.Errorf("%w: decision %q invalid", ErrWorkbenchBadRequest, decision)
	}
}

// minCardMatchConfidence 语义匹配低于此置信度视为未命中(不凭空造卡)。
const minCardMatchConfidence = 0.5

// GenerateCardsRequest 按应用描述生成卡片的请求。
type GenerateCardsRequest struct {
	Description string            `json:"description"`
	Context     map[string]string `json:"context,omitempty"`
}

// GenerateCardsResponse 生成结果,带可追溯字段(为什么生成这些卡)。
type GenerateCardsResponse struct {
	Cards             []platformcard.Card `json:"cards"`
	MatchedCapability string              `json:"matched_capability"`
	MatchReason       string              `json:"match_reason"`
	Confidence        float64             `json:"confidence"`
	ResolvedBy        string              `json:"resolved_by"`
}

// GenerateCards 按应用描述生成卡片(日抛应用投影)。
// 双层支撑:① 语义匹配到已定义 Capability(router);② 模板+引擎投影填充(dryRun)。
// 匹配不到能力则不生成(道生一二:万物必从二投影,不凭空造卡)。
func (s *AIWorkbenchService) GenerateCards(ctx context.Context, sessionID string, req GenerateCardsRequest) (*GenerateCardsResponse, error) {
	if s.router == nil {
		return nil, fmt.Errorf("ai-workbench: card router not configured")
	}
	if req.Description == "" {
		return nil, fmt.Errorf("ai-workbench: description is empty")
	}

	// ① 语义支撑:描述 → Capability
	match := s.router.Route(req.Description)
	resp := &GenerateCardsResponse{
		Cards:             []platformcard.Card{},
		MatchedCapability: match.CapabilityID,
		Confidence:        match.Confidence,
		ResolvedBy:        match.ResolvedBy,
	}

	if match.CapabilityID == "" {
		resp.Confidence = 0
		resp.ResolvedBy = ""
		resp.MatchReason = "未匹配到已定义业务能力,不生成卡片。请细化应用描述,或先定义对应能力。"
		return resp, nil
	}
	if match.Confidence < minCardMatchConfidence {
		resp.MatchReason = fmt.Sprintf("匹配到 %s 但置信度过低(%.2f < %.2f),不生成卡片。", match.CapabilityID, match.Confidence, minCardMatchConfidence)
		return resp, nil
	}
	resp.MatchReason = fmt.Sprintf("命中业务能力 %s(%s 匹配,置信度 %.2f)", match.CapabilityID, match.ResolvedBy, match.Confidence)

	// ② 模板支撑 + 引擎投影:命中能力 → 生成 dry_run 卡,payload 填真实 trace
	if s.dryRun != nil {
		trace, err := s.dryRun.DryRunCapability(ctx, capabilityruntime.CapabilityDryRunRequest{
			CapabilityID: match.CapabilityID,
			Input:        req.Description,
			Context:      req.Context,
		})
		if err == nil {
			resp.Cards = append(resp.Cards, dryRunCard(trace))
		} else {
			// 引擎投影失败不致命:返回占位卡 + review flag
			card := dryRunCard(nil)
			card.Status = "error"
			card.Summary = "能力匹配成功,但投影失败:" + err.Error()
			resp.Cards = append(resp.Cards, card)
		}
	}

	return resp, nil
}

// --- 卡片构造器（熔炉坊专属，包级函数，便于 store seed 复用）---

func dataAccessCard() platformcard.Card {
	return platformcard.Card{
		ID:      "card-data-access",
		Type:    platformcard.CardTypeDataAccess,
		Title:   "选择或扫描 raw 数据源",
		Status:  platformcard.CardStatusPending,
		Summary: "此卡只承载当前任务需要的数据接入动作；完整数据源管理跳转到「数据供给」。",
		Payload: map[string]any{
			"source_module":     "数字世界 / 数据供给",
			"available_actions": []string{"选择已有数据源", "扫描新文件"},
			"write_boundary":    "不直接写本体，只生成扫描上下文",
		},
		Actions: []platformcard.CardAction{
			{ID: "select_source", Label: "从数据供给选择", Kind: platformcard.ActionDefault, Phase: 1},
			{ID: "scan_file", Label: "扫描职责清单", Kind: platformcard.ActionPrimary, Phase: 1},
			{ID: "open_data_supply", Label: "打开数据供给", Kind: platformcard.ActionLink,
				Target: &platformcard.CardTarget{Route: "/cognitive/data-supply"}, Phase: 1},
		},
		Meta:         newMeta("数字世界 / 数据供给", 1),
		SourceModule: "数字世界 / 数据供给",
		CreatedAt:    nowRFC3339(),
	}
}

func scanResultCard() platformcard.Card {
	return platformcard.Card{
		ID:      "card-scan-result",
		Type:    platformcard.CardTypeScanResult,
		Title:   "职责清单 Excel 已扫描",
		Status:  platformcard.CardStatusDone,
		Summary: "扫描结果进入当前上下文，可用于生成对象、字段、逻辑候选。",
		Payload: map[string]any{
			"metrics": []map[string]any{
				{"label": "单位", "value": 39},
				{"label": "科室", "value": 187},
				{"label": "人员", "value": 312},
				{"label": "路由关键词", "value": 263},
			},
		},
		Actions: []platformcard.CardAction{
			{ID: "view_schema", Label: "查看 Schema 摘要", Kind: platformcard.ActionDefault, Phase: 1},
			{ID: "open_data_supply", Label: "去数据供给看完整数据源", Kind: platformcard.ActionLink,
				Target: &platformcard.CardTarget{Route: "/cognitive/data-supply"}, Phase: 1},
			{ID: "generate_proposal", Label: "生成建模提案", Kind: platformcard.ActionPrimary, Phase: 1},
		},
		Meta:         newMeta("数字世界 / 数据供给", 1),
		SourceModule: "数字世界 / 数据供给",
		CreatedAt:    nowRFC3339(),
	}
}

func changeProposalCard() platformcard.Card {
	return platformcard.Card{
		ID:      "card-change-proposal",
		Type:    platformcard.CardTypeChangeProposal,
		Title:   "建议新增 / 更新 4 类认知资产",
		Status:  platformcard.CardStatusPending,
		Summary: "变更先进入提案，不直接写主线；FDE 确认后才写入业务版图 / model pack。",
		Payload: map[string]any{
			"proposal_id": "proposal-person-fields",
			"summary_rows": []map[string]any{
				{"label": "对象", "value": "Organization / Department / Person"},
				{"label": "逻辑", "value": "RoutingRule · 职责匹配"},
				{"label": "校验", "value": "引用检查通过，命名检查通过"},
			},
			"diff": []string{
				"target: EntityTypeDef / Person",
				"+ display_name: 呈阅简称",
				"+ present_order: 呈阅顺序",
				"+ relation: belongs_to Department",
			},
			"validation_result": "passed",
		},
		Actions: []platformcard.CardAction{
			{ID: "open_diff", Label: "打开 Diff", Kind: platformcard.ActionDefault, Phase: 1},
			{ID: "ask_revise", Label: "让 AI 修改", Kind: platformcard.ActionWarn, Phase: 1},
			{ID: "confirm", Label: "确认写入", Kind: platformcard.ActionPrimary,
				Target: &platformcard.CardTarget{Method: "POST", API: "/api/ai-workbench/proposals/proposal-person-fields/confirm"}, Phase: 1},
			{ID: "open_business_map", Label: "打开业务版图", Kind: platformcard.ActionLink,
				Target: &platformcard.CardTarget{Route: "/cognitive/business-map/entity"}, Phase: 1},
		},
		Meta:         newMeta("认知世界 / 业务版图", 1),
		SourceModule: "认知世界 / 业务版图",
		CreatedAt:    nowRFC3339(),
	}
}

// dryRunCard 拟办 dry-run 卡。trace 非 nil 时填真实投影结果,nil 时为占位(全量列出用)。
func dryRunCard(trace *capabilityruntime.CapabilityTrace) platformcard.Card {
	card := platformcard.Card{
		ID:      "card-dry-run",
		Type:    platformcard.CardTypeDryRun,
		Title:   "拟办意见生成 dry-run",
		Status:  platformcard.CardStatusPhase2,
		Summary: "Phase 2 接真实 CapabilityRuntime；当前展示命中逻辑、输出和证据形态。",
		Actions: []platformcard.CardAction{
			{ID: "view_evidence", Label: "查看证据", Kind: platformcard.ActionDefault, Phase: 2},
			{ID: "mark_correct", Label: "标记正确", Kind: platformcard.ActionDefault, Phase: 2},
			{ID: "mark_issue", Label: "标记问题", Kind: platformcard.ActionWarn, Phase: 2},
			{ID: "open_capability", Label: "打开业务能力", Kind: platformcard.ActionLink,
				Target: &platformcard.CardTarget{Route: "/cognitive/business-map/capability"}, Phase: 2},
		},
		Meta:         newMeta("认知世界 / 业务能力", 2),
		SourceModule: "认知世界 / 业务能力",
		CreatedAt:    nowRFC3339(),
	}
	if trace == nil {
		card.Payload = map[string]any{
			"rows": []map[string]any{
				{"label": "输入", "value": "关于传染病防控的来文"},
				{"label": "命中能力", "value": "capability_oa_drafting"},
				{"label": "命中逻辑", "value": "职责匹配 / 时限判断 / 证据校验"},
				{"label": "输出", "value": "疾控科李利芬同志阅处"},
			},
		}
		return card
	}
	card.Status = "projected"
	card.Summary = "已从业务能力投影出拟办工作面,含投递、拟办意见与命中链追溯。"
	card.Payload = map[string]any{
		"trace":   trace,
		"opinion": trace.Opinion,
		"routing": trace.Routing,
	}
	return card
}

func publishCheckCard() platformcard.Card {
	return platformcard.Card{
		ID:      "card-publish-check",
		Type:    platformcard.CardTypeReleaseCheck,
		Title:   "行业包发布前检查",
		Status:  platformcard.CardStatusPhase2,
		Summary: "检查未确认提案、Phase 2 缺口、证据要求和 changelog。",
		Payload: map[string]any{
			"rows": []map[string]any{
				{"label": "未确认提案", "value": 1},
				{"label": "Schema 校验", "value": "通过"},
				{"label": "dry-run", "value": "待接真实接口"},
				{"label": "版本", "value": "建议 v1.0.0"},
			},
		},
		Actions: []platformcard.CardAction{
			{ID: "generate_changelog", Label: "生成 changelog", Kind: platformcard.ActionDefault, Phase: 2},
			{ID: "publish", Label: "发布 v1.0", Kind: platformcard.ActionPrimary, Disabled: true, Phase: 2},
		},
		Meta:         newMeta("熔炉坊 / 行业包管理", 2),
		SourceModule: "熔炉坊 / 行业包管理",
		CreatedAt:    nowRFC3339(),
	}
}

// newAnnotationHintCard 发消息识别到 discover_metrics 时追加的引导卡。
func newAnnotationHintCard() platformcard.Card {
	return platformcard.Card{
		ID:      newWorkbenchID("card"),
		Type:    platformcard.CardTypeAnnotation,
		Title:   "字段标注引导",
		Status:  platformcard.CardStatusPending,
		Summary: "选择参与编排的实体并上传数据表，然后发现指标口径。",
		Actions: []platformcard.CardAction{
			{ID: "discover_metrics", Label: "发现指标口径", Kind: platformcard.ActionPrimary, Phase: 1},
		},
		Meta:         newMeta("熔炉坊 / 指标设计", 1),
		SourceModule: "熔炉坊 / 指标设计",
		CreatedAt:    nowRFC3339(),
	}
}

// newDiagnosisHintCard 发消息识别到 diagnose 时追加的诊断引导卡。
func newDiagnosisHintCard() platformcard.Card {
	return platformcard.Card{
		ID:      newWorkbenchID("card"),
		Type:    platformcard.CardTypeDiagnosis,
		Title:   "本体缺口诊断",
		Status:  platformcard.CardStatusPending,
		Summary: "只读分析当前本体的覆盖与缺口，不写入主线。",
		Actions: []platformcard.CardAction{
			{ID: "view_detail", Label: "查看详情", Kind: platformcard.ActionDefault, Phase: 1},
		},
		Meta:         newMeta("认知世界 / 业务版图", 1),
		SourceModule: "认知世界 / 业务版图",
		CreatedAt:    nowRFC3339(),
	}
}

// --- 本地小工具（跨包副本，同源需同步）---

// newMeta 通用 meta：可折叠、恒不可删（PRD 红线 4）。
// 与 cognitive/card_builders.go、foundry/businessmap/card_builders.go 中的副本同源，改动需同步。
func newMeta(source string, phase int) platformcard.CardMeta {
	return platformcard.CardMeta{Source: source, Collapsible: true, Deletable: false, Phase: phase}
}

// firstNonEmptyRaw 返回首个非空字符串。与 foundry/businessmap/twin.go 中的 firstNonEmptyRaw 同源（规范实现所在），改动需同步；cognitive 兼容层亦保留一份 firstNonEmpty。
// 注意：本包 versioning_types.go 另有一个 strings.TrimSpace 变体 firstNonEmpty，语义不同，勿混用。
func firstNonEmptyRaw(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

// containsString 报告 items 是否含 target。与 cognitive/business_map_compat.go 中的副本同源，改动需同步。
func containsString(items []string, target string) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}
