package modelcheck

import (
	"strconv"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

func checkFunctionIDs(m *schema.OntologyModel, r *ModelValidationReport) map[string]struct{} {
	ids := make(map[string]struct{}, len(m.Functions))
	for i, fn := range m.Functions {
		loc := "function[" + strconv.Itoa(i) + "]"
		if fn.ID == "" {
			r.add(SeverityError, "function.id_missing", loc, "function id is required")
			continue
		}
		if _, exists := ids[fn.ID]; exists {
			r.add(SeverityError, "function.id_duplicate", loc, "function id %q is duplicated", fn.ID)
			continue
		}
		ids[fn.ID] = struct{}{}
	}
	return ids
}
