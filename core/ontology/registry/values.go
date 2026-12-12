package registry

import (
	"bytes"
	"encoding/json"

	"dintal.io/ontology/propjson"
)

// DecodeStoredValues reads both representations before NormalizeFeatureStorage
// makes the inline feature authoritative.
func (e *Entity) DecodeStoredValues(props, inline []byte) error {
	if len(props) > 0 {
		if err := json.Unmarshal(props, (*propjson.Values)(&e.Props)); err != nil {
			return err
		}
	}
	if len(inline) == 0 {
		return nil
	}
	dec := json.NewDecoder(bytes.NewReader(inline))
	dec.UseNumber()
	if err := dec.Decode(&e.InlineValues); err != nil {
		return err
	}
	for name, f := range e.InlineValues {
		value, err := propjson.Normalize(f.Value)
		if err != nil {
			return err
		}
		f.Value = value
		e.InlineValues[name] = f
	}
	return nil
}
