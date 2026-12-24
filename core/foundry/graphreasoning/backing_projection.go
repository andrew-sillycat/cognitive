package graphreasoning

import (
	"bytes"
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/oag"
	"github.com/andrew-sillycat/cognitive/core/ontology/operational"
	"github.com/andrew-sillycat/cognitive/core/ontology/overlay"
	"github.com/andrew-sillycat/cognitive/core/ontology/query"
	"github.com/andrew-sillycat/cognitive/core/ontology/query/exact"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	policy "github.com/andrew-sillycat/cognitive/core/ontology/store/graph"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
)

// A business time selects validity intervals, not the version of the database.
func BusinessTime(value string) (time.Time, error) {
	if value == "" {
		return time.Time{}, nil
	}
	t, err := operational.ParseEnd(value)
	if err != nil {
		return time.Time{}, query.ErrInvalid
	}
	return t, nil
}

func endpointSQL(left, right string, ids []string, incident bool) (string, []any) {
	if ids == nil {
		return "", nil
	}
	if len(ids) == 0 {
		return " AND 1=0", nil
	}
	in := " IN (?" + strings.Repeat(",?", len(ids)-1) + ")"
	join := " AND "
	if incident {
		join = " OR "
	}
	args := make([]any, 0, 2*len(ids))
	for range 2 {
		for _, id := range ids {
			args = append(args, id)
		}
	}
	return " AND (" + left + in + join + right + in + ")", args
}

// Keep the contributors, never a materialized aggregate, in a frozen snapshot.
func loadBacking(ctx context.Context, tx *sqlutil.Tx, tenant string, m *schema.OntologyModel, ids []string, incident bool, at time.Time) (overlay.State, []string, error) {
	var state overlay.State
	hide := map[string]bool{}
	for _, r := range m.Relations {
		b := r.Mapping
		if b == nil || b.Mode != "backing_object" {
			continue
		}
		if err := snapshot.ValidateBackingObject(m, r); err != nil {
			return state, nil, err
		}
		if state.Backings == nil {
			state.Backings = map[string]overlay.Record{}
		}
		hide[r.Type], hide[b.SourceLink], hide[b.TargetLink] = true, true, true
		if !policy.AllowsRelation(r) || !policy.AllowsEntity(m, b.BridgeEntity) {
			continue
		}
		// Limit by both authorized endpoints before reading any backing data.
		stmt := `SELECT b.id,b.props,COALESCE(b.business_state,''),COALESCE(CAST(b.expires_at AS TEXT),''),
   b.schema_version,b.seq,COALESCE(b.content_hash,''),l.relation_id,r.relation_id,
   src.id,src.entity_type,dst.id,dst.entity_type
  FROM entity b
  JOIN entity_relation l ON l.tenant_id=b.tenant_id AND l.from_entity_id=b.id
  JOIN entity_relation r ON r.tenant_id=b.tenant_id AND r.from_entity_id=b.id
  JOIN entity src ON src.tenant_id=b.tenant_id AND src.id=l.to_entity_id AND src.lifecycle_state='active'
  JOIN entity dst ON dst.tenant_id=b.tenant_id AND dst.id=r.to_entity_id AND dst.lifecycle_state='active'
  WHERE b.tenant_id=? AND b.entity_type=? AND b.lifecycle_state='active'
  AND l.relation_type=? AND r.relation_type=?`
		stmt += " AND src.entity_type=ANY(?::text[]) AND dst.entity_type=ANY(?::text[])"
		types := graphEntityTypes(m)
		args := []any{tenant, b.BridgeEntity, b.SourceLink, b.TargetLink, types, types}
		for _, side := range []string{"l", "r"} {
			q, a := sqlutil.EligibleRelation(side, at)
			stmt += q
			args = append(args, a...)
		}
		q, a := endpointSQL("src.id", "dst.id", ids, incident)
		rows, err := tx.QueryContext(ctx, stmt+q+" ORDER BY b.id,src.id,dst.id,l.relation_id,r.relation_id", append(args, a...)...)
		if err != nil {
			return state, nil, err
		}
		err = scanBacking(rows, &state, m, r, at)
		rows.Close()
		if err != nil {
			return state, nil, err
		}
	}
	if len(state.Links) > 0 {
		// Use the same authorized relation reader as OAG. Only return opaque
		// references checked against both relation_id and provenance_refs.
		ids := map[string]bool{}
		for _, link := range state.Links {
			ids[link.SourceID] = true
			ids[link.TargetID] = true
		}
		state.LinkEvidence = map[string][]int64{}
		for page := range slices.Chunk(slices.Sorted(maps.Keys(ids)), 1000) {
			rows, err := query.ReadRelations(ctx, tx, query.RelationPlan{Tenant: tenant, Catalog: oag.GraphCatalog(m, tenant, nil), Limit: len(page), Evidence: true, Selection: query.RelationSelection{At: at, Direction: "both", RelationIDs: page}})
			if err != nil {
				return state, nil, err
			}
			for _, row := range rows {
				if len(row.Evidence) != len(row.Relation.ProvenanceRefs) {
					continue
				}
				for _, src := range row.Evidence {
					state.LinkEvidence[row.Relation.ID] = append(state.LinkEvidence[row.Relation.ID], src.ID)
				}
			}
		}
	}
	return state, slices.Sorted(maps.Keys(hide)), nil
}

func backingBoundary(ctx context.Context, tx *sqlutil.Tx, tenant string, m *schema.OntologyModel, r schema.RelationDef, canvas []string, at time.Time) ([]string, error) {
	if err := snapshot.ValidateBackingObject(m, r); err != nil {
		return nil, err
	}
	b := r.Mapping
	if !policy.AllowsRelation(r) || !policy.AllowsEntity(m, b.BridgeEntity) {
		return []string{}, nil
	}
	def := m.EntityTypes[b.BridgeEntity]
	return query.BackingRelationBoundary(ctx, tx, tenant, query.BackingBoundarySpec{
		BridgeEntity: b.BridgeEntity,
		SourceLink:   b.SourceLink,
		TargetLink:   b.TargetLink,
		EntityTypes:  graphEntityTypes(m),
		CheckRow: func(src, dst string, raw []byte, status, expires string) (bool, error) {
			if !m.RelationEndpointMatchesEntity(r.SourceEntity, r.SourceTypes, src) ||
				!m.RelationEndpointMatchesEntity(r.TargetEntity, r.TargetTypes, dst) {
				return false, fmt.Errorf("invalid endpoint type for %s", r.Type)
			}
			props, err := backingProperties(def, raw, status, expires)
			if err != nil {
				return false, fmt.Errorf("backing boundary %s: %w", r.Type, err)
			}
			return backingActive(def, props, at)
		},
	}, canvas, at)
}

var errBackingBudget = fmt.Errorf("%w: backing projection exceeds scan budget", overlay.ErrSnapshot)

func scanBacking(rows *sql.Rows, state *overlay.State, m *schema.OntologyModel, r schema.RelationDef, at time.Time) error {
	typ := r.Mapping.BridgeEntity
	def := m.EntityTypes[typ]
	for rows.Next() {
		link := overlay.BackingLink{Type: r.Type}
		var raw []byte
		var status, expires, src, dst string
		rec := overlay.Record{Type: typ}
		if err := rows.Scan(&link.Bridge, &raw, &status, &expires, &rec.Source.SchemaVersion, &rec.Source.Sequence, &rec.Source.ContentHash,
			&link.SourceID, &link.TargetID, &link.From, &src, &link.To, &dst); err != nil {
			return err
		}
		if !m.RelationEndpointMatchesEntity(r.SourceEntity, r.SourceTypes, src) || !m.RelationEndpointMatchesEntity(r.TargetEntity, r.TargetTypes, dst) {
			return fmt.Errorf("invalid endpoint type for %s", r.Type)
		}
		if _, ok := state.Backings[link.Bridge]; !ok {
			props, err := backingProperties(def, raw, status, expires)
			if err != nil {
				return fmt.Errorf("backing %s: %w", link.Bridge, err)
			}
			rec.Properties = props
			active, err := backingActive(def, props, at)
			if err != nil {
				return err
			}
			if !active {
				continue
			}
			state.Backings[link.Bridge] = rec
		}
		state.Links = append(state.Links, link)
		if len(state.Links) > maxScannedEdges {
			return errBackingBudget
		}
	}
	return rows.Err()
}

func additive(typ string) bool {
	switch typ {
	case "money_fen", "int64", "int", "integer", "long":
		return true
	}
	return false
}

// Retain the full int64 range for contract amounts. The display projection
// of scalar properties is bounded by the safe JSON integer range.
func backingProperties(def schema.EntityTypeDef, raw []byte, status, expires string) (map[string]any, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var values map[string]any
	if err := dec.Decode(&values); err != nil {
		return nil, err
	}
	props := map[string]any{}
	for key, field := range def.Properties {
		// Retain rates for per-contract scenario edits. foldBacking only
		// aggregates additive amounts, never sums basis-point rates.
		if slices.Contains(def.IdentityFields, key) || !query.FieldKey.MatchString(key) ||
			field.Carrier == schema.CarrierRef || field.Scope == "type" || field.BindingRef != "" || field.StructRef != "" {
			continue
		}
		if field.Type == "rate_bps" {
			// A missing rate cannot be edited, but it is not required to sum
			// an otherwise valid amount on existing contracts.
			if rate, ok := values[key].(json.Number); ok {
				if value, err := rate.Int64(); err == nil && validSimulationValue(field, value) {
					props[key] = value
				}
			}
			continue
		}
		if !additive(field.Type) {
			continue
		}
		if values[key] == nil && !field.Required {
			continue
		}
		n, ok := values[key].(json.Number)
		if !ok {
			return nil, fmt.Errorf("invalid integer %s", key)
		}
		v, err := n.Int64()
		if err != nil {
			return nil, err
		}
		props[key] = v
	}
	for _, k := range []string{"effective_from", "effective_to", "business_state", "terminated_at", "released_at", "status"} {
		if v := values[k]; v != nil {
			s, ok := v.(string)
			if !ok {
				return nil, fmt.Errorf("invalid %s", k)
			}
			props[k] = s
		}
	}
	if status != "" {
		props["business_state"] = status
	}
	if expires != "" {
		expiry := operational.ParseStoredTimestamp(expires)
		if expiry.IsZero() {
			return nil, fmt.Errorf("invalid expires_at")
		}
		props["expires_at"] = expiry.Format(time.RFC3339Nano)
	}
	return props, nil
}

func backingActive(def schema.EntityTypeDef, p map[string]any, at time.Time) (bool, error) {
	var start, end time.Time
	var datedTermination bool
	for _, key := range []string{"effective_from", "effective_to", "terminated_at", "released_at", "expires_at"} {
		raw, _ := p[key].(string)
		if raw == "" {
			if def.Properties[key].Required {
				return false, fmt.Errorf("missing %s", key)
			}
			continue
		}
		t := operational.ParseStoredTimestamp(raw)
		if t.IsZero() {
			t, _ = time.Parse(time.DateOnly, raw)
		}
		if t.IsZero() {
			return false, fmt.Errorf("invalid backing interval: %s", key)
		}
		if key == "effective_from" {
			start = t
		} else {
			if key != "expires_at" {
				datedTermination = true
			}
			if end.IsZero() || t.Before(end) {
				end = t
			}
		}
	}
	if !start.IsZero() && !end.IsZero() && !start.Before(end) {
		return false, fmt.Errorf("inverted backing interval")
	}
	if at.Before(start) || !end.IsZero() && !at.Before(end) {
		return false, nil
	}
	status, _ := p["business_state"].(string)
	if status == "" {
		status, _ = p["status"].(string)
	}
	if status == "" {
		status = def.States.Default
	}
	if len(def.States.Values) > 0 && !slices.Contains(def.States.Values, status) {
		return false, fmt.Errorf("unknown backing state %q", status)
	}
	switch strings.ToLower(status) {
	case "pending", "draft", "rejected", "revoked", "void", "cancelled", "canceled":
		return false, nil
	case "closed", "expired", "released", "terminated", "ended", "inactive", "解除", "已解除", "已终止":
		// A dated termination must not erase a prior valid period.
		return datedTermination, nil
	}
	return true, nil
}

func foldBacking(state overlay.State, m *schema.OntologyModel, at time.Time) ([]Edge, error) {
	if len(state.Links) == 0 {
		return []Edge{}, nil
	}
	// Frozen and live backing records include internal values for temporal
	// filtering. Only fields exposed by the object catalog can be summed.
	catalog := oag.ObjectSets(nil, "", m).Catalog
	type group struct {
		edge Edge
		ids  map[string]bool
	}
	groups := map[string]*group{}
	labels := relationLabels(m)
	for _, link := range state.Links {
		rec, ok := state.Backings[link.Bridge]
		if !ok || !policy.AllowsEntity(m, rec.Type) {
			continue
		}
		def := m.EntityTypes[rec.Type]
		active, err := backingActive(def, rec.Properties, at)
		if err != nil {
			return nil, err
		}
		if !active {
			continue
		}
		id := fmt.Sprintf("rel_backed:%s:%s:%s", link.Type, link.From, link.To)
		g := groups[id]
		if g == nil {
			g = &group{Edge{ID: id, RelationType: link.Type, From: link.From, To: link.To, Label: cmp.Or(labels[link.Type], link.Type), HumanOnly: m.IsHumanOnlyRelation(link.Type), Properties: map[string]any{"backing_entity_type": rec.Type}}, map[string]bool{}}
			groups[id] = g
		}
		if g.edge.From != link.From || g.edge.To != link.To || g.edge.RelationType != link.Type {
			return nil, fmt.Errorf("ambiguous backed edge id %q", id)
		}
		g.edge.BackingSources = append(g.edge.BackingSources, BackingSource{link.Bridge, link.SourceID, link.TargetID})
		if g.ids[link.Bridge] {
			continue
		}
		g.ids[link.Bridge] = true
		for name, value := range rec.Properties {
			n, ok := value.(int64)
			if !ok || catalog[rec.Type].Fields[name] != "number" || !additive(def.Properties[name].Type) || slices.Contains(def.IdentityFields, name) {
				continue
			}
			sum, _ := g.edge.Properties[name].(int64)
			total, err := exact.Add(sum, n)
			if err != nil {
				return nil, fmt.Errorf("backing aggregate overflow: %s: %w", name, err)
			}
			g.edge.Properties[name] = total
		}
	}
	var edges []Edge
	for _, id := range slices.Sorted(maps.Keys(groups)) {
		g := groups[id]
		slices.SortFunc(g.edge.BackingSources, func(a, b BackingSource) int {
			return cmp.Or(cmp.Compare(a.ContractID, b.ContractID), cmp.Compare(a.SourceRelationID, b.SourceRelationID), cmp.Compare(a.TargetRelationID, b.TargetRelationID))
		})
		seen := map[string]bool{}
		for _, src := range g.edge.BackingSources {
			for _, leg := range []string{src.SourceRelationID, src.TargetRelationID} {
				if seen[leg] {
					continue
				}
				seen[leg] = true
				refs := state.LinkEvidence[leg]
				if len(refs) == 0 {
					g.edge.EvidenceMissing = true
				}
				for _, ref := range refs {
					g.edge.Evidence = append(g.edge.Evidence, oag.EvidenceSummary{EvidenceID: fmt.Sprintf("provenance:%d", ref), RelationID: leg, ProvenanceRefs: []int64{ref}})
				}
			}
		}
		g.edge.Properties["backing_count"] = int64(len(g.ids))
		g.edge.Properties["backing_entity_ids"] = slices.Sorted(maps.Keys(g.ids))
		edges = append(edges, g.edge)
	}
	return edges, nil
}
