package e2e_test

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"dintal.io/harvest/foundry/factingestion"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/harvest/platform/transport"
	"dintal.io/ontology/loader"
)

func TestReadOnlyMoneyPreview(t *testing.T) {
	m, err := loader.LoadYAML("../reference-ontology/ontology.yaml")
	if err != nil {
		t.Fatal(err)
	}
	// No mapping service, proposal store or write gateway is available.
	handler := transport.NewHandler(transport.Deps{Snapshot: snapshot.NewLive(m)})
	preview := func(body string, status int) factingestion.MoneyPreview {
		t.Helper()
		rec := httptest.NewRecorder()
		req := httptest.NewRequest("POST", "/api/cognitive/model/Organization/mappings/preview", strings.NewReader(body))
		handler.ServeHTTP(rec, req)
		if rec.Code != status {
			t.Fatalf("expected %d, got %d: %s", status, rec.Code, rec.Body.String())
		}
		var result factingestion.MoneyPreview
		if status == 200 {
			if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
		}
		return result
	}
	const body = `{"domain":"reference","version":"1.0.0","property":"registered_capital","field_map":{"ccy":"registered_capital.currency","fen":"registered_capital.amount_fen"},"row":{"ccy":"CNY","fen":9007199254740993}}`
	good := preview(body, 200)
	if good.Value["amount_fen"] != "9007199254740993" || good.Value["currency"] != "CNY" || good.Errors == nil || len(good.Errors) > 0 {
		t.Fatal(good)
	}
	bad := preview(strings.Replace(body, `"ccy":"CNY",`, "", 1), 200)
	if bad.Value != nil || len(bad.Errors) != 1 || bad.Errors[0].Path != "registered_capital.currency" {
		t.Fatal(bad)
	}
	preview(strings.Replace(body, "1.0.0", "0.1.0", 1), 409)
	preview(strings.Replace(body, "registered_capital.currency", "other.currency", 1), 422)
	preview(strings.ReplaceAll(body, "registered_capital", "name"), 422)
	preview(body+body, 400)
}
