package graphreasoning

import (
	"cmp"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"dintal.io/ontology/changeset"
	"dintal.io/ontology/operational"
	"dintal.io/ontology/overlay"
	"dintal.io/ontology/query"
	"dintal.io/ontology/schema"
	"dintal.io/ontology/store/sqlutil"
)

// CanvasRef pins an accessible saved canvas. CaseID narrows access further
// when the canvas is used for a particular due diligence case.
type CanvasRef struct {
	GraphID  string
	Revision int
	CaseID   string
}

// GraphBranch is an internal read capability, never decoded from a request.
// Each access rechecks the saved graph, optional case and model dependencies.
type GraphBranch struct {
	ref   CanvasRef
	facts *overlay.Branch
}

type BaselineInfo struct {
	SnapshotID    string    `json:"snapshotId"`
	AsOf          time.Time `json:"asOf"`
	ChangesDigest string    `json:"changesDigest"`
}

type canvasAccess struct {
	binding overlay.Binding
	nodes   []string
	assets  *ontologyAssetBundle
}

func hashJSON(v any) (string, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("sha256:%x", sha256.Sum256(raw)), nil
}

func (svc *Service) canvasAccess(ctx context.Context, scope Scope, model *schema.OntologyModel, ref CanvasRef) (canvasAccess, error) {
	var access canvasAccess
	if svc.db == nil || strings.TrimSpace(ref.GraphID) == "" || ref.Revision < 1 || model.Version == "" {
		return access, query.ErrInvalid
	}
	versions, err := svc.ListGraphs(ctx, scope, ref.GraphID)
	if err != nil {
		return access, err
	}
	index := slices.IndexFunc(versions, func(g GraphInstance) bool {
		return g.ID == ref.GraphID && g.Revision == ref.Revision && g.Kind == "instance"
	})
	if index < 0 {
		return access, sql.ErrNoRows
	}
	g := versions[index]
	ids, err := cleanIDs(g.NodeIDs, maxSeeds)
	if err != nil || len(ids) == 0 || len(ids) != len(g.NodeIDs) || g.ModelVersion != model.Version {
		return access, overlay.ErrScope
	}
	// A historical payload never grants access to a removed or transferred
	// object. Only verify current membership here, never fetch its live values.
	args := []any{scope.DataTenant}
	for _, id := range ids {
		args = append(args, id)
	}
	var visible int
	sqlText := "SELECT count(*) FROM entity WHERE tenant_id=? AND lifecycle_state='active' AND id IN (?" + strings.Repeat(",?", len(ids)-1) + ")"
	if err := svc.db.QueryRowContext(ctx, sqlText, args...).Scan(&visible); err != nil {
		return access, err
	}
	if visible != len(ids) {
		return access, overlay.ErrScope
	}
	var subject string
	if ref.CaseID != "" {
		if org, present := operational.CallerBranchFromContext(ctx); present && org != scope.Org {
			return access, overlay.ErrScope
		}
		ops := operational.NewCoordinator(svc.snap, operational.NewSQLStore(svc.db.Raw()), nil)
		dd, err := ops.GetCaseForBranch(ctx, scope.Tenant, scope.Org, ref.CaseID)
		if err != nil {
			return access, err
		}
		if dd == nil || dd.BranchOrgID != scope.Org || dd.OwnerActorID != scope.User || dd.Status == schema.CaseStatusSealed || !slices.Contains(ids, dd.SubjectEntityID) {
			return access, overlay.ErrScope
		}
		subject = dd.SubjectEntityID
	}
	bundle, err := svc.loadOntologyAssets(ctx, scope, model, nil, nil)
	if err != nil {
		return access, err
	}
	modelDigest, err := hashJSON([]any{model, bundle.CalcFunctions, bundle.Rules, bundle.SceneByEntity, svc.eval != nil})
	if err != nil {
		return access, err
	}
	scopeDigest, err := hashJSON([]any{ref, ids, subject})
	if err != nil {
		return access, err
	}
	access.binding = overlay.Binding{Tenant: scope.Tenant, DataTenant: scope.DataTenant, Org: scope.Org, User: scope.User, CaseID: ref.CaseID, ScopeDigest: scopeDigest, ModelDigest: modelDigest}
	access.nodes, access.assets = ids, bundle
	return access, nil
}

func (svc *Service) access(ctx context.Context, scope Scope, ref CanvasRef) (canvasAccess, error) {
	m, err := svc.model(scope)
	if err != nil {
		return canvasAccess{}, err
	}
	return svc.canvasAccess(ctx, scope, m, ref)
}

// FreezeGraph captures the same induced subgraph as scopeNodeIds. Saved
// edge highlights are presentation state, not additional read authority.
func (svc *Service) FreezeGraph(ctx context.Context, scope Scope, ref CanvasRef) (*GraphBranch, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()
	m, err := svc.model(scope)
	if err != nil {
		return nil, err
	}
	a, err := svc.canvasAccess(ctx, scope, m, ref)
	if err != nil {
		return nil, err
	}
	tx, err := svc.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	at := time.Now().UTC().Truncate(time.Microsecond)
	data, _, _, err := readGraph(ctx, tx, scope.DataTenant, m, graphRead{required: a.nodes, canvas: a.nodes, at: at})
	if err != nil {
		return nil, err
	}
	if data.truncated {
		return nil, overlay.ErrSnapshot
	}
	state := overlay.State{Entities: map[string]overlay.Record{}, Relations: map[string]overlay.Record{}}
	for id, n := range data.nodes {
		state.Entities[id] = overlay.Record{Type: n.EntityType, Properties: n.Properties}
	}
	for _, e := range data.edges {
		state.Relations[e.ID] = overlay.Record{Type: e.RelationType, From: e.From, To: e.To, Confidence: e.Confidence, Properties: e.Properties}
	}
	if err := captureSources(ctx, tx, scope.DataTenant, state); err != nil {
		return nil, err
	}
	facts, err := overlay.Freeze(a.binding, at, state)
	if err != nil {
		return nil, err
	}
	return &GraphBranch{ref: ref, facts: facts}, nil
}

// Fetch reference metadata only for the authorized rows in this exact
// read transaction. No live page or replay needs to read these columns.
func captureSources(ctx context.Context, tx *sqlutil.Tx, tenant string, state overlay.State) error {
	for _, group := range []struct {
		records   map[string]overlay.Record
		statement string
		relation  bool
	}{
		{state.Entities, "SELECT id,schema_version,seq,content_hash FROM entity WHERE tenant_id=? AND id IN ", false},
		{state.Relations, "SELECT relation_id,schema_version,COALESCE(run_id,''),provenance_refs,effective_from,effective_to FROM entity_relation WHERE tenant_id=? AND relation_id IN ", true},
	} {
		if len(group.records) == 0 {
			continue
		}
		args := []any{tenant}
		for id := range group.records {
			args = append(args, id)
		}
		in := "(?" + strings.Repeat(",?", len(group.records)-1) + ")"
		rows, err := tx.QueryContext(ctx, group.statement+in, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		count := 0
		for rows.Next() {
			var id string
			var source overlay.Source
			if group.relation {
				var refs []byte
				var until sql.NullString
				if err := rows.Scan(&id, &source.SchemaVersion, &source.RunID, &refs, &source.EffectiveFrom, &until); err != nil {
					return err
				}
				source.EffectiveTo = until.String
				if len(refs) > 0 && json.Unmarshal(refs, &source.ProvenanceRefs) != nil {
					return overlay.ErrSnapshot
				}
			} else if err := rows.Scan(&id, &source.SchemaVersion, &source.Sequence, &source.ContentHash); err != nil {
				return err
			}
			rec := group.records[id]
			rec.Source = source
			group.records[id] = rec
			count++
		}
		if err := rows.Err(); err != nil {
			return err
		}
		if count != len(group.records) {
			return overlay.ErrSnapshot
		}
	}
	return nil
}

func (svc *Service) RestoreGraph(ctx context.Context, scope Scope, ref CanvasRef, trustedID string, content []byte) (*GraphBranch, error) {
	a, err := svc.access(ctx, scope, ref)
	if err != nil {
		return nil, err
	}
	facts, err := overlay.Restore(a.binding, trustedID, content)
	if err != nil {
		return nil, err
	}
	return &GraphBranch{ref: ref, facts: facts}, nil
}

// ExportGraphBase returns only the original data. Keep its ID separately.
func (svc *Service) ExportGraphBase(ctx context.Context, scope Scope, b *GraphBranch) (string, []byte, error) {
	if b == nil || b.facts == nil {
		return "", nil, query.ErrInvalid
	}
	a, err := svc.access(ctx, scope, b.ref)
	if err != nil {
		return "", nil, err
	}
	raw, err := b.facts.ExportBase(a.binding)
	if err != nil {
		return "", nil, err
	}
	return b.facts.ID(), raw, nil
}

func (svc *Service) ForkGraph(ctx context.Context, scope Scope, b *GraphBranch, edits ...changeset.Edit) (*GraphBranch, error) {
	if b == nil || b.facts == nil {
		return nil, query.ErrInvalid
	}
	a, err := svc.access(ctx, scope, b.ref)
	if err != nil {
		return nil, err
	}
	for _, e := range edits {
		if v, ok := e.Value.(int64); ok && (v > maxSafe || v < -maxSafe) {
			return nil, overlay.ErrEdit
		}
	}
	child, err := b.facts.Fork(a.binding, edits...)
	if err != nil {
		return nil, err
	}
	return &GraphBranch{ref: b.ref, facts: child}, nil
}

func (svc *Service) GraphDiff(ctx context.Context, scope Scope, b *GraphBranch) ([]changeset.Delta, error) {
	if b == nil || b.facts == nil {
		return nil, query.ErrInvalid
	}
	a, err := svc.access(ctx, scope, b.ref)
	if err != nil {
		return nil, err
	}
	return b.facts.Diff(a.binding)
}

func (svc *Service) QueryBranch(ctx context.Context, scope Scope, b *GraphBranch, req QueryRequest) (*QueryResponse, error) {
	if b == nil || b.facts == nil || req.ObjectSet != nil || req.Spec != nil {
		return nil, query.ErrInvalid
	}
	m, err := svc.model(scope)
	if err != nil {
		return nil, err
	}
	return svc.queryGraph(ctx, scope, m, req, b)
}

// Both readers feed the same path, expansion, ownership, cycle and
// simulation algorithms. Replay never fills missing facts from the live DB.
func (svc *Service) readQueryGraph(ctx context.Context, scope Scope, model *schema.OntologyModel, required, canvas []string, b *GraphBranch) (*graph, *ontologyAssetBundle, *BaselineInfo, error) {
	if b == nil {
		data, _, _, err := svc.load(ctx, scope.DataTenant, model, graphRead{required: required, canvas: canvas})
		if err != nil {
			return nil, nil, nil, err
		}
		bundle, err := svc.loadOntologyAssets(ctx, scope, model, nil, nil)
		return data, bundle, nil, err
	}
	a, err := svc.canvasAccess(ctx, scope, model, b.ref)
	if err != nil {
		return nil, nil, nil, err
	}
	state, err := b.facts.Read(a.binding)
	if err != nil {
		return nil, nil, nil, err
	}
	if !slices.Equal(a.nodes, slices.Sorted(maps.Keys(state.Entities))) {
		return nil, nil, nil, overlay.ErrScope
	}
	for _, id := range required {
		if _, ok := state.Entities[id]; !ok {
			return nil, nil, nil, sql.ErrNoRows
		}
	}
	data := &graph{nodes: map[string]Node{}, edges: []Edge{}}
	for id, n := range state.Entities {
		data.nodes[id] = describeNode(Node{ID: id, EntityType: n.Type, Properties: n.Properties}, model)
	}
	labels := relationLabels(model)
	for _, id := range slices.Sorted(maps.Keys(state.Relations)) {
		r := state.Relations[id]
		data.edges = append(data.edges, Edge{ID: id, From: r.From, To: r.To, RelationType: r.Type, Confidence: r.Confidence, Properties: r.Properties, Label: cmp.Or(labels[r.Type], r.Type), HumanOnly: model.IsHumanOnlyRelation(r.Type)})
	}
	if err := data.restrictToNodes(canvas); err != nil {
		return nil, nil, nil, err
	}
	diff, err := b.facts.Diff(a.binding)
	if err != nil {
		return nil, nil, nil, err
	}
	digest, err := hashJSON(diff)
	if err != nil {
		return nil, nil, nil, err
	}
	return data, a.assets, &BaselineInfo{SnapshotID: b.facts.ID(), AsOf: b.facts.AsOf(), ChangesDigest: digest}, nil
}
