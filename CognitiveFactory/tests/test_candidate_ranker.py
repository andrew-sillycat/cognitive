from __future__ import annotations

import sys
from pathlib import Path
import unittest


ROOT = Path(__file__).resolve().parents[1]
SCRIPTS = ROOT / "pca_runtime" / "scripts"
if str(SCRIPTS) not in sys.path:
    sys.path.insert(0, str(SCRIPTS))

from candidate_ranker import rank_candidate_rows  # noqa: E402


class CandidateRankerTests(unittest.TestCase):
    def test_rrf_and_evidence_order_is_deterministic_and_training_free(self) -> None:
        rows = [
            {
                "unit": "弱相关单位",
                "evidence_grade": "E3",
                "recall_paths": ["responsibility_fts"],
                "graph_rag_evidence": [{
                    "channel": "responsibility_fts",
                    "rank": 1.0,
                }],
                "retrieval_only": True,
                "eligible_for_lead_adjudication": False,
                "eligible_for_co_adjudication": False,
            },
            {
                "unit": "当前责任单位",
                "evidence_grade": "E1",
                "recall_paths": ["graph_exact", "e1_explicit"],
                "graph_rag_evidence": [{
                    "channel": "graph_exact",
                    "rank": 1.0,
                }],
                "当前责任明示": True,
                "当前对象闭合": True,
                "evidence_refs": [{"locator": "正文:1-8", "quote": "负责办理"}],
                "eligible_for_lead_adjudication": True,
                "eligible_for_co_adjudication": False,
            },
        ]
        ranked, receipt = rank_candidate_rows(rows, role="lead")

        self.assertEqual([row["unit"] for row in ranked], ["当前责任单位", "弱相关单位"])
        self.assertEqual(receipt["mode"], "rrf_evidence")
        self.assertFalse(receipt["training_required"])
        self.assertTrue(all(0.0 <= row["candidate_ranking"]["score"] <= 1.0 for row in ranked))
        self.assertTrue(ranked[0]["candidate_ranking"]["ranking_only"])
        self.assertTrue(ranked[0]["eligible_for_lead_adjudication"])
        self.assertFalse(ranked[1]["eligible_for_lead_adjudication"])

    def test_missing_receipts_use_recall_paths_and_ties_are_stable(self) -> None:
        rows = [
            {
                "unit": "乙单位",
                "evidence_grade": "E2",
                "recall_paths": ["vector"],
            },
            {
                "unit": "甲单位",
                "evidence_grade": "E2",
                "recall_paths": ["vector"],
            },
        ]
        ranked, _ = rank_candidate_rows(rows)
        # Ordering is canonicalized from the unit key, not inherited from the
        # caller's list order.  Do not encode a locale-specific pinyin order.
        reversed_ranked, _ = rank_candidate_rows(list(reversed(rows)))
        self.assertEqual(
            [row["unit"] for row in ranked],
            [row["unit"] for row in reversed_ranked],
        )
        self.assertEqual(ranked[0]["candidate_ranking"]["channel_ranks"]["vector"], 1)
        self.assertEqual(ranked[1]["candidate_ranking"]["channel_ranks"]["vector"], 2)

    def test_invalid_parameters_are_rejected(self) -> None:
        with self.assertRaises(ValueError):
            rank_candidate_rows([], role="invalid")
        with self.assertRaises(ValueError):
            rank_candidate_rows([], rrf_k=0)

    def test_source_candidate_scope_is_co_only(self) -> None:
        row = {
            "unit": "源文协办单位",
            "evidence_grade": "E1",
            "structured_assignment_scopes": ["current_source_candidate"],
            "recall_paths": ["attachment_current_input"],
        }
        co_ranked, _ = rank_candidate_rows([dict(row)], role="co")
        lead_ranked, _ = rank_candidate_rows([dict(row)], role="lead")
        self.assertEqual(
            co_ranked[0]["candidate_ranking"]["evidence_components"]["current_scope"],
            1.0,
        )
        self.assertEqual(
            lead_ranked[0]["candidate_ranking"]["evidence_components"]["current_scope"],
            0.0,
        )


if __name__ == "__main__":
    unittest.main()
