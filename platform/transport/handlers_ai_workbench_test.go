package transport

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	factory "dintal.io/harvest/fde/factory"
	"dintal.io/ontology/schema"
)

// mockWorkbenchSnapshot 提供带实体的最小本体快照。
type mockWorkbenchSnapshot struct{ model *schema.OntologyModel }

func (m *mockWorkbenchSnapshot) CurrentModel() *schema.OntologyModel { return m.model }

func newWorkbenchHandler() http.Handler {
	model := &schema.OntologyModel{
		Domain:  "government_oa_drafting",
		Version: "0.2.0",
		EntityTypes: map[string]schema.EntityTypeDef{
			"Task": {Alias: "任务", IdentityFields: []string{"task_id"}, PrimaryDisplay: "title",
				Properties: map[string]schema.PropertyDef{"title": {}, "status": {}}, CognitiveDomain: "drafting"},
		},
		Relations: []schema.RelationDef{{Type: "belongs_to", SourceEntity: "Task", TargetEntity: "Unit"}},
	}
	svc := factory.NewAIWorkbenchService(&mockWorkbenchSnapshot{model: model}, factory.NewMemAIWorkbenchStore(), nil, nil)
	return NewHandler(Deps{AIWorkbench: svc})
}

// TestAIWorkbenchClosedLoop 走完整指标设计闭环：建会话→上传→发现→确认→卡片流。
func TestAIWorkbenchClosedLoop(t *testing.T) {
	h := newWorkbenchHandler()

	// §1 建会话
	createBody, _ := json.Marshal(map[string]string{"scenario": "metric_design", "title": "指标设计"})
	rr := do(h, http.MethodPost, "/api/ai-workbench/sessions", "application/json", bytes.NewReader(createBody))
	if rr.Code != http.StatusOK {
		t.Fatalf("create session status = %d, body = %s", rr.Code, rr.Body.String())
	}
	var sess struct {
		SessionID string `json:"session_id"`
		Scenario  string `json:"scenario"`
	}
	mustDecode(t, rr, &sess)
	if sess.SessionID == "" || sess.Scenario != "metric_design" {
		t.Fatalf("bad session: %+v", sess)
	}
	sid := sess.SessionID

	// §5 上传 CSV
	body, contentType := multipartCSV(t, "task.csv", "deadline,completed_count\n2026-06-10,5\n")
	rr = do(h, http.MethodPost, "/api/ai-workbench/sessions/"+sid+"/documents", contentType, body)
	if rr.Code != http.StatusOK {
		t.Fatalf("upload status = %d, body = %s", rr.Code, rr.Body.String())
	}
	var doc struct {
		DocumentID string `json:"document_id"`
		Kind       string `json:"kind"`
	}
	mustDecode(t, rr, &doc)
	if doc.Kind != "data_table" || doc.DocumentID == "" {
		t.Fatalf("bad doc: %+v", doc)
	}

	// §6 发现指标口径
	discBody, _ := json.Marshal(map[string]any{"entity_ids": []string{"Task"}, "document_ids": []string{doc.DocumentID}})
	rr = do(h, http.MethodPost, "/api/ai-workbench/sessions/"+sid+"/discover-metrics", "application/json", bytes.NewReader(discBody))
	if rr.Code != http.StatusOK {
		t.Fatalf("discover status = %d, body = %s", rr.Code, rr.Body.String())
	}
	var disc struct {
		ProposalID string `json:"proposal_id"`
		Candidates []struct {
			Name string `json:"name"`
		} `json:"candidates"`
	}
	mustDecode(t, rr, &disc)
	if disc.ProposalID == "" || len(disc.Candidates) == 0 {
		t.Fatalf("bad discover: %+v", disc)
	}

	// §7 确认提案
	confBody, _ := json.Marshal(map[string]any{"decision": "confirm"})
	rr = do(h, http.MethodPost, "/api/ai-workbench/proposals/"+disc.ProposalID+"/confirm", "application/json", bytes.NewReader(confBody))
	if rr.Code != http.StatusOK {
		t.Fatalf("confirm status = %d, body = %s", rr.Code, rr.Body.String())
	}
	var conf struct {
		Status string `json:"status"`
	}
	mustDecode(t, rr, &conf)
	if conf.Status != "written" {
		t.Fatalf("confirm status = %q, want written", conf.Status)
	}

	// 重复确认 → 409
	rr = do(h, http.MethodPost, "/api/ai-workbench/proposals/"+disc.ProposalID+"/confirm", "application/json", bytes.NewReader(confBody))
	if rr.Code != http.StatusConflict {
		t.Fatalf("duplicate confirm status = %d, want 409", rr.Code)
	}

	// §8 卡片流（分页）含 metric 卡
	rr = do(h, http.MethodGet, "/api/ai-workbench/sessions/"+sid+"/cards?page=1&page_size=20", "", nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("cards status = %d, body = %s", rr.Code, rr.Body.String())
	}
	var cards struct {
		Data       []map[string]any `json:"data"`
		Pagination struct {
			Total int `json:"total"`
		} `json:"pagination"`
	}
	mustDecode(t, rr, &cards)
	if cards.Pagination.Total == 0 {
		t.Fatalf("expected cards in stream, got 0")
	}
}

// TestAIWorkbenchEntitiesPaginated §4 实体列表分页结构。
func TestAIWorkbenchEntitiesPaginated(t *testing.T) {
	h := newWorkbenchHandler()
	rr := do(h, http.MethodGet, "/api/ai-workbench/sessions/default/entities?page=1&page_size=20", "", nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("entities status = %d, body = %s", rr.Code, rr.Body.String())
	}
	var got struct {
		Data       []map[string]any `json:"data"`
		Pagination map[string]any   `json:"pagination"`
	}
	mustDecode(t, rr, &got)
	if len(got.Data) == 0 {
		t.Error("expected entities from snapshot")
	}
	if got.Pagination["total"] == nil {
		t.Error("pagination.total missing")
	}
}

// TestAIWorkbenchBadScenario §错误：scenario 非法 → 400。
func TestAIWorkbenchBadScenario(t *testing.T) {
	h := newWorkbenchHandler()
	body, _ := json.Marshal(map[string]string{"scenario": "bogus"})
	rr := do(h, http.MethodPost, "/api/ai-workbench/sessions", "application/json", bytes.NewReader(body))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rr.Code)
	}
}

// --- helpers ---

func do(h http.Handler, method, path, contentType string, body *bytes.Reader) *httptest.ResponseRecorder {
	var req *http.Request
	if body == nil {
		req = httptest.NewRequest(method, path, nil)
	} else {
		req = httptest.NewRequest(method, path, body)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	return rr
}

func mustDecode(t *testing.T, rr *httptest.ResponseRecorder, v any) {
	t.Helper()
	if err := json.Unmarshal(rr.Body.Bytes(), v); err != nil {
		t.Fatalf("decode: %v, body=%s", err, rr.Body.String())
	}
}

func multipartCSV(t *testing.T, filename, content string) (*bytes.Reader, string) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, err := mw.CreateFormFile("file", filename)
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	if _, err := strings.NewReader(content).WriteTo(fw); err != nil {
		t.Fatalf("write content: %v", err)
	}
	mw.Close()
	return bytes.NewReader(buf.Bytes()), mw.FormDataContentType()
}
