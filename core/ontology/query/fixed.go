package query

import (
	"encoding/json"
	"math/big"
	"strconv"
	"strings"

	"github.com/andrew-sillycat/cognitive/core/ontology/query/exact"
)

const maxSafeInteger = 1<<53 - 1

// fixedMeasures is used only after field() has validated the property name.
// Supabase NUMERIC sums are range-checked in setExact. Invalid units
// reject the result, even if their records are outside the displayed page.
func fixedMeasures(key string) string {
	value := "(props->>'" + key + "')"
	kind := "jsonb_typeof(props->'" + key + "')"
	x := "CAST(" + value + " AS NUMERIC)"
	// Guard numeric conversion for nonnumeric JSON.
	valid := "CASE WHEN " + kind + "='number' THEN " + value + " ~ '^-?[0-9]+$' AND " + x + " BETWEEN -9223372036854775808 AND 9223372036854775807 ELSE FALSE END"
	term := "CASE WHEN " + valid + " THEN " + x + " END"
	return "CAST(NULL AS DOUBLE PRECISION) AS amount,CAST(NULL AS DOUBLE PRECISION) AS mean,CAST(SUM(" + term + ") AS TEXT) AS fixed_sum,COUNT(" + term + ") AS measured," +
		"COUNT(CASE WHEN " + kind + " IS NOT NULL AND " + kind + "<>'null' AND NOT (" + valid + ") THEN 1 END) AS invalid"
}

func (g *Group) setExact(unit, raw string, n int64) error {
	if n < 1 || unit == "" {
		return ErrInvalid
	}
	total, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return exact.ErrOverflow
	}
	avg := big.NewRat(total, n)
	g.Exact = &ExactAggregate{Unit: unit, Count: n, Sum: raw, Avg: avg.RatString()}
	// Preserve the old number fields only where they do not round a value.
	if total >= -maxSafeInteger && total <= maxSafeInteger {
		sum := float64(total)
		g.Sum = &sum
	}
	if v, ok := avg.Float64(); ok && v >= -maxSafeInteger && v <= maxSafeInteger {
		g.Avg = &v
	}
	return nil
}

func projectScalars(raw string, fields []string, units map[string]string) (map[string]any, error) {
	var props map[string]any
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&props); err != nil {
		return nil, err
	}
	values := map[string]any{}
	for _, key := range fields {
		v, ok := props[key]
		if !ok {
			continue
		}
		if units[key] != "" && v != nil {
			number, ok := v.(json.Number)
			if !ok {
				return nil, ErrInvalid
			}
			value, err := number.Int64()
			if err != nil {
				return nil, ErrInvalid
			}
			if value < -maxSafeInteger || value > maxSafeInteger {
				values[key] = number.String()
			} else {
				values[key] = value
			}
			continue
		}
		switch v := v.(type) {
		case string, bool, nil:
			values[key] = v
		case json.Number:
			f, err := v.Float64()
			if err != nil {
				return nil, err
			}
			values[key] = f
		}
	}
	return values, nil
}
