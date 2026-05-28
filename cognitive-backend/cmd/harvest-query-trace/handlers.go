package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"dintal.io/harvest/trace"
	"dintal.io/ontology/provenance"
	"dintal.io/ontology/registry"
	"dintal.io/ontology/schema"
)

// --- OntologyAccessor ---

type modelAccessor struct{ model *schema.OntologyModel }

func (m *modelAccessor) GetEntityType(name string) *schema.EntityTypeDef {
	if et, ok := m.model.EntityTypes[name]; ok {
		return &et
	}
	return nil
}
func (m *modelAccessor) GetProperty(entityType, propName string) *schema.PropertyDef {
	if et, ok := m.model.EntityTypes[entityType]; ok {
		if pd, ok := et.Properties[propName]; ok {
			return &pd
		}
	}
	return nil
}
func (m *modelAccessor) GetRelation(relType string) *schema.RelationDef {
	for i := range m.model.Relations {
		if m.model.Relations[i].Type == relType {
			return &m.model.Relations[i]
		}
	}
	return nil
}

// --- Memory stores ---

type memReg struct {
	mu       sync.RWMutex
	entities map[string]*registry.Entity
}

func newMemReg() *memReg { return &memReg{entities: make(map[string]*registry.Entity)} }

func (s *memReg) Get(_ context.Context, id string) (*registry.Entity, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if e, ok := s.entities[id]; ok {
		return e, nil
	}
	return nil, fmt.Errorf("entity %s not found", id)
}

func (s *memReg) Put(_ context.Context, e *registry.Entity) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.entities[e.ID] = e
	return nil
}
func (s *memReg) Query(_ context.Context, f registry.EntityFilter) ([]*registry.Entity, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var r []*registry.Entity
	for _, e := range s.entities {
		if f.EntityType != "" && e.EntityType != f.EntityType {
			continue
		}
		if f.TenantID != "" && e.TenantID != f.TenantID {
			continue
		}
		if f.QualityState != nil && e.QualityState != *f.QualityState {
			continue
		}
		r = append(r, e)
	}
	return r, nil
}

func (s *memReg) FindByIdentity(_ context.Context, entityType string, identity map[string]any) (*registry.Entity, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, e := range s.entities {
		if e.EntityType != entityType {
			continue
		}
		matched := true
		for key, value := range identity {
			if e.IdentityFields[key] != value {
				matched = false
				break
			}
		}
		if matched {
			return e, nil
		}
	}
	return nil, nil
}

func (s *memReg) Delete(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.entities, id)
	return nil
}

func (s *memReg) GetRelation(context.Context, string) (*registry.RelationInstance, error) {
	return nil, nil
}
func (s *memReg) PutRelation(context.Context, *registry.RelationInstance) error { return nil }
func (s *memReg) QueryRelations(context.Context, registry.RelationFilter) ([]*registry.RelationInstance, error) {
	return nil, nil
}

type memProv struct {
	mu    sync.RWMutex
	provs []*provenance.Provenance
	muts  []*provenance.Mutation
	seq   atomic.Int64
}

func newMemProv() *memProv { return &memProv{} }
func (s *memProv) Record(_ context.Context, p *provenance.Provenance) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	p.ID = s.seq.Add(1)
	s.provs = append(s.provs, p)
	return nil
}
func (s *memProv) RecordMutation(_ context.Context, m *provenance.Mutation) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	m.ID = s.seq.Add(1)
	s.muts = append(s.muts, m)
	return nil
}
func (s *memProv) GetByEntity(_ context.Context, entityID string) ([]*provenance.Provenance, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var r []*provenance.Provenance
	for _, p := range s.provs {
		if p.EntityID == entityID {
			r = append(r, p)
		}
	}
	return r, nil
}

func (s *memProv) GetByProperty(_ context.Context, entityID, propertyName string) (*provenance.Provenance, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, p := range s.provs {
		if p.EntityID == entityID && p.PropertyName == propertyName {
			return p, nil
		}
	}
	return nil, nil
}

// --- Seed entity data ---

func (a *app) seedData() {
	ctx := context.Background()
	now := time.Now()
	a.seedReasoningDemoData(ctx, now)
	recalls := []map[string]any{
		{"recall_id": "2025-RC-001", "brand": "宝马", "model": "X3/X4", "affected_count": 31524, "reason": "燃油箱通气管路布置不当", "recall_date": "2025-04-15"},
		{"recall_id": "2025-RC-002", "brand": "奔驰", "model": "EQS/EQE", "affected_count": 8762, "reason": "高压电池管理软件存在缺陷", "recall_date": "2025-04-22"},
		{"recall_id": "2025-RC-003", "brand": "宝马", "model": "5系/X5", "affected_count": 12300, "reason": "制动助力器真空泵密封不良", "recall_date": "2025-05-05"},
		{"recall_id": "2025-RC-004", "brand": "丰田", "model": "凯美瑞/RAV4", "affected_count": 42100, "reason": "发动机ECU程序不当", "recall_date": "2025-05-18"},
		{"recall_id": "2025-RC-005", "brand": "奔驰", "model": "C级/E级", "affected_count": 5600, "reason": "安全气囊控制单元软件错误", "recall_date": "2025-05-20"},
	}
	for _, data := range recalls {
		identity := map[string]any{"recall_id": data["recall_id"]}
		entityID := registry.ComputeEntityID("VehicleRecall", identity)
		quality := registry.QualityVerified
		if data["recall_id"] == "2025-RC-004" {
			quality = registry.QualityUnverified
		}
		if data["recall_id"] == "2025-RC-005" {
			quality = registry.QualityRejected
		}
		a.store.Put(ctx, &registry.Entity{
			ID: entityID, EntityType: "VehicleRecall", TenantID: "default",
			SourceID: "samr-recall-main", IdentityFields: identity, Props: data,
			ContentHash: registry.ComputeContentHash(data), QualityState: quality,
			SyncState: registry.SyncPending, SchemaVersion: "1.0", CreatedAt: now, UpdatedAt: now,
		})
		a.prov.Record(ctx, &provenance.Provenance{
			EntityID: entityID,
			Origin: provenance.Origin{
				SourceID: "samr-recall-main", RawItemID: data["recall_id"].(string),
				EvidenceLocator: fmt.Sprintf("https://www.samr.gov.cn/recall/%s", data["recall_id"]),
				CollectedAt:     now.Add(-48 * time.Hour),
			},
			Derivation: provenance.Derivation{
				Pipeline: "harvest-recall-pipeline", ExtractorVersion: "v1.0",
				ModelID: "css_extract", Confidence: 0.95, DerivedAt: now.Add(-47 * time.Hour),
			},
			CreatedAt: now,
		})
	}
	// 审核 mutation
	provs, _ := a.prov.GetByEntity(ctx, registry.ComputeEntityID("VehicleRecall", map[string]any{"recall_id": "2025-RC-001"}))
	if len(provs) > 0 {
		a.prov.RecordMutation(ctx, &provenance.Mutation{
			ProvenanceID: provs[0].ID, MutationType: "manual_review",
			Actor: "user:reviewer-001", NewValue: "verified",
			Reason: "数据核实通过", MutatedAt: now.Add(-12 * time.Hour),
		})
	}
}

// --- Seed historical query traces (already happened) ---

func (a *app) seedTraces() {
	ctx := context.Background()
	now := time.Now()

	type seedQuery struct {
		question string
		ago      time.Duration
		answer   string
	}
	queries := []seedQuery{
		{"宝马有哪些召回", 2 * time.Hour, "宝马目前有2条召回记录：\n1. X3/X4 — 燃油箱通气管路布置不当，影响31524辆（2025-04-15）\n2. 5系/X5 — 制动助力器真空泵密封不良，影响12300辆（2025-05-05）"},
		{"奔驰召回", 90 * time.Minute, "奔驰目前有1条有效召回记录：\n1. EQS/EQE — 高压电池管理软件存在缺陷，影响8762辆（2025-04-22）"},
		{"丰田凯美瑞召回原因", 45 * time.Minute, "丰田凯美瑞/RAV4召回原因：发动机ECU程序不当，怠速时可能熄火。影响42100辆，召回日期2025-05-18。（数据待审核）"},
		{"有哪些召回", 20 * time.Minute, "当前共有4条有效召回记录（1条已过滤）：\n1. 宝马 X3/X4 — 燃油箱通气管路（31524辆）\n2. 奔驰 EQS/EQE — 电池管理软件（8762辆）\n3. 宝马 5系/X5 — 真空泵密封（12300辆）\n4. 丰田 凯美瑞/RAV4 — ECU程序（42100辆，待审核）"},
		{"宝马X3召回数量", 5 * time.Minute, "宝马X3/X4召回影响数量：31524辆。来源：国家市场监管总局公告2025-RC-001。"},
	}

	for i, sq := range queries {
		start := now.Add(-sq.ago)
		intentStart := start

		result := a.router.Route(sq.question)
		intentDur := 3*time.Millisecond + time.Duration(i)*time.Millisecond

		intentTrace := trace.IntentTrace{
			Operation:   result.Operation,
			Properties:  result.Properties,
			Constraints: result.Constraints,
			Method:      result.ResolvedBy,
			Confidence:  result.Confidence,
			Trace:       result.Trace,
			Duration:    intentDur,
		}
		if result.Relation != "" {
			intentTrace.Relations = []string{result.Relation}
		}
		for _, e := range result.Entities {
			intentTrace.Entities = append(intentTrace.Entities, trace.EntityHit{
				Type: e.Type, Name: e.Name, ID: e.ID, Confidence: e.Confidence,
			})
		}

		plan := a.planner.Plan(result)
		planDur := time.Millisecond

		storageSet := map[string]bool{}
		var planSteps []trace.PlanStepTrace
		for _, step := range plan.Steps {
			storageSet[step.Storage] = true
			planSteps = append(planSteps, trace.PlanStepTrace{
				ID: step.ID, Storage: step.Storage, Operation: step.Operation,
				EntityType: step.EntityType, Fields: step.Fields,
				Filters: step.Filters, DependsOn: step.DependsOn,
				OAGExpr: trace.FormatOAG(step),
			})
		}
		var storages []string
		for s := range storageSet {
			storages = append(storages, s)
		}
		batches := plan.Batches()
		planTrace := trace.PlanTrace{Steps: planSteps, Batches: len(batches), Storages: storages}

		// Execute against real data
		execDur := 5*time.Millisecond + time.Duration(i)*2*time.Millisecond
		var execTraces []trace.StepTrace
		var results []trace.ResultTrace
		totalEntities, filteredEntities := 0, 0
		storageBreakdown := map[string]time.Duration{}
		qualityDist := map[string]int{}

		for _, step := range plan.Steps {
			stepDur := 4*time.Millisecond + time.Duration(i)*time.Millisecond
			st := trace.StepTrace{StepID: step.ID, Storage: step.Storage, Operation: step.Operation, Duration: stepDur}

			if step.Storage == "registry" {
				entities, _ := a.store.Query(ctx, registry.EntityFilter{EntityType: step.EntityType})
				matched := filterEntities(entities, step.Filters)
				totalEntities = len(matched)
				var returned []*registry.Entity
				for _, e := range matched {
					qualityDist[string(e.QualityState)]++
					if e.QualityState == registry.QualityRejected {
						filteredEntities++
						continue
					}
					returned = append(returned, e)
				}
				st.ResultCount = len(returned)
				st.FilteredCount = totalEntities - len(returned)

				for _, e := range returned {
					rt := trace.ResultTrace{
						EntityID: e.ID, EntityType: e.EntityType,
						Properties: e.Props, Quality: string(e.QualityState),
					}
					provs, _ := a.prov.GetByEntity(ctx, e.ID)
					if len(provs) > 0 {
						rt.Provenance = provs[0]
					}
					results = append(results, rt)
				}
			}
			storageBreakdown[step.Storage] += stepDur
			execTraces = append(execTraces, st)
		}

		totalDur := intentDur + planDur + execDur
		propCoverage := 0.0
		if len(results) > 0 && len(intentTrace.Entities) > 0 {
			if et, ok := a.model.EntityTypes[intentTrace.Entities[0].Type]; ok && len(et.Properties) > 0 {
				propCoverage = float64(len(results[0].Properties)) / float64(len(et.Properties))
			}
		}

		ft := trace.FullQueryTrace{
			ID: fmt.Sprintf("qt-%03d", i+1), Question: sq.question,
			Timestamp: intentStart, Duration: totalDur,
			Intent: intentTrace, Plan: planTrace, Execution: execTraces, Results: results,
			Answer: trace.AnswerTrace{
				Text:       sq.answer,
				Template:   "entity_list",
				SourceRefs: sourceRefs(results),
				Confidence: intentTrace.Confidence,
			},
			Stats: trace.QueryStats{
				TotalDuration: totalDur, IntentDuration: intentDur,
				PlanDuration: planDur, ExecDuration: execDur,
				TotalEntities: totalEntities, FilteredEntities: filteredEntities,
				ReturnedEntities: len(results), PropertyCoverage: propCoverage,
				StorageBreakdown: storageBreakdown, QualityDist: qualityDist,
			},
		}
		ft.Insights = trace.Analyze(ft)
		a.tracer.Record(ft)
	}
}

// --- API handlers ---

func (a *app) apiTraces(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(a.tracer.List())
}

func (a *app) apiTraceByID(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/trace/")
	t := a.tracer.Get(id)
	if t == nil {
		http.Error(w, "not found", 404)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(t)
}

func (a *app) cognitiveGraphInput() trace.CognitiveGraphInput {
	entities, _ := a.store.Query(context.Background(), registry.EntityFilter{})
	provenanceByEntity := make(map[string][]*provenance.Provenance)
	for _, entity := range entities {
		provs, _ := a.prov.GetByEntity(context.Background(), entity.ID)
		provenanceByEntity[entity.ID] = provs
	}
	return trace.CognitiveGraphInput{
		Model:              a.model,
		Queries:            a.tracer.List(),
		Changes:            a.ontTrace.List(),
		Entities:           entities,
		ProvenanceByEntity: provenanceByEntity,
	}
}

func (a *app) apiCognitiveGraph(w http.ResponseWriter, r *http.Request) {
	graph := trace.BuildCognitiveGraph(a.cognitiveGraphInput())
	graph = trace.FilterCognitiveGraph(graph, r.URL.Query().Get("view"), r.URL.Query().Get("since"))
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(graph)
}

func (a *app) apiCapabilityInsights(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(a.buildCapabilityInsights())
}

func (a *app) apiNodeDetail(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/node/")
	if id == "" {
		http.Error(w, "missing node id", 400)
		return
	}
	detail := a.resolveNodeDetail(id)
	if detail == nil {
		http.Error(w, "node not found", 404)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(detail)
}

func (a *app) resolveNodeDetail(id string) map[string]any {
	parts := strings.SplitN(id, ":", 2)
	if len(parts) != 2 {
		return nil
	}
	switch parts[0] {
	case "meta":
		return map[string]any{"id": id, "kind": "metamodel", "title": parts[1], "detail": metaModelDetail(parts[1])}
	case "ontology":
		if et, ok := a.model.EntityTypes[parts[1]]; ok {
			return map[string]any{"id": id, "kind": "ontology_type", "title": parts[1], "entityType": et}
		}
	case "property":
		entityType, propName, ok := splitPropertyRef(parts[1])
		if !ok {
			return nil
		}
		if et, ok := a.model.EntityTypes[entityType]; ok {
			if prop, ok := et.Properties[propName]; ok {
				return map[string]any{"id": id, "kind": "property", "title": parts[1], "entityType": entityType, "property": prop, "versions": a.propertyChanges(entityType, propName), "queries": a.queriesByProperty(propName)}
			}
		}
	case "relation":
		for _, rel := range a.model.Relations {
			if rel.Type == parts[1] {
				return map[string]any{"id": id, "kind": "relation", "title": rel.Type, "relation": rel}
			}
		}
	case "version":
		return map[string]any{"id": id, "kind": "version", "title": "v" + parts[1], "changes": a.ontTrace.ByVersion(parts[1])}
	case "entity":
		entity, err := a.store.Get(context.Background(), parts[1])
		if err != nil {
			return nil
		}
		provs, _ := a.prov.GetByEntity(context.Background(), parts[1])
		return map[string]any{"id": id, "kind": "entity", "title": parts[1], "entity": entity, "provenance": provs}
	case "question":
		if t := a.tracer.Get(parts[1]); t != nil {
			return map[string]any{"id": id, "kind": "question", "title": t.Question, "trace": t}
		}
	case "answer":
		if t := a.tracer.Get(parts[1]); t != nil {
			return map[string]any{"id": id, "kind": "answer", "title": "回答 " + parts[1], "answer": t.Answer}
		}
	case "evidence":
		evidenceParts := strings.Split(parts[1], ":")
		if len(evidenceParts) != 2 {
			return nil
		}
		provs, _ := a.prov.GetByEntity(context.Background(), evidenceParts[0])
		return map[string]any{"id": id, "kind": "evidence", "title": evidenceParts[0], "provenance": provs}
	}
	return nil
}

func splitPropertyRef(ref string) (string, string, bool) {
	idx := strings.LastIndex(ref, ".")
	if idx <= 0 || idx >= len(ref)-1 {
		return "", "", false
	}
	return ref[:idx], ref[idx+1:], true
}

func (a *app) propertyChanges(entityType, propName string) []trace.OntologyChange {
	var out []trace.OntologyChange
	for _, change := range a.ontTrace.List() {
		if change.EntityType == entityType && change.Field == propName {
			out = append(out, change)
		}
	}
	return out
}

func (a *app) queriesByProperty(propName string) []trace.FullQueryTrace {
	var out []trace.FullQueryTrace
	for _, t := range a.tracer.List() {
		matched := false
		for _, p := range t.Intent.Properties {
			if p == propName {
				matched = true
				break
			}
		}
		if !matched {
			for _, result := range t.Results {
				if _, ok := result.Properties[propName]; ok {
					matched = true
					break
				}
			}
		}
		if !matched && strings.Contains(t.Question, "数量") && strings.Contains(propName, "count") {
			matched = true
		}
		if matched {
			out = append(out, t)
		}
	}
	return out
}

func metaModelDetail(name string) map[string]any {
	details := map[string]map[string]any{
		"EntityTypeMetaSchema": {"fields": []string{"name", "alias", "identity_fields", "properties", "relations", "rules"}, "projection": []string{"Identity Matcher", "Lifecycle Manager"}},
		"PropertyMetaSchema":   {"fields": []string{"type", "required", "semantic_kind", "validation", "provenance"}, "projection": []string{"Validator", "QueryRouter", "Indexer"}},
		"RelationMetaSchema":   {"fields": []string{"type", "source_entity", "target_entity", "cardinality", "discovery"}, "projection": []string{"GraphQuerier", "Planner"}},
		"RuleMetaSchema":       {"fields": []string{"id", "rule_type", "execution_mode", "applies_to", "condition_expression"}, "projection": []string{"RuleEngine", "GapDetector"}},
		"ProvenanceMetaSchema": {"fields": []string{"origin", "derivation", "mutation"}, "projection": []string{"ProvenanceTracker", "AuditLog"}},
		"CapabilityMetaSchema": {"fields": []string{"id", "tool_name", "target_entity", "parameters", "governance"}, "projection": []string{"ToolRegistry", "PreconditionChecker"}},
		"EventTypeMetaSchema":  {"fields": []string{"name", "category", "related_entities", "properties", "triggers"}, "projection": []string{"EventBus", "TimelineQuerier"}},
		"InterfaceMetaSchema":  {"fields": []string{"name", "shared_properties", "implementations"}, "projection": []string{"Interface Resolver"}},
	}
	if detail, ok := details[name]; ok {
		return detail
	}
	return map[string]any{"fields": []string{}, "projection": []string{}}
}

// POST /api/analyze — 外部 LLM 回填分析结果
func (a *app) apiAnalyze(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", 405)
		return
	}
	var req struct {
		ID       string            `json:"id"`
		Analysis trace.LLMAnalysis `json:"analysis"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", 400)
		return
	}
	if !a.tracer.SetLLMAnalysis(req.ID, &req.Analysis) {
		http.Error(w, "trace not found", 404)
		return
	}
	w.WriteHeader(204)
}

func sourceRefs(results []trace.ResultTrace) []string {
	var refs []string
	for _, r := range results {
		if r.Provenance != nil && r.Provenance.Origin.EvidenceLocator != "" {
			refs = append(refs, r.Provenance.Origin.EvidenceLocator)
		}
	}
	return refs
}

func filterEntities(entities []*registry.Entity, filters map[string]any) []*registry.Entity {
	if len(filters) == 0 {
		return entities
	}
	var r []*registry.Entity
	for _, e := range entities {
		match := true
		for k, v := range filters {
			if ev, ok := e.Props[k]; ok {
				if fmt.Sprintf("%v", ev) != fmt.Sprintf("%v", v) {
					match = false
					break
				}
			}
		}
		if match {
			r = append(r, e)
		}
	}
	return r
}

// --- Ontology trace ---

func (a *app) seedOntologyChanges() {
	now := time.Now()
	a.ontTrace.Record(trace.OntologyChange{
		ID: "evo-001", VersionFrom: "1.0", VersionTo: "1.1",
		ChangeType: "add_property", EntityType: "VehicleRecall", Field: "affected_count",
		NewValue: map[string]any{"type": "integer", "description": "影响车辆数量"},
		Actor:    "agent:导师", Reason: "用户频繁查询召回影响数量，当前本体缺少该属性",
		AppliedAt: now.Add(-3 * time.Hour),
	})
	a.ontTrace.Record(trace.OntologyChange{
		ID: "evo-002", VersionFrom: "1.1", VersionTo: "1.2",
		ChangeType: "add_property", EntityType: "VehicleRecall", Field: "severity_level",
		NewValue: map[string]any{"type": "enum", "description": "严重程度", "enum": []string{"critical", "major", "minor"}},
		Actor:    "agent:导师", Reason: "需要按严重程度分级筛选召回",
		AppliedAt: now.Add(-1 * time.Hour),
	})
	a.ontTrace.Record(trace.OntologyChange{
		ID: "evo-003", VersionFrom: "1.2", VersionTo: "1.3",
		ChangeType: "add_property", EntityType: "VehicleTrim", Field: "energy_type",
		NewValue: map[string]any{"type": "enum", "description": "能源类型", "enum": []string{"燃油", "纯电", "插混"}},
		Actor:    "user:data-architect-001", Reason: "新能源车型分类需求",
		AppliedAt: now.Add(-30 * time.Minute),
	})
}

func (a *app) apiOntologyChanges(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(a.ontTrace.List())
}

func (a *app) apiStats(w http.ResponseWriter, r *http.Request) {
	traces := a.tracer.List()
	changes := a.ontTrace.List()

	entityCount := len(a.store.entities)
	var avgDur time.Duration
	if len(traces) > 0 {
		var total time.Duration
		for _, t := range traces {
			total += t.Duration
		}
		avgDur = total / time.Duration(len(traces))
	}

	currentVersion := "1.0"
	if len(changes) > 0 {
		currentVersion = changes[len(changes)-1].VersionTo
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"queryCount":      len(traces),
		"ontologyVersion": currentVersion,
		"evolutionCount":  len(changes),
		"entityCount":     entityCount,
		"avgQueryDur":     avgDur.String(),
	})
}

func (a *app) apiSchema(w http.ResponseWriter, r *http.Request) {
	type propOut struct {
		Name     string `json:"name"`
		Type     string `json:"type"`
		Desc     string `json:"description"`
		Required bool   `json:"required"`
	}
	type entityTypeOut struct {
		Name  string    `json:"name"`
		Desc  string    `json:"description"`
		Props []propOut `json:"properties"`
	}
	var types []entityTypeOut
	for name, td := range a.model.EntityTypes {
		et := entityTypeOut{Name: name, Desc: td.Description}
		for pname, pd := range td.Properties {
			et.Props = append(et.Props, propOut{Name: pname, Type: pd.Type, Desc: pd.Description, Required: pd.Required})
		}
		types = append(types, et)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"version":     a.model.Version,
		"domain":      a.model.Domain,
		"entityTypes": types,
		"relations":   a.model.Relations,
	})
}

func (a *app) apiEntities(w http.ResponseWriter, r *http.Request) {
	typeName := r.URL.Query().Get("type")
	entities, _ := a.store.Query(context.Background(), registry.EntityFilter{EntityType: typeName})
	type entityOut struct {
		ID      string         `json:"id"`
		Type    string         `json:"type"`
		Props   map[string]any `json:"props"`
		Quality string         `json:"quality"`
	}
	var out []entityOut
	for _, e := range entities {
		out = append(out, entityOut{ID: e.ID, Type: e.EntityType, Props: e.Props, Quality: string(e.QualityState)})
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}

func serveFile(name string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		d, err := static.ReadFile(name)
		if err != nil {
			http.Error(w, "not found", 404)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(d)
	}
}
