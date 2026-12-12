package analysis

// HomeTwinQuality is the quality summary consumed by scenario readiness
// projections. It is kept in Foundry because it describes facts and evidence,
// not an AIP execution result.
type HomeTwinQuality struct {
	Verified   int `json:"verified"`
	Unverified int `json:"unverified"`
	Rejected   int `json:"rejected"`
}

// ScenarioMetricView is the measured coverage of a business scenario.
type ScenarioMetricView struct {
	EntityTypes      int     `json:"entity_types"`
	Instances        int     `json:"instances"`
	RelationCoverage float64 `json:"relation_coverage"`
	SourceCoverage   float64 `json:"source_coverage"`
}

// ScenarioGapView is a compact, source-backed scenario gap.
type ScenarioGapView struct {
	EntityType string `json:"entity_type"`
	Reason     string `json:"reason"`
}

// ScenarioSummaryView is the read model used by Foundry scenario projections.
type ScenarioSummaryView struct {
	ID                   string             `json:"id"`
	Title                string             `json:"title"`
	Description          string             `json:"description"`
	Status               string             `json:"status"`
	RelatedEntityTypes   []string           `json:"related_entity_types"`
	RelatedRelationTypes []string           `json:"related_relation_types"`
	Metrics              ScenarioMetricView `json:"metrics"`
	Gaps                 []ScenarioGapView  `json:"gaps"`
}
