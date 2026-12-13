package ontologydesign

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"dintal.io/harvest/foundry/valuetypes"
	"dintal.io/ontology/schema"
)

// ValueTypeStore resolves workspace-scoped reusable Value Types for property bindings.
type ValueTypeStore interface {
	Get(ctx context.Context, ns, id, version string) (*valuetypes.ValueType, error)
}

func (s *Service) WithValueTypes(v ValueTypeStore) *Service {
	if v != nil {
		s.values = v
	}
	return s
}

func validateValueTypePair(propType, ref, version string) (string, string, error) {
	ref = strings.TrimSpace(ref)
	version = strings.TrimSpace(version)
	if ref == "" && version == "" {
		return "", "", nil
	}
	if ref == "" || version == "" {
		return "", "", invalid("绑定值类型时必须同时指定标识和版本号")
	}
	if len(ref) > 192 || len(version) > 80 || !validText(ref, version) {
		return "", "", invalid("值类型标识或版本号格式无效")
	}
	if !schema.SupportsValueTypeBinding(propType) {
		return "", "", invalid("属性类型 %q 不支持绑定标量值类型", propType)
	}
	return ref, version, nil
}

func (s *Service) verifyValueTypeInScope(ctx context.Context, propType, ref, version string, namespaces []string) error {
	ref, version, err := validateValueTypePair(propType, ref, version)
	if err != nil || ref == "" {
		return err
	}
	if s == nil || s.values == nil || len(namespaces) == 0 {
		return nil
	}
	checked := false
	for _, ns := range namespaces {
		if ns == "" {
			continue
		}
		checked = true
		vt, getErr := s.values.Get(ctx, ns, ref, version)
		if getErr == nil && vt != nil {
			if !schema.CompatibleValueBaseType(vt.BaseType, propType) {
				return invalid("值类型 %s@%s（基础类型 %s）与属性类型 %s 不兼容", ref, version, vt.BaseType, propType)
			}
			return nil
		}
		if getErr != nil && !errors.Is(getErr, sql.ErrNoRows) {
			return getErr
		}
	}
	if !checked {
		return nil
	}
	return invalid("当前工作区未找到值类型 %s@%s，请先在「值类型」中创建", ref, version)
}
