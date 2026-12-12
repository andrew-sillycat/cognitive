package valuetypes

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"time"
)

// ValidateDefinition refuses constraints the shared runtime cannot enforce.
// Draft type storage remains more permissive; unsupported definitions cannot execute.
func ValidateDefinition(v ValueType) error {
	switch v.BaseType {
	case "string", "date", "timestamp", "boolean", "integer", "long", "double", "decimal":
	default:
		return fmt.Errorf("%w: unsupported base type", ErrInvalid)
	}
	for key, value := range v.Constraints {
		switch key {
		case "regex":
			pattern, ok := value.(string)
			if !ok || len(pattern) > 8192 {
				return fmt.Errorf("%w: invalid regex constraint", ErrInvalid)
			}
			if _, err := regexp.Compile(pattern); err != nil {
				return fmt.Errorf("%w: invalid regex constraint", ErrInvalid)
			}
			if v.BaseType != "string" && v.BaseType != "date" && v.BaseType != "timestamp" {
				return fmt.Errorf("%w: regex requires text type", ErrInvalid)
			}
		case "min_length", "max_length":
			n, ok := value.(float64)
			if !ok || math.IsNaN(n) || math.IsInf(n, 0) || n < 0 || math.Trunc(n) != n {
				return fmt.Errorf("%w: invalid length constraint", ErrInvalid)
			}
			if v.BaseType != "string" && v.BaseType != "date" && v.BaseType != "timestamp" {
				return fmt.Errorf("%w: length requires text type", ErrInvalid)
			}
		case "min", "max":
			n, ok := value.(float64)
			if !ok || math.IsNaN(n) || math.IsInf(n, 0) {
				return fmt.Errorf("%w: invalid numeric constraint", ErrInvalid)
			}
			if v.BaseType != "integer" && v.BaseType != "long" && v.BaseType != "double" && v.BaseType != "decimal" {
				return fmt.Errorf("%w: numeric constraint requires number type", ErrInvalid)
			}
		case "enum":
			items, ok := value.([]any)
			if !ok || len(items) == 0 || len(items) > 1000 {
				return fmt.Errorf("%w: invalid enum", ErrInvalid)
			}
			base := v
			base.Constraints = nil
			for _, item := range items {
				if err := ValidateValue(base, item); err != nil {
					return err
				}
			}
		default:
			return fmt.Errorf("%w: unsupported constraint %s", ErrInvalid, key)
		}
	}
	for _, pair := range [][2]string{{"min", "max"}, {"min_length", "max_length"}} {
		lo, ok := v.Constraints[pair[0]].(float64)
		hi, exists := v.Constraints[pair[1]].(float64)
		if ok && exists && lo > hi {
			return fmt.Errorf("%w: contradictory bounds", ErrInvalid)
		}
	}
	return nil
}

func ValidateValue(v ValueType, value any) error {
	if err := ValidateDefinition(v); err != nil {
		return err
	}
	invalid := func() error { return fmt.Errorf("不符合 %s@%s (%s)", v.ID, v.Version, v.BaseType) }
	switch v.BaseType {
	case "string", "date", "timestamp":
		text, ok := value.(string)
		if !ok || len(text) > 32768 {
			return invalid()
		}
		if v.BaseType == "date" {
			if _, err := time.Parse("2006-01-02", text); err != nil {
				return invalid()
			}
		}
		if v.BaseType == "timestamp" {
			if _, err := time.Parse(time.RFC3339Nano, text); err != nil {
				return invalid()
			}
		}
		if pattern, ok := v.Constraints["regex"].(string); ok {
			compiled, err := regexp.Compile(pattern)
			if err != nil || !compiled.MatchString(text) {
				return invalid()
			}
		}
		length := float64(len([]rune(text)))
		if n, ok := v.Constraints["min_length"].(float64); ok && length < n {
			return invalid()
		}
		if n, ok := v.Constraints["max_length"].(float64); ok && length > n {
			return invalid()
		}
	case "boolean":
		if _, ok := value.(bool); !ok {
			return invalid()
		}
	case "integer", "long", "double", "decimal":
		n, ok := value.(float64)
		if !ok || math.IsNaN(n) || math.IsInf(n, 0) {
			return invalid()
		}
		if (v.BaseType == "integer" || v.BaseType == "long") && (math.Trunc(n) != n || math.Abs(n) > 9007199254740991) {
			return invalid()
		}
		if min, ok := v.Constraints["min"].(float64); ok && n < min {
			return invalid()
		}
		if max, ok := v.Constraints["max"].(float64); ok && n > max {
			return invalid()
		}
	default:
		return invalid()
	}
	if enums, ok := v.Constraints["enum"].([]any); ok {
		encoded, _ := json.Marshal(value)
		matched := false
		for _, candidate := range enums {
			raw, _ := json.Marshal(candidate)
			if string(encoded) == string(raw) {
				matched = true
			}
		}
		if !matched {
			return invalid()
		}
	}
	return nil
}
