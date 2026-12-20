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

	"dintal.io/harvest/foundry/functions"
	"dintal.io/harvest/foundry/logicassets"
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
	db        *sqlutil.DB
	snap      snapshot.Provider
	sets      *objectset.Service
	functions *functions.Service
	rules     *logicassets.Store
	eval      Evaluator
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

func (data *graph) clone() *graph {
	clonedNodes := make(map[string]Node, len(data.nodes))
	for id, n := range data.nodes {
		cp := n
		cp.Properties = maps.Clone(n.Properties)
		if cp.Properties == nil {
			cp.Properties = map[string]any{}
		}
		initNodeSlices(&cp)
		clonedNodes[id] = cp
	}
	clonedEdges := make([]Edge, len(data.edges))
	for i, e := range data.edges {
		cp := e
		cp.Properties = maps.Clone(e.Properties)
		if cp.Properties == nil {
			cp.Properties = map[string]any{}
		}
		clonedEdges[i] = cp
	}
	return &graph{
		nodes:     clonedNodes,
		edges:     clonedEdges,
		truncated: data.truncated,
	}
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
		(scope.DataTenant != scope.Tenant && !isLocalDemoScope(scope)) {
		return nil, query.ErrInvalid
	}
	return model, nil
}

// PublishedView pins all lookups in one request to the same published ontology.
// The caller checks the visible preset list again at execution time.
func (svc *Service) PublishedView(scope Scope) (*Service, *schema.OntologyModel, []schema.GraphReasoningPreset, error) {
	model, err := svc.model(scope)
	if err != nil {
		return nil, nil, nil, err
	}
	view := *svc
	view.snap = snapshot.Static{Model: model}
	return &view, model, offeredPresets(model), nil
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
		edge.HumanOnly = model != nil && model.IsHumanOnlyRelation(edge.RelationType)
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

// readIncidentNeighborhood loads 1-hop incident active edges and their endpoint nodes for
// authoritative Ontology Function & Rule evaluation without scanning the entire tenant graph.
func readIncidentNeighborhood(ctx context.Context, tx *sqlutil.Tx, tenant string, model *schema.OntologyModel, baseNodes map[string]Node) (*graph, error) {
	if len(baseNodes) == 0 {
		return &graph{nodes: map[string]Node{}, edges: []Edge{}}, nil
	}
	ids := slices.Sorted(maps.Keys(baseNodes))
	inClause := `?` + strings.Repeat(",?", len(ids)-1)
	queryText := `SELECT rel.relation_id,rel.relation_type,rel.from_entity_id,rel.to_entity_id,COALESCE(rel.confidence,0),rel.properties
		FROM entity_relation rel
		JOIN entity src ON src.id=rel.from_entity_id AND src.tenant_id=rel.tenant_id AND src.lifecycle_state='active'
		JOIN entity dst ON dst.id=rel.to_entity_id AND dst.tenant_id=rel.tenant_id AND dst.lifecycle_state='active'
		WHERE rel.tenant_id=? AND rel.lifecycle_state='active' AND rel.review_state='approved'
		AND (rel.from_entity_id IN (` + inClause + `) OR rel.to_entity_id IN (` + inClause + `))
		ORDER BY rel.relation_id LIMIT ?`
	args := make([]any, 0, 2+2*len(ids))
	args = append(args, tenant)
	for _, id := range ids {
		args = append(args, id)
	}
	for _, id := range ids {
		args = append(args, id)
	}
	args = append(args, maxScannedEdges)
	rows, err := tx.QueryContext(ctx, queryText, args...)
	if err != nil {
		return nil, err
	}
	edges, err := scanEdgeRows(rows, model)
	rows.Close()
	if err != nil {
		return nil, err
	}
	allNodes := maps.Clone(baseNodes)
	missingIDs := []string{}
	seenMissing := map[string]bool{}
	for _, e := range edges {
		for _, endpoint := range []string{e.From, e.To} {
			if _, ok := allNodes[endpoint]; !ok && !seenMissing[endpoint] && len(missingIDs) < maxSeeds {
				seenMissing[endpoint] = true
				missingIDs = append(missingIDs, endpoint)
			}
		}
	}
	if len(missingIDs) > 0 {
		extra, err := readNodes(ctx, tx, tenant, model, missingIDs, false)
		if err != nil {
			return nil, err
		}
		maps.Copy(allNodes, extra)
	}
	return &graph{nodes: allNodes, edges: edges}, nil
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
		for _, key := range append([]string{"legal_name", "name", "masked_name"}, def.IdentityFields...) {
			if value, ok := node.Properties[key]; ok && strings.TrimSpace(fmt.Sprint(value)) != "" {
				node.Label = fmt.Sprint(value)
				break
			}
		}
		initNodeSlices(&node)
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

// SearchNodes searches active tenant entities by keyword, optional Ontology EntityType, and optional Ontology Interface.
func (svc *Service) SearchNodes(ctx context.Context, scope Scope, keyword, entityType string, interfaceFilter ...string) ([]Node, error) {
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
	ifaceName := ""
	if len(interfaceFilter) > 0 {
		ifaceName = strings.TrimSpace(interfaceFilter[0])
	}
	var allowedTypes []string
	if ifaceName != "" {
		if _, ok := model.InterfaceByName(ifaceName); !ok {
			return nil, query.ErrInvalid
		}
		allowedTypes = model.ExpandSubjectTypes(ifaceName)
		if len(allowedTypes) == 0 {
			return []Node{}, nil
		}
		if entityType != "" && !slices.Contains(allowedTypes, entityType) {
			return []Node{}, nil
		}
	}
	if entityType != "" {
		allowedTypes = []string{entityType}
	}

	tx, err := svc.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	sqlText := `SELECT id,entity_type,props FROM entity WHERE tenant_id=? AND lifecycle_state='active'`
	args := []any{scope.DataTenant}
	if len(allowedTypes) == 1 {
		sqlText += ` AND entity_type=?`
		args = append(args, allowedTypes[0])
	} else if len(allowedTypes) > 1 {
		sqlText += ` AND entity_type IN (?` + strings.Repeat(",?", len(allowedTypes)-1) + `)`
		for _, t := range allowedTypes {
			args = append(args, t)
		}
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
	mapped := map[string]Node{}
	err = scanNodeRows(rows, model, mapped)
	rows.Close()
	if err != nil {
		return nil, err
	}
	out := make([]Node, 0, min(len(mapped), 50))
	matchedMap := map[string]Node{}
	for _, id := range slices.Sorted(maps.Keys(mapped)) {
		node := mapped[id]
		if !nodeMatchesKeyword(node, lowerKeyword) {
			continue
		}
		out = append(out, node)
		matchedMap[id] = node
		if len(out) >= 50 {
			break
		}
	}
	if len(out) > 0 {
		evalGraph, err := readIncidentNeighborhood(ctx, tx, scope.DataTenant, model, matchedMap)
		if err != nil {
			return nil, err
		}
		_ = tx.Rollback()
		bundle, err := svc.loadOntologyAssets(ctx, scope, model, nil, nil)
		if err != nil {
			return nil, err
		}
		out = svc.enrichNodeSlice(ctx, scope, model, bundle, evalGraph, out)
	}
	return out, nil
}

func (svc *Service) loadWithCandidates(ctx context.Context, tenant string, model *schema.OntologyModel, required, candidates []string, preview *Overview) (*graph, map[string]int, map[string]int, error) {
	tx, err := svc.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return nil, nil, nil, err
	}
	defer tx.Rollback()
	edges, err := readEdges(ctx, tx, tenant, model)
	if err != nil {
		return nil, nil, nil, err
	}
	ids := map[string]bool{}
	var entityCounts, relCounts map[string]int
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
		entityCounts, relCounts, err = preview.catalog(ctx, tx, tenant, model, edges)
		if err != nil {
			return nil, nil, nil, err
		}
	}
	nodes, err := readNodes(ctx, tx, tenant, model, slices.Sorted(maps.Keys(ids)), preview != nil)
	if err != nil {
		return nil, nil, nil, err
	}
	if preview != nil && len(nodes) > 0 {
		missing := []string{}
		seen := map[string]bool{}
		for _, e := range edges {
			_, hasFrom := nodes[e.From]
			_, hasTo := nodes[e.To]
			if hasFrom && !hasTo && !seen[e.To] && len(missing) < maxSeeds {
				seen[e.To] = true
				missing = append(missing, e.To)
			} else if hasTo && !hasFrom && !seen[e.From] && len(missing) < maxSeeds {
				seen[e.From] = true
				missing = append(missing, e.From)
			}
		}
		if len(missing) > 0 {
			extra, extraErr := readNodes(ctx, tx, tenant, model, missing, false)
			if extraErr != nil {
				return nil, nil, nil, extraErr
			}
			// Keep preview SeedNodes bounded to 50 while attaching extra neighbors for 1-hop Ontology evaluation.
			previewIDs := slices.Sorted(maps.Keys(nodes))
			for _, pid := range previewIDs {
				preview.SeedNodes = append(preview.SeedNodes, nodes[pid])
			}
			maps.Copy(nodes, extra)
		}
	}
	for _, id := range required {
		if _, ok := nodes[id]; !ok {
			return nil, nil, nil, sql.ErrNoRows
		}
	}
	return &graph{nodes: nodes, edges: edges, truncated: len(edges) == maxScannedEdges}, entityCounts, relCounts, nil
}

func (svc *Service) load(ctx context.Context, tenant string, model *schema.OntologyModel, required []string, preview *Overview) (*graph, map[string]int, map[string]int, error) {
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

func (out *Overview) catalog(ctx context.Context, tx *sqlutil.Tx, tenant string, model *schema.OntologyModel, edges []Edge) (map[string]int, map[string]int, error) {
	rows, err := tx.QueryContext(ctx, `SELECT entity_type,COUNT(*) FROM entity WHERE tenant_id=? AND lifecycle_state='active' GROUP BY entity_type`, tenant)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	counts := map[string]int{}
	for rows.Next() {
		var key string
		var count int
		if err := rows.Scan(&key, &count); err != nil {
			return nil, nil, err
		}
		counts[key] = count
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	for _, key := range slices.Sorted(maps.Keys(model.EntityTypes)) {
		out.EntityTypes = append(out.EntityTypes, EntityTypeMeta{key, cmp.Or(model.EntityTypes[key].Alias, key), counts[key]})
	}
	links := map[string]int{}
	for _, edge := range edges {
		links[edge.RelationType]++
	}
	for _, relation := range model.Relations {
		srcs, dsts := relationEndpoints(model, relation)
		meta := RelationTypeMeta{Key: relation.Type, Label: cmp.Or(relation.Alias, relation.Type), Count: links[relation.Type],
			SourceTypes: srcs, TargetTypes: dsts, WeightFields: []string{}}
		for _, prop := range relation.Properties {
			if prop.Type == "rate_bps" || strings.HasSuffix(prop.Name, "_bps") {
				meta.WeightFields = append(meta.WeightFields, prop.Name)
			}
		}
		slices.Sort(meta.WeightFields)
		out.RelationTypes = append(out.RelationTypes, meta)
	}
	slices.SortStableFunc(out.RelationTypes, func(left, right RelationTypeMeta) int { return cmp.Compare(left.Key, right.Key) })
	return counts, links, nil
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
		Domain:           model.Domain,
		DomainLabel:      cmp.Or(model.DomainLabel(model.Domain), strings.TrimSpace(model.Description), model.Domain),
		ModelVersion:     model.Version,
		Base:             model.Version,
		Sample:           scope.Tenant != scope.DataTenant,
		CanWriteSets:     canWrite,
		CanWriteGraphs:   canWrite,
		EntityTypes:      []EntityTypeMeta{},
		RelationTypes:    []RelationTypeMeta{},
		ReasoningPresets: offeredPresets(model),
		Skeleton:         emptySkeleton(),
		ObjectSets:       assets,
		Graphs:           graphs,
		SeedNodes:        []Node{},
	}
	data, entityCounts, relCounts, err := svc.load(ctx, scope.DataTenant, model, nil, out)
	if err != nil {
		return nil, err
	}
	bundle, err := svc.loadOntologyAssets(ctx, scope, model, entityCounts, relCounts)
	if err != nil {
		return nil, err
	}
	out.Skeleton = bundle.Skeleton
	if len(out.SeedNodes) == 0 {
		for _, id := range slices.Sorted(maps.Keys(data.nodes)) {
			out.SeedNodes = append(out.SeedNodes, data.nodes[id])
			if len(out.SeedNodes) >= 50 {
				break
			}
		}
	}
	out.SeedNodes = svc.enrichNodeSlice(ctx, scope, model, bundle, data, out.SeedNodes)
	enrichedByID := make(map[string]Node, len(out.SeedNodes))
	selected := map[string]bool{}
	for _, n := range out.SeedNodes {
		enrichedByID[n.ID] = n
		if len(selected) < 40 {
			selected[n.ID] = true
		}
	}
	out.InitialGraph = data.subgraph(selected, nil)
	for i := range out.InitialGraph.Nodes {
		if enriched, ok := enrichedByID[out.InitialGraph.Nodes[i].ID]; ok {
			out.InitialGraph.Nodes[i] = enriched
		}
	}
	out.InitialGraph.Truncated = data.truncated || len(out.SeedNodes) > 40
	return out, nil
}

func (data *graph) subgraph(nodes, edges map[string]bool) Subgraph {
	out := Subgraph{Nodes: []Node{}, Edges: []Edge{}, Truncated: data.truncated}
	for _, id := range slices.Sorted(maps.Keys(nodes)) {
		node := data.nodes[id]
		initNodeSlices(&node)
		out.Nodes = append(out.Nodes, node)
	}
	for _, edge := range data.edges {
		if nodes[edge.From] && nodes[edge.To] && (edges == nil || edges[edge.ID]) {
			out.Edges = append(out.Edges, edge)
		}
	}
	return out
}
