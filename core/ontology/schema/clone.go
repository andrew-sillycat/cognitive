package schema

import "reflect"

// CloneOntologyModel returns an isolated copy of a runtime snapshot. Ontology
// models contain nested maps, slices and pointers (including feature
// projections and storage locators), so copying only the top-level structs
// would let sandbox/evolution writes mutate historical snapshots.
func CloneOntologyModel(source *OntologyModel) *OntologyModel {
	if source == nil {
		return nil
	}
	return cloneOntologyValue(reflect.ValueOf(source)).Interface().(*OntologyModel)
}

func cloneOntologyValue(source reflect.Value) reflect.Value {
	if !source.IsValid() {
		return source
	}
	switch source.Kind() {
	case reflect.Pointer:
		if source.IsNil() {
			return reflect.Zero(source.Type())
		}
		clone := reflect.New(source.Type().Elem())
		clone.Elem().Set(cloneOntologyValue(source.Elem()))
		return clone
	case reflect.Interface:
		if source.IsNil() {
			return reflect.Zero(source.Type())
		}
		clone := reflect.New(source.Type()).Elem()
		clone.Set(cloneOntologyValue(source.Elem()))
		return clone
	case reflect.Map:
		if source.IsNil() {
			return reflect.Zero(source.Type())
		}
		clone := reflect.MakeMapWithSize(source.Type(), source.Len())
		iterator := source.MapRange()
		for iterator.Next() {
			clone.SetMapIndex(cloneOntologyValue(iterator.Key()), cloneOntologyValue(iterator.Value()))
		}
		return clone
	case reflect.Slice:
		if source.IsNil() {
			return reflect.Zero(source.Type())
		}
		clone := reflect.MakeSlice(source.Type(), source.Len(), source.Len())
		for index := 0; index < source.Len(); index++ {
			clone.Index(index).Set(cloneOntologyValue(source.Index(index)))
		}
		return clone
	case reflect.Array:
		clone := reflect.New(source.Type()).Elem()
		for index := 0; index < source.Len(); index++ {
			clone.Index(index).Set(cloneOntologyValue(source.Index(index)))
		}
		return clone
	case reflect.Struct:
		// Copy the complete value first so structs with unexported immutable
		// fields (for example time.Time inside extension data) remain valid.
		clone := reflect.New(source.Type()).Elem()
		clone.Set(source)
		for index := 0; index < source.NumField(); index++ {
			if source.Type().Field(index).PkgPath != "" {
				continue
			}
			clone.Field(index).Set(cloneOntologyValue(source.Field(index)))
		}
		return clone
	default:
		return source
	}
}

// ClonePropertyValues snapshots a JSON-compatible patch without converting
// integer amounts to float64 or sharing nested maps and slices with its author.
func ClonePropertyValues(values map[string]any) map[string]any {
	return cloneOntologyValue(reflect.ValueOf(values)).Interface().(map[string]any)
}
