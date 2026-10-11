package cognitive

import "strconv"

// itoa remains available to legacy card builders while the lineage view owns
// its projection helpers in foundry/lineage.
func itoa(n int) string { return strconv.Itoa(n) }
