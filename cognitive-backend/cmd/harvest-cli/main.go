package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	"dintal.io/harvest/engine"
	"dintal.io/harvest/km"
	"dintal.io/harvest/refinement"
	"dintal.io/harvest/review"
	"dintal.io/harvest/tools"
	"dintal.io/harvest/trace"
	"dintal.io/ontology/registry"
	"dintal.io/ontology/schema"
)

func main() {
	model, store, eng, trigger, queue, toolRegistry := setup()
	_ = toolRegistry

	fmt.Println("═══ dintal-harvest 导师 CLI ═══")
	fmt.Println("输入本体扩充任务或查询指令，输入 quit 退出")
	fmt.Println()

	scanner := bufio.NewScanner(os.Stdin)
	var pending *engine.ElementCheckResult
	ctx := context.Background()

	for {
		if pending != nil {
			fmt.Print("补充> ")
		} else {
			fmt.Print("导师> ")
		}
		if !scanner.Scan() {
			break
		}
		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			continue
		}
		if input == "quit" || input == "exit" {
			break
		}

		// 补全模式：合并要素
		if pending != nil {
			pending = engine.MergeElements(pending, input, model)
			if !pending.Complete {
				printMissing(pending)
				continue
			}
			executeTask(ctx, eng, pending, trigger, queue, store)
			pending = nil
			continue
		}

		// 意图识别
		result := eng.Router().Route(input)

		switch result.Operation {
		case "evolve":
			check := engine.ExtractElements(input, model)
			if !check.Complete {
				printMissing(check)
				pending = check
				continue
			}
			executeTask(ctx, eng, check, trigger, queue, store)

		case "list", "lookup", "compare", "filter", "traverse":
			t := eng.Query(ctx, input)
			printQueryResult(t)

		default:
			fmt.Printf("  未识别操作 (op=%s, confidence=%.2f)\n", result.Operation, result.Confidence)
			fmt.Println("  支持: 本体扩充(增加/新增/添加) 或 数据查询(有哪些/列出/对比)")
		}
		fmt.Println()
	}
}

func printMissing(check *engine.ElementCheckResult) {
	fmt.Println()
	fmt.Println("⚠ 任务要素不完整:")
	el := check.Elements
	printElement("  ", "实体类型", el.EntityType)
	printElement("  ", "字段名", el.Field)
	printElement("  ", "字段类型", el.FieldType)
	printElement("  ", "字段描述", el.FieldDesc)
	printElement("  ", "数据来源", el.Source)
	printElement("  ", "触发周期", el.Schedule)
	fmt.Println()
	fmt.Print("  缺失: ")
	fmt.Println(strings.Join(check.Missing, ", "))
	fmt.Println()
}

func printElement(prefix, name, value string) {
	if value != "" {
		fmt.Printf("%s✓ %s: %s\n", prefix, name, value)
	} else {
		fmt.Printf("%s✗ %s: 未指定\n", prefix, name)
	}
}

func executeTask(ctx context.Context, eng *engine.Engine, check *engine.ElementCheckResult, trigger *review.Trigger, queue *review.Queue, store *memStore) {
	el := check.Elements
	fmt.Println()
	fmt.Println("✓ 任务要素完整，开始执行")
	fmt.Println()

	// Phase 1: 本体演化
	fmt.Println("Phase 1 — 本体演化")
	err := eng.Evolve(ctx, engine.EvolveRequest{
		EntityType: el.EntityType,
		Field:      el.Field,
		FieldType:  el.FieldType,
		FieldDesc:  el.FieldDesc,
		Reason:     "导师任务: " + el.FieldDesc,
		Actor:      "agent:导师",
	})
	if err != nil {
		fmt.Printf("  ✗ 演化失败: %v\n", err)
		return
	}
	snap := eng.Kernel().Current()
	fmt.Printf("  ✓ %s.%s (%s) 已添加\n", el.EntityType, el.Field, el.FieldType)
	fmt.Printf("  ✓ 版本 → %s\n", snap.Version)

	// Phase 2: 数据补全
	fmt.Println()
	fmt.Println("Phase 2 — 数据补全")
	fmt.Printf("  来源: %s, 周期: %s\n", el.Source, el.Schedule)

	collectResult, err := eng.Collect(ctx, engine.CollectRequest{
		EntityType: el.EntityType,
		Field:      el.Field,
		Source:     el.Source,
		Schedule:   el.Schedule,
	})
	if err != nil {
		fmt.Printf("  ✗ 采集失败: %v\n", err)
		return
	}

	fmt.Printf("  ✓ Gap检测: %d 条缺少 %s\n", collectResult.GapCount, el.Field)
	fmt.Printf("  ✓ 数据入库: %d 条 (unverified)\n", collectResult.Ingested)
	for i, taskID := range collectResult.ReviewTasks {
		assignee := ""
		if i < len(collectResult.Assignees) {
			assignee = collectResult.Assignees[i]
		}
		fmt.Printf("  ✓ 审核任务: %s → %s\n", taskID, assignee)
	}
	_ = trigger
	_ = queue
	_ = store
}

func printQueryResult(t *trace.FullQueryTrace) {
	fmt.Printf("  意图: op=%s, entities=%d, confidence=%.2f\n",
		t.Intent.Operation, len(t.Intent.Entities), t.Intent.Confidence)
	fmt.Printf("  结果: %d 条\n", len(t.Results))
	for _, r := range t.Results {
		fmt.Printf("    %s [%s]\n", r.EntityID, r.Quality)
	}
}

func setup() (*schema.OntologyModel, *memStore, *engine.Engine, *review.Trigger, *review.Queue, *cliToolRegistry) {
	model := &schema.OntologyModel{
		Version: "1.0",
		Domain:  "automotive",
		IntentHints: &schema.IntentHintsDef{
			OperationKeys: map[string]string{
				"多少钱": "lookup", "价格": "lookup", "售价": "lookup", "报价": "lookup",
				"哪个好": "compare",
				"列表":  "list",
				"刷新":  "invoke", "采集": "invoke", "更新": "invoke",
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
		},
	}

	store := &memStore{entities: make(map[string]*registry.Entity)}
	store.seed()

	eng := engine.New(engine.Config{
		Model:   model,
		Store:   store,
		KM:      km.NewMockClient(),
		RagKBID: "kb-automotive",
	})

	identity := review.NewMockIdentityProvider()
	queue := review.NewQueue()
	assigner := review.NewAssigner(identity, queue)
	rules := []*review.ReviewRule{
		{EntityType: "VehicleRecall", SkillTag: "recall-domain", SLAHours: 2, Priority: review.PriorityHigh},
	}
	trigger := review.NewTrigger(rules, queue, assigner)

	eng.SetReview(trigger, queue)

	toolRegistry := newCLIToolRegistry()
	refineSvc := refinement.NewService(refinement.NewMemoryStore(), nil)
	if err := tools.RegisterRefinementTools(toolRegistry, refineSvc); err != nil {
		panic(err)
	}

	return model, store, eng, trigger, queue, toolRegistry
}

type cliToolRegistry struct {
	tools map[string]tools.Tool
}

func newCLIToolRegistry() *cliToolRegistry {
	return &cliToolRegistry{tools: map[string]tools.Tool{}}
}

func (r *cliToolRegistry) Register(tool tools.Tool) error {
	r.tools[tool.Name()] = tool
	return nil
}

type memStore struct {
	entities map[string]*registry.Entity
}

func (m *memStore) seed() {
	m.entities["rc-001"] = &registry.Entity{ID: "rc-001", EntityType: "VehicleRecall", QualityState: registry.QualityVerified, Props: map[string]any{"brand": "宝马", "model": "X3", "reason": "燃油泵缺陷"}}
	m.entities["rc-002"] = &registry.Entity{ID: "rc-002", EntityType: "VehicleRecall", QualityState: registry.QualityVerified, Props: map[string]any{"brand": "宝马", "model": "5系", "reason": "安全气囊故障"}}
	m.entities["rc-003"] = &registry.Entity{ID: "rc-003", EntityType: "VehicleRecall", QualityState: registry.QualityVerified, Props: map[string]any{"brand": "奔驰", "model": "C级", "reason": "转向泄漏"}}
}

func (m *memStore) Put(_ context.Context, e *registry.Entity) error {
	m.entities[e.ID] = e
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
