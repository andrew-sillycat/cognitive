package cognitive

import (
	"context"
	"database/sql"
	"testing"

	"dintal.io/harvest/foundry/pipeline"
	_ "modernc.org/sqlite"
)

func TestSQLPipelineDefinitionStore_PersistsAndLocksRevision(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file::memory:?cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	store, err := NewSQLPipelineDefinitionStore(ctx, db, PipelineStoreSQLite)
	if err != nil {
		t.Fatal(err)
	}
	definition := pipeline.Definition{
		APIVersion: pipeline.DefinitionAPIVersion,
		Kind:       pipeline.DefinitionKind,
		Metadata:   pipeline.DefinitionMetadata{ID: "pipeline://ingest/sql-1", Name: "SQL draft", Revision: 1, Status: "draft"},
	}
	if err := store.Save(ctx, "sql-1", definition); err != nil {
		t.Fatal(err)
	}
	definition.Metadata.Revision = 2
	updated, err := store.SaveIfRevision(ctx, "sql-1", definition, 1)
	if err != nil || !updated {
		t.Fatalf("atomic update failed: updated=%v err=%v", updated, err)
	}
	definition.Metadata.Revision = 3
	updated, err = store.SaveIfRevision(ctx, "sql-1", definition, 1)
	if err != nil || updated {
		t.Fatalf("stale update must be rejected: updated=%v err=%v", updated, err)
	}

	// 经导出构造器在同一 DB 上“重开”存储（迁移幂等，不破坏已持久化数据），
	// 替代原先直接构造未导出字段的方式，以兼容实现迁入 foundry/pipeline 后的封装。
	reopened, err := NewSQLPipelineDefinitionStore(ctx, db, PipelineStoreSQLite)
	if err != nil {
		t.Fatal(err)
	}
	got, err := reopened.Get(ctx, "sql-1")
	if err != nil || got == nil || got.Metadata.Revision != 2 {
		t.Fatalf("persisted revision not recovered: got=%#v err=%v", got, err)
	}
	version := PipelineVersion{
		ID: "pipeline://ingest/sql-1/versions/2", TaskID: "sql-1", Revision: 2,
		Definition: *got, Digest: "sha256:test", PublishedAt: "2026-07-19T05:00:00Z",
	}
	if err := store.CreateVersion(ctx, version); err != nil {
		t.Fatal(err)
	}
	if err := store.CreateVersion(ctx, version); err == nil {
		t.Fatal("immutable version must reject duplicate task+revision")
	}
	listed, err := reopened.ListVersions(ctx, "sql-1")
	if err != nil || len(listed) != 1 || listed[0].Digest != "sha256:test" {
		t.Fatalf("persisted version not listed: versions=%#v err=%v", listed, err)
	}
	run := PipelineSampleRun{
		ID: "sample-sql-1", TaskID: "sql-1", Revision: 2,
		Result: pipeline.SampleRunResult{Status: "success", Revision: 2, StartedAt: "2026-07-19T05:01:00Z"},
	}
	if err := store.CreateSampleRun(ctx, run); err != nil {
		t.Fatal(err)
	}
	runs, err := reopened.ListSampleRuns(ctx, "sql-1")
	if err != nil || len(runs) != 1 || runs[0].ID != run.ID {
		t.Fatalf("persisted sample run not listed: runs=%#v err=%v", runs, err)
	}
	production := PipelineProductionRun{
		ID: "run-sql-1", TaskID: "sql-1", VersionID: version.ID, Revision: 2, VersionDigest: version.Digest,
		Status: pipeline.ProductionRunPending, CreatedAt: "2026-07-19T05:02:00Z", UpdatedAt: "2026-07-19T05:02:00Z",
		Result: pipeline.ProductionRunResult{Status: pipeline.ProductionRunPending, Nodes: []pipeline.RuntimeNodeResult{}, Issues: []string{}, Checkpoint: pipeline.RuntimeCheckpoint{CompletedNodes: []string{}, Outputs: map[string][]pipeline.ArtifactRef{}}},
	}
	if err := store.CreateProductionRun(ctx, production); err != nil {
		t.Fatal(err)
	}
	production.Status = pipeline.ProductionRunRunning
	production.Result.Status = pipeline.ProductionRunRunning
	production.Result.Checkpoint.CompletedNodes = []string{"source"}
	production.ReviewDecisions = map[string]PipelineCandidateDecision{
		"candidate-1": {EventID: "decision-1", Verdict: "confirmed", DecidedBy: "reviewer", DecidedAt: "2026-07-19T05:02:30Z"},
	}
	production.ReviewHistory = []PipelineCandidateDecisionEvent{
		{EventID: "decision-0", CandidateID: "candidate-1", Verdict: "rejected", DecidedBy: "reviewer", DecidedAt: "2026-07-19T05:02:20Z"},
		{EventID: "decision-1", CandidateID: "candidate-1", PreviousVerdict: "rejected", Verdict: "confirmed", DecidedBy: "reviewer", DecidedAt: "2026-07-19T05:02:30Z"},
	}
	production.ReviewSource = &PipelineReviewSource{GateNodeID: "quality", AcceptedArtifact: pipeline.ArtifactRef{URI: "artifact://pipeline/run-sql-1/quality/accepted/deadbeef", Type: "accepted_candidate", Digest: "sha256:deadbeef"}}
	production.UpdatedAt = "2026-07-19T05:03:00Z"
	if err := store.SaveProductionRun(ctx, production); err != nil {
		t.Fatal(err)
	}
	persistedProduction, err := reopened.GetProductionRun(ctx, production.ID)
	if err != nil || persistedProduction == nil || persistedProduction.Status != pipeline.ProductionRunRunning || len(persistedProduction.Result.Checkpoint.CompletedNodes) != 1 || persistedProduction.ReviewDecisions["candidate-1"].Verdict != "confirmed" || len(persistedProduction.ReviewHistory) != 2 || persistedProduction.ReviewHistory[1].PreviousVerdict != "rejected" || persistedProduction.ReviewSource == nil || persistedProduction.ReviewSource.GateNodeID != "quality" {
		t.Fatalf("persisted production run mismatch: run=%#v err=%v", persistedProduction, err)
	}
	productionRuns, err := reopened.ListProductionRuns(ctx, "sql-1")
	if err != nil || len(productionRuns) != 1 || productionRuns[0].ID != production.ID {
		t.Fatalf("persisted production runs not listed: runs=%#v err=%v", productionRuns, err)
	}
	recoverable, err := reopened.ListRecoverableProductionRuns(ctx)
	if err != nil || len(recoverable) != 1 || recoverable[0].ID != production.ID {
		t.Fatalf("running production run must be recoverable: runs=%#v err=%v", recoverable, err)
	}
	production.Status = pipeline.ProductionRunAwaitingWriteGrant
	production.Result.Status = pipeline.ProductionRunAwaitingWriteGrant
	if err := store.SaveProductionRun(ctx, production); err != nil {
		t.Fatal(err)
	}
	recoverable, err = reopened.ListRecoverableProductionRuns(ctx)
	if err != nil || len(recoverable) != 0 {
		t.Fatalf("write-grant boundary must not auto-recover: runs=%#v err=%v", recoverable, err)
	}
}
