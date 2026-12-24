package integration_test

import (
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
	"github.com/andrew-sillycat/cognitive/core/ontology/projection"
	"github.com/andrew-sillycat/cognitive/core/ontology/runtime"
)

// 演示：宿主进程（DinTalClaw）如何注入和使用 ontology
func TestInjectionExample(t *testing.T) {
	// === 启动阶段：加载本体 ===
	model, err := loader.LoadYAML("testdata/model_packs/auto_retail/ontology.yaml")
	if err != nil {
		t.Fatal(err)
	}

	// === 创建动态内核 ===
	kernel := runtime.NewKernel(model)

	// === 注册热加载回调（消费方响应本体变更）===
	kernel.OnReload(func(old, new *runtime.Snapshot) {
		t.Logf("ontology reloaded: %s → %s", old.Version, new.Version)
	})

	// === 消费阶段：通过 Projection 获取视图 ===
	snap := kernel.Current()
	proj := snap.Projector

	// Agent 消费 AffordanceView：此刻对 VehicleTrim 能做什么？
	av := proj.AffordanceView("VehicleTrim")
	if av != nil {
		t.Logf("VehicleTrim affordances: %d rules, %d cognitive_rules",
			len(av.Affordances), len(av.CognitiveRules))
	}

	// Scheduler 消费 SchedulerView：该采集什么？
	sv := proj.SchedulerView("VehicleTrim")
	if sv == nil {
		t.Fatal("expected scheduler view")
	}

	// === 演化阶段：Agent 提议修改本体 ===
	evolver := runtime.NewEvolver(kernel)
	result := evolver.Evaluate(&runtime.EvolutionRequest{
		ID:         "evo-demo",
		EntityType: "VehicleTrim",
		Field:      "guide_price",
		Reason:     "发现超百万车型，当前 max 不合理",
		Proposed: runtime.ProposedChange{
			Type:     runtime.ChangeValidationRange,
			NewValue: map[string]float64{"max": 2000000},
		},
	})
	t.Logf("evolution verdict: %s — %s", result.Verdict, result.Reason)

	// === 热加载阶段：文件变更后重新加载 ===
	// 实际场景中由 DinTalClaw 的 file watcher 或 API 触发：
	// kernel.Reload("path/to/updated/ontology.yaml")

	_ = projection.NewProjector(model) // 确保 import 不报错
}
