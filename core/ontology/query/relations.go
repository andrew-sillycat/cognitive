package query

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/registry"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
)

// RelationSelection is evaluated only inside a caller-authorized dataset.
// Like ObjectSet.IDs, nil selects all and an explicit [] selects nothing.
type RelationSelection struct {
	// Within restricts both endpoints, including intermediate hops.
	Within                                []string
	ObjectIDs, RelationIDs, RelationTypes []string
	EntityTypes                           []string
	TargetType                            string
	Direction                             string
	At                                    time.Time
}

func Direction(raw string, neighborhood bool) (string, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "":
		if neighborhood {
			return "both", nil
		}
		return "out", nil
	case "out", "outgoing", "outbound":
		return "out", nil
	case "in", "incoming", "inbound":
		return "in", nil
	case "both":
		return "both", nil
	}
	return "", fmt.Errorf("invalid direction %q", raw)
}

// ResolveTime binds one business instant for every hop, including existence checks.
func ResolveTime(asOf, validAt *time.Time) (time.Time, error) {
	if asOf != nil && validAt != nil && !asOf.Equal(*validAt) {
		return time.Time{}, fmt.Errorf("as_of and valid_at disagree")
	}
	if validAt != nil {
		asOf = validAt
	}
	if asOf == nil {
		return time.Now().UTC(), nil
	}
	if asOf.IsZero() {
		return time.Time{}, fmt.Errorf("empty business time")
	}
	return asOf.UTC(), nil
}

// Matches evaluates the same selection on a pre-authorized application projection.
// An undated reviewed case fact has open bounds. SQL facts require effective_from.
func (f RelationSelection) Matches(id, kind, from, to, fromType, toType string, start, end *time.Time) bool {
	if f.Within != nil && (!slices.Contains(f.Within, from) || !slices.Contains(f.Within, to)) {
		return false
	}
	if f.At.IsZero() || start != nil && f.At.Before(*start) || end != nil && !f.At.Before(*end) {
		return false
	}
	if f.RelationIDs != nil && !slices.Contains(f.RelationIDs, id) || f.RelationTypes != nil && !slices.Contains(f.RelationTypes, kind) {
		return false
	}
	include := func(obj, anchor, other string) bool {
		return (f.ObjectIDs == nil || slices.Contains(f.ObjectIDs, obj)) &&
			(f.EntityTypes == nil || slices.Contains(f.EntityTypes, anchor)) &&
			(f.TargetType == "" || f.TargetType == other)
	}
	return (f.Direction == "out" || f.Direction == "both") && include(from, fromType, toType) ||
		(f.Direction == "in" || f.Direction == "both") && include(to, toType, fromType)
}

// RelationPlan selects the actual links instead of collapsing them to target
// membership. Its catalog and tenant are bound by the service, never the client.
type RelationPlan struct {
	Tenant    string
	Selection RelationSelection
	Catalog   Catalog
	Limit     int
	Evidence  bool
}
type RelationSource interface {
	ReadRelations(context.Context, RelationPlan) ([]Link, error)
}
type Link struct {
	FromType, ToType string
	Relation         registry.RelationInstance
	Evidence         []LinkSource
}
type LinkSource struct {
	ID         int64  `json:"id"`
	SourceID   string `json:"source_id"`
	DocumentID string `json:"document_id"`
	Locator    string `json:"locator"`
}

// ReadRelations reuses the OSS executor, including its tenant, catalog and
// validity predicate. Join both live endpoints and filter before applying LIMIT.
func (e Executor) ReadRelations(ctx context.Context, f RelationSelection, limit int, evidence bool) ([]Link, error) {
	if e.DB == nil || limit > 1001 || (!f.At.IsZero() && !e.AsOf.Equal(f.At)) {
		return nil, ErrInvalid
	}
	f.At = e.AsOf
	return ReadRelations(ctx, e.DB, RelationPlan{Tenant: e.Tenant, Selection: f, Catalog: e.Catalog, Limit: limit, Evidence: evidence})
}

// ReadRelations also accepts an existing repeatable-read transaction so a
// canvas can read its edges, evidence and nodes from one snapshot.
func ReadRelations(ctx context.Context, db sqlutil.Executor, p RelationPlan) ([]Link, error) {
	f, limit, evidence := p.Selection, p.Limit, p.Evidence
	if db == nil || strings.TrimSpace(p.Tenant) == "" || f.At.IsZero() || limit <= 0 || limit > 10002 {
		return nil, ErrInvalid
	}
	if f.Direction != "out" && f.Direction != "in" && f.Direction != "both" {
		return nil, ErrInvalid
	}
	sources := "'[]'::jsonb"
	if evidence {
		// Never follow a provenance id by itself. Even a malformed reference must
		// belong to this very relation. Do not export blob paths or raw document text.
		sources = `CASE WHEN jsonb_typeof(rel.provenance_refs)='array' AND rel.provenance_refs <> '[]'::jsonb THEN (SELECT COALESCE(jsonb_agg(jsonb_build_object(
     'id',p.id,'source_id',p.origin->>'source_id','document_id',p.origin->>'raw_item_id',
     'locator',p.origin->>'evidence_location') ORDER BY p.id),'[]'::jsonb)
     FROM entity_provenance p WHERE p.entity_id=rel.relation_id
     AND rel.provenance_refs @> jsonb_build_array(p.id)) ELSE '[]'::jsonb END`
	}
	filter, args := relationFilter(p)
	if filter == "" {
		return nil, nil
	}
	stmt := `SELECT rel.relation_id,rel.relation_type,rel.from_entity_id,rel.to_entity_id,rel.properties,
 COALESCE(rel.run_id,''),COALESCE(rel.confidence,0),rel.provenance_refs,rel.effective_from,rel.effective_to,src.entity_type,dst.entity_type,` + sources + filter
	rows, err := db.QueryContext(ctx, stmt+" ORDER BY rel.relation_id LIMIT ?", append(args, limit)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Link
	for rows.Next() {
		var item Link
		r := &item.Relation
		var props, refs, origins []byte
		if err := rows.Scan(&r.ID, &r.RelationType, &r.FromEntityID, &r.ToEntityID, &props, &r.RunID, &r.Confidence, &refs, &r.EffectiveFrom, &r.EffectiveTo, &item.FromType, &item.ToType, &origins); err != nil {
			return nil, err
		}
		r.TenantID = p.Tenant
		r.ReviewState = registry.ReviewApproved
		r.LifecycleState = registry.LifecycleActive
		if len(props) > 0 {
			d := json.NewDecoder(bytes.NewReader(props))
			d.UseNumber()
			if err := d.Decode(&r.Props); err != nil {
				return nil, err
			}
		}
		if len(refs) > 0 {
			if err := json.Unmarshal(refs, &r.ProvenanceRefs); err != nil {
				return nil, err
			}
		}
		if err := json.Unmarshal(origins, &item.Evidence); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

// RelationBoundary reports only authorized anchor IDs with an eligible link
// leaving the selection. Neither external endpoints nor their values are read
// into the application, even when a canvas is frozen for later replay.
func RelationBoundary(ctx context.Context, db sqlutil.Executor, tenant string, catalog Catalog, ids []string, kind string, at time.Time) ([]string, error) {
	if db == nil || tenant == "" || catalog == nil || at.IsZero() || kind == "" || len(ids) == 0 {
		return nil, ErrInvalid
	}
	filter, args := relationFilter(RelationPlan{Tenant: tenant, Catalog: catalog, Selection: RelationSelection{Direction: "both", ObjectIDs: ids, At: at, RelationTypes: []string{kind}}})
	if filter == "" {
		return nil, nil
	}
	stmt := `SELECT DISTINCT CASE WHEN rel.from_entity_id=ANY(?::text[]) THEN rel.from_entity_id ELSE rel.to_entity_id END` + filter +
		` AND ((rel.from_entity_id=ANY(?::text[])) <> (rel.to_entity_id=ANY(?::text[]))) ORDER BY 1`
	args = append(append([]any{ids}, args...), ids, ids)
	rows, err := db.QueryContext(ctx, stmt, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

type BackingBoundarySpec struct {
	BridgeEntity string
	SourceLink   string
	TargetLink   string
	EntityTypes  []string
	// CheckRow validates endpoint types and bridge temporal/business-state
	// eligibility at the query instant without retaining external identifiers.
	CheckRow func(srcType, dstType string, rawProps []byte, businessState, expiresAt string) (bool, error)
}

// BackingRelationBoundary reports only authorized in-scope anchor IDs with an
// eligible object-backed link crossing outside ids. Neither external endpoints
// nor bridge contract payloads are returned or retained.
func BackingRelationBoundary(ctx context.Context, db sqlutil.Executor, tenant string, spec BackingBoundarySpec, ids []string, at time.Time) ([]string, error) {
	if db == nil || tenant == "" || at.IsZero() || len(ids) == 0 || slices.Contains(ids, "") ||
		spec.BridgeEntity == "" || spec.SourceLink == "" || spec.TargetLink == "" || len(spec.EntityTypes) == 0 {
		return nil, ErrInvalid
	}
	stmt := `SELECT CASE WHEN src.id=ANY(?::text[]) THEN src.id ELSE dst.id END,
 b.props,COALESCE(b.business_state,''),COALESCE(CAST(b.expires_at AS TEXT),''),
 src.entity_type,dst.entity_type
 FROM entity b
 JOIN entity_relation l ON l.tenant_id=b.tenant_id AND l.from_entity_id=b.id
 JOIN entity_relation r ON r.tenant_id=b.tenant_id AND r.from_entity_id=b.id
 JOIN entity src ON src.tenant_id=b.tenant_id AND src.id=l.to_entity_id AND src.lifecycle_state='active'
 JOIN entity dst ON dst.tenant_id=b.tenant_id AND dst.id=r.to_entity_id AND dst.lifecycle_state='active'
 WHERE b.tenant_id=? AND b.entity_type=? AND b.lifecycle_state='active'
 AND l.relation_type=? AND r.relation_type=?
 AND src.entity_type=ANY(?::text[]) AND dst.entity_type=ANY(?::text[])`
	args := []any{ids, tenant, spec.BridgeEntity, spec.SourceLink, spec.TargetLink, spec.EntityTypes, spec.EntityTypes}
	for _, side := range []string{"l", "r"} {
		q, bound := sqlutil.EligibleRelation(side, at)
		stmt += q
		args = append(args, bound...)
	}
	stmt += ` AND ((src.id=ANY(?::text[])) <> (dst.id=ANY(?::text[]))) ORDER BY 1`
	args = append(args, ids, ids)
	rows, err := db.QueryContext(ctx, stmt, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	anchors := map[string]bool{}
	for rows.Next() {
		var anchor, status, expires, srcType, dstType string
		var raw []byte
		if err := rows.Scan(&anchor, &raw, &status, &expires, &srcType, &dstType); err != nil {
			return nil, err
		}
		active := true
		if spec.CheckRow != nil {
			active, err = spec.CheckRow(srcType, dstType, raw, status, expires)
			if err != nil {
				return nil, err
			}
		}
		if active {
			anchors[anchor] = true
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]string, 0, len(anchors))
	for id := range anchors {
		out = append(out, id)
	}
	slices.Sort(out)
	return out, nil
}

// Use exactly the same catalog, tenant, validity and endpoint predicates for
// existence checks as for reading values.
func relationFilter(p RelationPlan) (string, []any) {
	f := p.Selection
	stmt := ` FROM entity_relation rel
 JOIN entity src ON src.id=rel.from_entity_id AND src.tenant_id=rel.tenant_id AND src.lifecycle_state='active'
 JOIN entity dst ON dst.id=rel.to_entity_id AND dst.tenant_id=rel.tenant_id AND dst.lifecycle_state='active'
 WHERE rel.tenant_id=?`
	predicate, bound := sqlutil.EligibleRelation("rel", f.At)
	stmt += predicate
	args := append([]any{p.Tenant}, bound...)
	if f.Within != nil {
		stmt += " AND rel.from_entity_id=ANY(?::text[]) AND rel.to_entity_id=ANY(?::text[])"
		args = append(args, f.Within, f.Within)
	}
	if p.Catalog != nil {
		var src, kinds, dst []string
		for name, t := range p.Catalog {
			for _, l := range t.Links {
				if l.Direction != "outgoing" || f.RelationTypes != nil && !slices.Contains(f.RelationTypes, l.RelationType) {
					continue
				}
				src = append(src, name)
				kinds = append(kinds, l.RelationType)
				dst = append(dst, l.TargetType)
			}
		}
		if len(kinds) == 0 {
			return "", nil
		}
		stmt += " AND (src.entity_type,rel.relation_type,dst.entity_type) IN (SELECT * FROM unnest(?::text[],?::text[],?::text[]))"
		args = append(args, src, kinds, dst)
	}
	if f.RelationIDs != nil {
		stmt += " AND rel.relation_id=ANY(?::text[])"
		args = append(args, f.RelationIDs)
	}
	if f.RelationTypes != nil {
		stmt += " AND rel.relation_type=ANY(?::text[])"
		args = append(args, f.RelationTypes)
	}
	// Keep the id, anchor type and opposite type on the same side of the
	// disjunction, including when direction=both. No client SQL identifiers.
	if f.ObjectIDs != nil || f.EntityTypes != nil || f.TargetType != "" {
		side := func(id, anchor, other string) string {
			var tests []string
			if f.ObjectIDs != nil {
				tests = append(tests, id+"=ANY(?::text[])")
				args = append(args, f.ObjectIDs)
			}
			if f.EntityTypes != nil {
				tests = append(tests, anchor+".entity_type=ANY(?::text[])")
				args = append(args, f.EntityTypes)
			}
			if f.TargetType != "" {
				tests = append(tests, other+".entity_type=?")
				args = append(args, f.TargetType)
			}
			return "(" + strings.Join(tests, " AND ") + ")"
		}
		var where []string
		if f.Direction != "in" {
			where = append(where, side("rel.from_entity_id", "src", "dst"))
		}
		if f.Direction != "out" {
			where = append(where, side("rel.to_entity_id", "dst", "src"))
		}
		stmt += " AND (" + strings.Join(where, " OR ") + ")"
	}
	return stmt, args
}
