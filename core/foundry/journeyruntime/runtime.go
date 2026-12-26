// Package journeyruntime stores goal cursors and append-only activation history.
// Only authoritative inputs enter the reducer. A runner result is never an event.
package journeyruntime

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
)

var (
	ErrStale     = errors.New("stale")
	ErrDuplicate = errors.New("duplicate")
	ErrDenied    = errors.New("access_denied")
)

type Instance struct {
	ID         string `json:"id"`
	Tenant     string `json:"tenant_id"`
	Definition string `json:"definition_id"`
	Release    string `json:"definition_release"`
	// Keep the original Go names for the tracked object and subject references.
	Case       string `json:"tracked_object_ref"`
	Asset      string `json:"subject_ref"`
	Key        string `json:"concurrency_key"`
	Stage      string `json:"stage_ref"`
	Status     string `json:"status"`
	Waiting    string `json:"waiting_for,omitempty"`
	Cursor     int64  `json:"event_cursor"`
	Revision   int64  `json:"revision"`
	OutcomeRef string `json:"outcome_ref,omitempty"`
}
type Event struct {
	Key    string `json:"dedup_key"`
	Cursor int64  `json:"cursor"`
	Actor  string `json:"actor"`
	Source string `json:"source"`
}
type Package struct {
	Instance      Instance               `json:"instance"`
	Goal          string                 `json:"goal"`
	Tools         []string               `json:"tools"`
	Skills        []string               `json:"skills"`
	Pins          map[string]string      `json:"pins"`
	Scope         schema.JourneyOAGScope `json:"oag_scope"`
	StateDigest   string                 `json:"state_snapshot_digest"`
	ReleaseDigest string                 `json:"release_digest"`
	PackageDigest string                 `json:"package_digest"`
}
type Activation struct {
	ID         string    `json:"id"`
	ProposalID string    `json:"proposal_id,omitempty"`
	Event      Event     `json:"event"`
	At         time.Time `json:"at"`
	Package    Package   `json:"package"`
	Result     *Result   `json:"result,omitempty"`
}
type Result struct {
	Kind          string     `json:"result_kind"`
	Supporting    []string   `json:"supporting_evidence_refs"`
	Counter       []string   `json:"counter_evidence_refs"`
	Uncertainties []string   `json:"uncertainties"`
	Proposals     []Proposal `json:"action_proposals"`
	Trace         []string   `json:"trace_refs"`
}
type Proposal struct {
	Action     string         `json:"action_id"`
	Target     string         `json:"target_id"`
	Parameters map[string]any `json:"parameters"`
	Rule       string         `json:"rule"`
	Guard      string         `json:"guard"`
}
type Receipt struct {
	ProposalID string         `json:"proposal_id"`
	LogID      string         `json:"log_id"`
	Approver   string         `json:"approver"`
	Command    string         `json:"command_id"`
	Version    int64          `json:"instance_rev"`
	Readback   map[string]any `json:"readback"`
}
type Outcome struct {
	ID                string    `json:"id"`
	Status            string    `json:"status"`
	ReleaseDigest     string    `json:"release_digest"`
	Activation        string    `json:"activation_id"`
	DefinitionRelease string    `json:"definition_release"`
	PackageDigest     string    `json:"package_digest"`
	Receipt           Receipt   `json:"receipt"`
	At                time.Time `json:"at"`
}

func Digest(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("sha256:%x", sha256.Sum256(b))
}

type Store struct{ db *sqlutil.DB }

func New(ctx context.Context, db *sql.DB) (*Store, error) {
	if db == nil {
		return nil, ErrDenied
	}
	s := &Store{sqlutil.Wrap(db)}
	for _, q := range []string{
		`CREATE TABLE IF NOT EXISTS journey_instance(tenant_id TEXT NOT NULL,id TEXT NOT NULL,definition_id TEXT NOT NULL,tracked_object_ref TEXT NOT NULL,concurrency_key TEXT NOT NULL,revision BIGINT NOT NULL,terminal INTEGER NOT NULL,payload TEXT NOT NULL,PRIMARY KEY(tenant_id,id))`,
		`CREATE UNIQUE INDEX IF NOT EXISTS journey_live ON journey_instance(tenant_id,definition_id,tracked_object_ref,concurrency_key) WHERE terminal=0`,
		`CREATE TABLE IF NOT EXISTS journey_activation(tenant_id TEXT NOT NULL,id TEXT NOT NULL,instance_id TEXT NOT NULL,dedup_key TEXT NOT NULL,revision BIGINT NOT NULL,payload TEXT NOT NULL,PRIMARY KEY(tenant_id,id),UNIQUE(tenant_id,instance_id,dedup_key),UNIQUE(tenant_id,instance_id,revision))`,
		`CREATE TABLE IF NOT EXISTS journey_event(tenant_id TEXT NOT NULL,instance_id TEXT NOT NULL,origin TEXT NOT NULL,dedup_key TEXT NOT NULL,revision BIGINT NOT NULL,payload TEXT NOT NULL,PRIMARY KEY(tenant_id,instance_id,origin,dedup_key),UNIQUE(tenant_id,instance_id,revision))`,
		`CREATE TABLE IF NOT EXISTS journey_result(tenant_id TEXT NOT NULL,activation_id TEXT NOT NULL,payload TEXT NOT NULL,PRIMARY KEY(tenant_id,activation_id))`,
		`CREATE TABLE IF NOT EXISTS journey_proposal(tenant_id TEXT NOT NULL,proposal_id TEXT NOT NULL,activation_id TEXT NOT NULL,instance_id TEXT NOT NULL,PRIMARY KEY(tenant_id,proposal_id),UNIQUE(tenant_id,activation_id))`,
		`CREATE TABLE IF NOT EXISTS journey_outcome(tenant_id TEXT NOT NULL,instance_id TEXT NOT NULL,payload TEXT NOT NULL,PRIMARY KEY(tenant_id,instance_id))`,
	} {
		if _, err := s.db.ExecContext(ctx, q); err != nil {
			return nil, err
		}
	}
	return s, nil
}

func (s *Store) Resolve(ctx context.Context, tenant string, d schema.JourneyDef, tracked, subject string, identity map[string]string) (Instance, error) {
	var i Instance
	if d.Status != "published" || tenant == "" || tracked == "" || subject == "" || d.ID == "" || d.InitialStage == "" || len(d.ConcurrencyKey) == 0 {
		return i, ErrDenied
	}
	parts := make([]string, len(d.ConcurrencyKey))
	for n, key := range d.ConcurrencyKey {
		v := identity[key]
		if key == "" || slices.Contains(d.ConcurrencyKey[:n], key) || strings.TrimSpace(v) == "" || strings.Contains(v, ":") {
			return i, ErrDenied
		}
		parts[n] = v
	}
	i = Instance{ID: "ji_" + rand.Text(), Tenant: tenant, Definition: d.ID, Release: Digest(d), Case: tracked, Asset: subject, Key: strings.Join(parts, ":"), Stage: d.InitialStage, Status: "active", Revision: 1}
	b, err := json.Marshal(i)
	if err != nil || i.Release == "" {
		return Instance{}, ErrStale
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO journey_instance(tenant_id,id,definition_id,tracked_object_ref,concurrency_key,revision,terminal,payload) VALUES(?,?,?,?,?,1,0,?) ON CONFLICT DO NOTHING`, tenant, i.ID, d.ID, tracked, i.Key, string(b))
	if err != nil {
		return Instance{}, err
	}
	var raw string
	err = s.db.QueryRowContext(ctx, `SELECT payload FROM journey_instance WHERE tenant_id=? AND definition_id=? AND tracked_object_ref=? AND concurrency_key=? AND terminal=0`, tenant, d.ID, tracked, i.Key).Scan(&raw)
	if err != nil {
		return Instance{}, err
	}
	var current Instance
	if err = json.Unmarshal([]byte(raw), &current); err != nil || current.Release != i.Release || current.Asset != subject {
		return Instance{}, ErrStale
	}
	return current, nil
}
func (s *Store) Get(ctx context.Context, tenant, id string) (Instance, error) {
	var i Instance
	var raw string
	err := s.db.QueryRowContext(ctx, `SELECT payload FROM journey_instance WHERE tenant_id=? AND id=?`, tenant, id).Scan(&raw)
	if err != nil {
		return i, err
	}
	err = json.Unmarshal([]byte(raw), &i)
	return i, err
}
func (s *Store) List(ctx context.Context, tenant string) ([]Instance, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT payload FROM journey_instance WHERE tenant_id=? ORDER BY tracked_object_ref,id`, tenant)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Instance
	for rows.Next() {
		var raw string
		var i Instance
		if err = rows.Scan(&raw); err != nil {
			return nil, err
		}
		if err = json.Unmarshal([]byte(raw), &i); err != nil {
			return nil, err
		}
		out = append(out, i)
	}
	return out, rows.Err()
}

func advance(i *Instance, d schema.JourneyDef, f schema.ConditionEvaluationContext) error {
	i.Stage = d.InitialStage
	i.Status, i.Waiting = "active", ""
	for range d.GoalStages {
		n := slices.IndexFunc(d.GoalStages, func(st schema.JourneyGoalStage) bool { return st.ID == i.Stage })
		if n < 0 {
			return ErrStale
		}
		st := d.GoalStages[n]
		f.Stage = i.Stage
		if len(st.NextStages) == 0 {
			return nil
		}
		if len(st.NextStages) != 1 {
			return ErrStale
		}
		if schema.EvaluateCondition(st.AdvanceWhen, f) != schema.TruthTrue {
			i.Status = "waiting"
			if st.WaitFor != nil {
				i.Waiting = st.WaitFor.EventType
				if i.Waiting == "" {
					i.Waiting = st.WaitFor.Description
				}
			}
			return nil
		}
		i.Stage = st.NextStages[0]
	}
	return ErrStale
}

func cas(ctx context.Context, tx *sqlutil.Tx, i Instance, terminal int) error {
	b, err := json.Marshal(i)
	if err != nil {
		return err
	}
	res, err := tx.ExecContext(ctx, `UPDATE journey_instance SET payload=?,revision=?,terminal=? WHERE tenant_id=? AND id=? AND revision=? AND terminal=0`, string(b), i.Revision, terminal, i.Tenant, i.ID, i.Revision-1)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return ErrStale
	}
	return nil
}

func (s *Store) prepareEvent(ctx context.Context, i *Instance, e *Event) error {
	if e.Actor == "" || strings.TrimSpace(e.Key) == "" || len(e.Key) > 192 || i.OutcomeRef != "" {
		return ErrStale
	}
	// Older databases recorded deduplication keys only on activations.
	var seen bool
	err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM journey_event WHERE tenant_id=? AND instance_id=? AND origin='external' AND dedup_key=?
	UNION ALL SELECT 1 FROM journey_activation WHERE tenant_id=? AND instance_id=? AND dedup_key=?)`, i.Tenant, i.ID, e.Key, i.Tenant, i.ID, e.Key).Scan(&seen)
	if err != nil {
		return err
	}
	if seen {
		return ErrDuplicate
	}
	if e.Cursor == 0 {
		e.Cursor = i.Cursor + 1
	}
	if e.Cursor <= i.Cursor {
		return ErrStale
	}
	i.Cursor = e.Cursor
	return nil
}

// The revision CAS and event insert always commit or roll back together.
func recordEvent(ctx context.Context, tx *sqlutil.Tx, i Instance, origin, key string, payload any) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	terminal := 0
	if i.OutcomeRef != "" {
		terminal = 1
	}
	if err = cas(ctx, tx, i, terminal); err != nil {
		return err
	}
	res, err := tx.ExecContext(ctx, `INSERT INTO journey_event(tenant_id,instance_id,origin,dedup_key,revision,payload) VALUES(?,?,?,?,?,?) ON CONFLICT DO NOTHING`, i.Tenant, i.ID, origin, key, i.Revision, string(raw))
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n != 1 {
		return ErrDuplicate
	}
	return nil
}

func (s *Store) Activate(ctx context.Context, i Instance, d schema.JourneyDef, e Event, f schema.ConditionEvaluationContext, compile func(Instance) (Package, error)) (Activation, error) {
	var a Activation
	if i.Release != Digest(d) || i.AwaitingDecision() {
		return a, ErrStale
	}
	if err := s.prepareEvent(ctx, &i, &e); err != nil {
		return a, err
	}
	i.Revision++
	if err := advance(&i, d, f); err != nil {
		return a, err
	}
	p, err := compile(i)
	if err != nil {
		return a, err
	}
	if p.Instance != i || p.PackageDigest == "" {
		return a, ErrStale
	}
	a = Activation{ID: "ja_" + rand.Text(), Event: e, At: time.Now().UTC(), Package: p}
	b, err := json.Marshal(a)
	if err != nil {
		return a, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return a, err
	}
	defer tx.Rollback()
	if err = recordEvent(ctx, tx, i, "external", e.Key, e); err != nil {
		return Activation{}, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO journey_activation(tenant_id,id,instance_id,dedup_key,revision,payload) VALUES(?,?,?,?,?,?)`, i.Tenant, a.ID, i.ID, e.Key, i.Revision, string(b)); err != nil {
		return Activation{}, err
	}
	return a, tx.Commit()
}
func (s *Store) Record(ctx context.Context, a Activation, r Result) error {
	raw, err := json.Marshal(r)
	if err != nil {
		return err
	}
	res, err := s.db.ExecContext(ctx, `INSERT INTO journey_result(tenant_id,activation_id,payload) SELECT tenant_id,id,? FROM journey_activation WHERE tenant_id=? AND id=? ON CONFLICT DO NOTHING`, string(raw), a.Package.Instance.Tenant, a.ID)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n != 1 {
		return ErrDuplicate
	}
	return nil
}
func (s *Store) History(ctx context.Context, i Instance) ([]Activation, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT a.payload,COALESCE(r.payload,''),COALESCE(p.proposal_id,'') FROM journey_activation a
	LEFT JOIN journey_result r ON r.tenant_id=a.tenant_id AND r.activation_id=a.id
	LEFT JOIN journey_proposal p ON p.tenant_id=a.tenant_id AND p.activation_id=a.id
	WHERE a.tenant_id=? AND a.instance_id=? ORDER BY a.revision`, i.Tenant, i.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Activation
	for rows.Next() {
		var raw, res, proposal string
		var a Activation
		if err = rows.Scan(&raw, &res, &proposal); err != nil {
			return nil, err
		}
		if err = json.Unmarshal([]byte(raw), &a); err != nil {
			return nil, err
		}
		a.ProposalID = proposal
		if res != "" {
			if err = json.Unmarshal([]byte(res), &a.Result); err != nil {
				return nil, err
			}
		}
		out = append(out, a)
	}
	return out, rows.Err()
}
