package intent

import (
	"context"
	"log"
	"math"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// Encoder 向量编码接口 — 由 provider.EmbeddingClient 实现
type Encoder interface {
	Encode(text string) ([]float64, error)
	EncodeBatch(texts []string) ([][]float64, error)
}

// SemanticIndex 预计算向量索引 — 启动时从本体加载，运行时纯内存匹配
type SemanticIndex struct {
	entityVecs   [][]float64
	entityIDs    []string
	entityTexts  []string // 用于调试/日志
	propertyVecs map[string][][]float64
	propertyIDs  map[string][]string
	relationVecs [][]float64
	relationIDs  []string

	encoder       Encoder
	cache         VectorCache // 可选:向量持久化缓存,nil 时退化为纯内存
	ThresholdHigh float64
	ThresholdLow  float64
}

// VectorCache 向量持久化缓存接口 — 由 dintal-ontology 的 vecstore 实现。
// nil 时退化为纯内存(现状行为,启动每次重算远程 embedding)。
// 命中则启动跳过远程 embedding;本体 reload 时同步刷新。
type VectorCache interface {
	LoadByModel(ctx context.Context, modelVersion string) ([]VecItem, error)
	PutVectors(ctx context.Context, modelVersion string, items []VecItem) error
}

// VecItem 向量条目(cache 与 ontology vecstore 共用的契约)。
// kind: entity|property|relation;key: 实体名 / 属性名(entity.prop) / 关系类型。
type VecItem struct {
	Kind string
	Key  string
	Text string
	Vec  []float64
}

// SemanticIndexConfig 构建配置
type SemanticIndexConfig struct {
	ThresholdHigh float64
	ThresholdLow  float64
}

// PLACEHOLDER_SEMANTIC_INDEX_METHODS

// NewSemanticIndex 创建空索引
func NewSemanticIndex(encoder Encoder, cfg SemanticIndexConfig) *SemanticIndex {
	high := cfg.ThresholdHigh
	if high == 0 {
		high = 0.85
	}
	low := cfg.ThresholdLow
	if low == 0 {
		low = 0.60
	}
	return &SemanticIndex{
		propertyVecs:  make(map[string][][]float64),
		propertyIDs:   make(map[string][]string),
		encoder:       encoder,
		ThresholdHigh: high,
		ThresholdLow:  low,
	}
}

// WithCache 注入向量持久化缓存。启动时 LoadSemanticEntries 命中缓存则跳过远程 embedding;
// 本体 reload 时同步刷新。nil 则退化为纯内存(现状行为)。
func (si *SemanticIndex) WithCache(c VectorCache) *SemanticIndex {
	si.cache = c
	return si
}

// EntityEntry 实体向量加载条目
type EntityEntry struct {
	ID   string
	Text string // name + alias + description 拼接
	Vec  []float64
}

// PropertyEntry 属性向量加载条目
type PropertyEntry struct {
	EntityType string
	Name       string
	Text       string // display_label + name
	Vec        []float64
}

// RelationEntry 关系向量加载条目
type RelationEntry struct {
	Type string
	Text string // type + alias + description
	Vec  []float64
}

// Load 从预计算数据加载索引（启动时调用）
func (si *SemanticIndex) Load(entities []EntityEntry, properties []PropertyEntry, relations []RelationEntry) {
	si.entityVecs = make([][]float64, len(entities))
	si.entityIDs = make([]string, len(entities))
	si.entityTexts = make([]string, len(entities))
	for i, e := range entities {
		si.entityVecs[i] = e.Vec
		si.entityIDs[i] = e.ID
		si.entityTexts[i] = e.Text
	}

	si.propertyVecs = make(map[string][][]float64)
	si.propertyIDs = make(map[string][]string)
	for _, p := range properties {
		si.propertyVecs[p.EntityType] = append(si.propertyVecs[p.EntityType], p.Vec)
		si.propertyIDs[p.EntityType] = append(si.propertyIDs[p.EntityType], p.Name)
	}

	si.relationVecs = make([][]float64, len(relations))
	si.relationIDs = make([]string, len(relations))
	for i, r := range relations {
		si.relationVecs[i] = r.Vec
		si.relationIDs[i] = r.Type
	}
}

// MatchResult L2 匹配结果
type MatchResult struct {
	EntityType  string
	EntityScore float64
	Properties  []string
	PropScores  []float64
	Relation    string
	RelScore    float64
}

// Match 分层语义匹配：实体→属性→关系
func (si *SemanticIndex) Match(queryText string, partial *Intent) (*Intent, []string) {
	if partial == nil {
		partial = &Intent{Constraints: make(map[string]any)}
	}

	queryVec, err := si.encoder.Encode(queryText)
	if err != nil || len(queryVec) == 0 {
		return partial, partial.UnresolvedSpans
	}

	traces := []string{}

	// Step 1: 实体匹配
	if len(partial.Entities) == 0 && len(si.entityVecs) > 0 {
		bestIdx, bestScore := si.topMatch(queryVec, si.entityVecs)
		if bestScore >= si.ThresholdHigh {
			partial.Entities = append(partial.Entities, EntityRef{
				Type:       si.entityIDs[bestIdx],
				Name:       si.entityTexts[bestIdx],
				Confidence: bestScore,
			})
			traces = append(traces, "L2:entity:"+si.entityIDs[bestIdx])
		}
	}

	// Step 2: 属性匹配（在已确定的实体范围内）
	if len(partial.Entities) > 0 && len(partial.Properties) == 0 {
		entityID := partial.Entities[0].Type
		if propVecs, ok := si.propertyVecs[entityID]; ok && len(propVecs) > 0 {
			bestIdx, bestScore := si.topMatch(queryVec, propVecs)
			if bestScore >= si.ThresholdLow {
				partial.Properties = append(partial.Properties, si.propertyIDs[entityID][bestIdx])
				traces = append(traces, "L2:prop:"+si.propertyIDs[entityID][bestIdx])
			}
		}
	}

	// Step 3: 关系匹配
	if partial.Relation == "" && len(si.relationVecs) > 0 {
		bestIdx, bestScore := si.topMatch(queryVec, si.relationVecs)
		if bestScore >= si.ThresholdHigh {
			partial.Relation = si.relationIDs[bestIdx]
			traces = append(traces, "L2:rel:"+si.relationIDs[bestIdx])
		}
	}

	// 重算置信度
	if len(partial.Entities) > 0 && partial.Operation != "" {
		partial.Confidence = 0.8
	} else if len(partial.Entities) > 0 || len(partial.Properties) > 0 {
		partial.Confidence = 0.6
	}
	if len(traces) > 0 {
		partial.ResolvedBy = "embedding"
	}

	return partial, traces
}

// topMatch 找最近邻
func (si *SemanticIndex) topMatch(queryVec []float64, matrix [][]float64) (int, float64) {
	bestIdx := -1
	bestScore := -1.0
	for i, vec := range matrix {
		score := CosineSim(queryVec, vec)
		if score > bestScore {
			bestScore = score
			bestIdx = i
		}
	}
	return bestIdx, bestScore
}

// CosineSim 计算两个等长向量的余弦相似度,值域 [-1,1]。
// 长度不等或为空返回 0。foundry/cluster 持有自己的私有副本（同源，见该包注释）。
func CosineSim(a, b []float64) float64 {
	if len(a) != len(b) || len(a) == 0 {
		return 0
	}
	var dot, normA, normB float64
	for i := range a {
		dot += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}
	denom := math.Sqrt(normA) * math.Sqrt(normB)
	if denom == 0 {
		return 0
	}
	return dot / denom
}

// UpdateEntity 增量更新单个实体向量
func (si *SemanticIndex) UpdateEntity(id, text string, vec []float64) {
	for i, eid := range si.entityIDs {
		if eid == id {
			si.entityVecs[i] = vec
			si.entityTexts[i] = text
			return
		}
	}
	si.entityIDs = append(si.entityIDs, id)
	si.entityVecs = append(si.entityVecs, vec)
	si.entityTexts = append(si.entityTexts, text)
}

// UpdateRelation 增量更新单个关系向量
func (si *SemanticIndex) UpdateRelation(relType string, vec []float64) {
	for i, rid := range si.relationIDs {
		if rid == relType {
			si.relationVecs[i] = vec
			return
		}
	}
	si.relationIDs = append(si.relationIDs, relType)
	si.relationVecs = append(si.relationVecs, vec)
}

// ExportItems 导出当前内存全量向量(用于 reload 后同步刷缓存)。
func (si *SemanticIndex) ExportItems() []VecItem {
	out := make([]VecItem, 0, len(si.entityIDs)+len(si.relationIDs)+8)
	for i, id := range si.entityIDs {
		if i < len(si.entityVecs) {
			out = append(out, VecItem{Kind: "entity", Key: id, Text: si.entityTexts[i], Vec: si.entityVecs[i]})
		}
	}
	for et, vecs := range si.propertyVecs {
		ids := si.propertyIDs[et]
		for i, v := range vecs {
			if i < len(ids) {
				out = append(out, VecItem{Kind: "property", Key: et + "." + ids[i], Vec: v})
			}
		}
	}
	for i, rt := range si.relationIDs {
		if i < len(si.relationVecs) {
			out = append(out, VecItem{Kind: "relation", Key: rt, Vec: si.relationVecs[i]})
		}
	}
	return out
}

// LoadSemanticEntries 从本体模型构建向量并加载到索引（启动时一次性调用）。
//
// 缓存策略:若 si.cache 非 nil,先按 model.Version 查持久化缓存。
//   - 命中 → 直接 Load,跳过全部远程 embedding 调用(省 ~60s 启动时间)
//   - 未命中 → 走原有 encoder.Encode 路径,算完后 PutVectors 写回缓存
func LoadSemanticEntries(si *SemanticIndex, model *schema.OntologyModel) {
	if si == nil || si.encoder == nil || model == nil {
		return
	}

	// 1. 尝试缓存命中
	if si.cache != nil && model.Version != "" {
		items, err := si.cache.LoadByModel(context.Background(), model.Version)
		if err != nil {
			log.Printf("semantic: cache load failed, fallback to encode: %v", err)
		} else if len(items) > 0 {
			entities, properties, relations := groupVecItems(items)
			si.Load(entities, properties, relations)
			log.Printf("semantic index loaded (cached=true): %d entities, %d properties, %d relations",
				len(entities), len(properties), len(relations))
			return
		}
	}

	// 2. 未命中:一次批量请求远程 embedding。启动阶段不能逐条请求，
	// 否则 provider 不可达时会把每个本体字段都变成一次等待。
	type seed struct {
		kind, entityType, name, relationType, text string
	}
	seeds := make([]seed, 0)
	for name, td := range model.EntityTypes {
		text := name + " " + td.Alias + " " + td.Description + " " + td.NLDefinition
		seeds = append(seeds, seed{kind: "entity", name: name, text: text})
		for pname, prop := range td.Properties {
			seeds = append(seeds, seed{kind: "property", entityType: name, name: pname, text: pname + " " + prop.DisplayLabel + " " + prop.Description})
		}
	}
	for _, rel := range model.Relations {
		seeds = append(seeds, seed{kind: "relation", relationType: rel.Type, text: rel.Type + " " + rel.Alias + " " + rel.Description})
	}
	texts := make([]string, len(seeds))
	for i := range seeds {
		texts[i] = seeds[i].text
	}
	vectors, err := si.encoder.EncodeBatch(texts)
	if err != nil {
		log.Printf("semantic: batch encode failed, starting with an empty semantic index: %v", err)
		si.Load(nil, nil, nil)
		return
	}
	if len(vectors) != len(seeds) {
		log.Printf("semantic: batch encode returned %d vectors for %d entries", len(vectors), len(seeds))
	}
	limit := len(vectors)
	if len(seeds) < limit {
		limit = len(seeds)
	}
	var entities []EntityEntry
	var properties []PropertyEntry
	var relations []RelationEntry
	for i := 0; i < limit; i++ {
		if len(vectors[i]) == 0 {
			continue
		}
		item := seeds[i]
		switch item.kind {
		case "entity":
			entities = append(entities, EntityEntry{ID: item.name, Text: item.text, Vec: vectors[i]})
		case "property":
			properties = append(properties, PropertyEntry{EntityType: item.entityType, Name: item.name, Text: item.text, Vec: vectors[i]})
		case "relation":
			relations = append(relations, RelationEntry{Type: item.relationType, Text: item.text, Vec: vectors[i]})
		}
	}

	si.Load(entities, properties, relations)
	log.Printf("semantic index loaded (cached=false): %d entities, %d properties, %d relations",
		len(entities), len(properties), len(relations))

	// 3. 写回缓存
	if si.cache != nil && model.Version != "" {
		items := flattenVecItems(entities, properties, relations)
		if err := si.cache.PutVectors(context.Background(), model.Version, items); err != nil {
			log.Printf("semantic: cache writeback failed: %v", err)
		}
	}
}

// groupVecItems 把缓存读出的 VecItem 分组回三类 entry。
func groupVecItems(items []VecItem) (entities []EntityEntry, properties []PropertyEntry, relations []RelationEntry) {
	for _, it := range items {
		switch it.Kind {
		case "entity":
			entities = append(entities, EntityEntry{ID: it.Key, Text: it.Text, Vec: it.Vec})
		case "property":
			et, name := splitPropertyKey(it.Key)
			properties = append(properties, PropertyEntry{EntityType: et, Name: name, Text: it.Text, Vec: it.Vec})
		case "relation":
			relations = append(relations, RelationEntry{Type: it.Key, Text: it.Text, Vec: it.Vec})
		}
	}
	return
}

// flattenVecItems 把三类 entry 拍平成 VecItem 写缓存。
func flattenVecItems(entities []EntityEntry, properties []PropertyEntry, relations []RelationEntry) []VecItem {
	out := make([]VecItem, 0, len(entities)+len(properties)+len(relations))
	for _, e := range entities {
		out = append(out, VecItem{Kind: "entity", Key: e.ID, Text: e.Text, Vec: e.Vec})
	}
	for _, p := range properties {
		out = append(out, VecItem{Kind: "property", Key: p.EntityType + "." + p.Name, Text: p.Text, Vec: p.Vec})
	}
	for _, r := range relations {
		out = append(out, VecItem{Kind: "relation", Key: r.Type, Text: r.Text, Vec: r.Vec})
	}
	return out
}

// splitPropertyKey 拆 "EntityType.PropName" → (EntityType, PropName)。
func splitPropertyKey(k string) (string, string) {
	for i := 0; i < len(k); i++ {
		if k[i] == '.' {
			return k[:i], k[i+1:]
		}
	}
	return k, ""
}
