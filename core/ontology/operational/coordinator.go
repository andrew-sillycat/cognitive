package operational

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

type ModelProvider interface {
	CurrentModel() *schema.OntologyModel
}

type StaticModelProvider struct {
	Model *schema.OntologyModel
}

func (p StaticModelProvider) CurrentModel() *schema.OntologyModel { return p.Model }

type DomainMutationApplier interface {
	ApplyEntityProposal(ctx context.Context, proposal *ChangeProposal) (objectID string, version int64, err error)
	ApplyRelationProposal(ctx context.Context, proposal *ChangeProposal) (relationID string, err error)
}

type Coordinator struct {
	models  ModelProvider
	store   Store
	applier DomainMutationApplier
	nowFn   func() time.Time
}

func NewCoordinator(models ModelProvider, store Store, applier DomainMutationApplier) *Coordinator {
	return &Coordinator{
		models:  models,
		store:   store,
		applier: applier,
		nowFn:   func() time.Time { return time.Now().UTC() },
	}
}

func (c *Coordinator) WithClock(nowFn func() time.Time) *Coordinator {
	if nowFn != nil {
		c.nowFn = nowFn
	}
	return c
}

func (c *Coordinator) Store() Store { return c.store }

// --- 1. DDCase 尽调案卷状态机、支行机构物理隔离与封签门禁 ---

func (c *Coordinator) CreateCase(ctx context.Context, ddCase *DDCase) (*DDCase, error) {
	_, spec, err := c.activeSpec()
	if err != nil {
		return nil, err
	}
	if ddCase == nil || strings.TrimSpace(ddCase.ID) == "" || strings.TrimSpace(ddCase.TenantID) == "" ||
		strings.TrimSpace(ddCase.SubjectEntityID) == "" || strings.TrimSpace(ddCase.OwnerActorID) == "" {
		return nil, validationErr("case id, tenant_id, subject_entity_id and owner_actor_id are required")
	}

	out := cloneCase(ddCase)
	out.ID = strings.TrimSpace(out.ID)
	out.TenantID = strings.TrimSpace(out.TenantID)
	out.BranchOrgID = strings.TrimSpace(out.BranchOrgID)
	out.OwnerActorID = strings.TrimSpace(out.OwnerActorID)
	out.ReviewerActorID = strings.TrimSpace(out.ReviewerActorID)
	out.ReviewerAssignedBy = strings.TrimSpace(out.ReviewerAssignedBy)

	// B1: 若调用上下文绑定了已认证支行，强制对齐并拦截跨支行建案。
	if callerBranch, hasCaller := CallerBranchFromContext(ctx); hasCaller {
		if out.BranchOrgID == "" {
			out.BranchOrgID = callerBranch
		}
		if spec.CasePolicy.IsolationScope == schema.CaseIsolationBranchOrg {
			if callerBranch == "" || out.BranchOrgID != callerBranch {
				return nil, ErrCrossBranchAccessDenied
			}
		}
	}
	if spec.CasePolicy.IsolationScope == schema.CaseIsolationBranchOrg && out.BranchOrgID == "" {
		return nil, validationErr("branch_org_id is required when isolation_scope=%q", schema.CaseIsolationBranchOrg)
	}
	if spec.CasePolicy.RequireSoDReviewer && out.ReviewerActorID != "" {
		// M1: 开启 SoD 时禁止主办建案时自挑审核人；必须提供异人的 ReviewerAssignedBy 或后续经 AssignReviewer 由主管指派。
		if out.ReviewerActorID == out.OwnerActorID || out.ReviewerAssignedBy == "" || out.ReviewerAssignedBy == out.OwnerActorID {
			return nil, ErrSoDViolation
		}
	}

	now := c.nowFn()
	if out.Status == "" {
		out.Status = schema.CaseStatusDraft
	}
	if out.Status != schema.CaseStatusDraft {
		return nil, validationErr("new dd_case must start in %q status", schema.CaseStatusDraft)
	}
	out.SealedSnapshotDigest = ""
	out.SealedModelVersion = ""
	out.SealedAt = nil
	out.CreatedAt = now
	out.UpdatedAt = now
	if err := c.store.InsertCase(ctx, out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetCaseForBranch 按租户与支行机构隔离策略读取案卷；在 branch_org 隔离下调用方支行为空或跨支行一律拒绝（B1）。
func (c *Coordinator) GetCaseForBranch(ctx context.Context, tenantID, callerBranchOrgID, caseID string) (*DDCase, error) {
	_, spec, err := c.activeSpec()
	if err != nil {
		return nil, err
	}
	return c.getCaseWithSpec(ctx, spec, tenantID, callerBranchOrgID, caseID)
}

func (c *Coordinator) getCaseWithSpec(ctx context.Context, spec schema.OperationalSpecDef, tenantID, callerBranchOrgID, caseID string) (*DDCase, error) {
	ddCase, err := c.store.GetCase(ctx, tenantID, caseID)
	if err != nil {
		return nil, err
	}
	if ddCase == nil {
		return nil, ErrCaseNotFound
	}
	if spec.CasePolicy.IsolationScope == schema.CaseIsolationBranchOrg {
		callerBranch := strings.TrimSpace(callerBranchOrgID)
		if ctxBranch, hasCtx := CallerBranchFromContext(ctx); hasCtx {
			callerBranch = ctxBranch
		}
		if callerBranch == "" || ddCase.BranchOrgID != callerBranch {
			return nil, ErrCrossBranchAccessDenied
		}
	}
	return ddCase, nil
}

// AssignReviewer 指派独立审核人（M1 + B1）：
//  1. 校验调用者所属支行与案卷一致；
//  2. 开启 RequireSoDReviewer 时，严禁案卷主办 OwnerActorID 自己挑选/指派审核人，指派人 assignerActorID 必须异于 OwnerActorID，且审核人异于 OwnerActorID；
//  3. 记录 ReviewerAssignedBy，且当案卷已有 Pending/Applying 在途提案时物理锁死禁止中途换人！
func (c *Coordinator) AssignReviewer(ctx context.Context, tenantID, caseID, assignerActorID, reviewerActorID string) (*DDCase, error) {
	_, spec, err := c.activeSpec()
	if err != nil {
		return nil, err
	}
	assignerActorID = strings.TrimSpace(assignerActorID)
	reviewerActorID = strings.TrimSpace(reviewerActorID)
	if assignerActorID == "" || reviewerActorID == "" {
		return nil, validationErr("assigner_actor_id and reviewer_actor_id are required")
	}
	ddCase, err := c.mustMutableCase(ctx, spec, tenantID, caseID)
	if err != nil {
		return nil, err
	}
	if spec.CasePolicy.RequireSoDReviewer {
		if assignerActorID == ddCase.OwnerActorID {
			return nil, fmt.Errorf("%w: case owner %q cannot self-assign reviewer", ErrSoDViolation, assignerActorID)
		}
		if reviewerActorID == ddCase.OwnerActorID {
			return nil, fmt.Errorf("%w: case owner %q cannot act as independent reviewer", ErrSoDViolation, reviewerActorID)
		}
	}
	now := c.nowFn()
	if err := c.store.AssignCaseReviewerAtomic(ctx, tenantID, caseID, reviewerActorID, assignerActorID, now); err != nil {
		return nil, err
	}
	return c.store.GetCase(ctx, tenantID, caseID)
}

// GetCaseDossier 按租户与支行机构隔离策略读取完整尽调卷宗（案卷 + 收件原件 + 问题单 + 变更提案 + 封签就绪度诊断）。
func (c *Coordinator) GetCaseDossier(ctx context.Context, tenantID, callerBranchOrgID, caseID string) (*CaseDossier, error) {
	_, spec, err := c.activeSpec()
	if err != nil {
		return nil, err
	}
	ddCase, err := c.getCaseWithSpec(ctx, spec, tenantID, callerBranchOrgID, caseID)
	if err != nil {
		return nil, err
	}
	artifacts, err := c.store.ListCaseArtifacts(ctx, tenantID, caseID)
	if err != nil {
		return nil, err
	}
	if artifacts == nil {
		artifacts = []*DocumentArtifact{}
	}
	issues, err := c.store.ListCaseIssues(ctx, tenantID, caseID)
	if err != nil {
		return nil, err
	}
	if issues == nil {
		issues = []*IssueAlert{}
	}
	proposals, err := c.store.ListCaseProposals(ctx, tenantID, caseID)
	if err != nil {
		return nil, err
	}
	if proposals == nil {
		proposals = []*ChangeProposal{}
	}

	readiness := SealReadiness{
		HasIndependentReviewer: !spec.CasePolicy.RequireSoDReviewer ||
			(strings.TrimSpace(ddCase.ReviewerActorID) != "" && ddCase.ReviewerActorID != ddCase.OwnerActorID),
		ValidStatusForSeal: ddCase.Status == schema.CaseStatusInReview ||
			ddCase.Status == schema.CaseStatusMitigating ||
			ddCase.Status == schema.CaseStatusReadyToSeal,
		Blockers: []string{},
	}
	if ddCase.Status == schema.CaseStatusSealed {
		readiness.Blockers = append(readiness.Blockers, "案卷已完成封签锁定")
	} else {
		if !readiness.ValidStatusForSeal {
			readiness.Blockers = append(readiness.Blockers, fmt.Sprintf("当前状态为 %s，需推进至 InReview / Mitigating / ReadyToSeal", ddCase.Status))
		}
		if !readiness.HasIndependentReviewer {
			readiness.Blockers = append(readiness.Blockers, "尚未由主管指派异人独立复核人（SoD）")
		}
	}
	for _, iss := range issues {
		if iss.IsUnresolvedBlocking() {
			readiness.UnresolvedBlockingIssues++
			readiness.Blockers = append(readiness.Blockers, fmt.Sprintf("阻断级问题单 %s (%s) 尚未核销或豁免", iss.ID, iss.GapKind))
		}
	}
	for _, p := range proposals {
		if p.Status == schema.ProposalStatusPending || p.Status == schema.ProposalStatusApplying {
			readiness.InflightProposals++
			readiness.Blockers = append(readiness.Blockers, fmt.Sprintf("变更提案单 %s 处于 %s 未决状态", p.ID, p.Status))
		}
	}
	if ddCase.Status != schema.CaseStatusSealed {
		readiness.Blockers = append(readiness.Blockers, materialBlockers(spec, ddCase, artifacts, c.nowFn())...)
	}
	readiness.Ready = len(readiness.Blockers) == 0 && ddCase.Status != schema.CaseStatusSealed &&
		readiness.ValidStatusForSeal &&
		readiness.HasIndependentReviewer &&
		readiness.UnresolvedBlockingIssues == 0 &&
		readiness.InflightProposals == 0

	return &CaseDossier{
		Case:          ddCase,
		Artifacts:     artifacts,
		Issues:        issues,
		Proposals:     proposals,
		SealReadiness: readiness,
	}, nil
}

// ListCasesForBranch 按租户与生效隔离策略列出案卷：branch_org 隔离下强制按非空调用方支行过滤；tenant 隔离下返回全租户可见案卷（Minor 4）。
func (c *Coordinator) ListCasesForBranch(ctx context.Context, tenantID, callerBranchOrgID string) ([]*DDCase, error) {
	_, spec, err := c.activeSpec()
	if err != nil {
		return nil, err
	}
	if spec.CasePolicy.IsolationScope != schema.CaseIsolationBranchOrg {
		return c.store.ListCases(ctx, tenantID, "")
	}
	callerBranch := strings.TrimSpace(callerBranchOrgID)
	if ctxBranch, hasCtx := CallerBranchFromContext(ctx); hasCtx {
		callerBranch = ctxBranch
	}
	if callerBranch == "" {
		return nil, ErrCrossBranchAccessDenied
	}
	return c.store.ListCases(ctx, tenantID, callerBranch)
}

func (c *Coordinator) AdvanceCaseStatus(ctx context.Context, tenantID, caseID, nextStatus string) (*DDCase, error) {
	_, spec, err := c.activeSpec()
	if err != nil {
		return nil, err
	}
	if nextStatus == schema.CaseStatusSealed {
		return nil, validationErr("use SealCase to transition into Sealed status")
	}
	ddCase, err := c.mustMutableCase(ctx, spec, tenantID, caseID)
	if err != nil {
		return nil, err
	}
	if !validCaseTransition(ddCase.Status, nextStatus) {
		return nil, validationErr("invalid dd_case status transition %s -> %s", ddCase.Status, nextStatus)
	}
	requireReviewer := nextStatus == schema.CaseStatusReadyToSeal && spec.CasePolicy.RequireSoDReviewer
	return c.store.AdvanceCaseStatusAtomic(ctx, tenantID, caseID, ddCase.Status, nextStatus, requireReviewer, c.nowFn())
}

// SealCase 执行案卷封签强门禁（B1 + MA-1 存储层排他行锁内重读与摘要计算）：
//  1. 校验调用者所属支行与案卷一致；
//  2. 校验独立审核人本人执行封签；
//  3. 进入 SealCaseAtomic：排他锁定案卷行（FOR UPDATE），在锁内读取全部原件/问题单/提案，核验零阻断问题单与零未决提案后计算摘要并原子封签提交！
func (c *Coordinator) SealCase(ctx context.Context, tenantID, caseID, sealingActorID string) (*DDCase, error) {
	model, spec, err := c.activeSpec()
	if err != nil {
		return nil, err
	}
	ddCase, err := c.mustMutableCase(ctx, spec, tenantID, caseID)
	if err != nil {
		return nil, err
	}
	if ddCase.Status != schema.CaseStatusReadyToSeal && ddCase.Status != schema.CaseStatusInReview && ddCase.Status != schema.CaseStatusMitigating {
		return nil, validationErr("cannot seal dd_case from status %q", ddCase.Status)
	}
	if spec.CasePolicy.RequireSoDReviewer {
		if strings.TrimSpace(ddCase.ReviewerActorID) == "" || ddCase.ReviewerActorID == ddCase.OwnerActorID {
			return nil, ErrSoDViolation
		}
		if strings.TrimSpace(sealingActorID) == "" || sealingActorID == ddCase.OwnerActorID || sealingActorID != ddCase.ReviewerActorID {
			return nil, fmt.Errorf("%w: sealing actor %q must be the assigned independent reviewer %q",
				ErrSoDViolation, sealingActorID, ddCase.ReviewerActorID)
		}
	}

	now := c.nowFn()
	return c.store.SealCaseAtomic(ctx, tenantID, caseID, now, func(lockedCase *DDCase, artifacts []*DocumentArtifact, issues []*IssueAlert, proposals []*ChangeProposal) (string, error) {
		if lockedCase.Status != schema.CaseStatusReadyToSeal && lockedCase.Status != schema.CaseStatusInReview && lockedCase.Status != schema.CaseStatusMitigating {
			return "", validationErr("cannot seal dd_case from status %q", lockedCase.Status)
		}
		if spec.CasePolicy.RequireSoDReviewer {
			if strings.TrimSpace(lockedCase.ReviewerActorID) == "" || lockedCase.ReviewerActorID != sealingActorID {
				return "", ErrSoDViolation
			}
		}
		if c.models.CurrentModel() != model {
			return "", ErrCaseSealBlocked
		}
		if missing := materialBlockers(spec, lockedCase, artifacts, c.nowFn()); len(missing) > 0 {
			return "", fmt.Errorf("%w: %s", ErrCaseSealBlocked, strings.Join(missing, "、"))
		}
		lockedCase.SealedModelVersion = model.Version
		return computeCaseSealDigest(model.Version, lockedCase, artifacts, issues, proposals), nil
	})
}

// CaseActionLogRecord carries a committed formal action row recorded in action_log
// for a due-diligence case so sealed case reports can recover historical inputs
// and derivations automatically without caller-supplied facts.
type CaseActionLogRecord struct {
	LogID           string          `json:"log_id"`
	TxSeq           int64           `json:"tx_seq"`
	ActionID        string          `json:"action_id"`
	ActionName      string          `json:"action_name"`
	ActionVersion   string          `json:"action_version"`
	ModelVersion    string          `json:"model_version"`
	ProposalID      string          `json:"proposal_id"`
	TriggeredByRule string          `json:"triggered_by_rule"`
	Approver        string          `json:"approver"`
	Reason          string          `json:"reason"`
	CommandID       string          `json:"command_id"`
	PreflightDigest string          `json:"preflight_digest"`
	TypedParameters json.RawMessage `json:"typed_parameters,omitempty"`
	DecisionBasis   json.RawMessage `json:"decision_basis,omitempty"`
	AtomicChangeset json.RawMessage `json:"atomic_changeset,omitempty"`
}

func nilIfEmptySlice[T any](in []T) []T {
	if len(in) == 0 {
		return nil
	}
	return in
}

// VerifySealedCaseDossier enforces tenant and branch-org isolation, verifies the
// case is in Sealed status, and independently recomputes SealedSnapshotDigest
// against the persisted case, artifacts, issues, and proposals.
func (c *Coordinator) VerifySealedCaseDossier(ctx context.Context, tenantID, callerBranchOrgID, caseID string) (*CaseDossier, []CaseActionLogRecord, error) {
	dossier, err := c.GetCaseDossier(ctx, tenantID, callerBranchOrgID, caseID)
	if err != nil {
		return nil, nil, err
	}
	if dossier.Case == nil || dossier.Case.Status != schema.CaseStatusSealed || strings.TrimSpace(dossier.Case.SealedSnapshotDigest) == "" {
		return nil, nil, ErrCaseNotSealed
	}

	var actions []CaseActionLogRecord
	if sqlStore, ok := c.store.(*SQLStore); ok {
		rows, qErr := sqlStore.db.QueryContext(ctx,
			`SELECT log_id, COALESCE(tx_seq,0), action_id, COALESCE(action_name,''), COALESCE(action_version,''),
			        COALESCE(model_version,''), COALESCE(capability_run_id,''), COALESCE(triggered_by_rule,''),
			        COALESCE(approver,''), COALESCE(reason,''), COALESCE(command_id,''), COALESCE(preflight_digest,''),
			        COALESCE(typed_parameters,'{}'), COALESCE(decision_basis,'{}'), COALESCE(atomic_changeset,'{}')
			 FROM action_log WHERE tenant_id = ? AND case_id = ? AND status = 'applied' ORDER BY tx_seq ASC, log_id ASC`,
			tenantID, caseID,
		)
		if qErr != nil {
			return nil, nil, qErr
		}
		defer rows.Close()
		for rows.Next() {
			var rec CaseActionLogRecord
			var paramsRaw, basisRaw, changesRaw string
			if sErr := rows.Scan(
				&rec.LogID, &rec.TxSeq, &rec.ActionID, &rec.ActionName, &rec.ActionVersion,
				&rec.ModelVersion, &rec.ProposalID, &rec.TriggeredByRule,
				&rec.Approver, &rec.Reason, &rec.CommandID, &rec.PreflightDigest,
				&paramsRaw, &basisRaw, &changesRaw,
			); sErr != nil {
				return nil, nil, sErr
			}
			rec.TypedParameters = json.RawMessage(paramsRaw)
			rec.DecisionBasis = json.RawMessage(basisRaw)
			rec.AtomicChangeset = json.RawMessage(changesRaw)
			actions = append(actions, rec)
		}
		if rErr := rows.Err(); rErr != nil {
			return nil, nil, rErr
		}
	}

	pinnedModelVer := strings.TrimSpace(dossier.Case.SealedModelVersion)
	if pinnedModelVer == "" && len(actions) > 0 {
		pinnedModelVer = strings.TrimSpace(actions[len(actions)-1].ModelVersion)
	}
	if pinnedModelVer != "" {
		recomputed := computeCaseSealDigest(
			pinnedModelVer,
			dossier.Case,
			nilIfEmptySlice(dossier.Artifacts),
			nilIfEmptySlice(dossier.Issues),
			nilIfEmptySlice(dossier.Proposals),
		)
		if recomputed != dossier.Case.SealedSnapshotDigest {
			return nil, nil, fmt.Errorf("%w: expected %s, recomputed %s", ErrSealedDigestTampered, dossier.Case.SealedSnapshotDigest, recomputed)
		}
		dossier.Case.SealedModelVersion = pinnedModelVer
	}
	return dossier, actions, nil
}

// --- 2. DocumentArtifact 收件文档生命周期（强制新鲜度上限 Minor 2）、时效计算与同租户跨案授权 ---

func (c *Coordinator) RegisterArtifact(ctx context.Context, art *DocumentArtifact) (*DocumentArtifact, error) {
	model, spec, err := c.activeSpec()
	if err != nil {
		return nil, err
	}
	if art == nil || strings.TrimSpace(art.ID) == "" || strings.TrimSpace(art.TenantID) == "" ||
		strings.TrimSpace(art.CaseID) == "" || strings.TrimSpace(art.MaterialCode) == "" ||
		strings.TrimSpace(art.ContentHash) == "" || strings.TrimSpace(art.StorageURI) == "" {
		return nil, validationErr("artifact id, tenant_id, case_id, material_code, content_hash and storage_uri are required")
	}
	if _, err := c.mustMutableCase(ctx, spec, art.TenantID, art.CaseID); err != nil {
		return nil, err
	}
	if !art.HasOwnSource() {
		return nil, ErrArtifactInvalidOrUnauthorized
	}

	var matDef *schema.MaterialSpecDef
	for i := range model.MaterialCatalog {
		if model.MaterialCatalog[i].Code == art.MaterialCode {
			matDef = &model.MaterialCatalog[i]
			break
		}
	}
	if (spec.ArtifactPolicy.EnforceMaterialCatalog || len(model.MaterialCatalog) > 0) && matDef == nil {
		return nil, fmt.Errorf("%w: %q", ErrMaterialCatalogViolation, art.MaterialCode)
	}

	now := c.nowFn()
	out := cloneArtifact(art)
	// MA-2: 登记原件时强制剥离客户端可能夹带的跨案复用授权列表与系统审计元数据，复用授权唯一合法通道为 AuthorizeCrossCaseReuse！
	out.ReuseAuthorizedCases = nil
	if out.Metadata != nil {
		delete(out.Metadata, "last_reuse_authorized_by")
	}
	if out.CollectedAt.IsZero() {
		out.CollectedAt = now
	}
	// Minor 2: 拒绝伪造未来采集时间绕过时效门禁。
	if out.CollectedAt.After(now.Add(5 * time.Minute)) {
		return nil, validationErr("collected_at %s cannot be in the future", out.CollectedAt.Format(time.RFC3339))
	}
	// Minor 2: 按 MaterialCatalog.MaxAgeDays 强制封顶 ExpiresAt，禁止客户端自传远期时间绕过新鲜度上限。
	if matDef != nil && matDef.MaxAgeDays > 0 {
		maxExp := out.CollectedAt.Add(time.Duration(matDef.MaxAgeDays) * 24 * time.Hour)
		if out.ExpiresAt == nil || out.ExpiresAt.After(maxExp) {
			out.ExpiresAt = &maxExp
		}
	}
	switch out.Status {
	case "":
		out.Status = schema.ArtifactStatusValid
	case schema.ArtifactStatusUploaded, schema.ArtifactStatusParsed, schema.ArtifactStatusValid:
	default:
		return nil, validationErr("new artifact cannot be registered in status %q", out.Status)
	}
	delete(out.Metadata, "verified_by")
	delete(out.Metadata, "verified_at")
	delete(out.Metadata, "verified_hash")
	if slices.Contains(spec.CasePolicy.RequiredMaterials, out.MaterialCode) {
		out.Status = schema.ArtifactStatusUploaded
	}
	if out.IsExpiredAt(now) {
		return nil, fmt.Errorf("%w: artifact %s (material %s) collected at %s is already expired",
			ErrArtifactInvalidOrUnauthorized, out.ID, out.MaterialCode, out.CollectedAt.Format(time.RFC3339))
	}
	out.CreatedAt = now
	out.UpdatedAt = now
	if err := c.store.InsertArtifact(ctx, out); err != nil {
		return nil, err
	}
	return out, nil
}

// AuthorizeCrossCaseReuse 授予同租户另一案卷复用本原件的显式权限（校验支行隔离并记录授权人）。
func (c *Coordinator) AuthorizeCrossCaseReuse(ctx context.Context, tenantID, artifactID, targetCaseID, authorizedByActorID string) (*DocumentArtifact, error) {
	_, spec, err := c.activeSpec()
	if err != nil {
		return nil, err
	}
	if !spec.ArtifactPolicy.AllowCrossCaseReuseAuth {
		return nil, fmt.Errorf("%w: cross-case artifact reuse is disabled by policy", ErrArtifactInvalidOrUnauthorized)
	}
	authorizedByActorID = strings.TrimSpace(authorizedByActorID)
	if authorizedByActorID == "" {
		return nil, validationErr("authorized_by_actor_id is required")
	}
	targetCase, err := c.mustMutableCase(ctx, spec, tenantID, targetCaseID)
	if err != nil {
		return nil, err
	}
	art, err := c.store.GetArtifact(ctx, tenantID, artifactID)
	if err != nil {
		return nil, err
	}
	if art == nil || !art.HasOwnSource() || art.Status != schema.ArtifactStatusValid || art.IsExpiredAt(c.nowFn()) {
		return nil, ErrArtifactInvalidOrUnauthorized
	}
	// B1: 在 branch_org 隔离下，源原件所属案卷同样必须属于同一支行，防止跨支行捞取原件。
	if spec.CasePolicy.IsolationScope == schema.CaseIsolationBranchOrg {
		srcCase, srcErr := c.store.GetCase(ctx, tenantID, art.CaseID)
		if srcErr != nil {
			return nil, srcErr
		}
		if srcCase == nil || srcCase.BranchOrgID != targetCase.BranchOrgID {
			return nil, ErrCrossBranchAccessDenied
		}
	}
	if !slices.Contains(art.ReuseAuthorizedCases, targetCaseID) {
		art.ReuseAuthorizedCases = append(art.ReuseAuthorizedCases, targetCaseID)
	}
	if art.Metadata == nil {
		art.Metadata = make(map[string]string)
	}
	art.Metadata["last_reuse_authorized_by"] = authorizedByActorID
	art.UpdatedAt = c.nowFn()
	if err := c.store.UpdateArtifact(ctx, art); err != nil {
		return nil, err
	}
	return art, nil
}

// --- 3. IssueAlert 风险预警与缺口问题单三层缓释、特批豁免及豁免率遥测 ---

func (c *Coordinator) OpenIssue(ctx context.Context, issue *IssueAlert) (*IssueAlert, error) {
	_, spec, err := c.activeSpec()
	if err != nil {
		return nil, err
	}
	if issue == nil || strings.TrimSpace(issue.ID) == "" || strings.TrimSpace(issue.TenantID) == "" ||
		strings.TrimSpace(issue.CaseID) == "" || strings.TrimSpace(issue.Description) == "" {
		return nil, validationErr("issue id, tenant_id, case_id and description are required")
	}
	switch issue.GapKind {
	case schema.GapKindDataGap, schema.GapKindConflictGap, schema.GapKindRiskAlert, schema.GapKindDecisionGap:
	default:
		return nil, validationErr("invalid gap_kind %q", issue.GapKind)
	}
	if _, err := c.mustMutableCase(ctx, spec, issue.TenantID, issue.CaseID); err != nil {
		return nil, err
	}
	now := c.nowFn()
	out := cloneIssue(issue)
	// MI-3: 新登记问题单强制剥离请求体可能夹带的结案与豁免审计字段。
	out.Mitigation = nil
	out.ResolvedByKind = ""
	out.ResolvedByActorID = ""
	out.WaiverReason = ""
	out.WaivedByActorID = ""
	out.WaivedByRole = ""
	out.ResolvedAt = nil
	if out.Severity == "" {
		out.Severity = SeverityMedium
	}
	if IsHighRiskSeverity(out.Severity) || out.GapKind == schema.GapKindConflictGap || out.GapKind == schema.GapKindDecisionGap {
		out.Blocking = true
	}
	out.Status = schema.IssueStatusOpen
	out.CreatedAt = now
	if err := c.store.InsertIssue(ctx, out); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *Coordinator) ResolveIssue(ctx context.Context, tenantID, issueID, actorKind, actorID string, mitigation *ThreeLayerMitigation) (*IssueAlert, error) {
	_, spec, err := c.activeSpec()
	if err != nil {
		return nil, err
	}
	actorKind = strings.TrimSpace(actorKind)
	actorID = strings.TrimSpace(actorID)
	if !schema.ValidActorKind(actorKind) || actorID == "" {
		return nil, validationErr("valid resolver actor_kind and actor_id are required")
	}
	issue, err := c.store.GetIssue(ctx, tenantID, issueID)
	if err != nil {
		return nil, err
	}
	if issue == nil {
		return nil, validationErr("issue %q not found", issueID)
	}
	if _, err := c.mustMutableCase(ctx, spec, tenantID, issue.CaseID); err != nil {
		return nil, err
	}
	if (issue.GapKind == schema.GapKindConflictGap || issue.GapKind == schema.GapKindDecisionGap) && actorKind != schema.ActorKindHuman {
		return nil, fmt.Errorf("%w: %s issue %q requires human resolution", ErrHumanAdjudicationRequired, issue.GapKind, issueID)
	}
	if spec.IssuePolicy.RequireThreeLayerMitigationOnHighRisk && (IsHighRiskSeverity(issue.Severity) || issue.IsUnresolvedBlocking()) {
		if !mitigation.IsComplete() {
			return nil, ErrThreeLayerMitigationRequired
		}
	}
	now := c.nowFn()
	issue.Mitigation = mitigation
	issue.ResolvedByKind = actorKind
	issue.ResolvedByActorID = actorID
	issue.Status = schema.IssueStatusResolved
	issue.ResolvedAt = &now
	if err := c.store.UpdateOpenIssue(ctx, issue); err != nil {
		return nil, err
	}
	return issue, nil
}

func (c *Coordinator) WaiveIssue(ctx context.Context, tenantID, issueID, actorKind, actorID, actorRole, reason string) (*IssueAlert, error) {
	_, spec, err := c.activeSpec()
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(actorKind) != schema.ActorKindHuman || strings.TrimSpace(actorID) == "" || strings.TrimSpace(reason) == "" {
		return nil, ErrWaiverUnauthorized
	}
	if len(spec.IssuePolicy.WaiverApproverRoles) > 0 && !slices.Contains(spec.IssuePolicy.WaiverApproverRoles, strings.TrimSpace(actorRole)) {
		return nil, fmt.Errorf("%w: role %q not in waiver_approver_roles %v",
			ErrWaiverUnauthorized, actorRole, spec.IssuePolicy.WaiverApproverRoles)
	}
	issue, err := c.store.GetIssue(ctx, tenantID, issueID)
	if err != nil {
		return nil, err
	}
	if issue == nil {
		return nil, validationErr("issue %q not found", issueID)
	}
	if _, err := c.mustMutableCase(ctx, spec, tenantID, issue.CaseID); err != nil {
		return nil, err
	}
	now := c.nowFn()
	issue.Status = schema.IssueStatusWaived
	issue.WaiverReason = strings.TrimSpace(reason)
	issue.WaivedByActorID = strings.TrimSpace(actorID)
	issue.WaivedByRole = strings.TrimSpace(actorRole)
	issue.ResolvedAt = &now
	if err := c.store.UpdateOpenIssue(ctx, issue); err != nil {
		return nil, err
	}
	return issue, nil
}

func (c *Coordinator) EvaluateRuleWaiverTelemetry(ctx context.Context, tenantID, ruleID string) (*RuleWaiverTelemetry, error) {
	_, spec, err := c.activeSpec()
	if err != nil {
		return nil, err
	}
	issues, err := c.store.ListIssuesByRule(ctx, tenantID, ruleID)
	if err != nil {
		return nil, err
	}
	totalClosed := 0
	waivedCount := 0
	for _, issue := range issues {
		switch issue.Status {
		case schema.IssueStatusResolved:
			totalClosed++
		case schema.IssueStatusWaived:
			totalClosed++
			waivedCount++
		}
	}
	threshold := 0.20
	if raw := strings.TrimSpace(spec.IssuePolicy.HighWaiverRateThreshold); raw != "" {
		if parsed, parseErr := strconv.ParseFloat(raw, 64); parseErr == nil {
			threshold = parsed
		}
	}
	rate := 0.0
	if totalClosed > 0 {
		rate = float64(waivedCount) / float64(totalClosed)
	}
	return &RuleWaiverTelemetry{
		TenantID:             tenantID,
		RuleID:               ruleID,
		TotalClosed:          totalClosed,
		WaivedCount:          waivedCount,
		WaiverRate:           rate,
		Threshold:            threshold,
		RequiresPolicyReview: totalClosed > 0 && rate > threshold,
	}, nil
}

// --- 4. ChangeProposal 唯一受控变更提案单与写门禁闭环 ---

func (c *Coordinator) SubmitProposal(ctx context.Context, p *ChangeProposal) (*ChangeProposal, error) {
	out, err := c.prepareProposal(ctx, p)
	if err != nil {
		return nil, err
	}
	if err := c.store.InsertProposal(ctx, out); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *Coordinator) prepareProposal(ctx context.Context, p *ChangeProposal) (*ChangeProposal, error) {
	model, spec, err := c.activeSpec()
	if err != nil {
		return nil, err
	}
	if p == nil || strings.TrimSpace(p.ID) == "" || strings.TrimSpace(p.TenantID) == "" ||
		strings.TrimSpace(p.CaseID) == "" || strings.TrimSpace(p.TargetType) == "" ||
		strings.TrimSpace(p.ProposedByID) == "" || !schema.ValidActorKind(p.ProposedByKind) {
		return nil, validationErr("proposal id, tenant_id, case_id, target_type and valid proposed_by_kind/id are required")
	}
	if schema.IsReservedOperationalTypeName(p.TargetType) {
		return nil, ErrOperationalObjectInDomainGate
	}
	switch p.TargetKind {
	case ProposalTargetEntity:
		et, ok := model.EntityTypes[p.TargetType]
		if !ok {
			return nil, validationErr("target entity_type %q not declared in ontology", p.TargetType)
		}
		if et.ObjectKind == schema.ObjectKindOperational {
			return nil, ErrOperationalObjectInDomainGate
		}
	case ProposalTargetRelation:
		found := false
		for _, rel := range model.Relations {
			if rel.Type == p.TargetType {
				if rel.LinkKind == schema.LinkKindDerivedClue {
					return nil, validationErr("derived_clue relation %q cannot be mutated via ChangeProposal", p.TargetType)
				}
				found = true
				break
			}
		}
		if !found {
			return nil, validationErr("target relation_type %q not declared in ontology", p.TargetType)
		}
		if strings.TrimSpace(p.RelationFromID) == "" || strings.TrimSpace(p.RelationToID) == "" {
			return nil, validationErr("relation_from_id and relation_to_id are required for relation proposal")
		}
	default:
		return nil, validationErr("target_kind %q must be %q or %q", p.TargetKind, ProposalTargetEntity, ProposalTargetRelation)
	}
	if _, err := c.mustMutableCase(ctx, spec, p.TenantID, p.CaseID); err != nil {
		return nil, err
	}

	out := cloneProposal(p)
	// M4: 缺省一律按阻断级（Blocking=true）处理；高风险写门禁模式下物理锁定 Blocking=true。
	isHighRisk := model.Governance != nil && strings.TrimSpace(model.Governance.RiskTier) == schema.RiskTierHighRiskDecision
	if isHighRisk || spec.ProposalPolicy.EnforceProposalWriteGate {
		out.Blocking = true
	} else {
		out.Blocking = !p.NonBlocking
	}
	out.Status = schema.ProposalStatusPending
	out.AdjudicatedByKind = ""
	out.AdjudicatedByID = ""
	out.AdjudicationNote = ""
	out.AppliedObjectID = ""
	out.AppliedVersion = 0
	out.AdjudicatedAt = nil
	out.CreatedAt = c.nowFn()
	if out.PatchProps == nil {
		out.PatchProps = make(map[string]any)
	}
	return out, nil
}

func (c *Coordinator) RejectProposal(ctx context.Context, tenantID, proposalID, actorKind, actorID, note string) (*ChangeProposal, error) {
	actorKind = strings.TrimSpace(actorKind)
	actorID = strings.TrimSpace(actorID)
	if !schema.ValidActorKind(actorKind) || actorID == "" {
		return nil, validationErr("valid adjudicator kind and id are required")
	}
	_, spec, err := c.activeSpec()
	if err != nil {
		return nil, err
	}
	p, err := c.store.GetProposal(ctx, tenantID, proposalID)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, validationErr("proposal %q not found", proposalID)
	}
	if p.Status != schema.ProposalStatusPending {
		return nil, fmt.Errorf("%w: proposal %q is in status %q", ErrProposalStateConflict, proposalID, p.Status)
	}
	ddCase, err := c.mustMutableCase(ctx, spec, tenantID, p.CaseID)
	if err != nil {
		return nil, err
	}
	if spec.CasePolicy.RequireSoDReviewer {
		if actorKind != schema.ActorKindHuman {
			return nil, ErrHumanAdjudicationRequired
		}
		if err := verifyAssignedReviewerSoD(ddCase, p, actorID); err != nil {
			return nil, err
		}
	}
	now := c.nowFn()
	claimed, err := c.store.ClaimOrResumeProposal(ctx, tenantID, proposalID, schema.ProposalStatusRejected, actorKind, actorID, note, now)
	if err != nil {
		return nil, err
	}
	if !claimed {
		return nil, ErrProposalStateConflict
	}
	return c.store.GetProposal(ctx, tenantID, proposalID)
}

func (c *Coordinator) AcceptAndApplyProposal(ctx context.Context, tenantID, proposalID, adjudicatorKind, adjudicatorID, note string) (*ChangeProposal, error) {
	if c.applier == nil {
		return nil, fmt.Errorf("operational: domain mutation applier is not configured")
	}
	adjudicatorKind = strings.TrimSpace(adjudicatorKind)
	adjudicatorID = strings.TrimSpace(adjudicatorID)
	if !schema.ValidActorKind(adjudicatorKind) || adjudicatorID == "" {
		return nil, validationErr("valid adjudicator kind and id are required")
	}
	model, spec, err := c.activeSpec()
	if err != nil {
		return nil, err
	}
	p, err := c.store.GetProposal(ctx, tenantID, proposalID)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, validationErr("proposal %q not found", proposalID)
	}
	// M3: 允许 Pending 首次审定，或同一审定人对上次中断在 Applying 的提案执行幂等重试恢复！
	canResume := p.Status == schema.ProposalStatusApplying && p.AdjudicatedByKind == adjudicatorKind && p.AdjudicatedByID == adjudicatorID
	if p.Status != schema.ProposalStatusPending && !canResume {
		return nil, fmt.Errorf("%w: proposal %q is in status %q", ErrProposalStateConflict, proposalID, p.Status)
	}
	ddCase, err := c.mustMutableCase(ctx, spec, tenantID, p.CaseID)
	if err != nil {
		return nil, err
	}

	gov := evaluateProposalGovernance(model, p)
	if gov.humanOnly && adjudicatorKind != schema.ActorKindHuman {
		return nil, fmt.Errorf("%w: target %s:%s is human_only", ErrHumanAdjudicationRequired, p.TargetKind, p.TargetType)
	}
	if adjudicatorKind == schema.ActorKindAgent {
		return nil, fmt.Errorf("%w: agent cannot act as proposal adjudicator", ErrHumanAdjudicationRequired)
	}
	if adjudicatorKind == schema.ActorKindPipeline {
		if p.ProposedByKind != schema.ActorKindPipeline || gov.requiresHumanConfirm {
			return nil, fmt.Errorf("%w: proposal %q requires human adjudication", ErrHumanAdjudicationRequired, p.ID)
		}
	}
	if adjudicatorKind == schema.ActorKindHuman && spec.CasePolicy.RequireSoDReviewer {
		if err := verifyAssignedReviewerSoD(ddCase, p, adjudicatorID); err != nil {
			return nil, err
		}
	}

	if gov.requireFiveAnchors {
		if len(p.SourceAnchors) == 0 {
			return nil, ErrFiveAnchorsRequired
		}
		for _, anchor := range p.SourceAnchors {
			if !anchor.HasCompleteFiveAnchors() {
				return nil, ErrFiveAnchorsRequired
			}
		}
	}

	if err := c.verifyProposalArtifactsAndAnchorHashes(ctx, spec, ddCase, p, gov.requireFiveAnchors, gov.maxSourceAgeDays); err != nil {
		return nil, err
	}

	claimTime := c.nowFn()
	claimed, err := c.store.ClaimOrResumeProposal(ctx, tenantID, proposalID, schema.ProposalStatusApplying, adjudicatorKind, adjudicatorID, note, claimTime)
	if err != nil {
		return nil, err
	}
	if !claimed {
		return nil, ErrProposalStateConflict
	}

	p.AdjudicatedByKind = adjudicatorKind
	p.AdjudicatedByID = adjudicatorID
	p.AdjudicationNote = note

	grantCtx, _, err := mintProposalWriteGrant(ctx, p)
	if err != nil {
		_ = c.store.ReleaseApplyingProposal(ctx, tenantID, proposalID)
		return nil, err
	}

	var (
		appliedObjID string
		appliedVer   int64
		applyErr     error
	)
	switch p.TargetKind {
	case ProposalTargetEntity:
		appliedObjID, appliedVer, applyErr = c.applier.ApplyEntityProposal(grantCtx, p)
	case ProposalTargetRelation:
		appliedObjID, applyErr = c.applier.ApplyRelationProposal(grantCtx, p)
		appliedVer = 1
	}
	if applyErr != nil {
		_ = c.store.ReleaseApplyingProposal(ctx, tenantID, proposalID)
		return nil, applyErr
	}

	doneAt := c.nowFn()
	if err := c.store.CompleteAcceptedProposal(ctx, tenantID, proposalID, appliedObjID, appliedVer, doneAt); err != nil {
		return nil, err
	}
	return c.store.GetProposal(ctx, tenantID, proposalID)
}

func verifyAssignedReviewerSoD(ddCase *DDCase, p *ChangeProposal, adjudicatorID string) error {
	reviewer := strings.TrimSpace(ddCase.ReviewerActorID)
	if reviewer == "" || reviewer == ddCase.OwnerActorID {
		return fmt.Errorf("%w: dd_case %q has no independent reviewer assigned", ErrSoDViolation, ddCase.ID)
	}
	if adjudicatorID != reviewer || adjudicatorID == ddCase.OwnerActorID {
		return fmt.Errorf("%w: adjudicator %q is not the case's assigned independent reviewer %q",
			ErrSoDViolation, adjudicatorID, reviewer)
	}
	if p.ProposedByKind == schema.ActorKindHuman && p.ProposedByID == adjudicatorID {
		return fmt.Errorf("%w: human proposer %q cannot self-adjudicate proposal %q", ErrSoDViolation, adjudicatorID, p.ID)
	}
	return nil
}

// --- internal helpers ---

func (c *Coordinator) activeSpec() (*schema.OntologyModel, schema.OperationalSpecDef, error) {
	if c.models == nil || c.models.CurrentModel() == nil {
		return nil, schema.OperationalSpecDef{}, fmt.Errorf("operational: ontology model snapshot is unavailable")
	}
	m := c.models.CurrentModel()
	spec, ok := m.EffectiveOperationalSpec()
	if !ok {
		spec = schema.OperationalSpecDef{
			CasePolicy: schema.CasePolicyDef{IsolationScope: schema.CaseIsolationTenant},
		}
	}
	return m, spec, nil
}

// mustMutableCase 统一守卫所有按案卷修改的 11 条操作路径：存在性 + 支行机构物理隔离（B1）+ 未封签校验。
func (c *Coordinator) mustMutableCase(ctx context.Context, spec schema.OperationalSpecDef, tenantID, caseID string) (*DDCase, error) {
	ddCase, err := c.store.GetCase(ctx, tenantID, caseID)
	if err != nil {
		return nil, err
	}
	if ddCase == nil {
		return nil, ErrCaseNotFound
	}
	if spec.CasePolicy.IsolationScope == schema.CaseIsolationBranchOrg {
		if callerBranch, hasCaller := CallerBranchFromContext(ctx); hasCaller {
			if callerBranch == "" || ddCase.BranchOrgID != callerBranch {
				return nil, ErrCrossBranchAccessDenied
			}
		}
	}
	if ddCase.Status == schema.CaseStatusSealed {
		return nil, ErrCaseSealed
	}
	return ddCase, nil
}

func validCaseTransition(from, to string) bool {
	switch from {
	case schema.CaseStatusDraft:
		return to == schema.CaseStatusInReview
	case schema.CaseStatusInReview:
		return to == schema.CaseStatusMitigating || to == schema.CaseStatusReadyToSeal
	case schema.CaseStatusMitigating:
		return to == schema.CaseStatusInReview || to == schema.CaseStatusReadyToSeal
	case schema.CaseStatusReadyToSeal:
		return to == schema.CaseStatusMitigating || to == schema.CaseStatusInReview
	default:
		return false
	}
}

type proposalGovernanceResult struct {
	humanOnly            bool
	requiresHumanConfirm bool
	requireFiveAnchors   bool
	maxSourceAgeDays     int
}

func evaluateProposalGovernance(m *schema.OntologyModel, p *ChangeProposal) (res proposalGovernanceResult) {
	isHighRisk := m.Governance != nil && strings.TrimSpace(m.Governance.RiskTier) == schema.RiskTierHighRiskDecision
	if isHighRisk {
		res.requireFiveAnchors = true
	}
	applyTruthPolicy := func(tp *schema.TruthPolicyDef) {
		if tp == nil {
			return
		}
		switch strings.TrimSpace(tp.AdjudicationMode) {
		case schema.AdjudicationHumanOnly:
			res.humanOnly = true
			res.requiresHumanConfirm = true
		case schema.AdjudicationHumanConfirm:
			res.requiresHumanConfirm = true
		}
		if tp.RequireFiveAnchors {
			res.requireFiveAnchors = true
		}
		if tp.MaxSourceAgeDays > 0 && (res.maxSourceAgeDays == 0 || tp.MaxSourceAgeDays < res.maxSourceAgeDays) {
			res.maxSourceAgeDays = tp.MaxSourceAgeDays
		}
	}

	switch p.TargetKind {
	case ProposalTargetEntity:
		et, ok := m.EntityTypes[p.TargetType]
		if !ok {
			return
		}
		touchedKeys := make(map[string]struct{}, len(p.PatchProps)+len(p.IdentityFields))
		for k := range p.PatchProps {
			touchedKeys[k] = struct{}{}
		}
		for k := range p.IdentityFields {
			touchedKeys[k] = struct{}{}
		}
		for propKey := range touchedKeys {
			if m.IsHumanOnlyProperty(p.TargetType, propKey) {
				res.humanOnly = true
				res.requiresHumanConfirm = true
			}
			if pd, exists := et.Properties[propKey]; exists {
				applyTruthPolicy(pd.TruthPolicy)
			}
			if fd, exists := et.Features[propKey]; exists {
				applyTruthPolicy(fd.TruthPolicy)
			}
		}
	case ProposalTargetRelation:
		if m.IsHumanOnlyRelation(p.TargetType) {
			res.humanOnly = true
			res.requiresHumanConfirm = true
		}
		for i := range m.Relations {
			if m.Relations[i].Type == p.TargetType {
				applyTruthPolicy(m.Relations[i].TruthPolicy)
				break
			}
		}
	}
	return
}

func (c *Coordinator) verifyProposalArtifactsAndAnchorHashes(ctx context.Context, spec schema.OperationalSpecDef, dstCase *DDCase, p *ChangeProposal, requireArtifacts bool, maxSourceAgeDays int) error {
	referenced := make([]string, 0, len(p.ArtifactIDs)+len(p.SourceAnchors))
	for _, id := range p.ArtifactIDs {
		if trimmed := strings.TrimSpace(id); trimmed != "" && !slices.Contains(referenced, trimmed) {
			referenced = append(referenced, trimmed)
		}
	}
	for _, anchor := range p.SourceAnchors {
		if trimmed := strings.TrimSpace(anchor.ArtifactID); trimmed != "" && !slices.Contains(referenced, trimmed) {
			referenced = append(referenced, trimmed)
		}
	}
	if requireArtifacts && len(referenced) == 0 {
		return ErrArtifactInvalidOrUnauthorized
	}

	now := c.nowFn()
	artifactsByID := make(map[string]*DocumentArtifact, len(referenced))
	for _, artID := range referenced {
		art, err := c.store.GetArtifact(ctx, p.TenantID, artID)
		if err != nil {
			return err
		}
		if art == nil || !art.HasOwnSource() || art.Status != schema.ArtifactStatusValid || art.IsExpiredAt(now) {
			return fmt.Errorf("%w: artifact %q", ErrArtifactInvalidOrUnauthorized, artID)
		}
		if maxSourceAgeDays > 0 {
			ageLimit := art.CollectedAt.Add(time.Duration(maxSourceAgeDays) * 24 * time.Hour)
			if now.After(ageLimit) {
				return fmt.Errorf("%w: artifact %q exceeds truth_policy max_source_age_days=%d",
					ErrArtifactInvalidOrUnauthorized, artID, maxSourceAgeDays)
			}
		}
		if art.CaseID != p.CaseID {
			if !spec.ArtifactPolicy.AllowCrossCaseReuseAuth || !slices.Contains(art.ReuseAuthorizedCases, p.CaseID) {
				return fmt.Errorf("%w: artifact %q belongs to case %q without reuse authorization for case %q",
					ErrArtifactInvalidOrUnauthorized, artID, art.CaseID, p.CaseID)
			}
			// MA-2 纵深防御：在 branch_org 隔离下，即使原件列有授权列表，也强制核对源案卷与当前提案案卷必须同属一个支行！
			if spec.CasePolicy.IsolationScope == schema.CaseIsolationBranchOrg {
				srcCase, srcErr := c.store.GetCase(ctx, p.TenantID, art.CaseID)
				if srcErr != nil {
					return srcErr
				}
				if srcCase == nil || dstCase == nil || srcCase.BranchOrgID != dstCase.BranchOrgID {
					return ErrCrossBranchAccessDenied
				}
			}
		}
		artifactsByID[artID] = art
	}

	for _, anchor := range p.SourceAnchors {
		artID := strings.TrimSpace(anchor.ArtifactID)
		if artID == "" {
			continue
		}
		art := artifactsByID[artID]
		if art == nil {
			return fmt.Errorf("%w: anchor references unknown artifact %q", ErrArtifactInvalidOrUnauthorized, artID)
		}
		if strings.TrimSpace(anchor.ContentHash) != "" &&
			!strings.EqualFold(strings.TrimSpace(anchor.ContentHash), strings.TrimSpace(art.ContentHash)) {
			return fmt.Errorf("%w: anchor content_hash %q does not match artifact %q content_hash %q",
				ErrFiveAnchorsRequired, anchor.ContentHash, artID, art.ContentHash)
		}
	}
	return nil
}

func computeCaseSealDigest(modelVersion string, ddCase *DDCase, artifacts []*DocumentArtifact, issues []*IssueAlert, proposals []*ChangeProposal) string {
	envelope := map[string]any{
		"model_version":        modelVersion,
		"case_id":              ddCase.ID,
		"tenant_id":            ddCase.TenantID,
		"branch_org_id":        ddCase.BranchOrgID,
		"subject_id":           ddCase.SubjectEntityID,
		"title":                ddCase.Title,
		"owner_id":             ddCase.OwnerActorID,
		"reviewer_id":          ddCase.ReviewerActorID,
		"reviewer_assigned_by": ddCase.ReviewerAssignedBy,
		"artifacts":            artifacts,
		"issues":               issues,
		"proposals":            proposals,
	}
	raw, _ := json.Marshal(envelope)
	sum := sha256.Sum256(raw)
	return "sha256:" + hex.EncodeToString(sum[:])
}
