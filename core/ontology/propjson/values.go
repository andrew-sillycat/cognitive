// Package propjson preserves exact integer tokens in composite money values.
package propjson

import (
	"bytes"
	"encoding/json"
)

// Values is used only at JSON boundaries. Ordinary numeric properties keep
// encoding/json's float64 representation for existing query and rule callers.
type Values map[string]any

func (v *Values) UnmarshalJSON(data []byte) error {
	var props map[string]any
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if err := dec.Decode(&props); err != nil {
		return err
	}
	for key, x := range props {
		value, err := Normalize(x)
		if err != nil {
			return err
		}
		props[key] = value
	}
	*v = props
	return nil
}

// Normalize also handles the value stored in a registry inline feature.
func Normalize(value any) (any, error) {
	switch v := value.(type) {
	case json.Number:
		return v.Float64()
	case map[string]any:
		for key, item := range v {
			if key == "amount_fen" {
				continue
			}
			x, err := Normalize(item)
			if err != nil {
				return nil, err
			}
			v[key] = x
		}
	case []any:
		for i, item := range v {
			x, err := Normalize(item)
			if err != nil {
				return nil, err
			}
			v[i] = x
		}
	}
	return value, nil
}
