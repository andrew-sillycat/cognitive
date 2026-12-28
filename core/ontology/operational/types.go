package operational

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// 治理门禁错误哨兵 — 供网关、管道与 HTTP 传输层精确识别拦截原因。
var (
	ErrValidation                    = errors.New("operational: invalid request parameter")
	ErrAlreadyExists                 = errors.New("operational: operational object already exists")
	ErrProposalStateConflict         = errors.New("operational: proposal state conflict or in-flight proposals block operation")
	ErrProposalWriteGateRequired     = errors.New("operational: direct domain mutation forbidden; must commit via accepted ChangeProposal")
	ErrOperationalObjectInDomainGate = errors.New("operational: operational object is physically isolated from domain entity registry and business graph")
	ErrCaseNotFound                  = errors.New("operational: dd_case not found")
	ErrCaseForbidden                 = errors.New("operational: case access denied")
	ErrCaseRevision                  = errors.New("operational: case revision no longer matches")
	ErrCaseRevisionRequired          = errors.New("operational: If-Match required")
	ErrCaseCommandConflict           = errors.New("operational: idempotency key already used for another request")
	ErrCaseSealed                    = errors.New("operational: dd_case is already sealed and immutable")
	ErrCaseNotSealed                 = errors.New("operational: dd_case is not sealed yet")
	ErrCaseSealBlocked               = errors.New("operational: dd_case cannot be sealed while blocking issues or pending/applying proposals remain")
	ErrSealedDigestTampered          = errors.New("operational: sealed case snapshot digest or action basis verification failed")
	ErrCrossBranchAccessDenied       = errors.New("operational: cross-branch case access denied under branch_org isolation")
	ErrSoDViolation                  = errors.New("operational: segregation-of-duties violation (independent manager assignment and assigned reviewer required)")
	ErrHumanAdjudicationRequired     = errors.New("operational: target requires independent human adjudication; automated pipeline/agent approval is forbidden")
	ErrFiveAnchorsRequired           = errors.New("operational: proposal requires complete 5-anchor SourceAnchor matching artifact content_hash with readback_matched=true")
	ErrArtifactInvalidOrUnauthorized = errors.New("operational: referenced DocumentArtifact is missing, expired, not Valid, or lacks cross-case reuse authorization")
	ErrMaterialCatalogViolation      = errors.New("operational: material_code is not declared in ontology MaterialCatalog")
	ErrThreeLayerMitigationRequired  = errors.New("operational: blocking/high-risk issue resolution requires all 3 mitigation clauses (prevention, control, resolution)")
	ErrWaiverUnauthorized            = errors.New("operational: issue waiver requires human actor, non-empty reason, and authorized approver role")
)

func validationErr(format string, args ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{ErrValidation}, args...)...)
}

// --- 调用方支行机构上下文绑定（B1：确保所有读写改路径强制校验已认证支行）---

type callerBranchCtxKey struct{}

// WithCallerBranch 将已认证的调用方支行机构 ID 绑定到上下文中（即使为空串也会标记为需要强制校验）。
func WithCallerBranch(ctx context.Context, branchOrgID string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, callerBranchCtxKey{}, strings.TrimSpace(branchOrgID))
}

// CallerBranchFromContext 读取上下文中绑定的调用方支行机构 ID。
func CallerBranchFromContext(ctx context.Context) (string, bool) {
	if ctx == nil {
		return "", false
	}
	v, ok := ctx.Value(callerBranchCtxKey{}).(string)
	return v, ok
}

// ProposalTargetKind 常量 — 受控变更提案的目标载体类别。
const (
	ProposalTargetEntity   = "entity"
	ProposalTargetRelation = "relation"
)

// IssueSeverity 常量 — 风险预警与缺口问题单严重级别。
const (
	SeverityLow     = "low"
	SeverityMedium  = "medium"
	SeverityHigh    = "high"
	SeverityBlocker = "blocker"
)

// IsHighRiskSeverity 判断问题单是否属于高风险/阻断级（强制三层缓释条款与封签清零）。
func IsHighRiskSeverity(severity string) bool {
	switch strings.ToLower(strings.TrimSpace(severity)) {
	case SeverityHigh, SeverityBlocker:
		return true
	default:
		return false
	}
}

// DDCase 尽调作业案卷（一等作业运营对象，单向引用主审领域实体，严禁进入客户商业图谱）。
type DDCase struct {
	ID                   string `json:"id"`
	InstanceRev          int64  `json:"instance_rev"`
	Replayed             bool   `json:"-"`
	historyFromCreation  bool
	TenantID             string     `json:"tenant_id"`
	BranchOrgID          string     `json:"branch_org_id,omitempty"`
	SubjectEntityID      string     `json:"subject_entity_id"`
	Title                string     `json:"title,omitempty"`
	OwnerActorID         string     `json:"owner_actor_id"`
	ReviewerActorID      string     `json:"reviewer_actor_id,omitempty"`
	ReviewerAssignedBy   string     `json:"reviewer_assigned_by,omitempty"`
	Status               string     `json:"status"` // Draft -> InReview -> Mitigating -> ReadyToSeal -> Sealed
	SealedSnapshotDigest string     `json:"sealed_snapshot_digest,omitempty"`
	SealedModelVersion   string     `json:"sealed_model_version,omitempty"`
	SealedAt             *time.Time `json:"sealed_at,omitempty"`
	CreatedAt            time.Time  `json:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at"`
}

// DocumentArtifact 收件文档实例（一等作业运营对象，承接证面文件哈希、时效与跨案复用授权，不拆片入图）。
type DocumentArtifact struct {
	ID                   string            `json:"id"`
	TenantID             string            `json:"tenant_id"`
	CaseID               string            `json:"case_id"`
	MaterialCode         string            `json:"material_code"`
	ContentHash          string            `json:"content_hash"`
	StorageURI           string            `json:"storage_uri"`
	CollectedAt          time.Time         `json:"collected_at"`
	ExpiresAt            *time.Time        `json:"expires_at,omitempty"`
	Status               string            `json:"status"` // Uploaded -> Parsed -> Valid -> Expired | Superseded
	Metadata             map[string]string `json:"metadata,omitempty"`
	ReuseAuthorizedCases []string          `json:"reuse_authorized_cases,omitempty"`
	CreatedAt            time.Time         `json:"created_at"`
	UpdatedAt            time.Time         `json:"updated_at"`
}

const pipelineSource = "artifact://pipeline/"

// Case uploads use the case identifier as the pipeline run directory.
// A reuse grant references the original record; it never changes its owner.
func (a *DocumentArtifact) HasOwnSource() bool {
	if !strings.HasPrefix(strings.ToLower(a.StorageURI), "artifact:") {
		return true
	}
	path, ok := strings.CutPrefix(a.StorageURI, pipelineSource)
	parts := strings.Split(path, "/")
	if !ok || len(parts) != 4 || parts[0] != a.CaseID || a.CaseID == "" || parts[1] == "" || parts[2] == "" ||
		strings.ContainsAny(path, "%\\?#") || a.ContentHash != "sha256:"+parts[3] || len(parts[3]) != 64 {
		return false
	}
	_, err := hex.DecodeString(parts[3])
	return err == nil
}

func (a *DocumentArtifact) VerifiedFor(dd *DDCase, now time.Time) bool {
	return a != nil && dd != nil && a.TenantID == dd.TenantID && a.CaseID == dd.ID &&
		a.HasOwnSource() && a.Status == schema.ArtifactStatusValid && !a.IsExpiredAt(now) && !a.CollectedAt.After(now) &&
		dd.ReviewerActorID != "" && dd.ReviewerActorID != dd.OwnerActorID &&
		a.Metadata["verified_by"] == dd.ReviewerActorID && a.Metadata["verified_hash"] == a.ContentHash && a.Metadata["verified_at"] != ""
}

// IsExpiredAt 判断收件原件在指定时间点是否已超期失效。
func (a *DocumentArtifact) IsExpiredAt(at time.Time) bool {
	if a == nil {
		return true
	}
	if a.Status == schema.ArtifactStatusExpired || a.Status == schema.ArtifactStatusSuperseded {
		return true
	}
	if a.ExpiresAt != nil && !at.Before(*a.ExpiresAt) {
		return true
	}
	return false
}

// ThreeLayerMitigation 高风险/阻断级问题核销强制绑定的防范/控制/化解三层风控条款。
type ThreeLayerMitigation struct {
	PreventionClause string `json:"prevention_clause"` // 防范条款
	ControlClause    string `json:"control_clause"`    // 控制条款
	ResolutionClause string `json:"resolution_clause"` // 化解条款
}

// IsComplete 校验防范、控制、化解三层条款是否全部齐备非空。
func (m *ThreeLayerMitigation) IsComplete() bool {
	if m == nil {
		return false
	}
	return strings.TrimSpace(m.PreventionClause) != "" &&
		strings.TrimSpace(m.ControlClause) != "" &&
		strings.TrimSpace(m.ResolutionClause) != ""
}

// IssueAlert 风险预警与核查问题单（统一承接 DataGap / ConflictGap / RiskAlert / DecisionGap）。
type IssueAlert struct {
	ID                string                `json:"id"`
	TenantID          string                `json:"tenant_id"`
	CaseID            string                `json:"case_id"`
	GapKind           string                `json:"gap_kind"` // DataGap | ConflictGap | RiskAlert | DecisionGap
	Severity          string                `json:"severity"` // low | medium | high | blocker
	Blocking          bool                  `json:"blocking"`
	RuleID            string                `json:"rule_id,omitempty"`
	SubjectEntityID   string                `json:"subject_entity_id,omitempty"`
	Description       string                `json:"description"`
	Status            string                `json:"status"` // Open -> Investigating -> Resolved | Waived
	Mitigation        *ThreeLayerMitigation `json:"mitigation,omitempty"`
	ResolvedByKind    string                `json:"resolved_by_kind,omitempty"`
	ResolvedByActorID string                `json:"resolved_by_actor_id,omitempty"`
	WaiverReason      string                `json:"waiver_reason,omitempty"`
	WaivedByActorID   string                `json:"waived_by_actor_id,omitempty"`
	WaivedByRole      string                `json:"waived_by_role,omitempty"`
	CreatedAt         time.Time             `json:"created_at"`
	ResolvedAt        *time.Time            `json:"resolved_at,omitempty"`
}

// IsUnresolvedBlocking 判断该问题单是否构成案卷封签的未收敛阻断项。
func (i *IssueAlert) IsUnresolvedBlocking() bool {
	if i == nil {
		return false
	}
	if i.Status == schema.IssueStatusResolved || i.Status == schema.IssueStatusWaived {
		return false
	}
	return i.Blocking || IsHighRiskSeverity(i.Severity) ||
		i.GapKind == schema.GapKindConflictGap || i.GapKind == schema.GapKindDecisionGap
}

// SourceAnchorRef 对齐平台内建 SourceAnchor 结构体的五锚点定位与回读吻合凭证。
type SourceAnchorRef struct {
	ArtifactID      string `json:"artifact_id"`
	PageOrSheet     string `json:"page_or_sheet"`
	RegionOrCell    string `json:"region_or_cell"`
	RawQuote        string `json:"raw_quote"`
	ContentHash     string `json:"content_hash"`
	ReadbackMatched bool   `json:"readback_matched"`
}

// HasCompleteFiveAnchors 校验五锚点（原件ID、页/表、区域/单元格、原文摘录、内容哈希）是否全部非空且回读 100% 吻合。
func (a SourceAnchorRef) HasCompleteFiveAnchors() bool {
	return strings.TrimSpace(a.ArtifactID) != "" &&
		strings.TrimSpace(a.PageOrSheet) != "" &&
		strings.TrimSpace(a.RegionOrCell) != "" &&
		strings.TrimSpace(a.RawQuote) != "" &&
		strings.TrimSpace(a.ContentHash) != "" &&
		a.ReadbackMatched
}

// ChangeProposal 受控变更提案单（严肃核验域修改领域实体属性或关系的唯一合法写门禁载体）。
// 缺省一律按阻断级（Blocking=true）处理；任何 Pending 或 Applying 提案未收口前均禁止封签案卷（M4）。
type ChangeProposal struct {
	ID                string            `json:"id"`
	TenantID          string            `json:"tenant_id"`
	CaseID            string            `json:"case_id"`
	TargetKind        string            `json:"target_kind"` // entity | relation
	TargetType        string            `json:"target_type"` // EntityType 或 RelationType
	TargetEntityID    string            `json:"target_entity_id,omitempty"`
	IdentityFields    map[string]any    `json:"identity_fields,omitempty"`
	RelationFromID    string            `json:"relation_from_id,omitempty"`
	RelationToID      string            `json:"relation_to_id,omitempty"`
	PatchProps        map[string]any    `json:"patch_props"`
	SourceAnchors     []SourceAnchorRef `json:"source_anchors,omitempty"`
	ArtifactIDs       []string          `json:"artifact_ids,omitempty"`
	Blocking          bool              `json:"blocking"`
	NonBlocking       bool              `json:"non_blocking,omitempty"` // 仅在非高风险模式下显式置 true 才允许非阻断
	ProposedByKind    string            `json:"proposed_by_kind"`       // deterministic_pipeline | agent | human
	ProposedByID      string            `json:"proposed_by_id"`
	Status            string            `json:"status"` // Pending -> Applying -> Accepted | Rejected | Superseded
	AdjudicatedByKind string            `json:"adjudicated_by_kind,omitempty"`
	AdjudicatedByID   string            `json:"adjudicated_by_id,omitempty"`
	AdjudicationNote  string            `json:"adjudication_note,omitempty"`
	AppliedObjectID   string            `json:"applied_object_id,omitempty"`
	AppliedVersion    int64             `json:"applied_version,omitempty"`
	CreatedAt         time.Time         `json:"created_at"`
	AdjudicatedAt     *time.Time        `json:"adjudicated_at,omitempty"`
}

// SealReadiness 实时诊断案卷距离允许执行 SealCase 封签的红线满足度。
type SealReadiness struct {
	Ready                    bool     `json:"ready"`
	HasIndependentReviewer   bool     `json:"has_independent_reviewer"`
	ValidStatusForSeal       bool     `json:"valid_status_for_seal"`
	UnresolvedBlockingIssues int      `json:"unresolved_blocking_issues"`
	InflightProposals        int      `json:"inflight_proposals"`
	Blockers                 []string `json:"blockers"`
}

// CaseDossier 聚合单个尽调案卷及其名下全部收件原件、问题预警单、变更提案单与封签门禁就绪度。
type CaseDossier struct {
	Case          *DDCase             `json:"case"`
	Artifacts     []*DocumentArtifact `json:"artifacts"`
	Issues        []*IssueAlert       `json:"issues"`
	Proposals     []*ChangeProposal   `json:"proposals"`
	SealReadiness SealReadiness       `json:"seal_readiness"`
}

// RuleWaiverTelemetry 规则特批豁免率遥测结果（当豁免率超过 HighWaiverRateThreshold 时触发制度复核预警）。
type RuleWaiverTelemetry struct {
	TenantID             string  `json:"tenant_id"`
	RuleID               string  `json:"rule_id"`
	TotalClosed          int     `json:"total_closed"`
	WaivedCount          int     `json:"waived_count"`
	WaiverRate           float64 `json:"waiver_rate"`
	Threshold            float64 `json:"threshold"`
	RequiresPolicyReview bool    `json:"requires_policy_review"`
}

// --- 不可伪造且严格单次消费（Single-Use）的受控写门禁凭证 ---

type proposalGrantContextKey struct{}

type ProposalWriteGrant struct {
	decision            *ActionDecision
	release             *schema.OntologyModel
	proposalID          string
	caseID              string
	tenantID            string
	targetKind          string
	targetType          string
	targetEntityID      string
	relationFromID      string
	relationToID        string
	adjudicatedByKind   string
	adjudicatedByID     string
	nonce               string
	mintedByCoordinator bool
	consumed            atomic.Bool
}

// FormalDecision is available only on the one-use grant minted by AcceptAction.
func (g *ProposalWriteGrant) FormalDecision(model *schema.OntologyModel) (ActionDecision, bool) {
	if g.decision == nil || model == nil || g.release != model || !g.consumed.Load() {
		return ActionDecision{}, false
	}
	return *g.decision, true
}

func (g *ProposalWriteGrant) ProposalID() string        { return g.proposalID }
func (g *ProposalWriteGrant) CaseID() string            { return g.caseID }
func (g *ProposalWriteGrant) TenantID() string          { return g.tenantID }
func (g *ProposalWriteGrant) TargetKind() string        { return g.targetKind }
func (g *ProposalWriteGrant) TargetType() string        { return g.targetType }
func (g *ProposalWriteGrant) AdjudicatedByKind() string { return g.adjudicatedByKind }
func (g *ProposalWriteGrant) AdjudicatedByID() string   { return g.adjudicatedByID }

func mintProposalWriteGrant(ctx context.Context, p *ChangeProposal) (context.Context, *ProposalWriteGrant, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return nil, nil, fmt.Errorf("mint write grant nonce: %w", err)
	}
	grant := &ProposalWriteGrant{
		proposalID:          p.ID,
		caseID:              p.CaseID,
		tenantID:            p.TenantID,
		targetKind:          p.TargetKind,
		targetType:          p.TargetType,
		targetEntityID:      strings.TrimSpace(p.TargetEntityID),
		relationFromID:      strings.TrimSpace(p.RelationFromID),
		relationToID:        strings.TrimSpace(p.RelationToID),
		adjudicatedByKind:   p.AdjudicatedByKind,
		adjudicatedByID:     p.AdjudicatedByID,
		nonce:               hex.EncodeToString(raw[:]),
		mintedByCoordinator: true,
	}
	return context.WithValue(ctx, proposalGrantContextKey{}, grant), grant, nil
}

func WithoutWriteGrant(ctx context.Context) context.Context {
	if ctx == nil {
		return context.Background()
	}
	if ctx.Value(proposalGrantContextKey{}) == nil {
		return ctx
	}
	return context.WithValue(ctx, proposalGrantContextKey{}, (*ProposalWriteGrant)(nil))
}

func VerifyWriteGrant(ctx context.Context, tenantID, targetKind, targetType string) (*ProposalWriteGrant, error) {
	grant, err := inspectWriteGrant(ctx, tenantID, targetKind, targetType, "", "")
	if err != nil {
		return nil, err
	}
	if grant.consumed.Load() {
		return nil, fmt.Errorf("%w: write grant already consumed", ErrProposalWriteGateRequired)
	}
	return grant, nil
}

func ConsumeWriteGrant(ctx context.Context, tenantID, targetKind, targetType, entityOrFromID, relationToID string) (*ProposalWriteGrant, error) {
	grant, err := inspectWriteGrant(ctx, tenantID, targetKind, targetType, entityOrFromID, relationToID)
	if err != nil {
		return nil, err
	}
	if !grant.consumed.CompareAndSwap(false, true) {
		return nil, fmt.Errorf("%w: write grant already consumed (replay rejected)", ErrProposalWriteGateRequired)
	}
	return grant, nil
}

func inspectWriteGrant(ctx context.Context, tenantID, targetKind, targetType, entityOrFromID, relationToID string) (*ProposalWriteGrant, error) {
	if ctx == nil {
		return nil, ErrProposalWriteGateRequired
	}
	grant, ok := ctx.Value(proposalGrantContextKey{}).(*ProposalWriteGrant)
	if !ok || grant == nil || !grant.mintedByCoordinator || grant.nonce == "" || grant.proposalID == "" {
		return nil, ErrProposalWriteGateRequired
	}
	if grant.tenantID != tenantID || grant.targetKind != targetKind || grant.targetType != targetType {
		return nil, fmt.Errorf("%w: grant scope (%s/%s/%s) does not match mutation target (%s/%s/%s)",
			ErrProposalWriteGateRequired,
			grant.tenantID, grant.targetKind, grant.targetType,
			tenantID, targetKind, targetType)
	}
	switch targetKind {
	case ProposalTargetEntity:
		if grant.targetEntityID != "" && entityOrFromID != "" && grant.targetEntityID != entityOrFromID {
			return nil, fmt.Errorf("%w: grant bound to entity %q cannot mutate %q",
				ErrProposalWriteGateRequired, grant.targetEntityID, entityOrFromID)
		}
	case ProposalTargetRelation:
		if (entityOrFromID != "" && grant.relationFromID != entityOrFromID) ||
			(relationToID != "" && grant.relationToID != relationToID) {
			return nil, fmt.Errorf("%w: grant bound to endpoints (%s->%s) cannot mutate (%s->%s)",
				ErrProposalWriteGateRequired, grant.relationFromID, grant.relationToID, entityOrFromID, relationToID)
		}
	}
	return grant, nil
}
