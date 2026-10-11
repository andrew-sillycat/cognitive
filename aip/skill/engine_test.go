package skill

import (
	"context"
	"path/filepath"
	"runtime"
	"testing"
)

func testDataDir() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "skill_packs")
}

func TestLoadPacks(t *testing.T) {
	packs, err := LoadPacks(testDataDir())
	if err != nil {
		t.Fatalf("LoadPacks: %v", err)
	}
	if len(packs) == 0 {
		t.Fatal("expected at least one pack")
	}
	pack, ok := packs["assess-task-overdue-risk"]
	if !ok {
		t.Fatal("expected assess-task-overdue-risk pack")
	}
	if pack.Name != "任务超期风险评估" {
		t.Errorf("name = %q, want 任务超期风险评估", pack.Name)
	}
	if len(pack.Steps) != 5 {
		t.Errorf("steps = %d, want 5", len(pack.Steps))
	}
	if pack.Governance.Mode != "propose_only" {
		t.Errorf("governance.mode = %q, want propose_only", pack.Governance.Mode)
	}
}

func TestEngineMatch(t *testing.T) {
	e := NewEngine()
	if err := e.Load(testDataDir()); err != nil {
		t.Fatalf("Load: %v", err)
	}

	tests := []struct {
		query string
		want  string
	}{
		{"这个任务有超期风险吗", "assess-task-overdue-risk"},
		{"任务逾期了怎么办", "assess-task-overdue-risk"},
		{"到期还来得及吗", "assess-task-overdue-risk"},
		{"从这些访谈和报告中抽取 SOP", ""}, // payload Skill 只能显式调用
		{"今天天气如何", ""},          // 不命中
	}

	for _, tt := range tests {
		id, _, ok := e.Match(tt.query)
		if tt.want == "" {
			if ok {
				t.Errorf("Match(%q) = %s, want no match", tt.query, id)
			}
		} else {
			if !ok || id != tt.want {
				t.Errorf("Match(%q) = (%s, %v), want %s", tt.query, id, ok, tt.want)
			}
		}
	}
}

type mockNativeHandler struct{}

func (mockNativeHandler) Execute(_ context.Context, request NativeHandlerRequest) (*NativeHandlerResult, error) {
	return &NativeHandlerResult{
		Output: map[string]any{
			"id":               request.Payload["procedure_id"],
			"ready_for_review": true,
		},
		Evidence: []EvidenceItem{{
			StepRef: "scope", Field: "source_evidence", Value: "锁定范围", Source: "interview#line-1",
		}},
	}, nil
}

func TestEngineExecuteNativePayloadSkill(t *testing.T) {
	e := NewEngine()
	if err := e.Load(testDataDir()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := e.RegisterNativeHandler("sop-discovery", mockNativeHandler{}); err != nil {
		t.Fatalf("RegisterNativeHandler: %v", err)
	}
	payload := map[string]any{
		"procedure_id": "monthly-economic-analysis",
		"domain_ref":   "domain://economic-monitoring",
		"name":         "月度经济运行分析",
		"sources":      []any{map[string]any{"id": "interview", "content": "锁定范围"}},
	}
	result, err := e.ExecuteRequest(context.Background(), "discover-sop-from-evidence", SkillExecutionRequest{Payload: payload}, nil, nil)
	if err != nil {
		t.Fatalf("ExecuteRequest: %v", err)
	}
	if result.Output["id"] != "monthly-economic-analysis" {
		t.Fatalf("unexpected output: %+v", result.Output)
	}
	if len(result.Evidence) != 1 || len(result.Steps) != 1 || result.Steps[0].Type != "native_handler" {
		t.Fatalf("unexpected native result: %+v", result)
	}
	if _, err := e.ExecuteRequest(context.Background(), "discover-sop-from-evidence", SkillExecutionRequest{Payload: map[string]any{}}, nil, nil); err == nil {
		t.Fatal("missing required payload should fail")
	}
}

// mockOAG 测试用 OAG 客户端
type mockOAG struct{}

func (m *mockOAG) Lookup(ctx context.Context, entityID string) (map[string]any, error) {
	return map[string]any{"id": entityID, "XIAOHAO_DATE": "2026-06-16", "name": "落实XX政策"}, nil
}
func (m *mockOAG) Search(ctx context.Context, entityType string, filter map[string]any) ([]map[string]any, error) {
	return []map[string]any{{"id": "fb-001", "content": "已完成初步整改"}}, nil
}
func (m *mockOAG) Neighborhood(ctx context.Context, entityID, relation string) ([]map[string]any, error) {
	return nil, nil
}

// mockLogic 测试用 Logic 计算器
type mockLogic struct{}

func (m *mockLogic) Eval(ctx context.Context, logicRef string, inputs map[string]any) (map[string]any, error) {
	return map[string]any{
		"risk_level":     "high",
		"days_remaining": 2,
		"basis":          []string{"距销号日期仅剩2天", "最近一次反馈在15天前"},
		"proposal":       "建议立即发送催办函",
	}, nil
}

// mockLLM 测试用 LLM 推理器
type mockLLM struct{}

func (m *mockLLM) Eval(ctx context.Context, prompt string, outputSchema map[string]OutputFieldDef) (map[string]any, error) {
	return map[string]any{
		"risk_level":     "high",
		"days_remaining": 2,
		"basis":          []string{"距销号日期仅剩2天", "最近一次反馈在15天前"},
		"proposal":       "建议立即发送催办函",
	}, nil
}

func TestEngineExecute(t *testing.T) {
	e := NewEngine()
	if err := e.Load(testDataDir()); err != nil {
		t.Fatalf("Load: %v", err)
	}

	ctx := context.Background()
	target := SkillTarget{EntityID: "task-001", EntityType: "Task"}

	result, err := e.Execute(ctx, "assess-task-overdue-risk", target, &mockOAG{}, &mockLogic{}, &mockLLM{})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}

	if result.SkillID != "assess-task-overdue-risk" {
		t.Errorf("SkillID = %q", result.SkillID)
	}
	if result.Output["risk_level"] != "high" {
		t.Errorf("risk_level = %v, want high", result.Output["risk_level"])
	}
	if result.Governance.Mode != "propose_only" {
		t.Errorf("governance.mode = %q", result.Governance.Mode)
	}
	if result.Governance.Status != "awaiting_confirmation" {
		t.Errorf("governance.status = %q", result.Governance.Status)
	}
	if len(result.Steps) != 5 {
		t.Errorf("steps executed = %d, want 5", len(result.Steps))
	}
	if len(result.Evidence) == 0 {
		t.Error("expected evidence items")
	}
}
