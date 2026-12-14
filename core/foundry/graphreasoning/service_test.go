package graphreasoning

import (
	"database/sql"
	"fmt"
	"maps"
	"slices"
	"testing"
)

func TestScalarProperties(t *testing.T) {
	for _, raw := range []sql.NullString{{}, {Valid: true}, {Valid: true, String: "null"}} {
		props, err := scalars(raw)
		if err != nil || props == nil || len(props) != 0 {
			t.Fatalf("%v: %v", props, err)
		}
	}
	props, err := scalars(sql.NullString{Valid: true, String: `{"name":"A","count":6000000000,"ratio":0.5,"verified":true,"nested":{"x":1},"list":[1],"unsafe":9007199254740992}`})
	if err != nil || !maps.Equal(props, map[string]any{"name": "A", "count": int64(6000000000), "ratio": 0.5, "verified": true}) {
		t.Fatalf("%v: %v", props, err)
	}
}

func testGraph(edges ...Edge) *graph {
	data := &graph{nodes: map[string]Node{}, edges: edges}
	for _, edge := range edges {
		for _, id := range []string{edge.From, edge.To} {
			data.nodes[id] = Node{ID: id, Label: id}
		}
	}
	return data
}

func TestExpandAndPathLimits(t *testing.T) {
	edges := []Edge{{ID: "direct", From: "A", To: "Z"}}
	for index := 350; index > 0; index-- {
		id := fmt.Sprintf("M%03d", index)
		edges = append(edges, Edge{ID: "start" + id, From: "A", To: id}, Edge{ID: "end" + id, From: id, To: "Z"})
	}
	data := testGraph(edges...)
	result := &QueryResponse{}
	data.search(t.Context(), QueryRequest{Mode: "paths", SourceID: "A", TargetID: "Z", Direction: "outbound", MaxHops: 6}, result)
	if !result.Graph.Truncated || len(result.Paths) != 50 || result.Paths[0].Hops != 1 || result.Paths[49].NodeIDs[1] != "M049" || len(result.Graph.Nodes) != 51 || len(result.Graph.Edges) != 99 {
		t.Fatalf("unexpected paths: %d, nodes: %d", len(result.Paths), len(result.Graph.Nodes))
	}
	data = testGraph(edges...)
	preview, _ := data.expand([]string{"Z"}, QueryRequest{Mode: "expand", Direction: "outbound", MaxHops: 1})
	if preview.Truncated || len(preview.Nodes) != 1 || len(preview.Edges) != 0 {
		t.Fatal("wrong direction")
	}
	preview, _ = data.expand([]string{"Z"}, QueryRequest{Mode: "expand", Direction: "inbound", MaxHops: 1})
	if !preview.Truncated || len(preview.Nodes) != 300 || len(preview.Edges) != 299 {
		t.Fatal("node cap")
	}
	for index := range edges {
		edges[index].From, edges[index].To = "A", "Z"
	}
	preview, _ = testGraph(edges...).expand([]string{"A"}, QueryRequest{Mode: "expand", Direction: "both", MaxHops: 1})
	if !preview.Truncated || len(preview.Edges) != 600 {
		t.Fatal("edge cap")
	}
}

func TestPathsOrderBeforeTruncation(t *testing.T) {
	edges := []Edge{{ID: "via-B", From: "A", To: "B"}, {ID: "via-C", From: "A", To: "C"}, {ID: "from-B", From: "B", To: "Z"}, {ID: "from-C", From: "C", To: "Z"}}
	for index := range 26 {
		edges = append(edges, Edge{ID: fmt.Sprintf("first-%02d", index), From: "S", To: "A"})
	}
	result := &QueryResponse{}
	testGraph(edges...).search(t.Context(), QueryRequest{Mode: "paths", SourceID: "S", TargetID: "Z", Direction: "outbound", MaxHops: 3}, result)
	if !result.Graph.Truncated || len(result.Paths) != 50 || result.Paths[25].NodeIDs[2] != "B" || result.Paths[26].NodeIDs[2] != "C" {
		t.Fatal("parallel relations displaced a lexicographically earlier path")
	}
}

func TestDirectedCycles(t *testing.T) {
	data := testGraph(
		Edge{ID: "ab", From: "A", To: "B", RelationType: guarantee, Properties: map[string]any{"guarantee_amount_fen": int64(15)}},
		Edge{ID: "ba", From: "B", To: "A", RelationType: guarantee, Properties: map[string]any{"amount_fen": int64(20)}},
		Edge{ID: "bb", From: "B", To: "B", RelationType: guarantee},
		Edge{ID: "bc", From: "B", To: "C", RelationType: guarantee},
		Edge{ID: "ca", From: "C", To: "A", RelationType: guarantee})
	result := &QueryResponse{}
	data.search(t.Context(), QueryRequest{Mode: "cycles", MaxHops: 2, Relations: []string{guarantee}}, result)
	if len(result.Cycles) != 1 || !slices.Equal(result.Cycles[0].NodeIDs, []string{"A", "B", "A"}) || result.Cycles[0].TotalAmountFen != 35 || result.Cycles[0].MinAmountFen != 15 {
		t.Fatalf("%+v", result)
	}
	if data.guaranteeCycle(map[string]bool{"B": true, "C": true}) || !data.guaranteeCycle(map[string]bool{"A": true, "B": true}) {
		t.Fatal("cycle outside affected nodes")
	}
}

func TestPenetrationFallbackAndMissingWeight(t *testing.T) {
	data := testGraph(
		Edge{ID: "control", From: "P", To: "A", RelationType: "actual_control", Properties: map[string]any{"beneficial_bps": int64(5000)}},
		Edge{ID: "missing", From: "Q", To: "A", RelationType: "actual_control"})
	result := &QueryResponse{}
	data.search(t.Context(), QueryRequest{Mode: "penetrate", TargetID: "A", MaxHops: 3}, result)
	if len(result.Penetration.Holders) != 1 || !result.Penetration.Holders[0].ExceedsControlThreshold || len(result.Warnings) != 1 || len(result.Graph.Edges) != 1 {
		t.Fatalf("%+v", result)
	}
	for index, bps := range []int64{3333, 3333, 9000} {
		ids := []string{"P", "B", "C", "A"}
		data.edges = append(data.edges, Edge{ID: ids[index], From: ids[index], To: ids[index+1], RelationType: "equity_ownership", Properties: map[string]any{"custom_bps": bps}})
		data.nodes[ids[index]] = Node{ID: ids[index]}
	}
	result = &QueryResponse{}
	data.search(t.Context(), QueryRequest{Mode: "penetrate", SourceID: "P", TargetID: "A", WeightField: "custom_bps", MaxHops: 3}, result)
	if len(result.Penetration.Holders) != 1 || result.Penetration.Holders[0].IndirectBps != 999 || len(result.Graph.Edges) != 3 {
		t.Fatalf("%+v", result.Penetration)
	}
}

func TestSimulationOverrideAndLTV(t *testing.T) {
	for _, test := range []struct {
		exposure int64
		state    string
	}{{7000, "pass"}, {7001, "warn"}, {8500, "warn"}, {8501, "breach"}} {
		ratio, state, err := ltv(test.exposure, 10000)
		if err != nil || state != test.state || ratio != test.exposure {
			t.Fatalf("%d: %s %v", ratio, state, err)
		}
	}
	data := testGraph(Edge{ID: "one", From: "A", To: "F", RelationType: "facility_mitigation"}, Edge{ID: "two", From: "B", To: "F", RelationType: "facility_mitigation"})
	for _, id := range []string{"A", "B"} {
		data.nodes[id] = Node{ID: id, EntityType: "CollateralAsset", Properties: map[string]any{"appraised_value_fen": int64(3000000000)}}
	}
	data.nodes["F"] = Node{ID: "F", EntityType: "CreditFacility", Properties: map[string]any{"exposure_amount_fen": int64(4500000000)}}
	value := int64(1500000000)
	out := &QueryResponse{}
	err := data.simulate([]string{"A"}, QueryRequest{Mode: "simulate", MaxHops: 1, Shock: &ShockSpec{EntityID: "A", Property: "appraised_value_fen", OverrideValue: &value}}, out)
	if err != nil || len(out.Simulation.FacilityImpacts) != 1 || out.Simulation.FacilityImpacts[0].AfterLtvBps != 10000 || data.nodes["A"].Properties["appraised_value_fen"] != int64(3000000000) {
		t.Fatalf("%+v %v", out.Simulation, err)
	}
}
