package llm

import (
	"bytes"
	"container/list"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"sync"
)

// ToolDefinition describes an outbound tool declaration sent to a model provider.
type ToolDefinition struct {
	Name          string          `json:"name"`
	Description   string          `json:"description,omitempty"`
	Parameters    map[string]any  `json:"parameters,omitempty"`
	RawParameters json.RawMessage `json:"-"`
	DeferLoading  bool            `json:"defer_loading,omitempty"`
}

// ToolSchemaError reports a local structural tool-schema failure before any HTTP request is sent.
type ToolSchemaError struct {
	ToolName string
	Cause    error
}

func (e *ToolSchemaError) Error() string {
	return fmt.Sprintf("tool %q parameters: %v", e.ToolName, e.Cause)
}

func (e *ToolSchemaError) Unwrap() error { return e.Cause }

// IsToolSchemaError reports whether err originated from local tool-schema validation.
func IsToolSchemaError(err error) bool {
	var target *ToolSchemaError
	return errors.As(err, &target)
}

// NormalizeDeferredSurface clears DeferLoading when every tool in a narrowed
// surface is marked deferred, avoiding strict provider 400 rejections
// ("All tools cannot be deferred.") without mutating the caller's slice.
func NormalizeDeferredSurface(defs []ToolDefinition) []ToolDefinition {
	if len(defs) == 0 {
		return nil
	}
	out := make([]ToolDefinition, len(defs))
	copy(out, defs)
	hasNonDeferred := false
	for _, d := range out {
		if !d.DeferLoading {
			hasNonDeferred = true
			break
		}
	}
	if !hasNonDeferred {
		for i := range out {
			out[i].DeferLoading = false
		}
	}
	return out
}

// SanitizeToolSchema removes nil optional schema keywords while preserving
// legitimate null values inside enum, const, default, examples, or extensions,
// and ensures the root schema declares type="object" and properties={}.
func SanitizeToolSchema(schema map[string]any) map[string]any {
	out := sanitizeSchemaNode(schema)
	if _, ok := out["type"]; !ok {
		out["type"] = "object"
	}
	if _, ok := out["properties"]; !ok {
		out["properties"] = map[string]any{}
	}
	return out
}

func sanitizeSchemaNode(schema map[string]any) map[string]any {
	if schema == nil {
		return map[string]any{}
	}
	out := make(map[string]any, len(schema))
	for k, v := range schema {
		if isNilSchemaValue(v) && optionalSchemaKeyword(k) {
			continue
		}
		switch k {
		case "properties", "patternProperties", "$defs", "definitions", "dependentSchemas":
			if children, ok := schemaMap(v); ok {
				for name, child := range children {
					children[name] = sanitizeSchemaValue(child)
				}
				out[k] = children
			} else {
				out[k] = cloneValue(v)
			}
		case "dependencies":
			if children, ok := schemaMap(v); ok {
				for name, child := range children {
					if node, ok := schemaMap(child); ok {
						children[name] = sanitizeSchemaNode(node)
					} else {
						children[name] = cloneValue(child)
					}
				}
				out[k] = children
			} else {
				out[k] = cloneValue(v)
			}
		case "items", "additionalItems", "contains", "additionalProperties", "unevaluatedProperties",
			"unevaluatedItems", "propertyNames", "not", "if", "then", "else", "contentSchema",
			"allOf", "anyOf", "oneOf", "prefixItems":
			out[k] = sanitizeSchemaValue(v)
		default:
			out[k] = cloneValue(v)
		}
	}
	return out
}

func optionalSchemaKeyword(key string) bool {
	switch key {
	case "type", "properties", "required", "enum", "items", "additionalItems", "contains",
		"additionalProperties", "unevaluatedProperties", "unevaluatedItems", "propertyNames",
		"allOf", "anyOf", "oneOf", "prefixItems", "not", "if", "then", "else",
		"patternProperties", "$defs", "definitions", "dependentSchemas", "dependentRequired",
		"dependencies", "contentSchema", "title", "description", "examples", "$schema", "$id", "$ref",
		"minimum", "maximum", "exclusiveMinimum", "exclusiveMaximum", "multipleOf",
		"minLength", "maxLength", "pattern", "format", "minItems", "maxItems", "uniqueItems",
		"minContains", "maxContains", "minProperties", "maxProperties":
		return true
	default:
		return false
	}
}

func sanitizeSchemaValue(value any) any {
	if schema, ok := schemaMap(value); ok {
		return sanitizeSchemaNode(schema)
	}
	v := reflect.ValueOf(value)
	if v.IsValid() && (v.Kind() == reflect.Array || v.Kind() == reflect.Slice) {
		out := make([]any, v.Len())
		for i := range out {
			out[i] = sanitizeSchemaValue(v.Index(i).Interface())
		}
		return out
	}
	return cloneValue(value)
}

func schemaMap(value any) (map[string]any, bool) {
	v := reflect.ValueOf(value)
	if !v.IsValid() || v.Kind() != reflect.Map || v.Type().Key().Kind() != reflect.String {
		return nil, false
	}
	out := make(map[string]any, v.Len())
	iter := v.MapRange()
	for iter.Next() {
		out[iter.Key().String()] = iter.Value().Interface()
	}
	return out, true
}

func isNilSchemaValue(value any) bool {
	v := reflect.ValueOf(value)
	if !v.IsValid() {
		return true
	}
	switch v.Kind() {
	case reflect.Map, reflect.Slice, reflect.Pointer, reflect.Interface:
		return v.IsNil()
	default:
		return false
	}
}

func cloneValue(value any) any {
	if value == nil {
		return nil
	}
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.Map:
		if v.IsNil() {
			return nil
		}
		if v.Type().Key().Kind() == reflect.String {
			out := make(map[string]any, v.Len())
			iter := v.MapRange()
			for iter.Next() {
				out[iter.Key().String()] = cloneValue(iter.Value().Interface())
			}
			return out
		}
	case reflect.Slice:
		if v.IsNil() {
			return nil
		}
		if v.Type().Elem().Kind() == reflect.Uint8 {
			b := make([]byte, v.Len())
			reflect.Copy(reflect.ValueOf(b), v)
			return b
		}
		out := make([]any, v.Len())
		for i := range out {
			out[i] = cloneValue(v.Index(i).Interface())
		}
		return out
	}
	return value
}

const schemaCacheCapacity = 1024

type schemaCacheKey struct {
	rawInput bool
	digest   [sha256.Size]byte
}

type schemaCacheEntry struct {
	key schemaCacheKey
	raw json.RawMessage
	err error
}

type schemaCacheStore struct {
	mu      sync.Mutex
	entries map[schemaCacheKey]*list.Element
	order   *list.List
}

var globalSchemaCache = &schemaCacheStore{
	entries: make(map[schemaCacheKey]*list.Element),
	order:   list.New(),
}

func (c *schemaCacheStore) lookup(key schemaCacheKey) (json.RawMessage, error, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	el, ok := c.entries[key]
	if !ok {
		return nil, nil, false
	}
	c.order.MoveToFront(el)
	entry := el.Value.(*schemaCacheEntry)
	return entry.raw, entry.err, true
}

func (c *schemaCacheStore) store(key schemaCacheKey, raw json.RawMessage, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if el, ok := c.entries[key]; ok {
		entry := el.Value.(*schemaCacheEntry)
		entry.raw = raw
		entry.err = err
		c.order.MoveToFront(el)
		return
	}
	el := c.order.PushFront(&schemaCacheEntry{key: key, raw: raw, err: err})
	c.entries[key] = el
	for c.order.Len() > schemaCacheCapacity {
		back := c.order.Back()
		if back == nil {
			break
		}
		c.order.Remove(back)
		delete(c.entries, back.Value.(*schemaCacheEntry).key)
	}
}

// PrepareToolSchemaForWire sanitizes and structurally validates an outbound tool
// parameter schema across OpenAI, Anthropic, Gemini, and Pangu adapters.
// Root schemas must have type="object" and must not use root oneOf/anyOf/allOf.
func PrepareToolSchemaForWire(tool ToolDefinition) (json.RawMessage, error) {
	if tool.Name == "" {
		return nil, &ToolSchemaError{ToolName: "<unnamed>", Cause: errors.New("tool name is required")}
	}
	raw := tool.RawParameters
	rawInput := len(raw) > 0
	if !rawInput {
		params := tool.Parameters
		if params == nil {
			params = map[string]any{}
		}
		encoded, err := json.Marshal(params)
		if err != nil {
			return nil, &ToolSchemaError{ToolName: tool.Name, Cause: fmt.Errorf("encode schema: %w", err)}
		}
		raw = encoded
	}
	key := schemaCacheKey{rawInput: rawInput, digest: sha256.Sum256(raw)}
	if cachedRaw, cachedErr, ok := globalSchemaCache.lookup(key); ok {
		if cachedErr != nil {
			return nil, &ToolSchemaError{ToolName: tool.Name, Cause: cachedErr}
		}
		return append(json.RawMessage(nil), cachedRaw...), nil
	}
	out, err := prepareToolSchemaUncached(raw, rawInput)
	globalSchemaCache.store(key, out, err)
	if err != nil {
		return nil, &ToolSchemaError{ToolName: tool.Name, Cause: err}
	}
	return append(json.RawMessage(nil), out...), nil
}

func prepareToolSchemaUncached(raw json.RawMessage, rawInput bool) (json.RawMessage, error) {
	if !json.Valid(raw) {
		return nil, errors.New("$: invalid JSON")
	}
	var schema map[string]any
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&schema); err != nil || schema == nil {
		return nil, errors.New("$: tool parameters must be an object schema")
	}
	clean := SanitizeToolSchema(schema)
	if clean["type"] != "object" {
		return nil, errors.New("$.type: tool parameters must have type object")
	}
	for _, kw := range []string{"oneOf", "anyOf", "allOf"} {
		if _, exists := clean[kw]; exists {
			return nil, fmt.Errorf("$.%s: unsupported at tool schema root; declare object properties and validate cross-field constraints before execution", kw)
		}
	}
	if err := validateSchemaShape(clean, "$"); err != nil {
		return nil, err
	}
	if !rawInput {
		return json.Marshal(clean)
	}
	if reflect.DeepEqual(schema, clean) {
		return append(json.RawMessage(nil), raw...), nil
	}
	return marshalInSchemaOrder(raw, clean)
}

func validateSchemaShape(schema map[string]any, path string) error {
	if properties, exists := schema["properties"]; exists {
		if _, ok := properties.(map[string]any); !ok {
			return fmt.Errorf("%s.properties: must be an object", path)
		}
	}
	if required, exists := schema["required"]; exists {
		names, ok := required.([]any)
		if !ok {
			return fmt.Errorf("%s.required: must be an array of property names", path)
		}
		seen := make(map[string]bool, len(names))
		for _, item := range names {
			name, ok := item.(string)
			if !ok || name == "" || seen[name] {
				return fmt.Errorf("%s.required: names must be unique non-empty strings", path)
			}
			seen[name] = true
			if props, ok := schema["properties"].(map[string]any); ok {
				if _, declared := props[name]; !declared {
					return fmt.Errorf("%s.required: property %q is not declared in properties", path, name)
				}
			}
		}
	}
	for _, kw := range []string{"properties", "patternProperties", "$defs", "definitions", "dependentSchemas"} {
		if val, exists := schema[kw]; exists {
			children, ok := val.(map[string]any)
			if !ok {
				return fmt.Errorf("%s.%s: must be an object", path, kw)
			}
			for _, name := range sortedKeys(children) {
				if err := validateSubschema(children[name], fmt.Sprintf("%s.%s[%q]", path, kw, name)); err != nil {
					return err
				}
			}
		}
	}
	for _, kw := range []string{"allOf", "anyOf", "oneOf", "prefixItems"} {
		if val, exists := schema[kw]; exists {
			children, ok := val.([]any)
			if !ok || len(children) == 0 {
				return fmt.Errorf("%s.%s: must be a non-empty schema array", path, kw)
			}
			for i, child := range children {
				if err := validateSubschema(child, fmt.Sprintf("%s.%s[%d]", path, kw, i)); err != nil {
					return err
				}
			}
		}
	}
	for _, kw := range []string{"items", "additionalItems", "contains", "additionalProperties",
		"unevaluatedProperties", "unevaluatedItems", "propertyNames", "not", "if", "then", "else", "contentSchema"} {
		if val, exists := schema[kw]; exists {
			if tuple, ok := val.([]any); ok && kw == "items" {
				for i, child := range tuple {
					if err := validateSubschema(child, fmt.Sprintf("%s.items[%d]", path, i)); err != nil {
						return err
					}
				}
				continue
			}
			if err := validateSubschema(val, path+"."+kw); err != nil {
				return err
			}
		}
	}
	return nil
}

func validateSubschema(value any, path string) error {
	switch child := value.(type) {
	case map[string]any:
		return validateSchemaShape(child, path)
	case bool:
		return nil
	default:
		return fmt.Errorf("%s: must be an object or boolean schema", path)
	}
}

func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func marshalInSchemaOrder(raw json.RawMessage, value any) ([]byte, error) {
	if object, ok := value.(map[string]any); ok {
		dec := json.NewDecoder(bytes.NewReader(raw))
		start, err := dec.Token()
		if err != nil || start != json.Delim('{') {
			return json.Marshal(value)
		}
		var out bytes.Buffer
		out.WriteByte('{')
		seen := map[string]bool{}
		appendField := func(key string, old json.RawMessage) error {
			encoded, err := marshalInSchemaOrder(old, object[key])
			if err != nil {
				return err
			}
			if len(seen) > 0 {
				out.WriteByte(',')
			}
			name, _ := json.Marshal(key)
			out.Write(name)
			out.WriteByte(':')
			out.Write(encoded)
			seen[key] = true
			return nil
		}
		for dec.More() {
			tok, err := dec.Token()
			if err != nil {
				return nil, err
			}
			key := tok.(string)
			var old json.RawMessage
			if err := dec.Decode(&old); err != nil {
				return nil, err
			}
			if _, exists := object[key]; exists && !seen[key] {
				if err := appendField(key, old); err != nil {
					return nil, err
				}
			}
		}
		for _, key := range sortedKeys(object) {
			if !seen[key] {
				if err := appendField(key, nil); err != nil {
					return nil, err
				}
			}
		}
		out.WriteByte('}')
		return out.Bytes(), nil
	}
	return json.Marshal(value)
}
