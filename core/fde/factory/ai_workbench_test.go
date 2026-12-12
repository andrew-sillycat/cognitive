package factory

import (
	"context"
	"errors"
	"strings"
	"testing"

	platformcard "dintal.io/harvest/platform/card"
	"dintal.io/harvest/platform/pagination"
	"dintal.io/ontology/schema"
)

// mockLogicSnapshot 是 cognitive/logic_test_compat_test.go 中同名 fixture 的语义等价副本
// （CurrentModel 返回固定 model）；test-only，不反向引入 compat 包依赖，改动需同步。
type mockLogicSnapshot struct {
	model *schema.OntologyModel
}

func (m *mockLogicSnapshot) CurrentModel() *schema.OntologyModel { return m.model }

// newAIWorkbenchModel 造一个带 EntityTypes/Relations 的 model，验证 model_pack/实体来自 snapshot 而非硬编码。
func newAIWorkbenchModel() *schema.OntologyModel {
	return &schema.OntologyModel{
		Domain:  "government_oa_drafting",
		Version: "0.2.0",
		EntityTypes: map[string]schema.EntityTypeDef{
			"Task": {
				Alias:          "任务",
				IdentityFields: []string{"task_id"},
				PrimaryDisplay: "title",
				Properties: map[string]schema.PropertyDef{
					"title":  {},
					"status": {},
				},
				CognitiveDomain: "drafting",
			},
			"Unit": {
				Alias:           "责任单位",
				IdentityFields:  []string{"unit_id"},
				PrimaryDisplay:  "unit_name",
				Properties:      map[string]schema.PropertyDef{"unit_name": {}},
				CognitiveDomain: "drafting",
			},
		},
		Relations: []schema.RelationDef{
			{Type: "belongs_to", SourceEntity: "Task", TargetEntity: "Unit"},
		},
	}
}

func newWorkbenchService() *AIWorkbenchService {
	return NewAIWorkbenchService(&mockLogicSnapshot{model: newAIWorkbenchModel()}, NewMemAIWorkbenchStore(), nil, nil)
}

// --- §1 创建会话 ---

func TestCreateSessionValidScenario(t *testing.T) {
	svc := newWorkbenchService()
	sess, err := svc.CreateSession(context.Background(), CreateSessionRequest{
		Scenario: ScenarioMetricDesign, Title: "指标设计",
	})
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	if sess.SessionID == "" || !strings.HasPrefix(sess.SessionID, "sess_") {
		t.Errorf("session_id = %q, want sess_ prefix", sess.SessionID)
	}
	if sess.Scenario != ScenarioMetricDesign {
		t.Errorf("scenario = %q", sess.Scenario)
	}
	if sess.Status != "active" {
		t.Errorf("status = %q, want active", sess.Status)
	}
	if sess.OpeningMessage == "" {
		t.Error("opening_message empty")
	}
	// metric_design 工具栏应含 upload_table
	if !containsString(sess.ToolScope, "upload_table") {
		t.Errorf("tool_scope = %v, want upload_table", sess.ToolScope)
	}
	if sess.ModelPack.ID != "government_oa_drafting" {
		t.Errorf("model_pack.id = %q, want from snapshot", sess.ModelPack.ID)
	}
}

func TestCreateSessionInvalidScenario(t *testing.T) {
	svc := newWorkbenchService()
	_, err := svc.CreateSession(context.Background(), CreateSessionRequest{Scenario: "bogus"})
	if !errors.Is(err, ErrWorkbenchBadRequest) {
		t.Errorf("err = %v, want ErrWorkbenchBadRequest", err)
	}
}

// --- §2 会话信息 ---

func TestGetSessionReturnsContractFields(t *testing.T) {
	svc := newWorkbenchService()
	sess, err := svc.GetSession(context.Background(), "default")
	if err != nil {
		t.Fatalf("GetSession: %v", err)
	}
	if sess.SessionID == "" {
		t.Error("session_id empty")
	}
	if sess.ModelPack.ID != "government_oa_drafting" {
		t.Errorf("model_pack.id = %q, want from snapshot Domain", sess.ModelPack.ID)
	}
	if sess.ModelPack.Version != "0.2.0" {
		t.Errorf("model_pack.version = %q, want 0.2.0", sess.ModelPack.Version)
	}
	if sess.Scenario == "" {
		t.Error("scenario empty")
	}
	if sess.Context.Loaded == nil {
		t.Error("context.loaded is nil, want non-nil slice")
	}
	if len(sess.ToolScope) == 0 {
		t.Error("tool_scope empty")
	}
}

func TestGetSessionNotFound(t *testing.T) {
	svc := newWorkbenchService()
	_, err := svc.GetSession(context.Background(), "nonexistent")
	if !errors.Is(err, ErrWorkbenchNotFound) {
		t.Errorf("err = %v, want ErrWorkbenchNotFound", err)
	}
}

// --- §3 发消息 ---

func TestPostMessageDiscoverMetricsIntent(t *testing.T) {
	svc := newWorkbenchService()
	sess, _ := svc.CreateSession(context.Background(), CreateSessionRequest{Scenario: ScenarioMetricDesign})

	resp, err := svc.PostMessage(context.Background(), sess.SessionID, PostMessageRequest{
		Content: "帮我梳理督办管理的指标口径",
	})
	if err != nil {
		t.Fatalf("PostMessage: %v", err)
	}
	if resp.Intent.Type != "discover_metrics" {
		t.Errorf("intent.type = %q, want discover_metrics", resp.Intent.Type)
	}
	if resp.Message.Role != "ai" || resp.Message.Content == "" {
		t.Errorf("message invalid: %+v", resp.Message)
	}
	if len(resp.Cards) == 0 {
		t.Error("expected at least one orchestrated card")
	}
}

func TestPostMessageChitchatNoCards(t *testing.T) {
	svc := newWorkbenchService()
	sess, _ := svc.CreateSession(context.Background(), CreateSessionRequest{Scenario: ScenarioMetricDesign})
	resp, err := svc.PostMessage(context.Background(), sess.SessionID, PostMessageRequest{Content: "你好呀"})
	if err != nil {
		t.Fatalf("PostMessage: %v", err)
	}
	if resp.Intent.Type != "chitchat" {
		t.Errorf("intent.type = %q, want chitchat", resp.Intent.Type)
	}
	if len(resp.Cards) != 0 {
		t.Errorf("chitchat should produce no cards, got %d", len(resp.Cards))
	}
}

// --- §4 可用实体 ---

func TestListEntitiesFromSnapshot(t *testing.T) {
	svc := newWorkbenchService()
	page, err := svc.ListEntities(context.Background(), "default", pagination.PageParams{Page: 1, PageSize: 20})
	if err != nil {
		t.Fatalf("ListEntities: %v", err)
	}
	if page.Pagination.Total != 2 {
		t.Errorf("total = %d, want 2 (Task/Unit)", page.Pagination.Total)
	}
	var task *WorkbenchEntity
	for i := range page.Data {
		if page.Data[i].ID == "Task" {
			task = &page.Data[i]
		}
	}
	if task == nil {
		t.Fatal("Task entity not found")
	}
	if task.Label != "任务" {
		t.Errorf("label = %q, want 任务", task.Label)
	}
	if task.PropertyCount != 2 {
		t.Errorf("property_count = %d, want 2", task.PropertyCount)
	}
	if task.RelationCount != 1 {
		t.Errorf("relation_count = %d, want 1 (belongs_to)", task.RelationCount)
	}
}

// --- §5 文档上传 ---

func TestUploadDocumentCSVRoleInference(t *testing.T) {
	svc := newWorkbenchService()
	csv := "deadline,status,completed_count\n2026-06-10,done,5\n2026-06-11,open,3\n"
	doc, err := svc.UploadDocument(context.Background(), "default", "task.csv", strings.NewReader(csv))
	if err != nil {
		t.Fatalf("UploadDocument: %v", err)
	}
	if doc.Kind != "data_table" {
		t.Errorf("kind = %q, want data_table", doc.Kind)
	}
	if doc.Status != "parsed" {
		t.Errorf("status = %q, want parsed", doc.Status)
	}
	if doc.RowCount != 2 {
		t.Errorf("row_count = %d, want 2", doc.RowCount)
	}
	roles := map[string]string{}
	for _, c := range doc.Columns {
		roles[c.Name] = c.SuggestedRole
	}
	if roles["deadline"] != "dimension_time" {
		t.Errorf("deadline role = %q, want dimension_time", roles["deadline"])
	}
	if roles["completed_count"] != "measure_basis" {
		t.Errorf("completed_count role = %q, want measure_basis", roles["completed_count"])
	}
	if roles["status"] != "dimension" {
		t.Errorf("status role = %q, want dimension", roles["status"])
	}
}

func TestUploadDocumentSpecDoc(t *testing.T) {
	svc := newWorkbenchService()
	doc, err := svc.UploadDocument(context.Background(), "default", "口径说明.docx", strings.NewReader("ignored"))
	if err != nil {
		t.Fatalf("UploadDocument: %v", err)
	}
	if doc.Kind != "spec_doc" {
		t.Errorf("kind = %q, want spec_doc", doc.Kind)
	}
	if doc.ExtractedSummary == "" {
		t.Error("extracted_summary empty")
	}
}

// --- §6 指标口径发现 ---

func TestDiscoverMetricsProducesCandidatesNoWrite(t *testing.T) {
	svc := newWorkbenchService()
	csv := "deadline,completed_count\n2026-06-10,5\n"
	doc, err := svc.UploadDocument(context.Background(), "default", "task.csv", strings.NewReader(csv))
	if err != nil {
		t.Fatalf("UploadDocument: %v", err)
	}

	resp, err := svc.DiscoverMetrics(context.Background(), "default", DiscoverMetricsRequest{
		EntityIDs:   []string{"Task", "Unit"},
		DocumentIDs: []string{doc.DocumentID},
	})
	if err != nil {
		t.Fatalf("DiscoverMetrics: %v", err)
	}
	if resp.ProposalID == "" {
		t.Error("proposal_id empty — 候选必须打包成提案")
	}
	if len(resp.Candidates) == 0 {
		t.Error("expected candidates")
	}
	// 红线：候选不直接落库，proposal 应处 pending
	_, status, ok := svc.store.GetProposal(resp.ProposalID)
	if !ok {
		t.Fatal("proposal not stored")
	}
	if status != "pending" {
		t.Errorf("proposal status = %q, want pending (未确认不落库)", status)
	}
	// 应同时产出 measure 与 dimension 候选
	hasMeasure, hasDimension := false, false
	for _, c := range resp.Candidates {
		if c.TermType == "measure" {
			hasMeasure = true
		}
		if c.TermType == "dimension" {
			hasDimension = true
		}
	}
	if !hasMeasure || !hasDimension {
		t.Errorf("candidates should include both measure & dimension, got measure=%v dimension=%v", hasMeasure, hasDimension)
	}
}

// TestDiscoverMetricsCardShape 锁定 metric 卡 T-016 形态（一卡一指标，payload 自带渲染字段）。
func TestDiscoverMetricsCardShape(t *testing.T) {
	svc := newWorkbenchService()
	csv := "deadline,completed_count\n2026-06-10,5\n"
	doc, _ := svc.UploadDocument(context.Background(), "default", "task.csv", strings.NewReader(csv))
	if _, err := svc.DiscoverMetrics(context.Background(), "default", DiscoverMetricsRequest{
		EntityIDs:   []string{"Task"},
		DocumentIDs: []string{doc.DocumentID},
	}); err != nil {
		t.Fatalf("DiscoverMetrics: %v", err)
	}

	cards := svc.store.Cards("default")
	var metric *platformcard.Card
	for i := range cards {
		if cards[i].Type == platformcard.CardTypeMetric {
			metric = &cards[i]
			break
		}
	}
	if metric == nil {
		t.Fatal("no metric card produced")
	}
	// 一卡一指标：title 是指标名，不是 "指标建议 · N 个"
	if strings.Contains(metric.Title, "个") {
		t.Errorf("title %q looks like batch card, want single metric name", metric.Title)
	}
	// payload 必含 T-016 字段
	for _, k := range []string{"name", "layer", "calculation", "host_entity", "scope", "confidence", "dimensions"} {
		if _, ok := metric.Payload[k]; !ok {
			t.Errorf("metric payload missing %q", k)
		}
	}
	// completed_count 列 → COUNT 聚合，layer=aggregation
	if metric.Payload["layer"] != "aggregation" {
		t.Errorf("layer = %v, want aggregation", metric.Payload["layer"])
	}
	calc, _ := metric.Payload["calculation"].(string)
	if !strings.Contains(calc, "COUNT(Task.completed_count)") {
		t.Errorf("calculation = %q, want COUNT(Task.completed_count)", calc)
	}
	// 有主实体 + 时间维 → confidence = 0.6+0.15+0.1 = 0.85
	if conf, _ := metric.Payload["confidence"].(float64); conf < 0.84 {
		t.Errorf("confidence = %v, want ~0.85 (host+time)", conf)
	}
	// 时间列应进下钻维度
	dims, _ := metric.Payload["dimensions"].([]MetricDimension)
	hasTime := false
	for _, d := range dims {
		if d.Name == "时间" {
			hasTime = true
		}
	}
	if !hasTime {
		t.Errorf("dimensions %+v missing 时间", dims)
	}
	// confirm 动作存在且 confidence≥0.7 时为 primary
	var confirm *platformcard.CardAction
	for i := range metric.Actions {
		if metric.Actions[i].ID == "confirm" {
			confirm = &metric.Actions[i]
		}
	}
	if confirm == nil {
		t.Fatal("metric card missing confirm action")
	}
	if confirm.Kind != platformcard.ActionPrimary {
		t.Errorf("confirm kind = %v, want primary for high confidence", confirm.Kind)
	}
}

// TestDiscoverMetricsLowConfidenceWarn 无主实体+无时间维 → confidence 低 → confirm 标 warn。
func TestDiscoverMetricsLowConfidenceWarn(t *testing.T) {
	svc := newWorkbenchService()
	csv := "completed_count\n5\n" // 无时间列
	doc, _ := svc.UploadDocument(context.Background(), "default", "t.csv", strings.NewReader(csv))
	// 不传 entity_ids → 无主实体
	if _, err := svc.DiscoverMetrics(context.Background(), "default", DiscoverMetricsRequest{
		DocumentIDs: []string{doc.DocumentID},
	}); err != nil {
		t.Fatalf("DiscoverMetrics: %v", err)
	}
	cards := svc.store.Cards("default")
	var metric *platformcard.Card
	for i := range cards {
		if cards[i].Type == platformcard.CardTypeMetric && cards[i].Payload["name"] != "未发现度量" {
			metric = &cards[i]
		}
	}
	if metric == nil {
		t.Fatal("no metric card")
	}
	if conf, _ := metric.Payload["confidence"].(float64); conf >= 0.7 {
		t.Errorf("confidence = %v, want < 0.7 (no host, no time)", conf)
	}
	for _, a := range metric.Actions {
		if a.ID == "confirm" && a.Kind != platformcard.ActionWarn {
			t.Errorf("low-confidence confirm kind = %v, want warn", a.Kind)
		}
	}
}

func TestDiscoverMetricsDocumentNotFound(t *testing.T) {
	svc := newWorkbenchService()
	_, err := svc.DiscoverMetrics(context.Background(), "default", DiscoverMetricsRequest{
		DocumentIDs: []string{"doc_missing"},
	})
	if !errors.Is(err, ErrWorkbenchNotFound) {
		t.Errorf("err = %v, want ErrWorkbenchNotFound", err)
	}
}

// --- §7 提案确认 ---

func TestConfirmProposalWritesSelected(t *testing.T) {
	svc := newWorkbenchService()
	csv := "completed_count\n5\n"
	doc, _ := svc.UploadDocument(context.Background(), "default", "t.csv", strings.NewReader(csv))
	disc, _ := svc.DiscoverMetrics(context.Background(), "default", DiscoverMetricsRequest{
		EntityIDs: []string{"Task"}, DocumentIDs: []string{doc.DocumentID},
	})

	resp, err := svc.ConfirmProposal(context.Background(), disc.ProposalID, ConfirmProposalRequest{Decision: "confirm"})
	if err != nil {
		t.Fatalf("ConfirmProposal: %v", err)
	}
	if resp.Status != "written" {
		t.Errorf("status = %q, want written", resp.Status)
	}
	if resp.ChangeRecord == nil || len(resp.ChangeRecord.Written) == 0 {
		t.Error("change_record.written empty")
	}
	if !resp.ValidationResult.Passed {
		t.Error("validation should pass")
	}
	for _, wt := range resp.ChangeRecord.Written {
		if wt.Target != "term_registry" {
			t.Errorf("written target = %q, want term_registry", wt.Target)
		}
	}
}

func TestConfirmProposalReject(t *testing.T) {
	svc := newWorkbenchService()
	csv := "completed_count\n5\n"
	doc, _ := svc.UploadDocument(context.Background(), "default", "t.csv", strings.NewReader(csv))
	disc, _ := svc.DiscoverMetrics(context.Background(), "default", DiscoverMetricsRequest{
		EntityIDs: []string{"Task"}, DocumentIDs: []string{doc.DocumentID},
	})
	resp, err := svc.ConfirmProposal(context.Background(), disc.ProposalID, ConfirmProposalRequest{Decision: "reject"})
	if err != nil {
		t.Fatalf("ConfirmProposal: %v", err)
	}
	if resp.Status != "rejected" {
		t.Errorf("status = %q, want rejected", resp.Status)
	}
	if resp.ChangeRecord != nil {
		t.Error("reject must not write change_record")
	}
}

func TestConfirmProposalRevisePending(t *testing.T) {
	svc := newWorkbenchService()
	csv := "completed_count\n5\n"
	doc, _ := svc.UploadDocument(context.Background(), "default", "t.csv", strings.NewReader(csv))
	disc, _ := svc.DiscoverMetrics(context.Background(), "default", DiscoverMetricsRequest{
		EntityIDs: []string{"Task"}, DocumentIDs: []string{doc.DocumentID},
	})
	resp, err := svc.ConfirmProposal(context.Background(), disc.ProposalID, ConfirmProposalRequest{Decision: "revise"})
	if err != nil {
		t.Fatalf("ConfirmProposal: %v", err)
	}
	if resp.Status != "pending" {
		t.Errorf("status = %q, want pending", resp.Status)
	}
	if len(resp.Candidates) == 0 {
		t.Error("revise should return candidates for editing")
	}
	// 仍 pending，可再次确认
	_, status, _ := svc.store.GetProposal(disc.ProposalID)
	if status != "pending" {
		t.Errorf("proposal status = %q, want still pending after revise", status)
	}
}

func TestConfirmProposalDuplicateConflict(t *testing.T) {
	svc := newWorkbenchService()
	csv := "completed_count\n5\n"
	doc, _ := svc.UploadDocument(context.Background(), "default", "t.csv", strings.NewReader(csv))
	disc, _ := svc.DiscoverMetrics(context.Background(), "default", DiscoverMetricsRequest{
		EntityIDs: []string{"Task"}, DocumentIDs: []string{doc.DocumentID},
	})
	if _, err := svc.ConfirmProposal(context.Background(), disc.ProposalID, ConfirmProposalRequest{Decision: "confirm"}); err != nil {
		t.Fatalf("first confirm: %v", err)
	}
	_, err := svc.ConfirmProposal(context.Background(), disc.ProposalID, ConfirmProposalRequest{Decision: "confirm"})
	if !errors.Is(err, ErrWorkbenchConflict) {
		t.Errorf("duplicate confirm err = %v, want ErrWorkbenchConflict", err)
	}
}

func TestConfirmProposalNotFound(t *testing.T) {
	svc := newWorkbenchService()
	_, err := svc.ConfirmProposal(context.Background(), "prop_missing", ConfirmProposalRequest{Decision: "confirm"})
	if !errors.Is(err, ErrWorkbenchNotFound) {
		t.Errorf("err = %v, want ErrWorkbenchNotFound", err)
	}
}

// --- §8 卡片流（分页）---

func TestGetCardsPaginated(t *testing.T) {
	svc := newWorkbenchService()
	page, err := svc.GetCards(context.Background(), "default", pagination.PageParams{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("GetCards: %v", err)
	}
	// default seed 含 5 类能力卡
	if page.Pagination.Total != 5 {
		t.Errorf("total = %d, want 5 seed cards", page.Pagination.Total)
	}
	if len(page.Data) != 5 {
		t.Errorf("data len = %d, want 5", len(page.Data))
	}
	// Phase 2 卡片必须标 phase==2（红线 A13）
	phaseByType := map[platformcard.CardType]int{}
	for _, c := range page.Data {
		phaseByType[c.Type] = c.Meta.Phase
	}
	if phaseByType["dry_run"] != 2 {
		t.Errorf("dry_run phase = %d, want 2", phaseByType["dry_run"])
	}
	if phaseByType["release_check"] != 2 {
		t.Errorf("release_check phase = %d, want 2", phaseByType["release_check"])
	}
}

// --- §9 上下文管理 ---

func TestContextLoadUnload(t *testing.T) {
	svc := newWorkbenchService()
	sess, _ := svc.CreateSession(context.Background(), CreateSessionRequest{Scenario: ScenarioMetricDesign})

	// 加载一个 docs 项
	ctxResp, err := svc.LoadContext(context.Background(), sess.SessionID, "docs", "doc_123")
	if err != nil {
		t.Fatalf("LoadContext: %v", err)
	}
	if len(ctxResp.Categories) != 6 {
		t.Errorf("categories = %d, want 6", len(ctxResp.Categories))
	}
	found := false
	for _, c := range ctxResp.Categories {
		if c.Key == "docs" {
			for _, it := range c.Loaded {
				if it.ID == "doc_123" {
					found = true
				}
			}
		}
	}
	if !found {
		t.Error("doc_123 not loaded into docs category")
	}

	// 卸载
	ctxResp, err = svc.UnloadContext(context.Background(), sess.SessionID, "doc_123")
	if err != nil {
		t.Fatalf("UnloadContext: %v", err)
	}
	for _, c := range ctxResp.Categories {
		if c.Key == "docs" && len(c.Loaded) != 0 {
			t.Errorf("docs should be empty after unload, got %v", c.Loaded)
		}
	}
}

func TestLoadContextInvalidCategory(t *testing.T) {
	svc := newWorkbenchService()
	_, err := svc.LoadContext(context.Background(), "default", "bogus", "x")
	if !errors.Is(err, ErrWorkbenchBadRequest) {
		t.Errorf("err = %v, want ErrWorkbenchBadRequest", err)
	}
}
