// Package pipeline 是「本体成图」的定义、校验与算子执行内核。
//
// 设计面使用版本化 Operator Registry + typed DAG：FDE 可以移动、增删、配置和连接
// 已发布算子，但不能嵌入任意脚本或引用未注册实现；Definition 发布前必须通过端口、
// 无环、质量写闸和当前本体目标校验。
//
// Chain 是当前可执行的受约束线性 profile（Extract→Join/Transform→Map→Load）。
// Definition 比 Chain 多表达多源汇合、质量门禁和隔离分支；后续由编译器把可执行子图
// 编译为执行计划。两者边界明确，不再让前端固定拓扑冒充引擎约束。
package pipeline

import (
	"context"
	"dintal.io/ontology/propjson"
)

// Row 是算子间流动的一行数据。键是字段名，值是字段值。
// 算子「吃 Row 吐 Row」——除 Load 外都不碰身份。
type Row map[string]any

func (r *Row) UnmarshalJSON(data []byte) error { return (*propjson.Values)(r).UnmarshalJSON(data) }

// RowSet 是一批行。多源在 Join 汇合成单一 RowSet 后线性流动。
type RowSet struct {
	Rows []Row
	// Source 标注这批行来自哪个源（多源 Join 前用于对齐），单源链可空。
	Source string
}

// Operator 是链上一个算子：吃输入、吐输出。
//
// 所有算子同构（Extract/Join/Map/LLM/Filter/Dedup/Load 都实现它），
// 区别只在「处理」那步做什么（SQL 取数 / 按键合并 / 字段映射 / 调 LLM / 落图）。
//
// 非确定性算子（LLM）吐的 Row 必须带 confidence + provenance 字段，
// 让下游 / Load / TrustGate 知道这是「要把关的候选」。
type Operator interface {
	// Name 是算子在链上的标识（extract/join/map/llm/load/filter/dedup）。
	Name() string
	// Kind 是算子类别，决定它在链上的合法位置与是否碰身份。
	Kind() OpKind
	// Process 吃上游输入、吐给下游。ctx 携带 PipelineContext（租户/血缘/dataset 句柄）。
	Process(ctx context.Context, in []RowSet) ([]RowSet, error)
}

// OpKind 是算子类别。它决定链上的合法位置（形状约束）与是否碰身份。
type OpKind string

const (
	KindExtract OpKind = "extract" // 取数，链起点；复用 T-026 采集 connector
	KindJoin    OpKind = "join"    // 多源汇合，唯一汇合点
	KindMap     OpKind = "map"     // field_map 映射 + 清洗
	KindLLM     OpKind = "llm"     // 调 LLM 产候选（非确定性，吐带 confidence 的 Row）
	KindFilter  OpKind = "filter"  // P2，吃行吐行，Join↔Map 间
	KindDedup   OpKind = "dedup"   // P2，吃行吐行，Join↔Map 间
	KindLoad    OpKind = "load"    // 落图，唯一碰身份（按 PK 判实例）；复用 factingestion
)

// touchesIdentity 报告该类算子是否碰身份。只有 Load 碰。
func (k OpKind) touchesIdentity() bool { return k == KindLoad }

// 标准候选字段名：非确定性算子（LLM）在 Row 上附带的元信息键。
const (
	FieldConfidence = "_confidence" // float64，抽取/产出置信度
	FieldProvenance = "_provenance" // map，来历（模型/prompt/源），Load 写血缘用
)
