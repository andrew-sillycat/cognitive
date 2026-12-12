package schema

import (
	"encoding/json"
	"fmt"
	"maps"
	"math/big"
	"reflect"
	"slices"
	"strings"
)

// TruthDecision identifies the complete candidate selected for one property.
// A missing decision is never permission to combine parts of candidates.
type TruthDecision struct {
	Source      string            `json:"source"`
	Comparisons map[string]string `json:"comparisons"`
}

func CompositePolicyError(p PropertyDef) error {
	tp := p.TruthPolicy
	if tp == nil || !IsStructTypeRef(p.Type) {
		return nil
	}
	switch tp.ResolutionStrategy {
	case "", TruthResolutionExactConsensus, TruthResolutionPriorityWithCheck, TruthResolutionConservativeMax:
	default:
		return fmt.Errorf("unknown strategy")
	}
	money := p.Type == ValueTypeStruct && p.StructRef == BuiltinStructMoney
	if tp.ResolutionStrategy == TruthResolutionConservativeMax && !money {
		return fmt.Errorf("conservative_max requires Money")
	}
	if err := ValidateDecimalThreshold(tp.DeviationThreshold); err != nil {
		return err
	}
	if raw := strings.TrimSpace(tp.DeviationThreshold); raw != "" {
		r, ok := new(big.Rat).SetString(raw)
		if !ok || r.Cmp(big.NewRat(1, 1)) > 0 {
			return fmt.Errorf("invalid deviation threshold")
		}
		if r.Sign() != 0 && (!money || (tp.ResolutionStrategy != TruthResolutionPriorityWithCheck && tp.ResolutionStrategy != TruthResolutionConservativeMax)) {
			return fmt.Errorf("nonzero deviation requires priority_with_check or conservative_max on Money")
		}
	}
	return nil
}

func (m *OntologyModel) ResolveCompositeTruth(et EntityTypeDef, key string, values map[string]any) (TruthDecision, error) {
	p := et.Properties[key]
	tp := p.TruthPolicy
	var empty TruthDecision
	if !IsStructTypeRef(p.Type) || tp == nil || len(values) == 0 {
		return empty, fmt.Errorf("%s: expected candidates and a composite truth policy", key)
	}
	if err := CompositePolicyError(p); err != nil {
		return empty, err
	}
	if len(values) < 2 && (len(tp.AuthorityOrder) > 1 || tp.ResolutionStrategy == TruthResolutionExactConsensus) {
		return empty, fmt.Errorf("%s: two distinct sources required", key)
	}
	sources := slices.Sorted(maps.Keys(values))
	if len(tp.AuthorityOrder) > 0 {
		for _, s := range sources {
			if !slices.Contains(tp.AuthorityOrder, s) {
				return empty, fmt.Errorf("%s: unknown source %s", key, s)
			}
		}
		slices.SortStableFunc(sources, func(a, b string) int { return slices.Index(tp.AuthorityOrder, a) - slices.Index(tp.AuthorityOrder, b) })
	}
	for _, s := range sources {
		if strings.TrimSpace(s) == "" {
			return empty, fmt.Errorf("%s: empty source", key)
		}
		if err := m.ValidateStructPatch(et, map[string]any{key: values[s]}); err != nil {
			return empty, fmt.Errorf("%s: %w", s, err)
		}
	}
	selected := sources[0]
	money := p.Type == ValueTypeStruct && p.StructRef == BuiltinStructMoney
	amount := func(s string) *big.Int {
		n, _ := new(big.Int).SetString(fmt.Sprint(values[s].(map[string]any)["amount_fen"]), 10)
		return n
	}
	if money {
		for _, s := range sources[1:] {
			if values[selected].(map[string]any)["currency"] != values[s].(map[string]any)["currency"] {
				return empty, fmt.Errorf("%s: currency conflict between %s and %s", key, selected, s)
			}
			if tp.ResolutionStrategy == TruthResolutionConservativeMax && amount(s).Cmp(amount(selected)) > 0 {
				selected = s
			}
		}
	}
	decision := TruthDecision{Source: selected, Comparisons: map[string]string{}}
	limit := new(big.Rat)
	if raw := strings.TrimSpace(tp.DeviationThreshold); raw != "" {
		limit.SetString(raw)
	}
	for _, s := range sources {
		if s == selected {
			decision.Comparisons[s] = "selected"
			continue
		}
		if money {
			a, b := amount(selected), amount(s)
			if a.Cmp(b) == 0 {
				decision.Comparisons[s] = "equal"
				continue
			}
			if tp.ResolutionStrategy == TruthResolutionConservativeMax && strings.TrimSpace(tp.DeviationThreshold) == "" {
				decision.Comparisons[s] = "lower"
				continue
			}
			if (tp.ResolutionStrategy == TruthResolutionConservativeMax || tp.ResolutionStrategy == TruthResolutionPriorityWithCheck && len(tp.AuthorityOrder) > 0) && a.Sign()*b.Sign() >= 0 {
				diff := new(big.Int).Sub(a, b)
				diff.Abs(diff)
				den := new(big.Int).Abs(a)
				if den.CmpAbs(b) < 0 {
					den.Abs(b)
				}
				if new(big.Rat).SetFrac(diff, den).Cmp(limit) <= 0 {
					decision.Comparisons[s] = "within_tolerance"
					continue
				}
			}
		} else if m.sameComposite(p.Type, p.StructRef, values[selected], values[s]) {
			decision.Comparisons[s] = "equal"
			continue
		}
		return empty, fmt.Errorf("%s: truth conflict between %s and %s", key, selected, s)
	}
	return decision, nil
}

// Inputs have already passed schema validation. Keep array order and compare
// dates by both endpoints. Only declared Money values ignore raw_text.
func (m *OntologyModel) sameComposite(typ, ref string, a, b any) bool {
	if typ == ValueTypeStructArray {
		x, y := reflect.ValueOf(a), reflect.ValueOf(b)
		if x.Len() != y.Len() {
			return false
		}
		for i := 0; i < x.Len(); i++ {
			if !m.sameComposite(ValueTypeStruct, ref, x.Index(i).Interface(), y.Index(i).Interface()) {
				return false
			}
		}
		return true
	}
	if typ != ValueTypeStruct {
		if typ == ValueTypeDecimal || typ == ValueTypeRateBps {
			x, ok := new(big.Rat).SetString(fmt.Sprint(a))
			y, valid := new(big.Rat).SetString(fmt.Sprint(b))
			return ok && valid && x.Cmp(y) == 0
		}
		x, err := json.Marshal(a)
		y, e := json.Marshal(b)
		return err == nil && e == nil && string(x) == string(y)
	}
	x, y := a.(map[string]any), b.(map[string]any)
	def, _ := ResolveStructType(m.StructTypes, ref)
	for k, f := range def.Fields {
		if ref == BuiltinStructMoney && k == "raw_text" {
			continue
		}
		v, ok := x[k]
		w, exists := y[k]
		if ok != exists || ok && !m.sameComposite(f.Type, f.StructRef, v, w) {
			return false
		}
	}
	return true
}
