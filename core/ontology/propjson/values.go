// Package propjson preserves JSON number tokens inside composite objects.
package propjson

import (
	"bytes"
	"encoding/json"
)

// Values is used only at JSON boundaries. Top-level scalars and scalar arrays keep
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
		// Leave nested tokens intact until the declared field type is known.
		// Arbitrary financial field names must work just like Money.amount_fen.
		return v, nil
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
