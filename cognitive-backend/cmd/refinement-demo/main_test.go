package main

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"

	"dintal.io/harvest/refinement"
)

func TestRunDemoCompletesRefinementFlow(t *testing.T) {
	result, err := runDemo(context.Background(), io.Discard)
	if err != nil {
		t.Fatalf("run demo: %v", err)
	}
	if result.Flow.Stage != refinement.StageClosed {
		t.Fatalf("stage = %s", result.Flow.Stage)
	}
	if result.Flow.DataResolution != refinement.DataVerified {
		t.Fatalf("data resolution = %s", result.Flow.DataResolution)
	}
	if len(result.Flow.CollectionTasks) != 1 {
		t.Fatalf("collection tasks = %d", len(result.Flow.CollectionTasks))
	}
	if result.Flow.CollectionTasks[0].Status != refinement.CollectionSucceeded {
		t.Fatalf("collection status = %s", result.Flow.CollectionTasks[0].Status)
	}
	if len(result.Entities) != 2 {
		t.Fatalf("entities = %d", len(result.Entities))
	}
	if !strings.Contains(result.QueryAnswer, "12850") {
		t.Fatalf("query answer = %s", result.QueryAnswer)
	}
}

func TestRunDemoOutputContainsDemoCheckpoints(t *testing.T) {
	var out bytes.Buffer
	if _, err := runDemo(context.Background(), &out); err != nil {
		t.Fatalf("run demo: %v", err)
	}
	text := out.String()
	for _, want := range []string{
		"导师创建草案",
		"DataArchitect 审核通过",
		"应用本体变更",
		"mock 采集",
		"Reviewer 数据审核通过",
		"流程关闭: closed",
		"Workbench verification",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("output missing %q:\n%s", want, text)
		}
	}
}
