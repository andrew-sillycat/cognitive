package artifact

import (
	"encoding/json"
	"strings"
	"testing"

	"dintal.io/harvest/foundry/osdk"
)

func TestArtifacts(t *testing.T) {
	resolved := &osdk.ResolvedApplication{App: osdk.Application{ID: "APP", Domain: "sample", Package: "@test/sdk", Hash: "sha256:test", Actions: []string{"check"}}, Catalog: osdk.Catalog{
		Objects: []osdk.Object{{Key: "Asset", Properties: []osdk.Property{{Key: "price", Type: "long", Required: true}, {Key: "qty", Type: "integer", Required: true}, {Key: "ratio", Type: "double", Required: true}}}},
		Links:   []osdk.Link{{Key: "parent", Sources: []string{"Asset"}, Targets: []string{"Asset"}, Forward: "owns", Reverse: "ownedBy"}}, Interfaces: []osdk.Interface{{Key: "Holder"}},
		Functions: []osdk.Function{{API: "calc"}}, Rules: []osdk.Rule{{ID: "RULE"}}, Actions: []osdk.Action{{ID: "check"}},
	}}
	sdk := SDK(resolved)
	if sdk != SDK(resolved) || sdk.SHA256 != osdk.Digest(sdk.IndexTS) || strings.Count(sdk.IndexDTS, ": number; ") < 3 || strings.Contains(sdk.IndexDTS, "number | string") {
		t.Fatal(sdk.IndexDTS)
	}
	docs := Docs(resolved)
	categories := map[string]bool{}
	for _, op := range docs.Operations {
		categories[op.Category] = true
		if op.Curl == "" || op.TS == "" || op.Python == "" {
			t.Error(op.ID)
		}
	}
	if len(categories) != 7 || !strings.Contains(sdk.IndexTS, "queryObjectSet: objectSet") {
		t.Fatal(categories)
	}
	raw, _ := json.Marshal(OpenAPI(resolved))
	for _, term := range []string{"bearerAuth", "/objectSets/query", "/objects/Asset/{primaryKey}/links/ownedBy", "/queries/calc/execute", "/rules/RULE/evaluate", "/actions/check/apply"} {
		if !strings.Contains(string(raw), term) {
			t.Error(term)
		}
	}
}
