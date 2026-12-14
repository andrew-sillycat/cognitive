// Package sceneview stores independent scene layouts for the active model.
// Both record rendering and AIP use the same published field projection.
package sceneview

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"dintal.io/harvest/foundry/functions"
	"dintal.io/harvest/foundry/instances"
	"dintal.io/harvest/foundry/logicassets"
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/ontology/schema"
	"dintal.io/ontology/store/sqlutil"
)

var (
	ErrInvalid  = errors.New("视图参数无效")
	ErrConflict = errors.New("视图或模型版本已变更，请刷新后重试")
	ErrNotFound = errors.New("视图或记录不存在")
	validID     = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)
)

type Scope struct {
	Tenant     string
	Org        string
	User       string
	DemoTenant string
	Evaluator  CheckEvaluator
}

type View struct {
	ID                    string        `json:"id"`
	Name                  string        `json:"name"`
	Entity                string        `json:"entity"`
	Fields                []string      `json:"fields"`
	Revision              int           `json:"revision"`
	PublishedRevision     int           `json:"published_revision"`
	PublishedFields       []string      `json:"published_fields"`
	PublishedName         string        `json:"published_name"`
	Source                string        `json:"source,omitempty"`
	PublishedSource       string        `json:"published_source,omitempty"`
	Queue                 *QueueSpec    `json:"queue,omitempty"`
	PublishedQueue        *QueueSpec    `json:"published_queue,omitempty"`
	Perspectives          []Perspective `json:"perspectives,omitempty"`
	PublishedPerspectives []Perspective `json:"published_perspectives,omitempty"`
	Checks                []CheckSpec   `json:"checks,omitempty"`
	PublishedChecks       []CheckSpec   `json:"published_checks,omitempty"`
	Actions               []string      `json:"actions,omitempty"`
	PublishedActions      []string      `json:"published_actions,omitempty"`
}

type Catalog struct {
	sample        bool
	Base          string                   `json:"base"`
	Domain        string                   `json:"domain"`
	Version       string                   `json:"version"`
	Entities      []Entity                 `json:"entities"`
	Views         []View                   `json:"views"`
	ChangedID     string                   `json:"changed_id,omitempty"`
	SolutionViews []SolutionViewDiagnostic `json:"solution_views"`
}

type Change struct {
	Base         string        `json:"base"`
	Action       string        `json:"action"`
	ID           string        `json:"id"`
	Name         string        `json:"name"`
	Entity       string        `json:"entity"`
	Fields       []string      `json:"fields"`
	Revision     int           `json:"revision"`
	Source       string        `json:"source,omitempty"`
	Queue        *QueueSpec    `json:"queue,omitempty"`
	Perspectives []Perspective `json:"perspectives,omitempty"`
	Checks       []CheckSpec   `json:"checks,omitempty"`
	Actions      []string      `json:"actions,omitempty"`
}

type Service struct {
	db        *sqlutil.DB
	snap      snapshot.Provider
	reader    *instances.ScopedReader
	secret    []byte
	functions *functions.Service
	rules     *logicassets.Store
}

func (s *Service) WithAssets(fn *functions.Service, rules *logicassets.Store) *Service {
	configured := *s
	configured.functions, configured.rules = fn, rules
	return &configured
}

func New(ctx context.Context, db *sql.DB, dialect string, snap snapshot.Provider) (*Service, error) {
	if db == nil || snap == nil || (dialect != "sqlite" && dialect != "postgres") {
		return nil, errors.New("scene views require a model provider and sqlite/postgres store")
	}
	store := sqlutil.WrapWithDialect(db, dialect)
	_, err := store.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS scene_view (
		tenant_id TEXT NOT NULL, org_id TEXT NOT NULL, base_digest TEXT NOT NULL,
		view_id TEXT NOT NULL, revision BIGINT NOT NULL, definition TEXT NOT NULL,
		PRIMARY KEY(tenant_id,org_id,base_digest,view_id)
	)`)
	if err != nil {
		return nil, err
	}
	if _, err = store.ExecContext(ctx, requestSchema); err != nil {
		return nil, err
	}
	if _, err = store.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS scene_view_meta (meta_key TEXT PRIMARY KEY, meta_value TEXT NOT NULL)`); err != nil {
		return nil, err
	}
	secretText := strings.TrimSpace(os.Getenv("COGNITIVE_SCENEVIEW_SECRET"))
	if secretText == "" {
		candidate := rand.Text() + rand.Text()
		if _, err = store.ExecContext(ctx, `INSERT INTO scene_view_meta (meta_key, meta_value) VALUES (?, ?) ON CONFLICT DO NOTHING`, "hmac_secret", candidate); err != nil {
			return nil, err
		}
		if err = store.QueryRowContext(ctx, `SELECT meta_value FROM scene_view_meta WHERE meta_key = ?`, "hmac_secret").Scan(&secretText); err != nil {
			return nil, err
		}
	}
	service := &Service{db: store, snap: snap, secret: []byte(secretText), reader: instances.NewScopedReader(db)}
	if dialect == "sqlite" {
		var count int
		if err := store.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='entity'`).Scan(&count); err != nil {
			return nil, err
		}
		if count == 0 {
			service.reader = nil
		}
	}
	return service, nil
}

// A blank stored definition is a tombstone. Neither a deleted demo view nor
// an old AIP reference to its id and revision may be revived by a later read.
func (s *Service) load(ctx context.Context, scope Scope, m *schema.OntologyModel) (*Catalog, map[string]bool, error) {
	if strings.TrimSpace(scope.Tenant) == "" || strings.TrimSpace(scope.Org) == "" {
		return nil, nil, ErrInvalid
	}
	if m == nil {
		return nil, nil, ErrNotFound
	}
	base, err := modelDigest(m)
	if err != nil {
		return nil, nil, err
	}
	c := &Catalog{Base: base, Domain: m.Domain, Version: m.Version, Entities: entities(m), Views: []View{}, sample: isSampleModel(m)}
	rows, err := s.db.QueryContext(ctx, `SELECT view_id,revision,definition FROM scene_view WHERE tenant_id=? AND org_id=? AND base_digest=? ORDER BY view_id`, scope.Tenant, scope.Org, c.Base)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	stored := map[string]bool{}
	for rows.Next() {
		var id, raw string
		var revision int
		if err := rows.Scan(&id, &revision, &raw); err != nil {
			return nil, nil, err
		}
		stored[id] = true
		if raw == "" {
			continue
		}
		var v View
		if err := json.Unmarshal([]byte(raw), &v); err != nil {
			return nil, nil, err
		}
		if id != v.ID || revision != v.Revision {
			return nil, nil, errors.New("invalid stored scene view revision")
		}
		v.defaults(c.sample)
		c.Views = append(c.Views, v)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	if scope.DemoTenant != "" && strings.HasPrefix(scope.Tenant, "local-demo:") {
		seed, _, err := s.load(ctx, Scope{Tenant: scope.DemoTenant, Org: scope.Org}, m)
		if err != nil {
			return nil, nil, err
		}
		for _, v := range seed.Views {
			if !stored[v.ID] && v.PublishedRevision > 0 && v.PublishedSource == "instances" {
				c.Views = append(c.Views, v.published())
			}
		}
	}
	if c.sample {
		for _, v := range initialViews() {
			if !stored[v.ID] && c.validate(v) == nil {
				c.Views = append(c.Views, v)
			}
		}
	}
	slices.SortFunc(c.Views, func(a, b View) int { return strings.Compare(a.ID, b.ID) })
	return c, stored, nil
}

func (s *Service) Read(ctx context.Context, scope Scope, canWrite bool) (*Catalog, error) {
	model := s.snap.CurrentModel()
	c, _, err := s.load(ctx, scope, model)
	if err != nil {
		return nil, err
	}
	c.SolutionViews = solutionViews(model)
	if err := s.addChecks(ctx, scope, c); err != nil {
		return nil, err
	}
	if !canWrite {
		list := []View{}
		for _, v := range c.Views {
			if v.PublishedRevision > 0 {
				list = append(list, v.published())
			}
		}
		c.Views = list
	}
	return c, nil
}

func (v View) published() View {
	v.Name, v.Fields, v.Revision = v.PublishedName, v.PublishedFields, v.PublishedRevision
	v.Source, v.Queue, v.Perspectives, v.Checks, v.Actions = v.PublishedSource, v.PublishedQueue, v.PublishedPerspectives, v.PublishedChecks, v.PublishedActions
	return v
}

func (c *Catalog) find(id string) (View, bool) {
	for _, v := range c.Views {
		if v.ID == id {
			return v, true
		}
	}
	return View{}, false
}

func (c *Catalog) validate(v View) error {
	if v.Name == "" || utf8.RuneCountInString(v.Name) > 80 || strings.ContainsAny(v.Name, "\x00\n\r") {
		return fmt.Errorf("%w：名称须为 1 到 80 个字符", ErrInvalid)
	}
	if len(v.Fields) == 0 || len(v.Fields) > 128 {
		return fmt.Errorf("%w：请选择 1 到 128 个字段", ErrInvalid)
	}
	available := map[string]bool{}
	for _, e := range c.Entities {
		if e.Key == v.Entity {
			for _, f := range e.Fields {
				available[f.Path] = true
			}
			break
		}
	}
	for _, path := range v.Fields {
		if !available[path] {
			return fmt.Errorf("%w：字段 %q 不存在、重复或不是可选择的叶字段", ErrInvalid, path)
		}
		delete(available, path)
	}
	return nil
}

func (s *Service) Change(ctx context.Context, scope Scope, in Change) (*Catalog, error) {
	if in.Action != "save" && in.Action != "publish" && in.Action != "delete" {
		return nil, ErrInvalid
	}
	if in.ID == "" && in.Revision == 0 && in.Action != "delete" {
		in.ID = uuid.NewString()
	}
	if !validID.MatchString(in.ID) || in.Revision < 0 || in.Base == "" {
		return nil, ErrInvalid
	}
	m := s.snap.CurrentModel()
	c, stored, err := s.load(ctx, scope, m)
	if err != nil {
		return nil, err
	}
	if c.Base != in.Base {
		return nil, ErrConflict
	}
	v, exists := c.find(in.ID)
	if !exists {
		if in.Action == "delete" || in.Revision != 0 {
			return nil, ErrNotFound
		}
		if stored[in.ID] {
			return nil, ErrConflict
		}
		v = View{ID: in.ID, Entity: in.Entity, PublishedFields: []string{}}
	}
	if v.Revision != in.Revision {
		return nil, ErrConflict
	}
	v.Revision++
	var definition string
	if in.Action != "delete" {
		if v.Entity != in.Entity {
			return nil, fmt.Errorf("%w：请新建视图以更换对象类型", ErrInvalid)
		}
		v.Name, v.Fields = strings.TrimSpace(in.Name), in.Fields
		if in.Source != "" {
			v.Source = in.Source
		}
		v.Queue, v.Perspectives, v.Checks, v.Actions = in.Queue, in.Perspectives, in.Checks, in.Actions
		if err := c.normalize(&v); err != nil {
			return nil, err
		}
		if err := c.validate(v); err != nil {
			return nil, err
		}
		if in.Action == "publish" {
			if err := s.addChecks(ctx, scope, c); err != nil {
				return nil, err
			}
			if err := c.compile(v, m); err != nil {
				return nil, err
			}
			v.publish()
		}
		data, err := json.Marshal(v)
		if err != nil {
			return nil, err
		}
		definition = string(data)
	}
	if s.snap.CurrentModel() != m {
		return nil, ErrConflict
	}
	var result sql.Result
	if !stored[v.ID] {
		result, err = s.db.ExecContext(ctx, `INSERT INTO scene_view (tenant_id,org_id,base_digest,view_id,revision,definition)
		VALUES(?,?,?,?,?,?) ON CONFLICT(tenant_id,org_id,base_digest,view_id) DO NOTHING`, scope.Tenant, scope.Org, c.Base, v.ID, v.Revision, definition)
	} else {
		result, err = s.db.ExecContext(ctx, `UPDATE scene_view SET revision=?,definition=? WHERE tenant_id=? AND org_id=? AND base_digest=? AND view_id=? AND revision=?`, v.Revision, definition, scope.Tenant, scope.Org, c.Base, v.ID, in.Revision)
	}
	if err != nil {
		return nil, err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if n != 1 {
		return nil, ErrConflict
	}
	resultCatalog, err := s.Read(ctx, scope, true)
	if err != nil {
		return nil, err
	}
	if resultCatalog.Base != in.Base {
		return nil, ErrConflict
	}
	resultCatalog.ChangedID = v.ID
	return resultCatalog, nil
}
