package scenario

import (
	"encoding/json"
	"errors"
	"maps"
	"slices"

	"github.com/andrew-sillycat/cognitive/core/ontology/derivation"
)

var ErrAlignment = errors.New("scenario: ambiguous business key or incompatible outputs")

// Change compares the same evaluated output in two adjacent stages. An
// absent step (e.g. human approval), changed contributors or an unevaluated
// output is not a zero and does not produce a numeric comparison.
type Change struct {
	Key    derivation.AlignmentKey `json:"key"`
	Port   string                  `json:"port"`
	Before derivation.Value        `json:"before"`
	After  derivation.Value        `json:"after"`
}

func compare(before, after []derivation.DerivationStep) ([]Change, error) {
	// Key fields are strings and ordered ID slices. JSON escapes separators
	// inside IDs and omits both empty and nil contributor lists.
	index := make(map[string]derivation.DerivationStep, len(before))
	for _, s := range before {
		k, err := json.Marshal(s.Key)
		if err != nil {
			return nil, err
		}
		if _, exists := index[string(k)]; exists {
			return nil, ErrAlignment
		}
		index[string(k)] = s
	}
	seen := make(map[string]bool, len(after))
	var changes []Change
	for _, s := range after {
		k, err := json.Marshal(s.Key)
		if err != nil {
			return nil, err
		}
		if seen[string(k)] {
			return nil, ErrAlignment
		}
		seen[string(k)] = true
		old, ok := index[string(k)]
		if !ok || old.Status != derivation.Evaluated || s.Status != derivation.Evaluated {
			continue
		}
		if !old.Key.Equal(s.Key) || old.Version != s.Version {
			return nil, ErrAlignment
		}
		for _, port := range slices.Sorted(maps.Keys(s.Outputs)) {
			v, ok := old.Outputs[port]
			if !ok {
				continue
			}
			next := s.Outputs[port]
			if v.Type != next.Type {
				return nil, ErrAlignment
			}
			if v != next {
				changes = append(changes, Change{Key: s.Key, Port: port, Before: v, After: next})
			}
		}
	}
	return changes, nil
}
