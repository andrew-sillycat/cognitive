package osdk

import "testing"

func TestFailClosedConditions(t *testing.T) {
	facts := map[string]any{"amount": float64(21), "flag": false, "kind": "industrial_plant"}
	for expression, want := range map[string]bool{"amount > 0": true, "amount <= 21": true, "amount == 20": false, "amount > 22": false, "kind == 'industrial_plant'": true, "!flag": true, "!missing": false, "missing != 1": false, "flag > 0": false, "amount > 0 || true": false, "!RULE_UNKNOWN": false, "amount != 'bad'": false, "amount / 0": false} {
		if got := condition(expression, facts); got != want {
			t.Errorf("%q = %v", expression, got)
		}
	}
	for _, bad := range []any{nil, 1, "true", map[string]any{"matched": "false"}, map[string]any{"other": true}} {
		if _, ok := boolean(bad); ok {
			t.Errorf("accepted non-verdict %v", bad)
		}
	}
	for _, want := range []bool{true, false} {
		for _, raw := range []any{want, map[string]any{"matched": want}} {
			if got, ok := boolean(raw); !ok || got != want {
				t.Errorf("%v: %v, %v", raw, got, ok)
			}
		}
	}
}
