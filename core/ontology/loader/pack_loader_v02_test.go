//go:build localpack

package loader

import (
	"path/filepath"
	"testing"

	"dintal.io/ontology/schema"
)

func TestLoadPackFutianV02(t *testing.T) {
	packPath := filepath.Join("..", "..", "model_packs", "futian-oa-drafting-v0.2")
	pack, err := LoadPack(packPath)
	if err != nil {
		t.Fatalf("LoadPack: %v", err)
	}

	// 验证 manifest
	if pack.Manifest.Name != "futian-oa-drafting-v0.2" {
		t.Errorf("Name = %q", pack.Manifest.Name)
	}
	if pack.Manifest.Version != "0.2.0" {
		t.Errorf("Version = %q", pack.Manifest.Version)
	}

	// 验证实体数量：11 core + 11 supervision + 3 application = 25
	got := len(pack.Model.EntityTypes)
	if got != 25 {
		t.Errorf("EntityTypes = %d, want 25", got)
	}

	// 验证关系数量
	if len(pack.Model.Relations) == 0 {
		t.Error("Relations is empty")
	}

	// 验证 logic 数量：19 现有 + 10 新增 = 29
	if len(pack.Model.Logic) != 29 {
		t.Errorf("Logic = %d, want 29 (19 existing + 10 new)", len(pack.Model.Logic))
	}

	// 验证 10 条新增通用规则全部加载，且带 provenance_ref
	newRules := []string{
		"rule_term_normalization",
		"rule_super_strong_relevance",
		"rule_global_priority_over_specific",
		"rule_global_fallback_each_unit",
		"rule_deadline_calc_halfday_vs_fullday",
		"rule_deadline_not_before_doc_date",
		"rule_persons_fullname_only",
		"rule_leader_dedup_keep_order",
		"rule_consistency_recheck",
		"rule_report_time_not_as_task",
	}
	byID := map[string]bool{}
	for _, l := range pack.Model.Logic {
		byID[l.ID] = true
	}
	for _, id := range newRules {
		if !byID[id] {
			t.Errorf("new rule %q not loaded", id)
		}
	}

	// 验证所有 logic 都带 provenance_ref（来源台账指针）
	for _, l := range pack.Model.Logic {
		if l.Supply.Descriptor == nil || l.Supply.Descriptor["provenance_ref"] == "" {
			t.Errorf("logic %q missing supply.descriptor.provenance_ref", l.ID)
		}
	}

	// 验证新 LogicDef 字段
	for _, l := range pack.Model.Logic {
		if l.ID == "rule_feedback_deadline_calendar_date" {
			if l.Scope == nil {
				t.Error("rule_feedback_deadline_calendar_date: Scope is nil")
			}
			if len(l.Reads) == 0 {
				t.Error("rule_feedback_deadline_calendar_date: Reads is empty")
			}
			if len(l.Writes) == 0 {
				t.Error("rule_feedback_deadline_calendar_date: Writes is empty")
			}
			if l.Priority != 80 {
				t.Errorf("rule_feedback_deadline_calendar_date: Priority = %d", l.Priority)
			}
			if l.Strength != "hard" {
				t.Errorf("rule_feedback_deadline_calendar_date: Strength = %q", l.Strength)
			}
			if l.Evidence == nil {
				t.Error("rule_feedback_deadline_calendar_date: Evidence is nil")
			}
			if l.Trace == nil {
				t.Error("rule_feedback_deadline_calendar_date: Trace is nil")
			}
			if l.Condition == nil {
				t.Error("rule_feedback_deadline_calendar_date: Condition is nil (hybrid should have condition)")
			}
			break
		}
	}

	// 验证 actions：10 现有 + 2 新增 = 12
	if len(pack.Model.Actions) != 12 {
		t.Errorf("Actions = %d, want 12 (10 existing + 2 new)", len(pack.Model.Actions))
	}

	// 验证 provenance 台账：29 条 entry，与 logic 一一对应
	if len(pack.Model.Provenance) != 29 {
		t.Errorf("Provenance = %d, want 29", len(pack.Model.Provenance))
	}
	var sample *struct {
		files   []string
		univ    string
		variant string
	}
	for _, p := range pack.Model.Provenance {
		if p.Ref == "" || p.RuleID == "" {
			t.Errorf("provenance entry missing ref/rule_id: %+v", p)
		}
		if p.Ref == "PROV-rule_leader_display_name_format" {
			sample = &struct {
				files   []string
				univ    string
				variant string
			}{p.SourceFiles, p.Universality, p.VariantNote}
		}
	}
	if sample == nil {
		t.Fatal("PROV-rule_leader_display_name_format entry not found")
	}
	if len(sample.files) == 0 {
		t.Error("sample entry source_files empty")
	}
	if sample.univ != "通用" {
		t.Errorf("sample universality = %q, want 通用", sample.univ)
	}
	if sample.variant == "" {
		t.Error("sample variant_note empty (expected 重大变体 note)")
	}

	// 验证 capabilities 加载（含 rule_set）
	if len(pack.Model.LegacyScenarioPolicies) == 0 {
		t.Fatal("Capabilities empty — capabilities_file not loaded")
	}
	var oaCap *schema.LegacyScenarioPolicyDef
	for i := range pack.Model.LegacyScenarioPolicies {
		if pack.Model.LegacyScenarioPolicies[i].ID == "capability_oa_drafting" {
			oaCap = &pack.Model.LegacyScenarioPolicies[i]
		}
	}
	if oaCap == nil {
		t.Fatal("capability_oa_drafting not loaded")
	}
	if oaCap.RuleSet == nil || len(oaCap.RuleSet.Rules) == 0 {
		t.Error("capability_oa_drafting rule_set empty")
	}
}
