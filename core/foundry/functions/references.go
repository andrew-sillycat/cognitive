package functions

import "github.com/andrew-sillycat/cognitive/core/ontology/schema"

// ReadsObject matches explicit read ceilings only. Object-valued ports and
// legacy free-text reads do not prove that the function queries an object.
func ReadsObject(spec schema.FunctionSpec, objectType string) bool {
	if spec.Mode != "ontology_query" {
		return false
	}
	for _, read := range spec.AllowedReads {
		if read.ObjectType == objectType {
			return true
		}
	}
	return false
}
