package loader

import (
	"testing"

	"dintal.io/ontology/schema"
)

func TestBuildUsageIndexTracksFinalSolutionAssets(t *testing.T) {
	model := &schema.OntologyModel{
		AnalysisSpecs:   []schema.AnalysisSpec{{DefinitionEnvelope: schema.DefinitionEnvelope{ID: "analysis"}, MetricRefs: []string{"metric"}, MethodRefs: []string{"method"}, SectionRefs: []string{"section"}, FunctionRefs: []string{"function"}}},
		MetricSpecs:     []schema.MetricSpec{{DefinitionEnvelope: schema.DefinitionEnvelope{ID: "metric"}}},
		AnalysisMethods: []schema.AnalysisMethodSpec{{DefinitionEnvelope: schema.DefinitionEnvelope{ID: "method"}, FunctionRef: "function"}},
		Functions:       []schema.FunctionSpec{{DefinitionEnvelope: schema.DefinitionEnvelope{ID: "function"}}},
		ReportSections:  []schema.ReportSectionSpec{{DefinitionEnvelope: schema.DefinitionEnvelope{ID: "section"}, AnalysisRefs: []string{"analysis"}}},
		ReportTemplates: []schema.ReportTemplateSpec{{DefinitionEnvelope: schema.DefinitionEnvelope{ID: "template"}, SectionOrder: []string{"section"}}},
		Workflows:       []schema.WorkflowDefinition{{DefinitionEnvelope: schema.DefinitionEnvelope{ID: "workflow"}, Steps: []schema.WorkflowStep{{ID: "s1", Analysis: "analysis"}}}},
	}

	idx := BuildUsageIndex(model)
	metric := idx.SolutionAssetUsage["metric_spec:metric"]
	if metric == nil || len(metric.UsedBy) != 1 || metric.UsedBy[0].RefererID != "analysis" {
		t.Fatalf("metric usage = %+v", metric)
	}
	section := idx.SolutionAssetUsage["report_section_spec:section"]
	if section == nil || len(section.UsedBy) != 2 {
		t.Fatalf("section usage = %+v", section)
	}
	impact := GetSolutionAssetImpact(idx, "analysis_spec", "analysis")
	if len(impact.DirectImpacts) != 2 || impact.DirectImpacts[0].AffectedID != "section" || impact.DirectImpacts[1].AffectedID != "workflow" {
		t.Fatalf("analysis impact = %+v", impact)
	}
}
