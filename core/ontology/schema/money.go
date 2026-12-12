package schema

import (
	"encoding/json"
	"fmt"
	"strings"
)

// ValidateMoneyPatch checks supplied top-level Money values independently of
// prior state. Required host properties are checked on the resulting snapshot.
func ValidateMoneyPatch(et EntityTypeDef, props map[string]any) error {
	for key, v := range props {
		def, ok := et.Properties[key]
		if !ok {
			if root, _, dot := strings.Cut(key, "."); dot && et.Properties[root].StructRef == BuiltinStructMoney {
				return fmt.Errorf("STRUCT_PATH %s: replace the whole Money value", key)
			}
			continue
		}
		if def.Type != ValueTypeStruct || def.StructRef != BuiltinStructMoney {
			continue
		}
		if issue := CheckMoney(key, v); issue != nil {
			return issue
		}
	}
	return nil
}

type MoneyIssue struct {
	Code    string `json:"code"`
	Path    string `json:"path"`
	Message string `json:"message"`
}

func (e MoneyIssue) Error() string { return fmt.Sprintf("%s %s: %s", e.Code, e.Path, e.Message) }

// CheckMoney returns the first actionable error for a complete Money value.
func CheckMoney(key string, value any) *MoneyIssue {
	m, ok := value.(map[string]any)
	if !ok {
		return &MoneyIssue{"STRUCT_INVALID", key, "请提供完整金额对象。"}
	}
	if m["currency"] == nil || m["currency"] == "" {
		return &MoneyIssue{"STRUCT_REQUIRED", key + ".currency", "缺少币种，请补充来源。"}
	}
	if m["amount_fen"] == nil || m["amount_fen"] == "" {
		return &MoneyIssue{"STRUCT_REQUIRED", key + ".amount_fen", "缺少金额，请补充来源。"}
	}
	for field := range m {
		if field != "currency" && field != "amount_fen" && field != "raw_text" {
			return &MoneyIssue{"STRUCT_UNKNOWN", key + "." + field, "未知金额字段。"}
		}
	}
	c, ok := m["currency"].(string)
	if !ok || len(c) != 3 || strings.Trim(c, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") != "" {
		return &MoneyIssue{"STRUCT_INVALID", key + ".currency", "币种须为三个大写英文字母。"}
	}
	valid := false
	switch n := m["amount_fen"].(type) {
	case int, int64:
		valid = true
	case json.Number:
		_, err := n.Int64()
		valid = err == nil && json.Valid([]byte(n))
	}
	if !valid {
		return &MoneyIssue{"STRUCT_INVALID", key + ".amount_fen", "金额须为 int64 范围内的整数分值。"}
	}
	if raw, exists := m["raw_text"]; exists {
		if _, ok := raw.(string); !ok {
			return &MoneyIssue{"STRUCT_INVALID", key + ".raw_text", "金额原文须为文本。"}
		}
	}
	return nil
}
