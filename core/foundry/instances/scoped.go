package instances

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"

	sets "dintal.io/ontology/query"
	"dintal.io/ontology/store/sqlutil"
)

type ScopedReader struct{ db *sqlutil.DB }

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
		start, end := "edge.from_entity_id", "edge.to_entity_id"
		if sel.Reverse {
			start, end = end, start
		}
		query += ` AND EXISTS (SELECT 1 FROM entity_relation edge JOIN entity origin ON origin.id=` + start + ` AND origin.tenant_id=edge.tenant_id WHERE edge.tenant_id=obj.tenant_id AND ` + end + `=obj.id AND edge.lifecycle_state='active' AND edge.review_state='approved' AND edge.relation_type=? AND origin.id=? AND origin.entity_type=? AND origin.lifecycle_state='active')`
		args = append(args, sel.Relation, sel.StartID, sel.StartType)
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
