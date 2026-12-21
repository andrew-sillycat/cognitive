package validation

import (
	"fmt"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// Severity 校验结果严重程度
type Severity string

const (
	SeverityError   Severity = "error"   // 硬约束违反（rigid）— 拒绝写入
	SeverityAnomaly Severity = "anomaly" // 软约束违反（elastic/firm）— 写入但标记认知失调
)

// Result 校验结果
type Result struct {
	Passed    bool
	Errors    []Error
	Anomalies []Error
}

// Error 校验错误
type Error struct {
	Field    string
	Rule     string
	Message  string
	Severity Severity
}

// ValidateEntity 根据本体定义校验实体属性
func ValidateEntity(entityType *schema.EntityTypeDef, props map[string]any) *Result {
	var errors, anomalies []Error
	for name, def := range entityType.Properties {
		val, exists := props[name]
		if def.Required && !exists {
			errors = append(errors, Error{Field: name, Rule: "required", Message: fmt.Sprintf("%s is required", name), Severity: SeverityError})
			continue
		}
		if !exists || val == nil {
			continue
		}
		if def.Validation != nil {
			for _, e := range validateValue(name, val, def.Validation) {
				if isElastic(def.Validation) {
					e.Severity = SeverityAnomaly
					anomalies = append(anomalies, e)
				} else {
					e.Severity = SeverityError
					errors = append(errors, e)
				}
			}
		}
	}
	return &Result{Passed: len(errors) == 0, Errors: errors, Anomalies: anomalies}
}

func isElastic(v *schema.ValidationDef) bool {
	return v.Plasticity == schema.PlasticityElastic
}

func validateValue(field string, val any, v *schema.ValidationDef) []Error {
	var errors []Error
	if num, ok := toFloat64(val); ok {
		if v.Min != nil && num < *v.Min {
			errors = append(errors, Error{Field: field, Rule: "range", Message: fmt.Sprintf("%s must be >= %v", field, *v.Min)})
		}
		if v.Max != nil && num > *v.Max {
			errors = append(errors, Error{Field: field, Rule: "range", Message: fmt.Sprintf("%s must be <= %v", field, *v.Max)})
		}
	}
	if len(v.Enum) > 0 {
		if str, ok := val.(string); ok {
			found := false
			for _, e := range v.Enum {
				if e == str {
					found = true
					break
				}
			}
			if !found {
				errors = append(errors, Error{Field: field, Rule: "enum", Message: fmt.Sprintf("%s must be one of %v", field, v.Enum)})
			}
		}
	}
	return errors
}
