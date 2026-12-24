package sqlutil

import "time"

// EligibleRelation appends the shared active, approved, half-open predicate for a static SQL
// table alias. Both native graphs and ObjectSets bind the same business time.
func EligibleRelation(alias string, at time.Time) (string, []any) {
	switch alias {
	case "rel", "l", "r":
	default:
		return " AND 1=0", nil
	}
	at = at.UTC().Truncate(time.Microsecond)
	start, end := alias+".effective_from", alias+".effective_to"
	return " AND " + alias + ".lifecycle_state='active' AND " + alias + ".review_state='approved' AND " + start + "<=? AND (" + end + " IS NULL OR " + end + ">?)", []any{at, at}
}
