package graphreasoning

import (
	"context"
	"database/sql"
	"errors"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/query"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

var ErrScenarioInputChanged = errors.New("所选属性的当前值已变化，请刷新并确认后重新推演")

type ScenarioInputsRequest struct {
	ID, EntityType, Preset, AsOf string
	ScopeNodeIDs                 []string
}

type ScenarioInputs struct {
	AsOf               string                            `json:"as_of"`
	ModelVersion       string                            `json:"modelVersion"`
	Node               Node                              `json:"node"`
	Properties         []SkeletonPropertyMeta            `json:"properties"`
	PropertyHint       string                            `json:"propertyHint,omitempty"`
	Graph              Subgraph                          `json:"graph"`
	BackingObjects     map[string]Node                   `json:"backingObjects,omitempty"`
	RelationProperties map[string][]SkeletonPropertyMeta `json:"relationProperties,omitempty"`
}

// ScenarioInputs derives candidates from one authorized snapshot. A saved
// scenario may only carry the object ID; if a type is supplied it must match.
func (svc *Service) ScenarioInputs(ctx context.Context, scope Scope, in ScenarioInputsRequest) (*ScenarioInputs, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()
	model, err := svc.model(scope)
	if err != nil {
		return nil, err
	}
	anchors, err := cleanIDs([]string{in.ID}, 1)
	if err != nil {
		return nil, err
	}
	id := anchors[0]
	req := QueryRequest{Mode: "simulate", Preset: strings.TrimSpace(in.Preset)}
	if req.Preset == "" || resolveSearchSpec(model, &req) != nil || len(req.Spec.Relations) == 0 {
		return nil, query.ErrInvalid
	}
	if in.ScopeNodeIDs != nil {
		req.ScopeNodeIDs, err = cleanIDs(in.ScopeNodeIDs, maxSeeds)
		if err != nil || !slices.Contains(req.ScopeNodeIDs, id) {
			return nil, query.ErrInvalid
		}
	}
	at, err := BusinessTime(in.AsOf)
	if err != nil {
		return nil, err
	}
	if at.IsZero() {
		at = time.Now().UTC().Truncate(time.Microsecond)
	}
	tx, err := svc.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var data *graph
	if req.ScopeNodeIDs == nil {
		// Depth zero reads exactly the incident edges of the initial frontier.
		data, err = readClosure(ctx, tx, scope.DataTenant, model, anchors, anchors, req, at)
	} else {
		data, _, _, err = readGraph(ctx, tx, scope.DataTenant, model, graphRead{
			required: req.ScopeNodeIDs, canvas: req.ScopeNodeIDs, at: at,
		})
		if errors.Is(err, errBackingBudget) {
			data = &graph{truncated: true}
			data.nodes, err = readNodes(ctx, tx, scope.DataTenant, model, req.ScopeNodeIDs, false)
			if err == nil && len(data.nodes) != len(req.ScopeNodeIDs) {
				return nil, sql.ErrNoRows
			}
		}
	}
	if err != nil {
		return nil, err
	}
	node, found := data.node(id)
	if typ := strings.TrimSpace(in.EntityType); !found || typ != "" && node.EntityType != typ {
		return nil, sql.ErrNoRows
	}
	properties, hint := []SkeletonPropertyMeta{}, ""
	if backingEntity(model, node.EntityType) {
		hint = "此对象承载业务关系。请从关系一端的对象进入，选择这份合同后调整数值。"
	} else {
		for _, key := range slices.Sorted(maps.Keys(node.Properties)) {
			if def, _, ok := simulationProperty(model, node, key); ok {
				properties = append(properties, SkeletonPropertyMeta{
					Key: key, Label: cleanPropertyLabel(def, key), Type: def.Type,
					Required: def.Required, Numeric: true, Enum: []string{},
				})
			}
		}
	}
	// A truncated dependency scan cannot establish which contracts are live.
	if data.truncated {
		data.edges = nil
	}
	neighbors, _ := data.expand(anchors, QueryRequest{
		Mode: "expand", MaxHops: 1, Direction: "both", Relations: req.Spec.Relations,
	})
	backingIDs := map[string]bool{}
	for _, edge := range neighbors.Edges {
		for _, src := range edge.BackingSources {
			backingIDs[src.ContractID] = true
		}
	}
	// Do not expose unfiltered backing records retained for aggregation.
	backings, err := readNodes(ctx, tx, scope.DataTenant, model, slices.Sorted(maps.Keys(backingIDs)), false)
	if err != nil {
		return nil, err
	}
	return &ScenarioInputs{
		AsOf: at.UTC().Format(time.RFC3339Nano), ModelVersion: model.Version,
		Node: node, Properties: properties, PropertyHint: hint, Graph: neighbors, BackingObjects: backings,
		RelationProperties: scenarioRelationProperties(model, neighbors.Edges, backings),
	}, nil
}

func backingEntity(model *schema.OntologyModel, typ string) bool {
	return slices.ContainsFunc(model.Relations, func(r schema.RelationDef) bool {
		return r.Mapping != nil && r.Mapping.Mode == "backing_object" && r.Mapping.BridgeEntity == typ
	})
}

func simulationProperty(model *schema.OntologyModel, node Node, key string) (schema.PropertyDef, int64, bool) {
	if backingEntity(model, node.EntityType) {
		return schema.PropertyDef{}, 0, false
	}
	return simulationScalar(model, node, key)
}

// Only inline scalar facts with exact, non-negative current values can be
// adjusted by the integer scenario engine. Computed fields must be recalculated.
func simulationScalar(model *schema.OntologyModel, node Node, key string) (schema.PropertyDef, int64, bool) {
	def, owns := entityOwnsProperty(model, node.EntityType, key)
	if !owns || !isNumericOntologyType(def.Type) || slices.Contains(model.EntityTypes[node.EntityType].IdentityFields, key) ||
		def.Scope != "" && def.Scope != "instance" || def.Shape != "" && def.Shape != "point" ||
		def.Carrier != "" && def.Carrier != schema.CarrierInline || def.Cardinality == schema.CardinalityMany || def.BindingRef != "" || def.StructRef != "" ||
		def.Modality != "" && def.Modality != schema.ModalityStructured ||
		def.Validation != nil && (len(def.Validation.Enum) != 0 || def.Validation.Pattern != "") {
		return schema.PropertyDef{}, 0, false
	}
	switch def.Supply.Kind {
	case "", "declared", "sourced":
	default:
		return schema.PropertyDef{}, 0, false
	}
	value, ok := toInt64(node.Properties[key])
	return def, value, ok && validSimulationValue(def, value)
}

func validSimulationValue(def schema.PropertyDef, value int64) bool {
	if value < 0 || value > maxSafe || def.Type == "rate_bps" && value > 10000 {
		return false
	}
	// Validation bounds are float64 in the ontology. Every integer in the
	// admissible range above is exactly representable when checking them.
	v := def.Validation
	return v == nil || (v.Min == nil || float64(value) >= *v.Min) && (v.Max == nil || float64(value) <= *v.Max)
}

// Recheck the selected IDs against the current projection. A folded link can
// only be changed by excluding its actual, active backing contracts.
func validateScenarioExclusions(edges []Edge, anchors, relationTypes, disabledEdgeIDs, excludedBackingIDs []string) error {
	if len(disabledEdgeIDs)+len(excludedBackingIDs) == 0 {
		return nil
	}
	anchorSet := make(map[string]bool, len(anchors))
	for _, id := range anchors {
		anchorSet[id] = true
	}
	direct, contracts := map[string]bool{}, map[string]bool{}
	for _, edge := range edges {
		if !(anchorSet[edge.From] || anchorSet[edge.To]) || !slices.Contains(relationTypes, edge.RelationType) {
			continue
		}
		if len(edge.BackingSources) == 0 {
			direct[edge.ID] = true
		}
		for _, src := range edge.BackingSources {
			contracts[src.ContractID] = true
		}
	}
	check := func(ids []string, allowed map[string]bool) error {
		clean, err := cleanIDs(ids, 50)
		if err != nil || len(clean) != len(ids) {
			return query.ErrInvalid
		}
		for _, id := range ids {
			if !allowed[id] {
				return sql.ErrNoRows
			}
		}
		return nil
	}
	if err := check(disabledEdgeIDs, direct); err != nil {
		return err
	}
	return check(excludedBackingIDs, contracts)
}
