package glossary

import (
	"context"
	"errors"
)

var (
	ErrTermNotFound       = errors.New("source_glossary: term not found")
	ErrDictionaryNotFound = errors.New("source_glossary: dictionary not found")
	ErrDictEntryNotFound  = errors.New("source_glossary: dictionary entry not found")
)

// 字典独立 store：模型包内置字典（model_pack）权威只读，工作区扩展字典（workspace）落库可增删改。

// DictionaryEntry 字典值（可写）。
type DictionaryEntry struct {
	Code    string `json:"code"`
	Label   string `json:"label"`
	Meaning string `json:"meaning,omitempty"`
	State   string `json:"state,omitempty"` // active(默认)/deprecated
}

// Dictionary 字典（可写）。
type Dictionary struct {
	Key     string            `json:"key"`
	Alias   string            `json:"alias"`
	Entries []DictionaryEntry `json:"entries,omitempty"`
}

// DictionaryStore 字典可写仓储。
type DictionaryStore interface {
	List(ctx context.Context) ([]Dictionary, error)
	Get(ctx context.Context, key string) (*Dictionary, error)
	Save(ctx context.Context, d *Dictionary) error // upsert 字典
	AddEntry(ctx context.Context, dictKey string, e DictionaryEntry) error
	DeleteEntry(ctx context.Context, dictKey, code string) error
	Delete(ctx context.Context, key string) error
}
