// Package sceneview stores independent scene layouts for the active model.
// Both record rendering and AIP use the same published field projection.
package sceneview

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"gopkg.in/yaml.v3"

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
	Tenant string
	Org    string
}

type View struct {
	ID                string   `json:"id"`
	Name              string   `json:"name"`
	Entity            string   `json:"entity"`
	Fields            []string `json:"fields"`
	Revision          int      `json:"revision"`
	PublishedRevision int      `json:"published_revision"`
	PublishedFields   []string `json:"published_fields"`
	PublishedName     string   `json:"published_name"`
}

type Catalog struct {
	sample    bool
	Base      string   `json:"base"`
	Domain    string   `json:"domain"`
	Version   string   `json:"version"`
	Entities  []Entity `json:"entities"`
	Views     []View   `json:"views"`
	ChangedID string   `json:"changed_id,omitempty"`
}

type Change struct {
	Base     string   `json:"base"`
	Action   string   `json:"action"`
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Entity   string   `json:"entity"`
	Fields   []string `json:"fields"`
	Revision int      `json:"revision"`
}

type Service struct {
	db   *sqlutil.DB
	snap snapshot.Provider
}

func New(ctx context.Context, db *sql.DB, dialect string, snap snapshot.Provider) (*Service, error) {
	if db == nil || snap == nil || (dialect != "sqlite" && dialect != "postgres") {
		return nil, errors.New("scene views require a model provider and sqlite/postgres store")
	}
	_, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS scene_view (
		tenant_id TEXT NOT NULL, org_id TEXT NOT NULL, base_digest TEXT NOT NULL,
		view_id TEXT NOT NULL, revision BIGINT NOT NULL, definition TEXT NOT NULL,
		PRIMARY KEY(tenant_id,org_id,base_digest,view_id)
	)`)
	if err != nil {
		return nil, err
	}
	return &Service{db: sqlutil.WrapWithDialect(db, dialect), snap: snap}, nil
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
	raw, err := yaml.Marshal(m)
	if err != nil {
		return nil, nil, err
	}
	c := &Catalog{Base: fmt.Sprintf("%x", sha256.Sum256(raw)), Domain: m.Domain, Version: m.Version, Entities: entities(m), Views: []View{}}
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
		c.Views = append(c.Views, v)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	c.sample = isSampleModel(m)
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
	c, _, err := s.load(ctx, scope, s.snap.CurrentModel())
	if err != nil {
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
		if err := c.validate(v); err != nil {
			return nil, err
		}
		if in.Action == "publish" {
			v.PublishedRevision, v.PublishedFields, v.PublishedName = v.Revision, v.Fields, v.Name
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
