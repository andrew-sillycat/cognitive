package ontologydesign

import (
	"reflect"
	"testing"

	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestStructDraftLifecycle(t *testing.T) {
	m := exampleModel()
	s := openStore(t, ":memory:", snapshot.NewLive(m))
	start := read(t, s, "a")
	builtins := len(schema.BuiltinStructTypes())
	if len(start.Structs) != builtins || !start.Structs[0].Builtin || start.Dirty {
		t.Fatalf("invalid builtin projection: %+v", start)
	}
	key := StructField{Key: "is_leased", Type: "bool", Required: true}
	create := Change{Action: "create", Kind: "struct", Key: "LeaseInfo", Label: "租约", Fields: []StructField{key}}
	for _, action := range []string{"create", "update", "delete"} {
		reject(t, s, start, Change{Action: action, Kind: "struct", Key: "Money", Label: "金额", Fields: create.Fields}, ErrInvalid)
	}
	reject(t, s, start, Change{Action: "create", Kind: "struct", Key: "Empty", Label: "空"}, ErrInvalid)
	reject(t, s, start, Change{Action: "create", Kind: "struct", Key: "Duplicate", Label: "重复", Fields: []StructField{key, key}}, ErrInvalid)
	d := change(t, s, start, create)
	reject(t, s, start, create, ErrConflict)
	if !d.Dirty || !d.Structs[0].Changed || d.Structs[0].Builtin || d.Structs[0].Key != "LeaseInfo" || !reflect.DeepEqual(start, read(t, s, "b")) {
		t.Fatal("wrong struct projection or tenant leak")
	}
	update := Change{Action: "update", Kind: "struct", Key: "LeaseInfo", Label: "租约明细", Fields: []StructField{key, {Key: "term", Type: "struct", StructRef: "DateRange"}}}
	d = change(t, s, d, update)
	prop := Change{Action: "create", Kind: "property", Owner: "Company", Key: "lease_info", Label: "租约信息", Type: "struct", StructRef: "LeaseInfo"}
	invalid := prop
	invalid.StructRef = "Ghost"
	reject(t, s, d, invalid, ErrInvalid)
	invalid.Type = "string"
	reject(t, s, d, invalid, ErrInvalid)
	d = change(t, s, d, prop)
	if !reflect.DeepEqual(d.Structs[0].References, []string{"对象 Company.lease_info"}) {
		t.Fatal("reference not surfaced")
	}
	remove := Change{Action: "delete", Kind: "struct", Key: "LeaseInfo"}
	reject(t, s, d, remove, ErrInvalid)
	for _, fields := range [][]StructField{
		{key}, {key, {Key: "term", Type: "string"}}, {key, {Key: "term", Type: "struct", StructRef: "Money"}},
		{key, update.Fields[1], {Key: "rent", Type: "money_fen", Required: true}},
	} {
		bad := update
		bad.Fields = fields
		reject(t, s, d, bad, ErrInvalid)
	}
	update.Fields = append(update.Fields, StructField{Key: "rent", Type: "money_fen", Description: "租金"})
	d = change(t, s, d, update)
	yaml, err := s.Export(t.Context(), "a", d.Base, d.Revision)
	if err != nil {
		t.Fatal(err)
	}
	exported, err := loader.Parse(yaml)
	if err != nil {
		t.Fatal(err)
	}
	if exported.StructTypes["LeaseInfo"].Fields["term"].StructRef != "DateRange" || exported.EntityTypes["Company"].Properties["lease_info"].StructRef != "LeaseInfo" || len(exported.StructTypes) != 1 || len(m.StructTypes) > 0 {
		t.Fatal("bad export or mutated published model")
	}
	d = change(t, s, d, Change{Action: "delete", Kind: "property", Owner: "Company", Key: "lease_info"})
	d = change(t, s, d, remove)
	if d.Dirty || len(d.Structs) != builtins {
		t.Fatalf("dirty after undo: %+v", d)
	}
}

func TestNestedStructReferencesAndCycles(t *testing.T) {
	m := exampleModel()
	m.StructTypes = map[string]schema.StructTypeDef{"Inner": {Alias: "内层", Fields: map[string]schema.StructFieldDef{"value": {Type: "string"}}}}
	s := openStore(t, ":memory:", snapshot.NewLive(m))
	d := read(t, s, "a")
	d = change(t, s, d, Change{Action: "create", Kind: "struct", Key: "Outer", Label: "外层", Fields: []StructField{{Key: "list", Type: "struct[]", StructRef: "Inner"}}})
	reject(t, s, d, Change{Action: "delete", Kind: "struct", Key: "Inner"}, ErrInvalid)
	reject(t, s, d, Change{Action: "update", Kind: "struct", Key: "Inner", Label: "内层", Fields: []StructField{{Key: "value", Type: "string"}, {Key: "loop", Type: "struct", StructRef: "Outer"}}}, ErrInvalid)
	d = change(t, s, d, Change{Action: "delete", Kind: "struct", Key: "Outer"})
	d = change(t, s, d, Change{Action: "delete", Kind: "struct", Key: "Inner"})
	if !d.Dirty || !reflect.DeepEqual(d.RemovedStructs, []string{"Inner"}) {
		t.Fatal("definition not removed")
	}
	d = change(t, s, d, Change{Action: "reset"})
	if d.Dirty || d.Structs[0].Key != "Inner" {
		t.Fatal("did not restore baseline")
	}
}
