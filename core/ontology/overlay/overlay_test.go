package overlay_test

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/changeset"
	"github.com/andrew-sillycat/cognitive/core/ontology/overlay"
)

func TestFrozenBranches(t *testing.T) {
	scope := overlay.Binding{Tenant: "acme", DataTenant: "acme", Org: "sales", User: "a", CaseID: "dd1", ScopeDigest: "canvas1", ModelDigest: "pack1"}
	value := changeset.Target{Kind: changeset.Entity, ID: "asset", Property: "value_fen"}
	exposure := changeset.Target{Kind: changeset.Entity, ID: "facility", Property: "exposure_fen"}
	edge := changeset.Target{Kind: changeset.Relation, ID: "pledge"}
	data := overlay.State{
		Entities: map[string]overlay.Record{
			"asset":    {Type: "Asset", Properties: map[string]any{"value_fen": int64(6000000000)}},
			"facility": {Type: "Facility", Properties: map[string]any{"exposure_fen": int64(4500000000), "limit": int64(math.MaxInt64)}},
		},
		Relations: map[string]overlay.Record{"pledge": {Type: "mitigates", From: "asset", To: "facility", Properties: map[string]any{"share_bps": int64(8000)}}},
	}
	at := time.Now().UTC()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	base, err := overlay.Freeze(scope, at, data)
	must(err)
	raw, err := base.ExportBase(scope)
	must(err)
	file := filepath.Join(t.TempDir(), "baseline.json")
	must(os.WriteFile(file, raw, 0600))
	data.Entities["asset"].Properties["value_fen"] = int64(0)
	delete(data.Relations, "pledge")
	parent, err := base.Fork(scope, changeset.Edit{Target: value, Value: int64(4500000000)})
	must(err)
	child, err := parent.Fork(scope, changeset.Edit{Target: exposure, Value: int64(3150000000)})
	must(err)
	sibling, err := parent.Fork(scope, changeset.Edit{Target: edge})
	must(err)
	check := func(b *overlay.Branch, amount, loan int64, links int) {
		t.Helper()
		state, err := b.Read(scope)
		must(err)
		if state.Entities["asset"].Properties["value_fen"] != amount || state.Entities["facility"].Properties["exposure_fen"] != loan || len(state.Relations) != links || state.Entities["facility"].Properties["limit"] != int64(math.MaxInt64) {
			t.Fatalf("bad state %+v", state)
		}
		state.Entities["asset"].Properties["value_fen"] = "changed"
	}
	check(base, 6000000000, 4500000000, 1)
	check(parent, 4500000000, 4500000000, 1)
	check(child, 4500000000, 3150000000, 1)
	check(sibling, 4500000000, 4500000000, 0)
	selected, err := child.ReadSelected(scope, []string{"asset", "facility"}, []string{"asset"})
	must(err)
	if len(selected.Entities) != 1 || len(selected.Relations) != 0 || selected.Entities["asset"].Properties["value_fen"] != int64(4500000000) {
		t.Fatal(selected)
	}
	selected.Entities["asset"].Properties["value_fen"] = int64(0)
	if _, err := child.ReadSelected(scope, []string{"asset"}, nil); !errors.Is(err, overlay.ErrScope) {
		t.Fatal("incomplete authorization")
	}
	if empty, err := child.ReadSelected(scope, []string{"asset", "facility"}, []string{}); err != nil || len(empty.Entities) > 0 {
		t.Fatal(err)
	}
	got, err := child.Diff(scope)
	must(err)
	if !reflect.DeepEqual(got, []changeset.Delta{{Target: value, Before: int64(6000000000), After: int64(4500000000)}, {Target: exposure, Before: int64(4500000000), After: int64(3150000000)}}) {
		t.Fatal(got)
	}
	cancel, err := parent.Fork(scope, changeset.Edit{Target: value, Value: int64(6000000000)})
	must(err)
	if d, err := cancel.Diff(scope); err != nil || len(d) != 0 {
		t.Fatal(d, err)
	}
	saved, err := os.ReadFile(file)
	must(err)
	reopened, err := overlay.Restore(scope, base.ID(), saved)
	must(err)
	check(reopened, 6000000000, 4500000000, 1)
	saved[len(saved)/2] ^= 1
	if _, err := overlay.Restore(scope, base.ID(), saved); !errors.Is(err, overlay.ErrSnapshot) {
		t.Fatal(err)
	}
	otherUser, otherCase, otherModel := scope, scope, scope
	otherUser.User, otherCase.CaseID, otherModel.ModelDigest = "b", "dd2", "pack2"
	for _, other := range []overlay.Binding{otherUser, otherCase, otherModel} {
		if _, err := child.Diff(other); !errors.Is(err, overlay.ErrScope) {
			t.Fatal(err)
		}
		if _, err := base.Read(other); !errors.Is(err, overlay.ErrScope) {
			t.Fatal(err)
		}
		if _, err := base.ExportBase(other); !errors.Is(err, overlay.ErrScope) {
			t.Fatal(err)
		}
		if _, err := overlay.Restore(other, base.ID(), raw); !errors.Is(err, overlay.ErrScope) {
			t.Fatal(err)
		}
	}
	for _, bad := range []changeset.Edit{
		{Target: value, Value: "1"},
		{Target: changeset.Target{Kind: changeset.Entity, ID: "other", Property: "value"}, Value: int64(3)},
		{Target: changeset.Target{Kind: changeset.Relation, ID: "pledge", Property: "review_state"}, Value: "approved"},
		{Target: value, Value: map[string]any{}},
	} {
		if _, err := base.Fork(scope, bad); !errors.Is(err, overlay.ErrEdit) {
			t.Fatal(err)
		}
	}
	setShare := changeset.Edit{Target: changeset.Target{Kind: changeset.Relation, ID: "pledge", Property: "share_bps"}, Value: int64(5000)}
	remove := changeset.Edit{Target: edge}
	for _, edits := range [][]changeset.Edit{{remove, setShare}, {setShare, remove}, {setShare, setShare}} {
		if partial, err := base.Fork(scope, edits...); partial != nil || !errors.Is(err, overlay.ErrEdit) {
			t.Fatal("conflicting edits accepted", partial, err)
		}
	}
	check(base, 6000000000, 4500000000, 1)
	var wg sync.WaitGroup
	for i := range 32 {
		wg.Go(func() {
			local, err := parent.Fork(scope, changeset.Edit{Target: exposure, Value: int64(i)})
			if err != nil {
				t.Error(err)
				return
			}
			view, err := local.Read(scope)
			if err != nil || view.Entities["facility"].Properties["exposure_fen"] != int64(i) {
				t.Error(i, err)
			}
		})
	}
	wg.Wait()
	check(parent, 4500000000, 4500000000, 1)
}
