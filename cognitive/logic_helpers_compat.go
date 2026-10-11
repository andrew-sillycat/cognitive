package cognitive

// Compatibility helpers for the remaining legacy runtime files. New logic
// code uses aip/logic and must not depend on this package.
func nonNilSlice(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}

func appendUnique(values []string, value string) []string {
	for _, current := range values {
		if current == value {
			return values
		}
	}
	return append(values, value)
}
