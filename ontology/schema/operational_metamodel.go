package schema

import "slices"

// ObjectKindOperational 作业运营对象分档 — 驻留平台作业空间（案卷、收件文档、风险/缺口工单、受控变更提案），
// 单向引用领域业务对象，物理禁止进入客户商业关系图谱（onto_graph）。
const ObjectKindOperational = "operational"

// 平台四大标准作业运营对象保留类型名（禁止领域 EntityTypes 同名遮蔽或作为商业图谱关系端点）。
const (
	OperationalTypeDDCase           = "DDCase"
	OperationalTypeDocumentArtifact = "DocumentArtifact"
	OperationalTypeIssueAlert       = "IssueAlert"
	OperationalTypeChangeProposal   = "ChangeProposal"
)

// IsReservedOperationalTypeName 判断名称是否为平台标准一等作业运营对象保留名。
func IsReservedOperationalTypeName(name string) bool {
	switch name {
	case OperationalTypeDDCase, OperationalTypeDocumentArtifact, OperationalTypeIssueAlert, OperationalTypeChangeProposal:
		return true
	default:
		return false
	}
}

// ActorKind 常量 — 受控动作与变更提案的发起/审批主体类别。
const (
	ActorKindPipeline = "deterministic_pipeline"
	ActorKindAgent    = "agent"
	ActorKindHuman    = "human"
)

// ValidActorKind 校验动作主体类别是否合法。
func ValidActorKind(kind string) bool {
	switch kind {
	case ActorKindPipeline, ActorKindAgent, ActorKindHuman:
		return true
	default:
		return false
	}
}

// 标准作业对象状态机常量（平台内核锁定状态集合，防止各包拼写分裂导致封签门禁失效）。
const (
	CaseStatusDraft       = "Draft"
	CaseStatusInReview    = "InReview"
	CaseStatusMitigating  = "Mitigating"
	CaseStatusReadyToSeal = "ReadyToSeal"
	CaseStatusSealed      = "Sealed"

	ArtifactStatusUploaded   = "Uploaded"
	ArtifactStatusParsed     = "Parsed"
	ArtifactStatusValid      = "Valid"
	ArtifactStatusExpired    = "Expired"
	ArtifactStatusSuperseded = "Superseded"

	GapKindDataGap     = "DataGap"
	GapKindConflictGap = "ConflictGap"
	GapKindRiskAlert   = "RiskAlert"
	GapKindDecisionGap = "DecisionGap"

	IssueStatusOpen          = "Open"
	IssueStatusInvestigating = "Investigating"
	IssueStatusResolved      = "Resolved"
	IssueStatusWaived        = "Waived"

	ProposalStatusPending    = "Pending"
	ProposalStatusAccepted   = "Accepted"
	ProposalStatusRejected   = "Rejected"
	ProposalStatusSuperseded = "Superseded"
)

// OperationalSpecDef 平台作业运营对象空间（Operational Namespace）声明契约。
// 与客户商业图谱（Domain EntityTypes & Relations）物理分仓，统管尽调案卷、收件原件、缺口/风险预警单与唯一受控写提案。
type OperationalSpecDef struct {
	CasePolicy     CasePolicyDef       `yaml:"case_policy,omitempty" json:"case_policy,omitempty"`
	ArtifactPolicy ArtifactPolicyDef   `yaml:"artifact_policy,omitempty" json:"artifact_policy,omitempty"`
	IssuePolicy    IssueAlertPolicyDef `yaml:"issue_policy,omitempty" json:"issue_policy,omitempty"`
	ProposalPolicy ProposalPolicyDef   `yaml:"proposal_policy,omitempty" json:"proposal_policy,omitempty"`
}

// CasePolicyDef 尽调案卷（DDCase）治理与异人职责分离（SoD）契约。
type CasePolicyDef struct {
	IsolationScope     string `yaml:"isolation_scope,omitempty" json:"isolation_scope,omitempty"`           // tenant(默认) | branch_org(按支行机构物理隔离)
	RequireSoDReviewer bool   `yaml:"require_sod_reviewer,omitempty" json:"require_sod_reviewer,omitempty"` // 强制主办客户经理与独立审核人异人分离
}

// CaseIsolationScope 常量。
const (
	CaseIsolationTenant    = "tenant"
	CaseIsolationBranchOrg = "branch_org"
)

// ArtifactPolicyDef 收件文档实例（DocumentArtifact）生命周期与跨案复用契约。
type ArtifactPolicyDef struct {
	EnforceMaterialCatalog  bool `yaml:"enforce_material_catalog,omitempty" json:"enforce_material_catalog,omitempty"`       // 强制 material_code 命中包 MaterialCatalog
	AllowCrossCaseReuseAuth bool `yaml:"allow_cross_case_reuse_auth,omitempty" json:"allow_cross_case_reuse_auth,omitempty"` // 允许凭跨案复用授权标识引用同租户有效原件
}

// IssueAlertPolicyDef 风险预警与核查问题单（Issue / Alert / Gap）收敛与豁免治理契约。
type IssueAlertPolicyDef struct {
	RequireThreeLayerMitigationOnHighRisk bool     `yaml:"require_three_layer_mitigation_on_high_risk,omitempty" json:"require_three_layer_mitigation_on_high_risk,omitempty"` // 高风险预警核销前强制 1:1 绑定防范/控制/化解三层条款
	WaiverApproverRoles                   []string `yaml:"waiver_approver_roles,omitempty" json:"waiver_approver_roles,omitempty"`                                             // 允许签批特批豁免(Waived)的角色白名单
	HighWaiverRateThreshold               string   `yaml:"high_waiver_rate_threshold,omitempty" json:"high_waiver_rate_threshold,omitempty"`                                   // 触发制度复核遥测的规则豁免率阈值(0~1 十进制字符串，如 "0.20")
}

// ProposalPolicyDef 受控变更提案单（ChangeProposal）唯一写门禁契约。
type ProposalPolicyDef struct {
	EnforceProposalWriteGate bool     `yaml:"enforce_proposal_write_gate,omitempty" json:"enforce_proposal_write_gate,omitempty"` // 物理关闭裸 CRUD 直写，强制所有领域真值修改经由 ChangeProposal
	HumanOnlyRelations       []string `yaml:"human_only_relations,omitempty" json:"human_only_relations,omitempty"`               // 强制真人签批确权的关系类型列表（如 actual_control）
	HumanOnlyProperties      []string `yaml:"human_only_properties,omitempty" json:"human_only_properties,omitempty"`             // 强制真人签批确权的属性列表（格式 EntityType.Property）
}

// DefaultHighRiskOperationalSpec 返回 L3_HIGH_RISK_DECISION 严肃核验域的默认作业空间强门禁配置。
func DefaultHighRiskOperationalSpec() OperationalSpecDef {
	return OperationalSpecDef{
		CasePolicy: CasePolicyDef{
			IsolationScope:     CaseIsolationBranchOrg,
			RequireSoDReviewer: true,
		},
		ArtifactPolicy: ArtifactPolicyDef{
			EnforceMaterialCatalog:  true,
			AllowCrossCaseReuseAuth: true,
		},
		IssuePolicy: IssueAlertPolicyDef{
			RequireThreeLayerMitigationOnHighRisk: true,
			HighWaiverRateThreshold:               "0.20",
		},
		ProposalPolicy: ProposalPolicyDef{
			EnforceProposalWriteGate: true,
		},
	}
}

// EffectiveOperationalSpec 返回模型当前生效的作业运营空间策略。
// 当模型处于 L3_HIGH_RISK_DECISION 时，若未显式声明 Operational，自动激活高风险强门禁基线；
// 若已显式声明，也在 L3 下强制保底开启 EnforceProposalWriteGate 与 RequireSoDReviewer（Fail-Closed）。
func (m *OntologyModel) EffectiveOperationalSpec() (OperationalSpecDef, bool) {
	if m == nil {
		return OperationalSpecDef{}, false
	}
	isHighRisk := m.Governance != nil && m.Governance.RiskTier == RiskTierHighRiskDecision
	if m.Operational == nil {
		if isHighRisk {
			return DefaultHighRiskOperationalSpec(), true
		}
		return OperationalSpecDef{}, false
	}
	spec := *m.Operational
	if spec.CasePolicy.IsolationScope == "" {
		if isHighRisk {
			spec.CasePolicy.IsolationScope = CaseIsolationBranchOrg
		} else {
			spec.CasePolicy.IsolationScope = CaseIsolationTenant
		}
	}
	if isHighRisk {
		spec.ProposalPolicy.EnforceProposalWriteGate = true
		spec.CasePolicy.RequireSoDReviewer = true
	}
	return spec, true
}

// RequiresProposalWriteGate 判断当前模型是否物理锁死领域对象裸 CRUD 写通道、强制经由 ChangeProposal 落库。
func (m *OntologyModel) RequiresProposalWriteGate() bool {
	spec, ok := m.EffectiveOperationalSpec()
	return ok && spec.ProposalPolicy.EnforceProposalWriteGate
}

// IsHumanOnlyProperty 判断某实体属性是否要求真人专属确权（由属性 TruthPolicy 或 Operational.ProposalPolicy 联合决定）。
func (m *OntologyModel) IsHumanOnlyProperty(entityType, propKey string) bool {
	if m == nil {
		return false
	}
	if et, ok := m.EntityTypes[entityType]; ok {
		if pd, exists := et.Properties[propKey]; exists && pd.TruthPolicy != nil && pd.TruthPolicy.AdjudicationMode == AdjudicationHumanOnly {
			return true
		}
		if fd, exists := et.Features[propKey]; exists && fd.TruthPolicy != nil && fd.TruthPolicy.AdjudicationMode == AdjudicationHumanOnly {
			return true
		}
	}
	if m.Operational != nil {
		qualified := entityType + "." + propKey
		if slices.Contains(m.Operational.ProposalPolicy.HumanOnlyProperties, qualified) {
			return true
		}
	}
	return false
}

// IsHumanOnlyRelation 判断某业务关系是否要求真人专属确权（如 L4 actual_control）。
func (m *OntologyModel) IsHumanOnlyRelation(relationType string) bool {
	if m == nil {
		return false
	}
	for _, rel := range m.Relations {
		if rel.Type == relationType && rel.TruthPolicy != nil && rel.TruthPolicy.AdjudicationMode == AdjudicationHumanOnly {
			return true
		}
	}
	if m.Operational != nil && slices.Contains(m.Operational.ProposalPolicy.HumanOnlyRelations, relationType) {
		return true
	}
	return false
}
