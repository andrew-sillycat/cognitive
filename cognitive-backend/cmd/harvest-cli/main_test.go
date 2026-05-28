package main

import (
	"testing"
)

func TestSetupRegistersRefinementTools(t *testing.T) {
	_, _, _, _, _, registry := setup()
	if registry.tools["harvest.refinement.create_draft"] == nil {
		t.Fatal("create draft tool not registered")
	}
	if registry.tools["harvest.refinement.get_flow"] == nil {
		t.Fatal("get flow tool not registered")
	}
}
