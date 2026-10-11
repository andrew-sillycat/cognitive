#!/usr/bin/env python3
"""cards_to_logic 的契约测试：机械映射不得丢字段、不得发明语义。

跑法：python3 scripts/test_cards_to_logic.py
"""
import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).parent))
from cards_to_logic import (  # noqa: E402
    build_condition, build_stages, convert_card, fact_ref, logic_id,
)

CARD = {
    "knowledge_card_id": "CARD-CO-TERRITORY-001",
    "name": "属地实施协办资格",
    "pipeline_stage": {"stage": 4, "stage_name": "协办通路", "position": 4},
    "priority": 40,
    "mutually_exclusive": ["CARD-CO-REVIEW-001"],
    "unit_binding_policy": "responsibility_evidence_only",
    "decision_target": "识别当前事项是否存在实质性属地落地执行义务",
    "input_fact_conditions": [
        {"fact_id": "FACT-CURRENT-TASK", "operator": "in", "value": ["current_required"]},
        {"fact_id": "FACT-JURISDICTION", "operator": "specific_or_level_relative_territory"},
    ],
    "applicable_responsibility_relations": ["IMPLEMENTS_IN_TERRITORY"],
    "inferable_conclusions": ["形成层级相对的属地执行角色槽"],
    "prohibited_inferences": ["知识卡不得直接指定具体单位", "仅因事项发生在某地不得生成属地执行角色"],
    "counterexamples_or_boundaries": ["地点只是背景、抄送信息"],
    "review_conditions": ["只有属地弱线索，无法确认独立落地任务"],
    "retrieval_profile": {"surface_cues": ["排查", "巡查"]},
    "version": "V8.6",
}


class TestIdMapping(unittest.TestCase):
    def test_strips_numeric_suffix(self):
        self.assertEqual(logic_id("CARD-CO-TERRITORY-001"), "card_co_territory")
        self.assertEqual(logic_id("CARD-WEAK-SIGNAL-001"), "card_weak_signal")

    def test_fact_ref_uses_entity_property(self):
        self.assertEqual(fact_ref("FACT-ACTION", "WorkItem"), "WorkItem.action")

    def test_unregistered_fact_fails_loudly(self):
        # 静默跳过未登记事实会产出悬空 reads，必须直接报错。
        with self.assertRaises(SystemExit):
            fact_ref("FACT-NOT-A-THING", "WorkItem")


class TestNegativeBounds(unittest.TestCase):
    def setUp(self):
        self.logic = convert_card(CARD, "WorkItem", "government_oa_drafting")

    def test_prohibitions_carried_verbatim(self):
        self.assertEqual(self.logic["prohibitions"], CARD["prohibited_inferences"])

    def test_boundaries_and_review_when_carried(self):
        self.assertEqual(self.logic["boundaries"], CARD["counterexamples_or_boundaries"])
        self.assertEqual(self.logic["review_when"], CARD["review_conditions"])

    def test_retrieval_profile_carried(self):
        self.assertEqual(self.logic["retrieval"]["surface_cues"], ["排查", "巡查"])
        self.assertNotIn("always_recall", self.logic["retrieval"], "未声明 always_recall 不应凭空补 True")

    def test_unit_binding_policy_becomes_output_type(self):
        # responsibility_evidence_only = 只出角色槽，不出具体单位。
        self.assertEqual(self.logic["output"]["type"], "RoleSlot")

    def test_exclusive_with_maps_to_logic_ids(self):
        self.assertEqual(self.logic["exclusive_with"], ["card_co_review"])


class TestNoInvention(unittest.TestCase):
    def test_semantic_operator_preserved_not_dropped(self):
        # 语义 operator 原样输出：后端会判 undecidable→review，静默丢弃才是危险的。
        cond = build_condition(CARD, "WorkItem")
        ops = [p["operator"] for p in cond["all"]]
        self.assertIn("specific_or_level_relative_territory", ops)

    def test_all_cards_are_reasoning(self):
        logic = convert_card(CARD, "WorkItem", "gov")
        self.assertEqual(logic["resolution"]["kind"], "reasoning")
        self.assertNotIn("expression", logic, "卡片不含确定性表达式，不得凭空结晶")

    def test_pipeline_stage_not_on_logic(self):
        # 位次是编排事实，落 rule_set.stages，不落 LogicDef。
        logic = convert_card(CARD, "WorkItem", "gov")
        self.assertNotIn("pipeline_stage", logic)
        self.assertNotIn("stage", logic)

    def test_stages_ordered_by_position(self):
        cards = [
            {"knowledge_card_id": "CARD-B-001", "pipeline_stage": {"stage": 1, "stage_name": "预处理", "position": 2}},
            {"knowledge_card_id": "CARD-A-001", "pipeline_stage": {"stage": 1, "stage_name": "预处理", "position": 1}},
        ]
        stages = build_stages(cards)
        self.assertEqual(stages[0]["rules"], ["card_a", "card_b"])


if __name__ == "__main__":
    unittest.main(verbosity=2)
