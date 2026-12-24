package query

import (
	"encoding/json"
	"math/big"
)

// Both CTEs shadow the registry names even for empty snapshots. A snapshot
// contains only links authorized and effective at the instant supplied.
const sqliteSource = `WITH entity AS (
 SELECT ? AS tenant_id, 'active' AS lifecycle_state,
        value->>'id' AS id, value->>'entity_type' AS entity_type, value->'props' AS props
 FROM json_each(?)
), entity_relation AS (
 SELECT ? AS tenant_id, 'active' AS lifecycle_state, 'approved' AS review_state,
        ? AS effective_from, NULL AS effective_to, value->>'relation_type' AS relation_type,
        value->>'from_entity_id' AS from_entity_id, value->>'to_entity_id' AS to_entity_id
 FROM json_each(?)
), `

// Only called with catalog keys validated by FieldKey.
func sqliteField(key string) string {
	return `json_extract(props, '$."` + key + `"')`
}

// SQLite SUM may overflow *before* credits and debits cancel. Only authorized
// fixed-unit values for this finite snapshot are sent to an exact accumulator.
// An empty measure set must have no sum, matching the Supabase result.
func sqliteFixedMeasures(key string) string {
	x := sqliteField(key)
	return "NULL AS amount,NULL AS mean,CASE WHEN COUNT(" + x + ")>0 THEN json_group_array(" + x + ") FILTER (WHERE " + x + " IS NOT NULL) END AS fixed_sum,COUNT(" + x + ") AS measured,0 AS invalid"
}

func sqliteExactSum(raw string) (string, error) {
	var values []int64
	if err := json.Unmarshal([]byte(raw), &values); err != nil {
		return "", ErrInvalid
	}
	var total, term big.Int
	for _, v := range values {
		total.Add(&total, term.SetInt64(v))
	}
	return total.String(), nil
}
