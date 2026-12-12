package operational_test

import (
	"testing"

	"dintal.io/ontology/operational"
)

func TestProposalSnapshotOwnsNestedValues(t *testing.T) {
	ctx := t.Context()
	store := operational.NewMemoryStore()
	if err := store.InsertCase(ctx, &operational.DDCase{ID: "case", TenantID: "tenant"}); err != nil {
		t.Fatal(err)
	}
	rent := map[string]any{"currency": "CNY", "amount_fen": int64(9007199254740993)}
	leases := []any{map[string]any{"rent": rent}}
	proposal := &operational.ChangeProposal{TenantID: "tenant", CaseID: "case", ID: "proposal", PatchProps: map[string]any{"leases": leases}}
	if err := store.InsertProposal(ctx, proposal); err != nil {
		t.Fatal(err)
	}
	rent["amount_fen"] = int64(0)
	leases[0] = nil
	for i := 0; i < 2; i++ {
		p, err := store.GetProposal(ctx, "tenant", "proposal")
		if err != nil || p == nil {
			t.Fatalf("get proposal: %v", err)
		}
		item, ok := p.PatchProps["leases"].([]any)[0].(map[string]any)
		if !ok {
			t.Fatal("stored element mutated")
		}
		stored := item["rent"].(map[string]any)
		if stored["amount_fen"] != int64(9007199254740993) {
			t.Fatalf("stored rent changed: %v", stored)
		}
		stored["amount_fen"] = int64(1)
	}
}
