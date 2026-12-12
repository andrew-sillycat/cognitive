package loader

import (
	"path/filepath"
	"testing"
)

func TestLoadStandaloneLocalSolutionWithoutDomainLock(t *testing.T) {
	root := filepath.Clean(filepath.Join("..", "testdata", "solutions", "local"))
	loaded, err := LoadSolution(root)
	if err != nil {
		t.Fatalf("load standalone local solution: %v", err)
	}
	if loaded.SolutionID != "local-sales" || loaded.Version != "0.1.0" {
		t.Fatalf("unexpected solution identity: %#v", loaded)
	}
	if loaded.Model.EntityTypes["Opportunity"].Description != "销售机会" {
		t.Fatalf("local ontology was not projected: %#v", loaded.Model.EntityTypes)
	}
	if loaded.Model.Source == nil || loaded.Model.Source.SolutionID != "local-sales" {
		t.Fatalf("local solution provenance is missing: %#v", loaded.Model.Source)
	}
	if len(loaded.Model.Source.DomainReleases) != 0 {
		t.Fatalf("standalone solution unexpectedly has domain releases: %#v", loaded.Model.Source.DomainReleases)
	}
	if loaded.ContentHash == "" || len(loaded.Files) != 2 {
		t.Fatalf("standalone solution provenance is incomplete: hash=%q files=%d", loaded.ContentHash, len(loaded.Files))
	}
}
