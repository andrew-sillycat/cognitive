package main

import (
	"encoding/json"
	"errors"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"dintal.io/harvest/aip/copilot"
	"dintal.io/harvest/aip/logicruntime"
	"dintal.io/harvest/foundry/functions"
	"dintal.io/harvest/foundry/graphreasoning"
	"dintal.io/harvest/foundry/logicassets"
	"dintal.io/harvest/foundry/objectset"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/harvest/platform/authn"
	"dintal.io/harvest/platform/transport"
	"dintal.io/ontology/loader"
	"dintal.io/ontology/overlay"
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
	fnSvc, err := functions.NewService(ctx, db, snap)
	must(err)
	logicStore, err := logicassets.NewStore(ctx, db)
	must(err)
	logicRT := &logicruntime.Runtime{Store: logicStore}
	const tenant = "synthetic-credit"
	service := graphreasoning.New(db, snap, sets)
	assistant, err := copilot.New(ctx, db, snap, nil)
	must(err)
	deps := transport.Deps{
		PilotTenant:      tenant,
		GraphReasoning:   service,
		Copilot:          assistant,
		ObjectSets:       sets,
		Functions:        fnSvc,
		LogicAssets:      logicStore,
		LogicRuntime:     logicRT,
		LocalBrowserDemo: true,
		OSDKDemoTenant:   tenant,
	}
	handler := transport.NewHandler(deps)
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
	if first != send(alice, "", "", 200, nil) || changes() != before || strings.Contains(first, ":null") || !overview.CanWriteSets || !overview.CanWriteGraphs || len(overview.Graphs) != 2 || overview.Sample || len(overview.SeedNodes) != 9 || len(overview.InitialGraph.Edges) != 18 || len(overview.RelationTypes) != 12 {
		t.Fatalf("unexpected overview: %.1200s", first)
	}
	if len(overview.Skeleton.EntityTypes) != 5 || len(overview.Skeleton.Interfaces) != 2 || len(overview.Skeleton.Relations) != 12 || len(overview.Skeleton.Functions) != 3 || len(overview.Skeleton.Rules) != 4 || len(overview.Skeleton.Actions) != 3 {
		t.Fatalf("unexpected ontology skeleton: %+v", overview.Skeleton)
	}
	if len(overview.ReasoningPresets) != 3 || overview.ReasoningPresets[0].ID != "equity_penetration" || overview.ReasoningPresets[0].Label != "股权穿透" || len(overview.ReasoningPresets[0].Verification.BasisLabels) != 3 || overview.ReasoningPresets[1].ID != "guarantee_cycles" || len(overview.ReasoningPresets[1].Variants) != 2 || overview.ReasoningPresets[2].ID != "credit_sandbox" || len(overview.ReasoningPresets[2].Scenarios) != 2 || overview.ReasoningPresets[2].Finance == nil || overview.ReasoningPresets[2].Finance.BreachBps != 8500 {
		t.Fatalf("unexpected reasoning presets: %+v", overview.ReasoningPresets)
	}
	for _, fragment := range []string{`"targetTypes":["Organization"]`, `"relationMode":"exclusive"`, `"weightFields":["share_bps","beneficial_bps"]`, `"amountFields":["amount_fen","guarantee_amount_fen"]`, `"verifiedMatch":"穿透达阈值 · 与人工实控一致"`, `"pickHint":"单击画布中的企业作为穿透目标 · 也可在上方搜索 · Esc 取消"`, `"measured":"连环互保环"`, `"cycleRelation":"external_guarantee"`, `"scenarios":[{"id":"collateral_haircut"`, `"deltaPctBps":-2500`, `"exposureEntity":"CreditFacility"`, `"stageBaseline":"现状基线"`, `"cycleBanner":"检测到三角互保闭环`} {
		if !strings.Contains(first, fragment) {
			t.Fatalf("overview must expose the reasoning preset contract %s: %.600s", fragment, first)
		}
	}
	findSeed := func(id string) graphreasoning.Node {
		for _, n := range overview.SeedNodes {
			if n.ID == id {
				return n
			}
		}
		t.Fatalf("missing seed node %s", id)
		return graphreasoning.Node{}
	}
	finA := findSeed("FIN-A")
	if finA.RiskStatus != "violation" || finA.PrimaryBadge != "阻断: LTV 75%" || !slices.ContainsFunc(finA.RuleVerdicts, func(v graphreasoning.NodeRuleVerdict) bool {
		return v.RuleID == "RULE_FACILITY_COLLATERAL_LTV" && v.State == "violation" && v.Severity == "BLOCK_APPROVAL"
	}) || !slices.ContainsFunc(finA.CandidateActions, func(a graphreasoning.NodeActionCandidate) bool {
		return a.ActionID == "confirm_collateral_ltv_margin" && a.SceneViewID == "credit-facility-review"
	}) {
		t.Fatalf("unexpected FIN-A ontology enrichment: %+v", finA)
	}
	orgB := findSeed("ORG-B")
	if orgB.RiskStatus != "violation" || !slices.Contains(orgB.Interfaces, "CreditSubject") || !slices.Contains(orgB.Interfaces, "GuaranteeProvider") || !slices.ContainsFunc(orgB.RuleVerdicts, func(v graphreasoning.NodeRuleVerdict) bool {
		return v.RuleID == "RULE_CORP_LGFV_REDLINE" && v.State == "violation"
	}) || !slices.ContainsFunc(orgB.CandidateActions, func(a graphreasoning.NodeActionCandidate) bool {
		return a.ActionID == "freeze_lgfv_redline_facility"
	}) {
		t.Fatalf("unexpected ORG-B ontology enrichment: %+v", orgB)
	}
	assetA := findSeed("ASSET-A")
	if !slices.ContainsFunc(assetA.RuleVerdicts, func(v graphreasoning.NodeRuleVerdict) bool {
		return v.RuleID == "RULE_LEASE_WAIVER_TRIGGER" && v.State == "inactive_draft"
	}) {
		t.Fatalf("expected inactive_draft rule on ASSET-A: %+v", assetA.RuleVerdicts)
	}
	assetB := findSeed("ASSET-B")
	if !slices.ContainsFunc(assetB.RuleVerdicts, func(v graphreasoning.NodeRuleVerdict) bool {
		return v.RuleID == "RULE_FACILITY_COLLATERAL_LTV" && v.State == "missing_evidence"
	}) {
		t.Fatalf("expected missing_evidence on unlinked ASSET-B: %+v", assetB.RuleVerdicts)
	}
	var empty, local graphreasoning.Overview
	if strings.Contains(send(other, "", "", 200, &empty), ":null") || len(empty.SeedNodes) != 0 || len(empty.Graphs) != 0 || len(empty.InitialGraph.Edges) != 0 || empty.Sample {
		t.Fatal("authenticated tenant used demo data")
	}
	send(authn.Principal{}, "", "", 200, &local)
	if !local.Sample || len(local.SeedNodes) != 9 || len(local.Graphs) != 2 {
		t.Fatal("loopback demo did not resolve")
	}
	denied := alice
	denied.Permissions = nil
	send(denied, "", "", 403, nil)
	spoofedDemo := alice
	spoofedDemo.TenantID = "local-demo:spoofed"
	send(spoofedDemo, "", "", 401, nil)
	const media = "application/json"
	send(alice, `{"mode":"cycles"}`, "text/plain", 415, nil)
	for _, bad := range []string{`{"mode":"cycles","snapshotId":"untrusted"}`, `{"mode":"cycles","scopeNodeIds":[]}`, `{"mode":"paths","sourceId":"PER-A","targetId":"ASSET-A","thresholdBps":100}`, `{"mode":"cycles","disabledEdgeIds":["r1"]}`, `{"mode":"expand","seedIds":["ORG-A"],"objectSet":{"id":"foreign","revision":1}}`} {
		send(alice, bad, media, 400, nil)
	}
	for _, body := range []string{`{"mode":"cycles","tenant":"other"}`, `{"mode":"cycles"} {}`, `{"mode":"paths","targetId":"ORG-A"}`, `{"mode":"expand","seedIds":["ORG-A"],"maxHops":5}`, `{"mode":"cycles","maxHops":7}`, `{"mode":"penetrate","targetId":"ORG-A","preset":"guarantee_cycles"}`, `{"mode":"cycles","preset":"missing"}`, `{"mode":"simulate","shock":{"entityId":"ASSET-A","property":"appraised_value_fen","deltaPctBps":-10001}}`} {
		send(alice, body, media, 400, nil)
	}
	send(other, `{"mode":"paths","sourceId":"PER-A","targetId":"ORG-A"}`, media, 404, nil)
	paths := run(`{"mode":"paths","sourceId":"PER-B","targetId":"FIN-A","relations":["kinship","actual_control","credit_obligation"]}`)
	if len(paths.Paths) != 1 || paths.Paths[0].Hops != 3 || !strings.Contains(paths.Paths[0].Summary, "←[") || len(paths.Graph.Nodes) != 4 || len(paths.Graph.Edges) != 3 {
		t.Fatalf("path: %+v", paths)
	}
	for _, body := range []string{`{"mode":"penetrate","targetId":"ORG-A","sourceId":"PER-A"}`, `{"mode":"penetrate","targetId":"ORG-A","sourceId":"PER-A","relations":["equity_ownership","actual_control"]}`, `{"mode":"penetrate","targetId":"ORG-A","sourceId":"PER-A","preset":"equity_penetration"}`} {
		result := run(body)
		if result.Penetration == nil || len(result.Penetration.Holders) != 1 {
			t.Fatalf("penetration: %+v", result)
		}
		holder := result.Penetration.Holders[0]
		if holder.HolderID != "PER-A" || holder.DirectBps != 2500 || holder.IndirectBps != 4800 || holder.TotalBps != 7300 || !holder.ExceedsControlThreshold || !holder.HumanControlVerified || holder.VerificationState != "verified_match" || len(holder.Paths) != 2 || !slices.ContainsFunc(holder.Paths, func(path graphreasoning.PenetrationPath) bool { return path.Formula == "80.00% × 60.00% = 48.00%" }) {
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
	if facility.FacilityID != "FIN-A" || facility.BeforeCollateral != 6000000000 || facility.AfterCollateral != 4500000000 || facility.BeforeLtvBps != 7500 || facility.AfterLtvBps != 10000 || facility.BeforeState != "breach" || facility.AfterState != "breach" || facility.RuleID != "RULE_FACILITY_COLLATERAL_LTV" || facility.EffectiveLimitFen != 3150000000 || facility.AfterShortfallFen != 1350000000 {
		t.Fatalf("facility: %+v", facility)
	}
	if !slices.ContainsFunc(simulation.ActionProposals, func(p graphreasoning.ActionProposal) bool {
		return p.ActionID == "confirm_collateral_ltv_margin" && p.TargetID == "FIN-A"
	}) {
		t.Fatalf("expected confirm_collateral_ltv_margin proposal: %+v", simulation.ActionProposals)
	}
	// Simulate executing Ontology Action confirm_collateral_ltv_margin in-memory -> LTV drops to 7000 bps (pass) with zero DB writes!
	var remediatedResp graphreasoning.QueryResponse
	rawRemediated := send(alice, `{"mode":"simulate","shock":{"entityId":"ASSET-A","property":"appraised_value_fen","deltaPctBps":-2500},"actionSimulation":{"actionId":"confirm_collateral_ltv_margin","targetId":"FIN-A","parameters":{"adjusted_exposure_fen":3150000000,"supplement_margin_bps":3700}}}`, "application/json; charset=utf-8", 200, &remediatedResp)
	if strings.Contains(rawRemediated, ":null") {
		t.Fatalf("unexpected null in remediated simulation json: %.1200s", rawRemediated)
	}
	remediated := remediatedResp.Simulation
	if remediated == nil || len(remediated.FacilityImpacts) != 1 {
		t.Fatalf("remediated facility: %+v", remediated)
	}
	remFac := remediated.FacilityImpacts[0]
	if remFac.BeforeLtvBps != 7500 || remFac.ShockedLtvBps != 10000 || remFac.AfterLtvBps != 7000 ||
		remFac.BeforeState != "breach" || remFac.ShockedState != "breach" || remFac.AfterState != "pass" ||
		remFac.BeforeCollateral != 6000000000 || remFac.ShockedCollateral != 4500000000 || remFac.AfterCollateral != 4500000000 ||
		remFac.BeforeShortfallFen != 300000000 || remFac.ShockedShortfallFen != 1350000000 || remFac.AfterShortfallFen != 0 {
		t.Fatalf("expected 3-state facility metrics (7500->10000->7000): %+v", remFac)
	}
	if len(simulation.Stages) != 3 || !simulation.Stages[0].Applied || !simulation.Stages[1].Applied || simulation.Stages[2].Applied {
		t.Fatalf("expected baseline+shocked applied and remediated unapplied without action: %+v", simulation.Stages)
	}
	if len(remediated.Stages) != 3 || !remediated.Stages[2].Applied ||
		remediated.Stages[0].AggregateLtvBps != 7500 || remediated.Stages[1].AggregateLtvBps != 10000 || remediated.Stages[2].AggregateLtvBps != 7000 ||
		remediated.Stages[0].FacilityBreachCount != 1 || remediated.Stages[1].FacilityBreachCount != 1 || remediated.Stages[2].FacilityBreachCount != 0 {
		t.Fatalf("expected 3-stage aggregate snapshots (7500->10000->7000): %+v", remediated.Stages)
	}
	if !slices.ContainsFunc(remediated.RuleTransitions, func(rt graphreasoning.RuleTransition) bool {
		return rt.NodeID == "FIN-A" && rt.RuleID == "RULE_FACILITY_COLLATERAL_LTV" && rt.BeforeState == "violation" && rt.ShockedState == "violation" && rt.AfterState == "pass" && rt.ResolvedByAction
	}) {
		t.Fatalf("expected rule transition violation -> violation -> pass: %+v", remediated.RuleTransitions)
	}
	// Generalized Ontology property shock on Organization.net_assets_fen (-70%: 8,500万 -> 2,550万 < 3,000万) flips RULE_MFG_NET_ASSETS_GATE pass -> violation!
	orgShock := run(`{"mode":"simulate","shock":{"entityId":"ORG-A","property":"net_assets_fen","deltaPctBps":-7000},"maxHops":1}`).Simulation
	if orgShock == nil || !slices.ContainsFunc(orgShock.RuleTransitions, func(rt graphreasoning.RuleTransition) bool {
		return rt.NodeID == "ORG-A" && rt.RuleID == "RULE_MFG_NET_ASSETS_GATE" && rt.BeforeState == "pass" && rt.AfterState == "violation"
	}) {
		t.Fatalf("expected ORG-A net_assets_fen shock rule transition: %+v", orgShock)
	}
	noShock := run(`{"mode":"simulate","seedIds":["ASSET-A"],"actionSimulation":{"actionId":"confirm_collateral_ltv_margin","targetId":"FIN-A","parameters":{"adjusted_exposure_fen":3150000000,"supplement_margin_bps":3700}}}`).Simulation
	if noShock == nil || !noShock.ReadOnly || len(noShock.FacilityImpacts) != 1 || noShock.FacilityImpacts[0].AfterLtvBps != 5250 {
		t.Fatalf("action-only preview must use the original valuation: %+v", noShock)
	}
	var exposure int64
	must(store.QueryRowContext(ctx, `SELECT json_extract(props,'$.exposure_amount_fen') FROM entity WHERE id='FIN-A'`).Scan(&exposure))
	if exposure != 4500000000 {
		t.Fatal("preview changed the facility")
	}
	var original int64
	must(store.QueryRowContext(ctx, `SELECT json_extract(props,'$.appraised_value_fen') FROM entity WHERE tenant_id=? AND id=?`, tenant, "ASSET-A").Scan(&original))
	if original != 6000000000 || changes() != before {
		t.Fatal("read-only queries mutated the database")
	}
	t.Run("page skills", func(t *testing.T) {
		checkGraphSkills(t, handler, bob, other, first, run)
	})
	t.Run("frozen credit branches", func(t *testing.T) {
		checkCreditBranches(t, db, deps.GraphService(), snap, graphreasoning.Scope{Tenant: tenant, Org: "demo", User: "alice", DataTenant: tenant})
	})
	t.Run("validity and canvas budget", func(t *testing.T) {
		const paths = `{"mode":"paths","sourceId":"PER-A","targetId":"ASSET-A","maxHops":3,"scopeNodeIds":["PER-A","ORG-A","ASSET-A"]}`
		original := run(paths)
		if original.Truncated || len(original.Paths) != 3 || len(original.Graph.Edges) != 4 {
			t.Fatal("expected three distinct two-hop paths on four edges")
		}
		const cycles = `{"mode":"cycles","preset":"guarantee_cycles","anchorId":"ORG-B","scopeNodeIds":["ORG-A","ORG-B","ORG-C"]}`
		if r := run(cycles); r.Truncated || len(r.Cycles) != 1 || !slices.Equal(r.Cycles[0].EdgeIDs, ring.EdgeIDs) {
			t.Fatal("missing initial scoped cycle")
		}
		changed, err := db.ExecContext(ctx, "UPDATE entity_relation SET effective_from='2020-01-01',effective_to='2021-01-01' WHERE tenant_id=? AND relation_type='external_guarantee' AND from_entity_id='ORG-C' AND to_entity_id='ORG-B'", tenant)
		must(err)
		num, err := changed.RowsAffected()
		must(err)
		if num != 1 {
			t.Fatal(num)
		}
		expired := run(cycles)
		if len(expired.Cycles) != 0 || expired.Truncated {
			t.Errorf("expired relation: %d cycles, truncated=%t", len(expired.Cycles), expired.Truncated)
		}
		t.Logf("K04 with one expired approved edge count=%d truncated=%v", len(expired.Cycles), expired.Truncated)
		_, err = db.ExecContext(ctx, "UPDATE entity_relation SET effective_to=NULL WHERE tenant_id=? AND relation_type='external_guarantee' AND from_entity_id='ORG-C' AND to_entity_id='ORG-B'", tenant)
		must(err)
		for _, id := range []string{"TEMP-1", "TEMP-2"} {
			_, err = db.ExecContext(ctx, "INSERT INTO entity(id,entity_type,tenant_id,identity_fields,props,lifecycle_state) VALUES(?,'Organization',?,'{}','{}','active')", id, tenant)
			must(err)
		}
		_, err = db.ExecContext(ctx, "WITH RECURSIVE ids(n) AS (SELECT 1 UNION ALL SELECT n+1 FROM ids WHERE n<10000) INSERT INTO entity_relation (relation_id,tenant_id,from_entity_id,relation_type,to_entity_id,review_state,lifecycle_state,effective_from,properties) SELECT printf('!extra-%05d',n),?,'TEMP-1','external_guarantee','TEMP-2','approved','active',datetime('2010-01-01', '+'||n||' seconds'),'{}' FROM ids", tenant)
		must(err)
		after := run(paths)
		if after.Truncated || !reflect.DeepEqual(original.Paths, after.Paths) || !reflect.DeepEqual(original.Graph.Edges, after.Graph.Edges) {
			t.Fatalf("unrelated rows displaced the paths: %v", after.Paths)
		}
		t.Logf("K01 across 10,000 unrelated edges: %d paths, %d distinct edges", len(after.Paths), len(after.Graph.Edges))
		clipped := run(cycles)
		if len(clipped.Cycles) != 1 || clipped.Truncated || !slices.Equal(clipped.Cycles[0].EdgeIDs, ring.EdgeIDs) {
			t.Errorf("unrelated rows displaced the ring: %d cycles, truncated=%t", len(clipped.Cycles), clipped.Truncated)
		}

		// Exactly 10,000 one-way edges fit the scan. Expansion has a separate 600-edge display budget.
		if r := run(`{"mode":"cycles","anchorId":"TEMP-1","scopeNodeIds":["TEMP-1","TEMP-2"]}`); r.Truncated || len(r.Cycles) != 0 {
			t.Error("exact scan budget was marked incomplete")
		}
		if r := run(`{"mode":"expand","seedIds":["TEMP-1"],"scopeNodeIds":["TEMP-1","TEMP-2"],"maxHops":1}`); !r.Truncated || len(r.Graph.Edges) != 600 || len(r.Warnings) == 0 {
			t.Errorf("display budget: %d edges truncated=%t", len(r.Graph.Edges), r.Truncated)
		}
		if r := run(`{"mode":"cycles","anchorId":"ORG-B"}`); !r.Truncated || len(r.Warnings) == 0 {
			t.Error("global scan must report an incomplete result")
		}
		page := copilot.GraphPage{Domain: overview.Domain, Version: overview.ModelVersion, GraphID: "GRAPH_QINGCHUAN_RING_DD", Revision: 1}
		c := requestGraphSkill(t, handler, bob, "青川集团卷入了哪些互保环", page, 200)
		turn := c.Turns[0]
		if c.Preview == nil || !c.Preview.Result.Truncated || !turn.Skill.Truncated || !strings.Contains(turn.Answer, "不足以排除闭环") || strings.Contains(turn.Answer, "0 个闭环") {
			t.Errorf("incomplete graph presented as definitive: %s", turn.Answer)
		}
		_, err = db.ExecContext(ctx, "UPDATE entity_relation SET relation_id='z' || relation_id WHERE relation_id LIKE '!extra-%'")
		must(err)
		if r := run(paths); r.Truncated || !reflect.DeepEqual(original.Paths, r.Paths) {
			t.Errorf("changing the sort order of unrelated edges changed the paths: %v", r.Paths)
		}
		partial := run(`{"mode":"penetrate","targetId":"ORG-A","sourceId":"PER-A","preset":"equity_penetration"}`)
		if !partial.Truncated || partial.Penetration == nil || len(partial.Penetration.Holders) != 1 || partial.Penetration.Holders[0].VerificationState != "incomplete" {
			t.Fatal("K03 must withhold its verification verdict on a partial scan")
		}
		// Move the same edges inside the saved canvas. Never freeze a partial baseline.
		_, err = db.ExecContext(ctx, `UPDATE entity_relation SET from_entity_id='ORG-A',to_entity_id='ORG-B' WHERE relation_id LIKE 'z!extra-%'`)
		must(err)
		scope := graphreasoning.Scope{Tenant: tenant, Org: "demo", User: "alice", DataTenant: tenant}
		ref := graphreasoning.CanvasRef{GraphID: page.GraphID, Revision: page.Revision}
		if b, err := deps.GraphService().FreezeGraph(ctx, scope, ref); b != nil || !errors.Is(err, overlay.ErrSnapshot) {
			t.Fatalf("over-budget snapshot: branch=%v err=%v", b != nil, err)
		}
		_, err = db.ExecContext(ctx, `DELETE FROM entity_relation WHERE relation_id LIKE 'z!extra-%'; DELETE FROM entity WHERE id IN ('TEMP-1','TEMP-2')`)
		must(err)
	})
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
		SELECT 'edge-'||num,?,'ORG-A','external_guarantee','ORG-B','approved','active',datetime('2011-01-01','+'||num||' seconds'),CASE WHEN num%2=0 THEN '' ELSE NULL END FROM nums`, tenant)
	must(err)
	var large graphreasoning.Overview
	send(alice, "", "", 200, &large)
	if len(large.SeedNodes) != 50 || len(large.InitialGraph.Nodes) != 40 || !large.InitialGraph.Truncated || len(large.InitialGraph.Edges) != 10000 {
		t.Fatalf("unbounded preview: %d seeds, %d nodes, %d edges", len(large.SeedNodes), len(large.InitialGraph.Nodes), len(large.InitialGraph.Edges))
	}
	if !run(`{"mode":"cycles"}`).Truncated {
		t.Fatal("scan ceiling not reported")
	}

	// Subgraph Instance Management, Template Instantiation, Live Hydration, and Scoped Reasoning
	sendCustom := func(user authn.Principal, method, path, body string, status int, target any) string {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.RemoteAddr = "127.0.0.1:1234"
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		if user.Subject != "" {
			req = req.WithContext(authn.WithPrincipal(ctx, user))
		}
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, req)
		if recorder.Code != status {
			t.Fatalf("%s %s: %d want %d: %.1200s", method, path, recorder.Code, status, recorder.Body.String())
		}
		if target != nil {
			must(json.Unmarshal(recorder.Body.Bytes(), target))
		}
		return recorder.Body.String()
	}

	// Select a row beyond the 40-item overview without widening the tenant scope.
	const neighbors = "/api/cognitive/graph-reasoning/neighborhood?id="
	var direct graphreasoning.Subgraph
	sendCustom(bob, "GET", neighbors+"ORG-extra-99&entityType=Organization", "", 200, &direct)
	if len(direct.Nodes) != 1 || direct.Nodes[0].ID != "ORG-extra-99" {
		t.Fatalf("missing focused object outside overview: %+v", direct.Nodes)
	}
	sendCustom(bob, "GET", neighbors+"ORG-A&entityType=Organization", "", 200, &direct)
	if len(direct.Edges) == 0 || !direct.Truncated {
		t.Fatal("expected a bounded, nonempty direct neighborhood")
	}
	for _, edge := range direct.Edges {
		if edge.From != "ORG-A" && edge.To != "ORG-A" {
			t.Fatalf("unrelated edge %v", edge)
		}
	}
	sendCustom(bob, "GET", neighbors+"ORG-B&entityType=NaturalPerson", "", 404, nil)
	sendCustom(other, "GET", neighbors+"ORG-B", "", 404, nil)
	sendCustom(bob, "GET", neighbors+"ORG-C", "", 404, nil)
	sendCustom(bob, "GET", neighbors, "", 400, nil)

	// 1. Live hydration of seeded graph reflects archived ORG-C in staleNodeIds!
	var hydratedSeed graphreasoning.HydratedGraphResponse
	rawHydrated := sendCustom(alice, "GET", "/api/cognitive/graph-reasoning/graphs?id=GRAPH_QINGCHUAN_RING_DD", "", 200, &hydratedSeed)
	if strings.Contains(rawHydrated, ":null") || !slices.Contains(hydratedSeed.StaleNodeIDs, "ORG-C") || !slices.Contains(hydratedSeed.StaleNodeIDs, "PER-A") {
		t.Fatalf("expected archived ORG-C and moved PER-A in staleNodeIds: %+v", hydratedSeed)
	}

	// 2. Polymorphic CreditSubject template instantiation around ORG-B (Organization) & PER-B (NaturalPerson)
	var tplHydrated, tplPerson graphreasoning.HydratedGraphResponse
	sendCustom(alice, "GET", "/api/cognitive/graph-reasoning/graphs?id=TPL_CORP_CREDIT_3HOP&rootId=ORG-B", "", 200, &tplHydrated)
	if len(tplHydrated.Hydrated.Nodes) == 0 {
		t.Fatalf("expected template instantiation nodes: %+v", tplHydrated)
	}
	sendCustom(alice, "GET", "/api/cognitive/graph-reasoning/graphs?id=TPL_CORP_CREDIT_3HOP&rootId=PER-B", "", 200, &tplPerson)
	if len(tplPerson.Hydrated.Nodes) == 0 {
		t.Fatalf("expected polymorphic NaturalPerson template instantiation: %+v", tplPerson)
	}
	sendCustom(alice, "GET", "/api/cognitive/graph-reasoning/graphs?id=TPL_CORP_CREDIT_3HOP&rootId=FIN-A", "", 400, nil)

	// 3. Private subgraph CRUD, optimistic concurrency 409, bob read-only 403 & isolation 404
	var savedV1, savedV2 graphreasoning.GraphInstance
	sendCustom(bob, "POST", "/api/cognitive/graph-reasoning/graphs", `{"action":"save","graph":{"name":"越权保存","nodeIds":["ORG-A"]}}`, 403, nil)
	sendCustom(alice, "POST", "/api/cognitive/graph-reasoning/graphs", `{"action":"save","graph":{"name":"青川私有排查底稿","shared":false,"nodeIds":["ORG-A","ORG-B"],"annotations":[{"targetId":"ORG-A","targetKind":"node","label":"核心借款人","tone":"info"}]}}`, 200, &savedV1)
	if savedV1.Revision != 1 || !savedV1.Mine || savedV1.NodeCount != 2 {
		t.Fatalf("unexpected v1: %+v", savedV1)
	}
	sendCustom(bob, "GET", "/api/cognitive/graph-reasoning/graphs?id="+savedV1.ID, "", 404, nil)
	sendCustom(other, "GET", "/api/cognitive/graph-reasoning/graphs?id="+savedV1.ID, "", 404, nil)

	// Update to v2 (shared=true) -> bob can now read, stale v1 update returns 409; also test unified scenario persistence with actionSimulation, objectSet, and archived ORG-C tolerance!
	sendCustom(alice, "POST", "/api/cognitive/graph-reasoning/graphs", `{"action":"save","graph":{"id":"`+savedV1.ID+`","revision":1,"name":"青川共享排查底稿","shared":true,"nodeIds":["ORG-A","ORG-B","FIN-A"],"scenarios":[{"id":"SCEN_ACT_1","name":"厂房折价并核定增信","shockKind":"property","entityId":"ASSET-A","property":"appraised_value_fen","deltaPctBps":-2500,"maxHops":3,"actionSimulation":{"actionId":"confirm_collateral_ltv_margin","targetId":"FIN-A","parameters":{"adjusted_exposure_fen":3150000000,"supplement_margin_bps":3700}}},{"id":"SCEN_SET_1","name":"私有风险源批量传染","shockKind":"contagion","objectSet":{"id":"`+asset.ID+`","revision":1},"maxHops":3},{"id":"SCEN_ARCHIVED_ORGC","name":"历史归档主体情景","shockKind":"contagion","entityId":"ORG-C","maxHops":2}]}}`, 200, &savedV2)
	if savedV2.Revision != 2 || savedV2.NodeCount != 3 || len(savedV2.Scenarios) != 3 || savedV2.Scenarios[0].ActionSimulation == nil || savedV2.Scenarios[1].ObjectSet == nil {
		t.Fatalf("unexpected v2 with unified scenarios: %+v", savedV2)
	}
	// Invalid scenario inputs: cross-tenant PER-A -> 404, wrong action target entity type -> 400, contagion with both entityId and objectSet -> 400
	sendCustom(alice, "POST", "/api/cognitive/graph-reasoning/graphs", `{"action":"save","graph":{"name":"跨租户情景","nodeIds":["ORG-A"],"scenarios":[{"name":"越界","shockKind":"contagion","entityId":"PER-A","maxHops":2}]}}`, 404, nil)
	sendCustom(alice, "POST", "/api/cognitive/graph-reasoning/graphs", `{"action":"save","graph":{"name":"错类型行动","nodeIds":["ORG-A"],"scenarios":[{"name":"错目标","shockKind":"property","entityId":"ASSET-A","property":"appraised_value_fen","deltaPctBps":-1000,"maxHops":2,"actionSimulation":{"actionId":"confirm_collateral_ltv_margin","targetId":"ORG-A","parameters":{"adjusted_exposure_fen":3150000000,"supplement_margin_bps":3700}}}]}}`, 400, nil)
	sendCustom(alice, "POST", "/api/cognitive/graph-reasoning/graphs", `{"action":"save","graph":{"name":"双风险源冲突","nodeIds":["ORG-A"],"scenarios":[{"name":"冲突","shockKind":"contagion","entityId":"ORG-B","objectSet":{"id":"`+asset.ID+`","revision":1},"maxHops":2}]}}`, 400, nil)
	sendCustom(alice, "POST", "/api/cognitive/graph-reasoning/graphs", `{"action":"save","graph":{"id":"`+savedV1.ID+`","revision":1,"name":"旧版本冲突","shared":true,"nodeIds":["ORG-A"]}}`, 409, nil)
	var bobRead graphreasoning.HydratedGraphResponse
	rawBobRead := sendCustom(bob, "GET", "/api/cognitive/graph-reasoning/graphs?id="+savedV1.ID, "", 200, &bobRead)
	if strings.Contains(rawBobRead, ":null") || bobRead.Instance.Mine || len(bobRead.History) != 1 || bobRead.History[0].Revision != 2 {
		t.Fatalf("bob should see shared v2 only (not private v1) without :null: %+v", bobRead)
	}
	// bob cannot access alice's private objectSet SCEN_SET_1, nor archived ORG-C SCEN_ARCHIVED_ORGC -> both surface in staleScenarioIds without failing HydrateGraph!
	if !slices.Contains(bobRead.StaleScenarioIDs, "SCEN_SET_1") || !slices.Contains(bobRead.StaleScenarioIDs, "SCEN_ARCHIVED_ORGC") {
		t.Fatalf("expected SCEN_SET_1 and SCEN_ARCHIVED_ORGC in bobRead.StaleScenarioIDs: %+v", bobRead.StaleScenarioIDs)
	}
	// writable non-owner charlie cannot reference alice's private objectSet when saving charlie's own graph -> 404
	charliePre := alice
	charliePre.Subject = "charlie"
	sendCustom(charliePre, "POST", "/api/cognitive/graph-reasoning/graphs", `{"action":"save","graph":{"name":"盗用私有对象集","nodeIds":["ORG-A"],"scenarios":[{"name":"越权集","shockKind":"contagion","objectSet":{"id":"`+asset.ID+`","revision":1},"maxHops":2}]}}`, 404, nil)
	// Hidden private v1 must remain 404 even when explicitly requested via ?revision=1
	sendCustom(bob, "GET", "/api/cognitive/graph-reasoning/graphs?id="+savedV1.ID+"&revision=1", "", 404, nil)

	// Writable non-owner (charlie) cannot update or archive alice's shared subgraph, nor squat/probe custom IDs over HTTP
	charlie := alice
	charlie.Subject = "charlie"
	sendCustom(charlie, "POST", "/api/cognitive/graph-reasoning/graphs", `{"action":"save","graph":{"id":"`+savedV1.ID+`","revision":2,"name":"篡改他人共享图","shared":true,"nodeIds":["ORG-A"]}}`, 404, nil)
	sendCustom(charlie, "POST", "/api/cognitive/graph-reasoning/graphs", `{"action":"archive","graph":{"id":"`+savedV1.ID+`","revision":2}}`, 404, nil)
	sendCustom(charlie, "POST", "/api/cognitive/graph-reasoning/graphs", `{"action":"save","graph":{"id":"`+savedV1.ID+`","name":"探测私有ID","nodeIds":["ORG-A"]}}`, 400, nil)

	// Foreign/invalid edgeIds and annotation targets are rejected; >1000 parallel edges between ORG-A and ORG-B cap at 1000 and re-save cleanly
	sendCustom(alice, "POST", "/api/cognitive/graph-reasoning/graphs", `{"action":"save","graph":{"name":"伪造边","nodeIds":["ORG-A"],"edgeIds":["foreign-edge"]}}`, 404, nil)
	sendCustom(alice, "POST", "/api/cognitive/graph-reasoning/graphs", `{"action":"save","graph":{"name":"伪造批注目标","nodeIds":["ORG-A"],"annotations":[{"targetId":"OTHER-NODE","targetKind":"node","label":"非法"}]}}`, 400, nil)
	var denseV1, denseV2 graphreasoning.GraphInstance
	sendCustom(alice, "POST", "/api/cognitive/graph-reasoning/graphs", `{"action":"save","graph":{"name":"高密平行边底稿","nodeIds":["ORG-A","ORG-B"]}}`, 200, &denseV1)
	if denseV1.EdgeCount != 1000 {
		t.Fatalf("expected auto-filled edges capped at 1000, got %d", denseV1.EdgeCount)
	}
	reSaveBytes, _ := json.Marshal(map[string]any{"action": "save", "graph": denseV1})
	sendCustom(alice, "POST", "/api/cognitive/graph-reasoning/graphs", string(reSaveBytes), 200, &denseV2)
	if denseV2.Revision != 2 {
		t.Fatalf("expected re-save of 1000-edge subgraph to succeed at v2, got %+v", denseV2)
	}

	// 4. Node search endpoint & subgraph-scoped query
	var searchOut struct {
		Nodes []graphreasoning.Node `json:"nodes"`
	}
	sendCustom(alice, "GET", "/api/cognitive/graph-reasoning/nodes?q=青川&entityType=Organization", "", 200, &searchOut)
	if len(searchOut.Nodes) < 2 {
		t.Fatalf("expected Organization search hits: %+v", searchOut.Nodes)
	}
	sendCustom(alice, "GET", "/api/cognitive/graph-reasoning/nodes?interface=GuaranteeProvider&q=厂房", "", 200, &searchOut)
	if len(searchOut.Nodes) != 1 || searchOut.Nodes[0].ID != "ASSET-A" {
		t.Fatalf("expected polymorphic GuaranteeProvider search hit ASSET-A: %+v", searchOut.Nodes)
	}
	sendCustom(alice, "GET", "/api/cognitive/graph-reasoning/nodes?interface=UnknownInterface", "", 400, nil)
	scoped := run(`{"mode":"paths","sourceId":"ORG-A","targetId":"ORG-B","scopeNodeIds":["ORG-A","ORG-B"],"relations":["external_guarantee"]}`)
	if len(scoped.Paths) == 0 {
		t.Fatalf("expected scoped path between ORG-A and ORG-B: %+v", scoped)
	}

	// 5. Archive subgraph -> subsequent GET (including explicit ?revision=2) returns 404
	sendCustom(alice, "POST", "/api/cognitive/graph-reasoning/graphs", `{"action":"archive","graph":{"id":"`+savedV1.ID+`","revision":2}}`, 200, nil)
	sendCustom(alice, "GET", "/api/cognitive/graph-reasoning/graphs?id="+savedV1.ID, "", 404, nil)
	sendCustom(alice, "GET", "/api/cognitive/graph-reasoning/graphs?id="+savedV1.ID+"&revision=2", "", 404, nil)
	sendCustom(bob, "GET", "/api/cognitive/graph-reasoning/graphs?id="+savedV1.ID+"&revision=2", "", 404, nil)
}
