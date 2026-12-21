// Package exact provides checked arithmetic for integer-valued query results.
// The caller supplies units, scale and domain-specific missing-value policies.
package exact

import (
	"errors"
	"math"
	"math/big"
)

var (
	ErrOverflow    = errors.New("integer result outside int64 range")
	ErrZeroDivisor = errors.New("zero divisor")
)

func Add(a, b int64) (int64, error) {
	if b > 0 && a > math.MaxInt64-b || b < 0 && a < math.MinInt64-b {
		return 0, ErrOverflow
	}
	return a + b, nil
}

// MulDiv returns a*b/divisor truncated toward zero. Only the final quotient
// must fit in int64, so scaling a large amount never loses a minor unit.
func MulDiv(a, b, divisor int64) (int64, error) {
	if divisor == 0 {
		return 0, ErrZeroDivisor
	}
	n := new(big.Int).Mul(big.NewInt(a), big.NewInt(b))
	n.Quo(n, big.NewInt(divisor))
	if !n.IsInt64() {
		return 0, ErrOverflow
	}
	return n.Int64(), nil
}
