from __future__ import annotations

import sys
import unittest
from pathlib import Path
from unittest.mock import patch

ROOT = Path(__file__).resolve().parents[1]
SCRIPTS = ROOT / "pca_runtime" / "scripts"
if str(SCRIPTS) not in sys.path:
    sys.path.insert(0, str(SCRIPTS))

from knowledge_gateway import KnowledgeSpace  # noqa: E402
import routing_runtime  # noqa: E402
from model_client import TruncatedResponseError  # noqa: E402
from routing_runtime import (  # noqa: E402
    _derive_inline_responsibility_rows_from_text,
    _source_fact_fallback_packet,
)


class InlineResponsibilityParserTests(unittest.TestCase):
    def setUp(self) -> None:
        self.space = KnowledgeSpace(
            ROOT / "pca_runtime" / "data" / "knowledge",
            graph_rag_mode="off",
        )

    def test_splits_lead_and_co_labels_in_one_section(self) -> None:
        rows = _derive_inline_responsibility_rows_from_text(
            "1. 推进长者助餐服务。\n"
            "牵头单位：市民政局\n"
            "配合单位：市财政局、市市场监管局\n"
            "完成时限：2026年底\n",
            self.space,
        )
        self.assertEqual(
            [(row["responsibility_role"], row["responsibility_text"]) for row in rows],
            [("lead", "市民政局"), ("co", "市财政局、市市场监管局")],
        )
        self.assertEqual(rows[0]["task_content"], "1. 推进长者助餐服务。")
        self.assertEqual(rows[1]["task_content"], "1. 推进长者助餐服务。")
        self.assertNotIn("完成时限", rows[1]["responsibility_text"])

    def test_unranked_responsibility_unit_remains_unranked(self) -> None:
        rows = _derive_inline_responsibility_rows_from_text(
            "1. 推进项目建设。\n责任单位：市发展改革委、市财政局，按职责分工落实\n",
            self.space,
        )
        self.assertEqual(len(rows), 1)
        self.assertIsNone(rows[0]["responsibility_role"])
        self.assertEqual(rows[0]["actor_assignment_semantics"], "flat_joint_unaligned")

    def test_recovers_unlabelled_inline_obligation_without_inventing_lead_role(self) -> None:
        rows = _derive_inline_responsibility_rows_from_text(
            "三、明确福田区城管局负责实施范围内的中分绿化带路缘石更新。",
            self.space,
        )
        self.assertTrue(rows)
        row = rows[0]
        self.assertIsNone(row["responsibility_role"])
        self.assertTrue(any("城管局" in actor for actor in row["responsibility_actors"]))
        self.assertTrue(row["derived_from_source_text"])

    def test_does_not_treat_responsible_person_phrase_as_assignment(self) -> None:
        rows = _derive_inline_responsibility_rows_from_text(
            "相关单位负责同志参加会议。",
            self.space,
        )
        self.assertEqual(rows, [])

    def test_does_not_promote_historical_coordination_sentence(self) -> None:
        rows = _derive_inline_responsibility_rows_from_text(
            "经前期会同各单位研究，现发送贵单位征求意见。",
            self.space,
        )
        self.assertEqual(rows, [])

    def test_does_not_promote_subordinate_office_as_parent_lead(self) -> None:
        rows = _derive_inline_responsibility_rows_from_text(
            "市文化广电旅游体育局由政策法规处牵头，其他处室协同配合。",
            self.space,
        )
        self.assertEqual(rows, [])

    def test_does_not_promote_event_organizer_roles(self) -> None:
        rows = _derive_inline_responsibility_rows_from_text(
            "总决赛由市人力资源保障局承办，福田区政府协办。",
            self.space,
        )
        self.assertEqual(rows, [])

    def test_requires_current_territory_cue_for_unlabelled_city_sentence(self) -> None:
        rows = _derive_inline_responsibility_rows_from_text(
            "管理规则由市发展改革委牵头制定。",
            self.space,
        )
        self.assertEqual(rows, [])

    def test_accepts_explicit_local_zhu_ban_marker(self) -> None:
        rows = _derive_inline_responsibility_rows_from_text(
            "请福田区住建局主办老旧小区改造项目验收工作。",
            self.space,
        )
        self.assertEqual(len(rows), 1)
        self.assertEqual(rows[0]["responsibility_role"], "lead")
        self.assertEqual(rows[0]["responsibility_actors"], ["区住建局"])

    def test_does_not_use_the_ying_in_yingji_as_instruction_cue(self) -> None:
        rows = _derive_inline_responsibility_rows_from_text(
            "市应急局会同市住建局、各区政府抓好安全管理。",
            self.space,
        )
        self.assertEqual(rows, [])

    def test_counterpart_projection_alone_is_not_a_local_source_cue(self) -> None:
        rows = _derive_inline_responsibility_rows_from_text(
            "此项工作由市规划和自然资源局牵头负责，按期完成。",
            self.space,
        )
        self.assertEqual(rows, [])

    def test_source_side_candidate_projection_requires_visible_source_and_unique_item(self) -> None:
        case = {
            "input_boundary": {
                "leakage_detected": False,
                "answer_side_content_included": False,
            },
            "source_content": {
                "primary_text": "责任单位：市公安交管局负责道路交通保障。",
            },
            "routing_facts": {
                "source_side_enrichment": {
                    "status": "available_source_side",
                    "events": [{
                        "event_id": "EV-1",
                        "applicability_status": "requires_current_office_routing",
                        "source_quote": "责任单位：市公安交管局负责道路交通保障。",
                        "actions": ["保障"],
                    }],
                    "co_candidate_evidence": [{
                        "candidate_unit": "交警大队",
                        "source_actors": ["市公安交管局"],
                        "source_types": ["obligation_responsibility_unit_list"],
                        "source_tiers": ["E1"],
                        "current_contribution_statuses": [
                            "confirmed_current_opinion_contributor"
                        ],
                        "candidate_status": "eligible_candidate",
                        "event_ids": ["EV-1"],
                        "knowledge_statuses": ["approved"],
                    }],
                },
            },
        }
        packet = {"work_items": [{
            "work_item_id": "WI-1",
            "obligation_text": "责任单位：市公安交管局负责道路交通保障。",
            "evidence_refs": [],
            "actors": [],
        }]}
        result = routing_runtime._merge_source_side_candidate_evidence(
            packet, case, self.space
        )
        self.assertEqual(result["bound_candidate_count"], 1)
        actor = packet["work_items"][0]["actors"][0]
        self.assertEqual(actor["normalized_unit"], "交警大队")
        self.assertEqual(actor["structured_source_evidence_grade"], "E1")
        self.assertEqual(actor["structured_source_knowledge_status"], "verified")
        self.assertTrue(actor["source_current_status_verified"])
        self.assertTrue(actor["source_side_candidate"])

    def test_source_side_candidate_projection_blocks_answer_side_input(self) -> None:
        case = {
            "input_boundary": {
                "leakage_detected": True,
                "answer_side_content_included": True,
            },
            "routing_facts": {
                "source_side_enrichment": {"status": "available_source_side"},
            },
        }
        result = routing_runtime._merge_source_side_candidate_evidence(
            {"work_items": [{"work_item_id": "WI-1"}]}, case, self.space
        )
        self.assertEqual(result["status"], "blocked_input_boundary")

    def test_explicit_source_lead_candidate_gets_dedicated_scope(self) -> None:
        quote = "市交通局牵头推进电动车治理。"
        case = {
            "input_boundary": {
                "leakage_detected": False,
                "answer_side_content_included": False,
            },
            "source_content": {"primary_text": quote},
            "routing_facts": {
                "source_side_enrichment": {
                    "status": "available_source_side",
                    "events": [{
                        "event_id": "EV-LEAD",
                        "applicability_status": "requires_current_office_routing",
                        "source_quote": quote,
                    }],
                    "lead_candidate_evidence": [{
                        "candidate_unit": "市交通局福田",
                        "source_actor": "市交通局",
                        "source_type": "explicit_current_task_lead_relation",
                        "source_tier": "E1",
                        "candidate_status": "eligible_candidate",
                        "event_ids": ["EV-LEAD"],
                        "source_quote": quote,
                    }],
                },
            },
        }
        packet = {"work_items": [{
            "work_item_id": "WI-LEAD",
            "obligation_text": quote,
            "evidence_refs": [],
            "actors": [],
        }]}
        result = routing_runtime._merge_source_side_candidate_evidence(
            packet, case, self.space
        )
        self.assertEqual(result["bound_candidate_count"], 1)
        actor = packet["work_items"][0]["actors"][0]
        self.assertEqual(actor["structured_assignment_scope"], "current_source_lead")
        self.assertEqual(actor["structured_source_evidence_grade"], "E1")

    def test_source_side_candidate_projection_uses_singleton_binding_for_paraphrase(self) -> None:
        case = {
            "document": {"title": "征求意见函"},
            "input_boundary": {
                "leakage_detected": False,
                "answer_side_content_included": False,
            },
            "source_content": {"primary_text": "请市公安交管局结合职责反馈意见。"},
            "routing_facts": {
                "source_side_enrichment": {
                    "status": "available_source_side",
                    "events": [{
                        "event_id": "EV-1",
                        "applicability_status": "requires_current_office_routing",
                        "source_quote": "请市公安交管局结合职责反馈意见。",
                    }],
                    "co_candidate_evidence": [{
                        "candidate_unit": "交警大队",
                        "source_actors": ["市公安交管局"],
                        "source_types": ["route_bearing_section"],
                        "current_contribution_statuses": [
                            "confirmed_current_opinion_contributor"
                        ],
                        "candidate_status": "eligible_candidate",
                        "event_ids": ["EV-1"],
                    }],
                },
            },
        }
        packet = {"work_items": [{
            "work_item_id": "WI-1",
            "obligation_text": "办理相关意见反馈事项",
            "evidence_refs": [],
            "actors": [],
        }]}
        result = routing_runtime._merge_source_side_candidate_evidence(
            packet, case, self.space
        )
        self.assertEqual(result["bound_candidate_count"], 1)
        self.assertEqual(result["rows"][0]["binding_score"], 1)
        actor = packet["work_items"][0]["actors"][0]
        self.assertTrue(actor["source_side_candidate"])
        self.assertEqual(actor["structured_source_knowledge_status"], "verified")
        self.assertTrue(actor["source_current_status_verified"])

    def test_explicit_source_action_materializes_item_when_long_items_are_ambiguous(self) -> None:
        quote = (
            "请市建筑工务署对清华大学项目模型质量问题进行整改，"
            "并在系统中更新模型文件。"
        )
        case = {
            "input_boundary": {
                "leakage_detected": False,
                "answer_side_content_included": False,
            },
            "source_content": {"primary_text": quote},
            "routing_facts": {
                "source_side_enrichment": {
                    "status": "available_source_side",
                    "events": [{
                        "event_id": "EV-8",
                        "applicability_status": "requires_current_office_routing",
                        "source_locator": "chars:0-42",
                        "source_quote": quote,
                        "actions": ["整改", "更新"],
                        "object": "项目模型质量问题",
                    }],
                    "co_candidate_evidence": [{
                        "candidate_unit": "工务署",
                        "source_actors": ["市建筑工务署"],
                        "source_types": ["explicit_unit_action_clause"],
                        "source_tiers": ["E1"],
                        "candidate_status": "eligible_candidate",
                        "event_ids": ["EV-8"],
                        "evidence_quotes": [quote],
                        "actions": ["整改"],
                        "knowledge_statuses": ["approved"],
                    }],
                },
            },
        }
        packet = {"work_items": [
            {
                "work_item_id": "WI-1",
                "obligation_text": "长文事项一",
                "evidence_refs": [{"locator": "正文:1-2", "quote": "长文事项一"}],
                "actors": [],
            },
            {
                "work_item_id": "WI-2",
                "obligation_text": "长文事项二",
                "evidence_refs": [{"locator": "正文:1-2", "quote": "长文事项二"}],
                "actors": [],
            },
        ]}
        result = routing_runtime._merge_source_side_candidate_evidence(
            packet, case, self.space
        )
        self.assertEqual(result["materialized_work_item_count"], 1)
        self.assertEqual(result["bound_candidate_count"], 1)
        materialized = [
            item for item in packet["work_items"]
            if item.get("source_fact_kind") == "source_side_event"
        ]
        self.assertEqual(len(materialized), 1)
        self.assertEqual(materialized[0]["actors"][0]["normalized_unit"], "工务署")
        self.assertTrue(materialized[0]["actors"][0]["source_side_candidate"])

    def test_does_not_treat_the_target_of_peihe_as_the_co_actor(self) -> None:
        rows = _derive_inline_responsibility_rows_from_text(
            "请地铁集团配合市交通运输局、福田区城管局完成工期计划。",
            self.space,
        )
        self.assertEqual(rows, [])

    def test_truncation_uses_bounded_focus_retry_without_fake_success(self) -> None:
        first = TruncatedResponseError(
            "truncated", completion_tokens=24000, max_tokens=24000
        )
        focused_packet = {
            "work_items": [{
                "work_item_id": "WI-1",
                "obligation_text": "负责事项",
                "evidence_refs": [],
            }]
        }
        with patch.object(
            routing_runtime,
            "_extract_one_batch",
            side_effect=[first, focused_packet],
        ) as mocked:
            packet = routing_runtime.run_extraction(
                object(),
                self.space,
                {
                    "processing_rules": {
                        "evidence_language_gates": {
                            "lead_relations": ["负责"],
                        }
                    }
                },
                "1. 负责事项\n2. 无关背景段落\n3. 无关背景段落\n4. 无关背景段落\n5. 无关背景段落",
                case_id="C-1",
                limits={
                    "extraction_max_output_tokens": 24000,
                    "extraction_focus_segment_limit": 1,
                    "extraction_focus_retry_neighbor_radius": 0,
                },
            )
        self.assertEqual(len(mocked.call_args_list), 2)
        self.assertEqual(
            mocked.call_args_list[1].kwargs["stage"],
            "extract_truncation_retry",
        )
        self.assertFalse(mocked.call_args_list[1].kwargs["with_concept_menu"])
        self.assertEqual(
            packet["extraction_receipt"]["mode"],
            "focused_retry_after_truncation",
        )
        self.assertEqual(packet["work_items"][0]["work_item_id"], "WI-1")

    def test_truncation_falls_back_to_source_segment_batches(self) -> None:
        first = TruncatedResponseError(
            "truncated", completion_tokens=24000, max_tokens=24000
        )
        focused = TruncatedResponseError(
            "focused truncated", completion_tokens=24000, max_tokens=24000
        )
        packet_one = {
            "work_items": [{
                "work_item_id": "WI-1",
                "obligation_text": "负责事项一",
                "evidence_refs": [{"locator": "正文:1-2", "quote": "负责事项一"}],
            }]
        }
        packet_two = {
            "work_items": [{
                "work_item_id": "WI-2",
                "obligation_text": "负责事项二",
                "evidence_refs": [{"locator": "正文:3-4", "quote": "负责事项二"}],
            }]
        }
        with patch.object(
            routing_runtime,
            "_extract_one_batch",
            side_effect=[first, focused, packet_one, packet_two],
        ) as mocked:
            packet = routing_runtime.run_extraction(
                object(),
                self.space,
                {
                    "processing_rules": {
                        "evidence_language_gates": {"lead_relations": ["负责"]}
                    }
                },
                "1. 负责事项一\n2. 负责事项一补充\n3. 负责事项二\n4. 负责事项二补充",
                case_id="C-CHUNK",
                limits={
                    "extraction_max_output_tokens": 24000,
                    "extraction_focus_segment_limit": 1,
                    "extraction_focus_retry_neighbor_radius": 0,
                    "extraction_chunking": {
                        "enabled": True,
                        "max_chars": 1000,
                        "max_segments": 2,
                        "max_batches": 8,
                    },
                },
            )
        self.assertEqual(len(mocked.call_args_list), 4)
        self.assertEqual(
            packet["extraction_receipt"]["mode"],
            "chunked_after_truncation",
        )
        self.assertEqual(packet["extraction_receipt"]["batch_count"], 2)
        self.assertEqual(
            [item["work_item_id"] for item in packet["work_items"]],
            ["WI-1", "WI-2"],
        )

    def test_form_assignment_is_available_to_truncation_fallback(self) -> None:
        quote = "拟办意见：建议请区住建局牵头，会同区财政局办理项目。"
        packet = _source_fact_fallback_packet(
            {
                "case_id": "C-FORM-FALLBACK",
                "document": {"title": "项目办理", "sender": "区政府"},
                "source_content": {"primary_text": "长文正文"},
                "routing_facts": {},
                "official_form_candidates": [{
                    "role": "lead",
                    "unit": "区住建局",
                    "quote": quote,
                    "locator": "chars:1-30",
                }, {
                    "role": "co",
                    "unit": "区财政局",
                    "quote": quote,
                    "locator": "chars:1-30",
                }],
            },
            {"records": []},
            self.space,
            case_id="C-FORM-FALLBACK",
        )
        self.assertEqual(len(packet["work_items"]), 1)
        self.assertEqual(
            packet["work_items"][0]["source_fact_kind"],
            "current_document_form_assignment",
        )
        self.assertEqual(
            {
                actor["normalized_unit"]
                for actor in packet["work_items"][0]["actors"]
                if actor.get("normalized_unit")
            },
            {"住建局", "财政局"},
        )


if __name__ == "__main__":
    unittest.main()
