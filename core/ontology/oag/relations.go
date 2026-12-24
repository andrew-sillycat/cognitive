package oag

import (
	"context"
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/query"
)

// GraphSource is bound by the server for a single authorized read. Selection
// and ordering are pushed down before limit. Only accessible endpoints and
// source references may cross this boundary.
type GraphSource interface {
	Links(context.Context, query.RelationSelection, int, bool) ([]GraphLink, error)
	Seeds(context.Context, TraversalSeed, query.RelationSelection) ([]BusinessObjectView, bool, error)
	Match(BusinessObjectView, map[string]any) bool
}

// A document belongs to one edge. Expected counts independent source pointers
// so a missing document cannot silently turn into a complete result.
type GraphLink struct {
	Relation BusinessRelationView
	From, To BusinessObjectView
	Evidence []EvidenceSummary
	Expected int
}

// ReadCompleteLinks checks an internal export against the independent IDs
// expected before projection. The caller owns the fixed, authorized source.
// Read one extra row to detect unexpected members; never accept a partial page.
func ReadCompleteLinks(ctx context.Context, source GraphSource, f query.RelationSelection, expected map[string]bool) ([]GraphLink, error) {
	if source == nil || expected == nil || f.At.IsZero() || (f.Direction != "both" && f.Direction != "in" && f.Direction != "out") {
		return nil, &QueryError{Code: ErrInvalidConstraint, Message: "a scoped relation snapshot and manifest are required"}
	}
	links, err := source.Links(ctx, f, len(expected)+1, true)
	if err != nil {
		return nil, err
	}
	incomplete := &QueryError{Code: ErrIncompleteSnapshot, Message: "relation snapshot or evidence incomplete"}
	if len(links) != len(expected) {
		return nil, incomplete
	}
	seen := make(map[string]bool, len(expected))
	for _, l := range links {
		r := l.Relation
		if r.RelationID == "" || !expected[r.RelationID] || seen[r.RelationID] || l.Expected < 1 || len(l.Evidence) != l.Expected || r.EvidenceMissing ||
			r.FromObjectID != l.From.ObjectID || r.ToObjectID != l.To.ObjectID ||
			!f.Matches(r.RelationID, r.RelationType, r.FromObjectID, r.ToObjectID, l.From.ObjectType, l.To.ObjectType, r.EffectiveFrom, r.EffectiveTo) {
			return nil, incomplete
		}
		seen[r.RelationID] = true
		docs := map[string]bool{}
		for _, ev := range l.Evidence {
			if ev.RelationID != r.RelationID || ev.EvidenceID == "" || docs[ev.EvidenceID] {
				return nil, incomplete
			}
			docs[ev.EvidenceID] = true
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	slices.SortFunc(links, func(a, b GraphLink) int { return strings.Compare(a.Relation.RelationID, b.Relation.RelationID) })
	return links, nil
}

type GraphScope struct {
	Tenant      string
	DefaultTime time.Time
}

// ReadGraph is the common relation, neighborhood, path, explanation and
// evidence executor. Domain adapters perform authorization before entry.
func ReadGraph(ctx context.Context, scope GraphScope, source GraphSource, req QueryRequest) (*OAGQueryResult, error) {
	req = normalizeRequest(req)
	return readGraph(ctx, scope, source, req, nil)
}

func selection(req QueryRequest, scope GraphScope) (query.RelationSelection, error) {
	c, t := req.Constraints, req.Target
	var f query.RelationSelection
	if strings.TrimSpace(scope.Tenant) == "" || c.TenantID != "" && c.TenantID != scope.Tenant {
		return f, &QueryError{Code: ErrPermissionDenied, Message: "authorized tenant required"}
	}
	if err := validateQueryConstraints(c); err != nil {
		return f, err
	}
	if c.AsOf == nil && c.ValidAt == nil && !scope.DefaultTime.IsZero() {
		c.AsOf = &scope.DefaultTime
	}
	at, err := query.ResolveTime(c.AsOf, c.ValidAt)
	if err != nil {
		return f, &QueryError{Code: ErrInvalidConstraint, Message: err.Error()}
	}
	dir, err := query.Direction(t.Direction, req.QueryType == QueryNeighborhood)
	if err != nil {
		return f, &QueryError{Code: ErrInvalidConstraint, Message: err.Error()}
	}
	return query.RelationSelection{At: at, Direction: dir, ObjectIDs: t.ObjectIDs, EntityTypes: t.EntityTypes, TargetType: c.RelationFilter, RelationIDs: t.RelationIDs, RelationTypes: t.RelationTypes}, nil
}

// WantsEvidence is also used by application credentials before database access.
func (req QueryRequest) WantsEvidence() bool {
	return req.QueryType == QueryExplain || req.Output.IncludeExplanation || req.QueryType == QueryEvidenceLookup || req.Output.IncludeEvidence || req.Output.IncludeSourceSummary || req.Output.Evidence != "" && req.Output.Evidence != "none"
}

func readGraph(ctx context.Context, scope GraphScope, source GraphSource, req QueryRequest, within []string) (*OAGQueryResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if source == nil {
		return nil, &QueryError{Code: ErrRegistryUnavailable, Message: "authorized graph source required"}
	}
	if req.Query.Cypher != "" || len(req.Query.CypherParams) > 0 {
		return nil, &QueryError{Code: ErrUnsupportedQuery, Message: "this query expects structured graph selectors"}
	}
	f, err := selection(req, scope)
	if err != nil {
		return nil, err
	}
	f.Within = within
	explain := req.QueryType == QueryExplain || req.Output.IncludeExplanation
	want := req.WantsEvidence()
	out := &OAGQueryResult{}
	var links []GraphLink
	switch req.QueryType {
	case QueryGraphTraverse:
		if req.Traversal == nil {
			return nil, &QueryError{Code: ErrInvalidConstraint, Message: "missing traversal"}
		}
		links, err = out.walk(ctx, source, *req.Traversal, req.Constraints, f, want)
		if err != nil {
			return nil, err
		}
		if out.Traversal.Truncated {
			out.incomplete("traversal_truncated", "seed, fan-out or path limit exceeded")
		}
	case QueryRelationLookup, QueryNeighborhood, QueryEvidenceLookup, QueryExplain:
		if (req.QueryType == QueryEvidenceLookup || req.QueryType == QueryExplain) && len(f.RelationIDs) == 0 {
			return nil, &QueryError{Code: ErrInvalidConstraint, Message: "relation_ids required"}
		}
		limit := req.Constraints.Limit
		links, err = source.Links(ctx, f, limit+1, want)
		if err != nil {
			return nil, err
		}
		out.CandidateCount = len(links)
		if len(links) > limit {
			links = links[:limit]
			out.incomplete("relations_truncated", "relation limit exceeded")
		}
	default:
		return nil, &QueryError{Code: ErrInvalidQueryType, Message: string(req.QueryType)}
	}
	seen := map[string]bool{}
	add := func(o BusinessObjectView) {
		if !seen[o.ObjectID] {
			seen[o.ObjectID] = true
			out.Objects = append(out.Objects, o)
		}
	}
	if out.Traversal != nil {
		for _, o := range out.Objects {
			seen[o.ObjectID] = true
		}
	}
	for _, link := range links {
		add(link.From)
		add(link.To)
		r := link.Relation
		r.ExactProperties = exactMeasures(r.Properties)
		r.EvidenceIDs, r.ProvenanceRefs, r.EvidenceMissing = nil, nil, false
		if want {
			if link.Expected > 0 {
				for _, ev := range link.Evidence {
					if ev.RelationID != r.RelationID || ev.EvidenceID == "" || ev.DocumentID == "" || ev.Locator == "" || slices.Contains(r.EvidenceIDs, ev.EvidenceID) {
						continue
					}
					ev.BoundTargets = []string{r.RelationID}
					r.EvidenceIDs = append(r.EvidenceIDs, ev.EvidenceID)
					r.ProvenanceRefs = append(r.ProvenanceRefs, ev.ProvenanceRefs...)
					out.Evidence = append(out.Evidence, ev)
				}
				if len(r.EvidenceIDs) != link.Expected {
					r.EvidenceMissing = true
					out.incomplete("relation_evidence_missing", "one or more relations lack a complete document reference")
				}
			}
			if explain {
				out.Explanations = append(out.Explanations, Explanation{RelationID: r.RelationID, MatchType: "approved_relation", EvidenceIDs: r.EvidenceIDs})
			}
		}
		out.Relations = append(out.Relations, r)
	}
	if out.Partial && req.Constraints.PartialResultPolicy == PartialRequireComplete {
		return nil, &QueryError{Code: ErrLimitExceeded, Message: out.Warnings[0].Message}
	}
	return out, nil
}

// Preserve integer measures for JavaScript clients without changing the
// numeric properties consumed by Go. Never reconstruct integers from floats.
func exactMeasures(props map[string]any) map[string]string {
	var exact map[string]string
	for k, v := range props {
		if !strings.HasSuffix(k, "_fen") && !strings.HasSuffix(k, "_bps") {
			continue
		}
		var i int64
		switch n := v.(type) {
		case json.Number:
			v, err := n.Int64()
			if err != nil {
				continue
			}
			i = v
		case int64:
			i = n
		case int:
			i = int64(n)
		default:
			continue
		}
		if exact == nil {
			exact = make(map[string]string)
		}
		exact[k] = strconv.FormatInt(i, 10)
	}
	return exact
}

func (r *OAGQueryResult) incomplete(code, msg string) {
	r.Partial = true
	if !slices.ContainsFunc(r.Warnings, func(w Warning) bool { return w.Code == code }) {
		r.Warnings = append(r.Warnings, Warning{Code: code, Message: msg})
	}
}
