package factory

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	fdeworkspace "dintal.io/harvest/fde/workspace"
	"dintal.io/ontology/store/workspace"
	_ "modernc.org/sqlite"
)

func TestFactoryPackImportProjectsCandidatesIntoDraft(t *testing.T) {
	root := t.TempDir()
	packDir := filepath.Join(root, "sample")
	for _, dir := range []string{"ontology", "knowledge"} {
		if err := os.MkdirAll(filepath.Join(packDir, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	writePackJSON(t, filepath.Join(packDir, "pack.json"), map[string]any{"revision": "r1", "label": "样例包", "test_case_files": []any{"test_cases.json"}})
	writePackJSON(t, filepath.Join(packDir, "test_cases.json"), map[string]any{"cases": []any{map[string]any{"case_id": "case-1", "rule_id": "R-1", "inputs": map[string]any{"amount": 10}, "expected": "pass"}}})
	writePackJSON(t, filepath.Join(packDir, "ontology", "classes.json"), map[string]any{"classes": []any{map[string]any{"id": "Contract", "name": "合同"}, map[string]any{"id": "Customer", "name": "客户"}}})
	writePackJSON(t, filepath.Join(packDir, "ontology", "relations.json"), map[string]any{"relations": []any{map[string]any{"id": "HAS_CUSTOMER", "domain": "Contract", "range": "Customer", "name": "拥有客户"}}})
	writePackJSON(t, filepath.Join(packDir, "ontology", "metrics.json"), map[string]any{"metrics": []any{map[string]any{"id": "amount", "name": "金额"}}})
	writePackJSON(t, filepath.Join(packDir, "ontology", "analysis_specs.json"), map[string]any{"definitions": []any{map[string]any{"id": "review", "name": "合同评审"}}})
	writePackJSON(t, filepath.Join(packDir, "ontology", "journey_templates.json"), map[string]any{"templates": []any{map[string]any{"journey_type": "contract_review", "name": "合同评审 Journey"}}})
	writePackJSON(t, filepath.Join(packDir, "knowledge", "rules.json"), map[string]any{"rules": []any{map[string]any{"id": "R-1", "name": "金额校验"}}})

	db, err := sql.Open("sqlite", "file::memory:?cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	store := workspace.NewSQLiteStore(db)
	if err := store.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	workspaces := fdeworkspace.NewWorkspaceService(store)
	ws, err := workspaces.Create(context.Background(), "样例工程", "")
	if err != nil {
		t.Fatal(err)
	}
	service := NewFactoryPackImportService(workspaces, root)
	result, err := service.Import(context.Background(), ws.ID, FactoryPackImportRequest{PackID: "sample"})
	if err != nil {
		t.Fatal(err)
	}
	if result.CandidateCount != 7 || result.TestCaseCount != 1 || result.Counts["object"] != 2 || result.Counts["policy"] != 1 {
		t.Fatalf("unexpected import summary: %+v", result)
	}
	rows, err := workspaces.GetCognitions(context.Background(), ws.ID, "solution", "draft")
	if err != nil {
		t.Fatal(err)
	}
	var draft map[string]any
	for _, row := range rows {
		if row.Key == "primitive_draft" {
			if err := json.Unmarshal([]byte(row.Value), &draft); err != nil {
				t.Fatal(err)
			}
		}
	}
	items, ok := draft["candidates"].([]any)
	if !ok || len(items) != 7 {
		t.Fatalf("draft candidates = %#v", draft["candidates"])
	}
	first := items[0].(map[string]any)
	if first["state"] != "pending" || first["origin"] != "import" {
		t.Fatalf("imported candidate should remain pending: %#v", first)
	}
	var relationPayload map[string]any
	for _, item := range items {
		candidate := item.(map[string]any)
		if candidate["kind"] == "relation" {
			relationPayload = candidate["payload"].(map[string]any)
		}
	}
	if relationPayload["source_ref"] == nil || relationPayload["target_ref"] == nil {
		t.Fatalf("relation endpoint hints missing: %#v", relationPayload)
	}
	if _, err := service.Import(context.Background(), ws.ID, FactoryPackImportRequest{PackID: "sample"}); err == nil {
		t.Fatal("second import must protect existing draft")
	}
}

func writePackJSON(t *testing.T, path string, value map[string]any) {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}
