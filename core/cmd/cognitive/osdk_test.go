package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"

	"dintal.io/harvest/aip/logicruntime"
	runtime "dintal.io/harvest/aip/osdk"
	"dintal.io/harvest/foundry/functions"
	"dintal.io/harvest/foundry/groups"
	"dintal.io/harvest/foundry/instances"
	"dintal.io/harvest/foundry/logicassets"
	"dintal.io/harvest/foundry/osdk"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/harvest/platform/transport"
	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
	"github.com/andrew-sillycat/cognitive/core/ontology/operational"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase"
)

func TestOSDKRouting(t *testing.T) {
	handler := splitOSDK(http.HandlerFunc(func(writer http.ResponseWriter, req *http.Request) { writer.WriteHeader(418) }), http.HandlerFunc(func(writer http.ResponseWriter, req *http.Request) { writer.WriteHeader(401) }))
	for path, want := range map[string]int{"//api/osdk/v2/apps/a/mcp": 401, "/api/osdk/./v2/metadata": 401, "/api/osdk/v2/": 401, "/api/cognitive/osdk/apps": 418, "/mcp": 418, "/api/osdk/v20/": 418} {
		writer := httptest.NewRecorder()
		handler.ServeHTTP(writer, httptest.NewRequest("GET", path, nil))
		if writer.Code != want {
			t.Errorf("%s: %d", path, writer.Code)
		}
	}
}

func TestOSDKCredit(t *testing.T) {
	ctx := t.Context()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.CommandContext(ctx, "go", "run", "./scripts/testdata/credit")
	cmd.Dir = "../.."
	dsn := testsupabase.DSN(t, "credit")
	cmd.Env = append(os.Environ(), "TMPDIR="+t.TempDir(), "COGNITIVE_FIXTURE_DB_URL="+dsn)
	cmd.Stderr = os.Stderr
	raw, err := cmd.Output()
	must(err)
	dir := strings.TrimSpace(string(raw))
	model, err := loader.LoadYAML(filepath.Join(dir, "ontology.yaml"))
	must(err)
	snap := snapshot.NewLive(model)
	db, err := supabase.Open(ctx, dsn)
	must(err)
	defer db.Close()
	sql := sqlutil.Wrap(db)
	fn, err := functions.NewService(ctx, db, snap)
	must(err)
	rules, err := logicassets.NewStore(ctx, db)
	must(err)
	store, err := osdk.NewStore(ctx, db, snap, fn, rules)
	must(err)
	logic := &logicruntime.Runtime{Store: rules}
	ops := operational.NewCoordinator(snap, operational.NewSQLStore(db), nil)
	service := runtime.New(store, instances.NewScopedReader(db), logic, ops)
	control := transport.NewHandler(transport.Deps{OSDK: service, OSDKDemoTenant: "synthetic-credit", LocalBrowserDemo: true})
	handler := splitOSDK(control, transport.NewOSDKHandler(service))
	const apps = "/api/cognitive/osdk/apps"
	const appID = "APP_CREDIT_DD_OSDK"
	const appPath = apps + "/" + appID
	const root = "/api/osdk/v2/ontologies/njcb_corporate_credit_dd"
	const mcp = "/api/osdk/v2/apps/" + appID + "/mcp"
	const orgs = root + "/objects/Organization"
	const action = root + "/actions/confirm_collateral_ltv_margin/apply"
	const ruleID = "RULE_FACILITY_COLLATERAL_LTV"
	const runRule = root + "/rules/" + ruleID + "/evaluate"
	const initRPC = `{"jsonrpc":"2.0","method":"initialize","id":1}`
	const params = `{"supplement_margin_bps":2500,"adjusted_exposure_fen":4000000000}`
	const inputs = `{"exposure_amount_fen":4500000000,"appraised_value_fen":6000000000,"lien_rank":1}`
	const validate = `{"mode":"VALIDATE_ONLY","target":{"primaryKey":"FIN-A"},"parameters":` + params + `}`
	execute := strings.Replace(validate, "VALIDATE_ONLY", "VALIDATE_AND_EXECUTE", 1)
	request := func(method, path, token, body, key string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		if key != "" {
			req.Header.Set("Idempotency-Key", key)
		}
		writer := httptest.NewRecorder()
		handler.ServeHTTP(writer, req)
		return writer
	}
	send := func(method, path, token, body, key string, want int, contains string) string {
		t.Helper()
		writer := request(method, path, token, body, key)
		text := writer.Body.String()
		if writer.Code != want || !strings.Contains(text, contains) {
			t.Fatalf("%s %s: expected %d containing %q; got %d %.1000s", method, path, want, contains, writer.Code, text)
		}
		return text
	}
	jsonText := func(value any) string { raw, err := json.Marshal(value); must(err); return string(raw) }
	field := func(text, key string) string {
		var data map[string]any
		must(json.Unmarshal([]byte(text), &data))
		value, ok := data[key].(string)
		if !ok {
			t.Fatalf("no %s", key)
		}
		return value
	}
	readApp := func() osdk.Application {
		var app osdk.Application
		must(json.Unmarshal([]byte(send("GET", appPath, "", "", "", 200, "contractHash")), &app))
		return app
	}
	issue := func(permissions []string) string {
		return field(send("POST", appPath+"/credentials", "", jsonText(map[string]any{"permissions": permissions, "name": "e2e", "expiresInHours": 1}), "", 201, "osdk_"), "token")
	}
	token := issue(osdk.Permissions)
	cred, err := store.Authenticate(ctx, token)
	must(err)
	ns := cred.Namespace
	send("GET", apps, "", "", "", 200, appID)
	send("GET", apps+"?scope=domain", "", "", "", 400, "OSDK_INVALID_ARGUMENT")
	send("GET", apps+"?scope=domain&workspace_id=private", "", "", "", 200, `"apps":[]`)
	send("POST", appPath+"/credentials", "", `{"name":"illegal","permissions":["admin"]}`, "", 400, "OSDK_INVALID_ARGUMENT")
	send("GET", "/api/cognitive/osdk/catalog", "", "", "", 200, "\"key\":\"guarantee\"")
	send("PUT", apps+"/unknown", "", "{}", "", 404, "OSDK_APP_NOT_FOUND")
	app := readApp()
	hash := app.Hash
	if hash == "" || len(app.ToolNames) == 0 || app.Functions[0].Revision != 1 {
		t.Fatal(app)
	}
	app.Links = slices.DeleteFunc(app.Links, func(key string) bool { return key == "facility_mitigation" })
	send("PUT", appPath, "", jsonText(app), "", 422, "link:facility_mitigation")
	app = readApp()
	app.Objects = slices.DeleteFunc(app.Objects, func(key string) bool { return key == "CollateralAsset" })
	send("PUT", appPath, "", jsonText(app), "", 422, "object:CollateralAsset")
	app = readApp()
	app.Rules = app.Rules[1:]
	send("PUT", appPath, "", jsonText(app), "", 422, "rule:"+ruleID)
	for _, path := range []string{orgs, "/" + orgs, mcp} {
		for _, invalid := range []string{"", "osdk_fake.bad", token + "x", token[:len(token)-2] + "zz"} {
			send("GET", path, invalid, "", "", 401, "OSDK_UNAUTHORIZED")
		}
	}
	old := issue([]string{"objects:read"})
	oldCred, err := store.Authenticate(ctx, old)
	must(err)
	send("DELETE", appPath+"/credentials/"+oldCred.ID, "", "", "", 200, "true")
	send("GET", orgs, old, "", "", 401, "OSDK_UNAUTHORIZED")
	expired := issue([]string{"objects:read"})
	exp, err := store.Authenticate(ctx, expired)
	must(err)
	_, err = sql.ExecContext(ctx, `UPDATE osdk_credential SET expires_at=? WHERE credential_id=?`, "2020-01-01T00:00:00Z", exp.ID)
	must(err)
	send("GET", orgs, expired, "", "", 401, "OSDK_UNAUTHORIZED")
	if strings.Contains(send("GET", appPath+"/credentials", "", "", "", 200, "lastUsedAt"), token) {
		t.Fatal("credential leak")
	}
	if strings.Contains(send("GET", root+"/metadata", token, "", "", 200, hash), "BusinessContract") {
		t.Fatal("object scope leak")
	}
	for _, path := range []string{"/objects/BusinessContract", "/objects/Fake", "/objects/Organization/ORG-A/links/asset_ownership", "/objects/Organization/ORG-A/links/Fake"} {
		send("GET", root+path, token, "", "", 403, "OSDK_SCOPE_DENIED")
	}
	for _, path := range []string{"/queries/unknown/execute", "/rules/unknown/evaluate", "/actions/unknown/apply"} {
		send("POST", root+path, token, "{}", "", 403, "OSDK_SCOPE_DENIED")
	}
	send("POST", root+"/objectSets/query", token, `{"objectSet":{"entityType":"Organization","ids":["ORG-A"],"limit":1}}`, "", 200, "ORG-A")
	send("POST", root+"/objectSets/query", token, `{"objectSet":{"entityType":"BusinessContract"}}`, "", 400, "OSDK_INVALID_ARGUMENT")
	send("GET", orgs+"/missing", token, "", "", 404, "OSDK_OBJECT_NOT_FOUND")
	for _, size := range []string{"0", "-1", "abc", "101", ""} {
		send("GET", orgs+"?pageSize="+size, token, "", "", 400, "OSDK_INVALID_ARGUMENT")
	}
	next := field(send("GET", orgs+"?pageSize=1", token, "", "", 200, "ORG-A"), "nextPageToken")
	send("GET", orgs+"?pageToken="+next+"x", token, "", "", 400, "OSDK_INVALID_CURSOR")
	send("GET", root+"/objects/NaturalPerson?pageToken="+next, token, "", "", 400, "OSDK_INVALID_CURSOR")
	send("GET", root+"/objects/CreditFacility/FIN-A/links/facility_mitigation_inverse", token, "", "", 200, "ASSET-A")
	send("GET", root+"/objects/Organization/ORG-B/links/guarantee", token, "", "", 200, "ORG-A")
	send("POST", root+"/queries/calc_collateral_ltv_bps/execute", token, `{"parameters":{"exposure_amount_fen":4500000000,"appraised_value_fen":6000000000}}`, "", 200, `"ltv_bps":7500`)
	send("POST", runRule, token, `{"inputs":`+inputs+`}`, "", 200, `"matched":true`)
	send("POST", runRule, token, `{"inputs":{"lien_rank":1}}`, "", 422, "OSDK_RULE_FAILED")
	runs, err := rules.ListRuns(ctx, ns, ruleID)
	must(err)
	send("POST", appPath+"/preview", "", `{"kind":"validate_action","mode":"VALIDATE_AND_EXECUTE","actionId":"confirm_collateral_ltv_margin","primaryKey":"FIN-A","parameters":`+params+`}`, "", 200, "PENDING_APPROVAL_202")
	send("POST", action, token, validate, "order", 200, `"valid":true`)
	send("POST", action, token, strings.Replace(validate, "2500", "-1", 1), "", 200, `"valid":false`)
	send("POST", action, token, strings.Replace(validate, "\"supplement_margin_bps\"", `"RULE_FACILITY_COLLATERAL_LTV":true,"supplement_margin_bps"`, 1), "", 200, `"valid":false`)
	send("POST", root+"/actions/freeze_lgfv_redline_facility/apply", token, execute, "noexec", 403, "OSDK_EXECUTION_DENIED")
	after, err := rules.ListRuns(ctx, ns, ruleID)
	must(err)
	if len(after) != len(runs) {
		t.Fatal("validation persisted a run")
	}
	send("POST", action, token, execute, "", 400, "OSDK_INVALID_ARGUMENT")
	for _, badKey := range []string{".", "..", "bad/key", "bad space", strings.Repeat("k", 193)} {
		send("POST", action, token, execute, badKey, 400, "OSDK_INVALID_ARGUMENT")
	}
	send("GET", "/api/osdk/v2/ontologies/wrong_domain/metadata", token, "", "", 403, "OSDK_SCOPE_DENIED")
	send("GET", appPath+"/artifacts/unknown", "", "", "", 400, "OSDK_INVALID_ARGUMENT")
	send("DELETE", appPath+"/credentials/nonexistent", "", "", "", 404, "OSDK_CREDENTIAL_NOT_FOUND")
	send("POST", appPath+"/credentials", "", `{"name":"bad-exp","permissions":["objects:read"],"expiresInHours":9000}`, "", 400, "OSDK_INVALID_ARGUMENT")
	restricted := issue([]string{"mcp:connect", "objects:read", "actions:validate"})
	send("POST", action, restricted, execute, "order", 403, "OSDK_EXECUTION_DENIED")
	send("POST", mcp, issue([]string{"objects:read"}), initRPC, "", 403, "OSDK_SCOPE_DENIED")
	send("POST", mcp, token, initRPC, "", 200, appID)
	send("POST", strings.Replace(mcp, appID, "different", 1), token, initRPC, "", 403, "OSDK_SCOPE_DENIED")
	tools := send("POST", mcp, token, `{"jsonrpc":"2.0","method":"tools/list","id":1}`, "", 200, "validate_confirm_collateral_ltv_margin")
	for _, bad := range []string{"submit_", "tenant_id", "actor_kind", "BusinessContract"} {
		if strings.Contains(tools, bad) {
			t.Fatal(bad)
		}
	}
	send("POST", mcp, restricted, `{"jsonrpc":"2.0","method":"tools/call","params":{"name":"get_Organization","arguments":{"primaryKey":"ORG-A"}},"id":1}`, "", 200, "ORG-A")
	send("POST", mcp, token, `{"jsonrpc":"2.0","method":"tools/call","params":{"name":"query_calc_collateral_ltv_bps","arguments":{"exposure_amount_fen":4500000000,"appraised_value_fen":6000000000}},"id":1}`, "", 200, "7500")
	send("POST", mcp, restricted, `{"jsonrpc":"2.0","method":"tools/call","params":{"name":"get_Organization","arguments":{"tenant_id":"other","primaryKey":"ORG-A"}},"id":1}`, "", 200, "OSDK_INVALID_ARGUMENT")
	app = readApp()
	app.MCP = false
	app.Name = "updated"
	send("PUT", appPath, "", jsonText(app), "", 200, hash)
	send("PUT", appPath, "", jsonText(app), "", 409, "OSDK_REVISION_CONFLICT")
	send("POST", mcp, token, initRPC, "", 404, "OSDK_MCP_DISABLED")
	send("POST", mcp, token, strings.Replace(initRPC, "initialize", "ping", 1), "", 404, "OSDK_MCP_DISABLED")
	send("GET", orgs+"?pageToken="+next, token, "", "", 200, "ORG-B")
	app = readApp()
	app.MCP = true
	app.Interfaces = app.Interfaces[:1]
	send("PUT", appPath, "", jsonText(app), "", 200, "contractHash")
	send("GET", orgs+"?pageToken="+next, token, "", "", 400, "OSDK_INVALID_CURSOR")
	sdk := send("GET", appPath+"/artifacts/typescript", "", "", "", 200, "createClient")
	if send("GET", appPath+"/artifacts/typescript", "", "", "", 200, "sha256") != sdk || osdk.Digest(field(sdk, "indexTs")) != field(sdk, "sha256") {
		t.Fatal("non-deterministic SDK")
	}
	send("GET", appPath+"/artifacts/docs", "", "", "", 200, "mcpTools")
	send("GET", appPath+"/artifacts/openapi.json", "", "", "", 200, "bearerAuth")
	var workers sync.WaitGroup
	responses := make(chan *httptest.ResponseRecorder, 8)
	for range 8 {
		workers.Go(func() { responses <- request("POST", action, token, execute, "order") })
	}
	workers.Wait()
	close(responses)
	var proposal string
	for writer := range responses {
		if writer.Code == 409 && strings.Contains(writer.Body.String(), "OSDK_IDEMPOTENCY_CONFLICT") {
			continue
		}
		if writer.Code != 202 {
			t.Fatalf("%d: %s", writer.Code, writer.Body.String())
		}
		id := field(writer.Body.String(), "proposalId")
		if proposal != "" && proposal != id {
			t.Fatal("duplicate proposal")
		}
		proposal = id
	}
	if proposal == "" {
		t.Fatal("no proposal")
	}
	send("POST", action, token, execute, "order", 202, proposal)
	send("POST", action, token, strings.Replace(execute, "2500", "2200", 1), "order", 409, "OSDK_IDEMPOTENCY_CONFLICT")
	send("GET", root+"/actions/requests/order", token, "", "", 200, "PENDING_APPROVAL")
	send("GET", root+"/objects/CreditFacility/FIN-A", token, "", "", 200, "4500000000")
	branch := operational.WithCallerBranch(ctx, cred.Org)
	pending, err := ops.Store().GetProposal(branch, cred.Tenant, proposal)
	must(err)
	_, err = ops.AssignReviewer(branch, cred.Tenant, pending.CaseID, "manager", "reviewer")
	must(err)
	_, err = ops.RejectProposal(branch, cred.Tenant, proposal, "human", "reviewer", "test")
	must(err)
	send("GET", root+"/actions/requests/order", token, "", "", 200, "REJECTED")
	send("POST", action, token, execute, "order", 200, "REJECTED")
	other, second, err := store.Issue(ctx, osdk.Credential{Tenant: "other", Namespace: ns, AppID: appID, Subject: "other", Name: "tenant2", Permissions: osdk.Permissions}, 1)
	must(err)
	entities := supabase.NewRegistryStore(db)
	must(entities.Put(ctx, &registry.Entity{ID: "OTHER", EntityType: "Organization", TenantID: other.Tenant, Props: map[string]any{"name": "other"}, LifecycleState: registry.LifecycleActive}))
	for range 10 {
		for _, caller := range []string{token, second} {
			workers.Go(func() {
				writer := request("GET", orgs, caller, "", "")
				if writer.Code != 200 || bytes.Contains(writer.Body.Bytes(), []byte("OTHER")) != (caller == second) || bytes.Contains(writer.Body.Bytes(), []byte("ORG-A")) != (caller == token) {
					t.Errorf("tenant leak: %s", writer.Body.String())
				}
			})
		}
	}
	workers.Wait()
	send("GET", root+"/actions/requests/order", second, "", "", 404, "OSDK_REQUEST_NOT_FOUND")
	must(entities.Put(ctx, &registry.Entity{ID: "ASSET-B", EntityType: "CollateralAsset", TenantID: cred.Tenant, Props: map[string]any{"appraised_value_fen": 500, "lien_rank": 1}, LifecycleState: registry.LifecycleActive}))
	must(entities.PutRelation(ctx, &registry.RelationInstance{ID: "edge-2", TenantID: cred.Tenant, RelationType: "facility_mitigation", FromEntityID: "ASSET-B", ToEntityID: "FIN-A", RunID: "edge-2", ReviewState: registry.ReviewApproved, LifecycleState: registry.LifecycleActive}))
	send("POST", action, token, validate, "", 200, `"valid":false`)
	send("POST", action, token, execute, "blocked", 422, "OSDK_RULE_BLOCKED")
	send("GET", root+"/actions/requests/blocked", token, "", "", 200, "FAILED")
	pin := app.Functions[0]
	definition, err := fn.Get(ctx, ns, pin.ID, pin.Version)
	must(err)
	_, err = fn.Save(ctx, ns, groups.Actor{ID: "admin", Admin: true}, *definition, false)
	must(err)
	send("POST", root+"/queries/"+pin.ID+"/execute", token, `{"parameters":{}}`, "", 409, "OSDK_CONTRACT_STALE")
	if readApp().Hash != field(sdk, "contractHash") {
		t.Error("new function revision changed pinned contract")
	}
	draft, err := rules.GetDraft(ctx, ns, ruleID)
	must(err)
	_, err = rules.SaveVersion(ctx, ns, ruleID, "admin", "2.0.0", draft.Revision)
	must(err)
	_, err = logic.Activate(ctx, ns, ruleID, "2.0.0", 1)
	must(err)
	send("POST", runRule, token, `{"inputs":`+inputs+`}`, "", 409, "OSDK_CONTRACT_STALE")
	send("GET", appPath, "", "", "", 200, "staleWarnings")
	send("PUT", appPath, "", jsonText(readApp()), "", 409, "OSDK_CONTRACT_STALE")
	created := send("POST", apps, "", `{"name":"test","packageName":"@test/demo","appId":"forged"}`, "", 201, "APP_TEST_DEMO_")
	if field(created, "appId") == "forged" {
		t.Fatal("accepted forged id")
	}
	send("POST", apps, "", `{"name":"dup","packageName":"@test/demo"}`, "", 409, "OSDK_PACKAGE_CONFLICT")
	demoID := field(created, "appId")
	demoTok := field(send("POST", apps+"/"+demoID+"/credentials", "", `{"name":"demo","permissions":["objects:read"]}`, "", 201, "osdk_"), "token")
	send("PUT", apps+"/"+demoID, "", `{"name":"test","packageName":"@test/demo","revision":1,"status":"disabled"}`, "", 200, `"status":"disabled"`)
	send("POST", apps+"/"+demoID+"/credentials", "", `{"name":"after-disable","permissions":["objects:read"]}`, "", 409, "OSDK_APP_DISABLED")
	send("PUT", apps+"/"+demoID, "", `{"name":"test","packageName":"@test/demo","revision":2,"status":"active"}`, "", 200, `"status":"active"`)
	send("GET", orgs, demoTok, "", "", 401, "OSDK_UNAUTHORIZED")
	send("DELETE", appPath, "", "", "", 200, "true")
	send("GET", orgs, token, "", "", 401, "OSDK_UNAUTHORIZED")
}
