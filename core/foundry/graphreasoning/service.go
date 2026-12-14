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
	maxScannedEdges  = 10000
	maxSubgraphEdges = 1000
	maxSeeds         = 300
	nodeBatchSize    = 500
	queryTimeout     = 8 * time.Second
)

type Service struct {
	db   *sqlutil.DB
	snap snapshot.Provider
	sets *objectset.Service
}

func New(db *sql.DB, snap snapshot.Provider, sets *objectset.Service) *Service {
	if db == nil {
		return &Service{snap: snap, sets: sets}
	}
	wrapped := sqlutil.Wrap(db)
	_, _ = wrapped.ExecContext(context.Background(), graphTableDDL)
	return &Service{db: wrapped, snap: snap, sets: sets}
}

type graph struct {
	nodes     map[string]Node
	edges     []Edge
	truncated bool
}

func (data *graph) restrictToNodes(allowedIDs []string) error {
	if len(allowedIDs) == 0 {
		return nil
	}
	cleaned, err := cleanIDs(allowedIDs, maxSeeds)
	if err != nil {
		return err
	}
	keep := make(map[string]bool, len(cleaned))
	filteredNodes := make(map[string]Node, len(cleaned))
	for _, id := range cleaned {
		node, ok := data.nodes[id]
		if !ok {
			return sql.ErrNoRows
		}
		keep[id] = true
		filteredNodes[id] = node
	}
	filteredEdges := make([]Edge, 0, len(data.edges))
	for _, e := range data.edges {
		if keep[e.From] && keep[e.To] {
			filteredEdges = append(filteredEdges, e)
		}
	}
	data.nodes = filteredNodes
	data.edges = filteredEdges
	return nil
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

func scanEdgeRows(rows *sql.Rows, model *schema.OntologyModel) ([]Edge, error) {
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
		var err error
		edge.Properties, err = scalars(raw)
		if err != nil {
			return nil, err
		}
		edges = append(edges, edge)
	}
	return edges, rows.Err()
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
	return scanEdgeRows(rows, model)
}

func readSubgraphEdges(ctx context.Context, tx *sqlutil.Tx, tenant string, model *schema.OntologyModel, nodeIDs []string, limit int) ([]Edge, error) {
	if len(nodeIDs) == 0 || limit <= 0 {
		return []Edge{}, nil
	}
	inClause := `?` + strings.Repeat(",?", len(nodeIDs)-1)
	queryText := `SELECT rel.relation_id,rel.relation_type,rel.from_entity_id,rel.to_entity_id,COALESCE(rel.confidence,0),rel.properties
		FROM entity_relation rel
		JOIN entity src ON src.id=rel.from_entity_id AND src.tenant_id=rel.tenant_id AND src.lifecycle_state='active'
		JOIN entity dst ON dst.id=rel.to_entity_id AND dst.tenant_id=rel.tenant_id AND dst.lifecycle_state='active'
		WHERE rel.tenant_id=? AND rel.lifecycle_state='active' AND rel.review_state='approved'
		AND rel.from_entity_id IN (` + inClause + `) AND rel.to_entity_id IN (` + inClause + `)
		ORDER BY rel.relation_id LIMIT ?`
	args := make([]any, 0, 2+2*len(nodeIDs))
	args = append(args, tenant)
	for _, id := range nodeIDs {
		args = append(args, id)
	}
	for _, id := range nodeIDs {
		args = append(args, id)
	}
	args = append(args, limit)
	rows, err := tx.QueryContext(ctx, queryText, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanEdgeRows(rows, model)
}

func scanNodeRows(rows *sql.Rows, model *schema.OntologyModel, target map[string]Node) error {
	for rows.Next() {
		var node Node
		var raw sql.NullString
		if err := rows.Scan(&node.ID, &node.EntityType, &raw); err != nil {
			return err
		}
		var err error
		node.Properties, err = scalars(raw)
		if err != nil {
			return err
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
		target[node.ID] = node
	}
	return rows.Err()
}

func readNodes(ctx context.Context, tx *sqlutil.Tx, tenant string, model *schema.OntologyModel, ids []string, preview bool) (map[string]Node, error) {
	nodes := map[string]Node{}
	if preview {
		rows, err := tx.QueryContext(ctx,
			`SELECT id,entity_type,props FROM entity WHERE tenant_id=? AND lifecycle_state='active' ORDER BY id LIMIT 50`,
			tenant,
		)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		if err := scanNodeRows(rows, model, nodes); err != nil {
			return nil, err
		}
		return nodes, nil
	}
	if len(ids) == 0 {
		return nodes, nil
	}
	// Chunk IN (...) clauses to stay well within SQLite's 32,766 bind parameter ceiling.
	for start := 0; start < len(ids); start += nodeBatchSize {
		batch := ids[start:min(start+nodeBatchSize, len(ids))]
		text := `SELECT id,entity_type,props FROM entity WHERE tenant_id=? AND lifecycle_state='active' AND id IN (?` +
			strings.Repeat(",?", len(batch)-1) + `)`
		args := make([]any, 0, 1+len(batch))
		args = append(args, tenant)
		for _, id := range batch {
			args = append(args, id)
		}
		rows, err := tx.QueryContext(ctx, text, args...)
		if err != nil {
			return nil, err
		}
		err = scanNodeRows(rows, model, nodes)
		rows.Close()
		if err != nil {
			return nil, err
		}
	}
	return nodes, nil
}

func escapeLikePattern(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return r.Replace(s)
}

func nodeMatchesKeyword(node Node, lowerKeyword string) bool {
	if lowerKeyword == "" {
		return true
	}
	if strings.Contains(strings.ToLower(node.ID), lowerKeyword) ||
		strings.Contains(strings.ToLower(node.Label), lowerKeyword) ||
		strings.Contains(strings.ToLower(node.EntityType), lowerKeyword) ||
		strings.Contains(strings.ToLower(node.TypeLabel), lowerKeyword) {
		return true
	}
	for _, val := range node.Properties {
		if str, ok := val.(string); ok && strings.Contains(strings.ToLower(str), lowerKeyword) {
			return true
		}
	}
	return false
}

// SearchNodes searches active tenant entities by keyword (id / label / string properties) and optional entityType.
func (svc *Service) SearchNodes(ctx context.Context, scope Scope, keyword, entityType string) ([]Node, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()
	model, err := svc.model(scope)
	if err != nil {
		return nil, err
	}
	entityType = strings.TrimSpace(entityType)
	if entityType != "" {
		if _, ok := model.EntityTypes[entityType]; !ok {
			return nil, query.ErrInvalid
		}
	}
	tx, err := svc.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	sqlText := `SELECT id,entity_type,props FROM entity WHERE tenant_id=? AND lifecycle_state='active'`
	args := []any{scope.DataTenant}
	if entityType != "" {
		sqlText += ` AND entity_type=?`
		args = append(args, entityType)
	}
	keyword = strings.TrimSpace(keyword)
	lowerKeyword := strings.ToLower(keyword)
	limit := 50
	if lowerKeyword != "" {
		like := "%" + escapeLikePattern(lowerKeyword) + "%"
		sqlText += ` AND (LOWER(id) LIKE ? ESCAPE '\' OR LOWER(CAST(props AS TEXT)) LIKE ? ESCAPE '\')`
		args = append(args, like, like)
		limit = 200
	}
	sqlText += ` ORDER BY id LIMIT ?`
	args = append(args, limit)
	rows, err := tx.QueryContext(ctx, sqlText, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	mapped := map[string]Node{}
	if err := scanNodeRows(rows, model, mapped); err != nil {
		return nil, err
	}
	out := make([]Node, 0, min(len(mapped), 50))
	for _, id := range slices.Sorted(maps.Keys(mapped)) {
		node := mapped[id]
		if !nodeMatchesKeyword(node, lowerKeyword) {
			continue
		}
		out = append(out, node)
		if len(out) >= 50 {
			break
		}
	}
	return out, nil
}

func (svc *Service) loadWithCandidates(ctx context.Context, tenant string, model *schema.OntologyModel, required, candidates []string, preview *Overview) (*graph, error) {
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
		for _, id := range candidates {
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

func (svc *Service) load(ctx context.Context, tenant string, model *schema.OntologyModel, required []string, preview *Overview) (*graph, error) {
	return svc.loadWithCandidates(ctx, tenant, model, required, nil, preview)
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
	graphs, err := svc.ListGraphs(ctx, scope, "")
	if err != nil {
		return nil, err
	}
	out := &Overview{
		Domain:         model.Domain,
		ModelVersion:   model.Version,
		Base:           model.Version,
		Sample:         scope.Tenant != scope.DataTenant,
		CanWriteSets:   canWrite,
		CanWriteGraphs: canWrite,
		EntityTypes:    []EntityTypeMeta{},
		RelationTypes:  []RelationTypeMeta{},
		ObjectSets:     assets,
		Graphs:         graphs,
		SeedNodes:      []Node{},
	}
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
