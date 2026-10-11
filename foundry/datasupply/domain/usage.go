package domain

// 用途路由 F（file-directory-collector.html）：文件 profile 后按用途标签分流到不同消费方。
// 标签由 LLM 画像推导（读内容判去哪）+ 硬规则覆盖（短路 LLM）。一个文件可多标签。
//
// 这是「四归宿 / 结晶度」在采集器的落地：用途决定文件往哪走，而不是全塞一处。

// UsageTag 用途标签。
type UsageTag string

const (
	UsageKnowledge UsageTag = "knowledge"  // 知识 → 成图链（抽 entity/relation）
	UsageDataQuery UsageTag = "data_query" // 数问 → 数据草图 / 指标
	UsageRAG       UsageTag = "rag"        // RAG → 切片索引
	UsageReference UsageTag = "reference"  // 引用 → 全文注入 prompt
	UsageArchive   UsageTag = "archive"    // 存档 → 不路由
)

// UsageConsumer 用途标签 → 消费方式的映射（驱动 profile 后的分流）。
var UsageConsumer = map[UsageTag]string{
	UsageKnowledge: "graph_pipeline", // 接成图链（pipeline 引擎）
	UsageDataQuery: "data_sketch",
	UsageRAG:       "rag_index",
	UsageReference: "prompt_inject",
	UsageArchive:   "none",
}

// ValidUsageTag 报告标签是否已知。
func ValidUsageTag(t UsageTag) bool {
	_, ok := UsageConsumer[t]
	return ok
}
