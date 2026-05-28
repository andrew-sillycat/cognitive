package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"dintal.io/harvest/refinement"
	"dintal.io/harvest/trace"
	"dintal.io/ontology/provenance"
	"dintal.io/ontology/registry"
	"dintal.io/ontology/runtime"
	"dintal.io/ontology/schema"
)

const (
	demoQuestionID = "q-demo-001"
	demoChangeID   = "change-demo-001"
	demoVersionTo  = "1.1.0"
)

type refinementDemo struct {
	app        *app
	svc        *refinement.Service
	dispatcher *demoCollectionDispatcher
	flowID     string
	step       int
	logs       []string
	entities   []demoEntity
	answer     string
}

type demoCollectionDispatcher struct {
	called bool
}

func (d *demoCollectionDispatcher) DispatchCollection(_ context.Context, _ refinement.CollectionTask) error {
	d.called = true
	return nil
}

type demoEntity struct {
	ID            string         `json:"id"`
	EntityType    string         `json:"entityType"`
	Props         map[string]any `json:"props"`
	QualityState  string         `json:"qualityState"`
	SchemaVersion string         `json:"schemaVersion"`
	Provenance    demoProvenance `json:"provenance"`
}

type demoProvenance struct {
	SourceID        string  `json:"sourceId"`
	RawItemID       string  `json:"rawItemId"`
	OSSPath         string  `json:"ossPath"`
	EvidenceLocator string  `json:"evidenceLocator"`
	Pipeline        string  `json:"pipeline"`
	Confidence      float64 `json:"confidence"`
	TraceID         string  `json:"traceId"`
}

type demoState struct {
	Step             int               `json:"step"`
	TotalSteps       int               `json:"totalSteps"`
	CurrentStepTitle string            `json:"currentStepTitle"`
	Flow             *refinement.Flow  `json:"flow,omitempty"`
	DisplayChangeID  string            `json:"displayChangeId"`
	Entities         []demoEntity      `json:"entities"`
	Answer           string            `json:"answer"`
	Logs             []string          `json:"logs"`
	GraphHints       map[string]string `json:"graphHints"`
}

func newRefinementDemo(a *app) *refinementDemo {
	dispatcher := &demoCollectionDispatcher{}
	demo := &refinementDemo{app: a, dispatcher: dispatcher}
	demo.svc = refinement.NewService(refinement.NewMemoryStore(), fixedDemoNow)
	demo.svc.SetCollectionDispatcher(dispatcher)
	return demo
}

func (d *refinementDemo) state() demoState {
	var flow *refinement.Flow
	if d.flowID != "" {
		if got, err := d.svc.GetFlow(d.flowID); err == nil {
			flow = &got
		}
	}
	return demoState{
		Step:             d.step,
		TotalSteps:       len(demoStepTitles) - 1,
		CurrentStepTitle: demoStepTitles[d.step],
		Flow:             flow,
		DisplayChangeID:  demoChangeID,
		Entities:         append([]demoEntity{}, d.entities...),
		Answer:           d.answer,
		Logs:             append([]string{}, d.logs...),
		GraphHints: map[string]string{
			"propertyNode": "property:VehicleRecall.affected_count",
			"versionNode":  "version:" + demoVersionTo,
			"queryNode":    "question:" + demoQuestionID,
		},
	}
}

var demoStepTitles = []string{
	"未开始",
	"导师创建本体微调草案",
	"生成任务计划",
	"提交 DataArchitect 本体审核",
	"DataArchitect 审核通过",
	"应用本体变更并落版本",
	"生成采集任务",
	"执行采集并写入 unverified 数据",
	"Reviewer 审核数据通过",
	"关闭流程并写入查询溯源",
}

func (d *refinementDemo) reset() demoState {
	d.dispatcher = &demoCollectionDispatcher{}
	d.svc = refinement.NewService(refinement.NewMemoryStore(), fixedDemoNow)
	d.svc.SetCollectionDispatcher(d.dispatcher)
	d.flowID = ""
	d.step = 0
	d.logs = nil
	d.entities = nil
	d.answer = ""
	d.app.resetDemoData()
	return d.state()
}

func (d *refinementDemo) advance(ctx context.Context) (demoState, error) {
	if d.step >= len(demoStepTitles)-1 {
		return d.state(), nil
	}
	next := d.step + 1
	var err error
	switch next {
	case 1:
		err = d.createDraft()
	case 2:
		err = d.generatePlan()
	case 3:
		err = d.submitOntologyReview()
	case 4:
		err = d.approveOntology()
	case 5:
		err = d.applyOntologyChange()
	case 6:
		err = d.generateCollectionTask()
	case 7:
		err = d.dispatchCollection(ctx)
	case 8:
		err = d.approveData()
	case 9:
		err = d.closeFlow()
	}
	if err != nil {
		return demoState{}, err
	}
	d.step = next
	return d.state(), nil
}

func (d *refinementDemo) createDraft() error {
	flow, err := d.svc.CreateDraft(refinement.CreateDraftRequest{
		Actor:       "agent:mentor-001",
		EntityType:  "VehicleRecall",
		Field:       "affected_count",
		FieldType:   "int",
		Description: "召回影响车辆数量",
		Reason:      "历史问题频繁询问召回数量，当前本体缺少可查询字段",
		Source:      refinement.DraftSource{Type: "question", ID: "qt-demo-001", Title: "宝马X3召回影响数量是多少？"},
	})
	if err != nil {
		return err
	}
	d.flowID = flow.ID
	d.logs = append(d.logs, "[1/9] 导师创建草案: flow-001 / draft-001")
	return nil
}

func (d *refinementDemo) generatePlan() error {
	flow, err := d.svc.GeneratePlan(d.flowID, "system:harvest")
	if err != nil {
		return err
	}
	d.logs = append(d.logs, fmt.Sprintf("[2/9] 生成任务计划: %s", flow.Plan.ID))
	return nil
}

func (d *refinementDemo) submitOntologyReview() error {
	_, err := d.svc.SubmitOntologyReview(d.flowID, "agent:mentor-001")
	if err == nil {
		d.logs = append(d.logs, "[3/9] 提交 DataArchitect 本体审核")
	}
	return err
}

func (d *refinementDemo) approveOntology() error {
	_, err := d.svc.RecordOntologyVerdict(d.flowID, "user:data-architect-001", "DataArchitect", refinement.ReviewApproved, "召回影响数量是标准召回公告字段，允许进入正式本体")
	if err == nil {
		d.logs = append(d.logs, "[4/9] DataArchitect 审核通过")
	}
	return err
}

func (d *refinementDemo) applyOntologyChange() error {
	_, err := d.svc.ApplyApprovedChange(d.flowID, "system:ontology-kernel")
	if err != nil {
		return err
	}
	d.app.injectDemoOntologyChange()
	d.logs = append(d.logs, "[5/9] 应用本体变更: change-demo-001 / v1.0.0 → v1.1.0")
	return nil
}

func (d *refinementDemo) generateCollectionTask() error {
	flow, err := d.svc.GenerateCollectionTasks(d.flowID, "system:harvest")
	if err != nil {
		return err
	}
	d.logs = append(d.logs, fmt.Sprintf("[6/9] 生成采集任务: %s", flow.CollectionTasks[0].ID))
	return nil
}

func (d *refinementDemo) dispatchCollection(ctx context.Context) error {
	flow, err := d.svc.GetFlow(d.flowID)
	if err != nil {
		return err
	}
	flow, err = d.svc.DispatchCollectionTask(ctx, d.flowID, flow.CollectionTasks[0].ID, "system:scheduler")
	if err != nil {
		return err
	}
	if !d.dispatcher.called {
		return fmt.Errorf("demo dispatcher was not called")
	}
	d.entities = makeDemoEntities("unverified")
	d.app.injectDemoEntities(d.entities)
	d.logs = append(d.logs, fmt.Sprintf("[7/9] mock 采集并写入 unverified 数据: %s, %s", d.entities[0].ID, d.entities[1].ID))
	_ = flow
	return nil
}

func (d *refinementDemo) approveData() error {
	if len(d.entities) == 0 {
		return fmt.Errorf("demo entities are missing")
	}
	_, err := d.svc.CreateDataReviewTasks(d.flowID, "system:harvest", []string{d.entities[0].ID, d.entities[1].ID})
	if err != nil {
		return err
	}
	_, err = d.svc.RecordDataVerdict(d.flowID, "user:reviewer-001", "Reviewer", refinement.ReviewApproved, "来源为官方公告，affected_count 与原始公告一致")
	if err != nil {
		return err
	}
	for i := range d.entities {
		d.entities[i].QualityState = string(registry.QualityVerified)
	}
	d.app.markDemoEntitiesVerified()
	d.logs = append(d.logs, "[8/9] Reviewer 数据审核通过: verified")
	return nil
}

func (d *refinementDemo) closeFlow() error {
	_, err := d.svc.Close(d.flowID, "system:harvest", "闭环完成")
	if err != nil {
		return err
	}
	d.answer = "宝马X3 本次召回影响 12850 辆。"
	d.app.injectDemoQueryTrace(d.answer)
	d.logs = append(d.logs, "[9/9] 流程关闭: closed；写入 q-demo-001 查询溯源")
	return nil
}

func (a *app) apiDemoState(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(a.demo.state())
}

func (a *app) apiDemoAdvance(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	state, err := a.demo.advance(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(state)
}

func (a *app) apiDemoReset(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(a.demo.reset())
}

func (a *app) injectDemoOntologyChange() {
	if et, ok := a.model.EntityTypes["VehicleRecall"]; ok {
		if et.Properties == nil {
			et.Properties = map[string]schema.PropertyDef{}
		}
		et.Properties["affected_count"] = schema.PropertyDef{Type: "integer", Description: "召回影响车辆数量", DisplayLabel: "影响数量", SemanticKind: "stateful"}
		a.model.EntityTypes["VehicleRecall"] = et
	}
	a.model.Version = demoVersionTo
	a.ontTrace.Record(trace.OntologyChange{
		ID:          demoChangeID,
		VersionFrom: "1.0.0",
		VersionTo:   demoVersionTo,
		ChangeType:  runtime.ChangeAddProperty,
		EntityType:  "VehicleRecall",
		Field:       "affected_count",
		NewValue:    map[string]any{"type": "integer", "description": "召回影响车辆数量", "semantic_kind": "stateful", "provenance": "full"},
		Actor:       "user:data-architect-001",
		Reason:      "召回影响数量是标准召回公告字段，允许进入正式本体",
		AppliedAt:   fixedDemoNow(),
	})
}

func (a *app) injectDemoEntities(entities []demoEntity) {
	ctx := context.Background()
	for _, entity := range entities {
		quality := registry.QualityUnverified
		if entity.QualityState == string(registry.QualityVerified) {
			quality = registry.QualityVerified
		}
		a.store.Put(ctx, &registry.Entity{
			ID:             entity.ID,
			EntityType:     entity.EntityType,
			TenantID:       "default",
			SourceID:       entity.Provenance.SourceID,
			IdentityFields: map[string]any{"recall_id": entity.ID},
			Props:          entity.Props,
			ContentHash:    registry.ComputeContentHash(entity.Props),
			QualityState:   quality,
			SyncState:      registry.SyncPending,
			SchemaVersion:  entity.SchemaVersion,
			CreatedAt:      fixedDemoNow(),
			UpdatedAt:      fixedDemoNow(),
		})
		a.prov.Record(ctx, &provenance.Provenance{
			EntityID:     entity.ID,
			PropertyName: "affected_count",
			Origin: provenance.Origin{
				SourceID:        entity.Provenance.SourceID,
				RawItemID:       entity.Provenance.RawItemID,
				OSSPath:         entity.Provenance.OSSPath,
				EvidenceLocator: entity.Provenance.EvidenceLocator,
				CollectedAt:     fixedDemoNow(),
			},
			Derivation: provenance.Derivation{
				Pipeline:         "api_extract",
				ExtractorVersion: "demo-1.0.0",
				Confidence:       entity.Provenance.Confidence,
				TraceID:          entity.Provenance.TraceID,
				DerivedAt:        fixedDemoNow(),
			},
			CreatedAt: fixedDemoNow(),
		})
	}
}

func (a *app) markDemoEntitiesVerified() {
	for _, id := range []string{"rc-demo-001", "rc-demo-002"} {
		entity, err := a.store.Get(context.Background(), id)
		if err != nil {
			continue
		}
		entity.QualityState = registry.QualityVerified
		entity.UpdatedAt = fixedDemoNow()
		a.store.Put(context.Background(), entity)
		provs, _ := a.prov.GetByEntity(context.Background(), id)
		if len(provs) > 0 {
			a.prov.RecordMutation(context.Background(), &provenance.Mutation{ProvenanceID: provs[0].ID, MutationType: "manual_review", Actor: "user:reviewer-001", NewValue: "verified", Reason: "来源为官方公告，affected_count 与原始公告一致", MutatedAt: fixedDemoNow()})
		}
	}
}

func (a *app) injectDemoQueryTrace(answer string) {
	provs, _ := a.prov.GetByEntity(context.Background(), "rc-demo-001")
	var prov *provenance.Provenance
	if len(provs) > 0 {
		prov = provs[0]
	}
	full := trace.FullQueryTrace{
		ID:        demoQuestionID,
		Question:  "宝马X3召回影响数量是多少？",
		Timestamp: fixedDemoNow().Add(8 * time.Minute),
		Duration:  9 * time.Millisecond,
		Intent: trace.IntentTrace{
			Entities:   []trace.EntityHit{{Type: "VehicleRecall", Name: "宝马X3召回", ID: "rc-demo-001", Confidence: 0.96}},
			Properties: []string{"affected_count"},
			Operation:  "lookup",
			Method:     "demo_refinement_flow",
			Confidence: 0.97,
			Trace:      []string{"历史问题命中 VehicleRecall", "新字段 affected_count 已通过本体审核", "只读取 verified 数据"},
			Duration:   2 * time.Millisecond,
		},
		Plan:      trace.PlanTrace{Steps: []trace.PlanStepTrace{{ID: "step-demo-001", Storage: "registry", Operation: "lookup", EntityType: "VehicleRecall", Fields: []string{"brand", "model", "affected_count"}, Filters: map[string]any{"brand": "宝马", "model": "X3"}, OAGExpr: "Registry.VehicleRecall[brand=宝马, model=X3].affected_count"}}, Batches: 1, Storages: []string{"registry"}},
		Execution: []trace.StepTrace{{StepID: "step-demo-001", Storage: "registry", Operation: "lookup", Duration: 4 * time.Millisecond, ResultCount: 1}},
		Results:   []trace.ResultTrace{{EntityID: "rc-demo-001", EntityType: "VehicleRecall", Properties: map[string]any{"brand": "宝马", "model": "X3", "affected_count": 12850}, Quality: string(registry.QualityVerified), Provenance: prov}},
		Answer:    trace.AnswerTrace{Text: answer, Template: "single_property_lookup", SourceRefs: []string{"samr_recall_notice/raw-recall-bmw-x3-2026-001/$.recall.affected_count"}, Confidence: 0.97},
		Stats:     trace.QueryStats{TotalDuration: 9 * time.Millisecond, IntentDuration: 2 * time.Millisecond, PlanDuration: time.Millisecond, ExecDuration: 4 * time.Millisecond, TotalEntities: 1, ReturnedEntities: 1, PropertyCoverage: 1, StorageBreakdown: map[string]time.Duration{"registry": 4 * time.Millisecond}, QualityDist: map[string]int{string(registry.QualityVerified): 1}},
	}
	full.Insights = trace.Analyze(full)
	a.tracer.Record(full)
}

func (a *app) resetDemoData() {
	if et, ok := a.model.EntityTypes["VehicleRecall"]; ok {
		delete(et.Properties, "affected_count")
		a.model.EntityTypes["VehicleRecall"] = et
	}
	a.model.Version = "1.0"
	a.store.removeDemoEntities()
	a.prov.removeDemoRecords()
	a.tracer = newQueryTracerWithoutDemo(a.tracer)
	a.ontTrace = newOntologyTracerWithoutDemo(a.ontTrace)
}

func (s *memReg) removeDemoEntities() {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.entities, "rc-demo-001")
	delete(s.entities, "rc-demo-002")
}

func (s *memProv) removeDemoRecords() {
	s.mu.Lock()
	defer s.mu.Unlock()
	var provs []*provenance.Provenance
	for _, p := range s.provs {
		if !strings.HasPrefix(p.EntityID, "rc-demo-") {
			provs = append(provs, p)
		}
	}
	s.provs = provs
	var muts []*provenance.Mutation
	for _, m := range s.muts {
		if m.Actor != "user:reviewer-001" || m.NewValue != "verified" {
			muts = append(muts, m)
		}
	}
	s.muts = muts
}

func newQueryTracerWithoutDemo(old *trace.QueryTracer) *trace.QueryTracer {
	fresh := trace.NewQueryTracer()
	for _, item := range old.List() {
		if item.ID != demoQuestionID {
			fresh.Record(item)
		}
	}
	return fresh
}

func newOntologyTracerWithoutDemo(old *trace.OntologyTracer) *trace.OntologyTracer {
	fresh := trace.NewOntologyTracer()
	for _, item := range old.List() {
		if item.ID != demoChangeID {
			fresh.Record(item)
		}
	}
	return fresh
}

func makeDemoEntities(quality string) []demoEntity {
	return []demoEntity{
		{
			ID:         "rc-demo-001",
			EntityType: "VehicleRecall",
			Props: map[string]any{
				"recall_id":      "rc-demo-001",
				"brand":          "宝马",
				"model":          "X3",
				"recall_date":    "2026-05-20",
				"reason":         "燃油泵控制模块隐患",
				"affected_count": 12850,
				"schema_version": demoVersionTo,
			},
			QualityState:  quality,
			SchemaVersion: demoVersionTo,
			Provenance:    demoProvenance{SourceID: "samr_recall_notice", RawItemID: "raw-recall-bmw-x3-2026-001", OSSPath: "oss://demo/raw/samr/bmw-x3-recall.json", EvidenceLocator: "$.recall.affected_count", Pipeline: "api_extract/demo-1.0.0", Confidence: 0.98, TraceID: "trace-demo-001"},
		},
		{
			ID:         "rc-demo-002",
			EntityType: "VehicleRecall",
			Props: map[string]any{
				"recall_id":      "rc-demo-002",
				"brand":          "宝马",
				"model":          "5系",
				"recall_date":    "2026-05-18",
				"reason":         "安全气囊控制单元隐患",
				"affected_count": 6200,
				"schema_version": demoVersionTo,
			},
			QualityState:  quality,
			SchemaVersion: demoVersionTo,
			Provenance:    demoProvenance{SourceID: "samr_recall_notice", RawItemID: "raw-recall-bmw-5-2026-001", OSSPath: "oss://demo/raw/samr/bmw-5-recall.json", EvidenceLocator: "$.recall.affected_count", Pipeline: "api_extract/demo-1.0.0", Confidence: 0.97, TraceID: "trace-demo-002"},
		},
	}
}

func fixedDemoNow() time.Time {
	return time.Date(2026, 5, 26, 10, 0, 0, 0, time.UTC)
}
