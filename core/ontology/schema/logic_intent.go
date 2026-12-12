package schema

import (
	"fmt"
	"strings"
)

// LogicIntentRevision returns the content-derived revision shared by Logic
// builders and runtime consumers. The hash iterates Unicode code points so
// browser and Go implementations produce identical revisions.
func LogicIntentRevision(intent string) string {
	normalized := strings.TrimSpace(intent)
	if normalized == "" {
		return "intent@missing"
	}
	hash := uint32(2166136261)
	for _, codePoint := range normalized {
		hash ^= uint32(codePoint)
		hash *= 16777619
	}
	return fmt.Sprintf("intent@%08x", hash)
}
