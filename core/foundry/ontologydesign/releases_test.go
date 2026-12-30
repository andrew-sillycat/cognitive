package ontologydesign

import (
	"database/sql"
	"errors"
	"slices"
	"testing"

	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	_ "modernc.org/sqlite"
)

func TestReleaseSnapshotsLifecycleDiffBootRestoreAndRollback(t *testing.T) {
	ctx := t.Context()
	m, err := loader.LoadYAML("../../ontology/testdata/model_packs/njcb_credit_dd_sample/ontology.yaml")
	if err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", "file:release_lifecycle_test?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	live := snapshot.NewLive(schema.CloneOntologyModel(m))
	svc, err := New(ctx, db, live)
	if err != nil {
		t.Fatal(err)
	}

	// 1. Initial release list bootstraps seq=1 (v2.1.0)
	list0, err := svc.ListReleases(ctx, "tenant-a")
	if err != nil {
		t.Fatal(err)
	}
	if len(list0.Items) != 1 || list0.Items[0].Semver != "2.1.0" || !list0.Items[0].Active || list0.Items[0].ReleaseKind != "bootstrap" {
		t.Fatalf("unexpected initial release list: %+v", list0)
	}
	v210Digest := list0.Items[0].SnapshotDigest

	// 2. Edit draft: add new property on CreditFacility AND enable state_transition log on CreditFacility.scope
	doc, err := svc.Read(ctx, "tenant-a")
	if err != nil {
		t.Fatal(err)
	}
	doc, err = svc.Change(ctx, "tenant-a", "alice", Change{
		Base: doc.Base, Revision: doc.Revision, Kind: "property", Action: "create",
		Owner: "CreditFacility", Key: "green_finance_tag", Label: "绿色金融标识", Type: "string",
	})
	if err != nil {
		t.Fatal(err)
	}
	logDef := schema.LogObjectTypeDef{
		ID:         "credit_facility_scope_history",
		Version:    "1.0.0",
		Kind:       "state_transition",
		Source:     schema.LogSource{Namespace: "domain", ObjectType: "CreditFacility", Property: "scope"},
		Capture:    schema.LogCapture{Initial: false, OnChange: true},
		ReadPolicy: "credit_facility_history_read",
	}
	doc, err = svc.Change(ctx, "tenant-a", "alice", Change{
		Base: doc.Base, Revision: doc.Revision, Kind: "log_object_type", Action: "create",
		Key: logDef.ID, LogObjectType: &logDef,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Duplicate semver ("2.1.0") must be rejected with ErrInvalid
	if _, err := svc.Publish(ctx, "tenant-a", "", "alice", PublishRequest{
		Base: doc.Base, Revision: doc.Revision, Version: "2.1.0",
	}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("expected ErrInvalid on duplicate semver 2.1.0, got %v", err)
	}

	// Publish v2.2.0
	pubOut, err := svc.Publish(ctx, "tenant-a", "", "alice", PublishRequest{
		Base: doc.Base, Revision: doc.Revision, Version: "2.2.0", Summary: "新增绿色金融标识与债务范围留痕",
	})
	if err != nil {
		t.Fatalf("publish 2.2.0 failed: %v", err)
	}
	v220Digest := pubOut.Document.Base

	list1, err := svc.ListReleases(ctx, "tenant-a")
	if err != nil {
		t.Fatal(err)
	}
	if len(list1.Items) != 2 || list1.Items[0].Semver != "2.2.0" || !list1.Items[0].Active || list1.Items[1].Active {
		t.Fatalf("expected 2 releases with 2.2.0 active, got %+v", list1.Items)
	}

	// 3. Simulated process restart: initialize a brand-new Live(v2.1.0) on the same DB -> must auto-restore v2.2.0!
	restartedLive := snapshot.NewLive(schema.CloneOntologyModel(m))
	if restartedLive.CurrentModel().Version != "2.1.0" {
		t.Fatal("expected fresh live to start at disk 2.1.0 before New()")
	}
	if _, err := New(ctx, db, restartedLive); err != nil {
		t.Fatalf("restarted New failed: %v", err)
	}
	if restartedLive.CurrentModel().Version != "2.2.0" {
		t.Fatalf("expected boot recovery to restore 2.2.0, got %s", restartedLive.CurrentModel().Version)
	}

	// 4. Read-only historical viewing + strict tenant isolation
	if _, err := svc.ReadRelease(ctx, "tenant-b", "", v210Digest); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected tenant-b to be blocked from reading tenant-a snapshot, got %v", err)
	}
	histDoc, err := svc.ReadRelease(ctx, "tenant-a", "", v210Digest)
	if err != nil {
		t.Fatalf("ReadRelease v2.1.0 failed: %v", err)
	}
	if histDoc.ViewingRelease == nil || histDoc.ViewingRelease.Semver != "2.1.0" || histDoc.ActiveVersion != "2.2.0" || histDoc.Dirty {
		t.Fatalf("unexpected historical doc metadata: %+v", histDoc.ViewingRelease)
	}
	for _, ent := range histDoc.Entities {
		if ent.Key == "CreditFacility" {
			if slices.ContainsFunc(ent.Properties, func(p Property) bool { return p.Key == "green_finance_tag" }) {
				t.Fatal("historical v2.1.0 snapshot leaked v2.2.0 property green_finance_tag")
			}
		}
	}

	// 5. Any-two-releases Diff (v2.1.0 -> v2.2.0)
	diffRep, err := svc.DiffReleases(ctx, "tenant-a", v210Digest, v220Digest)
	if err != nil {
		t.Fatalf("DiffReleases failed: %v", err)
	}
	if len(diffRep.Diffs) != 2 {
		t.Fatalf("expected 2 diff items (CreditFacility modified + log_object_type added), got %+v", diffRep.Diffs)
	}

	// 6. Safe Forward-Rollback to v2.1.0 -> produces v2.2.1 while preserving immutable LogObjectTypes
	preview, err := svc.PreviewRollback(ctx, "tenant-a", "", v220Digest, v210Digest)
	if err != nil {
		t.Fatalf("PreviewRollback failed: %v", err)
	}
	if preview.Precheck.SuggestedVersion != "2.2.1" || !slices.Equal(preview.PreservedLogTypes, []string{logDef.ID}) {
		t.Fatalf("unexpected rollback preview: %+v", preview)
	}

	// Stale base must fail with ErrConflict
	if _, err := svc.Rollback(ctx, "tenant-a", "", "bob", RollbackRequest{
		CurrentBase: "stale-base", TargetDigest: v210Digest,
	}); !errors.Is(err, ErrConflict) {
		t.Fatalf("expected ErrConflict on stale rollback base, got %v", err)
	}

	rbOut, err := svc.Rollback(ctx, "tenant-a", "", "bob", RollbackRequest{
		CurrentBase:  v220Digest,
		TargetDigest: v210Digest,
		NewVersion:   "2.2.1",
	})
	if err != nil {
		t.Fatalf("Rollback failed: %v", err)
	}
	if rbOut.Document.Version != "2.2.1" || rbOut.Release.ReleaseKind != "rollback" || rbOut.Release.RollbackTarget != "2.1.0" {
		t.Fatalf("unexpected rollback outcome: %+v", rbOut.Release)
	}
	if _, exists := live.CurrentModel().EntityTypes["CreditFacility"].Properties["green_finance_tag"]; exists {
		t.Fatal("expected green_finance_tag to be removed after forward-rollback to v2.1.0")
	}
	if len(live.CurrentModel().LogObjectTypes) != 1 {
		t.Fatal("expected published audit LogObjectType to be preserved across rollback")
	}
}
