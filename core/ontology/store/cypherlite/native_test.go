package cypherlite

import (
	"path/filepath"
	"testing"
)

func TestNativeTextAndReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "proof.cyl")
	db, err := OpenCylDB(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, value := range []string{"厂房·甲", ""} {
		if _, _, err := db.Exec("CREATE (:Proof {label: $label})", map[string]any{"label": value}); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := db.Exec("CREATE (:Proof {label: $label})", map[string]any{"label": "A\x00B"}); err == nil {
		t.Fatal("accepted nul in C parameter")
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := OpenCylDB(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	rows, _, err := reopened.Exec("MATCH (p:Proof) RETURN p.label AS label", nil)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[any]bool{}
	for _, r := range rows {
		seen[r["label"]] = true
	}
	if len(rows) != 2 || !seen["厂房·甲"] || !seen[""] {
		t.Fatalf("native text: %#v", rows)
	}
}
