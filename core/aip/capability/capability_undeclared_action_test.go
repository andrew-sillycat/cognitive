package capability

import (
	"context"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// 平台不变式 I-6（写只经 Action，未声明即拒绝）的强制点测试。
//
// 历史实现为开放边界：未在 action_contracts 声明的动作默认允许。
// 本测试锁定分级强制行为：Observe 放行但标记并采集，Enforce 拒绝。

func undeclaredActionModel() *schema.OntologyModel {
	return &schema.OntologyModel{
		Version: "1.0",
		Domain:  "undeclared_action_test",
		EntityTypes: map[string]schema.EntityTypeDef{
			"Task": {
				Alias:          "事项",
				NLDefinition:   "一个业务事项",
				IdentityFields: []string{"id"},
				Properties: map[string]schema.PropertyDef{
					"id": {Type: "string", Required: true},
				},
			},
		},
		LegacyScenarioPolicies: []schema.LegacyScenarioPolicyDef{{
			ID: "cap_review",
			// 只声明 approve，未声明 delete —— delete 即"未声明动作"
			Actions: []schema.CapActionContract{{
				Action:  "approve",
				Verdict: schema.VerdictAllowed,
			}},
		}},
	}
}

// newUndeclaredEngine 构造引擎并预置一个 active run。
func newUndeclaredEngine(t *testing.T) (*CapabilityEngine, string) {
	t.Helper()
	snap := &mockLogicSnapshot{model: undeclaredActionModel()}
	runs := NewMemCapabilityRunStore()
	engine := NewCapabilityEngine(snap, nil, runs)

	run := &schema.CapabilityRun{
		ID:           "run_1",
		CapabilityID: "cap_review",
		Status:       schema.CapRunActive,
	}
	if err := runs.Create(context.Background(), run); err != nil {
		t.Fatalf("create run: %v", err)
	}
	return engine, run.ID
}

// 观察模式（默认）：未声明动作仍放行，但 verdict 必须可区分，且被采集。
func TestUndeclaredAction_ObserveMode(t *testing.T) {
	engine, runID := newUndeclaredEngine(t)

	var observed []string
	engine.SetUndeclaredActionObserver(observerFunc(func(_ context.Context, capID, action string) {
		observed = append(observed, capID+":"+action)
	}))

	v, err := engine.EvaluateAction(context.Background(), ActionRequest{
		RunID:  runID,
		Action: "delete",
	})
	if err != nil {
		t.Fatalf("EvaluateAction: %v", err)
	}

	// 过渡期放行，避免存量流程中断。
	if !v.Allowed {
		t.Error("observe 模式应放行未声明动作（过渡期），got Allowed=false")
	}
	// 但必须与正常放行可区分，否则无法采集白名单。
	if v.Verdict != "not_declared_observed" {
		t.Errorf("verdict = %q, want not_declared_observed", v.Verdict)
	}
	if len(observed) != 1 || observed[0] != "cap_review:delete" {
		t.Errorf("observer 未收到未声明动作, got %v", observed)
	}
}

// 强制模式：未声明动作必须拒绝——这是 I-6 的目标态。
func TestUndeclaredAction_EnforceMode(t *testing.T) {
	engine, runID := newUndeclaredEngine(t)
	engine.SetUndeclaredActionMode(UndeclaredEnforce)

	v, err := engine.EvaluateAction(context.Background(), ActionRequest{
		RunID:  runID,
		Action: "delete",
	})
	if err != nil {
		t.Fatalf("EvaluateAction: %v", err)
	}

	if v.Allowed {
		t.Error("enforce 模式必须拒绝未声明动作，got Allowed=true —— 违反不变式 I-6")
	}
	if v.Verdict != "denied_not_declared" {
		t.Errorf("verdict = %q, want denied_not_declared", v.Verdict)
	}
	if v.Reason == "" {
		t.Error("拒绝必须给出理由，便于补齐 action_contracts")
	}
}

// 已声明动作不受模式影响：Enforce 下仍按契约裁决。
func TestDeclaredAction_UnaffectedByEnforceMode(t *testing.T) {
	engine, runID := newUndeclaredEngine(t)
	engine.SetUndeclaredActionMode(UndeclaredEnforce)

	v, err := engine.EvaluateAction(context.Background(), ActionRequest{
		RunID:  runID,
		Action: "approve", // 已声明为 allowed
	})
	if err != nil {
		t.Fatalf("EvaluateAction: %v", err)
	}
	if !v.Allowed || v.Verdict != "allowed" {
		t.Errorf("已声明的 allowed 动作应放行, got allowed=%v verdict=%q", v.Allowed, v.Verdict)
	}
}

// observerFunc 让函数满足 UndeclaredActionObserver。
type observerFunc func(ctx context.Context, capabilityID, action string)

func (f observerFunc) ObserveUndeclaredAction(ctx context.Context, capabilityID, action string) {
	f(ctx, capabilityID, action)
}
