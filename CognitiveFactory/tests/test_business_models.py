from __future__ import annotations

import tempfile
import unittest
from pathlib import Path

from context_engine.adapters.pca.model_projection import CASE_TYPE_ID, project_pca_result
from context_engine.core import (
    EntityMention,
    HandlingObject,
    OrganizationUnit,
    PCAProposal,
    ResponsibilityMatter,
    RoleAssignment,
    RouteDefinition,
    RoutingCase,
    RoutingCaseEvent,
    WorkItem,
)
from context_engine.factory import CognitiveFactory
from context_engine.routing import RoutingCaseStore, RoutingCaseTransitionError


class BusinessModelTests(unittest.TestCase):
    def test_pca_models_are_json_safe_and_generic_models_do_not_require_journey(self) -> None:
        mention = EntityMention("mention:1", "河套通道改造项目", "Project", promoted_object_id="object:1")
        obj = HandlingObject("object:1", "Project", "河套通道改造项目", mention_ids=(mention.mention_id,))
        item = WorkItem(
            work_item_id="wi:1",
            obligation_text="请推进项目建设",
            responsibility_matter_id="matter:1",
            handling_object_ids=(obj.object_id,),
            action_codes=("action:推进",),
            route_id="route:assign-execution",
        )
        matter = ResponsibilityMatter("matter:1", "推进项目建设", work_item_ids=(item.work_item_id,))
        unit = OrganizationUnit("org:1", "发展改革局")
        assignment = RoleAssignment("role:1", item.work_item_id, unit.unit_id, "lead", "confirmed")
        event = RoutingCaseEvent("event:1", "case:1", "proposal.created", "2026-09-01T00:00:00+00:00", "proof_checked", "proposed")
        case = RoutingCase(
            case_id="case:1",
            case_type_id=CASE_TYPE_ID,
            current_state="proposed",
            status="proposed",
            responsibility_matter_ids=(matter.matter_id,),
            work_item_ids=(item.work_item_id,),
            proposal_id="proposal:1",
            event_history=(event,),
        )
        route = RouteDefinition("route:assign-execution", "分办落实", CASE_TYPE_ID)
        proposal = PCAProposal(
            proposal_id="proposal:1",
            routing_case_id=case.case_id,
            route_id=route.route_id,
            role_assignment_ids=(assignment.assignment_id,),
        )
        for value in (mention, obj, item, matter, unit, assignment, event, case, route, proposal):
            payload = value.to_dict()
            self.assertEqual(payload["schema_version"], "cognitive-business-model/2.0")
            self.assertNotIn("journey_instance_id", payload)

    def test_pca_projection_separates_mentions_objects_matters_actors_and_case(self) -> None:
        raw = {
            "case_id": "case-1",
            "status": "confirmed",
            "prediction": {"lead_units": ["发改局"], "co_units": ["住建局"]},
            "model_result": {
                "processing_plan": {"processing_mode": "deployment"},
                "responsibility_evidence": {
                    "work_items": [{
                        "work_item_id": "wi-001",
                        "responsibility_matter_id": "rm-001",
                        "obligation_text": "推进河套通道改造项目",
                        "objects": [{"text": "河套通道改造项目", "type": "Project"}],
                        "intent": [{"concept_id": "intent:implement"}],
                        "actions": [{"concept_id": "action:推进"}],
                        "procedure_ref": "procedure:project-initiation",
                        "procedure_stage": "立项审批",
                        "procedure_evidence_ref": "EV-PROCEDURE-001",
                        "procedure_group_ref": "procedure-group:project-preparation",
                        "procedure_authority_stage": "审核审批",
                        "procedure_qualifier_effect": "shadow",
                        "evidence_refs": [{"locator": "main#1", "quote": "推进河套通道改造项目"}],
                    }],
                    "responsibility_matters": [{
                        "responsibility_matter_id": "rm-001",
                        "work_item_id": "wi-001",
                        "handling_request": "推进河套通道改造项目",
                        "action_claim_ids": ["AC-1"],
                        "evidence_refs": [{"locator": "main#1", "quote": "推进河套通道改造项目"}],
                    }],
                },
                "routing_decision": {"decisions": [
                    {"work_item_id": "wi-001", "role": "lead", "unit": "发改局", "confirmation_status": "confirmed"},
                    {"work_item_id": "wi-001", "role": "co", "unit": "住建局", "confirmation_status": "suggested"},
                ]},
                "responsibility_ledgers": [],
            },
        }
        projected = project_pca_result(raw)
        self.assertEqual(projected["schema_version"], "pca-context-model/2.0")
        self.assertEqual(
            projected["journey_instance"]["subject_ref"],
            "routing_case:case-1",
        )
        self.assertEqual(
            projected["journey_instance"]["tracked_object_ref"],
            "responsibility_matter:rm-001",
        )
        self.assertEqual(
            projected["journey_definition"]["tracked_object_type"],
            "ResponsibilityMatter",
        )
        self.assertEqual(projected["routing_case"]["case_type_id"], CASE_TYPE_ID)
        self.assertEqual(projected["routing_case"]["current_state"], "proposed")
        self.assertEqual(projected["route_definition"]["case_type_id"], CASE_TYPE_ID)
        self.assertEqual(len(projected["entity_mentions"]), 1)
        self.assertEqual(len(projected["handling_objects"]), 1)
        self.assertEqual(len(projected["responsibility_matters"]), 1)
        self.assertEqual(len(projected["organization_units"]), 2)
        self.assertEqual(len(projected["role_assignments"]), 2)
        self.assertEqual(
            projected["work_items"][0]["handling_object_ids"],
            [projected["handling_objects"][0]["id"]],
        )
        self.assertEqual(projected["pca_proposal"]["routing_case_id"], "case-1")
        self.assertEqual(
            projected["work_items"][0]["procedure_ref"],
            "procedure:project-initiation",
        )
        self.assertEqual(projected["work_items"][0]["procedure_stage"], "立项审批")
        self.assertEqual(
            projected["work_items"][0]["procedure_evidence_ref"],
            "EV-PROCEDURE-001",
        )
        self.assertEqual(
            projected["semantics"]["procedure_qualifier"]["qualified_work_item_count"],
            1,
        )

    def test_unbound_material_mention_is_not_promoted_to_handling_object(self) -> None:
        raw = {
            "case_id": "case-background",
            "status": "pending",
            "model_result": {
                "responsibility_evidence": {"work_items": [{
                    "work_item_id": "wi-001",
                    "obligation_text": "背景说明",
                    "objects": [{"text": "历史项目材料", "type": "Material"}],
                    "actions": [],
                    "evidence_refs": [],
                }]},
                "routing_decision": {"decisions": []},
                "responsibility_ledgers": [],
            },
        }
        projected = project_pca_result(raw)
        self.assertEqual(len(projected["entity_mentions"]), 1)
        self.assertEqual(projected["handling_objects"], [])
        self.assertIsNone(projected["entity_mentions"][0]["promoted_object_id"])

    def test_empty_responsibility_result_is_review_not_an_empty_proposal(self) -> None:
        projected = project_pca_result({
            "case_id": "case-empty",
            "status": "confirmed",
            "model_result": {
                "processing_plan": {"processing_mode": "circulation"},
                "responsibility_evidence": {"work_items": []},
                "routing_decision": {"decisions": []},
            },
        })
        self.assertEqual(projected["routing_case"]["current_state"], "review_required")
        self.assertEqual(projected["pca_proposal"]["status"], "review")
        self.assertEqual(
            projected["pca_proposal"]["review_reasons"],
            ["no_responsibility_work_items"],
        )

    def test_pca_journey_stops_after_routing_release(self) -> None:
        base = {
            "case_id": "case-lifecycle",
            "status": "confirmed",
            "model_result": {
                "processing_plan": {"processing_mode": "deployment"},
                "responsibility_evidence": {
                    "work_items": [{
                        "work_item_id": "wi-lifecycle",
                        "responsibility_matter_id": "rm-lifecycle",
                        "obligation_text": "完成事项办理",
                        "evidence_refs": [{"locator": "main#1", "quote": "完成事项办理"}],
                    }],
                },
                "routing_decision": {"decisions": []},
            },
        }
        corrected = dict(base)
        corrected["routing_case"] = RoutingCase(
            case_id="case-lifecycle",
            case_type_id=CASE_TYPE_ID,
            current_state="review_required",
            status="review_required",
            responsibility_matter_ids=("rm-lifecycle",),
            work_item_ids=("wi-lifecycle",),
            event_history=(RoutingCaseEvent(
                "event:corrected", "case-lifecycle", "runtime.stage",
                "2026-09-02T00:00:00+00:00", payload={"journey_event": "proposal.corrected"},
            ),),
        )
        projected = project_pca_result(corrected, routing_case=corrected["routing_case"])
        self.assertEqual(projected["journey_instance"]["current_stage"], "office_corrected")

        supervised = dict(base)
        supervised["routing_case"] = RoutingCase(
            case_id="case-lifecycle",
            case_type_id=CASE_TYPE_ID,
            current_state="released",
            status="released",
            responsibility_matter_ids=("rm-lifecycle",),
            work_item_ids=("wi-lifecycle",),
            event_history=(RoutingCaseEvent(
                "event:supervised", "case-lifecycle", "runtime.stage",
                "2026-09-02T00:00:00+00:00", payload={"journey_event": "proposal.released"},
            ),),
        )
        projected = project_pca_result(supervised, routing_case=supervised["routing_case"])
        self.assertEqual(projected["journey_instance"]["current_stage"], "released")
        self.assertEqual(projected["journey_instance"]["status"], "completed")
        self.assertNotIn("supervision", projected["journey_definition"]["object_lifecycle"]["states"])
        self.assertEqual(projected["journey_instance"]["tracked_object_ref"], "responsibility_matter:rm-lifecycle")

    def test_routing_case_store_persists_and_rejects_invalid_transition(self) -> None:
        with tempfile.TemporaryDirectory() as raw_dir:
            path = Path(raw_dir) / "cases.sqlite"
            store = RoutingCaseStore(path)
            store.start("case:1", source_document_ids=("doc:1",))
            store.transition("case:1", "evidence_ready", event_type="evidence.loaded")
            with self.assertRaises(RoutingCaseTransitionError):
                store.transition("case:1", "proposed", event_type="proposal.created")
            store.close()
            reopened = RoutingCaseStore(path)
            case = reopened.get("case:1")
            self.assertEqual(case.current_state, "evidence_ready")
            self.assertGreaterEqual(len(case.event_history), 2)
            reopened.close()

    def test_pca_pack_declares_case_workflow_routes_and_runtime_resources(self) -> None:
        pack = CognitiveFactory().load_pack("pca-context-engine")
        self.assertEqual(pack.journey_templates, ())
        self.assertEqual(pack.case_workflow()["case_type_id"], CASE_TYPE_ID)
        handling_routes = [row for row in pack.route_definitions if row.get("route_kind") == "handling"]
        self.assertEqual(len(handling_routes), 6)
        self.assertEqual(len(pack.route_definitions), 7)  # six business routes plus review gate
        self.assertTrue(all(row.get("case_type_id") == CASE_TYPE_ID for row in pack.route_definitions))
        self.assertEqual(pack.procedure_qualifier["default_mode"], "shadow")
        self.assertEqual(len(pack.procedure_qualifier["groups"]), 6)
        self.assertGreaterEqual(len(pack.procedure_qualifier["procedures"]), 20)
        resource_ids = {row["resource_id"] for row in pack.runtime_resources}
        self.assertEqual(
            resource_ids,
            {"persistence:sqlite", "persistence:sqlite-vec", "model:reasoning", "model:assist", "model:embedding", "mcp:external-tools", "source:current-assignment-events", "source:official-handling-form"},
        )


if __name__ == "__main__":
    unittest.main()
