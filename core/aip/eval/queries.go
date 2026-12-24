package eval

import (
	"encoding/json"
	"fmt"
	"slices"

	aipgraph "dintal.io/harvest/aip/graph"
	"dintal.io/harvest/aip/logicruntime"
	graph "dintal.io/harvest/foundry/graphreasoning"
	"dintal.io/harvest/foundry/logicassets"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// Install only declarative rules. No executable code, container or outbound
// connector is available to a suite. The fixture is covered by suite_digest.
func (r *run) installRules() error {
	if len(r.Fixture.Rules) == 0 {
		return nil
	}
	store, err := logicassets.NewStore(r.ctx, r.db)
	if err != nil {
		return err
	}
	runtime := &logicruntime.Runtime{Store: store}
	ns := graph.ScopeNamespace(r.scope)
	for _, rule := range r.Fixture.Rules {
		if r.model.EntityTypes[rule.Host].Properties[rule.Field].Type != "string" || rule.Version == "" || rule.Expression == "" {
			return ErrInvalid
		}
		contract, err := json.Marshal(map[string]any{"inputs": []schema.LogicPortDef{{Name: rule.Field, Type: "String", Required: true}}, "output": schema.LogicPortDef{Name: "matched", Type: "Boolean"}})
		if err != nil {
			return err
		}
		config, err := json.Marshal(map[string]any{"editor": map[string]string{"ruleMode": "expression", "expression": rule.Expression}, "ruleLogic": map[string]string{"hostObject": rule.Host, "severity": "HIGH_REDLINE"}})
		if err != nil {
			return err
		}
		def := logicassets.Definition{ID: rule.ID, Name: rule.ID, Contract: contract, Implementation: logicassets.Implementation{Kind: "rule", Config: config}}
		draft, err := store.SaveDraft(r.ctx, ns, r.Actor.User, logicassets.Draft{Definition: def})
		if err != nil {
			return err
		}
		if _, err = store.SaveVersion(r.ctx, ns, rule.ID, r.Actor.User, rule.Version, draft.Revision); err != nil {
			return err
		}
		if _, err = runtime.Activate(r.ctx, ns, rule.ID, rule.Version, 0); err != nil {
			return err
		}
	}
	r.service = r.service.WithAssets(nil, store).WithEvaluator(aipgraph.Evaluator{Runtime: runtime})
	return nil
}

func (r *run) inspect(st Step, base *graph.GraphBranch) error {
	q := graph.QueryRequest{Mode: st.Op, AsOf: st.AsOf, MaxHops: 4}
	switch st.Op {
	case "paths":
		if st.Paths == nil || st.From == "" || st.To == "" || len(st.Members) == 0 && *st.Paths != 0 {
			return ErrInvalid
		}
		q.SourceID, q.TargetID, q.Direction = st.From, st.To, "outbound"
		q.Relations = []string{"external_guarantee"}
	case "penetrate":
		if st.Target == "" || st.Holder == "" || st.BPS == nil {
			return ErrInvalid
		}
		q.TargetID, q.Preset = st.Target, "equity_penetration"
	case "rule":
		if st.Target == "" || st.Rule == "" || st.Version == "" || st.Verdict != "pass" && st.Verdict != "violation" {
			return ErrInvalid
		}
		q.Mode, q.SeedIDs, q.MaxHops = "expand", []string{st.Target}, 1
	default:
		return ErrInvalid
	}
	out, err := r.query(q, base)
	if err != nil {
		return err
	}
	switch st.Op {
	case "paths":
		var ids []string
		for _, path := range out.Paths {
			ids = append(ids, path.EdgeIDs...)
		}
		if len(out.Paths) != *st.Paths || !slices.Equal(st.Members, ids) {
			return fmt.Errorf("expected %d paths %v, got %d %v", *st.Paths, st.Members, len(out.Paths), ids)
		}
		r.Trace = append(r.Trace, out.Paths)
		return nil
	case "penetrate":
		if out.Penetration == nil || out.Penetration.TargetID != st.Target {
			return ErrMissing
		}
		for _, h := range out.Penetration.Holders {
			if h.HolderID != st.Holder {
				continue
			}
			if h.TotalBps != *st.BPS {
				return fmt.Errorf("expected %d bps, got %d", *st.BPS, h.TotalBps)
			}
			r.Trace = append(r.Trace, h)
			return nil
		}
	case "rule":
		for _, n := range out.Graph.Nodes {
			if n.ID != st.Target {
				continue
			}
			for _, v := range n.RuleVerdicts {
				if v.RuleID != st.Rule || v.Version != st.Version {
					continue
				}
				if v.State != st.Verdict {
					return fmt.Errorf("rule %s expected %s, got %s", v.RuleID, st.Verdict, v.State)
				}
				r.Trace = append(r.Trace, v)
				return nil
			}
		}
	}
	return ErrMissing
}
