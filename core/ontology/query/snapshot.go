package query

import (
	"context"
	"database/sql"
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"time"
)

// SQLReader takes the same ? placeholders as sqlutil.DB and sqlutil.Tx.
type SQLReader interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

// SnapshotInput contains only rows and links already authorized for one
// scope and instant by the application. It is not a client request type.
type SnapshotInput struct {
	Scope   string
	At      time.Time
	Catalog Catalog
	Objects []SnapshotObject
	Links   []SnapshotLink
}
type SnapshotObject struct {
	ID    string         `json:"id"`
	Type  string         `json:"entity_type"`
	Props map[string]any `json:"props"`
}
type SnapshotLink struct {
	Type string `json:"relation_type"`
	From string `json:"from_entity_id"`
	To   string `json:"to_entity_id"`
}

// Snapshot implements Querier using the ObjectSet compiler with two bound
// record sets. No DDL, temporary tables, application SQL or live registry joins.
type Snapshot struct {
	db             SQLReader
	executor       Executor
	objects, links string
	size           int
	sqlite         bool
}

var _ Querier = (*Snapshot)(nil)

// NewSnapshot binds an authorized snapshot to a Supabase reader.
func NewSnapshot(db SQLReader, input SnapshotInput) (*Snapshot, error) {
	return newSnapshot(db, input, false)
}

// NewSQLiteSnapshot uses the same snapshot and ObjectSet contract with a
// local SQLite connection or transaction. No live tables are read.
func NewSQLiteSnapshot(db SQLReader, input SnapshotInput) (*Snapshot, error) {
	return newSnapshot(db, input, true)
}

func newSnapshot(db SQLReader, input SnapshotInput, sqlite bool) (*Snapshot, error) {
	if db == nil || strings.TrimSpace(input.Scope) == "" || input.At.IsZero() || len(input.Catalog) == 0 {
		return nil, ErrInvalid
	}
	catalog := maps.Clone(input.Catalog)
	for name, t := range catalog {
		if name == "" {
			return nil, ErrInvalid
		}
		t.Fields, t.Units, t.Links = maps.Clone(t.Fields), maps.Clone(t.Units), slices.Clone(t.Links)
		for field, kind := range t.Fields {
			if !FieldKey.MatchString(field) || kind != "string" && kind != "number" && kind != "boolean" || t.Units[field] != "" && kind != "number" {
				return nil, ErrInvalid
			}
		}
		catalog[name] = t
	}
	ids := make(map[string]string, len(input.Objects))
	objects := make([]SnapshotObject, 0, len(input.Objects))
	for _, o := range input.Objects {
		typ, ok := catalog[o.Type]
		if !ok || strings.TrimSpace(o.ID) == "" || ids[o.ID] != "" {
			return nil, ErrInvalid
		}
		ids[o.ID] = o.Type
		props := make(map[string]any, len(typ.Fields))
		for k, kind := range typ.Fields {
			v, exists := o.Props[k]
			if !exists || v == nil {
				continue
			}
			switch v.(type) {
			case string:
				if kind != "string" {
					return nil, ErrInvalid
				}
			case bool:
				if kind != "boolean" {
					return nil, ErrInvalid
				}
			case int, int64:
				if kind != "number" {
					return nil, ErrInvalid
				}
			case float64, json.Number:
				if kind != "number" || typ.Units[k] != "" {
					return nil, ErrInvalid
				}
			default:
				return nil, ErrInvalid
			}
			props[k] = v
		}
		o.Props = props
		objects = append(objects, o)
	}
	for _, l := range input.Links {
		if l.Type == "" || ids[l.From] == "" || ids[l.To] == "" {
			return nil, ErrInvalid
		}
	}
	body, err := json.Marshal(objects)
	if err != nil {
		return nil, err
	}
	links, err := json.Marshal(append([]SnapshotLink{}, input.Links...))
	if err != nil {
		return nil, err
	}
	return &Snapshot{db: db, sqlite: sqlite, executor: Executor{Tenant: input.Scope, AsOf: input.At.UTC().Truncate(time.Microsecond), Catalog: catalog}, objects: string(body), links: string(links), size: len(objects)}, nil
}

func (s *Snapshot) Execute(ctx context.Context, set *ObjectSet) (*Result, error) {
	return s.executor.execute(ctx, set, s.db, s, false)
}
func (s *Snapshot) Count(ctx context.Context, set *ObjectSet) (int, error) {
	return s.executor.count(ctx, set, s.db, s)
}

// All is for internal exports from this finite snapshot only. Reject a
// paginated request rather than presenting a partial result as complete.
func (s *Snapshot) All(ctx context.Context, set *ObjectSet) (*Result, error) {
	return s.executor.execute(ctx, set, s.db, s, true)
}

func (c *compiler) statement(s *Snapshot, selectSQL string) (string, []any) {
	parts := strings.Join(c.parts, ",") + " " + selectSQL
	if s == nil {
		return "WITH " + parts, c.args
	}
	// Shadow BOTH registry tables, including for empty sets and nested
	// traversals. Links have already been approved at this one instant.
	const postgresSource = `WITH entity AS (
 SELECT ?::text AS tenant_id, 'active' AS lifecycle_state, o.*
 FROM jsonb_to_recordset(?::jsonb) AS o(id text,entity_type text,props jsonb)
), entity_relation AS (
 SELECT ?::text AS tenant_id, 'active' AS lifecycle_state, 'approved' AS review_state,
 ?::timestamptz AS effective_from, NULL::timestamptz AS effective_to, l.*
 FROM jsonb_to_recordset(?::jsonb) AS l(relation_type text,from_entity_id text,to_entity_id text)
), `
	source := postgresSource
	if s.sqlite {
		source = sqliteSource
	}
	return source + parts, append([]any{c.Tenant, s.objects, c.Tenant, c.AsOf, s.links}, c.args...)
}
