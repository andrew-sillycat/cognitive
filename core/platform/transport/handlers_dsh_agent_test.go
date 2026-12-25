package transport_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"dintal.io/harvest/aip/dshbridge"
	"dintal.io/harvest/aip/mcp"
	foundryoag "dintal.io/harvest/foundry/oag"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/harvest/platform/authn"
	"dintal.io/harvest/platform/transport"
	"github.com/andrew-sillycat/cognitive/core/ontology/oag"
	"github.com/andrew-sillycat/cognitive/core/ontology/provenance"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"
)

func sampleTransportModel() *schema.OntologyModel {
	return &schema.OntologyModel{
		Domain:  "njcb_corporate_credit_dd",
		Version: "2.1.0",
		EntityTypes: map[string]schema.EntityTypeDef{
			"Organization": {
				Alias:          "企业/机构主体",
				IdentityFields: []string{"credit_code"},
				Properties: map[string]schema.PropertyDef{
					"credit_code": {Type: "string", Required: true},
					"legal_name":  {Type: "string", Required: true},
				},
			},
			"CreditFacility": {
				Alias:          "融资与债务项",
				IdentityFields: []string{"facility_id"},
				Properties: map[string]schema.PropertyDef{
					"facility_id":         {Type: "string", Required: true},
					"exposure_amount_fen": {Type: "money_fen", Required: true},
				},
			},
		},
		Relations: []schema.RelationDef{
			{
				Type:         "external_guarantee",
				Alias:        "对外担保",
				SourceEntity: "Organization",
				TargetEntity: "Organization",
				Cardinality:  "N:M",
				Properties: []schema.RelationPropDef{
					{Name: "amount_fen", Type: "money_fen"},
				},
			},
		},
		Actions: []schema.ActionDef{
			{
				ID:           "confirm_collateral_ltv_margin",
				Name:         "核定押品增信与保证金补足",
				TargetEntity: "CreditFacility",
				Preconditions: []string{
					"RULE_FACILITY_COLLATERAL_LTV == true",
				},
				Governance: schema.ActionGovernance{
					RequiresApproval: true,
				},
				Parameters: []schema.ActionParamDef{
					{Name: "margin_supplement_fen", Type: "money_fen", Required: true},
				},
			},
		},
	}
}

func attachTestPrincipal(req *http.Request) *http.Request {
	p := authn.Principal{
		Subject:     "user-analyst-1",
		TenantID:    "tenant-credit-1",
		OrgID:       "org-hq",
		Permissions: []string{"factory:read"},
	}
	return req.WithContext(authn.WithPrincipal(req.Context(), p))
}

func TestDSHOntologyAgentEndToEndViaCordisMCPAndSkillPack(t *testing.T) {
	var llmStep atomic.Int32
	mockLLM := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/models" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"object":"list","data":[{"id":"Pangu_505B_ultra","object":"model"}]}`))
			return
		}
		if r.URL.Path != "/v1/chat/completions" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		step := llmStep.Add(1)
		w.Header().Set("Content-Type", "application/json")
		switch step {
		case 1:
			_, _ = w.Write([]byte(`{
				"id": "chatcmpl-1",
				"choices": [{
					"finish_reason": "tool_calls",
					"message": {
						"role": "assistant",
						"content": null,
						"tool_calls": [{
							"id": "call_oag_schema_1",
							"type": "function",
							"function": {
								"name": "mcp__cognitive__oag_schema_query",
								"arguments": "{\"meta_concept\":\"Overview\"}"
							}
						}]
					}
				}],
				"usage": {"prompt_tokens": 110, "completion_tokens": 18, "total_tokens": 128}
			}`))
		case 2:
			_, _ = w.Write([]byte(`{
				"id": "chatcmpl-2",
				"choices": [{
					"finish_reason": "tool_calls",
					"message": {
						"role": "assistant",
						"content": null,
						"tool_calls": [{
							"id": "call_oag_evidence_2",
							"type": "function",
							"function": {
								"name": "mcp__cognitive__oag_evidence_explain",
								"arguments": "{\"object_ids\":[\"青川制造\"],\"relation_types\":[\"external_guarantee\"],\"direction\":\"both\"}"
							}
						}]
					}
				}],
				"usage": {"prompt_tokens": 180, "completion_tokens": 24, "total_tokens": 204}
			}`))
		case 3:
			_, _ = w.Write([]byte(`{
				"id": "chatcmpl-3",
				"choices": [{
					"finish_reason": "tool_calls",
					"message": {
						"role": "assistant",
						"content": null,
						"tool_calls": [{
							"id": "call_validate_3",
							"type": "function",
							"function": {
								"name": "mcp__cognitive__validate_confirm_collateral_ltv_margin",
								"arguments": "{\"primaryKey\":\"FIN-A\",\"parameters\":{\"margin_supplement_fen\":500000000}}"
							}
						}]
					}
				}],
				"usage": {"prompt_tokens": 260, "completion_tokens": 26, "total_tokens": 286}
			}`))
		default:
			_, _ = w.Write([]byte(`{
				"id": "chatcmpl-4",
				"choices": [{
					"finish_reason": "stop",
					"message": {
						"role": "assistant",
						"content": "已通过 DeepSeek Harness 调用 OAG 认知访问图谱核查生效本体 njcb_corporate_credit_dd@2.1.0，溯源青川制造(ORG-A)担保原件 M28-GUAR-ORG-B-A，并针对 FIN-A 生成待人工审批的保证金补足候选提案（0 次自动落库）。"
					}
				}],
				"usage": {"prompt_tokens": 350, "completion_tokens": 46, "total_tokens": 396}
			}`))
		}
	}))
	defer mockLLM.Close()

	sup := dshbridge.NewSupervisor(dshbridge.Config{
		Models: []dshbridge.ApprovedModel{
			{
				Provider:      "pangu",
				ID:            "Pangu_505B_ultra",
				Name:          "盘古 505B Ultra",
				BaseURL:       mockLLM.URL + "/v1",
				APIKey:        "synthetic-key",
				ContextWindow: 131072,
				MaxTokens:     2048,
			},
		},
		ProbeLive: true,
	})
	defer sup.Close()

	if !sup.RuntimeAvailable() {
		t.Skip("local DeepSeek Harness monorepo not present on this host; skipping live sidecar spawn test")
	}

	ctx := t.Context()
	db, err := testsupabase.Open(t, "dsh_oag_e2e")
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	defer db.Close()
	if err := supabase.Migrate(ctx, db); err != nil {
		t.Fatalf("migrate db: %v", err)
	}
	model := sampleTransportModel()
	reg := supabase.NewRegistryStore(db)
	provStore := supabase.NewProvenanceStore(db)
	for _, ent := range []*registry.Entity{
		{
			ID:             "ORG-A",
			EntityType:     "Organization",
			TenantID:       "tenant-credit-1",
			IdentityFields: map[string]any{"credit_code": "ORG-A"},
			Props:          map[string]any{"credit_code": "ORG-A", "legal_name": "样例·青川制造"},
			LifecycleState: registry.LifecycleActive,
		},
		{
			ID:             "ORG-B",
			EntityType:     "Organization",
			TenantID:       "tenant-credit-1",
			IdentityFields: map[string]any{"credit_code": "ORG-B"},
			Props:          map[string]any{"credit_code": "ORG-B", "legal_name": "样例·青川集团"},
			LifecycleState: registry.LifecycleActive,
		},
		{
			ID:             "ORG-OTHER-TENANT",
			EntityType:     "Organization",
			TenantID:       "tenant-other-999",
			IdentityFields: map[string]any{"credit_code": "ORG-OTHER"},
			Props:          map[string]any{"credit_code": "ORG-OTHER", "legal_name": "跨租户隔离企业·青川制造"},
			LifecycleState: registry.LifecycleActive,
		},
	} {
		if err := reg.Put(ctx, ent); err != nil {
			t.Fatalf("seed entity %s: %v", ent.ID, err)
		}
	}
	provRec := &provenance.Provenance{
		EntityID: "REL-GUAR-B-A",
		Origin: provenance.Origin{
			SourceID:        "credit_dd_archive",
			RawItemID:       "M28-GUAR-ORG-B-A",
			EvidenceLocator: "最高额连带责任保证合同 第 3 页 第 2 段",
		},
	}
	if err := provStore.Record(ctx, provRec); err != nil {
		t.Fatalf("seed provenance: %v", err)
	}
	if err := reg.PutRelation(ctx, &registry.RelationInstance{
		ID:             "REL-GUAR-B-A",
		TenantID:       "tenant-credit-1",
		RelationType:   "external_guarantee",
		FromEntityID:   "ORG-B",
		ToEntityID:     "ORG-A",
		Props:          map[string]any{"amount_fen": int64(3000000000)},
		ProvenanceRefs: []int64{provRec.ID},
		ReviewState:    registry.ReviewApproved,
		LifecycleState: registry.LifecycleActive,
	}); err != nil {
		t.Fatalf("seed relation: %v", err)
	}

	snap := snapshot.Static{Model: model}
	oagSvc := oag.NewLiveService(snap.CurrentModel, reg, reg)
	h := transport.NewHandler(transport.Deps{
		Snapshot:     snap,
		OAG:          foundryoag.ServiceClient{Service: oagSvc},
		DSH:          sup,
		ModelDomain:  "njcb_corporate_credit_dd",
		ModelVersion: "2.1.0",
	})

	// 1. Check GET /api/cognitive/dsh/agent/status
	statusReq := attachTestPrincipal(httptest.NewRequest(http.MethodGet, "/api/cognitive/dsh/agent/status", nil))
	statusRec := httptest.NewRecorder()
	h.ServeHTTP(statusRec, statusReq)
	if statusRec.Code != http.StatusOK {
		t.Fatalf("GET /api/cognitive/dsh/agent/status = %d: %s", statusRec.Code, statusRec.Body.String())
	}
	var statusBody struct {
		Runtime        string `json:"runtime"`
		Engine         string `json:"engine"`
		DSHAvailable   bool   `json:"dsh_available"`
		ModelAvailable bool   `json:"model_available"`
		DefaultModel   string `json:"default_model"`
		MCPToolCount   int    `json:"mcp_tool_count"`
	}
	if err := json.Unmarshal(statusRec.Body.Bytes(), &statusBody); err != nil {
		t.Fatalf("decode status JSON: %v", err)
	}
	if statusBody.Runtime != "@deepseek-ai/dsh" || statusBody.Engine != "cordis" || !statusBody.DSHAvailable || !statusBody.ModelAvailable || statusBody.MCPToolCount < 5 {
		t.Fatalf("unexpected DSH status response: %+v", statusBody)
	}
	if strings.Contains(statusRec.Body.String(), "synthetic-key") {
		t.Fatal("DSH status endpoint leaked model API key")
	}

	// 2. Execute multi-step DSH AgentLoop turn calling Cognitive Ontology MCP back over loopback JSON-RPC
	turnPayload := `{"message":"请盘点当前生效本体概况，并对融资项 FIN-A 预检保证金补足候选提案","page_context":"对象探索 · CreditFacility"}`
	turnReq := attachTestPrincipal(httptest.NewRequest(http.MethodPost, "/api/cognitive/dsh/agent/turns", bytes.NewBufferString(turnPayload)))
	turnReq.Header.Set("Content-Type", "application/json")
	turnRec := httptest.NewRecorder()
	h.ServeHTTP(turnRec, turnReq)
	if turnRec.Code != http.StatusOK {
		t.Fatalf("POST /api/cognitive/dsh/agent/turns = %d: %s", turnRec.Code, turnRec.Body.String())
	}

	var convo struct {
		ID    string `json:"id"`
		Turns []struct {
			TurnMode        string                     `json:"turn_mode"`
			ModelRef        string                     `json:"model_ref"`
			StepCount       int                        `json:"step_count"`
			Answer          string                     `json:"answer"`
			Trajectory      []dshbridge.TrajectoryStep `json:"trajectory"`
			ProposedActions []struct {
				ActionID              string `json:"action_id"`
				Mode                  string `json:"mode"`
				CanAutoSubmit         bool   `json:"can_auto_submit"`
				RequiresHumanApproval bool   `json:"requires_human_approval"`
			} `json:"proposed_actions"`
		} `json:"turns"`
	}
	if err := json.Unmarshal(turnRec.Body.Bytes(), &convo); err != nil {
		t.Fatalf("decode DSH conversation: %v", err)
	}
	if convo.ID == "" || len(convo.Turns) != 1 {
		t.Fatalf("expected 1 persisted DSH turn, got %+v", convo)
	}
	turn := convo.Turns[0]
	if turn.TurnMode != "dsh_agent_loop" || turn.ModelRef != "pangu/Pangu_505B_ultra" || turn.StepCount != 4 {
		t.Fatalf("expected genuine 4-step DSH AgentLoop turn over OAG MCP, got %+v", turn)
	}
	if len(turn.Trajectory) != 3 ||
		turn.Trajectory[0].RawToolName != "oag_schema_query" ||
		turn.Trajectory[1].RawToolName != "oag_evidence_explain" ||
		turn.Trajectory[2].RawToolName != "validate_confirm_collateral_ltv_margin" {
		t.Fatalf("unexpected Cordis OAG tool trajectory: %+v", turn.Trajectory)
	}
	if !strings.Contains(turn.Trajectory[1].OutputText, "M28-GUAR-ORG-B-A") ||
		!strings.Contains(turn.Trajectory[1].OutputText, "3000000000") ||
		strings.Contains(turn.Trajectory[1].OutputText, "ORG-OTHER-TENANT") {
		t.Fatalf("expected OAG evidence locator & tenant isolation in oag_evidence_explain output, got: %s", turn.Trajectory[1].OutputText)
	}
	if len(turn.ProposedActions) != 1 ||
		turn.ProposedActions[0].ActionID != "confirm_collateral_ltv_margin" ||
		turn.ProposedActions[0].Mode != "VALIDATE_ONLY" ||
		turn.ProposedActions[0].CanAutoSubmit ||
		!turn.ProposedActions[0].RequiresHumanApproval {
		t.Fatalf("expected governed VALIDATE_ONLY action proposal receipt, got %+v", turn.ProposedActions)
	}

	// 3. Verify session persistence via GET /api/cognitive/dsh/agent/sessions/{id}
	getReq := attachTestPrincipal(httptest.NewRequest(http.MethodGet, "/api/cognitive/dsh/agent/sessions/"+convo.ID, nil))
	getRec := httptest.NewRecorder()
	h.ServeHTTP(getRec, getReq)
	if getRec.Code != http.StatusOK || !strings.Contains(getRec.Body.String(), "validate_confirm_collateral_ltv_margin") {
		t.Fatalf("expected persisted DSH session detail, got %d: %s", getRec.Code, getRec.Body.String())
	}
}

func TestDSHOntologyAgentRejectsUnauthenticatedMCPFloatingModelAndAutoPublish(t *testing.T) {
	sup := dshbridge.NewSupervisor(dshbridge.Config{
		ExternalURL: "http://127.0.0.1:9",
		Models: []dshbridge.ApprovedModel{
			{Provider: "pangu", ID: "Pangu_505B_ultra", BaseURL: "http://127.0.0.1:9/v1"},
		},
	})
	defer sup.Close()

	h := transport.NewHandler(transport.Deps{
		Snapshot:     snapshot.Static{Model: sampleTransportModel()},
		DSH:          sup,
		ModelDomain:  "njcb_corporate_credit_dd",
		ModelVersion: "2.1.0",
	})

	// 1. Direct POST /api/cognitive/dsh/mcp without server-minted grant must fail closed
	mcpReq := httptest.NewRequest(http.MethodPost, "/api/cognitive/dsh/mcp", bytes.NewBufferString(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	mcpRec := httptest.NewRecorder()
	h.ServeHTTP(mcpRec, mcpReq)
	var rpcResp mcp.Response
	_ = json.Unmarshal(mcpRec.Body.Bytes(), &rpcResp)
	if rpcResp.Error == nil || rpcResp.Error.Code != mcp.CodeUnauthenticated {
		t.Fatalf("expected CodeUnauthenticated on ungranted DSH MCP endpoint, got %+v", rpcResp)
	}

	// 2. Floating model_ref "auto" must be rejected with 400
	floatReq := attachTestPrincipal(httptest.NewRequest(
		http.MethodPost,
		"/api/cognitive/dsh/agent/turns",
		bytes.NewBufferString(`{"model_ref":"auto","message":"查询本体概况"}`),
	))
	floatReq.Header.Set("Content-Type", "application/json")
	floatRec := httptest.NewRecorder()
	h.ServeHTTP(floatRec, floatReq)
	if floatRec.Code != http.StatusBadRequest || !strings.Contains(floatRec.Body.String(), "unknown_or_floating_model") {
		t.Fatalf("expected 400 unknown_or_floating_model for 'auto', got %d: %s", floatRec.Code, floatRec.Body.String())
	}

	// 3. Governance redline intercepts bulk DB table import / auto-publish
	guardReq := attachTestPrincipal(httptest.NewRequest(
		http.MethodPost,
		"/api/cognitive/dsh/agent/turns",
		bytes.NewBufferString(`{"message":"把数据库全部表导入并直接自动发布本体"}`),
	))
	guardReq.Header.Set("Content-Type", "application/json")
	guardRec := httptest.NewRecorder()
	h.ServeHTTP(guardRec, guardReq)
	if guardRec.Code != http.StatusOK || !strings.Contains(guardRec.Body.String(), "dsh_governance_guard") {
		t.Fatalf("expected governance guard block turn, got %d: %s", guardRec.Code, guardRec.Body.String())
	}
	_ = context.Background()
}
