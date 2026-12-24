package schema

import "testing"

func TestIntegralFinancialValues(t *testing.T) {
	bound := float64(1 << 53)
	for _, kind := range []string{ValueTypeMoneyFen, ValueTypeRateBps} {
		if ValidateScalarValue(kind, int64(1<<53)+1, &ValidationDef{Max: &bound}) == nil {
			t.Error(kind, "rounded down to the maximum")
		}
		if ValidateScalarValue(kind, 1.5, nil) == nil {
			t.Error(kind, "accepted fractional units")
		}
	}
}
