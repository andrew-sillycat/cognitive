package exact

import (
	"errors"
	"math"
	"testing"
)

func TestExactAmounts(t *testing.T) {
	if n, err := Add(1<<53, 1); n != 9007199254740993 || err != nil {
		t.Fatal(n, err)
	}
	for _, pair := range [][2]int64{{math.MaxInt64, 1}, {math.MinInt64, -1}} {
		if _, err := Add(pair[0], pair[1]); !errors.Is(err, ErrOverflow) {
			t.Fatal(err)
		}
	}
	for _, r := range [][4]int64{{math.MaxInt64, 10000, math.MaxInt64, 10000}, {-1, 10000, 3, -3333}, {1<<53 + 1, 3, 3, 1<<53 + 1}} {
		if n, err := MulDiv(r[0], r[1], r[2]); n != r[3] || err != nil {
			t.Fatal(n, err)
		}
	}
	if _, err := MulDiv(math.MaxInt64, 10000, 1); !errors.Is(err, ErrOverflow) {
		t.Fatal(err)
	}
	if _, err := MulDiv(1, 1, 0); !errors.Is(err, ErrZeroDivisor) {
		t.Fatal(err)
	}
}
