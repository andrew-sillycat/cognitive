package factingestion

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	foundrygateway "dintal.io/harvest/foundry/gateway"
	"dintal.io/harvest/foundry/pipeline"
	foundrysnapshot "dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestPipelineBackfill_CreateSortsMaterializesAndIsTenantScoped(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	source01 := filepath.Join(dir, "2025-01.txt")
	source02 := filepath.Join(dir, "2025-02.txt")
	for path, content := range map[string]string{source01: "一月", source02: "二月"} {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	snapshot := foundrysnapshot.NewLive(backfillTestModel())
	tasks := NewMemIngestTaskStore()
	svc := NewIngestService(snapshot, tasks, "")
	created, err := svc.CreatePipelineBackfill(ctx, pipeline.CreatePipelineBackfillRequest{
		Name: "2025 月度回填",
		Sources: []pipeline.PipelineBackfillSourceInput{
			{PeriodCode: "2025-M02-YTD", SourcePath: source02},
			{PeriodCode: "2025-M01-YTD", SourcePath: source01},
		},
		TargetTypes: []string{"Fact"}, OntologyDomain: "economic", OntologyVersion: "1.0.0",
	}, "fde", "tenant-a")
	if err != nil {
		t.Fatal(err)
	}
	if created.Status != pipeline.PipelineBackfillPipelineDesign || created.NextAction != "sample_and_publish" || len(created.Items) != 2 {
		t.Fatalf("unexpected created backfill: %#v", created)
	}
	if created.Items[0].PeriodCode != "2025-M01-YTD" || created.Items[0].Sequence != 1 || created.Items[1].PeriodCode != "2025-M02-YTD" {
		t.Fatalf("period order is not deterministic: %#v", created.Items)
	}
	for _, item := range created.Items {
		if item.TaskID == "" || item.State != pipeline.PipelineBackfillPipelineDesign || item.NextAction != "sample_and_publish" {
			t.Fatalf("backfill item was not materialized into a design task: %#v", item)
		}
		definition, err := svc.GetPipelineDefinition(ctx, item.TaskID)
		if err != nil || definition == nil || definition.Metadata.ID == "" {
			t.Fatalf("child pipeline definition missing: definition=%#v err=%v", definition, err)
		}
	}
	listed, err := tasks.List(ctx, "tenant-a")
	if err != nil || len(listed) != 2 {
		t.Fatalf("child tasks not persisted: count=%d err=%v", len(listed), err)
	}
	if _, err := svc.GetPipelineBackfill(ctx, created.ID, "tenant-b"); err == nil {
		t.Fatal("cross-tenant backfill lookup must not disclose existence")
	}

	_, err = svc.CreatePipelineBackfill(ctx, pipeline.CreatePipelineBackfillRequest{
		Name: "重复期间", TargetTypes: []string{"Fact"}, Sources: []pipeline.PipelineBackfillSourceInput{
			{PeriodCode: "2025-M01-YTD", SourcePath: source01},
			{PeriodCode: "2025-M01-YTD", SourcePath: source02},
		},
	}, "fde", "tenant-a")
	var requestErr *IngestRequestError
	if !errors.As(err, &requestErr) {
		t.Fatalf("duplicate period must be a caller-correctable error, got %v", err)
	}
	emptySource := filepath.Join(dir, "empty-placeholder.pdf")
	if err := os.WriteFile(emptySource, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	_, err = svc.CreatePipelineBackfill(ctx, pipeline.CreatePipelineBackfillRequest{
		Name: "空文件", TargetTypes: []string{"Fact"},
		Sources: []pipeline.PipelineBackfillSourceInput{{PeriodCode: "2025-M03-YTD", SourcePath: emptySource}},
	}, "fde", "tenant-a")
	if !errors.As(err, &requestErr) {
		t.Fatalf("empty backfill source must be rejected before task materialization, got %v", err)
	}
}

func TestPipelineBackfill_ProjectsChildRunsAndAdvancesChronologically(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	sources := make([]pipeline.PipelineBackfillSourceInput, 2)
	for index, period := range []string{"2025-M01-YTD", "2025-M02-YTD"} {
		path := filepath.Join(dir, period+".txt")
		if err := os.WriteFile(path, []byte(period), 0o600); err != nil {
			t.Fatal(err)
		}
		sources[index] = pipeline.PipelineBackfillSourceInput{PeriodCode: period, SourcePath: path}
	}
	versionStore := pipeline.NewMemPipelineVersionStore()
	runStore := pipeline.NewMemPipelineProductionRunStore()
	svc := NewIngestService(foundrysnapshot.NewLive(backfillTestModel()), NewMemIngestTaskStore(), "").
		WithPipelineVersionStore(versionStore).
		WithPipelineProductionRunStore(runStore)
	created, err := svc.CreatePipelineBackfill(ctx, pipeline.CreatePipelineBackfillRequest{Name: "顺序回填", Sources: sources, TargetTypes: []string{"Fact"}}, "fde", "tenant-a")
	if err != nil {
		t.Fatal(err)
	}
	first := created.Items[0]
	firstDefinition, err := svc.GetPipelineDefinition(ctx, first.TaskID)
	if err != nil {
		t.Fatal(err)
	}
	if err := versionStore.CreateVersion(ctx, pipeline.PipelineVersion{
		ID: "pipeline://test/first", TaskID: first.TaskID, Revision: 1,
		Definition: *firstDefinition, Digest: "sha256:first", PublishedAt: time.Now().UTC().Format(time.RFC3339),
	}); err != nil {
		t.Fatal(err)
	}
	projected, err := svc.GetPipelineBackfill(ctx, created.ID, "tenant-a")
	if err != nil || projected.Status != pipeline.PipelineBackfillReady || projected.Items[0].State != pipeline.PipelineBackfillReady || projected.Items[1].State != pipeline.PipelineBackfillPipelineDesign {
		t.Fatalf("first published period should be the only ready item: %#v err=%v", projected, err)
	}

	run := pipeline.PipelineProductionRun{
		ID: "run-first", TaskID: first.TaskID, TenantID: "tenant-a", Revision: 1,
		Status:    pipeline.ProductionRunAwaitingWriteGrant,
		Result:    pipeline.ProductionRunResult{Status: pipeline.ProductionRunAwaitingWriteGrant},
		CreatedAt: time.Now().UTC().Format(time.RFC3339Nano), UpdatedAt: time.Now().UTC().Format(time.RFC3339Nano),
	}
	if err := runStore.CreateProductionRun(ctx, run); err != nil {
		t.Fatal(err)
	}
	projected, err = svc.AdvancePipelineBackfill(ctx, created.ID, "fde", "tenant-a")
	if err != nil || projected.Status != pipeline.PipelineBackfillAwaitingReview || projected.Items[0].NextAction != "review_and_approve" {
		t.Fatalf("advance must preserve the current human gate: %#v err=%v", projected, err)
	}
	runs, _ := runStore.ListProductionRuns(ctx, first.TaskID)
	if len(runs) != 1 {
		t.Fatalf("advance duplicated an active period run: %#v", runs)
	}

	run.Status = pipeline.ProductionRunSucceeded
	run.Result.Status = pipeline.ProductionRunSucceeded
	run.UpdatedAt = time.Now().UTC().Add(time.Second).Format(time.RFC3339Nano)
	if err := runStore.SaveProductionRun(ctx, run); err != nil {
		t.Fatal(err)
	}
	projected, err = svc.GetPipelineBackfill(ctx, created.ID, "tenant-a")
	if err != nil || projected.Items[0].State != pipeline.PipelineBackfillCompleted || projected.Items[1].State != pipeline.PipelineBackfillPipelineDesign || projected.NextAction != "sample_and_publish" {
		t.Fatalf("completed period must reveal the next design checkpoint: %#v err=%v", projected, err)
	}
}

func TestPipelineBackfill_EndToEndSerializesTwoPublishedPeriodRuns(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	sources := make([]pipeline.PipelineBackfillSourceInput, 2)
	for index, period := range []string{"2025-M01-YTD", "2025-M02-YTD"} {
		path := filepath.Join(dir, period+".csv")
		content := "code,name\n" + period + "," + period + "事实\n"
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		sources[index] = pipeline.PipelineBackfillSourceInput{PeriodCode: period, SourcePath: path}
	}
	snapshot := foundrysnapshot.NewLive(backfillTestModel())
	tasks := NewMemIngestTaskStore()
	artifactStore, err := pipeline.NewFilePipelineRowArtifactStore(filepath.Join(dir, "artifacts"))
	if err != nil {
		t.Fatal(err)
	}
	gatewayStore := newPipelineRuntimeGatewayStore()
	runtimeAdapters, err := pipeline.NewStructuredPipelineRuntimeAdapters(artifactStore, PipelineSourceTaskStore(tasks), snapshot, foundrygateway.NewObjectGateway(snapshot, gatewayStore), 100)
	if err != nil {
		t.Fatal(err)
	}
	svc := NewIngestService(snapshot, tasks, "").
		WithPipelineRuntimeAdapters(runtimeAdapters).
		WithPipelineArtifactStore(artifactStore)
	backfill, err := svc.CreatePipelineBackfill(ctx, pipeline.CreatePipelineBackfillRequest{Name: "双期运行", Sources: sources, TargetTypes: []string{"Fact"}}, "fde", "tenant-a")
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range backfill.Items {
		definition, err := svc.GetPipelineDefinition(ctx, item.TaskID)
		if err != nil {
			t.Fatal(err)
		}
		for index := range definition.Spec.Nodes {
			if definition.Spec.Nodes[index].ID == "mapping" {
				definition.Spec.Nodes[index].Config["field_map"] = "code -> code\nname -> name"
			}
		}
		saved, err := svc.SavePipelineDefinition(ctx, item.TaskID, *definition, 1)
		if err != nil || !saved.Validation.Valid || saved.Definition.Metadata.Revision != 2 {
			t.Fatalf("prepare period definition: result=%#v err=%v", saved, err)
		}
		sample, err := svc.RunPipelineSample(ctx, item.TaskID, 2, 10)
		if err != nil || sample.Run == nil || sample.Run.Result.Status != "success" {
			t.Fatalf("sample period pipeline: result=%#v err=%v", sample, err)
		}
		published, err := svc.PublishPipelineDefinition(ctx, item.TaskID, 2, "fde")
		if err != nil || published.Version == nil {
			t.Fatalf("publish period pipeline: result=%#v err=%v", published, err)
		}
	}

	backfill, err = svc.AdvancePipelineBackfill(ctx, backfill.ID, "fde", "tenant-a")
	if err != nil || backfill.Items[0].RunID == "" || backfill.Items[1].RunID != "" {
		t.Fatalf("only the first period may start: %#v err=%v", backfill, err)
	}
	firstRun := waitForProductionRun(t, svc, backfill.Items[0].RunID, pipeline.ProductionRunAwaitingWriteGrant)
	if _, err := svc.ResumePipelineProductionRun(ctx, backfill.Items[0].TaskID, firstRun.ID, pipeline.ResumePipelineProductionRunRequest{ApproveWrite: true}, "fde", "tenant-a"); err != nil {
		t.Fatal(err)
	}
	waitForProductionRun(t, svc, firstRun.ID, pipeline.ProductionRunSucceeded)

	backfill, err = svc.GetPipelineBackfill(ctx, backfill.ID, "tenant-a")
	if err != nil || backfill.Items[0].State != pipeline.PipelineBackfillCompleted || backfill.Items[1].State != pipeline.PipelineBackfillReady {
		t.Fatalf("second period must become ready only after first succeeds: %#v err=%v", backfill, err)
	}
	backfill, err = svc.AdvancePipelineBackfill(ctx, backfill.ID, "fde", "tenant-a")
	if err != nil || backfill.Items[1].RunID == "" {
		t.Fatalf("second period did not start: %#v err=%v", backfill, err)
	}
	secondRun := waitForProductionRun(t, svc, backfill.Items[1].RunID, pipeline.ProductionRunAwaitingWriteGrant)
	if _, err := svc.ResumePipelineProductionRun(ctx, backfill.Items[1].TaskID, secondRun.ID, pipeline.ResumePipelineProductionRunRequest{ApproveWrite: true}, "fde", "tenant-a"); err != nil {
		t.Fatal(err)
	}
	waitForProductionRun(t, svc, secondRun.ID, pipeline.ProductionRunSucceeded)

	backfill, err = svc.GetPipelineBackfill(ctx, backfill.ID, "tenant-a")
	if err != nil || backfill.Status != pipeline.PipelineBackfillCompleted || gatewayStore.entityCount() != 2 {
		t.Fatalf("two-period loop did not close: backfill=%#v entities=%d err=%v", backfill, gatewayStore.entityCount(), err)
	}
}

func TestPipelineBackfill_ReusesPublishedDesignAsIndependentPeriodDraft(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	sources := make([]pipeline.PipelineBackfillSourceInput, 2)
	for index, period := range []string{"2025-M01-YTD", "2025-M02-YTD"} {
		path := filepath.Join(dir, period+".csv")
		if err := os.WriteFile(path, []byte("code,name\n"+period+","+period+"事实\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		sources[index] = pipeline.PipelineBackfillSourceInput{PeriodCode: period, SourcePath: path}
	}
	svc := NewIngestService(foundrysnapshot.NewLive(backfillTestModel()), NewMemIngestTaskStore(), "")
	backfill, err := svc.CreatePipelineBackfill(ctx, pipeline.CreatePipelineBackfillRequest{
		Name: "月报设计复用", Sources: sources, TargetTypes: []string{"Fact"},
	}, "fde", "tenant-a")
	if err != nil {
		t.Fatal(err)
	}
	sourceItem, targetItem := backfill.Items[0], backfill.Items[1]

	definition, err := svc.GetPipelineDefinition(ctx, sourceItem.TaskID)
	if err != nil {
		t.Fatal(err)
	}
	for index := range definition.Spec.Nodes {
		if definition.Spec.Nodes[index].ID == "mapping" {
			definition.Spec.Nodes[index].Config["field_map"] = "code -> code\nname -> name"
			definition.Spec.Nodes[index].Position.X = 412
		}
	}
	saved, err := svc.SavePipelineDefinition(ctx, sourceItem.TaskID, *definition, definition.Metadata.Revision)
	if err != nil || !saved.Validation.Valid {
		t.Fatalf("save source design: result=%#v err=%v", saved, err)
	}
	sample, err := svc.RunPipelineSample(ctx, sourceItem.TaskID, saved.Definition.Metadata.Revision, 10)
	if err != nil || sample.Run == nil || sample.Run.Result.Status != "success" {
		t.Fatalf("sample source design: result=%#v err=%v", sample, err)
	}
	published, err := svc.PublishPipelineDefinition(ctx, sourceItem.TaskID, saved.Definition.Metadata.Revision, "fde")
	if err != nil || published.Version == nil {
		t.Fatalf("publish source design: result=%#v err=%v", published, err)
	}

	reused, err := svc.ReusePipelineBackfillDesign(ctx, backfill.ID, targetItem.ID, pipeline.ReusePipelineBackfillDesignRequest{
		SourceItemID: sourceItem.ID,
	}, "fde-2", "tenant-a")
	if err != nil {
		t.Fatal(err)
	}
	if reused.SourceRevision != published.Version.Revision || reused.TargetRevision != 2 {
		t.Fatalf("unexpected reuse revisions: %#v", reused)
	}
	targetDefinition, err := svc.GetPipelineDefinition(ctx, targetItem.TaskID)
	if err != nil {
		t.Fatal(err)
	}
	if targetDefinition.Metadata.Status != "draft" || targetDefinition.Metadata.DerivedFrom != published.Version.ID {
		t.Fatalf("copied design must remain a traceable draft: %#v", targetDefinition.Metadata)
	}
	if targetDefinition.Spec.Nodes[1].Position.X != 412 {
		t.Fatalf("operator topology was not copied: %#v", targetDefinition.Spec.Nodes[1].Position)
	}
	expectedResource := "resource://ingest-file/" + targetItem.TaskID
	for _, node := range targetDefinition.Spec.Nodes {
		if node.ID == "source" && node.Config["resource_ref"] != expectedResource {
			t.Fatalf("target draft retained the source period resource: %#v", node.Config)
		}
	}
	versions, err := svc.ListPipelineVersions(ctx, targetItem.TaskID)
	if err != nil || len(versions) != 0 {
		t.Fatalf("reuse must not publish the target period: versions=%#v err=%v", versions, err)
	}
	projected, err := svc.GetPipelineBackfill(ctx, backfill.ID, "tenant-a")
	if err != nil {
		t.Fatal(err)
	}
	if projected.Items[1].DesignSourceItemID != sourceItem.ID || projected.Items[1].DesignSourceRevision != published.Version.Revision || projected.Items[1].DesignSourceDigest != published.Version.Digest || projected.Items[1].DesignReusedBy != "fde-2" {
		t.Fatalf("design provenance was not recorded: %#v", projected.Items[1])
	}
	if projected.Items[1].State != pipeline.PipelineBackfillPipelineDesign || projected.Items[1].NextAction != "sample_and_publish" {
		t.Fatalf("target period bypassed its own gate: %#v", projected.Items[1])
	}
	if _, err := svc.ReusePipelineBackfillDesign(ctx, backfill.ID, targetItem.ID, pipeline.ReusePipelineBackfillDesignRequest{SourceItemID: sourceItem.ID}, "fde", "tenant-b"); err == nil {
		t.Fatal("cross-tenant design reuse must be rejected")
	}
}

func backfillTestModel() *schema.OntologyModel {
	return &schema.OntologyModel{Domain: "economic", Version: "1.0.0", EntityTypes: map[string]schema.EntityTypeDef{
		"Fact": {
			IdentityFields: []string{"code"},
			Properties: map[string]schema.PropertyDef{
				"code": {Type: "string", Required: true},
				"name": {Type: "string", Required: true},
			},
		},
	}}
}
