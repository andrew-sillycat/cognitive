package transport

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"dintal.io/harvest/aip/copilot"
	"dintal.io/harvest/aip/function"
	aipgraph "dintal.io/harvest/aip/graph"
	"dintal.io/harvest/aip/osdk"
	"dintal.io/harvest/foundry/functions"
	"dintal.io/harvest/foundry/gateway"
	"dintal.io/harvest/foundry/graphreasoning"
	"dintal.io/harvest/foundry/instances"
	"dintal.io/harvest/foundry/logicassets"
	foundryoag "dintal.io/harvest/foundry/oag"
	"dintal.io/harvest/foundry/objectset"
	appstore "dintal.io/harvest/foundry/osdk"
	"dintal.io/harvest/foundry/osdk/artifact"
	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/oag"
	"github.com/andrew-sillycat/cognitive/core/ontology/provenance"
	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/supabase"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/testsupabase"
)

func TestOAGGuaranteeHTTP(t *testing.T) {
	ctx := t.Context()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	db, err := testsupabase.Open(t, "")
	must(err)
	defer db.Close()
	must(supabase.Migrate(ctx, db))
	model := &schema.OntologyModel{Domain: "audit", Version: "1.0.0", EntityTypes: map[string]schema.EntityTypeDef{"Org": {ObjectKind: schema.ObjectKindEntity}}}
	for _, kind := range []string{"GUARANTEE", "COUNTER_GUARANTEE"} {
		model.Relations = append(model.Relations, schema.RelationDef{Type: kind, SourceEntity: "Org", TargetEntity: "Org", IdentityProps: []string{"contract_no"}, Properties: []schema.RelationPropDef{{Name: "contract_no", Type: "string", Required: true}, {Name: "amount_fen", Type: "money_fen", Required: true}}})
	}
	model.GraphReasoning = &schema.GraphReasoningDef{Presets: []schema.GraphReasoningPreset{{
		ID: "mutual", AllowCopilot: true, Label: "互保", Algorithm: schema.GraphReasoningAlgorithmCycles,
		Direction: "outbound", MaxHops: 4, Relations: []string{"GUARANTEE"}, AmountFields: []string{"amount_fen"},
	}}}
	snap := snapshot.NewLive(model)
	reg := supabase.NewRegistryStore(db)
	gw := gateway.NewObjectGateway(snap, gateway.NewRegistryGatewayAdapter(reg))
	gw.SetProvenanceRecorder(supabase.NewProvenanceStore(db))
	for _, id := range []string{"A", "B"} {
		must(reg.Put(ctx, &registry.Entity{ID: id, TenantID: "credit", EntityType: "Org", LifecycleState: registry.LifecycleActive, Props: map[string]any{"undeclared": "private-vault"}}))
	}
	ids := map[string]string{}
	amounts := map[string]int64{}
	for _, r := range []struct {
		number, from, to, kind string
		amount                 int64
	}{
		{"out", "A", "B", "GUARANTEE", 1500500001}, {"back", "B", "A", "GUARANTEE", 1200500002}, {"counter", "A", "B", "COUNTER_GUARANTEE", 203},
	} {
		created, err := gw.CreateRelation(ctx, gateway.RelationWriteRequest{TenantID: "credit", FromEntityID: r.from, ToEntityID: r.to, RelationType: r.kind,
			Properties: map[string]any{"contract_no": r.number, "amount_fen": r.amount}, ReviewState: registry.ReviewApproved, EffectiveFrom: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
			Provenance: &provenance.Provenance{Origin: provenance.Origin{SourceID: "M45", RawItemID: "doc-" + r.number, EvidenceLocator: "p1-l1", OSSPath: "private-vault"}}})
		must(err)
		ids[r.number] = created.RelationID
		amounts[created.RelationID] = r.amount
	}
	api := oag.NewLiveService(snap.CurrentModel, reg, reg)
	sets, err := objectset.New(ctx, db, snap)
	must(err)
	graph := graphreasoning.New(db, snap, sets)
	cop, err := copilot.New(ctx, db, snap, nil)
	must(err)
	client := foundryoag.ServiceClient{Service: api}
	server := httptest.NewServer(NewHandler(Deps{OAG: client, GraphTraverse: aipgraph.NewTraverseService(client), GraphReasoning: graph, Copilot: cop, PilotTenant: "credit"}))
	defer server.Close()
	post := func(tenant, body string, code int) oag.OAGQueryResult {
		t.Helper()
		req, err := http.NewRequestWithContext(ctx, "POST", server.URL+"/api/cognitive/oag/query", strings.NewReader(body))
		must(err)
		req.Header.Set("Content-Type", "application/json")
		if tenant != "" {
			req.Header.Set("X-Org-Id", tenant)
			req.Header.Set("X-User-Id", "reviewer")
		}
		rsp, err := server.Client().Do(req)
		must(err)
		defer rsp.Body.Close()
		raw, err := io.ReadAll(rsp.Body)
		must(err)
		if rsp.StatusCode != code || strings.Contains(string(raw), "private-vault") {
			t.Fatalf("status %d: %s", rsp.StatusCode, raw)
		}
		var reply struct {
			OK     bool               `json:"ok"`
			Result oag.OAGQueryResult `json:"result"`
		}
		if code == 200 {
			dec := json.NewDecoder(strings.NewReader(string(raw)))
			dec.UseNumber()
			must(dec.Decode(&reply))
			if !reply.OK {
				t.Fatal("missing receipt")
			}
		}
		return reply.Result
	}
	const lookup = `{"query_type":"relation_lookup","target":{"layers":["L3_INSTANCE"],"relation_types":["GUARANTEE","COUNTER_GUARANTEE"]},"constraints":{"as_of":"2026-01-01T00:00:00Z"},"output":{"include_evidence":true}}`
	post("", lookup, 401)
	post("credit", `{"query_type":"relation_lookup","constraints":{"tenant_id":"other"}}`, 403)
	post("credit", `{"query_type":"relation_lookup","constraints":{"permission_scope":"admin"}}`, 403)
	if got := post("other", lookup, 200); len(got.Relations)+len(got.Evidence) != 0 {
		t.Fatal("cross-tenant results")
	}
	if got := post("credit", `{"query_type":"object_lookup","target":{"object_ids":["A"]}}`, 200); len(got.Objects) != 1 || len(got.Objects[0].PrimaryProps) > 0 {
		t.Fatal("undeclared property exposed")
	}
	if got := post("credit", `{"query_type":"object_search","target":{"entity_types":["Org"]},"query":{"text":"private-vault"}}`, 200); len(got.Objects) != 0 {
		t.Fatal("undeclared property searchable")
	}
	empty, err := json.Marshal(oag.QueryRequest{QueryType: oag.QueryRelationLookup, Target: oag.Target{ObjectIDs: []string{}}})
	must(err)
	if got := post("credit", string(empty), 200); len(got.Relations) != 0 {
		t.Fatal("empty selection expanded after JSON round trip")
	}
	all := post("credit", lookup, 200)
	if all.DataScope != (oag.DataScope{Origin: oag.OriginCentral, Range: oag.RangeTenant}) {
		t.Fatalf("unexpected query coverage: %+v", all.DataScope)
	}
	if len(all.Relations) != 3 || len(all.Evidence) != 3 || all.Partial {
		t.Fatalf("incomplete case: %+v", all)
	}
	neighbors := post("credit", `{"query_type":"neighborhood","target":{"layers":["L3_INSTANCE"],"object_ids":["A"],"relation_types":["GUARANTEE"],"direction":"both"},"constraints":{"partial_result_policy":"require_complete"},"output":{"include_evidence":true}}`, 200)
	if len(neighbors.Relations) != 2 || len(neighbors.Objects) != 2 || len(neighbors.Evidence) != 2 || neighbors.Partial {
		t.Fatalf("one hop %+v", neighbors)
	}
	for _, r := range all.Relations {
		got, err := r.Properties["amount_fen"].(json.Number).Int64()
		must(err)
		if got != amounts[r.RelationID] {
			t.Fatal("wrong amount")
		}
	}
	body := `{"query_type":"graph_traverse","constraints":{"as_of":"2026-01-01T00:00:00Z","partial_result_policy":"require_complete"},"traversal":{"seeds":[{"object_ids":["A"]}],"steps":[{"direction":"out","relation_type":"GUARANTEE"},{"direction":"out","relation_type":"GUARANTEE"}]},"output":{"include_evidence":true}}`
	ring := post("credit", body, 200)
	if len(ring.Traversal.Paths) != 1 || !slices.Equal(ring.Traversal.Paths[0].RelationIDs, []string{ids["out"], ids["back"]}) || len(ring.Evidence) != 2 || len(ring.Traversal.Paths[0].Nodes) != 3 {
		t.Fatalf("wrong path %+v", ring)
	}
	for i, id := range []string{"A", "B", "A"} {
		node := ring.Traversal.Paths[0].Nodes[i]
		if node.ObjectID != id || node.EntityID != id || node.ObjectType != "Org" || node.Layer != "L3_INSTANCE" {
			t.Fatal("inconsistent node identity")
		}
	}
	// The same ledger writes feed HTTP, Function, Skill and the generated SDK.
	q := graphreasoning.QueryRequest{Mode: "cycles", Preset: "mutual", AnchorID: "A", MaxHops: 4, AsOf: "2026-01-01T00:00:00Z"}
	scope := objectset.Scope{Tenant: "credit", DataTenant: "credit", Org: "credit", User: "reviewer"}
	equivalent := func(name string, got *graphreasoning.QueryResponse) {
		t.Helper()
		if got == nil || got.Truncated || len(got.Cycles) != 1 || len(got.Graph.Edges) != 2 {
			t.Fatalf("%s: incomplete cycle %#v", name, got)
		}
		cycle := got.Cycles[0]
		if cycle.MinAmountFen != 1200500002 || cycle.TotalAmountFen != 2701000003 || !slices.Equal(cycle.EdgeIDs, ring.Traversal.Paths[0].RelationIDs) {
			t.Fatalf("%s: totals or ids differ %+v", name, cycle)
		}
		for _, e := range got.Graph.Edges {
			if e.EvidenceMissing || len(e.Evidence) != 1 || e.Evidence[0].RelationID != e.ID || e.Evidence[0].DocumentID != "doc-"+fmt.Sprint(e.Properties["contract_no"]) || e.Evidence[0].Verified || e.Evidence[0].Locator != "p1-l1" || fmt.Sprint(e.Properties["amount_fen"]) != fmt.Sprint(amounts[e.ID]) {
				t.Fatalf("%s: edge %+v", name, e)
			}
		}
		t.Logf("%s: ids match, cycles=1 total_fen=%d min_fen=%d references=2", name, cycle.TotalAmountFen, cycle.MinAmountFen)
	}
	direct, err := graph.Query(ctx, scope, q)
	must(err)
	equivalent("CypherLite", direct)
	binding, ok := function.RegisteredGraph(q.Mode)
	if !ok {
		t.Fatal("no graph Function")
	}
	fn, err := function.InvokeGraph(ctx, graph, scope, q, "", binding.Spec.ID, binding.Spec.Version)
	must(err)
	equivalent("Function", fn)
	call := func(endpoint string, payload any, dst any) {
		t.Helper()
		body, err := json.Marshal(payload)
		must(err)
		req, err := http.NewRequestWithContext(ctx, "POST", server.URL+endpoint, strings.NewReader(string(body)))
		must(err)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Org-Id", "credit")
		req.Header.Set("X-User-Id", "reviewer")
		res, err := server.Client().Do(req)
		must(err)
		defer res.Body.Close()
		raw, err := io.ReadAll(res.Body)
		must(err)
		if res.StatusCode != 200 || strings.Contains(string(raw), "private-vault") {
			t.Fatalf("%s %d %.400s", endpoint, res.StatusCode, raw)
		}
		dec := json.NewDecoder(strings.NewReader(string(raw)))
		dec.UseNumber()
		must(dec.Decode(dst))
	}
	var legacy oag.TraversalResult
	call("/api/cognitive/graph/traverse", json.RawMessage(body), &legacy)
	if legacy.Truncated || !reflect.DeepEqual(legacy.Paths, ring.Traversal.Paths) || !reflect.DeepEqual(legacy.StepStats, ring.Traversal.StepStats) {
		t.Fatal("graph/traverse differs from OAG")
	}
	var page graphreasoning.QueryResponse
	call("/api/cognitive/graph-reasoning/query", q, &page)
	equivalent("GUI HTTP", &page)
	var convo copilot.Conversation
	call("/api/copilot/conversations", copilot.Request{Message: "互保", Graph: &copilot.GraphPage{Domain: model.Domain, Version: model.Version, Skill: binding.SkillID, Preset: q.Preset, Objects: []string{"A"}, AsOf: q.AsOf}}, &convo)
	if convo.Preview == nil || convo.Preview.Request.AsOf != q.AsOf || len(convo.Turns) != 1 || convo.Turns[0].Source != "skill" || convo.Preview.Result.FunctionRun == nil {
		t.Fatalf("skill did not execute %+v", convo)
	}
	equivalent("Skill HTTP", convo.Preview.Result)
	// An approved historical relation must not reappear in legacy link
	// pagination or in a generated client that asks for the current graph.
	must(reg.Put(ctx, &registry.Entity{ID: "C", TenantID: "credit", EntityType: "Org", LifecycleState: registry.LifecycleActive, Props: map[string]any{}}))
	until := time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC)
	_, err = gw.CreateRelation(ctx, gateway.RelationWriteRequest{TenantID: "credit", FromEntityID: "A", ToEntityID: "C", RelationType: "GUARANTEE", Properties: map[string]any{"contract_no": "expired", "amount_fen": int64(104)}, ReviewState: registry.ReviewApproved, EffectiveFrom: until.Add(-time.Hour), EffectiveTo: &until, Provenance: &provenance.Provenance{Origin: provenance.Origin{SourceID: "M45", RawItemID: "doc-expired", EvidenceLocator: "p1-l1"}}})
	must(err)
	checkGuaranteeSDK(t, db, snap, body, ring, ids["counter"])
	byDoc := map[string]string{}
	for _, e := range ring.Relations {
		for _, ev := range ring.Evidence {
			if ev.RelationID == e.RelationID && ev.DocumentID == "doc-"+fmt.Sprint(e.Properties["contract_no"]) {
				byDoc[ev.DocumentID] = fmt.Sprint(e.Properties["amount_fen"])
			}
		}
	}
	if len(byDoc) != 2 {
		t.Fatal("missing evidence")
	}
	t.Logf("GUARANTEE_CONTRACT paths=%d doc-out=%s doc-back=%s", len(ring.Traversal.Paths), byDoc["doc-out"], byDoc["doc-back"])
	for number, id := range ids {
		r := post("credit", `{"query_type":"evidence_lookup","target":{"relation_ids":["`+id+`"]}}`, 200)
		if len(r.Evidence) != 1 || r.Evidence[0].DocumentID != "doc-"+number || r.Evidence[0].RelationID != id {
			t.Fatalf("wrong document for %s", number)
		}
	}
	t.Log("HTTP OAG: 3 contracts, 3 source documents, A → B → A (2 guarantees), 203 fen counter-guarantee excluded")
	// Reopening the details panel must recheck its model and as_of time.
	panel := fmt.Sprintf(`{"release_ref":%q,"query_type":"evidence_lookup","target":{"relation_ids":[%q,%q]},"constraints":{"as_of":"2026-01-01T00:00:00Z","limit":2}}`, model.Version, ids["out"], ids["back"])
	if got := post("credit", panel, 200); got.Partial || len(got.Relations) != 2 || len(got.Evidence) != 2 {
		t.Fatal("incomplete evidence panel")
	}
	snap.SetModel(&schema.OntologyModel{Domain: "audit", Version: "2.0.0"})
	post("credit", panel, 400)
	t.Log("graph/traverse, versioned evidence lookup and model change verified")
	if got := post("credit", lookup, 200); len(got.Relations) > 0 {
		t.Fatal("old package still visible")
	}
}

func checkGuaranteeSDK(t *testing.T, db *sql.DB, snap snapshot.Provider, body string, want oag.OAGQueryResult, excluded string) {
	t.Helper()
	ctx := t.Context()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	fn, err := functions.NewService(ctx, db, snap)
	must(err)
	rules, err := logicassets.NewStore(ctx, db)
	must(err)
	apps, err := appstore.NewStore(ctx, db, snap, fn, rules)
	must(err)
	app, err := apps.Save(ctx, "credit", "reviewer", "", appstore.Application{Name: "担保核验", Domain: "audit", Package: "@credit/guarantees", Objects: []string{"Org"}, Links: []string{"GUARANTEE"}})
	must(err)
	issue := func(perms ...string) (appstore.Credential, string) {
		t.Helper()
		cred, token, err := apps.Issue(ctx, appstore.Credential{Namespace: "credit", Tenant: "credit", Org: "credit", AppID: app.ID, Subject: "reviewer", CreatedBy: "reviewer", Name: "担保核验", Permissions: perms}, 1)
		must(err)
		return cred, token
	}
	server := httptest.NewServer(NewOSDKHandler(osdk.New(apps, instances.NewScopedReader(db), nil, nil)))
	defer server.Close()
	post := func(token, data string, status int) oag.OAGQueryResult {
		t.Helper()
		req, err := http.NewRequestWithContext(ctx, "POST", server.URL+"/api/osdk/v2/ontologies/audit/graph/query", strings.NewReader(data))
		must(err)
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		res, err := server.Client().Do(req)
		must(err)
		defer res.Body.Close()
		raw, err := io.ReadAll(res.Body)
		must(err)
		if res.StatusCode != status || strings.Contains(string(raw), "private-vault") || strings.Contains(string(raw), excluded) {
			t.Fatalf("SDK status or application scope mismatch %d %.200s", res.StatusCode, raw)
		}
		var reply oag.OAGQueryResult
		if status == 200 {
			dec := json.NewDecoder(strings.NewReader(string(raw)))
			dec.UseNumber()
			must(dec.Decode(&reply))
			if reply.DataScope != (oag.DataScope{Origin: oag.OriginCentral, Range: oag.RangeApplication}) {
				t.Fatalf("unexpected application graph scope: %+v", reply.DataScope)
			}
		}
		return reply
	}
	_, readOnly := issue("objects:read")
	post(readOnly, body, 403)
	post(readOnly, `{"query_type":"explain","target":{"relation_ids":["a"]}}`, 403)
	if r := post(readOnly, `{"query_type":"relation_lookup"}`, 200); len(r.Relations) != 2 || len(r.Evidence) != 0 || len(r.Relations[0].EvidenceIDs) != 0 {
		t.Fatal("read credential mismatch")
	}
	cred, token := issue("objects:read", "evidence:read")
	post(token, `{"query_type":"relation_lookup","constraints":{"tenant_id":"other"}}`, 403)
	if r := post(token, `{"query_type":"relation_lookup","output":{"include_evidence":true}}`, 200); len(r.Relations) != 2 || len(r.Evidence) != 2 {
		t.Fatal("app link grant ignored")
	}
	if r := post(token, strings.ReplaceAll(body, "GUARANTEE", "COUNTER_GUARANTEE"), 200); len(r.Relations)+len(r.Evidence) > 0 {
		t.Fatal("unauthorized link")
	}
	resolved, err := apps.Resolve(ctx, "credit", app)
	must(err)
	dir := t.TempDir()
	must(os.WriteFile(filepath.Join(dir, "index.mts"), []byte(artifact.SDK(resolved).IndexTS), 0600))
	main := filepath.Join(dir, "run.mts")
	must(os.WriteFile(main, []byte(`import {createClient} from './index.mts'
 const client = createClient({baseUrl: process.env.SERVER,token:process.env.CREDENTIAL})
 for (const link of ['GUARANTEE','GUARANTEE_inverse']) {
   const peers=await client.traverseLink('Org','A',link)
   if (peers.data.length!==1 || peers.data[0].primaryKey!=='B') throw new Error('wrong peer or expired edge')
 }
 const graph=await client.queryGraph(JSON.parse(process.env.QUERY))
 if (graph.data_scope?.origin!=='central' || graph.data_scope.range!=='authorized_application') throw new Error('wrong application scope')
 for(const edge of graph.relations) {
   if (edge.exact_properties?.amount_fen !== String(edge.properties.amount_fen)) throw new Error('missing exact amount')
   const row=await client.queryGraph({query_type:'evidence_lookup',target:{relation_ids:[edge.relation_id]}})
   if (row.data_scope?.origin!=='central' || row.data_scope.range!=='authorized_application') throw new Error('wrong evidence scope')
   if(row.evidence?.length!==1 || row.evidence[0].document_id!=='doc-'+edge.properties.contract_no) throw new Error('wrong evidence')
 }
 console.log(JSON.stringify(graph))`), 0600))
	cmd := exec.CommandContext(ctx, "node", "--experimental-strip-types", main)
	cmd.Env = []string{"SERVER=" + server.URL, "CREDENTIAL=" + token, "QUERY=" + body}
	raw, err := cmd.Output()
	if e, ok := err.(*exec.ExitError); ok {
		t.Fatalf("generated SDK: %.420s", e.Stderr)
	}
	must(err)
	var got oag.OAGQueryResult
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.UseNumber()
	must(dec.Decode(&got))
	if !reflect.DeepEqual(got.Relations, want.Relations) || got.Traversal == nil || got.Traversal.Truncated || !reflect.DeepEqual(got.Traversal.Paths, want.Traversal.Paths) || !reflect.DeepEqual(got.Traversal.StepStats, want.Traversal.StepStats) || !reflect.DeepEqual(got.Evidence, want.Evidence) || got.Partial {
		t.Fatalf("generated SDK disagrees %+v", got)
	}
	must(apps.Revoke(ctx, "credit", app.ID, cred.ID, "reviewer"))
	post(token, body, 401)
	t.Log("generated TypeScript SDK matches OAG, ungranted link excluded, evidence scope, tenant and revocation enforced")
}
