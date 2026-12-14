package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"dintal.io/harvest/foundry/graphreasoning"
	"dintal.io/harvest/foundry/objectset"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/harvest/platform/authn"
	"dintal.io/harvest/platform/transport"
	"dintal.io/ontology/loader"
	"dintal.io/ontology/query"
	"dintal.io/ontology/store/sqlite"
	"dintal.io/ontology/store/sqlutil"
)

func TestGraphReasoningCredit(t *testing.T) {
	ctx := t.Context()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.CommandContext(ctx, "go", "run", "./scripts/testdata/credit")
	cmd.Dir = "../.."
	cmd.Env = append(os.Environ(), "TMPDIR="+t.TempDir())
	cmd.Stderr = os.Stderr
	raw, err := cmd.Output()
	must(err)
	dir := strings.TrimSpace(string(raw))
	model, err := loader.LoadYAML(filepath.Join(dir, "ontology.yaml"))
	must(err)
	snap := snapshot.NewLive(model)
	db, err := sqlite.Open(ctx, filepath.Join(dir, "demo.sqlite"))
	must(err)
	defer db.Close()
	db.SetMaxOpenConns(1)
	store := sqlutil.Wrap(db)
	sets, err := objectset.New(ctx, db, snap)
	must(err)
	const tenant = "synthetic-credit"
	service := graphreasoning.New(db, snap, sets)
	handler := transport.NewHandler(transport.Deps{GraphReasoning: service, ObjectSets: sets, LocalBrowserDemo: true, OSDKDemoTenant: tenant})
	alice := authn.Principal{TenantID: tenant, OrgID: "demo", Subject: "alice", Permissions: []string{"factory:read", "factory:write"}}
	bob := alice
	bob.Subject, bob.Permissions = "bob", []string{"factory:read"}
	other := alice
	other.TenantID = "other"
	send := func(user authn.Principal, body, media string, status int, target any) string {
		t.Helper()
		method, path := "GET", "overview"
		if body != "" {
			method, path = "POST", "query"
		}
		req := httptest.NewRequest(method, "/api/cognitive/graph-reasoning/"+path, strings.NewReader(body))
		req.RemoteAddr = "127.0.0.1:1234"
		req.Header.Set("Content-Type", media)
		if user.Subject != "" {
			req = req.WithContext(authn.WithPrincipal(ctx, user))
		}
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, req)
		if recorder.Code != status || recorder.Header().Get("Cache-Control") != "private, no-store" {
			t.Fatalf("%s: %d want %d: %.1200s", body, recorder.Code, status, recorder.Body.String())
		}
		if target != nil {
			must(json.Unmarshal(recorder.Body.Bytes(), target))
		}
		return recorder.Body.String()
	}
	run := func(body string) graphreasoning.QueryResponse {
		t.Helper()
		var result graphreasoning.QueryResponse
		send(alice, body, "application/json; charset=utf-8", 200, &result)
		if result.Paths == nil || result.Cycles == nil || result.Warnings == nil || result.Graph.Nodes == nil || result.Graph.Edges == nil {
			t.Fatalf("nil arrays: %+v", result)
		}
		return result
	}
	changes := func() int {
		var total int
		must(store.QueryRowContext(ctx, `SELECT total_changes()`).Scan(&total))
		return total
	}
	before := changes()
	var overview graphreasoning.Overview
	first := send(alice, "", "", 200, &overview)
	if first != send(alice, "", "", 200, nil) || changes() != before || strings.Contains(first, ":null") || !overview.CanWriteSets || overview.Sample || len(overview.SeedNodes) != 9 || len(overview.InitialGraph.Edges) != 18 || len(overview.RelationTypes) != 12 {
		t.Fatalf("unexpected overview: %.1200s", first)
	}
	var empty, local graphreasoning.Overview
	if strings.Contains(send(other, "", "", 200, &empty), ":null") || len(empty.SeedNodes) != 0 || len(empty.InitialGraph.Edges) != 0 || empty.Sample {
		t.Fatal("authenticated tenant used demo data")
	}
	send(authn.Principal{}, "", "", 200, &local)
	if !local.Sample || len(local.SeedNodes) != 9 {
		t.Fatal("loopback demo did not resolve")
	}
	denied := alice
	denied.Permissions = nil
	send(denied, "", "", 403, nil)
	const media = "application/json"
	send(alice, `{"mode":"cycles"}`, "text/plain", 415, nil)
	for _, body := range []string{`{"mode":"cycles","tenant":"other"}`, `{"mode":"cycles"} {}`, `{"mode":"paths","targetId":"ORG-A"}`, `{"mode":"expand","seedIds":["ORG-A"],"maxHops":5}`, `{"mode":"cycles","maxHops":7}`, `{"mode":"simulate","shock":{"entityId":"ASSET-A","property":"appraised_value_fen","deltaPctBps":-10001}}`} {
		send(alice, body, media, 400, nil)
	}
	send(other, `{"mode":"paths","sourceId":"PER-A","targetId":"ORG-A"}`, media, 404, nil)
	paths := run(`{"mode":"paths","sourceId":"PER-B","targetId":"FIN-A","relations":["kinship","actual_control","credit_obligation"]}`)
	if len(paths.Paths) != 1 || paths.Paths[0].Hops != 3 || !strings.Contains(paths.Paths[0].Summary, "←[") || len(paths.Graph.Nodes) != 4 || len(paths.Graph.Edges) != 3 {
		t.Fatalf("path: %+v", paths)
	}
	for _, body := range []string{`{"mode":"penetrate","targetId":"ORG-A","sourceId":"PER-A"}`, `{"mode":"penetrate","targetId":"ORG-A","sourceId":"PER-A","relations":["equity_ownership","actual_control"]}`} {
		result := run(body)
		if result.Penetration == nil || len(result.Penetration.Holders) != 1 {
			t.Fatalf("penetration: %+v", result)
		}
		holder := result.Penetration.Holders[0]
		if holder.HolderID != "PER-A" || holder.DirectBps != 2500 || holder.IndirectBps != 4800 || holder.TotalBps != 7300 || !holder.ExceedsControlThreshold || len(holder.Paths) != 2 || !slices.ContainsFunc(holder.Paths, func(path graphreasoning.PenetrationPath) bool { return path.Formula == "80.00% × 60.00% = 48.00%" }) {
			t.Fatalf("holder: %+v", holder)
		}
	}
	cycles := run(`{"mode":"cycles"}`)
	if len(cycles.Cycles) != 1 || len(cycles.Graph.Edges) != 3 {
		t.Fatalf("cycles: %+v", cycles)
	}
	ring := cycles.Cycles[0]
	if !slices.Equal(ring.NodeIDs, []string{"ORG-A", "ORG-C", "ORG-B", "ORG-A"}) || ring.MinAmountFen != 1800000000 || ring.TotalAmountFen != 7000000000 {
		t.Fatalf("ring: %+v", ring)
	}
	simulation := run(`{"mode":"simulate","shock":{"entityId":"ASSET-A","property":"appraised_value_fen","deltaPctBps":-2500}}`).Simulation
	if simulation == nil || !simulation.ReadOnly || !simulation.CycleAmplified || len(simulation.FacilityImpacts) != 1 || simulation.TotalAtRiskExposureFen != 4500000000 || !slices.Equal(simulation.ImpactedByType["Organization"], []string{"ORG-A", "ORG-B", "ORG-C"}) {
		t.Fatalf("simulation: %+v", simulation)
	}
	facility := simulation.FacilityImpacts[0]
	if facility.FacilityID != "FIN-A" || facility.BeforeCollateral != 6000000000 || facility.AfterCollateral != 4500000000 || facility.BeforeLtvBps != 7500 || facility.AfterLtvBps != 10000 || facility.BeforeState != "warn" || facility.AfterState != "breach" {
		t.Fatalf("facility: %+v", facility)
	}
	var original int64
	must(store.QueryRowContext(ctx, `SELECT json_extract(props,'$.appraised_value_fen') FROM entity WHERE tenant_id=? AND id=?`, tenant, "ASSET-A").Scan(&original))
	if original != 6000000000 || changes() != before {
		t.Fatal("read-only queries mutated the database")
	}
	scope := objectset.Scope{Tenant: tenant, DataTenant: tenant, Org: "demo", User: "alice"}
	asset, err := sets.Save(ctx, scope, objectset.Asset{Name: "私有风险源", Definition: query.ObjectSet{EntityType: "Organization", IDs: []string{"ORG-B"}}}, false)
	must(err)
	var private, hidden graphreasoning.Overview
	send(alice, "", "", 200, &private)
	send(bob, "", "", 200, &hidden)
	if len(private.ObjectSets) != 1 || len(hidden.ObjectSets) != 0 || hidden.CanWriteSets {
		t.Fatal("incorrect private set visibility")
	}
	for _, mode := range []string{"expand", "simulate"} {
		body := `{"mode":"` + mode + `","objectSet":{"id":"` + asset.ID + `","revision":1}}`
		result := run(body)
		if len(result.Graph.Nodes) == 0 || mode == "simulate" && (!result.Simulation.CycleAmplified || result.Simulation.TotalAtRiskExposureFen != 4500000000 || result.Simulation.ImpactedNodes[0].NodeID != "ORG-B") {
			t.Fatalf("object set: %+v", result)
		}
		send(bob, body, media, 404, nil)
		send(other, body, media, 404, nil)
		send(alice, strings.Replace(body, `"revision":1`, `"revision":2`, 1), media, 404, nil)
	}
	_, err = store.ExecContext(ctx, `UPDATE entity SET lifecycle_state='archived' WHERE id='ORG-C';
		UPDATE entity SET tenant_id='other' WHERE id='PER-A';
		UPDATE entity_relation SET review_state='pending' WHERE relation_type='credit_obligation';
		UPDATE entity_relation SET lifecycle_state='archived' WHERE relation_type='consolidation';
		UPDATE entity_relation SET tenant_id='other' WHERE relation_type='equity_ownership'`)
	must(err)
	filtered := run(`{"mode":"expand","seedIds":["ORG-A"],"maxHops":1}`)
	if len(filtered.Graph.Edges) != 3 || len(filtered.Graph.Nodes) != 4 {
		t.Fatalf("inactive, pending or cross-tenant links leaked: %+v", filtered.Graph)
	}
	_, err = store.ExecContext(ctx, `WITH RECURSIVE nums(num) AS (SELECT 1 UNION ALL SELECT num+1 FROM nums WHERE num<305)
		INSERT INTO entity (id,entity_type,tenant_id,identity_fields,props,lifecycle_state)
		SELECT 'ORG-extra-'||num,'Organization',?,'{}','{}','active' FROM nums`, tenant)
	must(err)
	dynamic, err := sets.Save(ctx, scope, objectset.Asset{Name: "全部企业", Definition: query.ObjectSet{EntityType: "Organization"}}, false)
	must(err)
	page := run(`{"mode":"expand","objectSet":{"id":"` + dynamic.ID + `","revision":1},"relations":["external_guarantee"]}`)
	if !page.Truncated || !page.Graph.Truncated || len(page.Graph.Nodes) != 300 {
		t.Fatalf("paged object set: %d nodes, truncated=%v", len(page.Graph.Nodes), page.Truncated)
	}
	_, err = store.ExecContext(ctx, `WITH RECURSIVE nums(num) AS (SELECT 1 UNION ALL SELECT num+1 FROM nums WHERE num<10001)
		INSERT INTO entity_relation (relation_id,tenant_id,from_entity_id,relation_type,to_entity_id,review_state,lifecycle_state,effective_from,properties)
		SELECT 'edge-'||num,?,'ORG-A','external_guarantee','ORG-B','approved','active','version-'||num,CASE WHEN num%2=0 THEN '' ELSE NULL END FROM nums`, tenant)
	must(err)
	var large graphreasoning.Overview
	send(alice, "", "", 200, &large)
	if len(large.SeedNodes) != 50 || len(large.InitialGraph.Nodes) != 40 || !large.InitialGraph.Truncated || len(large.InitialGraph.Edges) != 10000 {
		t.Fatalf("unbounded preview: %d seeds, %d nodes, %d edges", len(large.SeedNodes), len(large.InitialGraph.Nodes), len(large.InitialGraph.Edges))
	}
	if !run(`{"mode":"cycles"}`).Truncated {
		t.Fatal("scan ceiling not reported")
	}
}
