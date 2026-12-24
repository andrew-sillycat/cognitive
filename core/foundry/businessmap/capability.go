package businessmap

import (
	"context"
	"fmt"
	"sort"
	"strings"

	foundryanalysis "dintal.io/harvest/foundry/analysis"
	foundryoag "dintal.io/harvest/foundry/oag"
	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// CapabilityService 平台自省族分析。Phase 1 只落 ontology-health。
//
// 设计铁律（对齐架构 §3.1 平台族三铁律）：
//  1. 只做跨模块综合，不重复查底层数据；
//  2. 只读 + 产候选，不碰 L0/L1；
//  3. 锚回因果，无锚点不呈现。
//
// 数据来源：4 个结构指标只读 SnapshotProvider（L0 schema），确定性可算、零运行依赖；
// 唯一需要实例计数的"空类型检测"走 OAG，OAG 不可用时标 unmeasured，绝不默认 0 冒充"全空"。
type CapabilityService struct {
	snapshot snapshot.Provider
	oag      foundryoag.Client
}

func NewCapabilityService(snapshot snapshot.Provider, oagClient foundryoag.Client) *CapabilityService {
	return &CapabilityService{snapshot: snapshot, oag: oagClient}
}

const CapabilityOntologyHealth = "ontology-health"

func (s *CapabilityService) GetCapabilityHealth(ctx context.Context, req foundryanalysis.GetCapabilityHealthRequest) (*foundryanalysis.CapabilityHealthView, error) {
	capabilityID := req.CapabilityID
	if capabilityID == "" {
		capabilityID = CapabilityOntologyHealth
	}
	if capabilityID != CapabilityOntologyHealth {
		return nil, fmt.Errorf("businessmap: unsupported capability %q (phase 1 only ontology-health)", capabilityID)
	}
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("businessmap: ontology snapshot is nil")
	}
	return s.analyzeOntologyHealth(ctx, req.TenantID, model)
}

func (s *CapabilityService) analyzeOntologyHealth(ctx context.Context, tenantID string, model *schema.OntologyModel) (*foundryanalysis.CapabilityHealthView, error) {
	names := sortedEntityTypeNames(model.EntityTypes)

	// ── 4 个结构指标（纯 schema，确定性）──────────────────────────────
	defComplete, incompleteDefs := definitionCompleteness(model, names)
	refRate, orphans := referenceRate(model, names)
	symmetry, brokenRels := relationSymmetry(model.Relations)
	ruleCov, ruleGaps := ruleCoverage(model, names)

	// ── 空类型检测（唯一运行依赖，OAG-gated）──────────────────────────
	emptyTypes, emptyMeasured, err := s.detectEmptyTypes(ctx, tenantID, names)
	if err != nil {
		return nil, err
	}

	score := foundryanalysis.RoundScore(defComplete*0.35 + refRate*0.25 + symmetry*0.20 + ruleCov*0.20)
	maturity := foundryanalysis.OntologyMaturityView{
		Score:                  score,
		State:                  maturityStateFor(score),
		DefinitionCompleteness: foundryanalysis.RoundScore(defComplete),
		ReferenceRate:          foundryanalysis.RoundScore(refRate),
		RelationSymmetry:       foundryanalysis.RoundScore(symmetry),
		RuleCoverage:           foundryanalysis.RoundScore(ruleCov),
	}

	gaps := buildOntologyGaps(incompleteDefs, orphans, ruleGaps, brokenRels, emptyTypes)
	quality := foundryanalysis.OntologyQualityView{
		EntityTypes:        len(names),
		WithDefinition:     len(names) - len(incompleteDefs),
		OrphanTypes:        len(orphans),
		EmptyTypes:         len(emptyTypes),
		Rules:              len(model.Logic),
		State:              string(maturity.State),
		EmptyTypesMeasured: emptyMeasured,
	}

	// 锚回因果：受影响实体 = 所有命中缺口的 EntityType。
	affectedEntities := affectedEntityTypes(incompleteDefs, orphans, ruleGaps, emptyTypes)

	return &foundryanalysis.CapabilityHealthView{
		Capability: foundryanalysis.CapabilityExplanationView{
			CapabilityID: CapabilityOntologyHealth,
			Title:        "本体健康分析",
			Phase:        "理",
			Description:  "评估当前模型包本体骨架的完整度、自洽性与引用充分度。",
			AnalysisUnit: "model_pack",
		},
		Maturity:            maturity,
		Quality:             quality,
		Gaps:                gaps,
		AISuggestions:       buildOntologySuggestions(incompleteDefs, orphans, ruleGaps),
		AffectsScenarios:    []string{},
		AffectsEntityTypes:  affectedEntities,
		AffectsCapabilities: []string{},
	}, nil
}

// detectEmptyTypes 返回实例数为 0 的 EntityType 列表。
//
// 返回 measured=false 表示 OAG 未接入、无法判定 —— 此时返回空列表且不产空类型缺口，
// 由调用方据 measured 标志向前端表达"未测"，而不是把"全 0"误判成"全空"。
func (s *CapabilityService) detectEmptyTypes(ctx context.Context, tenantID string, names []string) ([]string, bool, error) {
	if s.oag == nil {
		return nil, false, nil
	}
	empty := make([]string, 0)
	for _, name := range names {
		count, err := countInstancesVia(ctx, s.oag, tenantID, name)
		if err != nil {
			return nil, false, fmt.Errorf("businessmap: ontology-health empty-type probe: %w", err)
		}
		if count == 0 {
			empty = append(empty, name)
		}
	}
	return empty, true, nil
}

// ── 纯函数指标 ───────────────────────────────────────────────────────────

func sortedEntityTypeNames(types map[string]schema.EntityTypeDef) []string {
	names := make([]string, 0, len(types))
	for name := range types {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// definitionCompleteness：EntityType 同时具备 identity、自然语言定义、至少一个结构属性。
func definitionCompleteness(model *schema.OntologyModel, names []string) (float64, []string) {
	if len(names) == 0 {
		return 0, nil
	}
	incomplete := make([]string, 0)
	for _, name := range names {
		def := model.EntityTypes[name]
		if len(def.IdentityFields) == 0 || def.NLDefinition == "" || len(def.Properties) == 0 {
			incomplete = append(incomplete, name)
		}
	}
	return float64(len(names)-len(incomplete)) / float64(len(names)), incomplete
}

// referenceRate：被至少一条关系作为 source 或 target 引用的 EntityType 占比；孤儿拉低此项。
func referenceRate(model *schema.OntologyModel, names []string) (float64, []string) {
	if len(names) == 0 {
		return 0, nil
	}
	referenced := make(map[string]struct{})
	for _, r := range model.Relations {
		if r.SourceEntity != "" {
			referenced[r.SourceEntity] = struct{}{}
		}
		if r.TargetEntity != "" {
			referenced[r.TargetEntity] = struct{}{}
		}
	}
	orphans := make([]string, 0)
	for _, name := range names {
		if _, ok := referenced[name]; !ok {
			orphans = append(orphans, name)
		}
	}
	return float64(len(names)-len(orphans)) / float64(len(names)), orphans
}

// relationSymmetry：声明了方向的关系，其反向是否在骨架内可达（target 能连回 source）。
// 无方向关系时 vacuously 完整，返回 1.0。
func relationSymmetry(relations []schema.RelationDef) (float64, []schema.RelationDef) {
	type pair struct{ from, to string }
	exists := make(map[pair]struct{})
	for _, r := range relations {
		exists[pair{r.SourceEntity, r.TargetEntity}] = struct{}{}
	}
	directed := make([]schema.RelationDef, 0)
	broken := make([]schema.RelationDef, 0)
	for _, r := range relations {
		if r.Direction == "" {
			continue
		}
		directed = append(directed, r)
		if _, ok := exists[pair{r.TargetEntity, r.SourceEntity}]; !ok {
			broken = append(broken, r)
		}
	}
	if len(directed) == 0 {
		return 1, nil
	}
	return float64(len(directed)-len(broken)) / float64(len(directed)), broken
}

// ruleCoverage：带不变式（Validation）的属性中，其所属 EntityType 有 RuleDef 覆盖的占比。
//
// RuleDef.AppliesTo 绑定到 EntityType（非属性级），condition_expression 为自由文本不可靠解析，
// 故采用实体级覆盖代理：带不变式属性所属实体若无任何规则，即记为该属性的 rule_gap。
func ruleCoverage(model *schema.OntologyModel, names []string) (float64, []string) {
	ruledEntities := make(map[string]struct{})
	for _, l := range model.Logic {
		if l.AppliesTo != "" {
			ruledEntities[l.AppliesTo] = struct{}{}
		}
	}
	totalInvariant := 0
	covered := 0
	gaps := make([]string, 0)
	for _, name := range names {
		def := model.EntityTypes[name]
		_, entityRuled := ruledEntities[name]
		for propName, prop := range def.Properties {
			if prop.Validation == nil {
				continue
			}
			totalInvariant++
			if entityRuled {
				covered++
			} else {
				gaps = append(gaps, name+"."+propName)
			}
		}
	}
	if totalInvariant == 0 {
		return 1, nil
	}
	sort.Strings(gaps)
	return float64(covered) / float64(totalInvariant), gaps
}

// ── gaps / 建议 / 锚点装配 ────────────────────────────────────────────────

func buildOntologyGaps(incompleteDefs, orphans, ruleGaps []string, brokenRels []schema.RelationDef, emptyTypes []string) []foundryanalysis.GapAnalysisItemView {
	gaps := make([]foundryanalysis.GapAnalysisItemView, 0)
	for _, name := range incompleteDefs {
		gaps = append(gaps, foundryanalysis.GapAnalysisItemView{
			Type:            foundryanalysis.GapType(foundryanalysis.OntologyGapDefinition),
			Reason:          fmt.Sprintf("EntityType %s 缺少 identity、自然语言定义或结构属性。", name),
			Anchor:          foundryanalysis.GapAnchorView{Type: "entity_type", ID: name},
			SuggestedAction: foundryanalysis.GapActionView{ActionType: "add_definition", Target: name},
		})
	}
	for _, name := range orphans {
		gaps = append(gaps, foundryanalysis.GapAnalysisItemView{
			Type:            foundryanalysis.GapType(foundryanalysis.OntologyGapOrphanType),
			Reason:          fmt.Sprintf("EntityType %s 未被任何关系连接，无法参与关系推理。", name),
			Anchor:          foundryanalysis.GapAnchorView{Type: "entity_type", ID: name},
			SuggestedAction: foundryanalysis.GapActionView{ActionType: "add_relation", Target: name},
		})
	}
	for _, propPath := range ruleGaps {
		gaps = append(gaps, foundryanalysis.GapAnalysisItemView{
			Type:            foundryanalysis.GapType(foundryanalysis.OntologyGapRule),
			Reason:          fmt.Sprintf("属性 %s 带不变式但所属实体无 RuleDef 覆盖。", propPath),
			Anchor:          foundryanalysis.GapAnchorView{Type: "property", ID: propPath},
			SuggestedAction: foundryanalysis.GapActionView{ActionType: "add_rule", Target: propPath},
		})
	}
	for _, r := range brokenRels {
		gaps = append(gaps, foundryanalysis.GapAnalysisItemView{
			Type:            foundryanalysis.GapType(foundryanalysis.OntologyGapRelation),
			Reason:          fmt.Sprintf("方向关系 %s（%s→%s）反向在骨架内不可达。", r.Type, r.SourceEntity, r.TargetEntity),
			Anchor:          foundryanalysis.GapAnchorView{Type: "relation_type", ID: r.Type},
			SuggestedAction: foundryanalysis.GapActionView{ActionType: "add_reverse_relation", Target: r.Type},
		})
	}
	for _, name := range emptyTypes {
		gaps = append(gaps, foundryanalysis.GapAnalysisItemView{
			Type:            foundryanalysis.GapType(foundryanalysis.OntologyGapEmptyType),
			Reason:          fmt.Sprintf("EntityType %s 已定义但实例数为 0，检查采集是否缺失或类型是否冗余。", name),
			Anchor:          foundryanalysis.GapAnchorView{Type: "entity_type", ID: name},
			SuggestedAction: foundryanalysis.GapActionView{ActionType: "check_supply", Target: name},
		})
	}
	return gaps
}

func buildOntologySuggestions(incompleteDefs, orphans, ruleGaps []string) []foundryanalysis.CapabilityAISuggestion {
	suggestions := make([]foundryanalysis.CapabilityAISuggestion, 0)
	for _, name := range incompleteDefs {
		suggestions = append(suggestions, foundryanalysis.CapabilityAISuggestion{
			Priority:   "high",
			Title:      fmt.Sprintf("补关键 EntityType 定义：%s", name),
			Reason:     "定义不完整的类型无法承载可信推理，应优先补全 identity 与业务定义。",
			ActionType: "add_definition",
			Target:     name,
			OwnerHint:  "FDE / DataArchitect",
			Confidence: 0.85,
		})
	}
	for _, name := range orphans {
		suggestions = append(suggestions, foundryanalysis.CapabilityAISuggestion{
			Priority:   "medium",
			Title:      fmt.Sprintf("为孤儿类型 %s 补关系", name),
			Reason:     "孤儿类型无法参与关系推理，会让依赖该类型的场景召回不全。",
			ActionType: "add_relation",
			Target:     name,
			OwnerHint:  "FDE / DataArchitect",
			Confidence: 0.8,
		})
	}
	for _, propPath := range ruleGaps {
		suggestions = append(suggestions, foundryanalysis.CapabilityAISuggestion{
			Priority:   "medium",
			Title:      fmt.Sprintf("为带不变式的属性 %s 补判断规则", propPath),
			Reason:     "属性带校验不变式却无规则覆盖，推理时无法据其裁决。",
			ActionType: "add_rule",
			Target:     propPath,
			OwnerHint:  "FDE / DataArchitect",
			Confidence: 0.75,
		})
	}
	return suggestions
}

func affectedEntityTypes(incompleteDefs, orphans, ruleGaps, emptyTypes []string) []string {
	set := make(map[string]struct{})
	for _, name := range incompleteDefs {
		set[name] = struct{}{}
	}
	for _, name := range orphans {
		set[name] = struct{}{}
	}
	for _, name := range emptyTypes {
		set[name] = struct{}{}
	}
	for _, propPath := range ruleGaps {
		if i := strings.IndexByte(propPath, '.'); i > 0 {
			set[propPath[:i]] = struct{}{}
		}
	}
	out := make([]string, 0, len(set))
	for name := range set {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

func maturityStateFor(score float64) foundryanalysis.MaturityState {
	switch {
	case score >= 0.85:
		return foundryanalysis.MaturityStateMature
	case score >= 0.60:
		return foundryanalysis.MaturityStateDeveloping
	default:
		return foundryanalysis.MaturityStateFragile
	}
}
