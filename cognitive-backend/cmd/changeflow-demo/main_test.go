package main

import (
	"testing"

	"dintal.io/harvest/changeflow"
)

func TestDemoSessionHappyPath(t *testing.T) {
	s := newDemoSession()
	if err := s.runHappy(); err != nil {
		t.Fatalf("run happy: %v", err)
	}
	if s.flow.Status != changeflow.StatusClosed {
		t.Fatalf("status = %s, want %s", s.flow.Status, changeflow.StatusClosed)
	}
	if s.ontologyVersion != "1.1" {
		t.Fatalf("ontology version = %s", s.ontologyVersion)
	}
	if s.ontologyFields["affected_count"] != "int" {
		t.Fatalf("affected_count field not applied: %#v", s.ontologyFields)
	}
	if len(s.flow.Transitions) == 0 {
		t.Fatal("expected transitions")
	}
	if len(s.flow.CollectionTasks) != 1 {
		t.Fatalf("collection tasks = %d", len(s.flow.CollectionTasks))
	}
	if len(s.flow.DataReviews) != 3 {
		t.Fatalf("data reviews = %d", len(s.flow.DataReviews))
	}
	for _, review := range s.flow.DataReviews {
		if review.CollectionTaskID != s.flow.CollectionTasks[0].ID {
			t.Fatalf("data review collection linkage = %s", review.CollectionTaskID)
		}
		if review.AppliedChangeID != s.flow.AppliedChangeID {
			t.Fatalf("data review change linkage = %s", review.AppliedChangeID)
		}
		if review.Status != changeflow.DataReviewVerified {
			t.Fatalf("data review status = %s", review.Status)
		}
	}
	for _, entity := range s.entities {
		if entity.Quality != "verified" {
			t.Fatalf("entity %s quality = %s", entity.ID, entity.Quality)
		}
		if _, ok := entity.Values["affected_count"]; !ok {
			t.Fatalf("entity %s missing affected_count", entity.ID)
		}
	}
}

func TestDemoSessionCollectionFailureKnownGap(t *testing.T) {
	s := newDemoSession()
	if err := s.runFail(); err != nil {
		t.Fatalf("run fail: %v", err)
	}
	if s.flow.Status != changeflow.StatusClosed {
		t.Fatalf("status = %s, want %s", s.flow.Status, changeflow.StatusClosed)
	}
	seenIncomplete := false
	for _, tr := range s.flow.Transitions {
		if tr.Event == changeflow.EventMarkDataIncomplete {
			seenIncomplete = true
		}
	}
	if !seenIncomplete {
		t.Fatal("expected mark_data_incomplete transition")
	}
	for _, entity := range s.entities {
		if _, ok := entity.Values["affected_count"]; ok {
			t.Fatalf("entity %s should not have collected affected_count", entity.ID)
		}
		if entity.Quality != "verified" {
			t.Fatalf("pre-existing entity quality changed: %s", entity.Quality)
		}
	}
}

func TestDemoSessionRejectsOutOfOrderCommand(t *testing.T) {
	s := newDemoSession()
	if err := s.createDraft(); err != nil {
		t.Fatalf("create draft: %v", err)
	}
	if err := s.applyOntology(); err == nil {
		t.Fatal("expected apply before approval to fail")
	}
	if s.flow.Status != changeflow.StatusDraftCreated {
		t.Fatalf("status = %s, want draft_created", s.flow.Status)
	}
}
