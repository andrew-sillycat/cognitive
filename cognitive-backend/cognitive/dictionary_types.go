package cognitive

import "context"

// 字典独立 store（2026-06-30）：原本只从 model_pack 只读派生，无写入无种子。
// 现独立成可写 store + 种子（行政区划码/证件类型/状态码等），GET 优先 store 回退 model_pack。
// 不回写 model_pack：改包字典走 ChangeProposal（另一回事），store 是运行时覆盖层。

// DictionaryEntry 字典值（可写）。
type DictionaryEntry struct {
	Code    string `json:"code"`
	Label   string `json:"label"`
	Meaning string `json:"meaning,omitempty"`
	State   string `json:"state,omitempty"` // active(默认)/deprecated
}

// Dictionary 字典（可写）。
type Dictionary struct {
	Key     string             `json:"key"`
	Alias   string             `json:"alias"`
	Entries []DictionaryEntry  `json:"entries,omitempty"`
}

// DictionaryStore 字典可写仓储。
type DictionaryStore interface {
	List(ctx context.Context) ([]Dictionary, error)
	Get(ctx context.Context, key string) (*Dictionary, error)
	Save(ctx context.Context, d *Dictionary) error                 // upsert 字典
	AddEntry(ctx context.Context, dictKey string, e DictionaryEntry) error
	Delete(ctx context.Context, key string) error
}
