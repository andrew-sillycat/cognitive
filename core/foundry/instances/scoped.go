package instances

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	sets "github.com/andrew-sillycat/cognitive/core/ontology/query"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
)

type ScopedReader struct{ db sqlutil.Executor }

func ReadIn(tx *sqlutil.Tx) *ScopedReader { return &ScopedReader{tx} }

func NewScopedReader(db *sql.DB) *ScopedReader { return &ScopedReader{sqlutil.Wrap(db)} }

type ScopedObject struct {
	Type       string         `json:"objectType"`
	ID         string         `json:"primaryKey"`
	Properties map[string]any `json:"properties"`
}
type Selection struct {
	Set       *sets.ObjectSet
	Executor  sets.Executor
	Tenant    string
	Types     []string
	ID        string
	After     string
	Limit     int
	Relation  string
	Reverse   bool
	StartID   string
	StartType string
}

func (reader *ScopedReader) Select(ctx context.Context, sel Selection) ([]ScopedObject, error) {
	if strings.TrimSpace(sel.Tenant) == "" || len(sel.Types) == 0 || sel.Limit < 1 || sel.Limit > 101 {
		return nil, errors.New("invalid tenant or selection")
	}
	query := `SELECT obj.id,obj.entity_type,obj.props FROM entity obj WHERE obj.tenant_id=? AND obj.lifecycle_state='active' AND obj.id>? AND obj.entity_type IN (?` + strings.Repeat(",?", len(sel.Types)-1) + ")"
	args := []any{sel.Tenant, sel.After}
	for _, kind := range sel.Types {
		args = append(args, kind)
	}
	if sel.Set != nil {
		if len(sel.Types) != 1 {
			return nil, sets.ErrInvalid
		}
		sub, values, err := sel.Executor.Membership(sel.Set, sel.Tenant, sel.Types[0])
		if err != nil {
			return nil, err
		}
		query += " AND obj.id IN (" + sub + ")"
		args = append(args, values...)
	}
	if sel.ID != "" {
		query += ` AND obj.id=?`
		args = append(args, sel.ID)
	}
	if sel.Relation != "" {
		// Keep keyset pagination and object deduplication. The exact same OSS hop
		// used by ObjectSet also enforces endpoint types and validity here.
		direction := "outgoing"
		if sel.Reverse {
			direction = "incoming"
		}
		if sel.Executor.AsOf.IsZero() {
			sel.Executor.AsOf = time.Now().UTC()
		}
		var selectors []string
		for _, peer := range sel.Types {
			hop := sets.Traversal{RelationType: sel.Relation, Direction: direction, TargetType: peer}
			set := sets.ObjectSet{EntityType: sel.StartType, IDs: []string{sel.StartID}, Traversals: []sets.Traversal{hop}}
			sub, values, err := sel.Executor.Membership(&set, sel.Tenant, peer)
			if err != nil {
				return nil, err
			}
			selectors = append(selectors, "obj.id IN ("+sub+")")
			args = append(args, values...)
		}
		query += " AND (" + strings.Join(selectors, " OR ") + ")"
	}
	rows, err := reader.db.QueryContext(ctx, query+` ORDER BY obj.id LIMIT ?`, append(args, sel.Limit)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	objects := []ScopedObject{}
	for rows.Next() {
		var obj ScopedObject
		var props []byte
		if err = rows.Scan(&obj.ID, &obj.Type, &props); err != nil {
			return nil, err
		}
		if err = json.Unmarshal(props, &obj.Properties); err != nil {
			return nil, err
		}
		objects = append(objects, obj)
	}
	return objects, rows.Err()
}
