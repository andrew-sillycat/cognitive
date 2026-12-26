package operational

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"github.com/andrew-sillycat/cognitive/core/ontology/store/sqlutil"
)

// SealDigestFunc 在持有案卷排他行锁（FOR UPDATE / 全局写锁）且已断言零阻断问题单、零未决提案后，
// 基于同一事务快照内的案卷与三类子对象列表计算不可篡改的封签摘要（MA-1）。
type SealDigestFunc func(ddCase *DDCase, artifacts []*DocumentArtifact, issues []*IssueAlert, proposals []*ChangeProposal) (string, error)

// Store 抽象平台独立作业运营对象空间（Operational Namespace）持久化接口。
// 所有子对象写入与状态变更均先在同一事务内锁定所属案卷行（PostgreSQL FOR SHARE），
// SealCaseAtomic 对案卷行加排他锁（FOR UPDATE）后在锁内重读三类子对象、校验清零并计算摘要，彻底消除并发封签竞态（MA-1）。
type Store interface {
	InsertCase(ctx context.Context, c *DDCase) error
	AdvanceCaseStatusAtomic(ctx context.Context, tenantID, caseID, expectedFromStatus, nextStatus string, requireReviewer bool, at time.Time) (*DDCase, error)
	AssignCaseReviewerAtomic(ctx context.Context, tenantID, caseID, reviewerID, assignedBy string, at time.Time) error
	SealCaseAtomic(ctx context.Context, tenantID, caseID string, sealedAt time.Time, digestFn SealDigestFunc) (*DDCase, error)
	GetCase(ctx context.Context, tenantID, caseID string) (*DDCase, error)
	// ListCases 按租户与支行查询案卷列表；对外查询应走 Coordinator.ListCasesForBranch 以强制执行支行隔离。
	ListCases(ctx context.Context, tenantID, branchOrgID string) ([]*DDCase, error)

	InsertArtifact(ctx context.Context, a *DocumentArtifact) error
	UpdateArtifact(ctx context.Context, a *DocumentArtifact) error
	GetArtifact(ctx context.Context, tenantID, artifactID string) (*DocumentArtifact, error)
	ListCaseArtifacts(ctx context.Context, tenantID, caseID string) ([]*DocumentArtifact, error)

	InsertIssue(ctx context.Context, issue *IssueAlert) error
	UpdateOpenIssue(ctx context.Context, issue *IssueAlert) error
	GetIssue(ctx context.Context, tenantID, issueID string) (*IssueAlert, error)
	ListCaseIssues(ctx context.Context, tenantID, caseID string) ([]*IssueAlert, error)
	ListIssuesByRule(ctx context.Context, tenantID, ruleID string) ([]*IssueAlert, error)

	InsertProposal(ctx context.Context, p *ChangeProposal) error
	ClaimOrResumeProposal(ctx context.Context, tenantID, proposalID, nextStatus, actorKind, actorID, note string, at time.Time) (bool, error)
	ReleaseApplyingProposal(ctx context.Context, tenantID, proposalID string) error
	CompleteAcceptedProposal(ctx context.Context, tenantID, proposalID, appliedObjectID string, appliedVersion int64, at time.Time) error
	GetProposal(ctx context.Context, tenantID, proposalID string) (*ChangeProposal, error)
	ListCaseProposals(ctx context.Context, tenantID, caseID string) ([]*ChangeProposal, error)
}

func scopedKey(tenantID, id string) string {
	return tenantID + "\x00" + id
}

// --- MemoryStore（单把全局读写锁保证跨表原子性与锁内摘要一致性）---

type MemoryStore struct {
	mu        sync.RWMutex
	cases     map[string]*DDCase
	artifacts map[string]*DocumentArtifact
	issues    map[string]*IssueAlert
	proposals map[string]*ChangeProposal
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		cases:     make(map[string]*DDCase),
		artifacts: make(map[string]*DocumentArtifact),
		issues:    make(map[string]*IssueAlert),
		proposals: make(map[string]*ChangeProposal),
	}
}

func (s *MemoryStore) requireUnsealedCaseLocked(tenantID, caseID string) (*DDCase, error) {
	c, ok := s.cases[scopedKey(tenantID, caseID)]
	if !ok {
		return nil, ErrCaseNotFound
	}
	if c.Status == schema.CaseStatusSealed {
		return nil, ErrCaseSealed
	}
	return c, nil
}

func (s *MemoryStore) InsertCase(_ context.Context, c *DDCase) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := scopedKey(c.TenantID, c.ID)
	if _, exists := s.cases[k]; exists {
		return fmt.Errorf("%w: dd_case %s/%s", ErrAlreadyExists, c.TenantID, c.ID)
	}
	s.cases[k] = cloneCase(c)
	return nil
}

func (s *MemoryStore) AdvanceCaseStatusAtomic(_ context.Context, tenantID, caseID, expectedFromStatus, nextStatus string, requireReviewer bool, at time.Time) (*DDCase, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, err := s.requireUnsealedCaseLocked(tenantID, caseID)
	if err != nil {
		return nil, err
	}
	if expectedFromStatus != "" && c.Status != expectedFromStatus {
		return nil, validationErr("dd_case %q status changed concurrently (current=%s, expected=%s)", caseID, c.Status, expectedFromStatus)
	}
	if requireReviewer && (strings.TrimSpace(c.ReviewerActorID) == "" || c.ReviewerActorID == c.OwnerActorID) {
		return nil, ErrSoDViolation
	}
	// MI-1: 仅更新 status 与 updated_at，绝不覆盖并发更新的 reviewer_actor_id / reviewer_assigned_by。
	c.Status = nextStatus
	c.UpdatedAt = at.UTC()
	return cloneCase(c), nil
}

func (s *MemoryStore) AssignCaseReviewerAtomic(_ context.Context, tenantID, caseID, reviewerID, assignedBy string, at time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, err := s.requireUnsealedCaseLocked(tenantID, caseID)
	if err != nil {
		return err
	}
	if c.ReviewerActorID != "" && c.ReviewerActorID != reviewerID {
		for _, p := range s.proposals {
			if p.TenantID == tenantID && p.CaseID == caseID &&
				(p.Status == schema.ProposalStatusPending || p.Status == schema.ProposalStatusApplying) {
				return fmt.Errorf("%w: cannot reassign reviewer while proposal %q is %s", ErrProposalStateConflict, p.ID, p.Status)
			}
		}
	}
	c.ReviewerActorID = reviewerID
	c.ReviewerAssignedBy = assignedBy
	c.UpdatedAt = at.UTC()
	return nil
}

func (s *MemoryStore) SealCaseAtomic(_ context.Context, tenantID, caseID string, sealedAt time.Time, digestFn SealDigestFunc) (*DDCase, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, err := s.requireUnsealedCaseLocked(tenantID, caseID)
	if err != nil {
		return nil, err
	}
	var caseArtifacts []*DocumentArtifact
	for _, a := range s.artifacts {
		if a.TenantID == tenantID && a.CaseID == caseID {
			caseArtifacts = append(caseArtifacts, cloneArtifact(a))
		}
	}
	sort.Slice(caseArtifacts, func(i, j int) bool { return caseArtifacts[i].ID < caseArtifacts[j].ID })

	var caseIssues []*IssueAlert
	for _, iss := range s.issues {
		if iss.TenantID == tenantID && iss.CaseID == caseID {
			if iss.IsUnresolvedBlocking() {
				return nil, fmt.Errorf("%w: unresolved blocking issue %s (%s/%s)", ErrCaseSealBlocked, iss.ID, iss.GapKind, iss.Status)
			}
			caseIssues = append(caseIssues, cloneIssue(iss))
		}
	}
	sort.Slice(caseIssues, func(i, j int) bool { return caseIssues[i].ID < caseIssues[j].ID })

	var caseProposals []*ChangeProposal
	for _, p := range s.proposals {
		if p.TenantID == tenantID && p.CaseID == caseID {
			if p.Status == schema.ProposalStatusPending || p.Status == schema.ProposalStatusApplying {
				return nil, fmt.Errorf("%w: unfinished proposal %s (status=%s)", ErrCaseSealBlocked, p.ID, p.Status)
			}
			caseProposals = append(caseProposals, cloneProposal(p))
		}
	}
	sort.Slice(caseProposals, func(i, j int) bool { return caseProposals[i].ID < caseProposals[j].ID })

	lockedCopy := cloneCase(c)
	digest, err := digestFn(lockedCopy, caseArtifacts, caseIssues, caseProposals)
	if err != nil {
		return nil, err
	}
	ts := sealedAt.UTC()
	c.Status = schema.CaseStatusSealed
	c.SealedSnapshotDigest = digest
	c.SealedModelVersion = lockedCopy.SealedModelVersion
	c.SealedAt = &ts
	c.UpdatedAt = ts
	return cloneCase(c), nil
}

func (s *MemoryStore) GetCase(_ context.Context, tenantID, caseID string) (*DDCase, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, ok := s.cases[scopedKey(tenantID, caseID)]
	if !ok {
		return nil, nil
	}
	return cloneCase(c), nil
}

func (s *MemoryStore) ListCases(_ context.Context, tenantID, branchOrgID string) ([]*DDCase, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []*DDCase
	for _, c := range s.cases {
		if c.TenantID != tenantID {
			continue
		}
		if branchOrgID != "" && c.BranchOrgID != branchOrgID {
			continue
		}
		out = append(out, cloneCase(c))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (s *MemoryStore) InsertArtifact(_ context.Context, a *DocumentArtifact) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := scopedKey(a.TenantID, a.ID)
	if _, exists := s.artifacts[k]; exists {
		return fmt.Errorf("%w: artifact %s/%s", ErrAlreadyExists, a.TenantID, a.ID)
	}
	if _, err := s.requireUnsealedCaseLocked(a.TenantID, a.CaseID); err != nil {
		return err
	}
	if strings.HasPrefix(a.StorageURI, pipelineSource) {
		for _, stored := range s.artifacts {
			if stored.StorageURI == a.StorageURI {
				return ErrArtifactInvalidOrUnauthorized
			}
		}
	}
	s.artifacts[k] = cloneArtifact(a)
	return nil
}

func (s *MemoryStore) UpdateArtifact(_ context.Context, a *DocumentArtifact) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := scopedKey(a.TenantID, a.ID)
	existing, exists := s.artifacts[k]
	if !exists {
		return ErrArtifactInvalidOrUnauthorized
	}
	if _, err := s.requireUnsealedCaseLocked(a.TenantID, existing.CaseID); err != nil {
		return err
	}
	next := cloneArtifact(a)
	next.CaseID = existing.CaseID
	next.MaterialCode = existing.MaterialCode
	next.ContentHash = existing.ContentHash
	next.StorageURI = existing.StorageURI
	next.CollectedAt = existing.CollectedAt
	next.CreatedAt = existing.CreatedAt
	s.artifacts[k] = next
	return nil
}

func (s *MemoryStore) GetArtifact(_ context.Context, tenantID, artifactID string) (*DocumentArtifact, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	a, ok := s.artifacts[scopedKey(tenantID, artifactID)]
	if !ok {
		return nil, nil
	}
	return cloneArtifact(a), nil
}

func (s *MemoryStore) ListCaseArtifacts(_ context.Context, tenantID, caseID string) ([]*DocumentArtifact, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []*DocumentArtifact
	for _, a := range s.artifacts {
		if a.TenantID == tenantID && a.CaseID == caseID {
			out = append(out, cloneArtifact(a))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (s *MemoryStore) InsertIssue(_ context.Context, issue *IssueAlert) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := scopedKey(issue.TenantID, issue.ID)
	if _, exists := s.issues[k]; exists {
		return fmt.Errorf("%w: issue %s/%s", ErrAlreadyExists, issue.TenantID, issue.ID)
	}
	if _, err := s.requireUnsealedCaseLocked(issue.TenantID, issue.CaseID); err != nil {
		return err
	}
	s.issues[k] = cloneIssue(issue)
	return nil
}

func (s *MemoryStore) UpdateOpenIssue(_ context.Context, issue *IssueAlert) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := scopedKey(issue.TenantID, issue.ID)
	existing, exists := s.issues[k]
	if !exists {
		return validationErr("issue %q not found", issue.ID)
	}
	if _, err := s.requireUnsealedCaseLocked(issue.TenantID, existing.CaseID); err != nil {
		return err
	}
	if existing.Status != schema.IssueStatusOpen && existing.Status != schema.IssueStatusInvestigating {
		return validationErr("issue %q is already closed (%s)", issue.ID, existing.Status)
	}
	s.issues[k] = cloneIssue(issue)
	return nil
}

func (s *MemoryStore) GetIssue(_ context.Context, tenantID, issueID string) (*IssueAlert, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	issue, ok := s.issues[scopedKey(tenantID, issueID)]
	if !ok {
		return nil, nil
	}
	return cloneIssue(issue), nil
}

func (s *MemoryStore) ListCaseIssues(_ context.Context, tenantID, caseID string) ([]*IssueAlert, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []*IssueAlert
	for _, issue := range s.issues {
		if issue.TenantID == tenantID && issue.CaseID == caseID {
			out = append(out, cloneIssue(issue))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (s *MemoryStore) ListIssuesByRule(_ context.Context, tenantID, ruleID string) ([]*IssueAlert, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []*IssueAlert
	for _, issue := range s.issues {
		if issue.TenantID == tenantID && issue.RuleID == ruleID {
			out = append(out, cloneIssue(issue))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (s *MemoryStore) InsertProposal(_ context.Context, p *ChangeProposal) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := scopedKey(p.TenantID, p.ID)
	if _, exists := s.proposals[k]; exists {
		return fmt.Errorf("%w: proposal %s/%s", ErrAlreadyExists, p.TenantID, p.ID)
	}
	if _, err := s.requireUnsealedCaseLocked(p.TenantID, p.CaseID); err != nil {
		return err
	}
	s.proposals[k] = cloneProposal(p)
	return nil
}

func (s *MemoryStore) ClaimOrResumeProposal(_ context.Context, tenantID, proposalID, nextStatus, actorKind, actorID, note string, at time.Time) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.proposals[scopedKey(tenantID, proposalID)]
	if !ok {
		return false, nil
	}
	if _, err := s.requireUnsealedCaseLocked(tenantID, p.CaseID); err != nil {
		return false, err
	}
	if p.Status == schema.ProposalStatusApplying && nextStatus == schema.ProposalStatusApplying &&
		p.AdjudicatedByKind == actorKind && p.AdjudicatedByID == actorID {
		p.AdjudicationNote = note
		ts := at.UTC()
		p.AdjudicatedAt = &ts
		return true, nil
	}
	if p.Status != schema.ProposalStatusPending {
		return false, nil
	}
	p.Status = nextStatus
	p.AdjudicatedByKind = actorKind
	p.AdjudicatedByID = actorID
	p.AdjudicationNote = note
	ts := at.UTC()
	p.AdjudicatedAt = &ts
	return true, nil
}

func (s *MemoryStore) ReleaseApplyingProposal(_ context.Context, tenantID, proposalID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.proposals[scopedKey(tenantID, proposalID)]
	if !ok || p.Status != schema.ProposalStatusApplying {
		return nil
	}
	p.Status = schema.ProposalStatusPending
	p.AdjudicatedByKind = ""
	p.AdjudicatedByID = ""
	p.AdjudicationNote = ""
	p.AdjudicatedAt = nil
	return nil
}

func (s *MemoryStore) CompleteAcceptedProposal(_ context.Context, tenantID, proposalID, appliedObjectID string, appliedVersion int64, at time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.proposals[scopedKey(tenantID, proposalID)]
	if !ok || p.Status != schema.ProposalStatusApplying {
		return ErrProposalStateConflict
	}
	p.Status = schema.ProposalStatusAccepted
	p.AppliedObjectID = appliedObjectID
	p.AppliedVersion = appliedVersion
	ts := at.UTC()
	p.AdjudicatedAt = &ts
	return nil
}

func (s *MemoryStore) GetProposal(_ context.Context, tenantID, proposalID string) (*ChangeProposal, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.proposals[scopedKey(tenantID, proposalID)]
	if !ok {
		return nil, nil
	}
	return cloneProposal(p), nil
}

func (s *MemoryStore) ListCaseProposals(_ context.Context, tenantID, caseID string) ([]*ChangeProposal, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []*ChangeProposal
	for _, p := range s.proposals {
		if p.TenantID == tenantID && p.CaseID == caseID {
			out = append(out, cloneProposal(p))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func cloneCase(c *DDCase) *DDCase {
	if c == nil {
		return nil
	}
	cp := *c
	if c.SealedAt != nil {
		t := *c.SealedAt
		cp.SealedAt = &t
	}
	return &cp
}

func cloneArtifact(a *DocumentArtifact) *DocumentArtifact {
	if a == nil {
		return nil
	}
	cp := *a
	if a.ExpiresAt != nil {
		t := *a.ExpiresAt
		cp.ExpiresAt = &t
	}
	if a.Metadata != nil {
		cp.Metadata = maps.Clone(a.Metadata)
	}
	cp.ReuseAuthorizedCases = slices.Clone(a.ReuseAuthorizedCases)
	return &cp
}

func cloneIssue(i *IssueAlert) *IssueAlert {
	if i == nil {
		return nil
	}
	cp := *i
	if i.Mitigation != nil {
		m := *i.Mitigation
		cp.Mitigation = &m
	}
	if i.ResolvedAt != nil {
		t := *i.ResolvedAt
		cp.ResolvedAt = &t
	}
	return &cp
}

func cloneProposal(p *ChangeProposal) *ChangeProposal {
	if p == nil {
		return nil
	}
	cp := *p
	if p.IdentityFields != nil {
		cp.IdentityFields = maps.Clone(p.IdentityFields)
	}
	if p.PatchProps != nil {
		cp.PatchProps = maps.Clone(p.PatchProps)
	}
	cp.SourceAnchors = slices.Clone(p.SourceAnchors)
	cp.ArtifactIDs = slices.Clone(p.ArtifactIDs)
	if p.AdjudicatedAt != nil {
		t := *p.AdjudicatedAt
		cp.AdjudicatedAt = &t
	}
	return &cp
}

// --- SQLStore（PostgreSQL FOR SHARE / FOR UPDATE 行锁，彻底消除 MA-1 封签并发竞态）---

type SQLStore struct {
	db *sqlutil.DB
}

func NewSQLStore(db *sql.DB) *SQLStore {
	return &SQLStore{db: sqlutil.Wrap(db)}
}

// lockUnsealedCaseForChildWrite 在事务内锁定所属案卷行，确保在事务提交前 SealCaseAtomic (FOR UPDATE) 无法并发封签（MA-1）。
func (s *SQLStore) lockUnsealedCaseForChildWrite(ctx context.Context, tx *sqlutil.Tx, tenantID, caseID string) error {
	var status string
	err := tx.QueryRowContext(ctx,
		`SELECT status FROM op_dd_case WHERE tenant_id = ? AND id = ? FOR SHARE`,
		tenantID, caseID,
	).Scan(&status)
	if err == sql.ErrNoRows {
		return ErrCaseNotFound
	}
	if err != nil {
		return err
	}
	if status == schema.CaseStatusSealed {
		return ErrCaseSealed
	}
	return nil
}

// lockUnsealedCaseForSeal 在事务内对案卷行加排他锁（PostgreSQL FOR UPDATE），阻塞一切并发子对象写入（MA-1）。
func (s *SQLStore) lockUnsealedCaseForSeal(ctx context.Context, tx *sqlutil.Tx, tenantID, caseID string) (*DDCase, error) {
	dd, err := s.lockCase(ctx, tx, tenantID, caseID)
	if err != nil {
		return nil, err
	}
	if dd.Status == schema.CaseStatusSealed {
		return nil, ErrCaseSealed
	}
	return dd, nil
}

// A sealed case still permits reading an authorized, already committed receipt.
func (s *SQLStore) lockCase(ctx context.Context, tx *sqlutil.Tx, tenantID, caseID string) (*DDCase, error) {
	query := `SELECT id, tenant_id, branch_org_id, subject_entity_id, title, owner_actor_id, reviewer_actor_id, reviewer_assigned_by, status, sealed_snapshot_digest, COALESCE(sealed_model_version, ''), CAST(sealed_at AS TEXT), CAST(created_at AS TEXT), CAST(updated_at AS TEXT)
 FROM op_dd_case WHERE tenant_id=? AND id=?`
	query += " FOR UPDATE"
	dd, err := scanCase(tx.QueryRowContext(ctx, query, tenantID, caseID))
	if err == sql.ErrNoRows {
		return nil, ErrCaseNotFound
	}
	return dd, err
}

func (s *SQLStore) InsertCase(ctx context.Context, c *DDCase) error {
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO op_dd_case (id, tenant_id, branch_org_id, subject_entity_id, title, owner_actor_id, reviewer_actor_id, reviewer_assigned_by, status, sealed_snapshot_digest, sealed_model_version, sealed_at, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT (tenant_id, id) DO NOTHING`,
		c.ID, c.TenantID, c.BranchOrgID, c.SubjectEntityID, c.Title,
		c.OwnerActorID, c.ReviewerActorID, c.ReviewerAssignedBy, c.Status, c.SealedSnapshotDigest, c.SealedModelVersion,
		formatOptionalTime(c.SealedAt), formatTime(c.CreatedAt), formatTime(c.UpdatedAt),
	)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return fmt.Errorf("%w: dd_case %s/%s", ErrAlreadyExists, c.TenantID, c.ID)
	}
	return nil
}

// AdvanceCaseStatusAtomic 仅原子更新 status 与 updated_at（带 expectedFromStatus 乐观条件与可选审核人非空条件），绝不覆盖并发审核人改派（MI-1）。
func (s *SQLStore) AdvanceCaseStatusAtomic(ctx context.Context, tenantID, caseID, expectedFromStatus, nextStatus string, requireReviewer bool, at time.Time) (*DDCase, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	ddCase, err := s.lockUnsealedCaseForSeal(ctx, tx, tenantID, caseID)
	if err != nil {
		return nil, err
	}
	if expectedFromStatus != "" && ddCase.Status != expectedFromStatus {
		return nil, validationErr("dd_case %q status changed concurrently (current=%s, expected=%s)", caseID, ddCase.Status, expectedFromStatus)
	}
	if requireReviewer && (strings.TrimSpace(ddCase.ReviewerActorID) == "" || ddCase.ReviewerActorID == ddCase.OwnerActorID) {
		return nil, ErrSoDViolation
	}
	ts := formatTime(at)
	if _, err := tx.ExecContext(ctx,
		`UPDATE op_dd_case SET status = ?, updated_at = ? WHERE tenant_id = ? AND id = ? AND status = ?`,
		nextStatus, ts, tenantID, caseID, ddCase.Status,
	); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.GetCase(ctx, tenantID, caseID)
}

func (s *SQLStore) AssignCaseReviewerAtomic(ctx context.Context, tenantID, caseID, reviewerID, assignedBy string, at time.Time) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	ddCase, err := s.lockUnsealedCaseForSeal(ctx, tx, tenantID, caseID)
	if err != nil {
		return err
	}
	if ddCase.ReviewerActorID != "" && ddCase.ReviewerActorID != reviewerID {
		var inflight int
		if err := tx.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM op_change_proposal WHERE tenant_id = ? AND case_id = ? AND status IN (?, ?)`,
			tenantID, caseID, schema.ProposalStatusPending, schema.ProposalStatusApplying,
		).Scan(&inflight); err != nil {
			return err
		}
		if inflight > 0 {
			return fmt.Errorf("%w: cannot reassign reviewer while %d pending/applying proposals exist", ErrProposalStateConflict, inflight)
		}
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE op_dd_case SET reviewer_actor_id = ?, reviewer_assigned_by = ?, updated_at = ? WHERE tenant_id = ? AND id = ?`,
		reviewerID, assignedBy, formatTime(at), tenantID, caseID,
	); err != nil {
		return err
	}
	return tx.Commit()
}

// SealCaseAtomic 在同一数据库事务中：先排他锁死案卷行（FOR UPDATE），再在锁内重读全部原件/问题单/提案，
// 核验零未决阻断项后计算摘要并封签提交（MA-1：零并发漏网、摘要与封签时刻数据库状态 100% 一致）。
func (s *SQLStore) SealCaseAtomic(ctx context.Context, tenantID, caseID string, sealedAt time.Time, digestFn SealDigestFunc) (*DDCase, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	ddCase, err := s.lockUnsealedCaseForSeal(ctx, tx, tenantID, caseID)
	if err != nil {
		return nil, err
	}

	artifacts, err := ReadCaseArtifacts(ctx, tx, tenantID, caseID)
	if err != nil {
		return nil, err
	}
	issues, err := queryCaseIssues(ctx, tx, tenantID, caseID)
	if err != nil {
		return nil, err
	}
	for _, iss := range issues {
		if iss.IsUnresolvedBlocking() {
			return nil, fmt.Errorf("%w: unresolved blocking issue %s (%s/%s)", ErrCaseSealBlocked, iss.ID, iss.GapKind, iss.Status)
		}
	}
	proposals, err := queryCaseProposals(ctx, tx, tenantID, caseID)
	if err != nil {
		return nil, err
	}
	for _, p := range proposals {
		if p.Status == schema.ProposalStatusPending || p.Status == schema.ProposalStatusApplying {
			return nil, fmt.Errorf("%w: unfinished proposal %s (status=%s)", ErrCaseSealBlocked, p.ID, p.Status)
		}
	}

	digest, err := digestFn(ddCase, artifacts, issues, proposals)
	if err != nil {
		return nil, err
	}

	ts := formatTime(sealedAt)
	if _, err := tx.ExecContext(ctx,
		`UPDATE op_dd_case SET status = ?, sealed_snapshot_digest = ?, sealed_model_version = ?, sealed_at = ?, updated_at = ? WHERE tenant_id = ? AND id = ?`,
		schema.CaseStatusSealed, digest, ddCase.SealedModelVersion, ts, ts, tenantID, caseID,
	); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.GetCase(ctx, tenantID, caseID)
}

func (s *SQLStore) GetCase(ctx context.Context, tenantID, caseID string) (*DDCase, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id, tenant_id, branch_org_id, subject_entity_id, title, owner_actor_id, reviewer_actor_id, reviewer_assigned_by, status, sealed_snapshot_digest, COALESCE(sealed_model_version, ''), CAST(sealed_at AS TEXT), CAST(created_at AS TEXT), CAST(updated_at AS TEXT)
		 FROM op_dd_case WHERE tenant_id = ? AND id = ?`,
		tenantID, caseID,
	)
	c, err := scanCase(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return c, err
}

func (s *SQLStore) ListCases(ctx context.Context, tenantID, branchOrgID string) ([]*DDCase, error) {
	q := `SELECT id, tenant_id, branch_org_id, subject_entity_id, title, owner_actor_id, reviewer_actor_id, reviewer_assigned_by, status, sealed_snapshot_digest, COALESCE(sealed_model_version, ''), CAST(sealed_at AS TEXT), CAST(created_at AS TEXT), CAST(updated_at AS TEXT)
	      FROM op_dd_case WHERE tenant_id = ?`
	args := []any{tenantID}
	if branchOrgID != "" {
		q += ` AND branch_org_id = ?`
		args = append(args, branchOrgID)
	}
	q += ` ORDER BY id`
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*DDCase
	for rows.Next() {
		c, err := scanCase(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *SQLStore) InsertArtifact(ctx context.Context, a *DocumentArtifact) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := s.lockUnsealedCaseForChildWrite(ctx, tx, a.TenantID, a.CaseID); err != nil {
		return err
	}
	// The file store is shared: tenant-scoped case locks cannot prevent two
	// tenants claiming the same immutable URI. Serialize only that source.
	if strings.HasPrefix(a.StorageURI, pipelineSource) {
		if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended(?,0))`, a.StorageURI); err != nil {
			return err
		}
		var registered bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM op_document_artifact WHERE storage_uri=?)`, a.StorageURI).Scan(&registered); err != nil {
			return err
		}
		if registered {
			return ErrArtifactInvalidOrUnauthorized
		}
	}
	metaJSON, _ := json.Marshal(a.Metadata)
	reuseJSON, _ := json.Marshal(a.ReuseAuthorizedCases)
	res, err := tx.ExecContext(ctx,
		`INSERT INTO op_document_artifact (id, tenant_id, case_id, material_code, content_hash, storage_uri, collected_at, expires_at, status, metadata_json, reuse_authorized_cases, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT (tenant_id, id) DO NOTHING`,
		a.ID, a.TenantID, a.CaseID, a.MaterialCode, a.ContentHash, a.StorageURI,
		formatTime(a.CollectedAt), formatOptionalTime(a.ExpiresAt), a.Status,
		string(metaJSON), string(reuseJSON), formatTime(a.CreatedAt), formatTime(a.UpdatedAt),
	)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return fmt.Errorf("%w: artifact %s/%s", ErrAlreadyExists, a.TenantID, a.ID)
	}
	return tx.Commit()
}

func (s *SQLStore) UpdateArtifact(ctx context.Context, a *DocumentArtifact) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var caseID string
	if err := tx.QueryRowContext(ctx,
		`SELECT case_id FROM op_document_artifact WHERE tenant_id = ? AND id = ?`,
		a.TenantID, a.ID,
	).Scan(&caseID); err != nil {
		if err == sql.ErrNoRows {
			return ErrArtifactInvalidOrUnauthorized
		}
		return err
	}
	if err := s.lockUnsealedCaseForChildWrite(ctx, tx, a.TenantID, caseID); err != nil {
		return err
	}
	metaJSON, _ := json.Marshal(a.Metadata)
	reuseJSON, _ := json.Marshal(a.ReuseAuthorizedCases)
	if _, err := tx.ExecContext(ctx,
		`UPDATE op_document_artifact
		 SET status = ?, metadata_json = ?, reuse_authorized_cases = ?, updated_at = ?
		 WHERE tenant_id = ? AND id = ?`,
		a.Status, string(metaJSON), string(reuseJSON), formatTime(a.UpdatedAt),
		a.TenantID, a.ID,
	); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *SQLStore) GetArtifact(ctx context.Context, tenantID, artifactID string) (*DocumentArtifact, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id, tenant_id, case_id, material_code, content_hash, storage_uri, CAST(collected_at AS TEXT), CAST(expires_at AS TEXT), status, COALESCE(CAST(metadata_json AS TEXT),'{}'), COALESCE(CAST(reuse_authorized_cases AS TEXT),'[]'), CAST(created_at AS TEXT), CAST(updated_at AS TEXT)
		 FROM op_document_artifact WHERE tenant_id = ? AND id = ?`,
		tenantID, artifactID,
	)
	a, err := scanArtifact(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return a, err
}

func (s *SQLStore) ListCaseArtifacts(ctx context.Context, tenantID, caseID string) ([]*DocumentArtifact, error) {
	return ReadCaseArtifacts(ctx, s.db, tenantID, caseID)
}

func ReadCaseArtifacts(ctx context.Context, q sqlutil.Executor, tenantID, caseID string) ([]*DocumentArtifact, error) {
	rows, err := q.QueryContext(ctx,
		`SELECT id, tenant_id, case_id, material_code, content_hash, storage_uri, CAST(collected_at AS TEXT), CAST(expires_at AS TEXT), status, COALESCE(CAST(metadata_json AS TEXT),'{}'), COALESCE(CAST(reuse_authorized_cases AS TEXT),'[]'), CAST(created_at AS TEXT), CAST(updated_at AS TEXT)
		 FROM op_document_artifact WHERE tenant_id = ? AND case_id = ? ORDER BY id`,
		tenantID, caseID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*DocumentArtifact
	for rows.Next() {
		a, err := scanArtifact(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (s *SQLStore) InsertIssue(ctx context.Context, issue *IssueAlert) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := s.lockUnsealedCaseForChildWrite(ctx, tx, issue.TenantID, issue.CaseID); err != nil {
		return err
	}
	var mitJSON any
	if issue.Mitigation != nil {
		b, _ := json.Marshal(issue.Mitigation)
		mitJSON = string(b)
	}
	res, err := tx.ExecContext(ctx,
		`INSERT INTO op_issue_alert (id, tenant_id, case_id, gap_kind, severity, blocking, rule_id, subject_entity_id, description, status, mitigation_json, resolved_by_kind, resolved_by_actor, waiver_reason, waived_by_actor, waived_by_role, created_at, resolved_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT (tenant_id, id) DO NOTHING`,
		issue.ID, issue.TenantID, issue.CaseID, issue.GapKind, issue.Severity, issue.Blocking,
		issue.RuleID, issue.SubjectEntityID, issue.Description, issue.Status,
		mitJSON, issue.ResolvedByKind, issue.ResolvedByActorID,
		issue.WaiverReason, issue.WaivedByActorID, issue.WaivedByRole,
		formatTime(issue.CreatedAt), formatOptionalTime(issue.ResolvedAt),
	)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return fmt.Errorf("%w: issue %s/%s", ErrAlreadyExists, issue.TenantID, issue.ID)
	}
	return tx.Commit()
}

func (s *SQLStore) UpdateOpenIssue(ctx context.Context, issue *IssueAlert) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var realCaseID string
	if err := tx.QueryRowContext(ctx,
		`SELECT case_id FROM op_issue_alert WHERE tenant_id = ? AND id = ?`,
		issue.TenantID, issue.ID,
	).Scan(&realCaseID); err != nil {
		if err == sql.ErrNoRows {
			return validationErr("issue %q not found", issue.ID)
		}
		return err
	}
	if err := s.lockUnsealedCaseForChildWrite(ctx, tx, issue.TenantID, realCaseID); err != nil {
		return err
	}
	var mitJSON any
	if issue.Mitigation != nil {
		b, _ := json.Marshal(issue.Mitigation)
		mitJSON = string(b)
	}
	res, err := tx.ExecContext(ctx,
		`UPDATE op_issue_alert
		 SET status = ?, mitigation_json = ?, resolved_by_kind = ?, resolved_by_actor = ?, waiver_reason = ?, waived_by_actor = ?, waived_by_role = ?, resolved_at = ?
		 WHERE tenant_id = ? AND id = ? AND status IN (?, ?)`,
		issue.Status, mitJSON, issue.ResolvedByKind, issue.ResolvedByActorID,
		issue.WaiverReason, issue.WaivedByActorID, issue.WaivedByRole, formatOptionalTime(issue.ResolvedAt),
		issue.TenantID, issue.ID, schema.IssueStatusOpen, schema.IssueStatusInvestigating,
	)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return validationErr("issue %q not found or already closed", issue.ID)
	}
	return tx.Commit()
}

func (s *SQLStore) GetIssue(ctx context.Context, tenantID, issueID string) (*IssueAlert, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id, tenant_id, case_id, gap_kind, severity, blocking, rule_id, subject_entity_id, description, status, CAST(mitigation_json AS TEXT), resolved_by_kind, resolved_by_actor, waiver_reason, waived_by_actor, waived_by_role, CAST(created_at AS TEXT), CAST(resolved_at AS TEXT)
		 FROM op_issue_alert WHERE tenant_id = ? AND id = ?`,
		tenantID, issueID,
	)
	issue, err := scanIssue(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return issue, err
}

func (s *SQLStore) ListCaseIssues(ctx context.Context, tenantID, caseID string) ([]*IssueAlert, error) {
	return queryCaseIssues(ctx, s.db, tenantID, caseID)
}

func queryCaseIssues(ctx context.Context, q sqlutil.Executor, tenantID, caseID string) ([]*IssueAlert, error) {
	rows, err := q.QueryContext(ctx,
		`SELECT id, tenant_id, case_id, gap_kind, severity, blocking, rule_id, subject_entity_id, description, status, CAST(mitigation_json AS TEXT), resolved_by_kind, resolved_by_actor, waiver_reason, waived_by_actor, waived_by_role, CAST(created_at AS TEXT), CAST(resolved_at AS TEXT)
		 FROM op_issue_alert WHERE tenant_id = ? AND case_id = ? ORDER BY id`,
		tenantID, caseID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*IssueAlert
	for rows.Next() {
		issue, err := scanIssue(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, issue)
	}
	return out, rows.Err()
}

func (s *SQLStore) ListIssuesByRule(ctx context.Context, tenantID, ruleID string) ([]*IssueAlert, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, tenant_id, case_id, gap_kind, severity, blocking, rule_id, subject_entity_id, description, status, CAST(mitigation_json AS TEXT), resolved_by_kind, resolved_by_actor, waiver_reason, waived_by_actor, waived_by_role, CAST(created_at AS TEXT), CAST(resolved_at AS TEXT)
		 FROM op_issue_alert WHERE tenant_id = ? AND rule_id = ? ORDER BY id`,
		tenantID, ruleID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*IssueAlert
	for rows.Next() {
		issue, err := scanIssue(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, issue)
	}
	return out, rows.Err()
}

func (s *SQLStore) InsertProposal(ctx context.Context, p *ChangeProposal) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := s.lockUnsealedCaseForChildWrite(ctx, tx, p.TenantID, p.CaseID); err != nil {
		return err
	}
	if err := insertProposalTx(ctx, tx, p); err != nil {
		return err
	}
	return tx.Commit()
}

func insertProposalTx(ctx context.Context, tx *sqlutil.Tx, p *ChangeProposal) error {
	idJSON, _ := json.Marshal(p.IdentityFields)
	patchJSON, _ := json.Marshal(p.PatchProps)
	anchorsJSON, _ := json.Marshal(p.SourceAnchors)
	artsJSON, _ := json.Marshal(p.ArtifactIDs)
	res, err := tx.ExecContext(ctx,
		`INSERT INTO op_change_proposal (id, tenant_id, case_id, target_kind, target_type, target_entity_id, identity_fields, relation_from_id, relation_to_id, patch_props, source_anchors, artifact_ids, blocking, proposed_by_kind, proposed_by_id, status, adjudicated_by_kind, adjudicated_by_id, adjudication_note, applied_object_id, applied_version, created_at, adjudicated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT (tenant_id, id) DO NOTHING`,
		p.ID, p.TenantID, p.CaseID, p.TargetKind, p.TargetType, p.TargetEntityID,
		string(idJSON), p.RelationFromID, p.RelationToID, string(patchJSON),
		string(anchorsJSON), string(artsJSON), p.Blocking,
		p.ProposedByKind, p.ProposedByID, p.Status,
		p.AdjudicatedByKind, p.AdjudicatedByID, p.AdjudicationNote,
		p.AppliedObjectID, p.AppliedVersion,
		formatTime(p.CreatedAt), formatOptionalTime(p.AdjudicatedAt),
	)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return fmt.Errorf("%w: proposal %s/%s", ErrAlreadyExists, p.TenantID, p.ID)
	}
	return nil
}

func (s *SQLStore) ClaimOrResumeProposal(ctx context.Context, tenantID, proposalID, nextStatus, actorKind, actorID, note string, at time.Time) (bool, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()

	var caseID string
	if err := tx.QueryRowContext(ctx,
		`SELECT case_id FROM op_change_proposal WHERE tenant_id = ? AND id = ?`,
		tenantID, proposalID,
	).Scan(&caseID); err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}
		return false, err
	}
	if err := s.lockUnsealedCaseForChildWrite(ctx, tx, tenantID, caseID); err != nil {
		return false, err
	}

	// A bound proposal can only be accepted with a transaction-scoped grant.
	if nextStatus == schema.ProposalStatusApplying {
		var bound bool
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM action_proposal WHERE tenant_id=? AND proposal_id=?)", tenantID, proposalID).Scan(&bound); err != nil {
			return false, err
		}
		if bound {
			return false, ErrProposalStateConflict
		}
	}
	ts := formatTime(at)
	res, err := tx.ExecContext(ctx,
		`UPDATE op_change_proposal
		 SET status = ?, adjudicated_by_kind = ?, adjudicated_by_id = ?, adjudication_note = ?, adjudicated_at = ?
		 WHERE tenant_id = ? AND id = ? AND status = ?`,
		nextStatus, actorKind, actorID, note, ts,
		tenantID, proposalID, schema.ProposalStatusPending,
	)
	if err != nil {
		return false, err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	if affected == 1 {
		if err := tx.Commit(); err != nil {
			return false, err
		}
		return true, nil
	}

	if nextStatus == schema.ProposalStatusApplying {
		resumeRes, resumeErr := tx.ExecContext(ctx,
			`UPDATE op_change_proposal
			 SET adjudication_note = ?, adjudicated_at = ?
			 WHERE tenant_id = ? AND id = ? AND status = ? AND adjudicated_by_kind = ? AND adjudicated_by_id = ?`,
			note, ts, tenantID, proposalID, schema.ProposalStatusApplying, actorKind, actorID,
		)
		if resumeErr != nil {
			return false, resumeErr
		}
		if resumed, rErr := resumeRes.RowsAffected(); rErr == nil && resumed == 1 {
			if err := tx.Commit(); err != nil {
				return false, err
			}
			return true, nil
		}
	}
	return false, nil
}

func (s *SQLStore) ReleaseApplyingProposal(ctx context.Context, tenantID, proposalID string) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE op_change_proposal
		 SET status = ?, adjudicated_by_kind = '', adjudicated_by_id = '', adjudication_note = '', adjudicated_at = NULL
		 WHERE tenant_id = ? AND id = ? AND status = ?`,
		schema.ProposalStatusPending, tenantID, proposalID, schema.ProposalStatusApplying,
	)
	return err
}

func (s *SQLStore) CompleteAcceptedProposal(ctx context.Context, tenantID, proposalID, appliedObjectID string, appliedVersion int64, at time.Time) error {
	res, err := s.db.ExecContext(ctx,
		`UPDATE op_change_proposal
		 SET status = ?, applied_object_id = ?, applied_version = ?, adjudicated_at = ?
		 WHERE tenant_id = ? AND id = ? AND status = ?`,
		schema.ProposalStatusAccepted, appliedObjectID, appliedVersion, formatTime(at),
		tenantID, proposalID, schema.ProposalStatusApplying,
	)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected != 1 {
		return ErrProposalStateConflict
	}
	return nil
}

func (s *SQLStore) GetProposal(ctx context.Context, tenantID, proposalID string) (*ChangeProposal, error) {
	return getProposal(ctx, s.db, tenantID, proposalID)
}
func getProposal(ctx context.Context, q sqlutil.Executor, tenantID, proposalID string) (*ChangeProposal, error) {
	row := q.QueryRowContext(ctx,
		`SELECT id, tenant_id, case_id, target_kind, target_type, target_entity_id, COALESCE(CAST(identity_fields AS TEXT),'{}'), relation_from_id, relation_to_id, COALESCE(CAST(patch_props AS TEXT),'{}'), COALESCE(CAST(source_anchors AS TEXT),'[]'), COALESCE(CAST(artifact_ids AS TEXT),'[]'), blocking, proposed_by_kind, proposed_by_id, status, adjudicated_by_kind, adjudicated_by_id, adjudication_note, applied_object_id, applied_version, CAST(created_at AS TEXT), CAST(adjudicated_at AS TEXT)
		 FROM op_change_proposal WHERE tenant_id = ? AND id = ?`,
		tenantID, proposalID,
	)
	p, err := scanProposal(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return p, err
}

func (s *SQLStore) ListCaseProposals(ctx context.Context, tenantID, caseID string) ([]*ChangeProposal, error) {
	return queryCaseProposals(ctx, s.db, tenantID, caseID)
}

func queryCaseProposals(ctx context.Context, q sqlutil.Executor, tenantID, caseID string) ([]*ChangeProposal, error) {
	rows, err := q.QueryContext(ctx,
		`SELECT id, tenant_id, case_id, target_kind, target_type, target_entity_id, COALESCE(CAST(identity_fields AS TEXT),'{}'), relation_from_id, relation_to_id, COALESCE(CAST(patch_props AS TEXT),'{}'), COALESCE(CAST(source_anchors AS TEXT),'[]'), COALESCE(CAST(artifact_ids AS TEXT),'[]'), blocking, proposed_by_kind, proposed_by_id, status, adjudicated_by_kind, adjudicated_by_id, adjudication_note, applied_object_id, applied_version, CAST(created_at AS TEXT), CAST(adjudicated_at AS TEXT)
		 FROM op_change_proposal WHERE tenant_id = ? AND case_id = ? ORDER BY id`,
		tenantID, caseID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*ChangeProposal
	for rows.Next() {
		p, err := scanProposal(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

type scanner interface {
	Scan(dest ...any) error
}

func scanCase(sc scanner) (*DDCase, error) {
	var c DDCase
	var sealedAt sql.NullString
	var createdAt, updatedAt string
	if err := sc.Scan(&c.ID, &c.TenantID, &c.BranchOrgID, &c.SubjectEntityID, &c.Title,
		&c.OwnerActorID, &c.ReviewerActorID, &c.ReviewerAssignedBy, &c.Status, &c.SealedSnapshotDigest, &c.SealedModelVersion,
		&sealedAt, &createdAt, &updatedAt); err != nil {
		return nil, err
	}
	c.CreatedAt = parseStoredTime(createdAt)
	c.UpdatedAt = parseStoredTime(updatedAt)
	if sealedAt.Valid && strings.TrimSpace(sealedAt.String) != "" {
		t := parseStoredTime(sealedAt.String)
		c.SealedAt = &t
	}
	return &c, nil
}

func scanArtifact(sc scanner) (*DocumentArtifact, error) {
	var a DocumentArtifact
	var expiresAt sql.NullString
	var collectedAt, metaJSON, reuseJSON, createdAt, updatedAt string
	if err := sc.Scan(&a.ID, &a.TenantID, &a.CaseID, &a.MaterialCode, &a.ContentHash, &a.StorageURI,
		&collectedAt, &expiresAt, &a.Status, &metaJSON, &reuseJSON, &createdAt, &updatedAt); err != nil {
		return nil, err
	}
	a.CollectedAt = parseStoredTime(collectedAt)
	a.CreatedAt = parseStoredTime(createdAt)
	a.UpdatedAt = parseStoredTime(updatedAt)
	if expiresAt.Valid && strings.TrimSpace(expiresAt.String) != "" {
		t := parseStoredTime(expiresAt.String)
		a.ExpiresAt = &t
	}
	_ = json.Unmarshal([]byte(metaJSON), &a.Metadata)
	_ = json.Unmarshal([]byte(reuseJSON), &a.ReuseAuthorizedCases)
	return &a, nil
}

func scanIssue(sc scanner) (*IssueAlert, error) {
	var i IssueAlert
	var mitJSON, resolvedAt sql.NullString
	var createdAt string
	if err := sc.Scan(&i.ID, &i.TenantID, &i.CaseID, &i.GapKind, &i.Severity, &i.Blocking,
		&i.RuleID, &i.SubjectEntityID, &i.Description, &i.Status,
		&mitJSON, &i.ResolvedByKind, &i.ResolvedByActorID,
		&i.WaiverReason, &i.WaivedByActorID, &i.WaivedByRole,
		&createdAt, &resolvedAt); err != nil {
		return nil, err
	}
	i.CreatedAt = parseStoredTime(createdAt)
	if mitJSON.Valid && strings.TrimSpace(mitJSON.String) != "" && mitJSON.String != "null" {
		var m ThreeLayerMitigation
		if err := json.Unmarshal([]byte(mitJSON.String), &m); err == nil {
			i.Mitigation = &m
		}
	}
	if resolvedAt.Valid && strings.TrimSpace(resolvedAt.String) != "" {
		t := parseStoredTime(resolvedAt.String)
		i.ResolvedAt = &t
	}
	return &i, nil
}

func scanProposal(sc scanner) (*ChangeProposal, error) {
	var p ChangeProposal
	var idJSON, patchJSON, anchorsJSON, artsJSON, createdAt string
	var adjudicatedAt sql.NullString
	if err := sc.Scan(&p.ID, &p.TenantID, &p.CaseID, &p.TargetKind, &p.TargetType, &p.TargetEntityID,
		&idJSON, &p.RelationFromID, &p.RelationToID, &patchJSON, &anchorsJSON, &artsJSON,
		&p.Blocking, &p.ProposedByKind, &p.ProposedByID, &p.Status,
		&p.AdjudicatedByKind, &p.AdjudicatedByID, &p.AdjudicationNote,
		&p.AppliedObjectID, &p.AppliedVersion, &createdAt, &adjudicatedAt); err != nil {
		return nil, err
	}
	p.CreatedAt = parseStoredTime(createdAt)
	if adjudicatedAt.Valid && strings.TrimSpace(adjudicatedAt.String) != "" {
		t := parseStoredTime(adjudicatedAt.String)
		p.AdjudicatedAt = &t
	}
	_ = json.Unmarshal([]byte(idJSON), &p.IdentityFields)
	_ = json.Unmarshal([]byte(patchJSON), &p.PatchProps)
	_ = json.Unmarshal([]byte(anchorsJSON), &p.SourceAnchors)
	_ = json.Unmarshal([]byte(artsJSON), &p.ArtifactIDs)
	return &p, nil
}

func formatTime(t time.Time) string {
	if t.IsZero() {
		t = time.Now().UTC()
	}
	return t.UTC().Format(time.RFC3339Nano)
}

func formatOptionalTime(t *time.Time) any {
	if t == nil || t.IsZero() {
		return nil
	}
	return t.UTC().Format(time.RFC3339Nano)
}

func ParseStoredTimestamp(raw string) time.Time {
	return parseStoredTime(raw)
}

func parseStoredTime(raw string) time.Time {
	s := strings.TrimSpace(raw)
	for _, layout := range []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02 15:04:05.999999999-07:00",
		"2006-01-02 15:04:05.999999999-0700",
		"2006-01-02 15:04:05.999999999-07",
		"2006-01-02 15:04:05-07:00",
		"2006-01-02 15:04:05-0700",
		"2006-01-02 15:04:05-07",
		"2006-01-02 15:04:05.999999999",
		"2006-01-02 15:04:05",
	} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC()
		}
	}
	return time.Time{}
}

var _ Store = (*MemoryStore)(nil)
var _ Store = (*SQLStore)(nil)
