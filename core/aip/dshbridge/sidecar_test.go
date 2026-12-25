package dshbridge_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"dintal.io/harvest/aip/dshbridge"
)

func TestSupervisorFiltersFloatingModelsAndDispatchesAuthenticatedTurn(t *testing.T) {
	const secret = "test-bridge-secret-123"
	mockDSH := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-DSH-Bridge-Secret") != secret {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.URL.Path == "/v1/turns" && r.Method == http.MethodPost {
			var in dshbridge.TurnRequest
			if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
				t.Fatalf("decode TurnRequest: %v", err)
			}
			_ = json.NewEncoder(w).Encode(dshbridge.TurnResult{
				SessionID:        in.SessionID,
				Runtime:          "@deepseek-ai/dsh",
				Engine:           "cordis",
				Provider:         in.Provider,
				Model:            in.Model,
				TurnEndKind:      "completed",
				Answer:           "已通过本体 MCP 工具完成核查",
				StepCount:        2,
				MountedMCPTools:  []string{"mcp__cognitive__query_guarantee_review"},
				DiscoveredSkills: []string{"skill-guarantee-review"},
				ActivatedSkills:  []string{"skill-guarantee-review"},
				Trajectory: []dshbridge.TrajectoryStep{
					{
						Step:          1,
						CallID:        "c1",
						DSHToolName:   "mcp__cognitive__query_guarantee_review",
						RawToolName:   "query_guarantee_review",
						Kind:          "mcp",
						ArgumentsJSON: `{"subject_id":"ORG-A"}`,
						OutputText:    `{"decision_code":"review"}`,
						DurationMS:    12,
					},
				},
			})
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer mockDSH.Close()

	sup := dshbridge.NewSupervisor(dshbridge.Config{
		ExternalURL: mockDSH.URL,
		Secret:      secret,
		Models: []dshbridge.ApprovedModel{
			{Provider: "pangu", ID: "auto", BaseURL: "http://127.0.0.1:8787/v1"},
			{Provider: "pangu", ID: "latest", BaseURL: "http://127.0.0.1:8787/v1"},
			{Provider: "pangu", ID: "Pangu_505B_ultra", Name: "盘古 505B Ultra", BaseURL: "http://127.0.0.1:8787/v1", APIKey: "do-not-expose"},
		},
	})
	defer sup.Close()

	models := sup.PublicModels()
	if len(models) != 1 || models[0].ID != "Pangu_505B_ultra" {
		t.Fatalf("expected floating models auto/latest to be filtered out, got %+v", models)
	}
	rawPublic, _ := json.Marshal(models)
	if string(rawPublic) == "" || json.Valid(rawPublic) && bytesContains(rawPublic, "do-not-expose") {
		t.Fatalf("PublicModels leaked API key: %s", string(rawPublic))
	}
	if _, ok := sup.ResolveModel("auto"); ok {
		t.Fatal("ResolveModel must reject floating alias 'auto'")
	}
	resolved, ok := sup.ResolveModel("pangu/Pangu_505B_ultra")
	if !ok || resolved.ID != "Pangu_505B_ultra" {
		t.Fatalf("expected ResolveModel to match pangu/Pangu_505B_ultra, got %+v", resolved)
	}

	res, err := sup.RunTurn(context.Background(), dshbridge.TurnRequest{
		SessionID:      "sess-1",
		Provider:       resolved.Provider,
		Model:          resolved.ID,
		MCPEndpointURL: "http://127.0.0.1:9999/mcp",
		MCPBearerToken: "ephemeral-grant",
		Message:        "核查青川制造关联担保",
	})
	if err != nil {
		t.Fatalf("RunTurn failed: %v", err)
	}
	if res.Runtime != "@deepseek-ai/dsh" || len(res.Trajectory) != 1 || res.Trajectory[0].RawToolName != "query_guarantee_review" {
		t.Fatalf("unexpected TurnResult: %+v", res)
	}
}

func bytesContains(b []byte, sub string) bool {
	for i := 0; i+len(sub) <= len(b); i++ {
		if string(b[i:i+len(sub)]) == sub {
			return true
		}
	}
	return false
}
