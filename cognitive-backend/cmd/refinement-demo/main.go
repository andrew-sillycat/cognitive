package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"dintal.io/harvest/refinement"
)

type demoResult struct {
	Flow        refinement.Flow
	Entities    []demoEntity
	QueryAnswer string
}

type demoEntity struct {
	ID            string
	EntityType    string
	Props         map[string]any
	QualityState  string
	SchemaVersion string
	Provenance    demoProvenance
}

type demoProvenance struct {
	SourceID        string
	RawItemID       string
	OSSPath         string
	EvidenceLocator string
	Pipeline        string
	Confidence      float64
	TraceID         string
}

type demoDispatcher struct {
	called bool
}

func (d *demoDispatcher) DispatchCollection(_ context.Context, _ refinement.CollectionTask) error {
	d.called = true
	return nil
}

func main() {
	if _, err := runDemo(context.Background(), os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "refinement demo failed: %v\n", err)
		os.Exit(1)
	}
}

func runDemo(ctx context.Context, out io.Writer) (demoResult, error) {
	dispatcher := &demoDispatcher{}
	svc := refinement.NewService(refinement.NewMemoryStore(), fixedDemoNow)
	svc.SetCollectionDispatcher(dispatcher)

	fmt.Fprintln(out, "═══ Harvest Refinement Demo ═══")
	fmt.Fprintln(out)
	fmt.Fprintln(out, "[1/9] 历史问题触发本体微调")
	fmt.Fprintln(out, "  Question ID: qt-demo-001")
	fmt.Fprintln(out, "  Question: 宝马X3召回影响数量是多少？")
	fmt.Fprintln(out, "  Observed Gap: VehicleRecall 缺少 affected_count 字段，无法回答召回影响数量。")

	flow, err := svc.CreateDraft(refinement.CreateDraftRequest{
		Actor:       "agent:mentor-001",
		EntityType:  "VehicleRecall",
		Field:       "affected_count",
		FieldType:   "int",
		Description: "召回影响车辆数量",
		Reason:      "历史问题频繁询问召回数量，当前本体缺少可查询字段",
		Source: refinement.DraftSource{
			Type:  "question",
			ID:    "qt-demo-001",
			Title: "宝马X3召回影响数量是多少？",
		},
	})
	if err != nil {
		return demoResult{}, err
	}
	fmt.Fprintf(out, "[2/9] 导师创建草案: %s / %s\n", flow.ID, flow.Draft.ID)
	fmt.Fprintf(out, "  EntityType: %s\n", flow.Draft.EntityType)
	fmt.Fprintf(out, "  Field: %s (%s)\n", flow.Draft.Field, flow.Draft.FieldType)
	fmt.Fprintf(out, "  Reason: %s\n", flow.Draft.Reason)

	flow, err = svc.GeneratePlan(flow.ID, "system:harvest")
	if err != nil {
		return demoResult{}, err
	}
	fmt.Fprintf(out, "[3/9] 生成任务计划: %s\n", flow.Plan.ID)
	fmt.Fprintf(out, "  Risk: %s\n", flow.Plan.Risk)
	fmt.Fprintf(out, "  Affected: %s.%s\n", flow.Plan.AffectedEntityType, flow.Plan.AffectedField)
	fmt.Fprintf(out, "  AffectedQueries: %s\n", strings.Join(flow.Plan.AffectedQueries, ", "))
	fmt.Fprintln(out, "  CollectionSuggestion: samr_recall_notice / api_extract / freshness=24h")

	flow, err = svc.SubmitOntologyReview(flow.ID, "agent:mentor-001")
	if err != nil {
		return demoResult{}, err
	}
	flow, err = svc.RecordOntologyVerdict(flow.ID, "user:data-architect-001", "DataArchitect", refinement.ReviewApproved, "召回影响数量是标准召回公告字段，允许进入正式本体")
	if err != nil {
		return demoResult{}, err
	}
	fmt.Fprintln(out, "[4/9] DataArchitect 审核通过")
	fmt.Fprintln(out, "  VerdictBy: user:data-architect-001")
	fmt.Fprintln(out, "  Reason: 召回影响数量是标准召回公告字段，允许进入正式本体")

	flow, err = svc.ApplyApprovedChange(flow.ID, "system:ontology-kernel")
	if err != nil {
		return demoResult{}, err
	}
	displayChangeID := "change-demo-001"
	fmt.Fprintf(out, "[5/9] 应用本体变更: %s / v1.0.0 → v1.1.0\n", displayChangeID)
	fmt.Fprintf(out, "  ServiceAppliedChangeID: %s\n", flow.AppliedChangeID)
	fmt.Fprintln(out, "  ChangeType: add_property")
	fmt.Fprintln(out, "  Property: VehicleRecall.affected_count int / provenance=full")

	flow, err = svc.GenerateCollectionTasks(flow.ID, "system:harvest")
	if err != nil {
		return demoResult{}, err
	}
	fmt.Fprintf(out, "[6/9] 生成采集任务: %s\n", flow.CollectionTasks[0].ID)
	fmt.Fprintf(out, "  FlowID: %s\n", flow.CollectionTasks[0].FlowID)
	fmt.Fprintf(out, "  AppliedChangeID: %s\n", displayChangeID)
	fmt.Fprintln(out, "  Source: samr_recall_notice / raw-recall-bmw-x3-2026-001 / $.recall.affected_count")

	flow, err = svc.DispatchCollectionTask(ctx, flow.ID, flow.CollectionTasks[0].ID, "system:scheduler")
	if err != nil {
		return demoResult{}, err
	}
	if !dispatcher.called {
		return demoResult{}, fmt.Errorf("demo dispatcher was not called")
	}
	entities := demoEntities()
	fmt.Fprintf(out, "[7/9] mock 采集并写入 unverified 数据: %s, %s\n", entities[0].ID, entities[1].ID)
	for _, entity := range entities {
		fmt.Fprintf(out, "  %s: %s %s affected_count=%v quality_state=unverified schema_version=%s\n",
			entity.ID,
			entity.Props["brand"],
			entity.Props["model"],
			entity.Props["affected_count"],
			entity.SchemaVersion,
		)
	}
	fmt.Fprintln(out, "  Provenance rc-demo-001.affected_count:")
	fmt.Fprintf(out, "    origin: %s / %s / %s\n", entities[0].Provenance.SourceID, entities[0].Provenance.RawItemID, entities[0].Provenance.EvidenceLocator)
	fmt.Fprintf(out, "    oss: %s\n", entities[0].Provenance.OSSPath)
	fmt.Fprintf(out, "    derivation: %s confidence=%.2f trace=%s\n", entities[0].Provenance.Pipeline, entities[0].Provenance.Confidence, entities[0].Provenance.TraceID)

	flow, err = svc.CreateDataReviewTasks(flow.ID, "system:harvest", []string{entities[0].ID, entities[1].ID})
	if err != nil {
		return demoResult{}, err
	}
	flow, err = svc.RecordDataVerdict(flow.ID, "user:reviewer-001", "Reviewer", refinement.ReviewApproved, "来源为官方公告，affected_count 与原始公告一致")
	if err != nil {
		return demoResult{}, err
	}
	for i := range entities {
		entities[i].QualityState = "verified"
	}
	fmt.Fprintf(out, "[8/9] Reviewer 数据审核通过: %s\n", flow.DataResolution)
	fmt.Fprintln(out, "  VerdictBy: user:reviewer-001")
	fmt.Fprintln(out, "  Reason: 来源为官方公告，affected_count 与原始公告一致")

	flow, err = svc.Close(flow.ID, "system:harvest", "闭环完成")
	if err != nil {
		return demoResult{}, err
	}
	fmt.Fprintf(out, "[9/9] 流程关闭: %s\n", flow.Stage)

	queryAnswer := "宝马X3 本次召回影响 12850 辆。"
	fmt.Fprintln(out)
	fmt.Fprintln(out, "查询溯源:")
	fmt.Fprintln(out, "  Query ID: q-demo-001")
	fmt.Fprintln(out, "  Question: 宝马X3召回影响数量是多少？")
	fmt.Fprintf(out, "  Answer: %s\n", queryAnswer)
	fmt.Fprintln(out, "  Evidence: rc-demo-001.affected_count ← samr_recall_notice / raw-recall-bmw-x3-2026-001 / $.recall.affected_count")

	fmt.Fprintln(out)
	fmt.Fprintln(out, "Workbench verification:")
	fmt.Fprintln(out, "  当前 CLI 演示数据在终端展示；工作台已有 seeded ontology/query provenance 示例。下一步可把 CLI fixture 接入工作台。")
	fmt.Fprintln(out, "  1. 启动工作台：go run ./cmd/harvest-query-trace")
	fmt.Fprintln(out, "  2. 打开：http://localhost:9902")
	fmt.Fprintln(out, "  3. 本体变更时间线：http://localhost:9902/ontology")
	fmt.Fprintln(out, "  4. 查询溯源：http://localhost:9902/query")
	fmt.Fprintln(out, "  5. 认知图谱：http://localhost:9902")

	return demoResult{Flow: flow, Entities: entities, QueryAnswer: queryAnswer}, nil
}

func demoEntities() []demoEntity {
	return []demoEntity{
		{
			ID:         "rc-demo-001",
			EntityType: "VehicleRecall",
			Props: map[string]any{
				"brand":          "宝马",
				"model":          "X3",
				"recall_date":    "2026-05-20",
				"reason":         "燃油泵控制模块隐患",
				"affected_count": 12850,
			},
			QualityState:  "unverified",
			SchemaVersion: "1.1.0",
			Provenance: demoProvenance{
				SourceID:        "samr_recall_notice",
				RawItemID:       "raw-recall-bmw-x3-2026-001",
				OSSPath:         "oss://demo/raw/samr/bmw-x3-recall.json",
				EvidenceLocator: "$.recall.affected_count",
				Pipeline:        "api_extract/demo-1.0.0",
				Confidence:      0.98,
				TraceID:         "trace-demo-001",
			},
		},
		{
			ID:         "rc-demo-002",
			EntityType: "VehicleRecall",
			Props: map[string]any{
				"brand":          "宝马",
				"model":          "5系",
				"recall_date":    "2026-05-18",
				"reason":         "安全气囊控制单元隐患",
				"affected_count": 6200,
			},
			QualityState:  "unverified",
			SchemaVersion: "1.1.0",
			Provenance: demoProvenance{
				SourceID:        "samr_recall_notice",
				RawItemID:       "raw-recall-bmw-5-2026-001",
				OSSPath:         "oss://demo/raw/samr/bmw-5-recall.json",
				EvidenceLocator: "$.recall.affected_count",
				Pipeline:        "api_extract/demo-1.0.0",
				Confidence:      0.97,
				TraceID:         "trace-demo-002",
			},
		},
	}
}

func fixedDemoNow() time.Time {
	return time.Date(2026, 5, 26, 10, 0, 0, 0, time.UTC)
}
