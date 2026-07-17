package skill

import (
	"context"
	"path/filepath"
	"runtime"
	"testing"
)

func testDataDir() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "skill_packs")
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
		{"今天天气如何", ""}, // 不命中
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
