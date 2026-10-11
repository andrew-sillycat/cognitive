package cognitive

import (
	"dintal.io/harvest/foundry/snapshot"
	"dintal.io/ontology/schema"
)

// Compatibility aliases. Published model activation belongs to Foundry.
type SnapshotProvider = snapshot.Provider
type LiveSnapshot = snapshot.Live
type StaticSnapshot = snapshot.Static

const (
	EngineOntologyVersion = snapshot.EngineOntologyVersion
	EngineMetamodelEpoch  = snapshot.EngineMetamodelEpoch
)

func NewLiveSnapshot(model *schema.OntologyModel) *LiveSnapshot { return snapshot.NewLive(model) }
