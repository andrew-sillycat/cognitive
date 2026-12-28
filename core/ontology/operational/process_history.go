package operational

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"strconv"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

type CaseHistory struct {
	CaseID         string           `json:"case_id"`
	Dimension      string           `json:"dimension"`
	InstanceRev    int64            `json:"instance_rev"`
	CurrentStatus  string           `json:"current_status"`
	AsOf           time.Time        `json:"as_of"`
	CutoffRev      int64            `json:"cutoff_rev"`
	HeadRev        int64            `json:"history_head_rev"`
	Status         string           `json:"status_at_cutoff"`
	Coverage       string           `json:"coverage"`
	Incomplete     bool             `json:"incomplete"`
	BrokenChain    bool             `json:"broken_chain"`
	TimeUnreliable bool             `json:"time_unreliable"`
	Transitions    int              `json:"transitions"`
	Returns        int              `json:"returns"`
	Remediations   int              `json:"remediations"`
	DurationMS     map[string]int64 `json:"known_closed_duration_ms"`
	OpenMS         *int64           `json:"open_ms"`
	Items          []CaseEvent      `json:"items"`
	NextCursor     string           `json:"next_cursor,omitempty"`
}

type historyCursor struct {
	AsOf, Expires  time.Time
	Cutoff, Before int64
	Status         string
}

type historyQuery struct {
	now          func() time.Time
	limit        int
	cursor       historyCursor
	result       CaseHistory
	pending      *CaseEvent
	fromCreation bool
	more         bool
}

// Bind the token to the caller and route without exposing their identifiers.
func (c *Coordinator) cursorMAC(payload []byte, tenantID, caseID string, r CaseRequest, limit int) []byte {
	mac := hmac.New(sha256.New, c.cursorKey)
	scope, _ := json.Marshal([]any{tenantID, caseID, r.Branch, r.ActorID, r.Manager, limit})
	mac.Write(scope)
	mac.Write(payload)
	return mac.Sum(nil)
}

func (c *Coordinator) ProcessLog(ctx context.Context, tenantID, caseID string, limit int, cursor string) (*CaseHistory, error) {
	if _, _, err := c.activeSpec(); err != nil {
		return nil, err
	}
	r, ok := ctx.Value(caseRequestKey{}).(CaseRequest)
	if !ok || r.ActorID == "" || r.Branch == "" || tenantID == "" {
		return nil, ErrCaseForbidden
	}
	if limit == 0 {
		limit = 20
	}
	if limit < 1 || limit > 100 || len(cursor) > 1024 {
		return nil, validationErr("invalid history pagination")
	}
	q := &historyQuery{now: c.nowFn, limit: limit}
	if cursor != "" {
		raw, err := base64.RawURLEncoding.Strict().DecodeString(cursor)
		if err != nil || len(raw) <= sha256.Size {
			return nil, validationErr("invalid history cursor")
		}
		payload := raw[sha256.Size:]
		if !hmac.Equal(raw[:sha256.Size], c.cursorMAC(payload, tenantID, caseID, r, limit)) ||
			json.Unmarshal(payload, &q.cursor) != nil {
			return nil, validationErr("invalid history cursor")
		}
	}
	if err := c.store.readCaseHistory(ctx, tenantID, caseID, q); err != nil {
		return nil, err
	}
	q.finish()
	if q.more {
		q.cursor.Before = q.result.Items[len(q.result.Items)-1].Revision
		payload, err := json.Marshal(q.cursor)
		if err != nil {
			return nil, err
		}
		token := append(c.cursorMAC(payload, tenantID, caseID, r, limit), payload...)
		q.result.NextCursor = base64.RawURLEncoding.EncodeToString(token)
	}
	return &q.result, nil
}

func (q *historyQuery) begin(ctx context.Context, c *DDCase, now time.Time) error {
	if c == nil {
		return ErrCaseNotFound
	}
	r, err := caseRequest(ctx, c, "")
	if err != nil {
		return err
	}
	if !r.Manager && r.ActorID != c.OwnerActorID && r.ActorID != c.ReviewerActorID {
		return ErrCaseForbidden
	}
	if q.cursor.Before == 0 {
		q.cursor = historyCursor{AsOf: now.UTC(), Expires: now.UTC().Add(5 * time.Minute), Cutoff: c.InstanceRev, Status: c.Status}
	} else if !now.Before(q.cursor.Expires) || q.cursor.Cutoff > c.InstanceRev {
		return validationErr("expired history cursor")
	}
	q.fromCreation = c.historyFromCreation
	q.result = CaseHistory{CaseID: c.ID, Dimension: "status", InstanceRev: c.InstanceRev, CurrentStatus: c.Status, AsOf: q.cursor.AsOf,
		Status: q.cursor.Status, CutoffRev: q.cursor.Cutoff, Coverage: "from_creation",
		Items: []CaseEvent{}, DurationMS: map[string]int64{}}
	if !q.fromCreation {
		q.result.Coverage, q.result.Incomplete = "from_migration", true
	}
	return nil
}

// Scan newest first. One look-ahead event closes the pending interval. Only
// the requested page is retained, but counters cover the entire pinned history.
func (q *historyQuery) consume(e CaseEvent) {
	h := &q.result
	e.RawAt, e.EffectiveAt = e.RawAt.UTC(), e.EffectiveAt.UTC()
	if e.Quality == "unreliable" {
		h.TimeUnreliable = true
	}
	if p := q.pending; p != nil {
		if p.Previous != e.Revision || p.From != e.To || p.EffectiveAt.Before(e.EffectiveAt) {
			h.BrokenChain = true
			p.UnknownReason = "broken_chain"
		} else if p.Quality != "unreliable" && e.Quality != "unreliable" {
			ms := p.EffectiveAt.Sub(e.EffectiveAt).Milliseconds()
			p.DurationMS = &ms
			h.DurationMS[e.To] += ms
		} else {
			p.UnknownReason = "unreliable_clock"
		}
		q.collect(*p)
	} else {
		h.HeadRev = e.Revision
		if e.To != h.Status {
			h.BrokenChain = true
		} else if e.To != schema.CaseStatusSealed && e.Quality != "unreliable" {
			elapsed := h.AsOf.Sub(e.EffectiveAt)
			if elapsed < -maxClockAdjustment {
				h.TimeUnreliable = true
			} else {
				ms := max(elapsed.Milliseconds(), 0)
				h.OpenMS = &ms
			}
		}
	}
	if e.From != "" {
		h.Transitions++
	}
	if e.From == schema.CaseStatusReadyToSeal && (e.To == schema.CaseStatusInReview || e.To == schema.CaseStatusMitigating) {
		h.Returns++
	}
	if e.To == schema.CaseStatusMitigating {
		h.Remediations++
	}
	q.pending = &e
}

func (q *historyQuery) collect(e CaseEvent) {
	if q.cursor.Before != 0 && e.Revision >= q.cursor.Before {
		return
	}
	if len(q.result.Items) < q.limit {
		e.Ref = "e" + strconv.FormatInt(e.Revision, 10)
		q.result.Items = append(q.result.Items, e)
	} else {
		q.more = true
	}
}

func (q *historyQuery) finish() {
	h := &q.result
	if e := q.pending; e != nil {
		if e.Previous != 0 || q.fromCreation && (e.Operation != "create" || e.Revision != 1 || e.From != "" || e.To != schema.CaseStatusDraft) {
			h.BrokenChain = true
			e.UnknownReason = "broken_chain"
		} else if !q.fromCreation {
			e.UnknownReason = "before_migration"
		}
		q.collect(*e)
	} else if q.fromCreation {
		h.BrokenChain = true
	}
	h.Incomplete = h.Incomplete || h.BrokenChain || h.TimeUnreliable
}

func (s *MemoryStore) readCaseHistory(ctx context.Context, tenantID, caseID string, q *historyQuery) error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	k := scopedKey(tenantID, caseID)
	if err := q.begin(ctx, s.cases[k], q.now()); err != nil {
		return err
	}
	rows := s.history[k]
	for i := len(rows) - 1; i >= 0; i-- {
		if rows[i].Revision <= q.cursor.Cutoff {
			q.consume(rows[i])
		}
	}
	return nil
}

func (s *SQLStore) readCaseHistory(ctx context.Context, tenantID, caseID string, q *historyQuery) error {
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return err
	}
	defer tx.Rollback()
	c, err := scanCase(tx.QueryRowContext(ctx, `SELECT `+caseColumns+` FROM op_dd_case WHERE tenant_id=? AND id=?`, tenantID, caseID))
	if err == sql.ErrNoRows {
		return ErrCaseNotFound
	}
	if err != nil {
		return err
	}
	var now time.Time
	if err := tx.QueryRowContext(ctx, `SELECT clock_timestamp()`).Scan(&now); err != nil {
		return err
	}
	if err := q.begin(ctx, c, now); err != nil {
		return err
	}
	rows, err := tx.QueryContext(ctx, `SELECT revision, prev_state_rev, from_status, to_status, actor_id, operation,
		raw_at, effective_at, time_quality FROM op_state_event
		WHERE tenant_id=? AND case_id=? AND branch_org_id=? AND revision<=? ORDER BY revision DESC`,
		tenantID, caseID, c.BranchOrgID, q.cursor.Cutoff)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var e CaseEvent
		if err := rows.Scan(&e.Revision, &e.Previous, &e.From, &e.To, &e.ActorID, &e.Operation, &e.RawAt, &e.EffectiveAt, &e.Quality); err != nil {
			return err
		}
		q.consume(e)
	}
	return rows.Err()
}
