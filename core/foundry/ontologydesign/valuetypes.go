package ontologydesign

import (
	"strings"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// validateTermRef 规范化并校验纯语义弱引用 term_ref（不触发任何运行时类型或数据校验）。
func validateTermRef(raw string) (string, error) {
	ref := strings.TrimSpace(raw)
	if ref == "" {
		return "", nil
	}
	if len(ref) > 192 || !validText(ref, "") {
		return "", invalid("业务术语引用格式无效")
	}
	return ref, nil
}

// rejectRetiredValueTypeFields 显式拦截已下线的独立 ValueType 绑定字段，防止静默吞掉导致约束丢失。
func rejectRetiredValueTypeFields(ref, version string) error {
	if strings.TrimSpace(ref) != "" || strings.TrimSpace(version) != "" {
		return invalid("%s", schema.ErrValueTypeRetired.Error())
	}
	return nil
}
