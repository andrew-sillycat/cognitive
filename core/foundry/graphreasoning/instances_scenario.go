package graphreasoning

import (
	"bytes"
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/query"
	"github.com/andrew-sillycat/cognitive/core/ontology/scenario"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
)

// The Go API historically uses int64 for a percentage. Preserve an explicit
// zero over JSON without also emitting a second input for an absolute edit.
type savedScenarioWire SavedScenario
type shockWire ShockSpec

func (sc SavedScenario) propertyEdit() bool {
	switch strings.TrimSpace(sc.ShockKind) {
	case "", "property", "collateral":
		return true
	}
	return false
}

func (sc SavedScenario) MarshalJSON() ([]byte, error) {
	var delta *int64
	if sc.propertyEdit() && sc.OverrideValue == nil {
		delta = &sc.DeltaPctBps
	} else if sc.DeltaPctBps != 0 {
		return nil, query.ErrInvalid
	}
	return json.Marshal(struct {
		savedScenarioWire
		Delta *int64 `json:"deltaPctBps,omitempty"`
	}{savedScenarioWire(sc), delta})
}

func (spec ShockSpec) MarshalJSON() ([]byte, error) {
	if spec.OverrideValue != nil || spec.Property == "" || spec.Property == "default_shock" {
		if spec.DeltaPctBps != 0 {
			return nil, query.ErrInvalid
		}
		return json.Marshal(shockWire(spec))
	}
	return json.Marshal(struct {
		shockWire
		Delta int64 `json:"deltaPctBps"`
	}{shockWire(spec), spec.DeltaPctBps})
}

// A missing or null input must never become a zero-percent edit. Keep the
// enclosing HTTP decoder's unknown-field policy even with custom unmarshalling.
func decodeScenarioEdit(data []byte, dst any) (bool, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return false, err
	}
	var fields struct {
		Delta    json.RawMessage `json:"deltaPctBps"`
		Override json.RawMessage `json:"overrideValue"`
	}
	if err := json.Unmarshal(data, &fields); err != nil {
		return false, err
	}
	if fields.Delta != nil && fields.Override != nil || string(fields.Delta) == "null" || string(fields.Override) == "null" {
		return false, query.ErrInvalid
	}
	return fields.Delta != nil || fields.Override != nil, nil
}

func (spec *ShockSpec) UnmarshalJSON(data []byte) error {
	var wire shockWire
	edit, err := decodeScenarioEdit(data, &wire)
	if err != nil {
		return err
	}
	if key := strings.TrimSpace(wire.Property); edit != (key != "" && key != "default_shock") {
		return query.ErrInvalid
	}
	*spec = ShockSpec(wire)
	return nil
}

func (sc *SavedScenario) UnmarshalJSON(data []byte) error {
	var wire savedScenarioWire
	edit, err := decodeScenarioEdit(data, &wire)
	if err != nil {
		return err
	}
	// Old contagion records always included deltaPctBps:0.
	legacyZero := wire.ShockKind == "contagion" && wire.OverrideValue == nil && wire.DeltaPctBps == 0
	if edit != SavedScenario(wire).propertyEdit() && !legacyZero {
		return query.ErrInvalid
	}
	*sc = SavedScenario(wire)
	return nil
}

func (sc SavedScenario) hasRelationEdit() bool {
	return sc.RelationShock != nil || len(sc.DisabledEdgeIDs)+len(sc.ExcludedBackingIDs) != 0
}

// Older records had no template ID. Resolve them only when unambiguous, so
// reordering a model's templates cannot silently change a saved experiment.
func (sc *SavedScenario) pinPreset(model *schema.OntologyModel) error {
	if sc.Preset != "" {
		return nil
	}
	var only string
	for _, p := range offeredPresets(model) {
		if p.Algorithm != schema.GraphReasoningAlgorithmSimulate {
			continue
		}
		if only != "" {
			return query.ErrInvalid
		}
		only = p.ID
	}
	if only == "" {
		return query.ErrInvalid
	}
	sc.Preset = only
	return nil
}

// Read only the anchors of saved edits. They may be outside the saved canvas.
// Raw backing legs, foreign or expired links must never become editable by ID.
type scenarioFacts struct {
	nodes    map[string]Node
	edges    []Edge
	backings map[string]Node
}

func readScenarioFacts(ctx context.Context, tx *sqlutil.Tx, tenant string, model *schema.OntologyModel, scenarios []SavedScenario, known map[string]Node, at time.Time) (scenarioFacts, error) {
	if len(scenarios) == 0 {
		return scenarioFacts{}, nil
	}
	missing, anchors, contracts := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, sc := range scenarios {
		ids := []string{sc.EntityID, sc.RelationAnchorID}
		if sc.ActionSimulation != nil {
			ids = append(ids, sc.ActionSimulation.TargetID)
		}
		for _, id := range ids {
			if _, ok := known[id]; !ok && id != "" {
				missing[id] = true
			}
		}
		if sc.hasRelationEdit() {
			anchors[cmp.Or(sc.RelationAnchorID, sc.EntityID)] = true
		}
		if edit := sc.RelationShock; edit != nil && edit.ContractID != "" {
			contracts[edit.ContractID] = true
		}
	}
	nodes, err := readNodes(ctx, tx, tenant, model, slices.Sorted(maps.Keys(missing)), false)
	if err != nil {
		return scenarioFacts{}, err
	}
	maps.Copy(nodes, known)
	facts := scenarioFacts{nodes: nodes}
	if len(anchors) > 0 {
		facts.edges, err = readEdges(ctx, tx, tenant, model, slices.Sorted(maps.Keys(anchors)), true, at, maxScannedEdges+1)
	}
	if err == nil && len(contracts) > 0 {
		// Fetch only selected contracts that still contribute to a live edge.
		live := map[string]bool{}
		for _, edge := range facts.edges {
			for _, src := range edge.BackingSources {
				if contracts[src.ContractID] {
					live[src.ContractID] = true
				}
			}
		}
		facts.backings, err = readNodes(ctx, tx, tenant, model, slices.Sorted(maps.Keys(live)), false)
	}
	return facts, err
}

func (facts scenarioFacts) check(model *schema.OntologyModel, sc SavedScenario) error {
	req := QueryRequest{Mode: "simulate", Preset: sc.Preset, MaxHops: sc.MaxHops}
	if err := resolveSearchSpec(model, &req); err != nil {
		return err
	}
	if sc.propertyEdit() {
		node, exists := facts.nodes[sc.EntityID]
		if !exists {
			return sql.ErrNoRows
		}
		def, before, ok := simulationProperty(model, node, sc.Property)
		if !ok {
			return query.ErrInvalid
		}
		after, err := scenario.Adjust(before, sc.OverrideValue, sc.DeltaPctBps)
		if err != nil || !validSimulationValue(def, after) {
			return query.ErrInvalid
		}
	}
	if sc.hasRelationEdit() {
		anchor := cmp.Or(sc.RelationAnchorID, sc.EntityID)
		if _, ok := facts.nodes[anchor]; !ok {
			return sql.ErrNoRows
		}
		if len(facts.edges) > maxScannedEdges {
			return query.ErrInvalid
		}
		if sc.RelationShock != nil {
			if len(sc.DisabledEdgeIDs)+len(sc.ExcludedBackingIDs) > 0 {
				return query.ErrInvalid
			}
			return validateRelationShock(model, facts.edges, facts.backings, []string{anchor}, req.Spec.Relations, sc.RelationShock)
		}
		return validateScenarioExclusions(facts.edges, []string{anchor}, req.Spec.Relations, sc.DisabledEdgeIDs, sc.ExcludedBackingIDs)
	}
	return nil
}

func (svc *Service) markStaleScenarios(ctx context.Context, scope Scope, model *schema.OntologyModel, facts scenarioFacts, resp *HydratedGraphResponse) {
	for _, sc := range resp.Instance.Scenarios {
		_, active := facts.nodes[sc.EntityID]
		stale := sc.EntityID != "" && !active || sc.pinPreset(model) != nil || facts.check(model, sc) != nil
		if !stale && sc.ActionSimulation != nil {
			action, _, targetID, _, actErr := normalizeActionSimulation(model, sc.ActionSimulation)
			node, exists := facts.nodes[targetID]
			stale = actErr != nil || !exists || !actionTargetsEntityType(model, action, node.EntityType)
		}
		if !stale && sc.ObjectSet != nil {
			if svc.sets == nil {
				stale = true
			} else {
				_, err := svc.sets.Resolve(ctx, scope, sc.ObjectSet.ID, sc.ObjectSet.Revision)
				stale = err != nil
			}
		}
		if stale && sc.ID != "" && !slices.Contains(resp.StaleScenarioIDs, sc.ID) {
			resp.StaleScenarioIDs = append(resp.StaleScenarioIDs, sc.ID)
		}
	}
}
