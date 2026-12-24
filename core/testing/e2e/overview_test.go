package e2e_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/harvest/platform/transport"
	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
	"github.com/andrew-sillycat/cognitive/core/ontology/operational"
)

func TestReferenceOverviewHTTP(t *testing.T) {
	m, err := loader.LoadYAML("../reference-ontology/ontology.yaml")
	if err != nil {
		t.Fatal(err)
	}
	snap := snapshot.NewLive(m)
	srv := httptest.NewServer(transport.NewHandler(transport.Deps{Snapshot: snap, Operational: operational.NewCoordinator(snap, operational.NewMemoryStore(), nil)}))
	defer srv.Close()
	resp, err := srv.Client().Get(srv.URL + "/api/operational/overview")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatal(resp.Status)
	}
	var out struct {
		Domain   string
		Entities []struct {
			Name   string
			Fields []string `json:"property_names"`
		} `json:"entity_types"`
		Types []struct {
			Name    string
			Builtin bool
			Fields  []string `json:"field_names"`
		} `json:"struct_types"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	var org, money, lease bool
	for _, e := range out.Entities {
		if e.Name == "Organization" {
			org = slices.Contains(e.Fields, "registered_capital")
		}
	}
	for _, s := range out.Types {
		switch s.Name {
		case "Money":
			money = s.Builtin && slices.Contains(s.Fields, "amount_fen") && slices.Contains(s.Fields, "currency")
		case "LeaseInfo":
			lease = !s.Builtin && slices.Contains(s.Fields, "term")
		}
	}
	if out.Domain != "reference" || !org || !money || !lease {
		t.Fatalf("unexpected overview: %+v", out)
	}
}
