package cognitive

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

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
	snap := staticSnapshot{model: ingestTestModel()}
	return NewIngestService(snap, NewMemIngestTaskStore(), NewMemProposalStore(), inboxDir)
}

func TestIngestListInboxFiles(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "doc.csv"), []byte("a,b\n1,2"), 0o644)
	os.WriteFile(filepath.Join(dir, "note.txt"), []byte("hi"), 0o644)

	svc := newIngestSvc(t, dir)
	resp, err := svc.ListInboxFiles(context.Background())
	if err != nil {
		t.Fatalf("ListInboxFiles: %v", err)
	}
	if resp.Total != 2 {
		t.Fatalf("total = %d, want 2", resp.Total)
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

func TestIngestCommitWritesOnlyConfirmedHits(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "f.txt"), []byte("Task A\nDepartment B\n"), 0o644)
	svc := newIngestSvc(t, dir)
	task, _ := svc.CreateTask(context.Background(), IngestCreateTaskRequest{SourcePath: filepath.Join(dir, "f.txt"), Mode: IngestModeSimple})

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
	task, _ := svc.CreateTask(context.Background(), IngestCreateTaskRequest{SourcePath: "/nonexistent/path.txt", Mode: IngestModeSimple})

	var got *IngestTask
	for i := 0; i < 50; i++ {
		got, _ = svc.GetTask(context.Background(), task.ID)
		if got.Status == IngestStatusFailed {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if got.Status != IngestStatusFailed {
		t.Fatalf("status = %s, want failed", got.Status)
	}
	if got.FailReason == "" {
		t.Error("failed task should carry fail_reason")
	}
}
