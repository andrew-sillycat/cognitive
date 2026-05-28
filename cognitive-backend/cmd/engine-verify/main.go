package main

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"dintal.io/harvest/engine"
	"dintal.io/harvest/km"
	"dintal.io/harvest/trace"
	"dintal.io/ontology/registry"
	"dintal.io/ontology/schema"
)

func main() {
	fmt.Println("═══════════════════════════════════════════════════════════════")
	fmt.Println("  dintal-harvest 端到端引擎验证")
	fmt.Println("  场景: 本体演化 → 查询行为变化 → 溯源可见")
	fmt.Println("═══════════════════════════════════════════════════════════════")

	// --- 测试数据 ---
	model := &schema.OntologyModel{
		Version: "1.0",
		Domain:  "automotive",
		Description: "汽车行业本体",
		IntentHints: &schema.IntentHintsDef{
			OperationKeys: map[string]string{
				"多少钱": "lookup", "价格": "lookup", "售价": "lookup", "报价": "lookup",
				"哪个好": "compare", "列表": "list",
				"刷新": "invoke", "采集": "invoke", "更新": "invoke",
				"增加": "evolve", "新增": "evolve", "扩充": "evolve", "添加": "evolve",
			},
		},
		EntityTypes: map[string]schema.EntityTypeDef{
			"VehicleRecall": {
				Description: "召回（汽车召回公告）",
				Properties: map[string]schema.PropertyDef{
					"brand":       {Type: "string", Description: "品牌", Required: true},
					"model":       {Type: "string", Description: "车型", Required: true},
					"recall_date": {Type: "date", Description: "召回日期"},
					"reason":      {Type: "string", Description: "召回原因"},
				},
			},
			"VehicleTrim": {
				Description: "车型配置",
				Properties: map[string]schema.PropertyDef{
					"name":        {Type: "string", Description: "配置名称"},
					"brand":       {Type: "string", Description: "品牌"},
					"guide_price": {Type: "number", Description: "指导价"},
				},
			},
		},
	}

	store := &memStore{}
	now := time.Now()
	store.entities = []*registry.Entity{
		{ID: "rc-001", EntityType: "VehicleRecall", Props: map[string]any{
			"brand": "宝马", "model": "X3", "recall_date": "2025-01-15",
			"reason": "燃油泵缺陷可能导致发动机熄火",
		}, QualityState: registry.QualityVerified, CreatedAt: now},
		{ID: "rc-002", EntityType: "VehicleRecall", Props: map[string]any{
			"brand": "宝马", "model": "5系", "recall_date": "2025-03-20",
			"reason": "安全气囊传感器故障",
		}, QualityState: registry.QualityVerified, CreatedAt: now},
		{ID: "rc-003", EntityType: "VehicleRecall", Props: map[string]any{
			"brand": "奔驰", "model": "C级", "recall_date": "2025-02-10",
			"reason": "转向系统液压管路泄漏",
		}, QualityState: registry.QualityVerified, CreatedAt: now},
		{ID: "rc-004", EntityType: "VehicleRecall", Props: map[string]any{
			"brand": "宝马", "model": "X5", "recall_date": "2024-11-05",
			"reason": "制动系统软件缺陷",
		}, QualityState: registry.QualityUnverified, CreatedAt: now},
	}

	eng := engine.New(engine.Config{
		Model:   model,
		Store:   store,
		KM:      km.NewMockClient(),
		RagKBID: "kb-automotive-001",
	})

	ctx := context.Background()

	// ═══ T1: 演化前查询 ═══
	fmt.Println("\n┌─────────────────────────────────────────────────────────────┐")
	fmt.Println("│ T1: 查询「宝马有哪些召回？」（本体无 affected_count 属性）  │")
	fmt.Println("└─────────────────────────────────────────────────────────────┘")

	t1 := eng.Query(ctx, "宝马有哪些召回？")
	printTrace(t1)

	// ═══ T2: 本体演化 ═══
	fmt.Println("\n┌─────────────────────────────────────────────────────────────┐")
	fmt.Println("│ T2: 导师微调本体 — 增加 VehicleRecall.affected_count        │")
	fmt.Println("└─────────────────────────────────────────────────────────────┘")

	err := eng.Evolve(ctx, engine.EvolveRequest{
		EntityType: "VehicleRecall",
		Field:      "affected_count",
		FieldType:  "integer",
		FieldDesc:  "影响车辆数量",
		Reason:     "用户频繁查询召回影响数量，当前本体缺少该属性",
		Actor:      "agent:导师",
	})
	if err != nil {
		fmt.Printf("  ✗ 演化失败: %v\n", err)
		return
	}

	fmt.Println("  ✓ 本体演化成功")
	snap := eng.Kernel().Current()
	fmt.Printf("  版本: %s → %s\n", "1.0", snap.Version)
	fmt.Printf("  新增属性: VehicleRecall.affected_count (integer, 影响车辆数量)\n")

	// 模拟采集回填数据
	store.entities[0].Props["affected_count"] = 31524
	store.entities[1].Props["affected_count"] = 8762
	store.entities[3].Props["affected_count"] = 15230
	fmt.Println("  ✓ 自动采集完成 — 已补充 affected_count 数据")

	changes := eng.OntologyTracer().List()
	fmt.Printf("  溯源记录: %d 条本体变更\n", len(changes))
	for _, c := range changes {
		fmt.Printf("    [%s] %s.%s (%s → %s) by %s\n",
			c.ChangeType, c.EntityType, c.Field, c.VersionFrom, c.VersionTo, c.Actor)
	}

	// ═══ T3: 演化后查询 ═══
	fmt.Println("\n┌─────────────────────────────────────────────────────────────┐")
	fmt.Println("│ T3: 再次查询「宝马有哪些召回？」（本体已有 affected_count） │")
	fmt.Println("└─────────────────────────────────────────────────────────────┘")

	t3 := eng.Query(ctx, "宝马有哪些召回？")
	printTrace(t3)

	// ═══ 对比 ═══
	fmt.Println("\n┌─────────────────────────────────────────────────────────────┐")
	fmt.Println("│ 溯源对比: T1 vs T3                                          │")
	fmt.Println("└─────────────────────────────────────────────────────────────┘")

	diff := eng.Compare(t1.ID, t3.ID)
	if diff != nil {
		fmt.Printf("  本体变更数: %d\n", len(diff.OntologyDiff))
		for _, c := range diff.OntologyDiff {
			fmt.Printf("    + %s.%s (%s)\n", c.EntityType, c.Field, c.ChangeType)
		}
		fmt.Printf("  新命中属性: %v\n", diff.NewProperties)
		fmt.Printf("  结果新增字段: %v\n", diff.ResultDiff.AddedFields)
		fmt.Printf("  结果数量: %d → %d\n", diff.ResultDiff.CountBefore, diff.ResultDiff.CountAfter)
	}

	// ═══ 完整溯源列表 ═══
	fmt.Println("\n┌─────────────────────────────────────────────────────────────┐")
	fmt.Println("│ 全部查询溯源记录                                             │")
	fmt.Println("└─────────────────────────────────────────────────────────────┘")

	for _, tr := range eng.QueryTracer().List() {
		fmt.Printf("  [%s] %s | 意图:%s | 命中实体:%d | 结果:%d | 耗时:%v\n",
			tr.ID, tr.Question, tr.Intent.Operation,
			len(tr.Intent.Entities), len(tr.Results), tr.Duration)
	}

	fmt.Println("\n═══════════════════════════════════════════════════════════════")
	fmt.Println("  验证完成 ✓")
	fmt.Println("═══════════════════════════════════════════════════════════════")
}

func printTrace(t *trace.FullQueryTrace) {
	fmt.Printf("  TraceID: %s\n", t.ID)
	fmt.Printf("  问题: %s\n", t.Question)
	fmt.Printf("  ① 意图识别: method=%s, op=%s, confidence=%.2f\n",
		t.Intent.Method, t.Intent.Operation, t.Intent.Confidence)
	if len(t.Intent.Entities) > 0 {
		for _, e := range t.Intent.Entities {
			fmt.Printf("     命中实体: %s (%s) [%.2f]\n", e.Name, e.Type, e.Confidence)
		}
	}
	fmt.Printf("     命中属性: %v\n", t.Intent.Properties)
	fmt.Printf("     路由链: %v\n", t.Intent.Trace)
	fmt.Printf("  ② 查询规划: %d 步, %d 批次, 存储=%v\n",
		len(t.Plan.Steps), t.Plan.Batches, t.Plan.Storages)
	for _, s := range t.Plan.Steps {
		fmt.Printf("     %s: %s\n", s.ID, s.OAGExpr)
	}
	fmt.Printf("  ③ 执行: %d 步\n", len(t.Execution))
	for _, s := range t.Execution {
		fmt.Printf("     %s: %s.%s → %d 条 (%v)\n", s.StepID, s.Storage, s.Operation, s.ResultCount, s.Duration)
	}
	fmt.Printf("  ④ 结果: %d 条\n", len(t.Results))
	for _, r := range t.Results {
		props, _ := json.Marshal(r.Properties)
		fmt.Printf("     %s [%s] %s\n", r.EntityID, r.Quality, string(props))
	}
	fmt.Printf("  ⑤ 回答: %s\n", t.Answer.Text)
	fmt.Printf("  ⑥ 统计: 总耗时=%v, 属性覆盖=%.0f%%\n", t.Duration, t.Stats.PropertyCoverage*100)
	if len(t.Insights) > 0 {
		fmt.Printf("  ⑦ 分析:\n")
		for _, ins := range t.Insights {
			fmt.Printf("     [%s] %s — %s\n", ins.Level, ins.Message, ins.Suggestion)
		}
	}
}

type memStore struct {
	entities []*registry.Entity
}

func (m *memStore) Put(_ context.Context, e *registry.Entity) error {
	m.entities = append(m.entities, e)
	return nil
}

func (m *memStore) Query(_ context.Context, f registry.EntityFilter) ([]*registry.Entity, error) {
	var out []*registry.Entity
	for _, e := range m.entities {
		if f.EntityType != "" && e.EntityType != f.EntityType {
			continue
		}
		out = append(out, e)
	}
	return out, nil
}
