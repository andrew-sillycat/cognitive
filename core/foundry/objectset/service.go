// Package objectset stores versioned definitions, never the result or the creator's permissions.
package objectset

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"unicode/utf8"

	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/oag"
	"github.com/andrew-sillycat/cognitive/core/ontology/query"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
	"github.com/google/uuid"
)

var ErrConflict = errors.New("对象集已变更，请刷新后重试")

type Scope struct{ Tenant, Org, User, DataTenant string }

func (s Scope) valid() bool {
	return s.Tenant != "" && s.Org != "" && s.User != "" && s.DataTenant != "" && (s.Tenant == s.DataTenant || strings.HasPrefix(s.Tenant, "local-demo:"))
}

type Service struct {
	db   *sqlutil.DB
	snap snapshot.Provider
}

func New(ctx context.Context, db *sql.DB, snap snapshot.Provider) (*Service, error) {
	s := &Service{sqlutil.Wrap(db), snap}
	_, err := s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS object_set_versions (
 tenant TEXT NOT NULL,org TEXT NOT NULL,domain TEXT NOT NULL,set_id TEXT NOT NULL,revision INTEGER NOT NULL,owner_id TEXT NOT NULL,shared BOOLEAN NOT NULL,archived BOOLEAN NOT NULL,body TEXT NOT NULL,PRIMARY KEY(tenant,org,domain,set_id,revision))`)
	return s, err
}

type Asset struct {
	ID           string          `json:"id"`
	Revision     int             `json:"revision"`
	Name         string          `json:"name"`
	Shared       bool            `json:"shared"`
	Mine         bool            `json:"mine"`
	Definition   query.ObjectSet `json:"definition"`
	Output       string          `json:"output"`
	ModelVersion string          `json:"modelVersion"`
}

func (s *Service) Reader(scope Scope) query.Executor {
	if !scope.valid() {
		return query.Executor{}
	}
	return oag.ObjectSets(s.db, scope.DataTenant, s.snap.CurrentModel())
}

// Access to history requires both current access and access to that revision.
func (s *Service) List(ctx context.Context, scope Scope, id string) ([]Asset, error) {
	return s.list(ctx, s.db, scope, id)
}
func (s *Service) list(ctx context.Context, db query.SQLReader, scope Scope, id string) ([]Asset, error) {
	if !scope.valid() {
		return nil, query.ErrInvalid
	}
	m := s.snap.CurrentModel()
	if m == nil {
		return nil, query.ErrInvalid
	}
	sqlText := `WITH versions AS (
 SELECT *,MAX(revision) OVER(PARTITION BY set_id) AS latest
 FROM object_set_versions WHERE tenant=? AND org=? AND domain=?`
	args := []any{scope.Tenant, scope.Org, m.Domain}
	if id != "" {
		sqlText += " AND set_id=?"
		args = append(args, id)
	}
	sqlText += `) SELECT v.body,v.owner_id FROM versions v JOIN versions head
 ON head.set_id=v.set_id AND head.revision=v.latest
 WHERE NOT head.archived AND (head.owner_id=? OR (head.shared AND v.shared))`
	args = append(args, scope.User)
	if id == "" {
		sqlText += " AND v.revision=v.latest"
	}
	rows, err := db.QueryContext(ctx, sqlText+" ORDER BY v.set_id,v.revision DESC", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Asset{}
	for rows.Next() {
		var a Asset
		var body, owner string
		if err = rows.Scan(&body, &owner); err != nil {
			return nil, err
		}
		if err = json.Unmarshal([]byte(body), &a); err != nil {
			return nil, err
		}
		a.Mine = owner == scope.User
		out = append(out, a)
	}
	return out, rows.Err()
}
func (s *Service) Resolve(ctx context.Context, scope Scope, id string, revision int) (Asset, error) {
	return s.ResolveIn(ctx, s.db, scope, id, revision)
}

// ResolveIn checks both current access and the pinned revision in the same snapshot as membership.
func (s *Service) ResolveIn(ctx context.Context, db query.SQLReader, scope Scope, id string, revision int) (Asset, error) {
	if id == "" || revision < 1 {
		return Asset{}, query.ErrInvalid
	}
	list, err := s.list(ctx, db, scope, id)
	if err != nil {
		return Asset{}, err
	}
	for _, a := range list {
		if a.Revision == revision {
			return a, nil
		}
	}
	return Asset{}, sql.ErrNoRows
}
func (s *Service) Save(ctx context.Context, scope Scope, a Asset, archive bool) (Asset, error) {
	if !scope.valid() {
		return Asset{}, query.ErrInvalid
	}
	m := s.snap.CurrentModel()
	if m == nil {
		return Asset{}, query.ErrInvalid
	}
	if a.ID == "" {
		if a.Revision != 0 || archive {
			return Asset{}, query.ErrInvalid
		}
		a.ID = uuid.NewString()
	} else {
		versions, err := s.List(ctx, scope, a.ID)
		if err != nil {
			return Asset{}, err
		}
		if len(versions) == 0 || !versions[0].Mine {
			return Asset{}, sql.ErrNoRows
		}
		if a.Revision != versions[0].Revision {
			return Asset{}, ErrConflict
		}
		if archive {
			a = versions[0]
		}
	}
	a.Name = strings.TrimSpace(a.Name)
	if a.Name == "" || utf8.RuneCountInString(a.Name) > 64 {
		return Asset{}, query.ErrInvalid
	}
	if !archive {
		a.Definition.Limit = 1
		a.Definition.Offset = 0
		result, err := oag.ObjectSets(s.db, scope.DataTenant, m).Execute(ctx, &a.Definition)
		if err != nil {
			return Asset{}, err
		}
		a.Output = result.EntityType
		a.ModelVersion = m.Version
		a.Definition.Limit = 0
	}
	a.Revision++
	a.Mine = true
	body, err := json.Marshal(a)
	if err != nil {
		return Asset{}, err
	}
	r, err := s.db.ExecContext(ctx, `INSERT INTO object_set_versions (tenant,org,domain,set_id,revision,owner_id,shared,archived,body) VALUES (?,?,?,?,?,?,?,?,?) ON CONFLICT DO NOTHING`, scope.Tenant, scope.Org, m.Domain, a.ID, a.Revision, scope.User, a.Shared, archive, string(body))
	if err != nil {
		return Asset{}, err
	}
	if n, err := r.RowsAffected(); err != nil || n != 1 {
		return Asset{}, ErrConflict
	}
	return a, nil
}
