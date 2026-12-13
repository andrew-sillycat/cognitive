package schema

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// RiskTier 常量 — 模型包合规风险分级（对齐 02-architecture semantic_releases.risk_tier）。
const (
	RiskTierAssist           = "L1_ASSIST"
	RiskTierOperational      = "L2_OPERATIONAL"
	RiskTierHighRiskDecision = "L3_HIGH_RISK_DECISION"
)

// ConflictStrategy 常量 — 实体级冲突处置策略。
// 在 L3_HIGH_RISK_DECISION 下物理禁用 latest_wins / 空值 / 未知值，必须显式声明安全策略。
const (
	ConflictStrategyLatestWins   = "latest_wins"
	ConflictStrategyHighestTrust = "highest_trust"
	ConflictStrategyHumanReview  = "human_review"
	ConflictStrategyConflictGap  = "conflict_gap"
	ConflictStrategyNoOverride   = "no_override"
	ConflictStrategyTruthPolicy  = "truth_policy"
)

// IsSafeHighRiskConflictStrategy 判断冲突策略在 L3 高风险核验域下是否属于白名单安全策略（绝不静默覆盖）。
func IsSafeHighRiskConflictStrategy(strategy string) bool {
	switch strategy {
	case ConflictStrategyHumanReview, ConflictStrategyConflictGap, ConflictStrategyNoOverride, ConflictStrategyTruthPolicy:
		return true
	default:
		return false
	}
}

// DomainEntityGovernance 领域主业务实体规模治理约束 — 防止角色膨胀（Role Bloat）与物化爆炸。
// 经验黄金区间为 5~8 个，绝对硬上限默认不超过 12 个。
type DomainEntityGovernance struct {
	RecommendedMin int `yaml:"recommended_min,omitempty" json:"recommended_min,omitempty"`
	RecommendedMax int `yaml:"recommended_max,omitempty" json:"recommended_max,omitempty"`
	MaxEntities    int `yaml:"max_entities,omitempty" json:"max_entities,omitempty"`
}

// DefaultDomainEntityGovernance 返回严肃核验领域的默认实体规模门禁配置。
func DefaultDomainEntityGovernance() DomainEntityGovernance {
	return DomainEntityGovernance{
		RecommendedMin: 5,
		RecommendedMax: 8,
		MaxEntities:    12,
	}
}

// 平台预置复合值结构体名称常量。
const (
	BuiltinStructSourceAnchor    = "SourceAnchor"
	BuiltinStructCandidateClaim  = "CandidateClaim"
	BuiltinStructProvenanceShell = "ProvenanceShell"
	BuiltinStructMoney           = "Money"
	BuiltinStructDateRange       = "DateRange"
)

// 复合结构体与精确金融值类型常量（严禁使用 float64 承载金额或股权/费率基点）。
const (
	ValueTypeStruct      = "struct"
	ValueTypeStructArray = "struct[]"
	ValueTypeMoneyFen    = "money_fen" // 整数分（int64）
	ValueTypeRateBps     = "rate_bps"  // 基点（1 bps = 0.01%，int64/decimal）
	ValueTypeDecimal     = "decimal"   // 定点高精度十进制数
	ValueTypeInt64       = "int64"
)

// StructTypeDef 强类型复合值结构体定义 — 无独立全局主键 ID、内嵌于宿主属性或关系边中、
// 不生成商业图谱节点，但具备完整强类型 Schema 可直接参与 CEL/事理推理计算（零 JOIN）。
type StructTypeDef struct {
	Alias       string                    `yaml:"alias" json:"alias"`
	Description string                    `yaml:"description,omitempty" json:"description,omitempty"`
	Builtin     bool                      `yaml:"builtin,omitempty" json:"builtin,omitempty"`
	Fields      map[string]StructFieldDef `yaml:"fields" json:"fields"`
}

// StructFieldDef 复合值结构体的子字段契约。
type StructFieldDef struct {
	Type        string         `yaml:"type" json:"type"`
	StructRef   string         `yaml:"struct_ref,omitempty" json:"struct_ref,omitempty"`
	Required    bool           `yaml:"required,omitempty" json:"required,omitempty"`
	Description string         `yaml:"description,omitempty" json:"description,omitempty"`
	Validation  *ValidationDef `yaml:"validation,omitempty" json:"validation,omitempty"`
}

// IsStructTypeRef 判断逻辑类型是否为复合结构体或结构体数组。
func IsStructTypeRef(typeName string) bool {
	return typeName == ValueTypeStruct || typeName == ValueTypeStructArray
}

// ValidStructFieldType 校验结构体子字段的逻辑类型是否受支持。
// 与 ValidPropertyType 共享单一权威类型集（仅排除必须挂实体级 AssetMeta 管线的 asset_set）。
func ValidStructFieldType(typeName string) bool {
	if typeName == "asset_set" {
		return false
	}
	return ValidPropertyType(typeName)
}

// ValidPropertyType 校验实体属性、关系属性与接口共享属性的逻辑类型是否合法（单一权威白名单）。
func ValidPropertyType(typeName string) bool {
	switch typeName {
	case "string", "string[]", "text",
		"integer", "int", "int64", "int64[]", "long",
		"float", "float[]", "double", "number", "number[]",
		ValueTypeDecimal, ValueTypeMoneyFen, ValueTypeRateBps,
		"boolean", "bool",
		"date", "date[]", "datetime", "datetime[]", "timestamp",
		"enum",
		ValueTypeStruct, ValueTypeStructArray,
		"object", "map", "array", "list", "json",
		"file", "asset_set",
		"geo_point", "geo_polygon", "geo_linestring", "spatiotemporal_trajectory_ref":
		return true
	default:
		return false
	}
}

// SupportsValueTypeBinding 判断属性类型是否支持绑定标量自定义值类型（Value Type）。
func SupportsValueTypeBinding(propertyType string) bool {
	switch propertyType {
	case "string", "text", "enum",
		"integer", "int", "int64", "long",
		"float", "double", "number",
		ValueTypeDecimal, ValueTypeMoneyFen, ValueTypeRateBps,
		"boolean", "bool",
		"date", "datetime", "timestamp":
		return true
	default:
		return false
	}
}

// CompatibleValueBaseType 判断自定义值类型 base_type 与本体属性逻辑类型是否兼容。
func CompatibleValueBaseType(baseType, propertyType string) bool {
	switch baseType {
	case "string":
		return propertyType == "string" || propertyType == "text" || propertyType == "enum"
	case "integer":
		return propertyType == "int" || propertyType == "integer" || propertyType == "int64" || propertyType == "long"
	case "long":
		return propertyType == "int64" || propertyType == "long" || propertyType == "int" || propertyType == "integer"
	case "double":
		return propertyType == "float" || propertyType == "double" || propertyType == "number" || propertyType == ValueTypeDecimal
	case "decimal":
		return propertyType == ValueTypeDecimal || propertyType == ValueTypeMoneyFen || propertyType == ValueTypeRateBps ||
			propertyType == "float" || propertyType == "double" || propertyType == "number"
	case "boolean":
		return propertyType == "bool" || propertyType == "boolean"
	case "date":
		return propertyType == "date"
	case "timestamp":
		return propertyType == "timestamp" || propertyType == "datetime"
	default:
		return false
	}
}

// CompatibleInterfacePropertyTypes 判断对象属性类型是否可满足接口共享属性契约。
func CompatibleInterfacePropertyTypes(ifaceType, ifaceStructRef, propType, propStructRef string) bool {
	if IsStructTypeRef(ifaceType) || IsStructTypeRef(propType) {
		return ifaceType == propType && ifaceStructRef == propStructRef
	}
	if ifaceStructRef != "" || propStructRef != "" {
		return false
	}
	canonical := func(t string) string {
		switch t {
		case "integer":
			return "int"
		case "long":
			return "int64"
		case "boolean":
			return "bool"
		case "double", "number":
			return "float"
		case "text":
			return "string"
		case "datetime":
			return "timestamp"
		default:
			return t
		}
	}
	return canonical(ifaceType) == canonical(propType)
}

// BuiltinStructTypes 返回平台内核预置的标准强类型复合结构体快照。
// 每次调用返回独立副本，防止调用方意外篡改全局定义。
func BuiltinStructTypes() map[string]StructTypeDef {
	return map[string]StructTypeDef{
		BuiltinStructSourceAnchor: {
			Alias:       "原件五锚点定位结构体",
			Description: "绑定具体收件原件、页码、坐标框、字面原文与回读校验状态的防造数内嵌锚点",
			Builtin:     true,
			Fields: map[string]StructFieldDef{
				"document_id":      {Type: "string", Required: true, Description: "收件文档实例 ID"},
				"material_code":    {Type: "string", Required: true, Description: "标准材料槽位编码（如 M01~M78）"},
				"file_hash":        {Type: "string", Required: true, Description: "原件内容哈希（sha256:...）"},
				"issue_date":       {Type: "date", Required: false, Description: "原件签发/查询基准日期（用于时效刚性拦截）"},
				"page":             {Type: ValueTypeInt64, Required: true, Description: "1-based 原件页码"},
				"bbox":             {Type: "float[]", Required: true, Description: "页内归一化或像素坐标框 [x1, y1, x2, y2]"},
				"raw_text":         {Type: "string", Required: true, Description: "原件字面摘录文本"},
				"readback_matched": {Type: "boolean", Required: true, Description: "原件解析字面回读是否 100% 吻合"},
			},
		},
		BuiltinStructCandidateClaim: {
			Alias:       "多源候选观测声明结构体",
			Description: "单一证据源对某属性或关系的观测声明行，携带各自的原件定位锚点",
			Builtin:     true,
			Fields: map[string]StructFieldDef{
				"claim_id":         {Type: "string", Required: true, Description: "候选声明唯一局部标识"},
				"source_code":      {Type: "string", Required: true, Description: "来源材料编码或外部数据源标识"},
				"raw_value":        {Type: "string", Required: true, Description: "原件字面值"},
				"normalized_value": {Type: "string", Required: false, Description: "标准化折算值"},
				"observed_at":      {Type: "datetime", Required: false, Description: "采集或抽取时间戳"},
				"confidence":       {Type: ValueTypeDecimal, Required: false, Description: "抽取置信度（0~1 定点十进制）"},
				"source_anchor":    {Type: ValueTypeStruct, StructRef: BuiltinStructSourceAnchor, Required: false, Description: "原件五锚点定位"},
			},
		},
		BuiltinStructProvenanceShell: {
			Alias:       "单元格级属性血缘外壳结构体",
			Description: "聚合多源候选声明、采信裁决状态、核验人工号及最终生效五锚点的标准血缘外壳",
			Builtin:     true,
			Fields: map[string]StructFieldDef{
				"verify_state": {
					Type:        "enum",
					Required:    true,
					Description: "核验状态",
					Validation:  &ValidationDef{Enum: []string{"auto_verified", "human_confirmed", "contested", "rejected"}},
				},
				"verified_by":       {Type: "string", Required: false, Description: "真人核验人/裁决人工号或确定性管道标识"},
				"verified_at":       {Type: "datetime", Required: false, Description: "核验裁决时间"},
				"selected_claim_id": {Type: "string", Required: false, Description: "当前采信的候选声明 ID"},
				"source_anchor":     {Type: ValueTypeStruct, StructRef: BuiltinStructSourceAnchor, Required: true, Description: "当前生效真值的原件定位锚点"},
				"candidate_claims":  {Type: ValueTypeStructArray, StructRef: BuiltinStructCandidateClaim, Required: false, Description: "全部多源候选观测声明列表"},
			},
		},
		BuiltinStructMoney: {
			Alias:       "多币种精确金额结构体",
			Description: "同时保留原币种证面原文与精确到分的整数金额，严禁浮点近似",
			Builtin:     true,
			Fields: map[string]StructFieldDef{
				"currency":   {Type: "string", Required: true, Description: "ISO 4217 币种代码（如 CNY/USD/HKD）"},
				"raw_text":   {Type: "string", Required: false, Description: "证面原始金额表述（如 5,000万元人民币）"},
				"amount_fen": {Type: ValueTypeMoneyFen, Required: true, Description: "折算或原币精确金额（单位：分，int64）"},
			},
		},
		BuiltinStructDateRange: {
			Alias:       "有效期/履约期区间结构体",
			Description: "表达证照有效期、合同履约期、租赁起止期或关系生效窗口的闭开/闭区间",
			Builtin:     true,
			Fields: map[string]StructFieldDef{
				"valid_from": {Type: "date", Required: true, Description: "起始日期"},
				"valid_to":   {Type: "date", Required: false, Description: "截止日期（空表示长期或存续中）"},
			},
		},
	}
}

// ResolveStructType 在包自定义 StructTypes 与平台内建 BuiltinStructTypes 中查找结构体定义。
// 平台内建结构体优先级高于同名自定义（modelcheck 同时会拦截同名覆写）。
func ResolveStructType(custom map[string]StructTypeDef, name string) (StructTypeDef, bool) {
	if builtins := BuiltinStructTypes(); name != "" {
		if def, ok := builtins[name]; ok {
			return def, true
		}
	}
	if custom != nil {
		if def, ok := custom[name]; ok {
			return def, true
		}
	}
	return StructTypeDef{}, false
}

// PropertyGroupDef 按需激活属性组（Trait / Conditional Property Group）—
// 在不拆分新实体（如不拆“城投平台企业”、“项目贷款品种”子表）的前提下，按条件激活扩展要素与收件清单。
type PropertyGroupDef struct {
	Key              string   `yaml:"key" json:"key"`
	Alias            string   `yaml:"alias" json:"alias"`
	Description      string   `yaml:"description,omitempty" json:"description,omitempty"`
	ActivateWhen     string   `yaml:"activate_when" json:"activate_when"`                               // CEL 激活条件，如 "self.is_lgfv == true"
	Properties       []string `yaml:"properties" json:"properties"`                                     // 归属本扩展组的属性 key 列表
	RequiredOnActive []string `yaml:"required_on_active,omitempty" json:"required_on_active,omitempty"` // 组激活后升格为必填的属性 key 列表
	SlotProfileRefs  []string `yaml:"slot_profile_refs,omitempty" json:"slot_profile_refs,omitempty"`   // 组激活后联动派发的收件与核查画像 ID
}

// TruthPolicyDef 属性与关系边的多源真值融合与核验门禁策略（Truth Resolution Policy）。
type TruthPolicyDef struct {
	AuthorityOrder     []string `yaml:"authority_order,omitempty" json:"authority_order,omitempty"`           // 权威证据源顺位，如 ["M09", "M20", "M11"]
	ResolutionStrategy string   `yaml:"resolution_strategy,omitempty" json:"resolution_strategy,omitempty"`   // priority_with_check | conservative_max | exact_consensus
	DeviationThreshold string   `yaml:"deviation_threshold,omitempty" json:"deviation_threshold,omitempty"`   // 跨源冲突容忍度（0~1 定点十进制字符串，如 "0.10" 表示 10%），超阈值自动挂起转 ConflictGap
	RequireFiveAnchors bool     `yaml:"require_five_anchors,omitempty" json:"require_five_anchors,omitempty"` // 定稿前强制要求五锚点齐全且 readback_matched=true
	MaxSourceAgeDays   int      `yaml:"max_source_age_days,omitempty" json:"max_source_age_days,omitempty"`   // 证据最大有效天数（如 M38 企业征信 <= 30 天），超期触发阻断级过期缺口
	AdjudicationMode   string   `yaml:"adjudication_mode,omitempty" json:"adjudication_mode,omitempty"`       // auto_if_anchored | human_confirm | human_only
}

// TruthPolicy 策略与裁决模式常量。
const (
	TruthResolutionPriorityWithCheck = "priority_with_check" // 按权威源顺位采信，但跨源偏差超阈值仍挂起预警
	TruthResolutionConservativeMax   = "conservative_max"    // 审慎孰高原则（如对外担保或有负债敞口跨源取孰高）
	TruthResolutionExactConsensus    = "exact_consensus"     // 多源字面必须完全一致，否则挂起转人工裁决

	AdjudicationAutoIfAnchored = "auto_if_anchored" // 五锚点齐全+回读100%吻合+零冲突时自动合入
	AdjudicationHumanConfirm   = "human_confirm"    // 允许 AI/管道提草稿，须真人确认转正
	AdjudicationHumanOnly      = "human_only"       // 高风险裁量权物理隔离（如实控人/UBO认定），强制真人签批
)

var decimalLiteralPattern = regexp.MustCompile(`^(?:\d+(?:\.\d+)?|\.\d+)$`)

// ValidateDecimalThreshold 校验相对偏差阈值字符串（[0, 1] 闭区间内的非负定点十进制比率，如 "0.10" 或 ".10"）。
func ValidateDecimalThreshold(raw string) error {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}
	if !decimalLiteralPattern.MatchString(trimmed) {
		return fmt.Errorf("must be a non-negative decimal ratio string in [0, 1] (e.g. \"0.10\"), got %q", raw)
	}
	val, err := strconv.ParseFloat(trimmed, 64)
	if err != nil || val < 0 || val > 1 {
		return fmt.Errorf("deviation_threshold must be within [0, 1] (0%%~100%%), got %q", raw)
	}
	return nil
}

// ProofLevel 常量 — 证面要素的三级证明力边界。
const (
	ProofLevelDirect           = "direct_proof"      // 直接证明目标领域属性/关系，可直出 ChangeProposal
	ProofLevelClueOnly         = "clue_only"         // 仅提供局部线索（如执照法代姓名须联合 M06 身份证），禁止单源直写领域真值
	ProofLevelArtifactMetadata = "artifact_metadata" // 描述证照文件自身的元数据（签发机关/印章/副本号），落入 DocumentArtifact，禁止污染领域实体
)

// FieldProofDef 证面字段抽取的证明力分层映射契约。
type FieldProofDef struct {
	TargetField           string   `yaml:"target_field" json:"target_field"`
	ProofLevel            string   `yaml:"proof_level" json:"proof_level"`
	RequiresCorroboration []string `yaml:"requires_corroboration,omitempty" json:"requires_corroboration,omitempty"` // clue_only 必填：需联合印证的材料编码或源标识
	Note                  string   `yaml:"note,omitempty" json:"note,omitempty"`
}

// LinkKind 常量 — 区分纯粹客观商业连接与纯规则派生的风险线索边。
const (
	LinkKindDomainFact  = "domain_fact"  // 客观商业事实连接（默认，如 L1~L12）
	LinkKindDerivedClue = "derived_clue" // 纯规则推导的疑似关联线索（如 D1 implicit_affiliation），禁止人工裸建，命中直接触发风险预警单
)

// MaterialSpecDef 标准收件材料目录项定义（如对公授信 M01~M78 标准材料契约）。
type MaterialSpecDef struct {
	Code           string `yaml:"code" json:"code"`                                           // 标准材料编码，如 "M01"、"M38"
	Name           string `yaml:"name" json:"name"`                                           // 材料标准名称，如 "营业执照"、"企业征信报告"
	Category       string `yaml:"category,omitempty" json:"category,omitempty"`               // 材料归类（主体证照/财税审计/征信负债/抵质押权证/现场影像）
	MaxAgeDays     int    `yaml:"max_age_days,omitempty" json:"max_age_days,omitempty"`       // 默认硬性时效上限（天），0 表示无固定天数过期限制
	AuthorityLevel string `yaml:"authority_level,omitempty" json:"authority_level,omitempty"` // statutory(法定证照/人行征信) | audited(审计/评估) | tax_filing(纳税申报) | self_reported(自编台账)
	Description    string `yaml:"description,omitempty" json:"description,omitempty"`
}

// SlotTargetKind 常量 — 收件清单与核查画像的挂载目标类型。
const (
	SlotTargetEntity        = "entity"
	SlotTargetInterface     = "interface"
	SlotTargetPropertyGroup = "property_group" // 格式: "EntityType.GroupKey"
	SlotTargetRelationRole  = "relation_role"  // 按关系边上的主体角色动态派发（免拆角色子实体）
)

// SlotProfileDef 收件清单与专属核查画像（落实领域建模准入红线 4）—
// 图谱中每识别出一个匹配主体、押品、激活属性组或关系边角色，自动派发必收材料槽与专属核查事理。
type SlotProfileDef struct {
	ID                string   `yaml:"id" json:"id"`
	Name              string   `yaml:"name" json:"name"`
	Description       string   `yaml:"description,omitempty" json:"description,omitempty"`
	TargetKind        string   `yaml:"target_kind" json:"target_kind"`                                   // entity | interface | property_group | relation_role
	TargetRef         string   `yaml:"target_ref" json:"target_ref"`                                     // EntityType 名 / Interface 名 / "EntityType.GroupKey" / RelationType 名
	RelationEndpoint  string   `yaml:"relation_endpoint,omitempty" json:"relation_endpoint,omitempty"`   // target_kind=relation_role 时必填: "source" | "target"
	RoleFilter        string   `yaml:"role_filter,omitempty" json:"role_filter,omitempty"`               // 可选边角色过滤条件，如 "role == '法人保证人'"
	RequiredMaterials []string `yaml:"required_materials,omitempty" json:"required_materials,omitempty"` // 必收材料编码列表（闭合到 MaterialCatalog）
	OptionalMaterials []string `yaml:"optional_materials,omitempty" json:"optional_materials,omitempty"` // 条件选收材料编码列表
	LogicRefs         []string `yaml:"logic_refs,omitempty" json:"logic_refs,omitempty"`                 // 自动激活的核查事理 ID 列表（闭合到 Logic）
}

// InterfaceByName 按名称查找多态业务接口定义。
func (m *OntologyModel) InterfaceByName(name string) (*InterfaceDef, bool) {
	if m == nil || name == "" {
		return nil, false
	}
	for i := range m.Interfaces {
		if m.Interfaces[i].Name == name {
			return &m.Interfaces[i], true
		}
	}
	return nil, false
}

// IsEntityOrInterface 判断给定类型名是否为已声明的 EntityType 或多态 InterfaceDef。
func (m *OntologyModel) IsEntityOrInterface(name string) bool {
	if m == nil || name == "" {
		return false
	}
	if _, ok := m.EntityTypes[name]; ok {
		return true
	}
	_, ok := m.InterfaceByName(name)
	return ok
}

// ExpandSubjectTypes 将 EntityType 或 Interface 名称递归展开为具体的实现 EntityType 列表（带环保护）。
func (m *OntologyModel) ExpandSubjectTypes(name string) []string {
	if m == nil || name == "" {
		return nil
	}
	var out []string
	seenEntities := make(map[string]struct{})
	visitedIfaces := make(map[string]struct{})
	var visit func(ref string)
	visit = func(ref string) {
		if ref == "" {
			return
		}
		if _, ok := m.EntityTypes[ref]; ok {
			if _, dup := seenEntities[ref]; !dup {
				seenEntities[ref] = struct{}{}
				out = append(out, ref)
			}
			return
		}
		if _, seenIface := visitedIfaces[ref]; seenIface {
			return
		}
		iface, ok := m.InterfaceByName(ref)
		if !ok {
			return
		}
		visitedIfaces[ref] = struct{}{}
		for _, impl := range iface.Implementations {
			visit(impl.EntityType)
		}
	}
	visit(name)
	return out
}

// RelationEndpointMatchesEntity 判断具体实例的 EntityType 是否匹配关系端点声明（支持单一 EntityType、多态 Interface 或联合类型列表）。
func (m *OntologyModel) RelationEndpointMatchesEntity(single string, multi []string, actualEntityType string) bool {
	if actualEntityType == "" {
		return false
	}
	candidates := multi
	if len(candidates) == 0 && single != "" {
		candidates = []string{single}
	}
	for _, c := range candidates {
		if c == actualEntityType {
			return true
		}
		for _, expanded := range m.ExpandSubjectTypes(c) {
			if expanded == actualEntityType {
				return true
			}
		}
	}
	return false
}
