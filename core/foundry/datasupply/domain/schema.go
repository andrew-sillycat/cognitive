package domain

// Schema 数据集结构（值对象，不可变，随每次解析整体替换）。
type Schema struct {
	Fields      []DatasetField `json:"fields"`
	ErrorReason string         `json:"error_reason,omitempty"` // 解析失败原因
}

// DatasetField 字段（值对象）。
type DatasetField struct {
	Name          string `json:"name"`
	Type          string `json:"type"`                     // 数据类型
	SuggestedRole string `json:"suggested_role,omitempty"` // dimension_time | dimension | measure_basis
	MappedTo      string `json:"mapped_to,omitempty"`      // 本体 EntityType.property（确认后填）
	Sample        string `json:"sample,omitempty"`
	// SemanticTag 语义标签：LLM 画像产出（采集器 llm_extract 用），非确定性带置信。
	SemanticTag string  `json:"semantic_tag,omitempty"`
	Confidence  float64 `json:"confidence,omitempty"` // <1 表示 LLM 产候选；structured=1.0
}

// Provenance 来源锚点（值对象）。records 入库时引用它作 origin。
type Provenance struct {
	DataSourceID string      `json:"datasource_id"`
	Kind         DatasetKind `json:"kind"`
	AcquiredAt   string      `json:"acquired_at"`        // 采集/上传时点 RFC3339
	BlobRef      string      `json:"blob_ref,omitempty"` // 原始文件在数据湖的引用（upload/file 类有）
}
