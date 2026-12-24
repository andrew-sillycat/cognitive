package logicassets

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
)

var versionPattern = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+(?:-[A-Za-z0-9.-]+)?$`)

// Version is an immutable saved snapshot, not an authorization or readiness claim.
type Version struct {
	Draft
	Version   string `json:"version"`
	CreatedAt string `json:"created_at"`
	CreatedBy string `json:"created_by"`
}

// SaveVersion snapshots exactly the revision the user reviewed, in one statement.
// Subsequent draft edits cannot alter the snapshot. A duplicate version is never replaced.
func (s *Store) SaveVersion(ctx context.Context, space, id, actor, version string, revision int64) (*Version, error) {
	if revision < 1 || len(version) > 80 || !versionPattern.MatchString(version) {
		return nil, fmt.Errorf("%w: version and saved draft revision required", ErrInvalid)
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	result, err := s.db.ExecContext(ctx, `INSERT INTO ontology_logic_version(space_id,id,version,payload,created_at,created_by)
		SELECT space_id,id,?,payload,?,? FROM ontology_logic_draft
		WHERE space_id=? AND id=? AND revision=? AND NOT EXISTS
		(SELECT 1 FROM ontology_logic_version WHERE space_id=? AND id=? AND version=?)`, version, now, actor, space, id, revision, space, id, version)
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
	return s.GetVersion(ctx, space, id, version)
}

func (s *Reader) GetVersion(ctx context.Context, space, id, version string) (*Version, error) {
	var raw string
	v := Version{Version: version}
	if err := s.db.QueryRowContext(ctx, `SELECT payload,created_at,created_by FROM ontology_logic_version WHERE space_id=? AND id=? AND version=?`, space, id, version).Scan(&raw, &v.CreatedAt, &v.CreatedBy); err != nil {
		return nil, err
	}
	if err := json.Unmarshal([]byte(raw), &v.Draft); err != nil {
		return nil, err
	}
	return &v, nil
}

func (s *Store) ListVersions(ctx context.Context, space, id string) ([]Version, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT version,payload,created_at,created_by FROM ontology_logic_version WHERE space_id=? AND id=? ORDER BY created_at DESC,version`, space, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Version{}
	for rows.Next() {
		var raw string
		var v Version
		if err := rows.Scan(&v.Version, &raw, &v.CreatedAt, &v.CreatedBy); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(raw), &v.Draft); err != nil {
			return nil, err
		}
		items = append(items, v)
	}
	return items, rows.Err()
}

type Change struct {
	Path      string `json:"path"`
	Operation string `json:"operation"`
	Before    any    `json:"before"`
	After     any    `json:"after"`
}

// Compare uses JSON Pointer paths and preserves numeric precision. Audit timestamps
// and draft revision counters are intentionally excluded from content comparisons.
func Compare(before, after Definition) ([]Change, error) {
	decode := func(d Definition) (any, error) {
		raw, err := json.Marshal(d)
		if err != nil {
			return nil, err
		}
		decoder := json.NewDecoder(strings.NewReader(string(raw)))
		decoder.UseNumber()
		var value any
		err = decoder.Decode(&value)
		return value, err
	}
	a, err := decode(before)
	if err != nil {
		return nil, err
	}
	b, err := decode(after)
	if err != nil {
		return nil, err
	}
	changes := []Change{}
	var walk func(string, any, any, bool, bool)
	walk = func(path string, a, b any, hasA, hasB bool) {
		if !hasA {
			changes = append(changes, Change{path, "add", nil, b})
			return
		}
		if !hasB {
			changes = append(changes, Change{path, "remove", a, nil})
			return
		}
		am, aok := a.(map[string]any)
		bm, bok := b.(map[string]any)
		if aok && bok {
			keys := map[string]bool{}
			for key := range am {
				keys[key] = true
			}
			for key := range bm {
				keys[key] = true
			}
			ordered := make([]string, 0, len(keys))
			for key := range keys {
				ordered = append(ordered, key)
			}
			sort.Strings(ordered)
			for _, key := range ordered {
				av, ax := am[key]
				bv, bx := bm[key]
				walk(path+"/"+strings.ReplaceAll(strings.ReplaceAll(key, "~", "~0"), "/", "~1"), av, bv, ax, bx)
			}
			return
		}
		aa, aok := a.([]any)
		ba, bok := b.([]any)
		if aok && bok {
			for i := 0; i < len(aa) || i < len(ba); i++ {
				var av, bv any
				if i < len(aa) {
					av = aa[i]
				}
				if i < len(ba) {
					bv = ba[i]
				}
				walk(fmt.Sprintf("%s/%d", path, i), av, bv, i < len(aa), i < len(ba))
			}
			return
		}
		ar, _ := json.Marshal(a)
		br, _ := json.Marshal(b)
		if string(ar) != string(br) {
			changes = append(changes, Change{path, "replace", a, b})
		}
	}
	walk("", a, b, true, true)
	return changes, nil
}
