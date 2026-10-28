from __future__ import annotations

import unittest

from eval.run_pca_eval import (
    _accuracy_gate,
    _authority_input_gate,
    _candidate_recall_diagnostics,
    _official_accuracy_gate,
    _source_observability,
    _stage_recall_summary,
    _suite_scope_gate,
)
from eval.merge_pca_eval_reports import (
    _accuracy_gate as _merged_accuracy_gate,
    _engine_identity,
)
from eval.publish_pca_release import _release_gate_failures
from eval.check_pca_suites import check_suite
from pathlib import Path


class PCAEvaluationGateTests(unittest.TestCase):
    def test_candidate_recall_diagnostics_reads_ledger_unit_without_exposing_names(self) -> None:
        class Store:
            @staticmethod
            def canonical_unit(value):
                return value

        result = _candidate_recall_diagnostics(
            {
                "model_result": {
                    "responsibility_ledgers": [{
                        "rows": [{
                            "unit": "协办甲",
                            "eligible_for_lead_adjudication": False,
                            "eligible_for_co_adjudication": True,
                        }],
                    }],
                },
                "prediction": {"lead_units": [], "co_units": []},
            },
            store=Store(),
            expected_lead=[],
            expected_co=["协办甲"],
        )
        self.assertEqual(result["co"]["candidate"]["matched_count"], 1)
        self.assertEqual(result["co"]["eligible"]["matched_count"], 1)
        self.assertEqual(result["co"]["final"]["matched_count"], 0)
        self.assertEqual(
            result["co"]["loss_reasons"]["final_drop_after_eligibility_unit_count"],
            1,
        )
        self.assertNotIn("协办甲", str(result))

    def test_accuracy_gate_requires_whole_suite_business_exact(self) -> None:
        rows = [
            {"score_status": "provisional_scored", "lead_exact": True, "co_exact": True, "business_exact": True},
            {"score_status": "provisional_scored", "lead_exact": True, "co_exact": False, "business_exact": False},
        ]
        result = _accuracy_gate(rows, 0.90)
        self.assertEqual(result["denominator"], 2)
        self.assertEqual(result["business_exact_rate"], 0.5)
        self.assertFalse(result["passed"])

    def test_accuracy_gate_does_not_count_execution_errors(self) -> None:
        rows = [
            {"score_status": "provisional_scored", "lead_exact": True, "co_exact": True, "business_exact": True},
            {"execution_ok": False, "score_status": "execution_error"},
        ]
        result = _accuracy_gate(rows, 0.90)
        self.assertEqual(result["denominator"], 1)
        self.assertTrue(result["passed"])

    def test_authority_input_gate_blocks_missing_current_source(self) -> None:
        result = _authority_input_gate([
            {
                "execution_ok": True,
                "source_observability": {
                    "current_assignment_channel_ready": True,
                },
            },
            {
                "execution_ok": True,
                "source_observability": {
                    "current_assignment_channel_ready": False,
                },
            },
        ])
        self.assertEqual(result["denominator"], 2)
        self.assertEqual(result["ready_cases"], 1)
        self.assertFalse(result["passed"])

    def test_partial_suite_cannot_pass_scope_gate(self) -> None:
        partial = _suite_scope_gate(
            expected_cases=102,
            selected_cases=3,
            case_filters=["case-1"],
            offset=0,
            limit=3,
        )
        self.assertFalse(partial["passed"])
        full = _suite_scope_gate(
            expected_cases=102,
            selected_cases=102,
            case_filters=[],
            offset=0,
            limit=None,
        )
        self.assertTrue(full["passed"])

    def test_production_requires_official_labels(self) -> None:
        provisional = _official_accuracy_gate(
            {"denominator": 10, "official_denominator": 0, "passed": True},
            environment="production",
        )
        self.assertFalse(provisional["passed"])
        staging = _official_accuracy_gate(
            {"denominator": 10, "official_denominator": 0, "passed": True},
            environment="staging",
        )
        self.assertTrue(staging["passed"])

    def test_release_script_cannot_bypass_scope_or_authority_gates(self) -> None:
        summary = {
            "evaluation_gate": True,
            "accuracy_gate": {"passed": True},
            "authority_input_gate": {"passed": False},
            "suite_scope_gate": {"passed": False},
            "official_accuracy_gate": {"passed": False},
        }
        failures = _release_gate_failures(summary, environment="staging")
        self.assertEqual(
            failures,
            ("authority_input_gate_failed", "suite_scope_gate_failed"),
        )
        production_failures = _release_gate_failures(summary, environment="production")
        self.assertIn("official_accuracy_gate_failed", production_failures)

    def test_merged_accuracy_gate_cannot_pass_on_execution_only(self) -> None:
        rows = [
            {"score_status": "provisional_scored", "lead_exact": True, "co_exact": False, "business_exact": False},
        ]
        result = _merged_accuracy_gate(rows, 0.90)
        self.assertEqual(result["denominator"], 1)
        self.assertFalse(result["passed"])

    def test_stage_recall_summary_separates_recall_eligibility_and_final(self) -> None:
        rows = [{
            "score_status": "provisional_scored",
            "stage_recall": {
                "lead": {
                    "candidate": {"expected_count": 1, "matched_count": 1, "complete": True},
                    "eligible": {"expected_count": 1, "matched_count": 1, "complete": True},
                    "final": {"expected_count": 1, "matched_count": 1, "complete": True},
                },
                "co": {
                    "candidate": {"expected_count": 2, "matched_count": 2, "complete": True},
                    "eligible": {"expected_count": 2, "matched_count": 1, "complete": False},
                    "final": {"expected_count": 2, "matched_count": 0, "complete": False},
                },
            },
        }]
        summary = _stage_recall_summary(rows)
        self.assertEqual(summary["co"]["candidate"]["micro_recall"], 1.0)
        self.assertEqual(summary["co"]["eligible"]["micro_recall"], 0.5)
        self.assertEqual(summary["co"]["final"]["micro_recall"], 0.0)

    def test_shard_identity_includes_runtime_and_ab_modes(self) -> None:
        report = {
            "engine": {
                "artifact_id": "artifact:pca:1",
                "artifact_digest": "digest",
                "runtime_bundle_sha256": "runtime",
            },
            "model": {"provider": "test", "model": "stub", "co_model": "stub"},
            "experiment": {
                "candidate_ranking_mode": "rrf_evidence",
                "procedure_qualifier_mode": "shadow",
                "source_side_candidate_mode": "shadow",
                "responsibility_data_plane_mode": "shadow",
                "model_call_snapshot_mode": "reuse_or_create",
                "model_call_snapshot_dir": "/tmp/model-calls",
            },
        }
        identity = _engine_identity(report)
        self.assertEqual(identity["artifact_digest"], "digest")
        self.assertEqual(identity["source_side_candidate_mode"], "shadow")
        self.assertEqual(identity["responsibility_data_plane_mode"], "shadow")
        self.assertEqual(identity["model_call_snapshot_mode"], "reuse_or_create")

    def test_dataset_completeness_does_not_imply_current_assignment_readiness(self) -> None:
        report = check_suite(
            "102",
            Path("/Users/andredw/workspace/EventRouting/eval/benchmark_cases"),
        )
        self.assertTrue(report["valid"])
        self.assertEqual(report["assignment_event_cases"], 0)
        self.assertEqual(report["official_gold_cases"], 0)
        self.assertEqual(report["reference_quality"]["status"], "provisional_only")
        # Current source instructions are an equivalent input channel for
        # diagnostics, but they do not change the separate OA event count.
        self.assertEqual(report["equivalent_current_authority_cases"], 69)
        self.assertEqual(report["effective_current_authority_cases"], 69)
        self.assertFalse(report["production_readiness"]["ninety_percent_gate_ready"])
        self.assertEqual(
            report["production_readiness"]["status"],
            "blocked_missing_current_assignment_channel",
        )

    def test_external_assignment_index_is_counted_without_loading_gold(self) -> None:
        root = Path("/Users/andredw/workspace/EventRouting/eval/benchmark_cases")
        case_id = sorted((root / "source_cases").glob("*.source.json"))[0].name.removesuffix(".source.json")
        report = check_suite(
            "102",
            root,
            assignment_event_index={
                "cases": {
                    case_id: [{
                        "event_id": "OA-1",
                        "case_id": case_id,
                        "unit": "区住建局",
                        "role": "lead",
                    }],
                },
                "unscoped_events": [],
                "diagnostics": [],
            },
        )
        self.assertEqual(report["external_assignment_event_cases"], 1)
        self.assertEqual(report["effective_assignment_event_cases"], 1)
        self.assertEqual(report["external_assignment_event_count"], 1)
        self.assertFalse(report["production_readiness"]["ninety_percent_gate_ready"])

    def test_current_source_role_is_observable_without_becoming_gold(self) -> None:
        quote = "区财政局负责组织实施本区绩效评价。"
        result = _source_observability({
            "source_content": {"primary_text": quote},
            "routing_facts": {"source_obligations": [{
                "applicability_scope": "current_office_routing",
                "subject": "区财政局",
                "quote": quote,
            }]},
        })
        self.assertEqual(result["channel"], "current_source_role")
        self.assertEqual(result["current_source_role_count"], 1)
        self.assertTrue(result["current_assignment_channel_ready"])
        self.assertFalse(result["scoring_denominator_adjusted"])


if __name__ == "__main__":
    unittest.main()
