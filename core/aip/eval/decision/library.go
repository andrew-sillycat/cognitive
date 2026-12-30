package decision

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"dintal.io/harvest/foundry/functions"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
)

// Library stores development assets separately from business data and releases.
type Library struct {
	db *sqlutil.DB
}

func NewLibrary(ctx context.Context, db *sql.DB) (*Library, error) {
	_, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS evaluation_revision (
		namespace VARCHAR(64) NOT NULL, kind VARCHAR(16) NOT NULL, id VARCHAR(64) NOT NULL,
		revision BIGINT NOT NULL, metadata TEXT NOT NULL, payload TEXT NOT NULL,
		PRIMARY KEY(namespace,kind,id,revision))`)
	if err != nil {
		return nil, err
	}
	return &Library{db: sqlutil.Wrap(db)}, nil
}

type Ref struct {
	ID       string `json:"id"`
	Revision int64  `json:"revision"`
}

type Asset struct {
	Ref
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

type Dataset struct {
	Asset
	Origin    string                   `json:"origin"`
	Tier      string                   `json:"tier,omitempty"`
	Template  *Subject                 `json:"template,omitempty"`
	Cases     []functions.UnitTestCase `json:"cases"`
	CaseSpecs map[string]CaseSpec      `json:"case_specs,omitempty"`
}

type Metadata struct {
	Asset
	Kind              string    `json:"kind"`
	Origin            string    `json:"origin"`
	Tier              string    `json:"tier,omitempty"`
	Count             int       `json:"count"`
	Actor             string    `json:"actor"`
	UpdatedAt         time.Time `json:"updated_at"`
	Archived          bool      `json:"archived"`
	Subject           *Subject  `json:"subject,omitempty"`
	Dataset           *Ref      `json:"dataset,omitempty"`
	DatasetName       string    `json:"dataset_name,omitempty"`
	Plan              *Ref      `json:"plan,omitempty"`
	Verdict           string    `json:"verdict,omitempty"`
	Passed            int       `json:"passed"`
	RedlineViolations int       `json:"redline_violations,omitempty"`
	CriteriaCount     int       `json:"criteria_count,omitempty"`
}

type Record struct {
	Metadata
	Template  *Subject                 `json:"template,omitempty"`
	Cases     []functions.UnitTestCase `json:"cases,omitempty"`
	CaseSpecs map[string]CaseSpec      `json:"case_specs,omitempty"`
	Criteria  []Criterion              `json:"criteria,omitempty"`
	Evaluator *EvaluatorSpec           `json:"evaluator,omitempty"`
	Review    *ReviewDetail            `json:"review,omitempty"`
	Binding   string                   `json:"binding,omitempty"`
	Report    *Report                  `json:"report,omitempty"`
}

func (l *Library) List(ctx context.Context, ns string) ([]Metadata, error) {
	rows, err := l.db.QueryContext(ctx, `SELECT metadata FROM evaluation_revision a
		WHERE a.namespace=? AND NOT EXISTS (SELECT 1 FROM evaluation_revision b
		WHERE b.namespace=a.namespace AND b.kind=a.kind AND b.id=a.id AND b.revision>a.revision)`, ns)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Metadata{}
	for rows.Next() {
		var raw string
		var item Metadata
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(raw), &item); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (l *Library) Get(ctx context.Context, ns, kind string, ref Ref) (*Record, error) {
	query := `SELECT payload FROM evaluation_revision WHERE namespace=? AND kind=? AND id=?`
	args := []any{ns, kind, ref.ID}
	if ref.Revision != 0 {
		query += ` AND revision=?`
		args = append(args, ref.Revision)
	}
	var raw string
	if err := l.db.QueryRowContext(ctx, query+` ORDER BY revision DESC LIMIT 1`, args...).Scan(&raw); err != nil {
		return nil, err
	}
	var result Record
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&result); err != nil {
		return nil, err
	}
	return &result, nil
}

func invalid(message string) error { return fmt.Errorf("%w: %s", functions.ErrInvalid, message) }

var stale = fmt.Errorf("%w: 版本已变更，请重新加载", functions.ErrConflict)

func (l *Library) current(ctx context.Context, ns, kind string, ref Ref) (*Record, error) {
	r, err := l.Get(ctx, ns, kind, Ref{ID: ref.ID})
	if err != nil {
		return nil, err
	}
	if ref.Revision != r.Revision {
		return nil, stale
	}
	return r, nil
}

func (l *Library) save(ctx context.Context, ns, actor string, record Record) (*Record, error) {
	record.Name = strings.TrimSpace(record.Name)
	if record.Name == "" || len(record.Name) > 256 || len(record.Description) > 2048 {
		return nil, invalid("名称不能为空或超过 256 字节，说明最多 2048 字节")
	}
	if record.ID == "" {
		if record.Revision != 0 {
			return nil, invalid("新建时不能指定修订号")
		}
		record.ID = rand.Text()
	} else {
		prev, err := l.current(ctx, ns, record.Kind, record.Ref)
		if err != nil {
			return nil, err
		}
		if prev.Archived {
			return nil, invalid("请先恢复已归档的项目")
		}
	}
	return l.append(ctx, ns, actor, record)
}

func (l *Library) append(ctx context.Context, ns, actor string, r Record) (*Record, error) {
	r.Revision++
	r.Actor, r.UpdatedAt = actor, time.Now().UTC()
	meta, err := json.Marshal(r.Metadata)
	if err != nil {
		return nil, err
	}
	raw, err := json.Marshal(r)
	if err != nil {
		return nil, err
	}
	// The revision key also arbitrates concurrent edits based on the same version.
	result, err := l.db.ExecContext(ctx, `INSERT INTO evaluation_revision
		(namespace,kind,id,revision,metadata,payload) VALUES (?,?,?,?,?,?) ON CONFLICT DO NOTHING`,
		ns, r.Kind, r.ID, r.Revision, string(meta), string(raw))
	if err != nil {
		return nil, err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if n != 1 {
		return nil, stale
	}
	return &r, nil
}

func (l *Library) Archive(ctx context.Context, ns, actor, kind string, ref Ref, archived bool) (*Record, error) {
	if kind != "datasets" && kind != "plans" && kind != "evaluators" {
		return nil, invalid("该记录不允许归档")
	}
	prev, err := l.current(ctx, ns, kind, ref)
	if err != nil {
		return nil, err
	}
	if prev.Archived == archived {
		return prev, nil
	}
	prev.Archived = archived
	return l.append(ctx, ns, actor, *prev)
}

func (l *Library) SaveDataset(ctx context.Context, ns, actor string, fs *functions.Service, d Dataset) (*Record, error) {
	switch d.Origin {
	case "manual", "example", "unit_tests", "json":
	default:
		return nil, invalid("请声明样本来源")
	}
	tier, err := normalizeTier(d.Tier)
	if err != nil {
		return nil, err
	}
	if err := checkCases(d.Cases); err != nil {
		return nil, err
	}
	if err := validateCaseSpecs(d.Cases, d.CaseSpecs); err != nil {
		return nil, err
	}
	for _, c := range d.Cases {
		if c.Inputs == nil || len(c.Expected) == 0 {
			return nil, invalid(c.ID + " 缺少输入或预期结果")
		}
		for _, values := range []map[string]any{c.Inputs, c.Expected} {
			for key, v := range values {
				if strings.TrimSpace(key) == "" {
					return nil, invalid(c.ID + " 字段名不能为空")
				}
				switch v.(type) {
				case string, bool, json.Number, int, int64, float64:
				default:
					return nil, invalid(c.ID + " 仅支持标量字段")
				}
			}
		}
	}
	if d.Template != nil {
		if d.Template.Baseline != nil {
			return nil, invalid("字段模板只能指定一个版本")
		}
		def, _, err := d.Template.Resolve(ctx, ns, fs)
		if err != nil {
			return nil, err
		}
		if !Eligible(ctx, *def) {
			return nil, invalid("该函数不能用作评测字段模板")
		}
		if err := validateSamples(ctx, ns, def, d.Cases); err != nil {
			return nil, err
		}
	}
	return l.save(ctx, ns, actor, Record{
		Metadata:  Metadata{Asset: d.Asset, Kind: "datasets", Count: len(d.Cases), Origin: d.Origin, Tier: tier},
		Template:  d.Template,
		Cases:     d.Cases,
		CaseSpecs: d.CaseSpecs,
	})
}
