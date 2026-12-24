package factingestion

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	foundrygateway "dintal.io/harvest/foundry/gateway"
	"dintal.io/harvest/foundry/pipeline"
	foundrysnapshot "dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestStructuredPipelineRuntime_RealCSVArtifactsQualityGrantAndOntologyWrite(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	sourcePath := filepath.Join(dir, "organizations.csv")
	content := "org_code,name,employees\nA01,甲单位,12\n,缺少编码单位,4\nA02,乙单位,8\n"
	if err := os.WriteFile(sourcePath, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	model := &schema.OntologyModel{
		Version: "0.2.0",
		EntityTypes: map[string]schema.EntityTypeDef{
			"Organization": {
				IdentityFields: []string{"code"},
				Properties: map[string]schema.PropertyDef{
					"code":      {Type: "string", Required: true},
					"name":      {Type: "string", Required: true},
					"employees": {Type: "integer"},
				},
			},
		},
	}
	snapshot := foundrysnapshot.NewLive(model)
	tasks := NewMemIngestTaskStore()
	task := &IngestTask{ID: "ingest-real-runtime", TenantID: "tenant-a", Name: "组织正式入图", SourcePath: sourcePath, TargetTypes: []string{"Organization"}}
	if err := tasks.Create(ctx, task); err != nil {
		t.Fatal(err)
	}
	artifactStore, err := pipeline.NewFilePipelineRowArtifactStore(filepath.Join(dir, "artifacts"))
	if err != nil {
		t.Fatal(err)
	}
	gatewayStore := newPipelineRuntimeGatewayStore()
	gateway := foundrygateway.NewObjectGateway(snapshot, gatewayStore)
	provenanceStore := &pipelineRuntimeProvenanceStore{}
	gateway.SetProvenanceRecorder(provenanceStore)
	runtimeAdapters, err := pipeline.NewStructuredPipelineRuntimeAdapters(artifactStore, PipelineSourceTaskStore(tasks), snapshot, gateway, 100)
	if err != nil {
		t.Fatal(err)
	}
	svc := NewIngestService(snapshot, tasks, "").WithPipelineRuntimeAdapters(runtimeAdapters)
	definition, err := svc.GetPipelineDefinition(ctx, task.ID)
	if err != nil {
		t.Fatal(err)
	}
	for index := range definition.Spec.Nodes {
		if definition.Spec.Nodes[index].ID == "mapping" {
			definition.Spec.Nodes[index].Config["field_map"] = "org_code -> code\nname -> name\nemployees -> employees"
		}
	}
	saved, err := svc.SavePipelineDefinition(ctx, task.ID, *definition, 1)
	if err != nil || !saved.Validation.Valid {
		t.Fatalf("save executable definition: result=%#v err=%v", saved, err)
	}
	sample, err := svc.RunPipelineSample(ctx, task.ID, 2, 10)
	if err != nil || sample.Run == nil || sample.Run.Result.Status != "success" {
		t.Fatalf("run real sample: response=%#v err=%v", sample, err)
	}
	published, err := svc.PublishPipelineDefinition(ctx, task.ID, 2, "fde")
	if err != nil || published.Version == nil {
		t.Fatalf("publish executable definition: result=%#v err=%v", published, err)
	}

	started, err := svc.StartPipelineProductionRun(ctx, task.ID, pipeline.StartPipelineProductionRunRequest{Revision: 2}, "fde", "tenant-a")
	if err != nil {
		t.Fatal(err)
	}
	blocked := waitForProductionRun(t, svc, started.ID, pipeline.ProductionRunAwaitingWriteGrant)
	if len(blocked.Result.Checkpoint.CompletedNodes) != 4 {
		t.Fatalf("source, mapping, quality and quarantine must checkpoint before write grant: %#v", blocked.Result.Checkpoint.CompletedNodes)
	}
	acceptedRef := blocked.Result.Checkpoint.Outputs["quality:accepted"]
	issueRef := blocked.Result.Checkpoint.Outputs["quality:issues"]
	if len(acceptedRef) != 1 || acceptedRef[0].Count != 2 || len(issueRef) != 1 || issueRef[0].Count != 1 {
		t.Fatalf("quality split is not persisted: accepted=%#v issues=%#v", acceptedRef, issueRef)
	}
	issueRows, err := artifactStore.GetRows(ctx, issueRef[0])
	if err != nil || !strings.Contains(issueRows[0]["_quality_issue"].(string), "identity field code") {
		t.Fatalf("quarantine evidence is unavailable: rows=%#v err=%v", issueRows, err)
	}
	if gatewayStore.entityCount() != 0 {
		t.Fatal("graph must remain unchanged before write grant")
	}

	if _, err := svc.ResumePipelineProductionRun(ctx, task.ID, started.ID, pipeline.ResumePipelineProductionRunRequest{ApproveWrite: true}, "fde", "tenant-a"); err != nil {
		t.Fatal(err)
	}
	completed := waitForProductionRun(t, svc, started.ID, pipeline.ProductionRunSucceeded)
	if len(completed.Result.Checkpoint.CompletedNodes) != 5 || gatewayStore.entityCount() != 2 {
		t.Fatalf("write grant did not resume exactly at graph sink: run=%#v entities=%d", completed, gatewayStore.entityCount())
	}
	entity := gatewayStore.entityByIdentity("Organization", map[string]any{"code": "A01"})
	if entity == nil || entity.TenantID != "tenant-a" || entity.Props["employees"] != int64(12) || !strings.HasPrefix(entity.SourceID, "pipeline:candidate-") {
		t.Fatalf("ontology write lost tenant, typed property or provenance: %#v", entity)
	}
	if items := provenanceStore.all(); len(items) != 2 || items[0].Derivation.Pipeline != completed.ID || !strings.Contains(items[0].Origin.EvidenceLocator, "organizations.csv#row=") {
		t.Fatalf("pipeline entity provenance mismatch: %#v", items)
	}

	second, err := svc.StartPipelineProductionRun(ctx, task.ID, pipeline.StartPipelineProductionRunRequest{Revision: 2, ApproveWrite: true}, "fde", "tenant-a")
	if err != nil {
		t.Fatal(err)
	}
	waitForProductionRun(t, svc, second.ID, pipeline.ProductionRunSucceeded)
	if gatewayStore.entityCount() != 2 {
		t.Fatalf("idempotent rerun created duplicate objects: %d", gatewayStore.entityCount())
	}
}

func TestStructuredPipelineRuntime_MultiTargetCandidatesWriteByOwnSchema(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	sourcePath := filepath.Join(dir, "organization-departments.csv")
	content := "org_code,org_name,dept_code,dept_name\nO01,甲单位,D01,综合部\nO02,乙单位,D02,业务部\n"
	if err := os.WriteFile(sourcePath, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	model := &schema.OntologyModel{Domain: "enterprise", Version: "0.3.0", EntityTypes: map[string]schema.EntityTypeDef{
		"Organization": {IdentityFields: []string{"code"}, Properties: map[string]schema.PropertyDef{"code": {Type: "string", Required: true}, "name": {Type: "string", Required: true}}},
		"Department":   {IdentityFields: []string{"code"}, Properties: map[string]schema.PropertyDef{"code": {Type: "string", Required: true}, "name": {Type: "string", Required: true}}},
	}}
	snapshot := foundrysnapshot.NewLive(model)
	tasks := NewMemIngestTaskStore()
	task := &IngestTask{ID: "ingest-multi-runtime", TenantID: "tenant-a", Name: "组织部门入图", SourcePath: sourcePath, TargetTypes: []string{"Organization", "Department"}, OntologyDomain: model.Domain, OntologyVersion: model.Version}
	if err := tasks.Create(ctx, task); err != nil {
		t.Fatal(err)
	}
	artifactStore, err := pipeline.NewFilePipelineRowArtifactStore(filepath.Join(dir, "artifacts"))
	if err != nil {
		t.Fatal(err)
	}
	gatewayStore := newPipelineRuntimeGatewayStore()
	runtimeAdapters, err := pipeline.NewStructuredPipelineRuntimeAdapters(artifactStore, PipelineSourceTaskStore(tasks), snapshot, foundrygateway.NewObjectGateway(snapshot, gatewayStore), 100)
	if err != nil {
		t.Fatal(err)
	}
	svc := NewIngestService(snapshot, tasks, "").WithPipelineRuntimeAdapters(runtimeAdapters)
	definition, err := svc.GetPipelineDefinition(ctx, task.ID)
	if err != nil {
		t.Fatal(err)
	}
	for index := range definition.Spec.Nodes {
		switch definition.Spec.Nodes[index].Config["target_schema_ref"] {
		case "entity://Organization":
			definition.Spec.Nodes[index].Config["field_map"] = "org_code -> code\norg_name -> name"
		case "entity://Department":
			definition.Spec.Nodes[index].Config["field_map"] = "dept_code -> code\ndept_name -> name"
		}
	}
	saved, err := svc.SavePipelineDefinition(ctx, task.ID, *definition, 1)
	if err != nil || !saved.Validation.Valid {
		t.Fatalf("save multi-target definition: result=%#v err=%v", saved, err)
	}
	sample, err := svc.RunPipelineSample(ctx, task.ID, 2, 10)
	if err != nil || sample.Run == nil || sample.Run.Result.Status != "success" {
		t.Fatalf("multi-target sample failed: response=%#v err=%v", sample, err)
	}
	published, err := svc.PublishPipelineDefinition(ctx, task.ID, 2, "fde")
	if err != nil || published.Version == nil {
		t.Fatalf("publish multi-target definition: result=%#v err=%v", published, err)
	}
	started, err := svc.StartPipelineProductionRun(ctx, task.ID, pipeline.StartPipelineProductionRunRequest{Revision: 2, ApproveWrite: true}, "fde", task.TenantID)
	if err != nil {
		t.Fatal(err)
	}
	completed := waitForProductionRun(t, svc, started.ID, pipeline.ProductionRunSucceeded)
	if gatewayStore.entityCount() != 4 {
		t.Fatalf("multi-target write count=%d want 4; run=%#v", gatewayStore.entityCount(), completed)
	}
	receiptRefs := completed.Result.Checkpoint.Outputs["upsert:receipt"]
	if len(receiptRefs) != 1 || receiptRefs[0].Count != 4 {
		t.Fatalf("multi-target receipts missing: %#v", receiptRefs)
	}
	receipts, err := artifactStore.GetRows(ctx, receiptRefs[0])
	if err != nil {
		t.Fatal(err)
	}
	targets := map[string]int{}
	for _, receipt := range receipts {
		targets[fmt.Sprint(receipt["target_ref"])]++
	}
	if targets["Organization"] != 2 || targets["Department"] != 2 {
		t.Fatalf("receipts lost per-candidate targets: %#v", targets)
	}
}

func TestStructuredPipelineRuntime_BlocksOntologyVersionDriftAtWriteResume(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	sourcePath := filepath.Join(dir, "organizations.csv")
	if err := os.WriteFile(sourcePath, []byte("org_code,name\nA01,甲单位\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	entity := schema.EntityTypeDef{IdentityFields: []string{"code"}, Properties: map[string]schema.PropertyDef{"code": {Type: "string", Required: true}, "name": {Type: "string"}}}
	snapshot := foundrysnapshot.NewLive(&schema.OntologyModel{Version: "0.2.0", EntityTypes: map[string]schema.EntityTypeDef{"Organization": entity}})
	tasks := NewMemIngestTaskStore()
	task := &IngestTask{ID: "ingest-drift", TenantID: "tenant-a", Name: "版本漂移", SourcePath: sourcePath, TargetTypes: []string{"Organization"}}
	if err := tasks.Create(ctx, task); err != nil {
		t.Fatal(err)
	}
	artifactStore, _ := pipeline.NewFilePipelineRowArtifactStore(filepath.Join(dir, "artifacts"))
	gatewayStore := newPipelineRuntimeGatewayStore()
	adapters, _ := pipeline.NewStructuredPipelineRuntimeAdapters(artifactStore, PipelineSourceTaskStore(tasks), snapshot, foundrygateway.NewObjectGateway(snapshot, gatewayStore), 10)
	svc := NewIngestService(snapshot, tasks, "").WithPipelineRuntimeAdapters(adapters)
	definition, _ := svc.GetPipelineDefinition(ctx, task.ID)
	for index := range definition.Spec.Nodes {
		if definition.Spec.Nodes[index].ID == "mapping" {
			definition.Spec.Nodes[index].Config["field_map"] = "org_code -> code\nname -> name"
		}
	}
	if _, err := svc.SavePipelineDefinition(ctx, task.ID, *definition, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RunPipelineSample(ctx, task.ID, 2, 10); err != nil {
		t.Fatal(err)
	}
	published, err := svc.PublishPipelineDefinition(ctx, task.ID, 2, "fde")
	if err != nil || published.Version == nil {
		t.Fatalf("publish: %#v %v", published, err)
	}
	started, err := svc.StartPipelineProductionRun(ctx, task.ID, pipeline.StartPipelineProductionRunRequest{Revision: 2}, "fde", "tenant-a")
	if err != nil {
		t.Fatal(err)
	}
	waitForProductionRun(t, svc, started.ID, pipeline.ProductionRunAwaitingWriteGrant)
	snapshot.SetModel(&schema.OntologyModel{Version: "0.3.0", EntityTypes: map[string]schema.EntityTypeDef{"Organization": entity}})
	if _, err := svc.ResumePipelineProductionRun(ctx, task.ID, started.ID, pipeline.ResumePipelineProductionRunRequest{ApproveWrite: true}, "fde", "tenant-a"); err != nil {
		t.Fatal(err)
	}
	failed := waitForProductionRun(t, svc, started.ID, pipeline.ProductionRunFailed)
	if len(failed.Result.Issues) == 0 || !strings.Contains(failed.Result.Issues[0], "version drift") || gatewayStore.entityCount() != 0 {
		t.Fatalf("ontology drift must fail before writes: %#v", failed)
	}
}
