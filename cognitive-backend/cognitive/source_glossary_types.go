package cognitive

import "time"

// --- T-029 源域术语库 (Glossary) 类型 ---
//
// 术语库是源域规范化词表底座：释义/同义词归一/字典/分类。
// 编辑层 = SourceTerm（用户录入的标准词+释义+口径+别名+归一态），走 store 持久化。
// 只读层 = 字典（从模型包 OntologyModel.Dictionaries 读）。
// 见 [本体契约/术语库整改]。

// 术语状态机（与 spec State Matrix 对齐）。
const (
	SourceTermDraft        = "draft"         // 新建未启用
	SourceTermActive       = "active"        // 已启用
	SourceTermPendingMerge = "pending_merge" // 待归一：别名挂多候选标准词
	SourceTermDeprecated   = "deprecated"    // 废弃（不物理删，留历史引用）
)

// SourceTerm 源域术语 — 一个标准词及其释义、口径、别名、分类、归一态。
type SourceTerm struct {
	ID         string    `json:"id"`
	StandardID string    `json:"standard_id,omitempty"` // 归一目标标准词 ID；空=自身即标准词
	Term       string    `json:"term"`                  // 标准词
	Definition string    `json:"definition"`            // 释义（markdown）
	Usage      string    `json:"usage,omitempty"`       // 口径/坑（markdown）
	Aliases    []string  `json:"aliases"`               // 别名/同义词
	Category   string    `json:"category,omitempty"`    // 分类路径，如 "客户域/联系方式"
	Status     string    `json:"status"`                // draft/active/pending_merge/deprecated
	UpdatedAt  time.Time `json:"updated_at"`
}

// SourceTermFilter 术语查询过滤。
type SourceTermFilter struct {
	Status   string // 状态过滤
	Category string // 分类过滤（前缀匹配，含子类）
	Query    string // 关键词（命中标准词/释义/别名）
}

// --- 响应类型 ---

// GlossaryStatsResponse 顶部统计栏。
type GlossaryStatsResponse struct {
	Terms         int `json:"terms"`
	Defined       int `json:"defined"`
	Dictionaries  int `json:"dictionaries"`
	Categories    int `json:"categories"`
	PendingDefine int `json:"pending_define"`
	PendingMerge  int `json:"pending_merge"`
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
	Status   string   `json:"status"`
	Category string   `json:"category,omitempty"`
}

// SynonymListResponse 同义词列表。
type SynonymListResponse struct {
	Items []SynonymItem `json:"items"`
}

// DictionaryItem 字典表概要（从模型包派生）。
type DictionaryItem struct {
	Key        string `json:"key"`
	Alias      string `json:"alias"`
	EntryCount int    `json:"entry_count"`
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
	Key     string          `json:"key"`
	Alias   string          `json:"alias"`
	Entries []DictEntryItem `json:"entries"`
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
