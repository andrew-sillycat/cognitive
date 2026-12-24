package query

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
)

var ErrInvalid = errors.New("对象集类型、字段、关系或参数无效")
var ErrGroups = errors.New("分组超过 200 个，请缩小范围")

// Catalog is the allowable subset of the current ontology, resolved by the caller.
type Type struct {
	Label  string            `json:"label"`
	Fields map[string]string `json:"fields"`
	Units  map[string]string `json:"units,omitempty"`
	Links  []Traversal       `json:"links"`
}
type Catalog map[string]Type
type Executor struct {
	// AsOf selects relation validity only. A zero value binds now once
	// per operation. It is never stored in a shared object-set definition.
	AsOf    time.Time
	DB      *sqlutil.DB
	Tenant  string
	Catalog Catalog
}
type compiler struct {
	*Executor
	sqlite      bool
	args        []any
	parts, plan []string
}

func (c *compiler) add(s string, args ...any) string {
	name := fmt.Sprintf("s%d", len(c.parts))
	c.parts = append(c.parts, name+" AS ("+s+")")
	c.args = append(c.args, args...)
	return name
}

// Only validated scalar keys may appear in a JSON expression. All values are bound.
var FieldKey = regexp.MustCompile(`^[\pL_][\pL\pN_-]{0,127}$`)

func (c *compiler) field(typ, key string) (string, error) {
	kind := c.Catalog[typ].Fields[key]
	if kind == "" || !FieldKey.MatchString(key) {
		return "", ErrInvalid
	}
	if c.sqlite {
		// newSnapshot has checked the catalog and each non-null value's
		// type. json_extract preserves int64, unlike conversion via REAL.
		return sqliteField(key), nil
	}
	x := "(props->>'" + key + "')"
	if kind == "number" {
		x = "CAST(" + x + " AS NUMERIC)"
	}
	if kind == "boolean" {
		x = "CAST(" + x + " AS BOOLEAN)"
	}
	return "(CASE WHEN jsonb_typeof(props->'" + key + "')='" + kind + "' THEN " + x + " END)", nil
}
func (c *compiler) where(typ string, filters []Filter) (string, []any, error) {
	if len(filters) > 16 {
		return "", nil, ErrInvalid
	}
	var args []any
	var sql string
	for _, f := range filters {
		x, err := c.field(typ, f.Property)
		if err != nil {
			return "", nil, err
		}
		kind := c.Catalog[typ].Fields[f.Property]
		op := map[string]string{"eq": "=", "neq": "<>", "gt": ">", "lt": "<", "gte": ">=", "lte": "<="}[f.Operator]
		vals := []any{f.Value}
		switch f.Operator {
		case "in", "between":
			vals, _ = f.Value.([]any)
			if len(vals) < 1 || len(vals) > 100 {
				return "", nil, ErrInvalid
			}
			if f.Operator == "between" {
				if len(vals) != 2 {
					return "", nil, ErrInvalid
				}
				sql += " AND " + x + " BETWEEN ? AND ?"
			} else {
				sql += " AND " + x + " IN (?" + strings.Repeat(",?", len(vals)-1) + ")"
			}
		case "contains":
			if kind != "string" {
				return "", nil, ErrInvalid
			}
			fn := "strpos"
			if c.sqlite {
				fn = "instr"
			}
			sql += " AND " + fn + "(" + x + ",?)>0"
		default:
			if op == "" {
				return "", nil, ErrInvalid
			}
			sql += " AND " + x + op + "?"
		}
		for _, v := range vals {
			var got string
			switch v.(type) {
			case string:
				got = "string"
			case bool:
				got = "boolean"
			case float64, int, int64, json.Number:
				got = "number"
			}
			if got != kind {
				return "", nil, ErrInvalid
			}
			// database/sql otherwise binds json.Number as TEXT on SQLite.
			// json_extract has no column affinity to coerce it back.
			if num, ok := v.(json.Number); ok && c.sqlite {
				if i, err := num.Int64(); err == nil {
					v = i
				} else if dec, err := num.Float64(); err == nil && c.Catalog[typ].Units[f.Property] == "" {
					v = dec
				} else {
					return "", nil, ErrInvalid
				}
			}
			args = append(args, v)
		}
	}
	return sql, args, nil
}
func (c *compiler) members(s *ObjectSet, depth int) (string, string, error) {
	if s == nil || depth > 4 || len(s.Traversals) > 4 || len(s.IDs) > 500 || len(c.parts) > 16 {
		return "", "", ErrInvalid
	}
	if c.AsOf.IsZero() {
		c.AsOf = time.Now().UTC().Truncate(time.Microsecond)
	}
	typ := s.EntityType
	if _, ok := c.Catalog[typ]; !ok || typ == "" {
		return "", "", ErrInvalid
	}
	where, vals, err := c.where(typ, s.Filters)
	if err != nil {
		return "", "", err
	}
	args := append([]any{c.Tenant, typ}, vals...)
	if s.IDs != nil {
		if len(s.IDs) == 0 {
			where += " AND 1=0"
		} else {
			where += " AND id IN (?" + strings.Repeat(",?", len(s.IDs)-1) + ")"
			for _, id := range s.IDs {
				if id == "" || len(id) > 128 {
					return "", "", ErrInvalid
				}
				args = append(args, id)
			}
		}
	}
	const base = `SELECT id FROM entity WHERE tenant_id=? AND entity_type=? AND lifecycle_state='active'`
	name := c.add(base+where, args...)
	c.plan = append(c.plan, fmt.Sprintf("%s · %d 项筛选", typ, len(s.Filters)))
	for _, hop := range s.Traversals {
		if hop.Depth < 0 || hop.Depth > 1 || !slices.ContainsFunc(c.Catalog[typ].Links, func(t Traversal) bool {
			return t.RelationType == hop.RelationType && t.Direction == hop.Direction && t.TargetType == hop.TargetType
		}) {
			return "", "", ErrInvalid
		}
		from, to := "from_entity_id", "to_entity_id"
		if hop.Direction == "incoming" {
			from, to = to, from
		}
		typ = hop.TargetType
		if _, ok := c.Catalog[typ]; !ok {
			return "", "", ErrInvalid
		}
		where, vals, err = c.where(typ, hop.Filters)
		if err != nil {
			return "", "", err
		}
		predicate, bound := sqlutil.EligibleRelation("rel", c.AsOf)
		params := append([]any{c.Tenant, typ, c.Tenant, hop.RelationType}, bound...)
		name = c.add(base+` AND id IN (SELECT `+to+` FROM entity_relation rel WHERE tenant_id=? AND relation_type=?`+predicate+` AND `+from+` IN (SELECT id FROM `+name+`))`+where, append(params, vals...)...)
		c.plan = append(c.plan, hop.Direction+" · "+hop.RelationType+" → "+typ)
	}
	if s.Other != nil || s.Operation != "" {
		op := map[string]string{"union": "UNION", "intersection": "INTERSECT", "difference": "EXCEPT"}[s.Operation]
		o := s.Other
		if op == "" || o == nil || o.Offset != 0 || o.Limit != 0 || len(o.Sort)+len(o.Projection) > 0 || o.Metric != "" || o.GroupBy != "" {
			return "", "", ErrInvalid
		}
		other, t, e := c.members(o, depth+1)
		if e != nil || t != typ {
			return "", "", ErrInvalid
		}
		name = c.add("SELECT id FROM " + name + " " + op + " SELECT id FROM " + other)
		c.plan = append(c.plan, op)
	}
	return name, typ, nil
}

// A single statement keeps the page, total and aggregates on the same snapshot.
func (e Executor) Execute(ctx context.Context, s *ObjectSet) (*Result, error) {
	if e.DB == nil {
		return nil, ErrInvalid
	}
	return e.execute(ctx, s, e.DB, nil, false)
}

// ExecuteIn binds every page to the host's read-only transaction.
func (e Executor) ExecuteIn(ctx context.Context, tx *sqlutil.Tx, s *ObjectSet) (*Result, error) {
	if tx == nil || e.DB == nil {
		return nil, ErrInvalid
	}
	return e.execute(ctx, s, tx, nil, false)
}

func (e Executor) execute(ctx context.Context, s *ObjectSet, db SQLReader, data *Snapshot, all bool) (*Result, error) {
	if strings.TrimSpace(e.Tenant) == "" || s == nil || s.Offset < 0 || s.Limit < 0 || s.Limit > 100 || len(s.Sort) > 4 {
		return nil, ErrInvalid
	}
	c := compiler{Executor: &e, sqlite: data != nil && data.sqlite}
	name, typ, err := c.members(s, 0)
	if err != nil {
		return nil, err
	}
	fields := s.Projection
	if len(fields) == 0 {
		fields = slices.Sorted(maps.Keys(e.Catalog[typ].Fields))
	}
	for _, k := range fields {
		if _, err = c.field(typ, k); err != nil {
			return nil, err
		}
	}
	order := ""
	for _, sort := range s.Sort {
		x, err := c.field(typ, sort.Property)
		if err != nil || sort.Direction != "asc" && sort.Direction != "desc" {
			return nil, ErrInvalid
		}
		order += x + " " + sort.Direction + " NULLS LAST,"
	}
	order += "id"
	limit, maxGroups := s.Limit, 200
	if all {
		if data == nil || limit != 0 || s.Offset != 0 {
			return nil, ErrInvalid
		}
		limit, maxGroups = max(1, data.size), max(1, data.size)
	} else if limit == 0 {
		limit = 20
	}
	src := c.add("SELECT id,props FROM entity WHERE id IN (SELECT id FROM "+name+") AND tenant_id=? AND entity_type=? AND lifecycle_state='active'", e.Tenant, typ)
	window := c.add("SELECT id,props FROM "+src+" ORDER BY "+order+" LIMIT ? OFFSET ?", limit, s.Offset)
	page := c.add("SELECT id,CAST(props AS TEXT) AS body,ROW_NUMBER() OVER (ORDER BY " + order + ") AS pos FROM " + window)
	q := "SELECT 0 AS kind,0 AS seq,NULL AS ident,NULL AS body,count(*) AS n,CAST(NULL AS DOUBLE PRECISION) AS amount,CAST(NULL AS DOUBLE PRECISION) AS mean,CAST(NULL AS TEXT) AS fixed_sum,0 AS measured,0 AS invalid FROM " + src + " UNION ALL SELECT 1,pos,id,body,0,NULL,NULL,NULL,0,0 FROM " + page
	unit := e.Catalog[typ].Units[s.Metric]
	if s.GroupBy != "" || s.Metric != "" {
		key, metric, group := "NULL", "NULL", ""
		if s.GroupBy != "" {
			key, err = c.field(typ, s.GroupBy)
			if err != nil {
				return nil, err
			}
			group = " GROUP BY 1"
		}
		if s.Metric != "" {
			metric, err = c.field(typ, s.Metric)
			if err != nil || e.Catalog[typ].Fields[s.Metric] != "number" {
				return nil, ErrInvalid
			}
		}
		measures := "sum(CAST(" + metric + " AS DOUBLE PRECISION)) AS amount,avg(CAST(" + metric + " AS DOUBLE PRECISION)) AS mean,CAST(NULL AS TEXT) AS fixed_sum,0 AS measured,0 AS invalid"
		if unit != "" {
			if c.sqlite {
				measures = sqliteFixedMeasures(s.Metric)
			} else {
				measures = fixedMeasures(s.Metric)
			}
		}
		stats := c.add("SELECT "+key+" AS bucket,count(*) AS n,"+measures+" FROM "+src+group+" LIMIT ?", maxGroups+1)
		q += " UNION ALL SELECT 2,0,CAST(bucket AS TEXT),NULL,n,amount,mean,fixed_sum,measured,invalid FROM " + stats
		c.plan = append(c.plan, "聚合 · 全部命中成员")
	}
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	stmt, args := c.statement(data, q+" ORDER BY 1,2,3")
	rows, err := db.QueryContext(ctx, stmt, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := &Result{EntityType: typ, Entities: []map[string]any{}, Plan: append(c.plan, fmt.Sprintf("排序分页 · %d + %d", s.Offset, limit))}
	for rows.Next() {
		var kind, seq, n int
		var id, body *string
		var g Group
		var sum *string
		var measured, invalid int64
		if err := rows.Scan(&kind, &seq, &id, &body, &n, &g.Sum, &g.Avg, &sum, &measured, &invalid); err != nil {
			return nil, err
		}
		switch kind {
		case 0:
			out.Total = n
		case 1:
			values, err := projectScalars(*body, fields, e.Catalog[typ].Units)
			if err != nil {
				return nil, err
			}
			out.Entities = append(out.Entities, map[string]any{"primaryKey": *id, "properties": values})
		case 2:
			if len(out.Groups) >= maxGroups {
				return nil, ErrGroups
			}
			if id != nil {
				g.Key = *id
				if e.Catalog[typ].Fields[s.GroupBy] == "boolean" {
					g.Key = *id == "1" || *id == "true"
				}
			}
			g.Count = n
			if invalid != 0 {
				return nil, ErrInvalid
			}
			if sum != nil {
				if c.sqlite {
					value, err := sqliteExactSum(*sum)
					if err != nil {
						return nil, err
					}
					sum = &value
				}
				if err := g.setExact(unit, *sum, measured); err != nil {
					return nil, err
				}
			}
			out.Groups = append(out.Groups, g)
		}
	}
	return out, rows.Err()
}
func (e Executor) Count(ctx context.Context, s *ObjectSet) (int, error) {
	if e.DB == nil {
		return 0, ErrInvalid
	}
	return e.count(ctx, s, e.DB, nil)
}

func (e Executor) count(ctx context.Context, s *ObjectSet, db SQLReader, data *Snapshot) (int, error) {
	if strings.TrimSpace(e.Tenant) == "" {
		return 0, ErrInvalid
	}
	c := compiler{Executor: &e, sqlite: data != nil && data.sqlite}
	name, _, err := c.members(s, 0)
	if err != nil {
		return 0, err
	}
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	var n int
	stmt, args := c.statement(data, "SELECT COUNT(*) FROM "+name)
	err = db.QueryRowContext(ctx, stmt, args...).Scan(&n)
	return n, err
}

// Membership only compiles SQL for an enclosing authorized read. The caller
// supplies the connection or transaction and projects the fields it owns.
func (e Executor) Membership(set *ObjectSet, tenant, typ string) (string, []any, error) {
	if e.Catalog == nil || tenant == "" || tenant != e.Tenant {
		return "", nil, ErrInvalid
	}
	c := compiler{Executor: &e}
	name, t, err := c.members(set, 0)
	if err != nil || typ != t {
		return "", nil, ErrInvalid
	}
	return "WITH " + strings.Join(c.parts, ",") + " SELECT id FROM " + name, c.args, nil
}
