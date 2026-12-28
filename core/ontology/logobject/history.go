package logobject

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
)

var (
	ErrDenied = errors.New("history access denied")
	ErrQuery  = errors.New("invalid history query or cursor")
)

type Resource struct {
	Tenant, Namespace, ScopeID, Type, ID, LogType string
	Property, Policy                              string
}
type Access struct{ Scope, Instance, Property, Policy bool }
type Authorize func(Resource) Access
type Query struct {
	Tenant, Actor, Namespace, ScopeID, Type, ID, LogType string
	Limit                                                int
	Cursor, Expand                                       string
}
type Item struct {
	LogID            string `json:"log_id"`
	ID               string `json:"object_id"`
	Type             string `json:"object_type"`
	LogType          string `json:"log_type_id"`
	Revision         int64  `json:"source_revision"`
	Prev             string `json:"prev_log_id,omitempty"`
	Before           string `json:"before_value,omitempty"`
	After            string `json:"after_value"`
	Version          string `json:"definition_version"`
	Release          string `json:"release_ref"`
	Occurred         int64  `json:"occurred_at_ms"`
	Effective        int64  `json:"effective_at_ms"`
	Quality          string `json:"time_quality"`
	terminal, rework sql.NullBool
}
type Stats struct {
	ClosedMS      map[string]int64 `json:"closed_ms"`
	Reworks       int              `json:"known_reworks"`
	HasReworkRule bool             `json:"has_rework_rule"`
}
type History struct {
	Items      []Item            `json:"items"`
	Related    []Item            `json:"related,omitempty"`
	Next       string            `json:"next_cursor,omitempty"`
	AsOf       int64             `json:"as_of_ms"`
	Cutoff     int64             `json:"cutoff_revision"`
	AtCutoff   string            `json:"status_at_cutoff,omitempty"`
	Incomplete bool              `json:"incomplete"`
	OpenMS     *int64            `json:"open_ms,omitempty"`
	Stats      map[string]*Stats `json:"by_definition_version"`
}
type Reader struct {
	db   sqlutil.Executor
	aead cipher.AEAD
}

func NewReader(db sqlutil.Executor) *Reader {
	r, err := NewReaderWithOptions(db)
	if err != nil {
		panic(err) // fixed-size local key and standard AES-GCM
	}
	return r
}

type ReaderOption struct{ secret []byte }

// WithCursorSecret enables continuation on replicas in the same trust domain.
func WithCursorSecret(secret []byte) ReaderOption {
	return ReaderOption{secret: append([]byte(nil), secret...)}
}

func NewReaderWithOptions(db sqlutil.Executor, opts ...ReaderOption) (*Reader, error) {
	var key [32]byte
	switch {
	case len(opts) == 0:
		rand.Read(key[:])
	case len(opts) == 1 && len(opts[0].secret) == len(key):
		copy(key[:], opts[0].secret)
	default:
		return nil, errors.New("expected one 32-byte cursor secret")
	}
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return nil, err
	}
	return &Reader{db: db, aead: aead}, nil
}

type position struct{ AsOf, Cutoff, Before int64 }

func (p *Plan) allowed(q Query, auth Authorize) bool {
	d, ok := p.byID[q.LogType]
	if !ok || !p.permits(q.Namespace) || auth == nil || q.Type != d.Source.ObjectType || q.Namespace != d.Source.Namespace || q.Actor == "" || q.Tenant == "" || q.ScopeID == "" || q.ID == "" {
		return false
	}
	a := auth(Resource{q.Tenant, q.Namespace, q.ScopeID, q.Type, q.ID, q.LogType, d.Source.Property, d.ReadPolicy})
	return a.Scope && a.Instance && a.Property && a.Policy
}

const columns = `log_id,object_type,object_id,log_type_id,source_revision,COALESCE(prev_log_id,''),before_value,after_value,definition_version,release_ref,occurred_at,effective_at,time_quality,terminal,rework`

func scanItem(rows *sql.Rows) (v Item, err error) {
	err = rows.Scan(&v.LogID, &v.Type, &v.ID, &v.LogType, &v.Revision, &v.Prev, &v.Before, &v.After, &v.Version, &v.Release, &v.Occurred, &v.Effective, &v.Quality, &v.terminal, &v.rework)
	return
}
func (r *Reader) ReadHistory(ctx context.Context, p *Plan, q Query, auth Authorize) (*History, error) {
	if p == nil || !p.allowed(q, auth) {
		return nil, ErrDenied
	}
	if q.Limit == 0 {
		q.Limit = 20
	}
	if q.Limit < 1 || q.Limit > 100 || len(q.Cursor) > 512 {
		return nil, ErrQuery
	}
	bind, _ := json.Marshal([]any{q.Tenant, q.Actor, q.Namespace, q.ScopeID, q.Type, q.ID, q.LogType, q.Limit, p.release, p.byID[q.LogType]})
	now := time.Now().UnixMilli()
	pos := position{AsOf: now}
	if q.Cursor != "" {
		raw, err := base64.RawURLEncoding.Strict().DecodeString(q.Cursor)
		if err != nil {
			return nil, ErrQuery
		}
		data, err := r.aead.Open(nil, nil, raw, bind)
		if err != nil || json.Unmarshal(data, &pos) != nil || pos.AsOf > now || now-pos.AsOf > 300000 {
			return nil, ErrQuery
		}
	}
	h := &History{Items: []Item{}, AsOf: pos.AsOf, Stats: map[string]*Stats{}}
	args := []any{q.Tenant, q.Namespace, q.ScopeID, q.Type, q.ID, q.LogType}
	stmt := "SELECT " + columns + ` FROM ot_log_entry WHERE tenant_id=? AND namespace=? AND scope_id=? AND object_type=? AND object_id=? AND log_type_id=?`
	if pos.Cutoff > 0 {
		stmt += " AND source_revision<=?"
		args = append(args, pos.Cutoff)
	}
	rows, err := sqlutil.QueryPostgres(ctx, r.db, stmt+" ORDER BY source_revision DESC", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var newer Item
	var more, expand bool
	for rows.Next() {
		v, err := scanItem(rows)
		if err != nil {
			return nil, err
		}
		h.add(v, newer)
		newer = v
		if pos.Before != 0 && v.Revision >= pos.Before {
			continue
		}
		if len(h.Items) == q.Limit {
			more = true
			continue
		}
		h.Items = append(h.Items, v)
		if v.LogID == q.Expand {
			expand = true
		}
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	if newer.Prev != "" || newer.Before != "" || newer.LogID == "" {
		h.Incomplete = true
	}
	if more {
		raw, _ := json.Marshal(position{h.AsOf, h.Cutoff, h.Items[len(h.Items)-1].Revision})
		h.Next = base64.RawURLEncoding.EncodeToString(r.aead.Seal(nil, nil, raw, bind))
	}
	if q.Expand != "" {
		if !expand {
			return nil, ErrQuery
		}
		if err = r.expand(ctx, p, q, auth, h); err != nil {
			return nil, err
		}
	}
	return h, nil
}

// Scan the authorized chain in reverse order, retaining just one neighbour
// and the requested page. Statistics cover the whole fixed cutoff.
func (h *History) add(v, newer Item) {
	st := h.Stats[v.Version]
	if st == nil {
		st = &Stats{ClosedMS: map[string]int64{}, HasReworkRule: v.rework.Valid}
		h.Stats[v.Version] = st
	}
	if v.rework.Bool {
		st.Reworks++
	}
	end := newer.Effective
	open := newer.LogID == ""
	if open {
		h.Cutoff = v.Revision
		h.AtCutoff = v.After
		end = h.AsOf
	} else if newer.Prev != v.LogID || newer.Before != v.After || newer.Quality == "unreliable" {
		h.Incomplete = true
		return
	}
	if v.Quality == "unreliable" || end < v.Effective {
		h.Incomplete = true
		return
	}
	if !v.terminal.Valid || v.terminal.Bool {
		return
	}
	ms := end - v.Effective
	if open {
		h.OpenMS = &ms
	} else {
		st.ClosedMS[v.After] += ms
	}
}

func (r *Reader) expand(ctx context.Context, p *Plan, q Query, auth Authorize, h *History) error {
	rows, err := sqlutil.QueryPostgres(ctx, r.db, "SELECT "+columns+` FROM ot_log_entry WHERE tenant_id=? AND namespace=? AND scope_id=? AND commit_ref=(SELECT commit_ref FROM ot_log_entry WHERE log_id=?) AND log_id<>? ORDER BY log_id`, q.Tenant, q.Namespace, q.ScopeID, q.Expand, q.Expand)
	if err != nil {
		return err
	}
	defer rows.Close()
	var batch []Item
	for rows.Next() {
		v, err := scanItem(rows)
		if err != nil {
			return err
		}
		batch = append(batch, v)
	}
	if err = rows.Err(); err != nil {
		return err
	}
	for _, v := range batch {
		q.ID, q.Type, q.LogType = v.ID, v.Type, v.LogType
		if p.allowed(q, auth) {
			h.Related = append(h.Related, v)
		}
	}
	return nil
}
