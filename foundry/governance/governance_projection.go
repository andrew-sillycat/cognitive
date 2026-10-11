package governance

import (
	"context"
	"fmt"
	"sort"
	"sync"

	"dintal.io/ontology/schema"
)

// GovernanceProjectionService 元数据治理视图投影 — 只读组合，不持有新存储。
//
// 把 ontology entity-type 的字段 + 映射覆盖 + 同义词，组合成治理视角：
//   - 对象列表: 每个 entity-type 一个治理对象（raw=绑定源对象名 / biz=别名 / field_count / mapped_count）
//   - 字段详情: 字段 + synonyms{value,source,locked} + 映射状态 + 画像字段（占位，无 profiling 管线时返回空）
//
// 复用 EntityWorkbench 的同源依赖（snapshot/overlays/binding），不重建、不旁路写库。
// 写入口在 EntityWorkbenchService.PatchCognition（overlay 层），本投影只读。
type GovernanceProjectionService struct {
	snapshot            SnapshotProvider
	store               MappingStore
	overlays            CognitionOverlayStore
	chat                BizRecommendChat // 可选：字段中文名 AI 推荐用，nil 时推荐返回空态（不伪造）
	dataSupply          DataSupplyStore
	classificationStore GovernanceClassificationStore

	// 内存存（本轮）：指标决策 + 修正回流。持久化随指标平台/回流管线落地再替换。
	mu              sync.Mutex
	metricDecisions map[string]string // entityID/metricID → confirm|reject
	fixes           []governanceFixRecord
}

// NewGovernanceProjectionService 注入与 EntityWorkbench 同源的依赖。
func NewGovernanceProjectionService(
	snapshot SnapshotProvider,
	store MappingStore,
	overlays CognitionOverlayStore,
) *GovernanceProjectionService {
	return &GovernanceProjectionService{
		snapshot:            snapshot,
		store:               store,
		overlays:            overlays,
		classificationStore: NewMemGovernanceClassificationStore(),
	}
}

// WithChat 注入框架 LLM（用于 recommend-biz）。chat 为 nil 时保持只读投影行为不变。
func (s *GovernanceProjectionService) WithChat(chat BizRecommendChat) *GovernanceProjectionService {
	s.chat = chat
	return s
}

// --- DTO ---

// GovernanceListResponse 治理对象列表（G-01）。
type GovernanceListResponse struct {
	Items []GovernanceObjectItem `json:"items"`
	Total int                    `json:"total"`
}

// GovernanceObjectItem 治理对象列表项 — 一个 entity-type 的治理摘要。
type GovernanceObjectItem struct {
	ID          string   `json:"id"`           // entity-type 标识
	Raw         string   `json:"raw"`          // 原始来源对象名（绑定源 source_object），空=未绑定
	Biz         string   `json:"biz"`          // 业务名称（别名），空=待命名
	Src         string   `json:"src"`          // 数据源名称
	SrcType     string   `json:"src_type"`     // db/api/mq/file/upload
	FieldCount  int      `json:"field_count"`  // 字段总数
	MappedCount int      `json:"mapped_count"` // 已映射字段数
	Aliases     []string `json:"aliases"`      // 数据集别名
}

// GovernanceFieldDetailResponse 治理对象字段详情（G-02）。
type GovernanceFieldDetailResponse struct {
	EntityID    string                `json:"entity_id"`
	PreviewRows [][]string            `json:"preview_rows"` // 样本行 — 无 profiling 管线时为空
	Fields      []GovernanceFieldItem `json:"fields"`
}

// GovernanceFieldItem 治理字段项。
type GovernanceFieldItem struct {
	Name        string              `json:"name"`         // 字段 key（原始字段名）
	Biz         string              `json:"biz"`          // 中文名/别名，空=待命名
	Type        string              `json:"type"`         // 字段类型
	MappedTo    *string             `json:"mapped_to"`    // 映射本体属性，null=未映射
	Status      string              `json:"status"`       // ok/ai/none
	Synonyms    []GovernanceSynonym `json:"synonyms"`     // 同义词（带来源/锁定）
	NullPct     *int                `json:"null_pct"`     // 空值率 — 画像未接入时 null
	UniqueCount *int                `json:"unique_count"` // 唯一值数 — 画像未接入时 null
	TopVals     []GovernanceTopVal  `json:"top_vals"`     // 高频值 — 画像未接入时空
}

// GovernanceSynonym 同义词项 — 携带来源与锁定，区分治理源(只读)与本体补充(可编辑)。
type GovernanceSynonym struct {
	Value  string `json:"value"`
	Source string `json:"source"` // governance（治理源，锁定）/ ontology（本体补充，可编辑）
	Locked bool   `json:"locked"`
}

// GovernanceTopVal 高频值项（画像）。
type GovernanceTopVal struct {
	V   string `json:"v"`
	Pct int    `json:"pct"`
}

// synonym source 常量。
const (
	governanceSynonymSourceGov      = "governance" // 治理源带出，锁定只读
	governanceSynonymSourceOntology = "ontology"   // 本体补充，可编辑
)

// --- 方法 ---

// ListObjects G-01: 返回治理对象列表（每个 entity-type 一项）。
// 可选 src 过滤按数据源名称匹配。
func (s *GovernanceProjectionService) ListObjects(ctx context.Context, srcFilter string) (*GovernanceListResponse, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("governance: ontology snapshot is nil")
	}

	items := make([]GovernanceObjectItem, 0, len(model.EntityTypes))
	for etName, et := range model.EntityTypes {
		raw, src, srcType := deriveGovernanceSource(ctx, s.store, etName, et)
		if srcFilter != "" && src != srcFilter {
			continue
		}
		fieldCount, mappedCount := governanceFieldCounts(ctx, s.store, etName, et)
		items = append(items, GovernanceObjectItem{
			ID:          etName,
			Raw:         raw,
			Biz:         governanceEntityBiz(et),
			Src:         src,
			SrcType:     srcType,
			FieldCount:  fieldCount,
			MappedCount: mappedCount,
			Aliases:     governanceEntityAliases(et),
		})
	}
	sort.Slice(items, func(i, j int) bool { return items[i].ID < items[j].ID })

	return &GovernanceListResponse{Items: items, Total: len(items)}, nil
}

// GetFieldDetail G-02: 返回单个治理对象（entity-type）的字段详情。
// 画像字段（null_pct/unique_count/top_vals/preview_rows）无 profiling 管线时返回空/null（R-05，不伪造）。
func (s *GovernanceProjectionService) GetFieldDetail(ctx context.Context, entityID string) (*GovernanceFieldDetailResponse, error) {
	model := s.snapshot.CurrentModel()
	if model == nil {
		return nil, fmt.Errorf("governance: ontology snapshot is nil")
	}
	et, ok := model.EntityTypes[entityID]
	if !ok {
		return nil, fmt.Errorf("governance: entity_type %q not found", entityID)
	}

	bindings, err := s.store.ListMappings(ctx, entityID)
	if err != nil {
		return nil, err
	}
	coveredBy := buildCoveredByMap(bindings)
	overlays, _ := s.overlays.GetOverlays(ctx, entityID)

	fields := make([]GovernanceFieldItem, 0, len(et.Properties))
	for key, prop := range et.Properties {
		fields = append(fields, buildGovernanceField(key, prop, coveredBy, overlays))
	}
	sort.Slice(fields, func(i, j int) bool { return fields[i].Name < fields[j].Name })

	return &GovernanceFieldDetailResponse{
		EntityID:    entityID,
		PreviewRows: [][]string{}, // 画像未接入 — 不伪造样本（R-05）
		Fields:      fields,
	}, nil
}

// --- helpers ---

// buildGovernanceField 组装单个治理字段，含同义词来源/锁定 + 画像占位。
func buildGovernanceField(key string, prop schema.PropertyDef, coveredBy map[string][]string, overlays map[string]*CognitionOverlay) GovernanceFieldItem {
	supplyKind := effectiveSupplyKind(prop.Supply.Kind)
	mapped := len(coveredBy[key]) > 0

	var mappedTo *string
	status := "none"
	if mapped {
		// 已映射到本体属性 — 用 entity property key 表示映射目标
		target := key
		mappedTo = &target
		status = "ok"
	}

	biz := key
	if prop.Semantic != nil && prop.Semantic.Alias != "" {
		biz = prop.Semantic.Alias
	} else if prop.DisplayLabel != "" {
		biz = prop.DisplayLabel
	}

	synonyms := buildGovernanceSynonyms(prop, overlays[key])

	// overlay 别名覆盖业务命名
	if ov := overlays[key]; ov != nil && ov.Alias != nil && *ov.Alias != "" {
		biz = *ov.Alias
	}

	_ = supplyKind
	return GovernanceFieldItem{
		Name:        key,
		Biz:         biz,
		Type:        prop.Type,
		MappedTo:    mappedTo,
		Status:      status,
		Synonyms:    synonyms,
		NullPct:     nil,                  // 画像未接入
		UniqueCount: nil,                  // 画像未接入
		TopVals:     []GovernanceTopVal{}, // 画像未接入
	}
}

// buildGovernanceSynonyms 合并本体 schema 同义词 + overlay 补充，标来源与锁定。
// 本轮：schema Semantic.Aliases 与 overlay.Synonyms 均为本体侧（locked=false）。
// 治理源（source field comment 带出）锁定逻辑预留，暂无真实数据供给。
func buildGovernanceSynonyms(prop schema.PropertyDef, overlay *CognitionOverlay) []GovernanceSynonym {
	seen := make(map[string]bool)
	out := make([]GovernanceSynonym, 0)

	if prop.Semantic != nil {
		for _, a := range prop.Semantic.Aliases {
			if a == "" || seen[a] {
				continue
			}
			seen[a] = true
			out = append(out, GovernanceSynonym{Value: a, Source: governanceSynonymSourceOntology, Locked: false})
		}
	}
	if overlay != nil {
		for _, a := range overlay.Synonyms {
			if a == "" || seen[a] {
				continue
			}
			seen[a] = true
			out = append(out, GovernanceSynonym{Value: a, Source: governanceSynonymSourceOntology, Locked: false})
		}
	}
	return out
}

// deriveGovernanceSource 推导 entity-type 的原始来源对象名/数据源名/类型。
// 取第一个 bound source（BoundMappings 或 binding）作为代表。
// src_type 从 descriptor.src_type 取，未声明则默认 "db"（provider_type 已移除，不再据其派生）。
func deriveGovernanceSource(ctx context.Context, store MappingStore, entityType string, et schema.EntityTypeDef) (raw, src, srcType string) {
	srcType = "db"
	// 先看 schema 内声明的 bound_mappings
	for _, bs := range et.BoundMappings {
		if bs.Descriptor != nil {
			if obj := bs.Descriptor["source_object"]; obj != "" {
				raw = obj
			}
			if st := bs.Descriptor["src_type"]; st != "" {
				srcType = st
			}
		}
		src = bs.Key
		break
	}
	// 再看运行时 binding（覆盖 schema 声明）
	bindings, err := store.ListMappings(ctx, entityType)
	if err == nil {
		for _, b := range bindings {
			if b == nil {
				continue
			}
			if b.Descriptor != nil {
				if obj := b.Descriptor["source_object"]; obj != "" {
					raw = obj
				}
				if st := b.Descriptor["src_type"]; st != "" {
					srcType = st
				}
			}
			if b.Key != "" {
				src = b.Key
			}
			break
		}
	}
	return raw, src, srcType
}

// governanceFieldCounts 统计 entity-type 的字段总数与已映射数。
func governanceFieldCounts(ctx context.Context, store MappingStore, entityType string, et schema.EntityTypeDef) (fieldCount, mappedCount int) {
	bindings, _ := store.ListMappings(ctx, entityType)
	coveredBy := buildCoveredByMap(bindings)
	for key := range et.Properties {
		fieldCount++
		if len(coveredBy[key]) > 0 {
			mappedCount++
		}
	}
	return fieldCount, mappedCount
}

// governanceEntityBiz 取 entity-type 的业务名称（别名）。
func governanceEntityBiz(et schema.EntityTypeDef) string {
	return et.Alias
}

// governanceEntityAliases 取 entity-type 的别名列表。
func governanceEntityAliases(et schema.EntityTypeDef) []string {
	return []string{}
}
