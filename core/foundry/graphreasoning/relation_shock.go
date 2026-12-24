package graphreasoning

import (
	"cmp"
	"database/sql"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/andrew-sillycat/cognitive/core/ontology/oag"
	"github.com/andrew-sillycat/cognitive/core/ontology/query"
	"github.com/andrew-sillycat/cognitive/core/ontology/scenario"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	policy "github.com/andrew-sillycat/cognitive/core/ontology/store/graph"
)

// A direct fact and a backing contract have distinct IDs. An aggregate
// logical edge is never an editable fact.
type RelationShockSpec struct {
	EdgeID        string `json:"edgeId,omitempty"`
	ContractID    string `json:"contractId,omitempty"`
	Property      string `json:"property"`
	DeltaPctBps   int64  `json:"deltaPctBps,omitempty"`
	OverrideValue *int64 `json:"overrideValue,omitempty"`
	ExpectedValue *int64 `json:"expectedValue,omitempty"`
}

type relationShockWire RelationShockSpec

func (s RelationShockSpec) valid() bool {
	id := cmp.Or(s.EdgeID, s.ContractID)
	return (s.EdgeID == "") != (s.ContractID == "") && id == strings.TrimSpace(id) && len(id) <= 128 &&
		s.Property != "" && s.Property == strings.TrimSpace(s.Property) &&
		s.DeltaPctBps >= -10000 && s.DeltaPctBps <= maxSafe &&
		(s.OverrideValue == nil || s.DeltaPctBps == 0 && *s.OverrideValue >= 0 && *s.OverrideValue <= maxSafe)
}

func (s RelationShockSpec) MarshalJSON() ([]byte, error) {
	if !s.valid() {
		return nil, query.ErrInvalid
	}
	if s.OverrideValue != nil {
		return json.Marshal(relationShockWire(s))
	}
	return json.Marshal(struct {
		relationShockWire
		Delta int64 `json:"deltaPctBps"`
	}{relationShockWire(s), s.DeltaPctBps})
}

func (s *RelationShockSpec) UnmarshalJSON(raw []byte) error {
	var wire relationShockWire
	if supplied, err := decodeScenarioEdit(raw, &wire); err != nil || !supplied || !RelationShockSpec(wire).valid() {
		return query.ErrInvalid
	}
	*s = RelationShockSpec(wire)
	return nil
}

func relationProperty(model *schema.OntologyModel, edge Edge, contract Node, key string) (schema.PropertyDef, int64, bool) {
	if !query.FieldKey.MatchString(key) {
		return schema.PropertyDef{}, 0, false
	}
	for _, rel := range model.Relations {
		if rel.Type != edge.RelationType {
			continue
		}
		if rel.LinkKind == schema.LinkKindDerivedClue || rel.Derivation.Mode != "" || slices.Contains(rel.IdentityProps, key) {
			break
		}
		if rel.Mapping != nil && rel.Mapping.Mode == "backing_object" {
			if contract.EntityType != rel.Mapping.BridgeEntity || !policy.AllowsEntity(model, contract.EntityType) {
				break
			}
			def, value, ok := simulationScalar(model, contract, key)
			return def, value, ok && (additive(def.Type) || def.Type == "rate_bps")
		}
		if contract.ID != "" || len(edge.BackingSources) > 0 {
			break
		}
		for _, p := range rel.Properties {
			if p.Name != key || !isNumericOntologyType(p.Type) || p.StructRef != "" || len(p.Enum) > 0 {
				continue
			}
			def := schema.PropertyDef{Type: p.Type, Required: p.Required, DisplayLabel: p.Description}
			value, ok := toInt64(edge.Properties[key])
			return def, value, ok && validSimulationValue(def, value)
		}
		break
	}
	return schema.PropertyDef{}, 0, false
}

func scenarioRelationProperties(model *schema.OntologyModel, edges []Edge, backings map[string]Node) map[string][]SkeletonPropertyMeta {
	out := map[string][]SkeletonPropertyMeta{}
	collect := func(edge Edge, id string, props map[string]any, contract Node) {
		if _, exists := out[id]; exists {
			return
		}
		for _, key := range slices.Sorted(maps.Keys(props)) {
			if def, _, ok := relationProperty(model, edge, contract, key); ok {
				out[id] = append(out[id], SkeletonPropertyMeta{
					Key: key, Label: cleanPropertyLabel(def, key), Type: def.Type,
					Required: def.Required, Numeric: true, Enum: []string{},
				})
			}
		}
	}
	for _, edge := range edges {
		if len(edge.BackingSources) == 0 {
			collect(edge, edge.ID, edge.Properties, Node{})
		}
		for _, src := range edge.BackingSources {
			if contract, ok := backings[src.ContractID]; ok {
				collect(edge, contract.ID, contract.Properties, contract)
			}
		}
	}
	return out
}

type relationChange struct {
	def           schema.PropertyDef
	before, after int64
}

func validateRelationShock(model *schema.OntologyModel, edges []Edge, backings map[string]Node, anchors, relationTypes []string, spec *RelationShockSpec) error {
	_, err := resolveRelationShock(model, edges, backings, anchors, relationTypes, spec)
	return err
}

func resolveRelationShock(model *schema.OntologyModel, edges []Edge, backings map[string]Node, anchors, relationTypes []string, spec *RelationShockSpec) (relationChange, error) {
	if model == nil || spec == nil || !spec.valid() {
		return relationChange{}, query.ErrInvalid
	}
	for _, edge := range edges {
		if !slices.Contains(relationTypes, edge.RelationType) || !slices.Contains(anchors, edge.From) && !slices.Contains(anchors, edge.To) {
			continue
		}
		var contract Node
		if spec.ContractID != "" {
			if !slices.ContainsFunc(edge.BackingSources, func(src BackingSource) bool { return src.ContractID == spec.ContractID }) {
				continue
			}
			contract = backings[spec.ContractID]
			if contract.ID != spec.ContractID {
				return relationChange{}, sql.ErrNoRows
			}
			// The fold retains internal facts. A frozen or live projection
			// must still enforce the exact same field gate as readNodes.
			catalog := oag.ObjectSets(nil, "", model).Catalog
			if _, ok := catalog[contract.EntityType].Fields[spec.Property]; !ok {
				return relationChange{}, query.ErrInvalid
			}
		} else if edge.ID != spec.EdgeID || len(edge.BackingSources) != 0 {
			continue
		}
		def, before, ok := relationProperty(model, edge, contract, spec.Property)
		if !ok {
			return relationChange{}, query.ErrInvalid
		}
		if spec.ExpectedValue != nil && *spec.ExpectedValue != before {
			return relationChange{}, ErrScenarioInputChanged
		}
		after, err := scenario.Adjust(before, spec.OverrideValue, spec.DeltaPctBps)
		if err != nil || !validSimulationValue(def, after) {
			return relationChange{}, query.ErrInvalid
		}
		return relationChange{def, before, after}, nil
	}
	return relationChange{}, sql.ErrNoRows
}

func applyRelationShock(model *schema.OntologyModel, view *graph, anchors, relations []string, spec *RelationShockSpec, asOf string) (string, error) {
	backings := map[string]Node{}
	if _, alreadyEdited := view.delta.changed[spec.ContractID]; alreadyEdited && spec.ContractID != "" {
		return "", query.ErrInvalid
	}
	if rec, ok := view.backing.Backings[spec.ContractID]; ok {
		backings[spec.ContractID] = Node{ID: spec.ContractID, EntityType: rec.Type, Properties: rec.Properties}
	}
	edit, err := resolveRelationShock(model, view.edges, backings, anchors, relations, spec)
	if err != nil {
		return "", err
	}
	if spec.EdgeID != "" {
		for _, edge := range view.edges {
			if edge.ID == spec.EdgeID {
				edge.Properties = maps.Clone(edge.Properties)
				edge.Properties[spec.Property] = edit.after
				view.delta.edges[edge.ID] = &edge
				break
			}
		}
	} else {
		at, err := BusinessTime(asOf)
		if err != nil {
			return "", err
		}
		// Preserve parallel contracts and their evidence when recalculating
		// affected logical edges. Never mutate the frozen baseline.
		rec := view.backing.Backings[spec.ContractID]
		rec.Properties = maps.Clone(rec.Properties)
		rec.Properties[spec.Property] = edit.after
		view.backing.Backings = maps.Clone(view.backing.Backings)
		view.backing.Backings[spec.ContractID] = rec
		folded, err := foldBacking(view.backing, model, at)
		if err != nil {
			return "", query.ErrInvalid
		}
		for _, edge := range folded {
			if slices.ContainsFunc(edge.BackingSources, func(src BackingSource) bool { return src.ContractID == spec.ContractID }) {
				edge.Properties["backing_properties"] = map[string]map[string]int64{spec.ContractID: {spec.Property: edit.after}}
				view.delta.edges[edge.ID] = &edge
			}
		}
		if n, exists := view.node(spec.ContractID); exists {
			n.Properties = maps.Clone(n.Properties)
			n.Properties[spec.Property] = edit.after
			view.delta.changed[n.ID] = n
		}
	}
	return fmt.Sprintf("%s %s 由 %s 调整为 %s", cmp.Or(spec.EdgeID, spec.ContractID), cleanPropertyLabel(edit.def, spec.Property),
		formatEditValue(edit.before, edit.def.Type), formatEditValue(edit.after, edit.def.Type)), nil
}
