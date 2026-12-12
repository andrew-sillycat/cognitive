// Package groups organizes semantic definitions without changing their ownership,
// authorization, or release. One flat group can contain several asset kinds.
package groups

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"dintal.io/ontology/store/sqlutil"
	"github.com/google/uuid"
)

var (
	ErrNotFound  = errors.New("group not found")
	ErrConflict  = errors.New("group changed; reload before saving")
	ErrForbidden = errors.New("group maintenance permission required")
	ErrInvalid   = errors.New("invalid group")
)

type AssetRef struct {
	Kind    string `json:"kind"`
	ID      string `json:"id"`
	Version string `json:"version,omitempty"`
}

func (a AssetRef) Valid() bool {
	switch a.Kind {
	case "terminology", "value_type", "object_type", "logic", "link_type", "action_type", "function":
	default:
		return false
	}
	return strings.TrimSpace(a.ID) != "" && utf8.RuneCountInString(a.ID) <= 192 && utf8.RuneCountInString(a.Version) <= 80
}

type Group struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Owner       string         `json:"owner"`
	Revision    int64          `json:"revision"`
	UpdatedAt   string         `json:"updated_at"`
	Members     []AssetRef     `json:"members"`
	Counts      map[string]int `json:"counts"`
}

// Changes replace only the supplied field; a metadata save cannot erase members.
type Change struct {
	Name        *string     `json:"name,omitempty"`
	Description *string     `json:"description,omitempty"`
	Members     *[]AssetRef `json:"members,omitempty"`
	Revision    int64       `json:"revision"`
}
type Actor struct {
	ID    string
	Admin bool
}
type Service struct{ db *sqlutil.DB }

// NewService uses portable SQL for SQLite and PostgreSQL. No synthetic groups or
// category-derived memberships are inserted during server startup.
func NewService(ctx context.Context, db *sql.DB) (*Service, error) {
	for _, ddl := range []string{
		`CREATE TABLE IF NOT EXISTS ontology_group (namespace VARCHAR(64) NOT NULL, id VARCHAR(80) NOT NULL, name VARCHAR(192) NOT NULL, name_key VARCHAR(192) NOT NULL, description TEXT NOT NULL, owner VARCHAR(192) NOT NULL, revision BIGINT NOT NULL, updated_at VARCHAR(40) NOT NULL, PRIMARY KEY(namespace,id), UNIQUE(namespace,name_key))`,
		`CREATE TABLE IF NOT EXISTS ontology_group_member (namespace VARCHAR(64) NOT NULL, group_id VARCHAR(80) NOT NULL, asset_kind VARCHAR(32) NOT NULL, asset_id VARCHAR(192) NOT NULL, asset_version VARCHAR(80) NOT NULL, PRIMARY KEY(namespace,group_id,asset_kind,asset_id,asset_version))`,
	} {
		if _, err := db.ExecContext(ctx, ddl); err != nil {
			return nil, fmt.Errorf("groups schema: %w", err)
		}
	}
	return &Service{db: sqlutil.Wrap(db)}, nil
}
func (s *Service) List(ctx context.Context, ns string) ([]Group, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,name,description,owner,revision,updated_at FROM ontology_group WHERE namespace=? ORDER BY name_key,id`, ns)
	if err != nil {
		return nil, err
	}
	list := []Group{}
	for rows.Next() {
		var g Group
		if err = rows.Scan(&g.ID, &g.Name, &g.Description, &g.Owner, &g.Revision, &g.UpdatedAt); err != nil {
			rows.Close()
			return nil, err
		}
		g.Members = []AssetRef{}
		g.Counts = map[string]int{}
		list = append(list, g)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, err
	}
	// Close the group cursor before reading members, including single-connection SQLite.
	members, err := s.db.QueryContext(ctx, `SELECT group_id,asset_kind,asset_id,asset_version FROM ontology_group_member WHERE namespace=? ORDER BY group_id,asset_kind,asset_id,asset_version`, ns)
	if err != nil {
		return nil, err
	}
	defer members.Close()
	byID := map[string]*Group{}
	for i := range list {
		byID[list[i].ID] = &list[i]
	}
	for members.Next() {
		var id string
		var ref AssetRef
		if err = members.Scan(&id, &ref.Kind, &ref.ID, &ref.Version); err != nil {
			return nil, err
		}
		if g := byID[id]; g != nil {
			g.Members = append(g.Members, ref)
			g.Counts[ref.Kind]++
		}
	}
	return list, members.Err()
}
func (s *Service) Get(ctx context.Context, ns, id string) (*Group, error) {
	list, err := s.List(ctx, ns)
	if err != nil {
		return nil, err
	}
	for i := range list {
		if list[i].ID == id {
			return &list[i], nil
		}
	}
	return nil, ErrNotFound
}
func validate(name, description string, members []AssetRef) error {
	if strings.TrimSpace(name) == "" || utf8.RuneCountInString(name) > 192 || utf8.RuneCountInString(description) > 2000 || len(members) > 5000 {
		return ErrInvalid
	}
	for _, ref := range members {
		if !ref.Valid() {
			return fmt.Errorf("%w: invalid asset reference", ErrInvalid)
		}
	}
	return nil
}
func (s *Service) Create(ctx context.Context, ns string, actor Actor, change Change) (*Group, error) {
	if actor.ID == "" || change.Name == nil {
		return nil, ErrInvalid
	}
	name := strings.TrimSpace(*change.Name)
	description := ""
	if change.Description != nil {
		description = *change.Description
	}
	members := []AssetRef{}
	if change.Members != nil {
		members = *change.Members
	}
	if err := validate(name, description, members); err != nil {
		return nil, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	id := "grp-" + uuid.NewString()
	at := time.Now().UTC().Format(time.RFC3339Nano)
	_, err = tx.ExecContext(ctx, `INSERT INTO ontology_group(namespace,id,name,name_key,description,owner,revision,updated_at) VALUES(?,?,?,?,?,?,1,?)`, ns, id, name, strings.ToLower(name), description, actor.ID, at)
	if err != nil {
		return nil, fmt.Errorf("%w: group name already exists or insert failed: %v", ErrConflict, err)
	}
	if err = replaceMembers(ctx, tx, ns, id, members); err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return s.Get(ctx, ns, id)
}
func (s *Service) Update(ctx context.Context, ns, id string, actor Actor, change Change) (*Group, error) {
	current, err := s.Get(ctx, ns, id)
	if err != nil {
		return nil, err
	}
	if !actor.Admin && current.Owner != actor.ID {
		return nil, ErrForbidden
	}
	if change.Revision < 1 || current.Revision != change.Revision {
		return nil, ErrConflict
	}
	name, description, members := current.Name, current.Description, current.Members
	if change.Name != nil {
		name = strings.TrimSpace(*change.Name)
	}
	if change.Description != nil {
		description = *change.Description
	}
	if change.Members != nil {
		members = *change.Members
	}
	if err = validate(name, description, members); err != nil {
		return nil, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, `UPDATE ontology_group SET name=?,name_key=?,description=?,revision=revision+1,updated_at=? WHERE namespace=? AND id=? AND revision=?`, name, strings.ToLower(name), description, time.Now().UTC().Format(time.RFC3339Nano), ns, id, change.Revision)
	if err != nil {
		return nil, fmt.Errorf("%w: name conflict or update failed: %v", ErrConflict, err)
	}
	n, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if n != 1 {
		return nil, ErrConflict
	}
	if change.Members != nil {
		if err = replaceMembers(ctx, tx, ns, id, members); err != nil {
			return nil, err
		}
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return s.Get(ctx, ns, id)
}
func (s *Service) Delete(ctx context.Context, ns, id string, actor Actor, revision int64) error {
	g, err := s.Get(ctx, ns, id)
	if err != nil {
		return err
	}
	if !actor.Admin && g.Owner != actor.ID {
		return ErrForbidden
	}
	if revision < 1 {
		return ErrConflict
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, `DELETE FROM ontology_group WHERE namespace=? AND id=? AND revision=?`, ns, id, revision)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return ErrConflict
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM ontology_group_member WHERE namespace=? AND group_id=?`, ns, id); err != nil {
		return err
	}
	return tx.Commit()
}
func replaceMembers(ctx context.Context, tx *sqlutil.Tx, ns, id string, members []AssetRef) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM ontology_group_member WHERE namespace=? AND group_id=?`, ns, id); err != nil {
		return err
	}
	seen := map[AssetRef]bool{}
	for _, ref := range members {
		if seen[ref] {
			continue
		}
		seen[ref] = true
		if _, err := tx.ExecContext(ctx, `INSERT INTO ontology_group_member(namespace,group_id,asset_kind,asset_id,asset_version) VALUES(?,?,?,?,?)`, ns, id, ref.Kind, ref.ID, ref.Version); err != nil {
			return err
		}
	}
	return nil
}

// Matches supports OR across groups and never grants access to the matched asset.
func Matches(list []Group, selected []string, ref AssetRef) bool {
	if len(selected) == 0 {
		return true
	}
	membership := false
	match := false
	for _, g := range list {
		for _, m := range g.Members {
			// Snapshot types may reference a stable identity or pin the active
			// model version. Value Types always use an exact version.
			if m.Kind == ref.Kind && m.ID == ref.ID && (m.Version == ref.Version || (m.Version == "" && ref.Kind != "value_type")) {
				membership = true
				for _, id := range selected {
					if id == g.ID {
						match = true
					}
				}
			}
		}
	}
	for _, id := range selected {
		if id == "ungrouped" && !membership {
			return true
		}
	}
	return match
}

// MembershipChange is one group checkbox in an asset's membership editor.
type MembershipChange struct {
	ID       string `json:"id"`
	Revision int64  `json:"revision"`
	Selected bool   `json:"selected"`
}

// SetMembership applies every changed checkbox in one transaction. A conflict or
// forbidden group rolls the whole operation back; unrelated assets stay intact.
func (s *Service) SetMembership(ctx context.Context, ns string, actor Actor, ref AssetRef, changes []MembershipChange) error {
	if !ref.Valid() || len(changes) > 5000 {
		return ErrInvalid
	}
	list, err := s.List(ctx, ns)
	if err != nil {
		return err
	}
	byID := map[string]Group{}
	for _, g := range list {
		byID[g.ID] = g
	}
	seen := map[string]bool{}
	for _, change := range changes {
		g, ok := byID[change.ID]
		if !ok {
			return ErrNotFound
		}
		if seen[change.ID] {
			return ErrInvalid
		}
		seen[change.ID] = true
		if !actor.Admin && g.Owner != actor.ID {
			return ErrForbidden
		}
		if change.Revision < 1 || g.Revision != change.Revision {
			return ErrConflict
		}
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, change := range changes {
		result, err := tx.ExecContext(ctx, `UPDATE ontology_group SET revision=revision+1,updated_at=? WHERE namespace=? AND id=? AND revision=?`, time.Now().UTC().Format(time.RFC3339Nano), ns, change.ID, change.Revision)
		if err != nil {
			return err
		}
		n, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if n != 1 {
			return ErrConflict
		}
		if _, err = tx.ExecContext(ctx, `DELETE FROM ontology_group_member WHERE namespace=? AND group_id=? AND asset_kind=? AND asset_id=? AND asset_version=?`, ns, change.ID, ref.Kind, ref.ID, ref.Version); err != nil {
			return err
		}
		if change.Selected {
			if _, err = tx.ExecContext(ctx, `INSERT INTO ontology_group_member(namespace,group_id,asset_kind,asset_id,asset_version) VALUES(?,?,?,?,?)`, ns, change.ID, ref.Kind, ref.ID, ref.Version); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}
