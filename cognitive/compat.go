package cognitive

import (
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/ontology/modelpack"
	"dintal.io/ontology/schema"
)

// Compatibility aliases. Model-pack compatibility belongs to Foundry
// snapshot management; this file keeps old Cognitive callers source-compatible.
type LoadStatus = snapshot.LoadStatus
type CompatResult = snapshot.CompatResult

const (
	LoadStatusNativeCompatible = snapshot.LoadStatusNativeCompatible
	LoadStatusConverted        = snapshot.LoadStatusConverted
	LoadStatusUnloadable       = snapshot.LoadStatusUnloadable
)

func CheckCompat(m *modelpack.Manifest, model *schema.OntologyModel) CompatResult {
	return snapshot.CheckCompat(m, model)
}
