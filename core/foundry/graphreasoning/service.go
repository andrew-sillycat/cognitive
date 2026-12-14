package graphreasoning

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"time"

	"dintal.io/harvest/foundry/objectset"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/ontology/query"
	"dintal.io/ontology/schema"
	"dintal.io/ontology/store/sqlutil"
)

const (
	maxScannedEdges = 10000
	maxSeeds        = 300
	queryTimeout    = 8 * time.Second
)

type Service struct {
	db   *sqlutil.DB
	snap snapshot.Provider
	sets *objectset.Service
}

func New(db *sql.DB, snap snapshot.Provider, sets *objectset.Service) *Service {
	return &Service{db: sqlutil.Wrap(db), snap: snap, sets: sets}
}

type graph struct {
	nodes     map[string]Node
	edges     []Edge
	truncated bool
}

func (svc *Service) model(scope Scope) (*schema.OntologyModel, error) {
	model := svc.snap.CurrentModel()
	if model == nil || scope.Tenant == "" || scope.Org == "" || scope.User == "" || scope.DataTenant == "" ||
		(scope.DataTenant != scope.Tenant && !strings.HasPrefix(scope.Tenant, "local-demo:")) {
		return nil, query.ErrInvalid
	}
	return model, nil
}

func scalars(raw sql.NullString) (map[string]any, error) {
	props := map[string]any{}
	if !raw.Valid || strings.TrimSpace(raw.String) == "" || raw.String == `""` {
		return props, nil
	}
	if err := json.Unmarshal([]byte(raw.String), &props); err != nil {
		return nil, err
	}
	if props == nil {
		return map[string]any{}, nil
	}
	for key, value := range props {
		switch number := value.(type) {
		case string, bool:
		case float64:
			if math.Abs(number) > maxSafe {
				delete(props, key)
			} else if number == math.Trunc(number) {
				props[key] = int64(number)
			}
		default:
			delete(props, key)
		}
	}
	return props, nil
}

func readEdges(ctx context.Context, tx *sqlutil.Tx, tenant string, model *schema.OntologyModel) ([]Edge, error) {
	rows, err := tx.QueryContext(ctx, `SELECT rel.relation_id,rel.relation_type,rel.from_entity_id,rel.to_entity_id,COALESCE(rel.confidence,0),rel.properties
		FROM entity_relation rel
		JOIN entity src ON src.id=rel.from_entity_id AND src.tenant_id=rel.tenant_id AND src.lifecycle_state='active'
		JOIN entity dst ON dst.id=rel.to_entity_id AND dst.tenant_id=rel.tenant_id AND dst.lifecycle_state='active'
		WHERE rel.tenant_id=? AND rel.lifecycle_state='active' AND rel.review_state='approved'
		ORDER BY rel.relation_id LIMIT ?`, tenant, maxScannedEdges)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	labels := map[string]string{}
	for _, relation := range model.Relations {
		labels[relation.Type] = relation.Alias
	}
	edges := []Edge{}
	for rows.Next() {
		var edge Edge
		var raw sql.NullString
		if err := rows.Scan(&edge.ID, &edge.RelationType, &edge.From, &edge.To, &edge.Confidence, &raw); err != nil {
			return nil, err
		}
		edge.Label = cmp.Or(labels[edge.RelationType], edge.RelationType)
		edge.Properties, err = scalars(raw)
		if err != nil {
			return nil, err
		}
		edges = append(edges, edge)
	}
	return edges, rows.Err()
}

func readNodes(ctx context.Context, tx *sqlutil.Tx, tenant string, model *schema.OntologyModel, ids []string, preview bool) (map[string]Node, error) {
	text := `SELECT id,entity_type,props FROM entity WHERE tenant_id=? AND lifecycle_state='active'`
	args := []any{tenant}
	nodes := map[string]Node{}
	if preview {
		text += ` ORDER BY id LIMIT 50`
	} else if len(ids) == 0 {
		return nodes, nil
	} else {
		text += ` AND id IN (?` + strings.Repeat(",?", len(ids)-1) + ")"
		for _, id := range ids {
			args = append(args, id)
		}
	}
	rows, err := tx.QueryContext(ctx, text, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var node Node
		var raw sql.NullString
		if err := rows.Scan(&node.ID, &node.EntityType, &raw); err != nil {
			return nil, err
		}
		node.Properties, err = scalars(raw)
		if err != nil {
			return nil, err
		}
		def := model.EntityTypes[node.EntityType]
		node.TypeLabel = cmp.Or(def.Alias, node.EntityType)
		node.Label = node.ID
		for _, key := range append([]string{"legal_name", "name"}, def.IdentityFields...) {
			if value, ok := node.Properties[key]; ok && strings.TrimSpace(fmt.Sprint(value)) != "" {
				node.Label = fmt.Sprint(value)
				break
			}
		}
		nodes[node.ID] = node
	}
	return nodes, rows.Err()
}

func (svc *Service) load(ctx context.Context, tenant string, model *schema.OntologyModel, required []string, preview *Overview) (*graph, error) {
	tx, err := svc.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	edges, err := readEdges(ctx, tx, tenant, model)
	if err != nil {
		return nil, err
	}
	ids := map[string]bool{}
	if preview == nil {
		for _, id := range required {
			ids[id] = true
		}
		for _, edge := range edges {
			ids[edge.From], ids[edge.To] = true, true
		}
	} else {
		if err := preview.catalog(ctx, tx, tenant, model, edges); err != nil {
			return nil, err
		}
	}
	nodes, err := readNodes(ctx, tx, tenant, model, slices.Sorted(maps.Keys(ids)), preview != nil)
	if err != nil {
		return nil, err
	}
	for _, id := range required {
		if _, ok := nodes[id]; !ok {
			return nil, sql.ErrNoRows
		}
	}
	return &graph{nodes: nodes, edges: edges, truncated: len(edges) == maxScannedEdges}, nil
}

func endpoints(single string, many []string) []string {
	values := append([]string{}, many...)
	if single != "" {
		values = append(values, single)
	}
	slices.Sort(values)
	return slices.Compact(values)
}

func (out *Overview) catalog(ctx context.Context, tx *sqlutil.Tx, tenant string, model *schema.OntologyModel, edges []Edge) error {
	rows, err := tx.QueryContext(ctx, `SELECT entity_type,COUNT(*) FROM entity WHERE tenant_id=? AND lifecycle_state='active' GROUP BY entity_type`, tenant)
	if err != nil {
		return err
	}
	defer rows.Close()
	counts := map[string]int{}
	for rows.Next() {
		var key string
		var count int
		if err := rows.Scan(&key, &count); err != nil {
			return err
		}
		counts[key] = count
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, key := range slices.Sorted(maps.Keys(model.EntityTypes)) {
		out.EntityTypes = append(out.EntityTypes, EntityTypeMeta{key, cmp.Or(model.EntityTypes[key].Alias, key), counts[key]})
	}
	links := map[string]int{}
	for _, edge := range edges {
		links[edge.RelationType]++
	}
	for _, relation := range model.Relations {
		meta := RelationTypeMeta{Key: relation.Type, Label: cmp.Or(relation.Alias, relation.Type), Count: links[relation.Type],
			SourceTypes: endpoints(relation.SourceEntity, relation.SourceTypes), TargetTypes: endpoints(relation.TargetEntity, relation.TargetTypes), WeightFields: []string{}}
		for _, prop := range relation.Properties {
			if prop.Type == "rate_bps" || strings.HasSuffix(prop.Name, "_bps") {
				meta.WeightFields = append(meta.WeightFields, prop.Name)
			}
		}
		slices.Sort(meta.WeightFields)
		out.RelationTypes = append(out.RelationTypes, meta)
	}
	slices.SortStableFunc(out.RelationTypes, func(left, right RelationTypeMeta) int { return cmp.Compare(left.Key, right.Key) })
	return nil
}

func (svc *Service) Overview(ctx context.Context, scope Scope, canWrite bool) (*Overview, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()
	model, err := svc.model(scope)
	if err != nil {
		return nil, err
	}
	assets, err := svc.sets.List(ctx, scope, "")
	if err != nil {
		return nil, err
	}
	out := &Overview{Domain: model.Domain, ModelVersion: model.Version, Base: model.Version, Sample: scope.Tenant != scope.DataTenant,
		CanWriteSets: canWrite, EntityTypes: []EntityTypeMeta{}, RelationTypes: []RelationTypeMeta{}, ObjectSets: assets, SeedNodes: []Node{}}
	data, err := svc.load(ctx, scope.DataTenant, model, nil, out)
	if err != nil {
		return nil, err
	}
	selected := map[string]bool{}
	for _, id := range slices.Sorted(maps.Keys(data.nodes)) {
		out.SeedNodes = append(out.SeedNodes, data.nodes[id])
		if len(selected) < 40 {
			selected[id] = true
		}
	}
	out.InitialGraph = data.subgraph(selected, nil)
	out.InitialGraph.Truncated = data.truncated || len(out.SeedNodes) > 40
	return out, nil
}

func (data *graph) subgraph(nodes, edges map[string]bool) Subgraph {
	out := Subgraph{Nodes: []Node{}, Edges: []Edge{}, Truncated: data.truncated}
	for _, id := range slices.Sorted(maps.Keys(nodes)) {
		out.Nodes = append(out.Nodes, data.nodes[id])
	}
	for _, edge := range data.edges {
		if nodes[edge.From] && nodes[edge.To] && (edges == nil || edges[edge.ID]) {
			out.Edges = append(out.Edges, edge)
		}
	}
	return out
}
