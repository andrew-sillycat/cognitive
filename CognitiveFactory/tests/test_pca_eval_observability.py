from __future__ import annotations

import unittest

from eval.run_pca_eval import _source_observability, _source_observability_summary


class PCAEvalObservabilityTests(unittest.TestCase):
    def test_external_assignment_channel_is_ready(self) -> None:
        profile = _source_observability(
            {"routing_facts": {}},
            [{"event_id": "OA-1", "work_item_id": "WI-1"}],
        )
        self.assertEqual(profile["channel"], "external_assignment_events")
        self.assertTrue(profile["current_assignment_channel_ready"])

    def test_inline_matrix_is_not_current_assignment_proof(self) -> None:
        profile = _source_observability(
            {"routing_facts": {"inline_responsibility_rows": [{"row_id": "R-1"}]}},
            [],
        )
        self.assertEqual(profile["channel"], "inline_responsibility_matrix_only")
        self.assertFalse(profile["current_assignment_channel_ready"])
        self.assertFalse(profile["scoring_denominator_adjusted"])

    def test_summary_does_not_change_scoring_denominator(self) -> None:
        summary = _source_observability_summary([
            {
                "execution_ok": True,
                "source_observability": {
                    "channel": "none",
                    "current_assignment_channel_ready": False,
                },
            },
            {
                "execution_ok": True,
                "source_observability": {
                    "channel": "external_assignment_events",
                    "current_assignment_channel_ready": True,
                },
            },
        ])
        self.assertEqual(summary["completed_cases"], 2)
        self.assertEqual(summary["current_assignment_channel_ready_cases"], 1)
        self.assertFalse(summary["scoring_denominator_adjusted"])

    def test_primary_text_matrix_is_diagnostic_only(self) -> None:
        profile = _source_observability(
            {
                "routing_facts": {},
                "source_content": {
                    "primary_text": "1. 事项办理\n牵头单位：区民政局\n配合单位：区财政局"
                },
            },
            [],
        )
        self.assertEqual(profile["channel"], "inline_responsibility_matrix_only")
        self.assertEqual(profile["inline_responsibility_row_count"], 2)
        self.assertFalse(profile["current_assignment_channel_ready"])

    def test_form_routing_directive_is_ready_without_inventing_roles(self) -> None:
        profile = _source_observability({
            "source_content": {
                "official_form_assignment_source": {
                    "candidate_count": 0,
                    "explicit_routing_directive_count": 1,
                },
            },
            "routing_facts": {},
        })
        self.assertEqual(profile["channel"], "current_document_form_routing_directive")
        self.assertEqual(profile["current_document_form_routing_directive_count"], 1)
        self.assertTrue(profile["current_assignment_channel_ready"])


if __name__ == "__main__":
    unittest.main()
