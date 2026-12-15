package glossary

import "time"

// --- T-029 源域术语库 (Glossary) 类型 ---
//
// 术语库是源域规范化词表底座：释义/同义词归一/字典/分类。
// 编辑层 = SourceTerm（用户录入的标准词+释义+备注+别名+分类），走 store 持久化。
// 只读层 = 字典（从模型包 OntologyModel.Dictionaries 读）。
//
// 删减（2026-06-30）：归一治理不做——砍掉四态状态机和 StandardID 归一目标。
//   原 pending_merge/draft/deprecated 是为"同义词待归一治理流程"预留，该流程不做；
//   collector 侧文件名归一是即时命中（命中即归、不命中进 collector 待确认队列），
//   不依赖 term 库的状态机。删除即"删没用的"，恢复单态。

// SourceTerm 源域术语 — 标准词、同义词别名、国标/行标编号、释义、备注、分类。
type SourceTerm struct {
	ID           string    `json:"id"`
	Term         string    `json:"term"`                    // 标准词
	Aliases      []string  `json:"aliases,omitempty"`       // 同义词 / 别名列表（供 AI 问答消歧与采集列名归一）
	Definition   string    `json:"definition"`              // 释义（markdown）
	Note         string    `json:"note,omitempty"`          // 备注：责任单位 / 经办人 / 口径坑（markdown）
	StandardCode string    `json:"standard_code,omitempty"` // 国标/行标/监管数据元编号（强格式 {标准域}:{编号}，如 GB:32100-2015、JR/T:0197-2020）
	Category     string    `json:"category,omitempty"`      // 分类路径，如 "客户域/联系方式"
	UpdatedAt    time.Time `json:"updated_at"`
}

// SourceTermFilter 术语查询过滤。
type SourceTermFilter struct {
	Category string // 分类过滤（前缀匹配，含子类）
	Query    string // 关键词（命中标准词/释义/别名）
}

// --- 响应类型 ---

// GlossaryStatsResponse 顶部统计栏。
type GlossaryStatsResponse struct {
	Terms         int `json:"terms"`
	Defined       int `json:"defined"`
	StandardTerms int `json:"standard_terms"`
	BoundFields   int `json:"bound_fields"`
	Dictionaries  int `json:"dictionaries"`
	Categories    int `json:"categories"`
}

// GlossaryTermListResponse 术语列表。
type GlossaryTermListResponse struct {
	Items []SourceTerm `json:"items"`
}

// SynonymItem 同义词归一条目。
type SynonymItem struct {
	ID       string   `json:"id"`
	Term     string   `json:"term"`
	Aliases  []string `json:"aliases"`
	Category string   `json:"category,omitempty"`
}

// SynonymListResponse 同义词列表。
type SynonymListResponse struct {
	Items []SynonymItem `json:"items"`
}

// DictionaryItem 字典表概要（区分 model_pack 内置只读与 workspace 扩展可写）。
type DictionaryItem struct {
	Key        string `json:"key"`
	Alias      string `json:"alias"`
	EntryCount int    `json:"entry_count"`
	Source     string `json:"source"`    // model_pack | workspace
	ReadOnly   bool   `json:"read_only"` // model_pack 固定为 true
}

// DictionaryListResponse 字典列表。
type DictionaryListResponse struct {
	Items []DictionaryItem `json:"items"`
}

// DictEntryItem 单条字典值。
type DictEntryItem struct {
	Code    string `json:"code"`
	Label   string `json:"label"`
	Meaning string `json:"meaning,omitempty"`
	State   string `json:"state"`
}

// DictEntryListResponse 字典值列表。
type DictEntryListResponse struct {
	Key      string          `json:"key"`
	Alias    string          `json:"alias"`
	Source   string          `json:"source"`    // model_pack | workspace
	ReadOnly bool            `json:"read_only"` // model_pack 固定为 true
	Entries  []DictEntryItem `json:"entries"`
}

// CategoryNode 分类树节点（运行时按术语 category 路径拼出）。
type CategoryNode struct {
	Key      string         `json:"key"`
	Label    string         `json:"label"`
	Count    int            `json:"count"`
	Children []CategoryNode `json:"children,omitempty"`
}

// CategoryTreeResponse 分类树。
type CategoryTreeResponse struct {
	Total int            `json:"total"`
	Nodes []CategoryNode `json:"nodes"`
}

// TermBindingItem 本体属性/子字段对源域术语的落标追溯条目（《数据标准贯标清单》）。
type TermBindingItem struct {
	TermRef      string `json:"term_ref"`
	TermID       string `json:"term_id,omitempty"`
	Term         string `json:"term"`
	StandardCode string `json:"standard_code,omitempty"`
	OwnerKind    string `json:"owner_kind"` // entity | struct | interface
	OwnerKey     string `json:"owner_key"`
	OwnerLabel   string `json:"owner_label"`
	FieldKey     string `json:"field_key"`
	FieldLabel   string `json:"field_label"`
	FieldType    string `json:"field_type"`
}

// TermBindingListResponse 贯标落标追溯列表响应。
type TermBindingListResponse struct {
	Items []TermBindingItem `json:"items"`
}
