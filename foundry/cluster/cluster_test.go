package cluster

import (
	"strings"
	"testing"
)

func TestByEmbedding_GroupsBySimilarity(t *testing.T) {
	items := []ClusterItem{
		{ID: "a", Text: "用户表", Vec: []float64{1, 0, 0}},
		{ID: "b", Text: "用户档案", Vec: []float64{0.98, 0.02, 0}},
		{ID: "c", Text: "订单表", Vec: []float64{0, 1, 0}},
	}
	groups, err := ByEmbedding(items, 0.9)
	if err != nil {
		t.Fatalf("ByEmbedding error: %v", err)
	}
	if len(groups) != 2 {
		t.Fatalf("want 2 groups, got %d: %+v", len(groups), groups)
	}
	// 最大组应含 a,b(相似),按大小降序在前
	if len(groups[0].Members) != 2 {
		t.Fatalf("largest group want 2 members, got %d", len(groups[0].Members))
	}
	if groups[0].Label == "" {
		t.Errorf("largest group should carry a label from first non-empty text")
	}
}

func TestByEmbedding_ThresholdValidation(t *testing.T) {
	items := []ClusterItem{{ID: "a", Vec: []float64{1, 0}}}
	if _, err := ByEmbedding(items, 0); err == nil {
		t.Error("threshold 0 should error")
	}
	if _, err := ByEmbedding(items, 1.5); err == nil {
		t.Error("threshold >1 should error")
	}
}

func TestByEmbedding_EmptyInput(t *testing.T) {
	groups, err := ByEmbedding(nil, 0.85)
	if err != nil {
		t.Fatalf("empty input should not error: %v", err)
	}
	if len(groups) != 0 {
		t.Errorf("empty input want 0 groups, got %d", len(groups))
	}
}

func TestByEmbedding_EmptyVecErrors(t *testing.T) {
	items := []ClusterItem{{ID: "bad", Vec: nil}}
	if _, err := ByEmbedding(items, 0.85); err == nil {
		t.Error("item with empty vec should error")
	}
}

func TestByRule_HighestScoreWins(t *testing.T) {
	items := []ClassifyItem{
		{ID: "t1", Text: "用户表 user 会员信息"},
		{ID: "t2", Text: "订单流水 order 交易"},
		{ID: "t3", Text: "无关内容"},
	}
	rules := []ClassifyRule{
		{Category: "用户域", Keywords: []string{"user", "会员", "用户"}, Weight: 1},
		{Category: "交易域", Keywords: []string{"order", "交易", "流水"}, Weight: 1},
	}
	results := ByRule(items, rules)
	if len(results) != 3 {
		t.Fatalf("want 3 results, got %d", len(results))
	}
	if results[0].Category != "用户域" {
		t.Errorf("t1 want 用户域, got %s", results[0].Category)
	}
	if results[1].Category != "交易域" {
		t.Errorf("t2 want 交易域, got %s", results[1].Category)
	}
	if results[2].Category != "" || results[2].Score != 0 {
		t.Errorf("t3 no hit want empty category & 0 score, got %q %v", results[2].Category, results[2].Score)
	}
	// score 归一化到 (0,1]
	if results[0].Score <= 0 || results[0].Score > 1 {
		t.Errorf("score should be in (0,1], got %v", results[0].Score)
	}
	if len(results[0].Evidence) == 0 {
		t.Error("hit result should carry evidence")
	}
}

func TestByRule_CaseInsensitive(t *testing.T) {
	items := []ClassifyItem{{ID: "t", Text: "USER Table"}}
	rules := []ClassifyRule{{Category: "用户域", Keywords: []string{"user"}, Weight: 1}}
	results := ByRule(items, rules)
	if results[0].Category != "用户域" {
		t.Errorf("case-insensitive match failed: %+v", results[0])
	}
}

func TestSpecByKind(t *testing.T) {
	db, ok := SpecByKind("db")
	if !ok {
		t.Fatal("db spec should exist")
	}
	if db.Kind != "db" || len(db.Steps) != 4 {
		t.Errorf("db spec malformed: kind=%s steps=%d", db.Kind, len(db.Steps))
	}
	file, ok := SpecByKind("file")
	if !ok {
		t.Fatal("file spec should exist")
	}
	if file.Kind != "file" || len(file.Steps) != 4 {
		t.Errorf("file spec malformed: kind=%s steps=%d", file.Kind, len(file.Steps))
	}
	if _, ok := SpecByKind("bogus"); ok {
		t.Error("unknown kind should return false")
	}
}

func TestSpecContent_MatchesFrontendHardcode(t *testing.T) {
	// 断言 spec 内容与总览页硬编码逐字对齐(行为不变)。改文案需同步改这里。
	db := DBClusterSpec()
	if !strings.Contains(db.Summary, "双证据匹配 CategoryDef") {
		t.Errorf("db summary drifted from frontend: %q", db.Summary)
	}
	if !strings.Contains(db.Steps[0].Body, "证据采集") {
		t.Errorf("db S1 drifted: %q", db.Steps[0].Body)
	}
	if db.Steps[3].Output != "verdict: auto/pending/unknown" {
		t.Errorf("db S4 output drifted: %q", db.Steps[3].Output)
	}
	file := FileClusterSpec()
	if !strings.Contains(file.Steps[0].Body, "LLM 画像") {
		t.Errorf("file S1 drifted: %q", file.Steps[0].Body)
	}
	if len(file.Notes) == 0 || !strings.Contains(file.Notes[0], "治理锚点") {
		t.Errorf("file note drifted: %+v", file.Notes)
	}
}
