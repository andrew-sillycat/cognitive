from __future__ import annotations

import sys
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
SCRIPTS = ROOT / "pca_runtime" / "scripts"
if str(SCRIPTS) not in sys.path:
    sys.path.insert(0, str(SCRIPTS))

from responsibility_data_plane import (  # noqa: E402
    build_responsibility_data_plane,
    demote_unbacked_generic_co_claims,
    enforce_closed_proof_gate,
    extract_assignment_events,
    project_closed_assignments,
    project_assignment_proofs_to_decision,
    project_source_document_proofs_to_decision,
)
from knowledge_gateway import KnowledgeSpace  # noqa: E402
from routing_runtime import (  # noqa: E402
    DATA_DIR,
    _merge_current_office_source_actors,
    _overlay_current_form_prediction,
)


def _packet(*actors: dict) -> dict:
    return {"work_items": [{
        "work_item_id": "WI-1",
        "obligation_text": "办理事项",
        "actors": list(actors),
    }]}


class ResponsibilityDataPlaneTests(unittest.TestCase):
    def test_generic_co_is_demoted_when_concrete_current_source_proof_exists(self) -> None:
        decision = {
            "decisions": [
                {"work_item_id": "WI-1", "role": "co", "unit": "各相关部门", "confirmation_status": "confirmed"},
                {"work_item_id": "WI-1", "role": "co", "unit": "区财政局", "confirmation_status": "confirmed"},
            ]
        }
        data_plane = {"proofs": [{
            "work_item_id": "WI-1", "verdict": "co", "unit": "区财政局",
            "status": "closed", "source_types": ["current_document"],
            "proof_edges": ["explicit_source_role"],
        }]}
        violations = demote_unbacked_generic_co_claims(decision, data_plane)
        self.assertEqual(decision["decisions"][0]["confirmation_status"], "suggested")
        self.assertEqual(decision["decisions"][1]["confirmation_status"], "confirmed")
        self.assertEqual(violations[0]["code"], "generic_co_without_current_source_proof")

    def test_explicit_generic_current_source_proof_is_not_demoted(self) -> None:
        decision = {
            "decisions": [
                {"work_item_id": "WI-1", "role": "co", "unit": "各相关部门", "confirmation_status": "confirmed"},
            ]
        }
        data_plane = {"proofs": [
            {"work_item_id": "WI-1", "verdict": "co", "unit": "区财政局",
             "status": "closed", "source_types": ["current_document"],
             "proof_edges": ["explicit_source_role"]},
            {"work_item_id": "WI-1", "verdict": "co", "unit": "各相关部门",
             "status": "closed", "source_types": ["current_document"],
             "proof_edges": ["explicit_source_role"]},
        ]}
        self.assertEqual(demote_unbacked_generic_co_claims(decision, data_plane), [])
        self.assertEqual(decision["decisions"][0]["confirmation_status"], "confirmed")

    def test_current_form_prediction_is_disjoint_at_document_level(self) -> None:
        result = _overlay_current_form_prediction(
            {"lead_units": ["区住建局"], "co_units": ["区住建局", "区财政局"]},
            {"official_form_assignment_binding": {
                "status": "bound",
                "events": [
                    {"role": "lead", "unit": "区住建局"},
                    {"role": "co", "unit": "区住建局"},
                    {"role": "co", "unit": "区财政局"},
                ],
            }},
        )
        self.assertEqual(result, {
            "lead_units": ["区住建局"],
            "co_units": ["区财政局"],
        })

    def test_current_form_overlays_only_the_declared_role(self) -> None:
        result = _overlay_current_form_prediction(
            {"lead_units": ["模型主办"], "co_units": ["模型协办"]},
            {
                "official_form_assignment_binding": {
                    "status": "bound",
                    "events": [
                        {"role": "lead", "unit": "表单主办"},
                    ],
                },
            },
        )
        self.assertEqual(result["lead_units"], ["表单主办"])
        self.assertEqual(result["co_units"], ["模型协办"])

    def test_single_unit_transfer_form_suppresses_unrelated_model_co(self) -> None:
        result = _overlay_current_form_prediction(
            {"lead_units": ["模型主办"], "co_units": ["模型协办"]},
            {
                "official_form_assignment_binding": {
                    "status": "bound",
                    "events": [{
                        "role": "lead",
                        "unit": "表单主办",
                        "quote": "转办意见：转请表单主办研提意见并反馈",
                    }],
                },
            },
        )
        self.assertEqual(result, {
            "lead_units": ["表单主办"],
            "co_units": [],
        })

    def test_unbound_current_form_does_not_override_proof_view(self) -> None:
        automatic = {"lead_units": ["证明主办"], "co_units": []}
        self.assertEqual(
            _overlay_current_form_prediction(
                automatic,
                {"official_form_assignment_binding": {"status": "ambiguous"}},
            ),
            automatic,
        )

    def test_current_lead_assignment_closes_without_gold(self) -> None:
        case = {"case_id": "C-1", "routing_facts": {"assignment_events": [{
            "event_id": "OA-1",
            "work_item_id": "WI-1",
            "unit": "区住建局",
            "role": "lead",
            "source_type": "oa_dispatch",
            "source_ref": "OA-REC-1",
            "quote": "交区住建局牵头办理",
        }]}}
        result = build_responsibility_data_plane(_packet(), case, [], {})
        self.assertFalse(result["gold_loaded"])
        self.assertEqual(result["coverage"]["closed_proof_count"], 1)
        self.assertEqual(
            project_closed_assignments(result)["WI-1"]["lead_units"],
            ["区住建局"],
        )

    def test_co_assignment_needs_independent_action_and_deliverable(self) -> None:
        case = {"assignment_events": [{
            "event_id": "OA-2", "work_item_id": "WI-1", "unit": "区财政局",
            "role": "co", "source_ref": "OA-REC-2",
        }]}
        result = build_responsibility_data_plane(_packet(), case, [], {})
        self.assertEqual(result["coverage"]["closed_proof_count"], 0)
        self.assertEqual(result["proofs"][0]["status"], "open")

    def test_co_assignment_with_action_and_deliverable_closes(self) -> None:
        case = {"assignment_events": [{
            "event_id": "OA-3", "work_item_id": "WI-1", "unit": "区财政局",
            "role": "co", "action": "审核预算", "deliverable": "审核意见",
            "source_type": "oa_dispatch", "source_ref": "OA-REC-3",
        }]}
        result = build_responsibility_data_plane(_packet(), case, [], {})
        self.assertEqual(result["coverage"]["closed_proof_count"], 1)
        self.assertEqual(result["proofs"][0]["verdict"], "co")

    def test_untrusted_source_ref_cannot_close_assignment(self) -> None:
        case = {"assignment_events": [{
            "event_id": "X-1", "work_item_id": "WI-1", "unit": "区财政局",
            "role": "lead", "source_type": "free_text_import", "source_ref": "X-REF",
        }]}
        result = build_responsibility_data_plane(_packet(), case, [], {})
        self.assertEqual(result["proofs"][0]["status"], "open")
        self.assertIn("未登记为受信来源", result["proofs"][0]["reason"])

    def test_untyped_source_cannot_close_assignment(self) -> None:
        case = {"assignment_events": [{
            "event_id": "X-2", "work_item_id": "WI-1", "unit": "区住建局",
            "role": "lead", "source_ref": "X-REF",
        }]}
        result = build_responsibility_data_plane(_packet(), case, [], {})
        self.assertEqual(result["proofs"][0]["status"], "open")
        self.assertIn("未登记为受信来源", result["proofs"][0]["reason"])

    def test_string_false_flags_cannot_bypass_proof_gate(self) -> None:
        case = {"assignment_events": [{
            "event_id": "X-FALSE", "work_item_id": "WI-1", "unit": "区财政局",
            "role": "co", "source_ref": "X-REF", "source_type": "free_text_import",
            "source_trusted": "false", "independent_contribution": "false",
        }]}
        result = build_responsibility_data_plane(_packet(), case, [], {})
        self.assertEqual(result["proofs"][0]["status"], "open")
        self.assertIn("受信来源", result["proofs"][0]["reason"])

    def test_string_true_flag_does_not_authorize_unknown_source(self) -> None:
        case = {"assignment_events": [{
            "event_id": "X-TRUE", "work_item_id": "WI-1", "unit": "区住建局",
            "role": "lead", "source_type": "free_text_import", "source_ref": "X-REF",
            "source_trusted": "true",
        }]}
        result = build_responsibility_data_plane(_packet(), case, [], {})
        self.assertEqual(result["proofs"][0]["status"], "open")
        self.assertIn("受信来源", result["proofs"][0]["reason"])

    def test_assignment_event_from_another_case_is_rejected(self) -> None:
        case = {
            "case_id": "C-1",
            "assignment_events": [{
                "event_id": "OA-WRONG-CASE",
                "case_id": "C-2",
                "work_item_id": "WI-1",
                "unit": "区住建局",
                "role": "lead",
                "source_type": "oa_dispatch",
                "source_ref": "OA-REC-WRONG",
            }],
        }
        result = build_responsibility_data_plane(_packet(), case, [], {})
        self.assertEqual(result["coverage"]["assignment_event_count"], 0)
        self.assertEqual(
            result["assignment_events"]["diagnostics"][0]["code"],
            "assignment_event_case_mismatch",
        )

    def test_superseded_event_is_not_current_and_conflicting_leads_block(self) -> None:
        case = {"assignment_events": [
            {"event_id": "OA-old", "work_item_id": "WI-1", "unit": "甲局", "role": "lead", "source_ref": "R-old"},
            {"event_id": "OA-new", "work_item_id": "WI-1", "unit": "乙局", "role": "lead", "source_ref": "R-new", "supersedes_event_id": "OA-old"},
            {"event_id": "OA-dup", "work_item_id": "WI-1", "unit": "丙局", "role": "lead", "source_ref": "R-dup"},
        ]}
        selection = extract_assignment_events(case)
        self.assertEqual({row["event_id"] for row in selection["active_events"]}, {"OA-new", "OA-dup"})
        result = build_responsibility_data_plane(_packet(), case, [], {})
        self.assertEqual(result["coverage"]["conflict_count"], 1)
        self.assertTrue(all(row["status"] == "conflict" for row in result["proofs"]))
        self.assertEqual(project_closed_assignments(result), {})

    def test_closed_authority_function_is_reused_and_active_gate_demotes_unbacked(self) -> None:
        ledgers = [{
            "work_item_id": "WI-1",
            "rows": [{
                "unit": "区发改局",
                "evidence_refs": [{"locator": "职责:1", "quote": "负责项目立项"}],
                "authority_function_proofs": [{
                    "函数ID": "AF-1", "证明闭合": True,
                    "来源原文ID": "AUTH-1", "来源类型": "official_duty",
                    "证据片段": "负责项目立项", "原文位置": "职责:1",
                }],
            }],
        }]
        result = build_responsibility_data_plane(_packet(), {}, ledgers, {})
        self.assertEqual(result["coverage"]["closed_proof_count"], 1)
        self.assertEqual(project_closed_assignments(result)["WI-1"]["lead_units"], ["区发改局"])
        decision = {"decisions": [{
            "work_item_id": "WI-1", "role": "lead", "unit": "区财政局",
            "confirmation_status": "confirmed",
        }]}
        violations = enforce_closed_proof_gate(decision, result)
        self.assertEqual(violations[0]["code"], "confirmed_role_without_closed_source_proof")
        self.assertEqual(decision["decisions"][0]["confirmation_status"], "suggested")

    def test_closed_current_assignment_is_projected_into_decision(self) -> None:
        case = {"assignment_events": [{
            "event_id": "OA-PROJECT",
            "work_item_id": "WI-1",
            "unit": "区住建局",
            "role": "lead",
            "action": "核查项目",
            "source_type": "oa_dispatch",
            "source_ref": "OA-REC-PROJECT",
        }]}
        packet = {"work_items": [{
            "work_item_id": "WI-1",
            "actions": [{"text": "核查项目"}],
            "objects": [{"text": "建设项目"}],
        }]}
        data_plane = build_responsibility_data_plane(packet, case, [], {})
        decision = {"decisions": []}
        projection = project_assignment_proofs_to_decision(
            decision, data_plane, packet
        )
        self.assertEqual(projection["status"], "applied")
        claim = decision["decisions"][0]
        self.assertEqual(claim["confirmation_status"], "confirmed")
        self.assertEqual(claim["decision_source"], "deterministic_proof")
        self.assertEqual(claim["current_responsibility_claim"]["basis"], "EXTERNAL_CURRENT_LEAD")
        self.assertEqual(claim["evidence_refs"][0]["source_ref"], "OA-REC-PROJECT")

    def test_idless_assignment_binds_by_exact_source_quote(self) -> None:
        packet = {"work_items": [{
            "work_item_id": "WI-BIND",
            "obligation_text": "推进项目建设",
            "evidence_refs": [{"source_ref": "DOC-1", "quote": "牵头推进项目建设", "locator": "正文:12"}],
        }]}
        case = {"case_id": "C-BIND", "assignment_events": [{
            "event_id": "OA-BIND", "unit": "区住建局", "role": "lead",
            "source_type": "oa_dispatch", "source_ref": "DOC-1",
            "quote": "牵头推进项目建设",
        }]}
        result = build_responsibility_data_plane(packet, case, [], {})
        self.assertEqual(result["coverage"]["closed_proof_count"], 1)
        self.assertEqual(result["assignment_events"]["active_events"][0]["work_item_id"], "WI-BIND")
        self.assertEqual(result["assignment_events"]["active_events"][0]["binding_method"], "exact_source_ref")
        self.assertEqual(
            result["assignment_events"]["diagnostics"][0]["code"],
            "assignment_event_bound_by_source",
        )

    def test_idless_assignment_with_ambiguous_quote_stays_open(self) -> None:
        packet = {"work_items": [
            {"work_item_id": "WI-A", "obligation_text": "推进项目建设", "evidence_refs": [{"quote": "牵头推进项目建设"}]},
            {"work_item_id": "WI-B", "obligation_text": "推进项目建设", "evidence_refs": [{"quote": "牵头推进项目建设"}]},
        ]}
        case = {"case_id": "C-AMB", "assignment_events": [{
            "event_id": "OA-AMB", "unit": "区住建局", "role": "lead",
            "source_type": "oa_dispatch", "source_ref": "DOC-AMB",
            "quote": "牵头推进项目建设",
        }]}
        result = build_responsibility_data_plane(packet, case, [], {})
        self.assertEqual(result["coverage"]["closed_proof_count"], 0)
        self.assertEqual(result["assignment_events"]["active_events"][0]["work_item_id"], "")
        self.assertEqual(
            result["assignment_events"]["diagnostics"][0]["code"],
            "assignment_event_ambiguous_binding",
        )

    def test_current_office_source_role_requires_visible_explicit_predicate(self) -> None:
        quote = "区财政局负责组织实施本区绩效评价并报送报告。"
        packet = {"work_items": [{
            "work_item_id": "WI-OFFICE",
            "obligation_text": quote,
            "evidence_refs": [{"locator": "正文:1-30", "quote": quote}],
            "actors": [],
        }]}
        case = {
            "document": {"title": "绩效评价"},
            "source_content": {"primary_text": quote},
            "routing_facts": {"source_obligations": [{
                "obligation_id": "OBL-OFFICE",
                "applicability_scope": "current_office_routing",
                "subject": "区财政局",
                "quote": quote,
                "locator": "正文:1-30",
            }]},
        }
        trace = _merge_current_office_source_actors(
            packet,
            case,
            KnowledgeSpace(DATA_DIR),
            allowed_file_ids=set(),
        )
        self.assertEqual(trace[0]["status"], "projected_explicit_current_office_roles")
        actor = packet["work_items"][0]["actors"][0]
        self.assertEqual(actor["relation_hint"], "lead")
        self.assertEqual(actor["structured_assignment_scope"], "current_office_routing")
        plane = build_responsibility_data_plane(packet, case, [], {})
        self.assertEqual(plane["coverage"]["closed_proof_count"], 1)

    def test_current_office_subject_without_role_stays_unresolved(self) -> None:
        quote = "区财政局和区民政局请按要求反馈材料。"
        packet = {"work_items": [{
            "work_item_id": "WI-OFFICE-OPEN",
            "obligation_text": quote,
            "evidence_refs": [{"locator": "正文:1-20", "quote": quote}],
            "actors": [],
        }]}
        case = {
            "source_content": {"primary_text": quote},
            "routing_facts": {"source_obligations": [{
                "obligation_id": "OBL-OFFICE-OPEN",
                "applicability_scope": "current_office_routing",
                "subject": "区财政局、区民政局",
                "quote": quote,
            }]},
        }
        trace = _merge_current_office_source_actors(
            packet,
            case,
            KnowledgeSpace(DATA_DIR),
            allowed_file_ids=set(),
        )
        self.assertEqual(trace, [])
        self.assertEqual(packet["work_items"][0]["actors"], [])

    def test_current_office_actor_after_huitong_is_co_not_lead(self) -> None:
        quote = "市财政局会同区财政局具体实施绩效评价。"
        packet = {"work_items": [{
            "work_item_id": "WI-OFFICE-CO",
            "obligation_text": quote,
            "evidence_refs": [{"locator": "正文:1-24", "quote": quote}],
            "actors": [],
        }]}
        case = {
            "source_content": {"primary_text": quote},
            "routing_facts": {"source_obligations": [{
                "obligation_id": "OBL-OFFICE-CO",
                "applicability_scope": "current_office_routing",
                "subject": "区财政局",
                "quote": quote,
            }]},
        }
        trace = _merge_current_office_source_actors(
            packet,
            case,
            KnowledgeSpace(DATA_DIR),
            allowed_file_ids=set(),
        )
        self.assertEqual(trace[0]["roles"][0]["role"], "co")
        self.assertEqual(packet["work_items"][0]["actors"][0]["relation_hint"], "co")

    def test_current_office_co_role_is_a_closed_source_proof(self) -> None:
        quote = "市财政局会同区财政局具体实施绩效评价。"
        packet = {"work_items": [{
            "work_item_id": "WI-OFFICE-CO-PROOF",
            "obligation_text": quote,
            "evidence_refs": [{"locator": "正文:1-24", "quote": quote}],
            "actors": [],
        }]}
        case = {
            "case_id": "C-OFFICE-CO-PROOF",
            "source_content": {"primary_text": quote},
            "routing_facts": {"source_obligations": [{
                "obligation_id": "OBL-OFFICE-CO-PROOF",
                "applicability_scope": "current_office_routing",
                "subject": "区财政局",
                "quote": quote,
                "locator": "正文:1-24",
            }]},
        }
        _merge_current_office_source_actors(
            packet,
            case,
            KnowledgeSpace(DATA_DIR),
            allowed_file_ids=set(),
        )
        plane = build_responsibility_data_plane(packet, case, [], {})
        self.assertEqual(plane["coverage"]["closed_proof_count"], 1)
        self.assertEqual(plane["proofs"][0]["verdict"], "co")
        self.assertIn("coordinated_current_action", plane["proofs"][0]["proof_edges"])

    def test_current_office_co_does_not_promote配合_recipient(self) -> None:
        quote = "区委社会工作部全力配合区级财政部门开展绩效评价工作。"
        packet = {"work_items": [{
            "work_item_id": "WI-OFFICE-CO-RECIPIENT",
            "obligation_text": quote,
            "evidence_refs": [{"locator": "正文:1-28", "quote": quote}],
            "actors": [],
        }]}
        case = {
            "source_content": {"primary_text": quote},
            "routing_facts": {"source_obligations": [{
                "obligation_id": "OBL-OFFICE-CO-RECIPIENT",
                "applicability_scope": "current_office_routing",
                "subject": "区委社会工作部",
                "quote": quote,
            }]},
        }
        _merge_current_office_source_actors(
            packet,
            case,
            KnowledgeSpace(DATA_DIR),
            allowed_file_ids=set(),
        )
        actors = packet["work_items"][0]["actors"]
        # The published ontology alias resolves the source surface to the
        # canonical organization id while preserving the co relation.
        self.assertEqual([(row["normalized_unit"], row["relation_hint"]) for row in actors], [("社工部", "co")])

    def test_source_co_can_coexist_with_another_current_co_assignment(self) -> None:
        quote = "区委社会工作部全力配合区级财政部门开展绩效评价工作。"
        packet = {"work_items": [{
            "work_item_id": "WI-MULTI-CO",
            "obligation_text": quote,
            "evidence_refs": [{"locator": "正文:1-28", "quote": quote}],
            "actors": [{
                "text": "区委社会工作部",
                "normalized_unit": "区委社会工作部",
                "relation_hint": "co",
                "source_side_candidate": False,
                "structured_source_fact": True,
                "structured_assignment_scope": "current_office_routing",
                "structured_source_evidence_grade": "E1_CURRENT_SOURCE",
                "source_side_types": ["explicit_current_task_co_relation"],
                "evidence_refs": [{"locator": "正文:1-28", "quote": quote}],
            }],
        }]}
        case = {
            "case_id": "C-MULTI-CO",
            "assignment_events": [{
                "event_id": "OA-CO-OTHER",
                "work_item_id": "WI-MULTI-CO",
                "unit": "区财政局",
                "role": "co",
                "source_type": "oa_dispatch",
                "source_ref": "OA-CO-OTHER",
                "action": "审核",
                "deliverable": "审核意见",
            }],
        }
        plane = build_responsibility_data_plane(packet, case, [], {})
        matching = [
            row for row in plane["proofs"]
            if row["unit"] == "区委社会工作部"
        ]
        self.assertEqual(len(matching), 1)
        self.assertEqual(matching[0]["status"], "closed")

    def test_source_document_e1_lead_proof_is_closed_but_co_candidate_is_not(self) -> None:
        packet = {"work_items": [{
            "work_item_id": "WI-SOURCE",
            "obligation_text": "推进项目建设",
            "actors": [
                {
                    "text": "区住建局",
                    "normalized_unit": "区住建局",
                    "relation_hint": "lead",
                    "structured_source_fact": True,
                    "structured_assignment_scope": "current_inline_responsibility",
                    "structured_source_evidence_grade": "E1",
                    "evidence_refs": [{"locator": "chars:1-20", "quote": "牵头推进项目建设"}],
                },
                {
                    "text": "区财政局",
                    "normalized_unit": "区财政局",
                    "relation_hint": "co",
                    "structured_source_fact": True,
                    "structured_assignment_scope": "current_source_candidate",
                    "structured_source_evidence_grade": "E1",
                    "evidence_refs": [{"locator": "chars:21-40", "quote": "配合项目建设"}],
                },
            ],
        }]}
        result = build_responsibility_data_plane(packet, {"case_id": "C-SOURCE"}, [], {})
        self.assertEqual(result["coverage"]["closed_proof_count"], 1)
        self.assertEqual(
            result["proofs"][0]["proof_edges"],
            ["current_document_assignment", "source_evidence", "explicit_source_role"],
        )
        self.assertEqual(result["proofs"][0]["unit"], "区住建局")

    def test_source_document_e1_co_clause_is_closed_and_projectable(self) -> None:
        quote = "福田区政府会同区住建局开展项目建设。"
        packet = {"work_items": [{
            "work_item_id": "WI-SOURCE-CO",
            "obligation_text": "开展项目建设",
            "actions": [{"text": "开展项目建设"}],
            "actors": [{
                "text": "区住建局",
                "normalized_unit": "区住建局",
                "relation_hint": "co",
                "source_side_candidate": True,
                "structured_source_fact": True,
                "structured_assignment_scope": "current_source_candidate",
                "structured_source_evidence_grade": "E1",
                "source_side_types": [
                    "explicit_unit_action_clause",
                    "obligation_coordinated_actor_instruction",
                ],
                "evidence_refs": [{"locator": "chars:1-18", "quote": quote}],
            }],
        }]}
        plane = build_responsibility_data_plane(
            packet,
            {"case_id": "C-SOURCE-CO"},
            [],
            {},
        )
        self.assertEqual(plane["coverage"]["closed_proof_count"], 1)
        self.assertEqual(plane["proofs"][0]["verdict"], "co")
        self.assertIn("coordinated_current_action", plane["proofs"][0]["proof_edges"])

        decision = {"decisions": []}
        projection = project_source_document_proofs_to_decision(
            decision,
            plane,
            packet,
        )
        self.assertEqual(projection["status"], "applied")
        self.assertEqual(projection["added"], [{
            "work_item_id": "WI-SOURCE-CO",
            "role": "co",
            "unit": "区住建局",
        }])
        self.assertEqual(decision["decisions"][0]["confirmation_status"], "confirmed")
        self.assertEqual(decision["decisions"][0]["role"], "co")

    def test_model_actor_quote_alone_cannot_close_source_document_proof(self) -> None:
        packet = _packet({
            "text": "区住建局",
            "normalized_unit": "区住建局",
            "relation_hint": "lead",
            "evidence_refs": [{"locator": "model:1", "quote": "模型提到区住建局"}],
        })
        result = build_responsibility_data_plane(packet, {"case_id": "C-MODEL"}, [], {})
        self.assertEqual(result["coverage"]["closed_proof_count"], 0)
        self.assertEqual(result["coverage"]["gap_count"], 1)

    def test_source_document_projection_does_not_override_closed_oa_proof(self) -> None:
        packet = {"work_items": [{
            "work_item_id": "WI-CONFLICT",
            "obligation_text": "办理项目",
            "actions": [{"text": "办理项目"}],
            "actors": [{
                "text": "区住建局",
                "normalized_unit": "区住建局",
                "relation_hint": "lead",
                "structured_source_fact": True,
                "structured_assignment_scope": "current_inline_responsibility",
                "structured_source_evidence_grade": "E1",
                "evidence_refs": [{"locator": "src:1", "quote": "区住建局牵头办理项目"}],
            }],
        }]}
        case = {"case_id": "C-CONFLICT", "assignment_events": [{
            "event_id": "OA-1", "work_item_id": "WI-CONFLICT", "unit": "区财政局",
            "role": "lead", "source_type": "oa_dispatch", "source_ref": "oa:1",
        }]}
        plane = build_responsibility_data_plane(packet, case, [], {})
        decision = {"decisions": [{
            "work_item_id": "WI-CONFLICT", "role": "lead", "unit": "区财政局",
            "confirmation_status": "confirmed", "decision_source": "deterministic_proof",
        }]}
        projection = project_source_document_proofs_to_decision(decision, plane, packet)
        self.assertEqual(projection["status"], "no_closed_source_document_proof")
        self.assertEqual(decision["decisions"][0]["unit"], "区财政局")


if __name__ == "__main__":
    unittest.main()
