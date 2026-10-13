package factingestion

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"dintal.io/harvest/foundry/entityworkbench"
	foundrysnapshot "dintal.io/harvest/foundry/snapshot"
	"dintal.io/ontology/schema"
)

func ingestTestModel() *schema.OntologyModel {
	return &schema.OntologyModel{
		Version: "1.0", Domain: "test",
		EntityTypes: map[string]schema.EntityTypeDef{
			"Task":       {Alias: "任务"},
			"Department": {Alias: "部门"},
		},
	}
}

func newIngestSvc(t *testing.T, inboxDir string) *IngestService {
	t.Helper()
	snap := foundrysnapshot.Static{Model: ingestTestModel()}
	return NewIngestService(snap, NewMemIngestTaskStore(), entityworkbench.NewMemProposalStore(), inboxDir)
}

func TestIngestListInboxFiles(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "doc.csv"), []byte("a,b\n1,2"), 0o644)
	os.WriteFile(filepath.Join(dir, "note.txt"), []byte("hi"), 0o644)
	os.WriteFile(filepath.Join(dir, "empty-placeholder"), nil, 0o644)
	linkedDir := filepath.Join(dir, "linked-directory-target")
	if err := os.Mkdir(linkedDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(linkedDir, filepath.Join(dir, "looks-like-file")); err != nil {
		t.Logf("symlink unavailable; directory-link regression skipped: %v", err)
	}

	svc := newIngestSvc(t, dir)
	resp, err := svc.ListInboxFiles(context.Background())
	if err != nil {
		t.Fatalf("ListInboxFiles: %v", err)
	}
	if resp.Total != 2 {
		t.Fatalf("total = %d, want 2; directory symlinks and empty placeholders must not appear as files", resp.Total)
	}
	if resp.Files[0].Name != "doc.csv" || resp.Files[0].Type != "csv" {
		t.Errorf("file[0] = %+v", resp.Files[0])
	}
}

func TestIngestListInboxEmptyWhenNoDir(t *testing.T) {
	svc := newIngestSvc(t, "")
	resp, _ := svc.ListInboxFiles(context.Background())
	if resp.Total != 0 {
		t.Errorf("no inbox dir should give empty, got %d", resp.Total)
	}
}

func TestIngestProposeModelsDegrades(t *testing.T) {
	svc := newIngestSvc(t, "")
	resp, err := svc.ProposeModels(context.Background(), "obs://x.csv")
	if err != nil {
		t.Fatalf("ProposeModels: %v", err)
	}
	if !resp.Degraded || len(resp.Candidates) != 0 {
		t.Errorf("propose-models should degrade (LLM not ready): %+v", resp)
	}
}

func TestIngestCreateTaskRunsPipelineAndTriage(t *testing.T) {
	dir := t.TempDir()
	// 含命中(Task/Department)与范围外行
	os.WriteFile(filepath.Join(dir, "f.txt"), []byte("Task 优化平台\nDepartment 政数局\n无关内容一行\n"), 0o644)
	svc := newIngestSvc(t, dir)

	task, err := svc.CreateTask(context.Background(), IngestCreateTaskRequest{
		TenantID:   "tenant-test",
		SourcePath: filepath.Join(dir, "f.txt"),
		Mode:       IngestModeSimple,
	})
	if err != nil {
		t.Fatalf("CreateTask: %v", err)
	}

	// 异步跑流水线 → 轮询到待确认入图
	var got *IngestTask
	for i := 0; i < 50; i++ {
		got, _ = svc.GetTask(context.Background(), task.ID)
		if got.Status == IngestStatusAwaitingCommit || got.Status == IngestStatusFailed {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if got.Status != IngestStatusAwaitingCommit {
		t.Fatalf("status = %s, want awaiting_commit", got.Status)
	}
	// 三态：Task/Department 行命中，无关行候审
	mp, _ := svc.GetMappingPreview(context.Background(), task.ID)
	if len(mp.Hits) != 2 {
		t.Errorf("hits = %d, want 2 (Task+Department)", len(mp.Hits))
	}
	if len(mp.Review) != 1 {
		t.Errorf("review = %d, want 1 (范围外行候审)", len(mp.Review))
	}
	// provenance 回链
	if len(got.Recognition) > 0 && got.Recognition[0].Source == "" {
		t.Error("recognition entity missing provenance source")
	}
}

func TestIngestCreateTaskDesignOnlyWaitsForPublishedPipeline(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	sourcePath := filepath.Join(dir, "organizations.csv")
	if err := os.WriteFile(sourcePath, []byte("code,name\nA01,甲单位\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	tasks := NewMemIngestTaskStore()
	svc := NewIngestService(foundrysnapshot.Static{Model: &schema.OntologyModel{
		Version: "0.2.0", EntityTypes: map[string]schema.EntityTypeDef{"Organization": {}},
	}}, tasks, nil, dir)
	task, err := svc.CreateTask(ctx, IngestCreateTaskRequest{
		TenantID: "tenant-design", Name: "组织管线", SourcePath: sourcePath, Mode: IngestModeSimple,
		TargetTypes: []string{"Organization"}, DesignOnly: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(20 * time.Millisecond)
	got, err := svc.GetTask(ctx, task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != IngestStatusDraft || got.CurrentStep != "S0" || got.Progress != 0 || len(got.Recognition) != 0 {
		t.Fatalf("design-only task must not run legacy ingestion: %#v", got)
	}
	if got.OntologyDomain != "" || got.OntologyVersion != "0.2.0" {
		t.Fatalf("task must lock the selected ontology snapshot: %#v", got)
	}
	definition, err := svc.GetPipelineDefinition(ctx, task.ID)
	if err != nil || definition.Spec.Target.Ref != "Organization" || definition.Spec.Target.ModelVersion != got.OntologyVersion || definition.Metadata.Status != "draft" {
		t.Fatalf("design-only task must open an editable definition: definition=%#v err=%v", definition, err)
	}
	definition.Spec.Target.Ref = "OtherEntity"
	if _, err := svc.SavePipelineDefinition(ctx, task.ID, *definition, definition.Metadata.Revision); err == nil {
		t.Fatal("pipeline definition must not escape the task's selected ontology target")
	}
}

func TestIngestCreateTaskRejectsUnknownOrAmbiguousOntologyTarget(t *testing.T) {
	svc := NewIngestService(foundrysnapshot.Static{Model: &schema.OntologyModel{
		EntityTypes: map[string]schema.EntityTypeDef{"Organization": {}},
		Relations:   []schema.RelationDef{{Type: "responsible_for"}},
	}}, NewMemIngestTaskStore(), nil, "")
	_, err := svc.CreateTask(context.Background(), IngestCreateTaskRequest{TenantID: "tenant-test", SourcePath: "/tmp/source.csv", TargetTypes: []string{"Unknown"}})
	var requestErr *IngestRequestError
	if !errors.As(err, &requestErr) {
		t.Fatalf("unknown target must be request error, got %v", err)
	}
	_, err = svc.CreateTask(context.Background(), IngestCreateTaskRequest{TenantID: "tenant-test", SourcePath: "/tmp/source.csv", TargetTypes: []string{"Organization"}, TargetRelations: []string{"responsible_for"}})
	if !errors.As(err, &requestErr) {
		t.Fatalf("mixed target kinds must be request error, got %v", err)
	}
	_, err = svc.CreateTask(context.Background(), IngestCreateTaskRequest{TenantID: "tenant-test", SourcePath: "/tmp/source.csv", TargetTypes: []string{"Organization"}, OntologyDomain: "old-domain", OntologyVersion: "0.1.0"})
	if !errors.As(err, &requestErr) {
		t.Fatalf("stale ontology selection must be request error, got %v", err)
	}
}

func TestIngestCommitWritesOnlyConfirmedHits(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "f.txt"), []byte("Task A\nDepartment B\n"), 0o644)
	svc := newIngestSvc(t, dir)
	task, _ := svc.CreateTask(context.Background(), IngestCreateTaskRequest{TenantID: "tenant-test", SourcePath: filepath.Join(dir, "f.txt"), Mode: IngestModeSimple})

	var got *IngestTask
	for i := 0; i < 50; i++ {
		got, _ = svc.GetTask(context.Background(), task.ID)
		if got.Status == IngestStatusAwaitingCommit {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	// 只确认一个 hit
	hitName := got.Mapping.Hits[0].Name
	resp, err := svc.Commit(context.Background(), task.ID, CommitRequest{ConfirmedHits: []string{hitName}})
	if err != nil {
		t.Fatalf("Commit: %v", err)
	}
	if resp.BatchID == "" {
		t.Error("commit should produce batch_id")
	}
	if resp.Ingested.Entities != 1 {
		t.Errorf("ingested = %d, want 1 (只写确认的 hit)", resp.Ingested.Entities)
	}
	final, _ := svc.GetTask(context.Background(), task.ID)
	if final.Status != IngestStatusCompleted {
		t.Errorf("status = %s, want completed", final.Status)
	}
}

func TestIngestFailsOnUnreadableSource(t *testing.T) {
	svc := newIngestSvc(t, "")
	_, err := svc.CreateTask(context.Background(), IngestCreateTaskRequest{TenantID: "tenant-test", SourcePath: "/nonexistent/path.txt", Mode: IngestModeSimple})
	var requestErr *IngestRequestError
	if !errors.As(err, &requestErr) {
		t.Fatalf("unreadable source must be rejected before task creation, got %v", err)
	}
	empty := filepath.Join(t.TempDir(), "empty.txt")
	if err := os.WriteFile(empty, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	_, err = svc.CreateTask(context.Background(), IngestCreateTaskRequest{TenantID: "tenant-test", SourcePath: empty, Mode: IngestModeSimple})
	if !errors.As(err, &requestErr) {
		t.Fatalf("empty source must be rejected before task creation, got %v", err)
	}
}
