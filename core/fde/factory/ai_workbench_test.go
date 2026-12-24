package factory

import (
	"context"
	"errors"
	"strings"
	"testing"

	"dintal.io/harvest/foundry/pipeline"
	"dintal.io/harvest/platform/pagination"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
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
		Scenario: ScenarioOntologyModeling, Title: "本体建模",
	})
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	if sess.SessionID == "" || !strings.HasPrefix(sess.SessionID, "sess_") {
		t.Errorf("session_id = %q, want sess_ prefix", sess.SessionID)
	}
	if sess.Scenario != ScenarioOntologyModeling {
		t.Errorf("scenario = %q", sess.Scenario)
	}
	if sess.Status != "active" {
		t.Errorf("status = %q, want active", sess.Status)
	}
	if sess.OpeningMessage == "" {
		t.Error("opening_message empty")
	}
	if !containsString(sess.ToolScope, "upload_document") {
		t.Errorf("tool_scope = %v, want upload_document", sess.ToolScope)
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

func TestWorkbenchMessagesUseSessionDocumentsOnly(t *testing.T) {
	svc := newWorkbenchService()
	ctx := context.Background()
	session, _ := svc.CreateSession(ctx, CreateSessionRequest{Scenario: ScenarioOntologyModeling})
	doc, err := svc.UploadDocument(ctx, session.SessionID, "a.txt", strings.NewReader("材料原文-ABC"))
	if err != nil {
		t.Fatal(err)
	}
	req := PostMessageRequest{Content: "摘要", Attachments: []string{doc.DocumentID}}
	if _, err = svc.PostMessage(ctx, session.SessionID, req); !errors.Is(err, ErrWorkbenchUnavailable) {
		t.Fatalf("missing model: %v", err)
	}
	if _, err = svc.PostMessage(ctx, "default", req); !errors.Is(err, ErrWorkbenchNotFound) {
		t.Fatalf("foreign attachment: %v", err)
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

func TestUploadDocumentCSV(t *testing.T) {
	svc := newWorkbenchService()
	session, err := svc.CreateSession(context.Background(), CreateSessionRequest{Scenario: ScenarioOntologyModeling})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.UploadDocument(context.Background(), "default", "a.txt", strings.NewReader("text")); !errors.Is(err, ErrWorkbenchBadRequest) {
		t.Fatal(err)
	}
	csv := "deadline,status,completed_count\n2026-06-10,done,5\n2026-06-11,open,3\n"
	doc, err := svc.UploadDocument(context.Background(), session.SessionID, "task.csv", strings.NewReader(csv))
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
	if len(doc.Columns) != 3 || doc.Columns[0].Name != "deadline" || doc.Columns[2].Sample != "5" {
		t.Fatalf("columns = %+v", doc.Columns)
	}
}

func TestWorkbenchDocumentsRequireRealContent(t *testing.T) {
	svc := newWorkbenchService()
	session, err := svc.CreateSession(context.Background(), CreateSessionRequest{Scenario: ScenarioOntologyModeling})
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name, body string
		want       error
	}{
		{"empty.pdf", "", ErrWorkbenchUnprocessable}, {"blank.txt", "   ", ErrWorkbenchUnprocessable},
		{"sample.pdf", "%PDF-1.7", ErrWorkbenchUnavailable}, {"bad.csv", "a,b\n1", ErrWorkbenchUnprocessable},
		{"unknown.bin", "input", ErrWorkbenchUnprocessable},
	} {
		doc, err := svc.UploadDocument(context.Background(), session.SessionID, test.name, strings.NewReader(test.body))
		if doc != nil || !errors.Is(err, test.want) {
			t.Fatalf("%s: got %+v %v", test.name, doc, err)
		}
	}
	doc, err := svc.UploadDocument(context.Background(), session.SessionID, "材料.txt", strings.NewReader("业务原文"))
	if err != nil || doc.ExtractedSummary != "业务原文" {
		t.Fatalf("text: %+v %v", doc, err)
	}
}

func TestGetCardsInitiallyEmpty(t *testing.T) {
	svc := newWorkbenchService()
	page, err := svc.GetCards(context.Background(), "default", pagination.PageParams{Page: 1, PageSize: 10})
	if err != nil || page.Pagination.Total != 0 || len(page.Data) != 0 {
		t.Fatalf("unexpected initial cards: %+v %v", page, err)
	}
}

// --- §9 上下文管理 ---

func TestContextLoadUnload(t *testing.T) {
	svc := newWorkbenchService()
	sess, _ := svc.CreateSession(context.Background(), CreateSessionRequest{Scenario: ScenarioOntologyModeling})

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

func TestWorkbenchPromptUsesParsedExcerptAndLocator(t *testing.T) {
	ctx := context.Background()
	chat := &capturingFactoryBuilderChat{reply: "仅返回材料中的收入"}
	svc := newWorkbenchService().WithChat(chat).WithDocumentParser(factoryEvidenceParserFunc(func(context.Context, pipeline.DocumentParseRequest) ([]pipeline.Row, error) {
		return []pipeline.Row{{"_ocr_required": true}}, nil
	}), factoryEvidenceOCRFunc(func(context.Context, []pipeline.Row, map[string]any) ([]pipeline.Row, error) {
		return []pipeline.Row{{"text": "营业收入 3 亿元", "_source_page": 9, "_source_block": 2}, {"text": "不发送其他页"}}, nil
	}))
	session, err := svc.CreateSession(ctx, CreateSessionRequest{Scenario: ScenarioOntologyModeling})
	if err != nil {
		t.Fatal(err)
	}
	doc, err := svc.UploadDocument(ctx, session.SessionID, "财报.pdf", strings.NewReader("file-content"))
	if err != nil {
		t.Fatal(err)
	}
	if doc.Locator != "page:9#block:2" {
		t.Fatal(doc.Locator)
	}
	reply, err := svc.PostMessage(ctx, session.SessionID, PostMessageRequest{Content: "收入多少", Attachments: []string{doc.DocumentID}})
	if err != nil || reply.Message.Content != chat.reply {
		t.Fatalf("reply: %+v %v", reply, err)
	}
	if !strings.Contains(chat.prompt, doc.Locator) || !strings.Contains(chat.prompt, doc.ExtractedSummary) || strings.Contains(chat.prompt, "不发送其他页") || strings.Contains(chat.prompt, "file-content") {
		t.Fatal("unexpected evidence selection")
	}
}
