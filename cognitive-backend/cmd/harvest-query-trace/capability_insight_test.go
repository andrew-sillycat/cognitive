package main

import "testing"

func TestBuildCapabilityInsights(t *testing.T) {
	a := newTestDemoApp()
	advanceN(t, a, 9)

	insights := a.buildCapabilityInsights()
	if len(insights) == 0 {
		t.Fatal("expected capability insights")
	}

	var recall *capabilityInsight
	for i := range insights {
		if insights[i].ID == "capability-insight:vehiclerecall" {
			recall = &insights[i]
			break
		}
	}
	if recall == nil {
		t.Fatal("expected VehicleRecall capability insight")
	}
	if recall.Title == "" || recall.Summary == "" {
		t.Fatalf("insight missing text: %#v", recall)
	}
	if len(recall.DataSupport.EntityTypes) != 1 || recall.DataSupport.EntityTypes[0] != "VehicleRecall" {
		t.Fatalf("unexpected data support: %#v", recall.DataSupport)
	}
	if !contains(recall.DataSupport.Properties, "affected_count") {
		t.Fatalf("expected affected_count property: %#v", recall.DataSupport.Properties)
	}
	if !contains(recall.SourceNodeIDs, "ontology:VehicleRecall") {
		t.Fatalf("expected ontology node link: %#v", recall.SourceNodeIDs)
	}
	if !contains(recall.SignalIDs, demoQuestionID) {
		t.Fatalf("expected demo query signal: %#v", recall.SignalIDs)
	}
}

func contains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
