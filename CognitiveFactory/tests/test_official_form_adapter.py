from __future__ import annotations

import unittest

from pca_runtime.scripts.assignment_event_adapter import AssignmentEventAdapterError
from pca_runtime.scripts.official_form_adapter import (
    augment_form_assignment_candidates,
    bind_form_assignment_candidates,
    bind_form_candidates_to_packet,
    extract_form_assignment_candidates,
)
from pca_runtime.scripts.responsibility_data_plane import build_responsibility_data_plane
from pca_runtime.scripts.responsibility_data_plane import project_assignment_proofs_to_decision


class OfficialFormAdapterTests(unittest.TestCase):
    def test_extracts_all_units_before_shared_lead_marker(self) -> None:
        result = extract_form_assignment_candidates(
            "拟办意见：建议请市规自局福田局刘维明同志、区卫健局黄舜艳同志负责，"
            "做好规划衔接与落实。",
            case_id="C-MULTI-LEAD",
            source_ref="form:multi-lead",
        )
        self.assertEqual(
            {(row["role"], row["unit"]) for row in result["candidates"]},
            {("lead", "市规自局福田局"), ("lead", "区卫健局")},
        )

    def test_extracts_lead_from_specific_responsibility_after_named_person(self) -> None:
        result = extract_form_assignment_candidates(
            "拟办意见：建议请志东同志牵头，区安委办（区应急局）黄思睿同志具体负责，"
            "会同区安委会各成员单位做好整改。",
            case_id="C-SPECIFIC-LEAD",
            source_ref="form:specific-lead",
        )
        self.assertIn(
            ("lead", "区安委办（区应急局"),
            {(row["role"], row["unit"]) for row in result["candidates"]},
        )

    def test_extracts_multiple_leads_when_units_precede_named_officials(self) -> None:
        result = extract_form_assignment_candidates(
            "拟办意见：四、建议请袁英同志牵头，区文广旅体局陈国龙同志、"
            "区商务局王汉伟同志牵头，会同市交通局福田局、福田交警大队做好保障。",
            case_id="C-PERSON-LEADS",
            source_ref="form:person-leads",
        )
        self.assertTrue({
            ("lead", "区文广旅体局"),
            ("lead", "区商务局"),
        }.issubset({(row["role"], row["unit"]) for row in result["candidates"]}))

    def test_extracts_plain_street_lead_from_numbered_form_clause(self) -> None:
        result = extract_form_assignment_candidates(
            "拟办意见：二是请福田街道牵头，会同区建工署做好居民沟通。",
            case_id="C-STREET-LEAD",
            source_ref="form:street-lead",
        )
        self.assertIn(
            ("lead", "福田街道"),
            {(row["role"], row["unit"]) for row in result["candidates"]},
        )

    def test_extracts_lead_before_coordination_in_transfer_sentence(self) -> None:
        result = extract_form_assignment_candidates(
            "转办意见：转请区商务局会同区投资促进局研提意见并反馈。",
            case_id="C-TRANSFER-LEAD",
            source_ref="form:transfer-lead",
        )
        self.assertIn(
            ("lead", "区商务局"),
            {(row["role"], row["unit"]) for row in result["candidates"]},
        )
        self.assertIn(
            ("co", "区投资促进局"),
            {(row["role"], row["unit"]) for row in result["candidates"]},
        )

    def test_augmentation_replays_only_existing_source_quotes(self) -> None:
        parsed = extract_form_assignment_candidates(
            "拟办意见：建议请志东同志牵头，区安委办（区应急局）黄思睿同志具体负责，"
            "会同区安委会各成员单位做好整改。",
            case_id="C-AUGMENT",
            source_ref="form:augment",
        )
        # Simulate an older package retaining only the co row.
        co_only = [
            row for row in extract_form_assignment_candidates(
                "拟办意见：建议请志东同志牵头，区安委办（区应急局）黄思睿同志具体负责，"
                "会同区安委会各成员单位做好整改。",
                case_id="C-AUGMENT",
                source_ref="form:augment",
                allow_collective=True,
            )["candidates"]
            if row["role"] == "co"
        ]
        result = augment_form_assignment_candidates(co_only)
        self.assertIn(
            ("lead", "区安委办（区应急局"),
            {(row["role"], row["unit"]) for row in result["candidates"]},
        )
        self.assertGreaterEqual(result["added_count"], 1)

    def test_collective_units_are_preserved_only_for_explicit_form_mode(self) -> None:
        text = (
            "拟办意见：建议请区住建局牵头，会同各街道办、"
            "区安委会各成员单位做好整改。"
        )
        conservative = extract_form_assignment_candidates(
            text, case_id="C-COLLECTIVE", source_ref="form:collective"
        )
        conservative_pairs = {
            (row["role"], row["unit"]) for row in conservative["candidates"]
        }
        self.assertIn(("lead", "区住建局"), conservative_pairs)
        self.assertFalse(any(unit.startswith("各") for _, unit in conservative_pairs))
        explicit = extract_form_assignment_candidates(
            text,
            case_id="C-COLLECTIVE",
            source_ref="form:collective",
            allow_collective=True,
        )
        explicit_pairs = {(row["role"], row["unit"]) for row in explicit["candidates"]}
        self.assertTrue({
            ("lead", "区住建局"),
            ("co", "各街道办"),
            ("co", "区安委会各成员单位"),
        }.issubset(explicit_pairs))

    def test_collective_unit_survives_connector_span_normalization(self) -> None:
        result = extract_form_assignment_candidates(
            "拟办意见：建议请区应急局牵头，会同区安委会各成员单位和各街道办落实整改。",
            case_id="C-COLLECTIVE-CONNECTOR",
            source_ref="form:collective-connector",
            allow_collective=True,
        )
        self.assertIn(
            ("co", "区安委会各成员单位"),
            {(row["role"], row["unit"]) for row in result["candidates"]},
        )

    def test_augmentation_recovers_collective_unit_from_existing_quote(self) -> None:
        parsed = extract_form_assignment_candidates(
            "拟办意见：建议请区住建局牵头，会同各街道办做好整改。",
            case_id="C-COLLECTIVE-AUGMENT",
            source_ref="form:collective-augment",
        )
        lead_only = [row for row in parsed["candidates"] if row["role"] == "lead"]
        result = augment_form_assignment_candidates(lead_only)
        self.assertIn(
            ("co", "各街道办"),
            {(row["role"], row["unit"]) for row in result["candidates"]},
        )
        self.assertEqual(result["added"][0]["source_ref"], "form:collective-augment")

    def test_augmentation_restores_lost_form_label_from_existing_quote(self) -> None:
        rows = [{
            "candidate_id": "FORM-LEGACY-1",
            "case_id": "C-LEGACY-LABEL",
            "role": "co",
            "unit": "区财政局",
            "source_ref": "form:legacy-label",
            "quote": (
                "二、建议请文维同志牵头，区城管局杨曙光同志具体负责，会同区财政局、"
                "区住建局等部门及各街道办，扎实推进项目实施"
            ),
            "assignment_basis": "explicit_current_form_role",
            "assignment_scope": "current_document",
        }]
        result = augment_form_assignment_candidates(rows)
        pairs = {(row["role"], row["unit"]) for row in result["candidates"]}
        self.assertIn(("lead", "区城管局"), pairs)
        self.assertIn(("co", "各街道办"), pairs)

    def test_augmentation_recovers_concrete_unit_before_bounded_collective(self) -> None:
        rows = [{
            "candidate_id": "FORM-LEGACY-2",
            "case_id": "C-CONNECTOR",
            "role": "lead",
            "unit": "区住建局",
            "source_ref": "form:connector",
            "quote": "拟办意见：建议请区住建局牵头，会同区委政法委、区信访局以及各街道办落实工作",
        }]
        result = augment_form_assignment_candidates(rows)
        pairs = {(row["role"], row["unit"]) for row in result["candidates"]}
        self.assertTrue({
            ("co", "区委政法委"),
            ("co", "区信访局"),
            ("co", "各街道办"),
        }.issubset(pairs))

    def test_action_words_are_not_part_of_unit_surface(self) -> None:
        result = extract_form_assignment_candidates(
            "转办意见：转请区发改局牵头，会同市交通运输局福田局根据来文要求围绕所列方向推荐案例。",
            case_id="C-ACTION-BOUNDARY",
            source_ref="form:action-boundary",
        )
        self.assertIn(
            ("co", "市交通运输局福田局"),
            {(row["role"], row["unit"]) for row in result["candidates"]},
        )

    def test_trailing_collective_suffix_is_not_a_second_unit(self) -> None:
        result = extract_form_assignment_candidates(
            "拟办意见：建议请区发改局牵头，会同区法院等部门落实工作。",
            case_id="C-TRAILING-COLLECTIVE",
            source_ref="form:trailing-collective",
        )
        self.assertIn(
            ("co", "区法院"),
            {(row["role"], row["unit"]) for row in result["candidates"]},
        )
        self.assertNotIn(
            ("co", "区法院等部门"),
            {(row["role"], row["unit"]) for row in result["candidates"]},
        )

    def test_extracts_only_explicit_lead_and_co_phrases(self) -> None:
        result = extract_form_assignment_candidates(
            "转办意见：转请区科工信局牵头，会同区发改局，按照要求做好调研并反馈。妥否，请审签。",
            case_id="C-1",
            source_ref="form:1",
        )
        self.assertEqual(
            {(row["role"], row["unit"]) for row in result["candidates"]},
            {("lead", "区科工信局"), ("co", "区发改局")},
        )
        self.assertTrue(all(row["work_item_id"] is None for row in result["candidates"]))
        self.assertTrue(result["binding_required"])

    def test_requires_explicit_work_item_binding(self) -> None:
        result = extract_form_assignment_candidates(
            "转办意见：转请区科工信局牵头。",
            case_id="C-1",
            source_ref="form:1",
        )
        with self.assertRaises(AssignmentEventAdapterError):
            bind_form_assignment_candidates(result["candidates"], work_item_id="")

    def test_bound_events_are_accepted_by_data_plane_contract(self) -> None:
        result = extract_form_assignment_candidates(
            "转办意见：转请区科工信局牵头。",
            case_id="C-1",
            source_ref="form:1",
        )
        bound = bind_form_assignment_candidates(
            result["candidates"], work_item_id="WI-1"
        )
        self.assertEqual(bound["accepted_count"], 1)
        self.assertEqual(bound["events"][0]["source_type"], "current_document")
        self.assertEqual(bound["events"][0]["work_item_id"], "WI-1")

    def test_explicit_form_co_role_closes_without_inventing_action(self) -> None:
        parsed = extract_form_assignment_candidates(
            "转办意见：转请区科工信局牵头，会同区发改局，按照要求做好调研并反馈。",
            case_id="C-1",
            source_ref="form:1",
        )
        bound = bind_form_assignment_candidates(parsed["candidates"], work_item_id="WI-1")
        plane = build_responsibility_data_plane(
            {"work_items": [{"work_item_id": "WI-1", "actions": [{"text": "做好调研"}]}]},
            {"case_id": "C-1", "assignment_events": bound["events"]},
            [],
            {},
        )
        self.assertEqual(plane["closed_units_by_work_item"]["WI-1"]["lead_units"], ["区科工信局"])
        self.assertEqual(
            plane["closed_units_by_work_item"]["WI-1"]["co_units"],
            ["区发改局"],
        )
        self.assertEqual(plane["coverage"]["open_proof_count"], 0)

    def test_generic_co_event_still_requires_independent_contribution(self) -> None:
        plane = build_responsibility_data_plane(
            {"work_items": [{"work_item_id": "WI-1", "actions": [{"text": "做好调研"}]}]},
            {"case_id": "C-1", "assignment_events": [{
                "event_id": "E-CO-1",
                "case_id": "C-1",
                "work_item_id": "WI-1",
                "unit": "区发改局",
                "role": "co",
                "source_type": "current_assignment",
                "source_ref": "oa:1",
                "quote": "会同区发改局按要求办理",
            }]},
            [],
            {},
        )
        self.assertEqual(plane["closed_units_by_work_item"].get("WI-1", {}).get("co_units", []), [])
        self.assertEqual(plane["coverage"]["open_proof_count"], 1)

    def test_direct_co_action_and_deliverable_are_preserved(self) -> None:
        parsed = extract_form_assignment_candidates(
            "转办意见：转请区科工信局牵头，会同区发改局审核预算并出具审核意见。",
            case_id="C-1",
            source_ref="form:1",
        )
        co = next(row for row in parsed["candidates"] if row["role"] == "co")
        self.assertEqual(co["action"], "审核预算并出具审核意见")
        self.assertEqual(co["deliverable"], "出具审核意见")
        bound = bind_form_assignment_candidates(parsed["candidates"], work_item_id="WI-1")
        plane = build_responsibility_data_plane(
            {"work_items": [{"work_item_id": "WI-1", "actions": [{"text": "审核预算"}]}]},
            {"case_id": "C-1", "assignment_events": bound["events"]},
            [],
            {},
        )
        self.assertEqual(plane["closed_units_by_work_item"]["WI-1"]["co_units"], ["区发改局"])

    def test_no_role_phrase_is_a_diagnostic_not_an_answer(self) -> None:
        result = extract_form_assignment_candidates(
            "拟办意见：请各单位按要求报送材料。",
            case_id="C-1",
            source_ref="form:1",
        )
        self.assertEqual(result["candidates"], [])
        self.assertEqual(result["diagnostics"][0]["code"], "no_explicit_assignment_phrase")

    def test_plain_document_is_not_treated_as_a_handling_form(self) -> None:
        result = extract_form_assignment_candidates(
            "区住建局负责项目建设。",
            case_id="C-1",
            source_ref="doc:1",
        )
        self.assertEqual(result["candidates"], [])
        self.assertEqual(result["diagnostics"][0]["code"], "missing_form_instruction_label")

    def test_transfer_action_without_qian_tou_is_an_explicit_lead(self) -> None:
        result = extract_form_assignment_candidates(
            "转办意见：转请区商务局研提意见，并于5月21日前反馈市商务局。",
            case_id="C-3",
            source_ref="form:3",
        )
        self.assertEqual(
            [(row["role"], row["unit"], row.get("assignment_basis")) for row in result["candidates"]],
            [("lead", "区商务局", "explicit_transfer_action")],
        )

    def test_uses_instruction_label_not_approval_footer_and_drops_generic_groups(self) -> None:
        result = extract_form_assignment_candidates(
            "拟办意见/领导批示：背景材料。拟办意见：建议请区退役军人局刘庆元同志牵头，"
            "会同区委组织部、区国资局等相关部门做好安置工作。妥否，请审签。"
            "拟办意见：嵇昭宇同意。",
            case_id="C-2",
            source_ref="form:2",
        )
        self.assertEqual(
            {(row["role"], row["unit"]) for row in result["candidates"]},
            {
                ("lead", "区退役军人局"),
                ("co", "区委组织部"),
                ("co", "区国资局"),
            },
        )

    def test_generic_collective_is_preserved_only_in_explicit_form_repair(self) -> None:
        quote = "拟办意见：建议请区信访局牵头，会同各相关单位，结合实际做好答复。"
        conservative = extract_form_assignment_candidates(
            quote, case_id="C-GENERIC-FORM", source_ref="form:generic-form"
        )
        self.assertEqual(
            {(row["role"], row["unit"]) for row in conservative["candidates"]},
            {("lead", "区信访局")},
        )
        repaired = augment_form_assignment_candidates([{
            "candidate_id": "FORM-LEGACY-GENERIC",
            "case_id": "C-GENERIC-FORM",
            "role": "lead",
            "unit": "区信访局",
            "source_ref": "form:generic-form",
            "quote": quote,
        }])
        self.assertIn(
            ("co", "各相关单位"),
            {(row["role"], row["unit"]) for row in repaired["candidates"]},
        )

    def test_packet_binding_requires_single_exact_scope(self) -> None:
        parsed = extract_form_assignment_candidates(
            "转办意见：转请区科工信局牵头，会同区发改局，按算力摸底情况表要求反馈。",
            case_id="C-4",
            source_ref="form:4",
        )
        packet = {
            "document_title": "算力摸底调研",
            "work_items": [{
                "work_item_id": "WI-4",
                "obligation_text": "按算力摸底情况表要求反馈。",
                "evidence_refs": [{"quote": "按算力摸底情况表要求反馈。"}],
            }]
        }
        bound = bind_form_candidates_to_packet(parsed["candidates"], packet, case_id="C-4")
        self.assertEqual(bound["status"], "bound")
        self.assertEqual({event["work_item_id"] for event in bound["events"]}, {"WI-4"})

    def test_packet_binding_refuses_multiple_work_items(self) -> None:
        parsed = extract_form_assignment_candidates(
            "转办意见：转请区科工信局牵头。",
            case_id="C-5",
            source_ref="form:5",
        )
        packet = {
            "work_items": [
                {"work_item_id": "WI-1", "obligation_text": "算力摸底调研"},
                {"work_item_id": "WI-2", "obligation_text": "算力摸底调研"},
            ]
        }
        result = bind_form_candidates_to_packet(parsed["candidates"], packet, case_id="C-5")
        self.assertEqual(result["status"], "ambiguous_work_item_scope")
        self.assertEqual(result["events"], [])

    def test_runtime_can_bind_explicit_current_document_scope_to_each_item(self) -> None:
        parsed = extract_form_assignment_candidates(
            "转办意见：转请区科工信局牵头，会同区发改局，按要求反馈。",
            case_id="C-5-SCOPE",
            source_ref="form:5-scope",
        )
        packet = {
            "work_items": [
                {"work_item_id": "WI-1", "obligation_text": "事项一"},
                {"work_item_id": "WI-2", "obligation_text": "事项二"},
            ]
        }
        result = bind_form_candidates_to_packet(
            parsed["candidates"],
            packet,
            case_id="C-5-SCOPE",
            allow_case_scope=True,
        )
        self.assertEqual(result["status"], "bound_case_scope")
        self.assertEqual(result["scope_binding_mode"], "current_document_case_scope")
        self.assertEqual(
            {(event["work_item_id"], event["role"], event["unit"]) for event in result["events"]},
            {
                ("WI-1", "lead", "区科工信局"),
                ("WI-1", "co", "区发改局"),
                ("WI-2", "lead", "区科工信局"),
                ("WI-2", "co", "区发改局"),
            },
        )

    def test_case_scope_rejects_mixed_case_candidates(self) -> None:
        parsed = extract_form_assignment_candidates(
            "转办意见：转请区科工信局牵头。",
            case_id="C-5-SCOPE",
            source_ref="form:5-scope",
        )
        mixed = [
            *parsed["candidates"],
            {**parsed["candidates"][0], "candidate_id": "other-case", "case_id": "C-OTHER"},
        ]
        result = bind_form_candidates_to_packet(
            mixed,
            {"work_items": [{"work_item_id": "WI-1", "obligation_text": "事项一"},
                             {"work_item_id": "WI-2", "obligation_text": "事项二"}]},
            case_id="C-5-SCOPE",
            allow_case_scope=True,
        )
        self.assertEqual(result["status"], "ambiguous_work_item_scope")
        self.assertEqual(result["events"], [])

    def test_single_work_item_form_scope_allows_ocr_quote_mismatch(self) -> None:
        parsed = extract_form_assignment_candidates(
            "拟办意见：建议请区应急局牵头。",
            case_id="C-7",
            source_ref="form:7",
        )
        packet = {
            "document_title": "完全不同的版式标题",
            "work_items": [{
                "work_item_id": "WI-7",
                "obligation_text": "按清单逐项完成整改并报送情况",
            }],
        }
        result = bind_form_candidates_to_packet(parsed["candidates"], packet, case_id="C-7")
        self.assertEqual(result["status"], "bound")
        self.assertEqual(result["scope_binding_mode"], "single_work_item_form_scope")

    def test_closed_current_lead_supersedes_other_confirmed_lead(self) -> None:
        decision = {"decisions": [{
            "work_item_id": "WI-6",
            "role": "lead",
            "unit": "区发改局",
            "confirmation_status": "confirmed",
            "decision_source": "deterministic_function",
            "evidence_refs": [],
        }]}
        data_plane = build_responsibility_data_plane(
            {"work_items": [{"work_item_id": "WI-6", "obligation_text": "算力摸底调研"}]},
            {"case_id": "C-6", "assignment_events": [{
                "event_id": "FORM-6",
                "case_id": "C-6",
                "work_item_id": "WI-6",
                "unit": "区科工信局",
                "role": "lead",
                "source_type": "current_document",
                "source_ref": "form:6",
                "quote": "转办意见：算力摸底调研由区科工信局牵头",
                "locator": "chars:1-20",
            }]},
            [],
            decision,
        )
        projection = project_assignment_proofs_to_decision(
            decision,
            data_plane,
            {"work_items": [{"work_item_id": "WI-6", "obligation_text": "算力摸底调研"}]},
        )
        self.assertEqual(projection["status"], "applied")
        self.assertEqual(
            [(row["unit"], row["confirmation_status"]) for row in decision["decisions"]],
            [("区发改局", "suggested"), ("区科工信局", "confirmed")],
        )


if __name__ == "__main__":
    unittest.main()
