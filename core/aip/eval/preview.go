package eval

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	graph "dintal.io/harvest/foundry/graphreasoning"
	"github.com/andrew-sillycat/cognitive/core/ontology/changeset"
	"github.com/andrew-sillycat/cognitive/core/ontology/operational"
	"github.com/andrew-sillycat/cognitive/core/ontology/overlay"
)

func (r *run) execute(st Step) error {
	switch st.Op {
	case "terminate", "pending", "reject":
		return r.commit(st)
	case "cycles":
		var branch *graph.GraphBranch
		if r.Group == "preview" && st.Scope != "tenant" {
			var err error
			branch, err = r.freeze(st)
			if err != nil {
				return err
			}
		}
		_, err := r.cycles(st, branch)
		return err
	case "paths", "penetrate", "rule":
		base, err := r.freeze(st)
		if err != nil {
			return err
		}
		return r.inspect(st, base)
	case "fold", "restore", "fork":
		if r.Group == "commit" {
			return r.fold(st, nil)
		}
		base, err := r.freeze(st)
		if err != nil || st.Op == "restore" {
			return err
		}
		if st.Op == "fork" {
			return r.fork(st, base)
		}
		return r.fold(st, base)
	case "self_check":
		return r.selfCheck(st)
	case "model_cycles":
		return r.modelCycles(st)
	}
	return ErrInvalid
}

func (r *run) cycles(st Step, branch *graph.GraphBranch) (*graph.QueryResponse, error) {
	if st.Cycles == nil || *st.Cycles < 0 {
		return nil, ErrInvalid
	}
	q := graph.QueryRequest{Mode: "cycles", AsOf: st.AsOf, AnchorID: st.Target, Preset: "guarantee_cycles", MaxHops: 4}
	out, err := r.query(q, branch)
	if err != nil {
		return out, err
	}
	var ids []string
	for _, c := range out.Cycles {
		ids = append(ids, c.EdgeIDs...)
	}
	slices.Sort(ids)
	if len(out.Cycles) != *st.Cycles || !slices.Equal(ids, slices.Sorted(slices.Values(st.Members))) {
		return out, fmt.Errorf("expected %d cycles %v, got %d %v", *st.Cycles, st.Members, len(out.Cycles), ids)
	}
	r.Trace = append(r.Trace, map[string]any{"as_of": st.AsOf, "cycles": len(out.Cycles), "edges": ids, "truncated": false})
	return out, nil
}

// Keep the trusted digest outside the serialized baseline. The directory
// belongs to a single case and is removed with its database after execution.
type baselineRef struct{ path, id string }
type baselineFile struct {
	SnapshotID string          `json:"snapshot_id"`
	Content    json.RawMessage `json:"content"`
}

func (r *run) freeze(st Step) (*graph.GraphBranch, error) {
	at, err := operational.ParseEnd(st.AsOf)
	if err != nil {
		return nil, err
	}
	key := at.Format(time.RFC3339Nano)
	ref, exists := r.baselines[key]
	if !exists {
		base, err := r.service.FreezeGraphAt(r.ctx, r.scope, r.canvas, at)
		if err != nil {
			return nil, err
		}
		id, raw, err := r.service.ExportGraphBase(r.ctx, r.scope, base)
		if err != nil {
			return nil, err
		}
		ref = baselineRef{filepath.Join(r.dir, fmt.Sprintf("baseline-%d.json", len(r.baselines))), id}
		data, err := json.Marshal(baselineFile{id, raw})
		if err != nil {
			return nil, err
		}
		if err = os.WriteFile(ref.path, data, 0600); err != nil {
			return nil, err
		}
		r.baselines[key] = ref
	}
	if st.SnapshotID != "" && ref.id != st.SnapshotID {
		return nil, ErrSnapshot
	}
	return r.restore(ref, key)
}

func (r *run) restore(ref baselineRef, at string) (*graph.GraphBranch, error) {
	raw, err := os.ReadFile(ref.path)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSnapshot, err)
	}
	var file baselineFile
	if json.Unmarshal(raw, &file) != nil || file.SnapshotID != ref.id {
		return nil, ErrSnapshot
	}
	restored, err := r.service.RestoreGraph(r.ctx, r.scope, r.canvas, ref.id, file.Content)
	if errors.Is(err, overlay.ErrSnapshot) {
		return nil, ErrSnapshot
	}
	if err != nil {
		return nil, err
	}
	r.Trace = append(r.Trace, map[string]any{"snapshot_id": ref.id, "as_of": at})
	return restored, nil
}

func (r *run) expand(st Step, b *graph.GraphBranch) (graph.Subgraph, error) {
	out, err := r.query(graph.QueryRequest{Mode: "expand", AsOf: st.AsOf, SeedIDs: []string{st.From}, Relations: []string{"external_guarantee"}, Direction: "outbound", MaxHops: 1}, b)
	if err != nil {
		return graph.Subgraph{}, err
	}
	return out.Graph, nil
}
func checkFold(st Step, g graph.Subgraph) error {
	if g.Truncated {
		return ErrIncomplete
	}
	var edges []graph.Edge
	for _, e := range g.Edges {
		if e.From == st.From && e.To == st.To && e.RelationType == "external_guarantee" {
			edges = append(edges, e)
		}
	}
	if len(st.Contributors) == 0 && len(edges) == 0 && *st.Amount == 0 {
		return nil
	}
	if len(edges) != 1 {
		return fmt.Errorf("expected contributors %v, got %d edges", st.Contributors, len(edges))
	}
	e := edges[0]
	amount, ok := e.Properties["amount_fen"].(int64)
	ids, typed := e.Properties["backing_entity_ids"].([]string)
	if !typed || !ok || e.ID != "rel_backed:external_guarantee:"+st.From+":"+st.To || e.Properties["backing_count"] != int64(len(st.Contributors)) || !slices.Equal(ids, st.Contributors) || len(ids) == 0 || amount != *st.Amount {
		return fmt.Errorf("expected %v amount_fen=%d, got %s %v", st.Contributors, *st.Amount, e.ID, e.Properties)
	}
	return nil
}

func (r *run) fold(st Step, b *graph.GraphBranch) error {
	if st.From == "" || st.To == "" || st.Amount == nil || !slices.Contains(r.Fixture.Canvas, st.From) || !slices.Contains(r.Fixture.Canvas, st.To) {
		return ErrInvalid
	}
	g, err := r.expand(st, b)
	if err != nil {
		return err
	}
	if err = checkFold(st, g); err != nil {
		return err
	}
	if b == nil {
		at, err := operational.ParseEnd(st.AsOf)
		if err != nil {
			return err
		}
		saved, err := r.service.HydrateGraphAt(r.ctx, r.scope, r.canvas.GraphID, r.canvas.Revision, "", at)
		if err != nil {
			return err
		}
		if err = checkFold(st, saved.Hydrated); err != nil {
			return fmt.Errorf("saved graph: %w", err)
		}
	}
	r.Trace = append(r.Trace, map[string]any{"as_of": st.AsOf, "from": st.From, "to": st.To, "amount_fen": *st.Amount, "backing_entity_ids": st.Contributors})
	return nil
}

func (r *run) fork(st Step, base *graph.GraphBranch) error {
	original, err := r.expand(st, base)
	if err != nil {
		return err
	}
	key := changeset.Target{Kind: changeset.Entity, ID: st.Target, Property: st.Field}
	value := st.After
	if n, ok := value.(int); ok {
		value = int64(n)
	}
	if st.Field == "" {
		value = nil
	}
	child, err := r.service.ForkGraph(r.ctx, r.scope, base, changeset.Edit{Target: key, Value: value})
	if err != nil {
		return err
	}
	sibling, err := r.service.ForkGraph(r.ctx, r.scope, base)
	if err != nil {
		return err
	}
	d, err := r.service.GraphDiff(r.ctx, r.scope, child)
	if err != nil {
		return err
	}
	if len(d) != 1 || d[0].Target != key {
		return fmt.Errorf("wrong delta %v", d)
	}
	if err = MustChange(Target{"entity", st.Target, "projection/" + st.Field}, d[0].Before, d[0].After, st.Before, st.After); err != nil {
		return err
	}
	r.Trace = append(r.Trace, d)
	if err = r.fold(st, child); err != nil {
		return err
	}
	if st.Cycles != nil {
		if _, err = r.cycles(Step{AsOf: st.AsOf, Cycles: st.Cycles, Members: st.Members}, child); err != nil {
			return err
		}
	}
	for _, b := range []*graph.GraphBranch{base, sibling} {
		delta, e := r.service.GraphDiff(r.ctx, r.scope, b)
		if e != nil || len(delta) != 0 {
			return fmt.Errorf("unexpected branch delta %v: %v", delta, e)
		}
		g, e := r.expand(st, b)
		if e != nil || !equal(g.Edges, original.Edges) {
			return fmt.Errorf("sibling or parent changed: %v", e)
		}
	}
	return nil
}

// Keep the same read-only session and verify the setting again at the end.
func (r *run) readOnly() (func() error, error) {
	r.db.SetMaxOpenConns(1)
	set, check := "SET default_transaction_read_only=on", "SELECT CASE WHEN current_setting('transaction_read_only')='on' THEN 1 ELSE 0 END"
	if _, err := r.db.ExecContext(r.ctx, set); err != nil {
		return nil, err
	}
	var count int64
	if err := r.db.QueryRowContext(r.ctx, check).Scan(&count); err != nil {
		return nil, err
	}
	before, err := r.image()
	if err != nil {
		return nil, err
	}
	return func() error {
		var end int64
		if err := r.db.QueryRowContext(r.ctx, check).Scan(&end); err != nil {
			return err
		}
		if end != count || end != 1 {
			return fmt.Errorf("write guard changed %d -> %d", count, end)
		}
		after, err := r.image()
		if err != nil {
			return err
		}
		for k := range after {
			if strings.HasPrefix(k, "outbox:") {
				return fmt.Errorf("unexpected delivery %s", k)
			}
		}
		if err = identical(before, after); err != nil {
			return err
		}
		r.Trace = append(r.Trace, map[string]any{"writes": 0, "deliveries": 0})
		return nil
	}, nil
}

// A separate high-degree node cannot participate in the canvas cycles.
// Generate the rows before the read-only guard so the scan cap is real.
func (r *run) seedFanout() error {
	if _, err := r.sql.ExecContext(r.ctx, "INSERT INTO entity(id,tenant_id,entity_type,identity_fields,props,lifecycle_state) VALUES('fan-10002',?,'Organization','{}','{}','active')", r.Actor.Tenant); err != nil {
		return err
	}
	const series = `WITH RECURSIVE series(i) AS (SELECT 1 UNION ALL SELECT i+1 FROM series WHERE i<10001) `
	for _, q := range []string{
		series + `INSERT INTO entity(id,tenant_id,entity_type,identity_fields,props,lifecycle_state)
 SELECT 'fan-'||i,?,'Organization','{}','{}','active' FROM series`,
		series + `INSERT INTO entity_relation(relation_id,tenant_id,from_entity_id,to_entity_id,relation_type,properties,confidence,review_state,lifecycle_state,effective_from)
 SELECT 'bulk-'||i,?,'fan-1','fan-'||(i+1),'counterparty','{}',1,'approved','active','2024-01-01T00:00:00Z' FROM series`,
	} {
		res, err := r.sql.ExecContext(r.ctx, q, r.Actor.Tenant)
		if err != nil {
			return err
		}
		if count, err := res.RowsAffected(); err != nil || count != 10001 {
			return ErrMissing
		}
	}
	return nil
}

func (r *run) selfCheck(st Step) error {
	f, err := os.CreateTemp("", "cog-empty-*.yaml")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if err = f.Close(); err != nil {
		return err
	}
	report := Run(r.ctx, f.Name(), "preview")
	if report.OK() || len(report.Results) != 1 || report.Results[0].Code != ErrEmpty.Error() {
		return fmt.Errorf("empty suite accepted")
	}
	count := 0
	out, err := r.cycles(Step{AsOf: st.AsOf, Cycles: &count, Target: "fan-1"}, nil)
	if !errors.Is(err, ErrIncomplete) || out == nil || !out.Truncated || len(out.Cycles) != 0 {
		return fmt.Errorf("expected truncated zero cycle result: %v", err)
	}
	base, err := r.freeze(st)
	if err != nil {
		return err
	}
	id, content, err := r.service.ExportGraphBase(r.ctx, r.scope, base)
	if err != nil {
		return err
	}
	// Change only the ID of a real exported snapshot. Do not disturb the
	// pinned original or let the file supply its own trusted reference.
	bad, err := json.Marshal(baselineFile{digest([]byte("altered")), content})
	if err != nil {
		return err
	}
	ref := baselineRef{filepath.Join(r.dir, "altered.json"), id}
	if err := os.WriteFile(ref.path, bad, 0600); err != nil {
		return err
	}
	if _, err = r.restore(ref, st.AsOf); !errors.Is(err, ErrSnapshot) {
		return fmt.Errorf("expected invalid snapshot: %v", err)
	}
	r.Trace = append(r.Trace, map[string]any{"rejected": []string{ErrEmpty.Error(), ErrIncomplete.Error(), ErrSnapshot.Error()}})
	return nil
}
