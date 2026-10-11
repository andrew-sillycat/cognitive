package cognitive

import (
	foundrydatasupply "dintal.io/harvest/foundry/datasupply"
	"dintal.io/harvest/foundry/snapshot"
)

// Source coverage is a Foundry data-supply projection. Keep the old names
// until the transport dependency is switched to foundry/datasupply.
type SourceSupplyService = foundrydatasupply.SourceSupplyService
type PropertyCoverageView = foundrydatasupply.PropertyCoverageView
type RelationCoverageView = foundrydatasupply.RelationCoverageView
type SourceMappingBriefView = foundrydatasupply.SourceMappingBriefView
type CoverageGapView = foundrydatasupply.CoverageGapView
type AffectedScenarioView = foundrydatasupply.AffectedScenarioView
type CoverageHealthView = foundrydatasupply.CoverageHealthView
type EntitySourceCoverageView = foundrydatasupply.EntitySourceCoverageView

const (
	coverageCovered     = "covered"
	coveragePartial     = "partial"
	coverageMissing     = "missing"
	coverageNotRequired = "not_required"
	healthUnmeasured    = "unmeasured"
	gapSourceGap        = "source_gap"
	gapSeverityMed      = "medium"
)

func NewSourceSupplyService(snap SnapshotProvider, store MappingStore) *SourceSupplyService {
	return foundrydatasupply.NewSourceSupplyService(snapshot.Provider(snap), store)
}
