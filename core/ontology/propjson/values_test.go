package propjson

import (
	"encoding/json"
	"testing"
)

func TestNumericCompatibility(t *testing.T) {
	var v Values
	err := json.Unmarshal([]byte(`{"score":1,"coords":[1.25,2],"leases":[{"rent":{"currency":"CNY","amount_fen":9007199254740993}}]}`), &v)
	if err != nil {
		t.Fatal(err)
	}
	if v["score"] != float64(1) || v["coords"].([]any)[0] != 1.25 {
		t.Fatalf("non-money numbers changed: %#v", v)
	}
	rent := v["leases"].([]any)[0].(map[string]any)["rent"].(map[string]any)
	if rent["amount_fen"] != json.Number("9007199254740993") {
		t.Fatalf("lost precision: %#v", rent)
	}
}
