package transport

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	aiplogic "dintal.io/harvest/aip/logic"
	"dintal.io/harvest/foundry/catalog"
	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func TestRuleShelfHandlerReturnsServerPaginatedContract(t *testing.T) {
	model := &schema.OntologyModel{
		Version: "1.0.0", Domain: "solution", EntityTypes: map[string]schema.EntityTypeDef{"fact": {}},
		Source: &schema.ModelSourceDef{
			Kind: "solution", SolutionID: "s1", SolutionVersion: "1.0.0",
			DomainReleases: []schema.DomainReleaseDef{{
				Ref: "domain://d", Domain: "d", Version: "2.0.0", Contract: "public",
				Exports: schema.DomainExportsDef{Logic: []string{"l1", "l2"}},
			}},
		},
		Logic: []schema.LogicDef{
			{ID: "l1", Name: "Alpha", Version: "1.0.0", Intent: "first", LogicType: "calculation", AppliesTo: "fact", Resolution: schema.ResolutionDef{Kind: schema.ResolutionDeterministic}, Expression: "a + 1", Scope: &schema.LogicScopeDef{Domain: "d"}},
			{ID: "l2", Name: "Beta", Version: "1.0.0", Intent: "second", LogicType: "calculation", AppliesTo: "fact", Resolution: schema.ResolutionDef{Kind: schema.ResolutionDeterministic}, Expression: "a + 2", Scope: &schema.LogicScopeDef{Domain: "d"}},
		},
	}
	handler := NewHandler(Deps{RuleShelf: catalog.NewRuleShelfService(snapshot.Static{Model: model})})
	request := httptest.NewRequest(http.MethodGet, "/api/cognitive/rule-shelf?type=logic&page=2&page_size=10", nil)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", recorder.Code, recorder.Body.String())
	}
	var response catalog.RuleShelfResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if response.Total != 2 || response.Page != 2 || response.PageSize != 10 || len(response.Items) != 0 {
		t.Fatalf("unexpected page contract: %#v", response)
	}
}

func TestLogicDryRunHandlerReturnsBadRequestForMissingTypedInput(t *testing.T) {
	model := &schema.OntologyModel{
		Version: "1.0.0", Domain: "solution", EntityTypes: map[string]schema.EntityTypeDef{"fact": {}},
		Logic: []schema.LogicDef{{
			ID: "growth", Name: "Growth", Intent: "calculate growth", LogicType: "calculation", AppliesTo: "fact",
			Resolution: schema.ResolutionDef{Kind: schema.ResolutionDeterministic}, Expression: "current - baseline",
			Inputs: []schema.LogicPortDef{{Name: "current", Type: "number", Required: true}, {Name: "baseline", Type: "number", Required: true}},
		}},
	}
	handler := NewHandler(Deps{LogicDryRun: aiplogic.NewLogicDryRunService(snapshot.Static{Model: model}, nil)})
	request := httptest.NewRequest(http.MethodPost, "/api/cognitive/logic/growth/dry-run", strings.NewReader(`{"context":{"current":"10"}}`))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusBadRequest || !strings.Contains(recorder.Body.String(), "baseline") {
		t.Fatalf("status = %d body=%s", recorder.Code, recorder.Body.String())
	}
}
