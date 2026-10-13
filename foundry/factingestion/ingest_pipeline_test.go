package factingestion

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"dintal.io/harvest/foundry/pipeline"
	foundrysnapshot "dintal.io/harvest/foundry/snapshot"
	"dintal.io/ontology/loader"
	"dintal.io/ontology/schema"
)

func TestIngestPipelineDefinition_EditSaveValidate(t *testing.T) {
	ctx := context.Background()
	tasks := NewMemIngestTaskStore()
	task := &IngestTask{ID: "ingest-101", TenantID: "tenant-test", Name: "组织数据", SourcePath: "/tmp/org.bin", TargetTypes: []string{"Organization"}}
	if err := tasks.Create(ctx, task); err != nil {
		t.Fatal(err)
	}
	sampleStore := pipeline.NewMemPipelineSampleRunStore()
	svc := NewIngestService(foundrysnapshot.Static{Model: &schema.OntologyModel{Version: "0.2.0", EntityTypes: map[string]schema.EntityTypeDef{"Organization": {}}}}, tasks, nil, "").
		WithPipelineSampleRunStore(sampleStore)

	definition, err := svc.GetPipelineDefinition(ctx, task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(definition.Spec.Nodes) != 5 || definition.Metadata.Revision != 1 {
		t.Fatalf("unexpected initial definition: %#v", definition)
	}
	for i := range definition.Spec.Nodes {
		if definition.Spec.Nodes[i].ID == "source" && definition.Spec.Nodes[i].Config["format"] != "auto" {
			t.Fatalf("unsupported source extension must fall back to auto, got %v", definition.Spec.Nodes[i].Config["format"])
		}
		if definition.Spec.Nodes[i].ID == "mapping" {
			definition.Spec.Nodes[i].Config["field_map"] = "org_code -> code"
		}
	}
	result, err := svc.SavePipelineDefinition(ctx, task.ID, *definition, 1)
	if err != nil {
		t.Fatal(err)
	}
	if result.Definition.Metadata.Revision != 2 || !result.Validation.Valid {
		t.Fatalf("saved definition must be revision 2 and valid: %#v", result)
	}
	blockedPublish, err := svc.PublishPipelineDefinition(ctx, task.ID, 2, "fde@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if blockedPublish.Version != nil || blockedPublish.Validation.Valid {
		t.Fatalf("publish without successful sample must be blocked: %#v", blockedPublish)
	}
	if err := sampleStore.CreateSampleRun(ctx, pipeline.PipelineSampleRun{
		ID: "sample-publish-2", TaskID: task.ID, Revision: 2,
		Result: pipeline.SampleRunResult{Status: "success", Revision: 2, StartedAt: "2026-07-19T05:00:00Z"},
	}); err != nil {
		t.Fatal(err)
	}
	published, err := svc.PublishPipelineDefinition(ctx, task.ID, 2, "fde@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if published.Version == nil || published.Definition.Metadata.Status != "published" || published.Version.Digest == "" {
		t.Fatalf("valid revision must produce immutable version: %#v", published)
	}
	if len(published.Version.Plan.Stages) != 4 {
		t.Fatalf("published version must lock execution plan: %#v", published.Version.Plan)
	}
	versions, err := svc.ListPipelineVersions(ctx, task.ID)
	if err != nil || len(versions) != 1 || versions[0].Revision != 2 {
		t.Fatalf("published version not listed: versions=%#v err=%v", versions, err)
	}
	// 发布后的任何编辑都派生新 draft revision，不改写 version 2。
	published.Definition.Spec.Nodes[0].Position.X += 20
	nextDraft, err := svc.SavePipelineDefinition(ctx, task.ID, published.Definition, 2)
	if err != nil || nextDraft.Definition.Metadata.Revision != 3 || nextDraft.Definition.Metadata.Status != "draft" {
		t.Fatalf("editing published revision must create revision 3 draft: result=%#v err=%v", nextDraft, err)
	}

	if _, err := svc.SavePipelineDefinition(ctx, task.ID, nextDraft.Definition, 1); err == nil {
		t.Fatal("stale base revision must be rejected")
	}
}

func TestIngestPipelineSampleRun_ReadsRealCSVAndDoesNotWrite(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	sourcePath := filepath.Join(dir, "organizations.csv")
	if err := os.WriteFile(sourcePath, []byte("org_code,name\nA01,甲单位\nA02,乙单位\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	tasks := NewMemIngestTaskStore()
	task := &IngestTask{ID: "ingest-sample-1", TenantID: "tenant-test", Name: "组织样本", SourcePath: sourcePath, TargetTypes: []string{"Organization"}}
	if err := tasks.Create(ctx, task); err != nil {
		t.Fatal(err)
	}
	svc := NewIngestService(foundrysnapshot.Static{Model: &schema.OntologyModel{Version: "0.2.0", EntityTypes: map[string]schema.EntityTypeDef{"Organization": {}}}}, tasks, nil, "")
	definition, err := svc.GetPipelineDefinition(ctx, task.ID)
	if err != nil {
		t.Fatal(err)
	}
	for i := range definition.Spec.Nodes {
		if definition.Spec.Nodes[i].ID == "mapping" {
			definition.Spec.Nodes[i].Config["field_map"] = "org_code -> code\nname -> name"
		}
	}
	saved, err := svc.SavePipelineDefinition(ctx, task.ID, *definition, 1)
	if err != nil || !saved.Validation.Valid {
		t.Fatalf("save valid sample definition: result=%#v err=%v", saved, err)
	}
	response, err := svc.RunPipelineSample(ctx, task.ID, 2, 2)
	if err != nil || response.Run == nil || response.Run.Result.Status != "success" {
		t.Fatalf("sample run failed: response=%#v err=%v", response, err)
	}
	if len(response.Run.Result.Nodes) != 5 {
		t.Fatalf("sample run nodes=%d want 5", len(response.Run.Result.Nodes))
	}
	runs, err := svc.ListPipelineSampleRuns(ctx, task.ID)
	if err != nil || len(runs) != 1 || runs[0].Revision != 2 {
		t.Fatalf("sample run not persisted: runs=%#v err=%v", runs, err)
	}
}

func TestIngestPipelineDefinition_DocumentProfileIncludesOCRAndExtraction(t *testing.T) {
	ctx := context.Background()
	tasks := NewMemIngestTaskStore()
	task := &IngestTask{ID: "ingest-doc-1", TenantID: "tenant-test", Name: "月度分析报告", SourcePath: "/tmp/monthly-report.pdf", TargetTypes: []string{"Organization"}}
	if err := tasks.Create(ctx, task); err != nil {
		t.Fatal(err)
	}
	svc := NewIngestService(foundrysnapshot.Static{Model: &schema.OntologyModel{Version: "0.2.0", EntityTypes: map[string]schema.EntityTypeDef{"Organization": {}}}}, tasks, nil, "")
	definition, err := svc.GetPipelineDefinition(ctx, task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if definition.Spec.Profile != "document" || len(definition.Spec.Nodes) != 9 {
		t.Fatalf("unexpected document definition: %#v", definition)
	}
	required := map[string]bool{"source.document@1": false, "document.parse@1": false, "document.ocr@1": false, "document.layout@1": false, "document.chunk@1": false, "document.extract@1": false}
	for _, node := range definition.Spec.Nodes {
		if _, ok := required[node.OperatorRef]; ok {
			required[node.OperatorRef] = true
		}
	}
	for operatorRef, found := range required {
		if !found {
			t.Fatalf("document pipeline missing %s", operatorRef)
		}
	}
	validation := svc.ValidatePipelineDefinition(ctx, *definition)
	if !validation.Valid {
		t.Fatalf("default document definition must be structurally valid: %#v", validation.Issues)
	}
}

func TestIngestPipelineDefinition_DocumentProfileBuildsParallelTargetExtractors(t *testing.T) {
	ctx := context.Background()
	tasks := NewMemIngestTaskStore()
	task := &IngestTask{
		ID: "ingest-doc-multi", TenantID: "tenant-test", Name: "经济运行报告", SourcePath: "/tmp/economic-report.pdf",
		TargetTypes:    []string{"indicator-fact", "industry-performance", "analysis-claim", "evidence"},
		OntologyDomain: "economic_analysis", OntologyVersion: "0.3.0",
	}
	if err := tasks.Create(ctx, task); err != nil {
		t.Fatal(err)
	}
	model := &schema.OntologyModel{Domain: "economic_analysis", Version: "0.3.0", EntityTypes: map[string]schema.EntityTypeDef{
		"indicator-fact": {}, "industry-performance": {}, "analysis-claim": {}, "evidence": {},
	}}
	svc := NewIngestService(foundrysnapshot.Static{Model: model}, tasks, nil, "")
	definition, err := svc.GetPipelineDefinition(ctx, task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(definition.Spec.Targets) != 4 || len(definition.Spec.Nodes) != 12 || len(definition.Spec.Edges) != 14 {
		t.Fatalf("unexpected report target graph: targets=%d nodes=%d edges=%d", len(definition.Spec.Targets), len(definition.Spec.Nodes), len(definition.Spec.Edges))
	}
	extractTargets := map[string]string{}
	for _, node := range definition.Spec.Nodes {
		if node.OperatorRef == "document.extract@1" {
			extractTargets[fmt.Sprint(node.Config["target_schema_ref"])] = fmt.Sprint(node.Config["extract_profile"])
		}
	}
	if len(extractTargets) != 4 || extractTargets["entity://indicator-fact"] != "table-first" || extractTargets["entity://industry-performance"] != "table-first" || extractTargets["entity://analysis-claim"] != "evidence-first" {
		t.Fatalf("report extraction profiles mismatch: %#v", extractTargets)
	}
	validation := svc.ValidatePipelineDefinition(ctx, *definition)
	if !validation.Valid {
		t.Fatalf("parallel report definition must be valid: %#v", validation.Issues)
	}
}

func TestIngestPipelineDefinition_UsesMatchingSolutionRuntimeTemplate(t *testing.T) {
	ctx := context.Background()
	root := filepath.Clean(filepath.Join("..", "..", "cognitive-solutions", "solutions", "futian-economic-analysis"))
	loaded, err := loader.LoadSolution(root)
	if err != nil {
		t.Fatal(err)
	}
	templates, err := pipeline.LoadSolutionDefinitionTemplates(root)
	if err != nil {
		t.Fatal(err)
	}
	tasks := NewMemIngestTaskStore()
	task := &IngestTask{
		ID: "ingest-solution-template", TenantID: "tenant-test", Name: "经济运行报告", SourcePath: "/tmp/economic-report.pdf",
		TargetTypes:    []string{"analysis-claim", "evidence", "indicator-fact", "industry-performance"},
		OntologyDomain: loaded.Model.Domain, OntologyVersion: loaded.Model.Version,
	}
	if err := tasks.Create(ctx, task); err != nil {
		t.Fatal(err)
	}
	svc := NewIngestService(foundrysnapshot.Static{Model: loaded.Model}, tasks, nil, "").WithPipelineDefinitionTemplates(templates)
	definition, err := svc.GetPipelineDefinition(ctx, task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(definition.Metadata.Name, "统计内参到经济分析事实") || definition.Spec.Target.Ref != "indicator-fact" || len(definition.Spec.Targets) != 4 || len(definition.Spec.SupportingTargets) != 12 || len(definition.Spec.Nodes) != 24 || len(definition.Spec.Edges) != 38 {
		t.Fatalf("solution template was not instantiated: %#v", definition.Metadata)
	}
	configByNode := map[string]map[string]any{}
	for _, node := range definition.Spec.Nodes {
		configByNode[node.ID] = node.Config
	}
	if configByNode["document-source"]["resource_ref"] != "resource://ingest-file/"+task.ID || configByNode["document-layout"]["strategy"] != "table-first" || configByNode["quality"]["policy_ref"] != "policy://analysis-evidence-required@1.0.0" {
		t.Fatalf("solution template parameters were not preserved: %#v", configByNode)
	}
}

func TestPipelineReviewCandidateUsesCandidateTargetWithinMultiTargetVersion(t *testing.T) {
	version := &pipeline.PipelineVersion{Definition: pipeline.Definition{Spec: pipeline.DefinitionSpec{
		Target:  pipeline.OntologyTarget{Kind: "entity", Ref: "indicator-fact"},
		Targets: []pipeline.OntologyTarget{{Kind: "entity", Ref: "indicator-fact"}, {Kind: "entity", Ref: "analysis-claim"}},
	}}}
	row := pipeline.Row{
		"_candidate_kind": "entity", "_target_ref": "analysis-claim", "_source_path": "/evidence/report.pdf", "_chunk_id": "chunk-7",
		"claim_id": "claim-1", "statement": "需求回落。",
	}
	candidate := projectPipelineReviewCandidate(row, version, "")
	if candidate.TargetKind != "entity" || candidate.TargetRef != "analysis-claim" || !strings.HasPrefix(candidate.ID, "candidate-") {
		t.Fatalf("review candidate lost row target: %#v", candidate)
	}
}

func TestIngestPipelineDefinition_InjectedRegistryIsUsedAndLockedOnPublish(t *testing.T) {
	ctx := context.Background()
	tasks := NewMemIngestTaskStore()
	task := &IngestTask{ID: "ingest-extension-1", TenantID: "tenant-test", Name: "扩展算子管线", SourcePath: "/tmp/org.csv", TargetTypes: []string{"Organization"}}
	if err := tasks.Create(ctx, task); err != nil {
		t.Fatal(err)
	}
	extension := pipeline.OperatorDescriptor{
		Ref: "extension.normalize@1", Name: "外部标准化", Kind: "transform", Category: "AI 与扩展",
		Implementation: "api://normalization/records@1", SchemaRef: "schema://extension/normalize@1", Profiles: []string{"structured"},
		Inputs: []pipeline.PortDef{{Name: "records", Type: "record_batch", Required: true}}, Outputs: []pipeline.PortDef{{Name: "records", Type: "record_batch", Required: true}},
	}
	registry, err := pipeline.ComposeOperatorRegistries(pipeline.BuiltinOperatorRegistry(), pipeline.NewStaticOperatorRegistry([]pipeline.OperatorDescriptor{extension}))
	if err != nil {
		t.Fatal(err)
	}
	sampleStore := pipeline.NewMemPipelineSampleRunStore()
	svc := NewIngestService(foundrysnapshot.Static{Model: &schema.OntologyModel{Version: "0.2.0", EntityTypes: map[string]schema.EntityTypeDef{"Organization": {}}}}, tasks, nil, "").
		WithPipelineOperatorRegistry(registry).
		WithPipelineSampleRunStore(sampleStore)
	if _, ok := findPipelineOperator(svc.ListPipelineOperators(), extension.Ref); !ok {
		t.Fatalf("injected operator not exposed by service")
	}
	definition, err := svc.GetPipelineDefinition(ctx, task.ID)
	if err != nil {
		t.Fatal(err)
	}
	definition.Spec.Nodes = append(definition.Spec.Nodes, pipeline.DefinitionNode{ID: "normalize", OperatorRef: extension.Ref, Position: pipeline.NodePosition{X: 250, Y: 220}})
	for i := range definition.Spec.Nodes {
		if definition.Spec.Nodes[i].ID == "mapping" {
			definition.Spec.Nodes[i].Config["field_map"] = "org_code -> code"
		}
	}
	definition.Spec.Edges = append([]pipeline.DefinitionEdge{{ID: "source-normalize", From: pipeline.EdgeEndpoint{Node: "source", Port: "records"}, To: pipeline.EdgeEndpoint{Node: "normalize", Port: "records"}}, {ID: "normalize-mapping", From: pipeline.EdgeEndpoint{Node: "normalize", Port: "records"}, To: pipeline.EdgeEndpoint{Node: "mapping", Port: "records"}}}, definition.Spec.Edges[1:]...)
	saved, err := svc.SavePipelineDefinition(ctx, task.ID, *definition, 1)
	if err != nil || !saved.Validation.Valid {
		t.Fatalf("save extension definition: result=%#v err=%v", saved, err)
	}
	if err := sampleStore.CreateSampleRun(ctx, pipeline.PipelineSampleRun{ID: "sample-extension", TaskID: task.ID, Revision: 2, Result: pipeline.SampleRunResult{Status: "success", Revision: 2}}); err != nil {
		t.Fatal(err)
	}
	published, err := svc.PublishPipelineDefinition(ctx, task.ID, 2, "fde")
	if err != nil || published.Version == nil {
		t.Fatalf("publish extension definition: result=%#v err=%v", published, err)
	}
	foundLocked := false
	for _, stage := range published.Version.Plan.Stages {
		for _, node := range stage.Nodes {
			if node.Node.OperatorRef == extension.Ref && node.Descriptor.Implementation == extension.Implementation {
				foundLocked = true
			}
		}
	}
	if !foundLocked {
		t.Fatalf("published plan did not lock extension descriptor: %#v", published.Version.Plan)
	}
}

func TestIngestPipelineDefinition_DeleteNodePersistsAsDraft(t *testing.T) {
	ctx := context.Background()
	tasks := NewMemIngestTaskStore()
	task := &IngestTask{ID: "ingest-102", TenantID: "tenant-test", Name: "职责数据", SourcePath: "/tmp/duty.csv", TargetRelations: []string{"responsible_for"}}
	if err := tasks.Create(ctx, task); err != nil {
		t.Fatal(err)
	}
	svc := NewIngestService(foundrysnapshot.Static{Model: &schema.OntologyModel{Version: "0.2.0", Relations: []schema.RelationDef{{Type: "responsible_for"}}}}, tasks, nil, "")
	definition, err := svc.GetPipelineDefinition(ctx, task.ID)
	if err != nil {
		t.Fatal(err)
	}
	definition.Spec.Nodes = removeDefinitionNode(definition.Spec.Nodes, "quality")
	definition.Spec.Edges = removeDefinitionEdges(definition.Spec.Edges, "quality")
	result, err := svc.SavePipelineDefinition(ctx, task.ID, *definition, 1)
	if err != nil {
		t.Fatal(err)
	}
	if result.Validation.Valid {
		t.Fatal("draft without quality gate should save but must not validate")
	}
	found := false
	for _, issue := range result.Validation.Issues {
		if issue.Code == "definition.required_operator" {
			found = true
		}
	}
	if !found {
		t.Fatalf("missing quality gate issue: %#v", result.Validation.Issues)
	}
	published, err := svc.PublishPipelineDefinition(ctx, task.ID, 2, "fde")
	if err != nil {
		t.Fatal(err)
	}
	if published.Version != nil || published.Validation.Valid {
		t.Fatalf("invalid draft must not publish: %#v", published)
	}
	sample, err := svc.RunPipelineSample(ctx, task.ID, 2, 10)
	if err != nil {
		t.Fatal(err)
	}
	if sample.Run != nil || sample.Validation.Valid {
		t.Fatalf("invalid draft must not sample-run: %#v", sample)
	}
}

func TestIngestPipelineProductionRun_UsesPublishedVersionWriteGrantAndResume(t *testing.T) {
	ctx := context.Background()
	tasks := NewMemIngestTaskStore()
	task := &IngestTask{ID: "ingest-production-1", TenantID: "org-1", Name: "生产执行", SourcePath: "/tmp/organization.csv", TargetTypes: []string{"Organization"}}
	if err := tasks.Create(ctx, task); err != nil {
		t.Fatal(err)
	}
	calls := map[string]int{}
	registry := pipeline.BuiltinOperatorRegistry()
	sampleStore := pipeline.NewMemPipelineSampleRunStore()
	svc := NewIngestService(foundrysnapshot.Static{Model: &schema.OntologyModel{Version: "0.2.0", EntityTypes: map[string]schema.EntityTypeDef{"Organization": {}}}}, tasks, nil, "").
		WithPipelineRuntimeAdapters(productionRuntimeAdapters(registry, calls)).
		WithPipelineSampleRunStore(sampleStore)
	definition, err := svc.GetPipelineDefinition(ctx, task.ID)
	if err != nil {
		t.Fatal(err)
	}
	for index := range definition.Spec.Nodes {
		if definition.Spec.Nodes[index].ID == "mapping" {
			definition.Spec.Nodes[index].Config["field_map"] = "org_code -> code"
		}
	}
	saved, err := svc.SavePipelineDefinition(ctx, task.ID, *definition, 1)
	if err != nil || !saved.Validation.Valid {
		t.Fatalf("save: result=%#v err=%v", saved, err)
	}
	if err := sampleStore.CreateSampleRun(ctx, pipeline.PipelineSampleRun{ID: "sample-production", TaskID: task.ID, Revision: 2, Result: pipeline.SampleRunResult{Status: "success", Revision: 2}}); err != nil {
		t.Fatal(err)
	}
	published, err := svc.PublishPipelineDefinition(ctx, task.ID, 2, "fde")
	if err != nil || published.Version == nil {
		t.Fatalf("publish: result=%#v err=%v", published, err)
	}

	started, err := svc.StartPipelineProductionRun(ctx, task.ID, pipeline.StartPipelineProductionRunRequest{Revision: 2}, "fde", "org-1")
	if err != nil {
		t.Fatal(err)
	}
	blocked := waitForProductionRun(t, svc, started.ID, pipeline.ProductionRunAwaitingWriteGrant)
	if len(blocked.Result.Checkpoint.CompletedNodes) != 4 || calls["source"] != 1 || calls["quarantine"] != 1 || !strings.Contains(blocked.Result.Issues[0], "write grant") {
		t.Fatalf("unexpected blocked run: run=%#v calls=%#v", blocked, calls)
	}
	if _, err := svc.ResumePipelineProductionRun(ctx, task.ID, started.ID, pipeline.ResumePipelineProductionRunRequest{ApproveWrite: true}, "fde", "org-1"); err != nil {
		t.Fatal(err)
	}
	completed := waitForProductionRun(t, svc, started.ID, pipeline.ProductionRunSucceeded)
	if completed.Attempts != 2 || len(completed.Result.Checkpoint.CompletedNodes) != 5 || calls["source"] != 1 || calls["upsert"] != 1 {
		t.Fatalf("unexpected resumed run: run=%#v calls=%#v", completed, calls)
	}
	if completed.WriteGrant == nil || completed.WriteGrant.VersionDigest != published.Version.Digest || completed.WriteGrant.ApprovedBy != "fde" {
		t.Fatalf("write grant is not bound to published version: %#v", completed.WriteGrant)
	}
}

func TestRecoverPipelineProductionRuns_ResumesFromPersistedCheckpoint(t *testing.T) {
	ctx := context.Background()
	tasks := NewMemIngestTaskStore()
	task := &IngestTask{ID: "ingest-recovery-1", TenantID: "org-recovery", Name: "重启恢复", SourcePath: "/tmp/recovery.csv", TargetTypes: []string{"Organization"}}
	if err := tasks.Create(ctx, task); err != nil {
		t.Fatal(err)
	}
	calls := map[string]int{}
	registry := pipeline.BuiltinOperatorRegistry()
	sampleStore := pipeline.NewMemPipelineSampleRunStore()
	runStore := pipeline.NewMemPipelineProductionRunStore()
	svc := NewIngestService(foundrysnapshot.Static{Model: &schema.OntologyModel{Version: "0.2.0", EntityTypes: map[string]schema.EntityTypeDef{"Organization": {}}}}, tasks, nil, "").
		WithPipelineRuntimeAdapters(productionRuntimeAdapters(registry, calls)).
		WithPipelineSampleRunStore(sampleStore).
		WithPipelineProductionRunStore(runStore)
	definition, err := svc.GetPipelineDefinition(ctx, task.ID)
	if err != nil {
		t.Fatal(err)
	}
	for index := range definition.Spec.Nodes {
		if definition.Spec.Nodes[index].ID == "mapping" {
			definition.Spec.Nodes[index].Config["field_map"] = "org_code -> code"
		}
	}
	saved, err := svc.SavePipelineDefinition(ctx, task.ID, *definition, 1)
	if err != nil || !saved.Validation.Valid {
		t.Fatalf("save recovery definition: result=%#v err=%v", saved, err)
	}
	if err := sampleStore.CreateSampleRun(ctx, pipeline.PipelineSampleRun{ID: "sample-recovery", TaskID: task.ID, Revision: 2, Result: pipeline.SampleRunResult{Status: "success", Revision: 2}}); err != nil {
		t.Fatal(err)
	}
	published, err := svc.PublishPipelineDefinition(ctx, task.ID, 2, "fde-recovery")
	if err != nil || published.Version == nil {
		t.Fatalf("publish recovery definition: result=%#v err=%v", published, err)
	}
	now := time.Now().UTC()
	grant, err := newPipelineWriteGrant("fde-recovery", published.Version.Digest, now)
	if err != nil {
		t.Fatal(err)
	}
	const interruptedRunID = "run-recovery-1"
	interrupted := pipeline.PipelineProductionRun{
		ID: interruptedRunID, TaskID: task.ID, TenantID: task.TenantID, VersionID: published.Version.ID,
		Revision: 2, VersionDigest: published.Version.Digest, TriggeredBy: "fde-recovery", Attempts: 1,
		Status: pipeline.ProductionRunRunning, WriteGrant: grant,
		Result: pipeline.ProductionRunResult{
			Status: pipeline.ProductionRunRunning, StartedAt: now.Add(-time.Minute).Format(time.RFC3339Nano),
			Nodes: []pipeline.RuntimeNodeResult{}, Issues: []string{},
			Checkpoint: pipeline.RuntimeCheckpoint{
				RunID: interruptedRunID, VersionDigest: published.Version.Digest, CompletedNodes: []string{"source"},
				Outputs:   map[string][]pipeline.ArtifactRef{"source:records": {{URI: "artifact://recovery/source/records", Type: "record_batch", Digest: "sha256:source-records"}}},
				UpdatedAt: now.Add(-time.Minute).Format(time.RFC3339Nano),
			},
		},
		CreatedAt: now.Add(-time.Minute).Format(time.RFC3339Nano), UpdatedAt: now.Add(-time.Minute).Format(time.RFC3339Nano),
	}
	if err := runStore.CreateProductionRun(ctx, interrupted); err != nil {
		t.Fatal(err)
	}
	recovered, err := svc.RecoverPipelineProductionRuns(ctx)
	if err != nil || recovered != 1 {
		t.Fatalf("recover interrupted run: recovered=%d err=%v", recovered, err)
	}
	completed := waitForProductionRun(t, svc, interrupted.ID, pipeline.ProductionRunSucceeded)
	if completed.Attempts != 2 || calls["source"] != 0 || calls["upsert"] != 1 {
		t.Fatalf("recovery did not resume from checkpoint: run=%#v calls=%#v", completed, calls)
	}
}

func removeDefinitionNode(nodes []pipeline.DefinitionNode, id string) []pipeline.DefinitionNode {
	out := make([]pipeline.DefinitionNode, 0, len(nodes))
	for _, node := range nodes {
		if node.ID != id {
			out = append(out, node)
		}
	}
	return out
}

func findPipelineOperator(operators []pipeline.OperatorDescriptor, ref string) (pipeline.OperatorDescriptor, bool) {
	for _, operator := range operators {
		if operator.Ref == ref {
			return operator, true
		}
	}
	return pipeline.OperatorDescriptor{}, false
}

func productionRuntimeAdapters(registry pipeline.OperatorRegistry, calls map[string]int) pipeline.RuntimeAdapterRegistry {
	adapters := map[string]pipeline.RuntimeAdapter{}
	for _, descriptor := range registry.List() {
		descriptor := descriptor
		adapters[descriptor.Implementation] = pipeline.RuntimeAdapterFunc(func(_ context.Context, request pipeline.RuntimeNodeRequest) (map[string][]pipeline.ArtifactRef, error) {
			calls[request.Node.ID]++
			outputs := map[string][]pipeline.ArtifactRef{}
			for _, port := range descriptor.Outputs {
				outputs[port.Name] = []pipeline.ArtifactRef{{
					URI:  fmt.Sprintf("artifact://%s/%s/%s", request.RunID, request.Node.ID, port.Name),
					Type: port.Type, Digest: "sha256:" + request.Node.ID + "-" + port.Name, Count: 1,
				}}
			}
			return outputs, nil
		})
	}
	return pipeline.NewStaticRuntimeAdapterRegistry(adapters)
}

func waitForProductionRun(t *testing.T, svc *IngestService, runID, status string) *pipeline.PipelineProductionRun {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		run, err := svc.GetPipelineProductionRun(context.Background(), runID)
		if err != nil {
			t.Fatal(err)
		}
		if run.Status == status {
			return run
		}
		time.Sleep(5 * time.Millisecond)
	}
	run, _ := svc.GetPipelineProductionRun(context.Background(), runID)
	t.Fatalf("run %s did not reach %s: %#v", runID, status, run)
	return nil
}

func removeDefinitionEdges(edges []pipeline.DefinitionEdge, nodeID string) []pipeline.DefinitionEdge {
	out := make([]pipeline.DefinitionEdge, 0, len(edges))
	for _, edge := range edges {
		if edge.From.Node != nodeID && edge.To.Node != nodeID {
			out = append(out, edge)
		}
	}
	return out
}
