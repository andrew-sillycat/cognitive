package factingestion

import (
	"encoding/json"
	"testing"

	"dintal.io/ontology/schema"
)

func TestMoneyPreview(t *testing.T) {
	const key = "registered_capital"
	b := schema.SourceMappingDef{FieldMap: map[string]string{"ccy": key + ".currency", "fen": key + ".amount_fen", "name": "name"}}
	row := map[string]any{"ccy": "CNY", "fen": json.Number("9007199254740993")}
	preview := func() MoneyPreview { return PreviewMoney(key, b, row) }
	if p := preview(); len(p.Errors) != 0 || p.Value["amount_fen"] != "9007199254740993" || p.Value["currency"] != "CNY" {
		t.Fatal(p)
	}
	delete(row, "ccy")
	if p := preview(); p.Value != nil || len(p.Errors) != 1 || p.Errors[0].Path != key+".currency" || p.Errors[0].Code != "STRUCT_REQUIRED" {
		t.Fatal(p)
	}
	row["ccy"] = "CNY"
	row["fen"] = int64(0)
	if p := preview(); p.Value["amount_fen"] != "0" {
		t.Fatal(p)
	}
	for _, bad := range []any{nil, "1.2", 1.0, "1e3", "9223372036854775808", true} {
		row["fen"] = bad
		if p := preview(); p.Value != nil || len(p.Errors) != 1 || p.Errors[0].Path != key+".amount_fen" {
			t.Fatal(bad, p)
		}
	}
	row["fen"] = "5000000000"
	for _, target := range []string{key, key + ".currency", key + ".extra"} {
		b.FieldMap["other"] = target
		if p := preview(); p.Value != nil || len(p.Errors) == 0 {
			t.Fatal(target, p)
		}
	}
}
