// Package recommend 是 AIP 的候选推荐引擎（规格：recommendation-engine-spec.md）。
//
// 推荐 = 探针(Probe)按信号产出候选(Candidate) → 引擎(Engine)编排合并 → 经 ChangeProposal 确认落库。
//
// 依赖边界（守 dintal-harvest/CLAUDE.md）：
//   - 本包只依赖 ontology/schema + 自定义只读接口；不 import LLM SDK（L3 走 Refiner 接口，实现在框架侧）。
//   - 探针不持有写接口：候选只产出，经 owning context confirm 才落库。
//   - 数据访问只读（ReadOnlyQuery 只暴露查询）。
package recommend

import (
	"context"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// ProbeKind 区分探针的计算模型（规格 §5）。
// 分流轴 = 「输入是否依赖本次会话意图」，不是成本轻重：
//   - 输入依赖本次会话（这次上传文档+这次选中实体）→ Realtime，缓存救不了，触发即算（含调 LLM 的 L3）。
//   - 输入是跨会话稳定的实例总体事实（某列全量基数/分布）→ Batch，周期预计算入缓存，实时取用。
type ProbeKind int

const (
	ProbeRealtime ProbeKind = iota // L0 结构 / L1 类比 / L3 语义精修
	ProbeBatch                     // L2 数据画像（基数/分布/空值率/相关性）
)

// 候选来源标注（可追溯：哪一层/哪种方式产出，T-012 推理中心可观测）。
const (
	ResolvedByStructural = "structural" // L0：读本体语义轴推断
	ResolvedByAnalogy    = "analogy"    // L1：类比已有定义
	ResolvedByData       = "data"       // L2：读实例数据画像
	ResolvedByLLM        = "llm"        // L3：框架 LLM 语义精修
)

// Candidate 是推荐引擎产出的统一候选信封。不落库——经 ChangeProposal 确认才写入。
type Candidate struct {
	Kind       string         // relation | gap ...
	Payload    map[string]any // kind 专属结构
	Confidence float64        // 0-1
	ResolvedBy string         // structural | analogy | data | llm
	ProbeID    string         // 产出探针 id（可追溯）
	Evidence   []Evidence     // 证据锚点
	ComputedAt string         // batch 候选带计算时间(RFC3339)；realtime 为空
}

// Evidence 证据锚点（对齐 T-016 §4 evidence[]）。
type Evidence struct {
	Label     string `json:"label"`
	Ref       string `json:"ref"`
	Highlight string `json:"highlight,omitempty"`
}

// Probe 是一个推荐算法单元。纯函数式：给定上下文产出候选，不持有状态、不写库。
type Probe interface {
	ID() string
	Kind() ProbeKind
	ResolvedBy() string
	// Run 产出候选。错误不应中断整个引擎——引擎会跳过出错探针并记录。
	Run(ctx context.Context, rc *RecommendContext) ([]Candidate, error)
}

// RecommendContext 是探针的统一只读输入（规格 §2 数据访问面）。
type RecommendContext struct {
	Model     *schema.OntologyModel // 本体定义（实体/属性/关系/已有能力）
	Query     ReadOnlyQuery         // 实例数据只读访问（nil 时探针应优雅降级）
	EntityIDs []string              // 目标实体 type 名
	Cache     RecommendationStore   // batch 探针结果读（nil 时 batch 候选缺失）
}

// ReadOnlyQuery 暴露给探针的实例数据只读访问。
// 刻意只给查询、不给写——探针结构上无法写库。具体实现包 OAGClient。
type ReadOnlyQuery interface {
	// SampleColumn 取某实体某属性的值样本（用于实时近似的基数/分布估计）。
	// limit 控制样本量；实现可走 OAG object_search。
	SampleColumn(ctx context.Context, entityType, property string, limit int) ([]string, error)
}
