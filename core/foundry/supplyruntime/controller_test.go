package supplyruntime

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestControllerRunsSidecarProtocolAndAdvancesCursorAfterDurableHandoff(t *testing.T) {
	ctx := context.Background()
	fixed := time.Date(2026, 5, 27, 9, 0, 0, 0, time.UTC)
	workspaceRoot := t.TempDir()
	manifest := testManifest()
	manifests := fakeManifestStore{manifest: manifest}
	cursors := &fakeCursorStore{cursor: &CursorState{Type: "datetime", Value: "2026-05-20T00:00:00Z"}}
	rawStore := &fakeRawStore{}
	handoff := &fakeHandoff{ack: HandoffAck{Durable: true, HandoffID: "handoff-001"}}
	runs := &fakeRunStore{}
	runner := fakeSidecarRunner{result: testResult()}
	controller := NewController(manifests, runner, rawStore, handoff, cursors, runs, ControllerConfig{WorkspaceRoot: workspaceRoot, Now: func() time.Time { return fixed }})

	run, err := controller.Run(ctx, testTask())
	if err != nil {
		t.Fatalf("run failed: %v", err)
	}
	if run.Status != SupplyRunSucceeded {
		t.Fatalf("run status = %s", run.Status)
	}
	if len(rawStore.items) != 1 || rawStore.items[0].RawItemID != "raw_001" {
		t.Fatalf("raw evidence not persisted: %#v", rawStore.items)
	}
	if len(handoff.requests) != 1 || len(handoff.requests[0].Candidates) != 1 {
		t.Fatalf("handoff not called with candidate: %#v", handoff.requests)
	}
	prov := handoff.requests[0].Candidates[0].ProvenanceContext
	if prov.Origin.SourceID != "samr-recall" || prov.Origin.RawItemID != "raw_001" || prov.Origin.OSSPath == "" {
		t.Fatalf("origin not mapped: %#v", prov.Origin)
	}
	if prov.Derivation.Pipeline != "data_supply_skill" || prov.Derivation.ExtractorVersion != "auto_retail.samr_recall_collect@1.2.0" || prov.Derivation.TraceID != run.RunID {
		t.Fatalf("derivation not mapped: %#v", prov.Derivation)
	}
	if cursors.advanced == nil || cursors.advanced.Value != "2026-05-27T00:00:00Z" {
		t.Fatalf("cursor not advanced after durable handoff: %#v", cursors.advanced)
	}
	if len(runs.runs) < 2 || runs.runs[len(runs.runs)-1].Status != SupplyRunSucceeded {
		t.Fatalf("run state not saved: %#v", runs.runs)
	}

	requestPath := filepath.Join(workspaceRoot, run.RunID, RequestFileName)
	payload, err := os.ReadFile(requestPath)
	if err != nil {
		t.Fatalf("request.json missing: %v", err)
	}
	var req SkillRunRequest
	if err := json.Unmarshal(payload, &req); err != nil {
		t.Fatalf("request.json invalid: %v", err)
	}
	if req.DatasourceInstanceRef != "samr-recall-prod" || len(req.SecretRefs) != 1 || req.SecretRefs[0] != "secret://samr-recall-prod" {
		t.Fatalf("runtime binding not written to request: %#v", req)
	}
}

func TestControllerDoesNotAdvanceCursorOnContractViolation(t *testing.T) {
	ctx := context.Background()
	fixed := time.Date(2026, 5, 27, 9, 0, 0, 0, time.UTC)
	cursors := &fakeCursorStore{}
	runs := &fakeRunStore{}
	bad := testResult()
	bad.EntityCandidates[0].EvidenceRefs = nil
	controller := NewController(fakeManifestStore{manifest: testManifest()}, fakeSidecarRunner{result: bad}, &fakeRawStore{}, &fakeHandoff{ack: HandoffAck{Durable: true}}, cursors, runs, ControllerConfig{WorkspaceRoot: t.TempDir(), Now: func() time.Time { return fixed }})

	run, err := controller.Run(ctx, testTask())
	if err == nil {
		t.Fatal("expected contract violation")
	}
	if run.Status != SupplyRunContractViolation {
		t.Fatalf("run status = %s", run.Status)
	}
	if cursors.advanced != nil {
		t.Fatalf("cursor advanced on violation: %#v", cursors.advanced)
	}
}

func testTask() CollectionTask {
	return CollectionTask{
		TaskID:               "samr-recall-daily",
		TenantID:             "tenant-001",
		SkillID:              "auto_retail.samr_recall_collect",
		SkillVersion:         "1.2.0",
		DatasourceID:         "samr-recall",
		DatasourceInstanceID: "samr-recall-prod",
		SecretRefs:           []string{"secret://samr-recall-prod"},
		Trigger:              TriggerSpec{Type: "cron", Schedule: "0 2 * * *"},
		CursorPolicy:         CursorPolicy{Type: "datetime", StateRef: "cursor/samr-recall-prod"},
		Enabled:              true,
	}
}

func testManifest() DataSupplySkillManifest {
	return DataSupplySkillManifest{
		SkillID:      "auto_retail.samr_recall_collect",
		SkillVersion: "1.2.0",
		OntologyBinding: OntologyBinding{
			ModelPack:       "auto-retail",
			OntologyVersion: "1.3.0",
			EntityTargets:   []string{"VehicleRecall"},
		},
		OutputContract: OutputContract{MustWriteResultJSON: true, EvidenceRequiredForCandidate: true},
	}
}

func testResult() SkillRunResult {
	return SkillRunResult{
		RunID:  "filled-by-runner",
		Status: SkillRunSucceeded,
		RawItems: []RawItem{{
			RawItemID:    "raw_001",
			MediaType:    "html",
			OriginalURI:  "https://example.test/recall",
			ArtifactPath: "artifacts/raw_001.html",
			ContentHash:  "sha256:raw",
		}},
		EntityCandidates: []EntityCandidate{{
			CandidateID: "cand_001",
			EntityType:  "VehicleRecall",
			Props:       map[string]any{"title": "某车型召回公告"},
			Confidence:  0.87,
			RawItemID:   "raw_001",
			EvidenceRefs: []EvidenceRef{{
				FieldPath:        "props.title",
				RawItemID:        "raw_001",
				EvidenceLocation: EvidenceLocation{MediaType: "html", CSSSelector: "#content .title"},
			}},
		}},
		NextCursor: &CursorState{Type: "datetime", Value: "2026-05-27T00:00:00Z"},
		Trace:      ResultTrace{ModelID: "claude-opus-4-7", PromptHash: "sha256:prompt", InputHash: "sha256:input", OutputHash: "sha256:output"},
	}
}

type fakeManifestStore struct {
	manifest DataSupplySkillManifest
}

func (s fakeManifestStore) LoadManifest(context.Context, string, string) (DataSupplySkillManifest, error) {
	return s.manifest, nil
}

type fakeSidecarRunner struct {
	result SkillRunResult
}

func (r fakeSidecarRunner) Run(_ context.Context, workspace RunWorkspace, req SkillRunRequest) error {
	result := r.result
	result.RunID = req.RunID
	if err := os.WriteFile(filepath.Join(workspace.ArtifactsDir(), "raw_001.html"), []byte("html"), 0o644); err != nil {
		return err
	}
	return writeJSON(workspace.ResultPath(), result)
}

type fakeRawStore struct {
	items []RawItem
}

func (s *fakeRawStore) PersistRawItem(_ context.Context, _ RunWorkspace, item RawItem, capturedAt time.Time) (RawEvidenceRef, error) {
	s.items = append(s.items, item)
	return RawEvidenceRef{RawItemID: item.RawItemID, ObjectURI: "obs://bucket/" + item.RawItemID, MediaType: item.MediaType, Hash: item.ContentHash, CapturedAt: capturedAt}, nil
}

type fakeHandoff struct {
	ack      HandoffAck
	requests []HandoffRequest
}

func (h *fakeHandoff) Handoff(_ context.Context, req HandoffRequest) (HandoffAck, error) {
	h.requests = append(h.requests, req)
	return h.ack, nil
}

type fakeCursorStore struct {
	cursor   *CursorState
	advanced *CursorState
}

func (s *fakeCursorStore) Load(context.Context, string) (*CursorState, error) {
	return s.cursor, nil
}

func (s *fakeCursorStore) Advance(_ context.Context, _ string, cursor CursorState) error {
	s.advanced = &cursor
	return nil
}

type fakeRunStore struct {
	runs []SupplyRun
}

func (s *fakeRunStore) SaveRun(_ context.Context, run SupplyRun) error {
	s.runs = append(s.runs, run)
	return nil
}
