package graphreasoning

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/andrew-sillycat/cognitive/core/ontology/query"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/google/uuid"
)

const graphTableDDL = `CREATE TABLE IF NOT EXISTS graph_instance_versions (
	tenant TEXT NOT NULL,
	org TEXT NOT NULL,
	domain TEXT NOT NULL,
	graph_id TEXT NOT NULL,
	revision INTEGER NOT NULL,
	owner_id TEXT NOT NULL,
	kind TEXT NOT NULL,
	shared BOOLEAN NOT NULL,
	archived BOOLEAN NOT NULL,
	body TEXT NOT NULL,
	PRIMARY KEY (tenant, org, domain, graph_id, revision)
)`

func normalizeInstance(item *GraphInstance) {
	if item.Kind == "" {
		item.Kind = "instance"
	}
	if item.NodeIDs == nil {
		item.NodeIDs = []string{}
	}
	if item.EdgeIDs == nil {
		item.EdgeIDs = []string{}
	}
	if item.Annotations == nil {
		item.Annotations = []GraphAnnotation{}
	}
	if item.Scenarios == nil {
		item.Scenarios = []SavedScenario{}
	}
	if item.Template != nil {
		if item.Template.Relations == nil {
			item.Template.Relations = []string{}
		}
		if item.Template.BoundFunctionIDs == nil {
			item.Template.BoundFunctionIDs = []string{}
		}
		if item.Template.BoundRuleIDs == nil {
			item.Template.BoundRuleIDs = []string{}
		}
		if item.Template.BoundActionIDs == nil {
			item.Template.BoundActionIDs = []string{}
		}
	}
	if len(item.Positions) == 0 {
		item.Positions = nil
	}
	item.NodeCount = len(item.NodeIDs)
	item.EdgeCount = len(item.EdgeIDs)
}

func (svc *Service) listTenantGraphs(ctx context.Context, tenant, org, domain, user, id string, sharedOnly bool) ([]GraphInstance, error) {
	if svc.db == nil {
		return []GraphInstance{}, nil
	}
	sqlText := `WITH versions AS (
		SELECT *, MAX(revision) OVER(PARTITION BY graph_id) AS latest
		FROM graph_instance_versions
		WHERE tenant=? AND org=? AND domain=?`
	args := []any{tenant, org, domain}
	if id != "" {
		sqlText += ` AND graph_id=?`
		args = append(args, id)
	}
	sqlText += `) SELECT v.body, v.owner_id FROM versions v
		JOIN versions head ON head.graph_id=v.graph_id AND head.revision=v.latest
		WHERE NOT head.archived`
	if sharedOnly {
		sqlText += ` AND head.shared AND v.shared`
	} else {
		sqlText += ` AND (head.owner_id=? OR (head.shared AND v.shared))`
		args = append(args, user)
	}
	if id == "" {
		sqlText += ` AND v.revision=v.latest`
	}
	rows, err := svc.db.QueryContext(ctx, sqlText+` ORDER BY v.graph_id, v.revision DESC`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []GraphInstance{}
	for rows.Next() {
		var inst GraphInstance
		var body, owner string
		if err := rows.Scan(&body, &owner); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(body), &inst); err != nil {
			return nil, err
		}
		normalizeInstance(&inst)
		inst.Mine = !sharedOnly && owner == user
		out = append(out, inst)
	}
	return out, rows.Err()
}

// ListGraphs returns accessible subgraph instances and templates for the caller's scope.
// When id is provided, all accessible revisions of that graph are returned (newest first).
func (svc *Service) ListGraphs(ctx context.Context, scope Scope, id string) ([]GraphInstance, error) {
	model, err := svc.model(scope)
	if err != nil {
		return nil, err
	}
	own, err := svc.listTenantGraphs(ctx, scope.Tenant, scope.Org, model.Domain, scope.User, id, false)
	if err != nil {
		return nil, err
	}
	// Local browser demo sessions read shared baseline subgraphs from DataTenant as read-only assets.
	if isLocalDemoScope(scope) {
		seen := map[string]bool{}
		for _, g := range own {
			seen[g.ID] = true
		}
		sharedSeed, err := svc.listTenantGraphs(ctx, scope.DataTenant, "demo", model.Domain, "", id, true)
		if err != nil {
			return nil, err
		}
		for _, g := range sharedSeed {
			if !seen[g.ID] {
				g.Mine = false
				own = append(own, g)
			}
		}
	}
	if id == "" {
		slices.SortStableFunc(own, func(a, b GraphInstance) int {
			if a.Kind != b.Kind {
				if a.Kind == "instance" {
					return -1
				}
				return 1
			}
			return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.ID, b.ID))
		})
	}
	return own, nil
}

// HydrateGraph loads a saved subgraph instance or instantiates a graph template against live database facts.
func (svc *Service) HydrateGraph(ctx context.Context, scope Scope, id string, revision int, rootID string) (*HydratedGraphResponse, error) {
	return svc.HydrateGraphAt(ctx, scope, id, revision, rootID, time.Now().UTC())
}
func (svc *Service) HydrateGraphAt(ctx context.Context, scope Scope, id string, revision int, rootID string, at time.Time) (*HydratedGraphResponse, error) {
	if at.IsZero() {
		return nil, query.ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()
	if strings.TrimSpace(id) == "" || revision < 0 {
		return nil, query.ErrInvalid
	}
	model, err := svc.model(scope)
	if err != nil {
		return nil, err
	}
	history, err := svc.ListGraphs(ctx, scope, id)
	if err != nil {
		return nil, err
	}
	if len(history) == 0 {
		return nil, sql.ErrNoRows
	}
	var target *GraphInstance
	if revision == 0 {
		target = &history[0]
	} else {
		for i := range history {
			if history[i].Revision == revision {
				target = &history[i]
				break
			}
		}
	}
	if target == nil {
		return nil, sql.ErrNoRows
	}

	resp := &HydratedGraphResponse{
		Instance:         *target,
		History:          history,
		StaleNodeIDs:     []string{},
		StaleEdgeIDs:     []string{},
		StaleScenarioIDs: []string{},
	}

	rootID = strings.TrimSpace(rootID)
	bundle, err := svc.loadOntologyAssets(ctx, scope, model, nil, nil)
	if err != nil {
		return nil, err
	}
	tx, err := svc.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if target.Kind == "template" && rootID != "" {
		data, _, _, err := readGraph(ctx, tx, scope.DataTenant, model, graphRead{required: []string{rootID}, candidates: target.NodeIDs, at: at})
		if err != nil {
			return nil, err
		}
		rootNode, ok := data.nodes[rootID]
		if !ok {
			return nil, sql.ErrNoRows
		}
		tpl := target.Template
		if tpl != nil {
			if tpl.RootEntityType != "" && rootNode.EntityType != tpl.RootEntityType {
				return nil, query.ErrInvalid
			}
			if tpl.RootInterface != "" && !slices.Contains(model.ExpandSubjectTypes(tpl.RootInterface), rootNode.EntityType) {
				return nil, query.ErrInvalid
			}
		}
		facts, err := readScenarioFacts(ctx, tx, scope.DataTenant, model, target.Scenarios, data.nodes, at)
		if err != nil {
			return nil, err
		}
		_ = tx.Rollback()
		svc.markStaleScenarios(ctx, scope, model, facts, resp)
		hops := 2
		dir := "both"
		var rels []string
		if tpl != nil {
			hops = cmp.Or(tpl.MaxHops, 2)
			dir = cmp.Or(tpl.Direction, "both")
			rels = tpl.Relations
		}
		resp.Hydrated, _ = data.expand([]string{rootID}, QueryRequest{
			Mode:      "expand",
			MaxHops:   min(max(hops, 1), 4),
			Direction: dir,
			Relations: rels,
		})
		svc.enrichSubgraph(ctx, scope, model, bundle, data, &resp.Hydrated)
		return resp, nil
	}

	liveNodes, err := readNodes(ctx, tx, scope.DataTenant, model, target.NodeIDs, false)
	if err != nil {
		return nil, err
	}
	activeNodes := map[string]bool{}
	activeNodeList := make([]string, 0, len(target.NodeIDs))
	for _, nid := range target.NodeIDs {
		if _, ok := liveNodes[nid]; ok {
			activeNodes[nid] = true
			activeNodeList = append(activeNodeList, nid)
		} else {
			resp.StaleNodeIDs = append(resp.StaleNodeIDs, nid)
		}
	}
	liveEdges, err := readEdges(ctx, tx, scope.DataTenant, model, activeNodeList, false, at, maxSubgraphEdges+1)
	if err != nil {
		return nil, err
	}
	evalNeighborhood, err := readIncidentNeighborhood(ctx, tx, scope.DataTenant, model, liveNodes, at)
	if err != nil {
		return nil, err
	}
	facts, err := readScenarioFacts(ctx, tx, scope.DataTenant, model, target.Scenarios, liveNodes, at)
	if err != nil {
		return nil, err
	}
	_ = tx.Rollback()
	svc.markStaleScenarios(ctx, scope, model, facts, resp)
	truncated := len(liveEdges) > maxSubgraphEdges
	if truncated {
		liveEdges = liveEdges[:maxSubgraphEdges]
	}
	data := &graph{nodes: liveNodes, edges: liveEdges, truncated: truncated}

	var activeEdges map[string]bool
	if len(target.EdgeIDs) > 0 {
		activeEdges = map[string]bool{}
		byID := map[string]Edge{}
		for _, e := range data.edges {
			byID[e.ID] = e
		}
		for _, eid := range target.EdgeIDs {
			e, ok := byID[eid]
			if ok && activeNodes[e.From] && activeNodes[e.To] {
				activeEdges[eid] = true
			} else if !truncated {
				resp.StaleEdgeIDs = append(resp.StaleEdgeIDs, eid)
			}
		}
	}
	resp.Hydrated = data.subgraph(activeNodes, activeEdges)
	svc.enrichSubgraph(ctx, scope, model, bundle, evalNeighborhood, &resp.Hydrated)
	return resp, nil
}

func cleanIDs(values []string, limit int) ([]string, error) {
	if len(values) > limit {
		return nil, query.ErrInvalid
	}
	out := make([]string, 0, len(values))
	for _, raw := range values {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" || len(trimmed) > 128 {
			return nil, query.ErrInvalid
		}
		out = append(out, trimmed)
	}
	slices.Sort(out)
	return slices.Compact(out), nil
}

func validateGraphInput(model *schema.OntologyModel, g *GraphInstance) error {
	g.Name = strings.TrimSpace(g.Name)
	g.Description = strings.TrimSpace(g.Description)
	if g.Name == "" || utf8.RuneCountInString(g.Name) > 64 || utf8.RuneCountInString(g.Description) > 240 {
		return query.ErrInvalid
	}
	g.Kind = cmp.Or(strings.TrimSpace(g.Kind), "instance")
	if g.Kind != "instance" && g.Kind != "template" {
		return query.ErrInvalid
	}
	var err error
	if g.NodeIDs, err = cleanIDs(g.NodeIDs, maxSeeds); err != nil {
		return err
	}
	if g.EdgeIDs, err = cleanIDs(g.EdgeIDs, maxSubgraphEdges); err != nil {
		return err
	}
	if len(g.Annotations) > 100 || len(g.Scenarios) > 20 || len(g.Positions) > maxSeeds {
		return query.ErrInvalid
	}
	for posID, pt := range g.Positions {
		if strings.TrimSpace(posID) != posID || posID == "" || len(posID) > 128 ||
			pt.X < -100000 || pt.X > 100000 || pt.Y < -100000 || pt.Y > 100000 {
			return query.ErrInvalid
		}
	}
	cleanedNotes := make([]GraphAnnotation, 0, len(g.Annotations))
	for _, note := range g.Annotations {
		note.TargetID = strings.TrimSpace(note.TargetID)
		note.Label = strings.TrimSpace(note.Label)
		note.TargetKind = cmp.Or(strings.TrimSpace(note.TargetKind), "node")
		if note.TargetID == "" || note.Label == "" || utf8.RuneCountInString(note.Label) > 200 ||
			(note.TargetKind != "node" && note.TargetKind != "edge") {
			return query.ErrInvalid
		}
		cleanedNotes = append(cleanedNotes, note)
	}
	g.Annotations = cleanedNotes

	cleanedScenarios := make([]SavedScenario, 0, len(g.Scenarios))
	for _, sc := range g.Scenarios {
		sc.Name = strings.TrimSpace(sc.Name)
		sc.Preset = strings.TrimSpace(sc.Preset)
		sc.EntityID = strings.TrimSpace(sc.EntityID)
		sc.RelationAnchorID = strings.TrimSpace(sc.RelationAnchorID)
		sc.Property = strings.TrimSpace(sc.Property)
		if sc.CanvasOnly && (sc.ObjectSet != nil || len(g.NodeIDs) == 0 || !slices.Contains(g.NodeIDs, sc.EntityID) ||
			sc.RelationAnchorID != "" && !slices.Contains(g.NodeIDs, sc.RelationAnchorID)) {
			return query.ErrInvalid
		}
		sc.ShockKind = cmp.Or(strings.TrimSpace(sc.ShockKind), "collateral")
		if err := sc.pinPreset(model); err != nil {
			return err
		}
		if sc.MaxHops == 0 {
			req := QueryRequest{Mode: "simulate", Preset: sc.Preset}
			if err := resolveSearchSpec(model, &req); err != nil {
				return err
			}
			sc.MaxHops = cmp.Or(req.Spec.MaxHops, 3)
		}
		if sc.ObjectSet != nil && strings.TrimSpace(sc.ObjectSet.ID) == "" && sc.ObjectSet.Revision == 0 {
			sc.ObjectSet = nil
		}
		if sc.ActionSimulation != nil && strings.TrimSpace(sc.ActionSimulation.ActionID) == "" && strings.TrimSpace(sc.ActionSimulation.TargetID) == "" {
			sc.ActionSimulation = nil
		}
		if sc.DisabledEdgeIDs, err = cleanIDs(sc.DisabledEdgeIDs, 50); err != nil {
			return err
		}
		if sc.ExcludedBackingIDs, err = cleanIDs(sc.ExcludedBackingIDs, 50); err != nil {
			return err
		}
		if sc.Name == "" || utf8.RuneCountInString(sc.Name) > 64 || len(sc.EntityID) > 128 || len(sc.RelationAnchorID) > 128 ||
			(sc.RelationAnchorID != "" && (!sc.hasRelationEdit() || !sc.propertyEdit())) ||
			(sc.OverrideValue != nil && (sc.DeltaPctBps != 0 || *sc.OverrideValue < 0 || *sc.OverrideValue > maxSafe)) ||
			sc.MaxHops < 1 || sc.MaxHops > 6 || sc.DeltaPctBps < -10000 || sc.DeltaPctBps > maxSafe {
			return query.ErrInvalid
		}
		switch sc.ShockKind {
		case "contagion":
			hasEntity := sc.EntityID != ""
			hasSet := sc.ObjectSet != nil
			if hasEntity == hasSet || sc.Property != "" || sc.OverrideValue != nil || sc.DeltaPctBps != 0 || sc.hasRelationEdit() {
				return query.ErrInvalid
			}
			if hasSet {
				sc.ObjectSet.ID = strings.TrimSpace(sc.ObjectSet.ID)
				if sc.ObjectSet.ID == "" || len(sc.ObjectSet.ID) > 128 || sc.ObjectSet.Revision <= 0 {
					return query.ErrInvalid
				}
			}
		case "relation":
			if sc.EntityID == "" || sc.ObjectSet != nil || !sc.hasRelationEdit() || sc.Property != "" || sc.OverrideValue != nil || sc.DeltaPctBps != 0 {
				return query.ErrInvalid
			}
		case "property", "collateral":
			if sc.EntityID == "" || sc.ObjectSet != nil || sc.Property == "" || utf8.RuneCountInString(sc.Property) > 128 {
				return query.ErrInvalid
			}
		default:
			return query.ErrInvalid
		}
		if sc.ActionSimulation != nil {
			_, actionID, targetID, normalizedParams, actErr := normalizeActionSimulation(model, sc.ActionSimulation)
			if actErr != nil {
				return actErr
			}
			var paramsOut map[string]any
			if len(normalizedParams) > 0 {
				paramsOut = normalizedParams
			}
			sc.ActionSimulation = &ActionSimulationSpec{
				ActionID:   actionID,
				TargetID:   targetID,
				Parameters: paramsOut,
			}
		}
		if sc.ID == "" {
			sc.ID = uuid.NewString()
		}
		cleanedScenarios = append(cleanedScenarios, sc)
	}
	g.Scenarios = cleanedScenarios

	if g.Kind == "template" {
		if g.Template == nil {
			return query.ErrInvalid
		}
		g.Template.Direction = cmp.Or(strings.TrimSpace(g.Template.Direction), "both")
		g.Template.MaxHops = cmp.Or(g.Template.MaxHops, 2)
		if g.Template.MaxHops < 1 || g.Template.MaxHops > 4 ||
			(g.Template.Direction != "both" && g.Template.Direction != "outbound" && g.Template.Direction != "inbound") {
			return query.ErrInvalid
		}
		g.Template.RootEntityType = strings.TrimSpace(g.Template.RootEntityType)
		g.Template.RootInterface = strings.TrimSpace(g.Template.RootInterface)
		if g.Template.RootEntityType == "" && g.Template.RootInterface == "" {
			return query.ErrInvalid
		}
		if g.Template.RootEntityType != "" {
			if _, ok := model.EntityTypes[g.Template.RootEntityType]; !ok {
				return query.ErrInvalid
			}
		}
		if g.Template.RootInterface != "" {
			if _, ok := model.InterfaceByName(g.Template.RootInterface); !ok {
				return query.ErrInvalid
			}
		}
		if id := g.Template.AnalysisPreset; id != "" {
			compatible := slices.ContainsFunc(offeredPresets(model), func(p schema.GraphReasoningPreset) bool {
				return p.ID == id && p.Algorithm != "simulate" && HasPlacement(p, "subgraph") && (g.Template.RootEntityType == "" || len(p.TargetTypes) == 0 || slices.Contains(p.TargetTypes, g.Template.RootEntityType))
			})
			if !compatible {
				return query.ErrInvalid
			}
		}
		if g.Template.Relations, err = cleanIDs(g.Template.Relations, 64); err != nil {
			return err
		}
		if g.Template.BoundFunctionIDs, err = cleanIDs(g.Template.BoundFunctionIDs, 64); err != nil {
			return err
		}
		if g.Template.BoundRuleIDs, err = cleanIDs(g.Template.BoundRuleIDs, 64); err != nil {
			return err
		}
		if g.Template.BoundActionIDs, err = cleanIDs(g.Template.BoundActionIDs, 64); err != nil {
			return err
		}
	} else {
		g.Template = nil
	}
	return nil
}

// SaveGraph creates, updates (new immutable revision), or archives a subgraph instance or template.
func (svc *Service) SaveGraph(ctx context.Context, scope Scope, g GraphInstance, archive bool) (GraphInstance, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()
	if svc.db == nil {
		return GraphInstance{}, query.ErrInvalid
	}
	model, err := svc.model(scope)
	if err != nil {
		return GraphInstance{}, err
	}
	if strings.TrimSpace(g.ID) == "" {
		if g.Revision != 0 || archive {
			return GraphInstance{}, query.ErrInvalid
		}
		g.ID = uuid.NewString()
	} else if g.Revision == 0 && !archive {
		g.ID = strings.TrimSpace(g.ID)
		if len(g.ID) > 128 {
			return GraphInstance{}, query.ErrInvalid
		}
		var existingOwner string
		err := svc.db.QueryRowContext(ctx,
			`SELECT owner_id FROM graph_instance_versions WHERE tenant=? AND org=? AND domain=? AND graph_id=? ORDER BY revision DESC LIMIT 1`,
			scope.Tenant, scope.Org, model.Domain, g.ID,
		).Scan(&existingOwner)
		if err == nil {
			if existingOwner != scope.User {
				return GraphInstance{}, sql.ErrNoRows
			}
			return GraphInstance{}, ErrConflict
		} else if !errors.Is(err, sql.ErrNoRows) {
			return GraphInstance{}, err
		}
	} else {
		g.ID = strings.TrimSpace(g.ID)
		versions, err := svc.listTenantGraphs(ctx, scope.Tenant, scope.Org, model.Domain, scope.User, g.ID, false)
		if err != nil {
			return GraphInstance{}, err
		}
		if len(versions) == 0 || !versions[0].Mine {
			return GraphInstance{}, sql.ErrNoRows
		}
		if g.Revision != versions[0].Revision {
			return GraphInstance{}, ErrConflict
		}
		if archive {
			g = versions[0]
		}
	}

	if !archive {
		if err := validateGraphInput(model, &g); err != nil {
			return GraphInstance{}, err
		}
		// Verify all persisted nodeIds, edgeIds, annotations, positions, and scenario targets belong to scope.DataTenant.
		scenNodeCheck := make([]string, 0, len(g.Scenarios)*2)
		for _, sc := range g.Scenarios {
			if sc.EntityID != "" {
				scenNodeCheck = append(scenNodeCheck, sc.EntityID)
			}
			if sc.ActionSimulation != nil && sc.ActionSimulation.TargetID != "" {
				scenNodeCheck = append(scenNodeCheck, sc.ActionSimulation.TargetID)
			}
			if sc.ObjectSet != nil {
				if svc.sets == nil {
					return GraphInstance{}, sql.ErrNoRows
				}
				if _, setErr := svc.sets.Resolve(ctx, scope, sc.ObjectSet.ID, sc.ObjectSet.Revision); setErr != nil {
					return GraphInstance{}, setErr
				}
			}
		}
		scenNodeCheck, _ = cleanIDs(scenNodeCheck, 60)

		nodeSet := map[string]bool{}
		edgeSet := map[string]bool{}
		if len(g.NodeIDs) > 0 || len(g.Scenarios) > 0 {
			tx, err := svc.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
			if err != nil {
				return GraphInstance{}, err
			}
			var found map[string]Node
			var readErr error
			if len(g.NodeIDs) > 0 {
				found, readErr = readNodes(ctx, tx, scope.DataTenant, model, g.NodeIDs, false)
			} else {
				found = map[string]Node{}
			}
			var subEdges []Edge
			var edgeErr error
			at := time.Now().UTC()
			if readErr == nil && len(g.NodeIDs) > 0 {
				subEdges, edgeErr = readEdges(ctx, tx, scope.DataTenant, model, g.NodeIDs, false, at, maxSubgraphEdges)
			}
			scenEntityTypes := map[string]string{}
			var scenErr error
			if readErr == nil && edgeErr == nil && len(scenNodeCheck) > 0 {
				inClause := `?` + strings.Repeat(",?", len(scenNodeCheck)-1)
				args := make([]any, 0, 1+len(scenNodeCheck))
				args = append(args, scope.DataTenant)
				for _, sid := range scenNodeCheck {
					args = append(args, sid)
				}
				rows, qErr := tx.QueryContext(ctx,
					`SELECT id, entity_type FROM entity WHERE tenant_id=? AND id IN (`+inClause+`)`,
					args...,
				)
				if qErr != nil {
					scenErr = qErr
				} else {
					for rows.Next() {
						var eid, etype string
						if scanErr := rows.Scan(&eid, &etype); scanErr != nil {
							scenErr = scanErr
							break
						}
						scenEntityTypes[eid] = etype
					}
					if rowsErr := rows.Err(); scenErr == nil && rowsErr != nil {
						scenErr = rowsErr
					}
					rows.Close()
				}
			}
			var facts scenarioFacts
			if readErr == nil && edgeErr == nil && scenErr == nil {
				facts, scenErr = readScenarioFacts(ctx, tx, scope.DataTenant, model, g.Scenarios, found, at)
			}
			_ = tx.Rollback()
			if readErr != nil {
				return GraphInstance{}, readErr
			}
			if edgeErr != nil {
				return GraphInstance{}, edgeErr
			}
			if scenErr != nil {
				return GraphInstance{}, scenErr
			}
			for _, nid := range g.NodeIDs {
				if _, ok := found[nid]; !ok {
					return GraphInstance{}, sql.ErrNoRows
				}
				nodeSet[nid] = true
			}
			for i, sc := range g.Scenarios {
				if err := facts.check(model, sc); err != nil {
					return GraphInstance{}, err
				}
				// The current value guards this request only. Persist the edit,
				// never the value read by a previous user.
				if sc.RelationShock != nil {
					edit := *sc.RelationShock
					edit.ExpectedValue = nil
					g.Scenarios[i].RelationShock = &edit
				}
				if sc.EntityID != "" {
					if _, ok := scenEntityTypes[sc.EntityID]; !ok {
						return GraphInstance{}, sql.ErrNoRows
					}
				}
				if sc.ActionSimulation != nil {
					etype, ok := scenEntityTypes[sc.ActionSimulation.TargetID]
					if !ok {
						return GraphInstance{}, sql.ErrNoRows
					}
					act, _, _, _, _ := normalizeActionSimulation(model, sc.ActionSimulation)
					if !actionTargetsEntityType(model, act, etype) {
						return GraphInstance{}, query.ErrInvalid
					}
				}
			}
			for _, e := range subEdges {
				edgeSet[e.ID] = true
			}
			if len(g.EdgeIDs) == 0 {
				for _, e := range subEdges {
					g.EdgeIDs = append(g.EdgeIDs, e.ID)
				}
			} else {
				for _, eid := range g.EdgeIDs {
					if !edgeSet[eid] {
						return GraphInstance{}, sql.ErrNoRows
					}
				}
			}
		} else if len(g.EdgeIDs) > 0 {
			return GraphInstance{}, sql.ErrNoRows
		}

		for posID := range g.Positions {
			if !nodeSet[posID] {
				return GraphInstance{}, query.ErrInvalid
			}
		}
		for _, note := range g.Annotations {
			if note.TargetKind == "node" && !nodeSet[note.TargetID] {
				return GraphInstance{}, query.ErrInvalid
			}
			if note.TargetKind == "edge" && !edgeSet[note.TargetID] {
				return GraphInstance{}, query.ErrInvalid
			}
		}
		g.ModelVersion = model.Version
	}

	g.Revision++
	g.Mine = true
	g.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	normalizeInstance(&g)

	body, err := json.Marshal(g)
	if err != nil {
		return GraphInstance{}, err
	}
	res, err := svc.db.ExecContext(ctx,
		`INSERT INTO graph_instance_versions (tenant,org,domain,graph_id,revision,owner_id,kind,shared,archived,body) VALUES (?,?,?,?,?,?,?,?,?,?) ON CONFLICT DO NOTHING`,
		scope.Tenant, scope.Org, model.Domain, g.ID, g.Revision, scope.User, g.Kind, g.Shared, archive, string(body),
	)
	if err != nil {
		return GraphInstance{}, err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return GraphInstance{}, err
	}
	if affected != 1 {
		return GraphInstance{}, ErrConflict
	}
	return g, nil
}
