package sqlite

import (
	"database/sql"
	"encoding/json"

	"dintal.io/ontology/schema"
)

// 本文件收录 sqlite 包内跨 store 文件共享的小工具函数，从 mysql 包对应实现镜像而来。
// 放在一处避免各 store 文件重复定义导致符号冲突（Go 同包内不允许重名顶层符号）。

// mustJSON 序列化任意值为 JSON，nil → "null"。失败返回 nil（不影响写入）。
func mustJSON(v any) []byte {
	if v == nil {
		return []byte("null")
	}
	b, _ := json.Marshal(v)
	return b
}

// marshalJSON 镜像 mysql 包 rule_trace.go 的 marshalJSON：返回 any 而非 []byte。
// nil / 空容器（空 slice、空 map）→ nil（写入 NULL，让 JSON 列保持可空）；
// 其余值正常 json.Marshal 成 []byte。rule_trace.go / capability_run.go 依赖此空容器归一语义。
func marshalJSON(v any) any {
	switch val := v.(type) {
	case nil:
		return nil
	case []string:
		if len(val) == 0 {
			return nil
		}
	case map[string]string:
		if len(val) == 0 {
			return nil
		}
	case map[string]any:
		if len(val) == 0 {
			return nil
		}
	case []ActionEffectRow:
		if len(val) == 0 {
			return nil
		}
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	return b
}

// defaultStr 空串兜底。
func defaultStr(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

// defaultSupplyKind 兜底 supply.kind，缺省按 declared。
func defaultSupplyKind(k string) string {
	if k == "" {
		return schema.SupplyDeclared
	}
	return k
}

// nullStr 空串 → nil（写入 NULL），供 registry/entity_relation 等可空列用。
// SQLite 驱动对 nil 写 NULL，对 "" 写空串，语义与 mysql 一致。
func nullStr(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// nullIfEmpty 同 nullStr，qa_index.go 镜像用（mysql 包里两者并存，这里保留同名以减少对照成本）。
func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// nullableJSON 空字节 → nil，避免向 JSON 列写空串导致后续 Unmarshal 报错。
func nullableJSON(b []byte) any {
	if len(b) == 0 {
		return nil
	}
	return string(b)
}

// relationConfidence 可空 confidence 列归一：NULL → 1.0（与 entity_relation DEFAULT 1.0 一致）。
func relationConfidence(c sql.NullFloat64) float64 {
	if !c.Valid {
		return 1.0
	}
	return c.Float64
}

// rowScanner 抽象 *sql.Row 与 *sql.Rows 共有的 Scan，供 capability_run 等单行/多行复用 scan 逻辑。
type rowScanner interface {
	Scan(dest ...any) error
}
