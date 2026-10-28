from __future__ import annotations

import sys
import unittest
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]
SCRIPTS = ROOT / "pca_runtime" / "scripts"
if str(SCRIPTS) not in sys.path:
    sys.path.insert(0, str(SCRIPTS))

from eligibility_policy import evaluate_role_eligibility  # noqa: E402
from responsibility_ledger import DiscriminationRules  # noqa: E402


class SourceSideScopeTests(unittest.TestCase):
    def setUp(self) -> None:
        self.rules = DiscriminationRules.load(
            ROOT / "pca_runtime" / "data" / "knowledge"
        )

    def _row(self) -> dict:
        return {
            "是否有效": True,
            "evidence_grade": "E1",
            "responsibility_relation": "独立执行",
            "permission_natures": ["独立执行"],
            "role_eligibility": ["主办", "协办"],
            "recall_paths": ["attachment_current_input"],
            "evidence_refs": [{"locator": "正文:1-10", "quote": "负责整改"}],
            "action_matched": True,
            "structured_source_facts": [{
                "scope": "current_source_candidate",
                "relation": "co",
                "grade": "E1",
                "status": "approved",
            }],
        }

    def test_current_source_candidate_enters_co_but_not_lead(self) -> None:
        row = self._row()
        co_path = {**row, "role_eligibility": ["协办"]}
        lead_path = {**row, "role_eligibility": ["主办", "协办"]}
        co = evaluate_role_eligibility(
            row, co_path, self.rules.gate("协办"), role="co"
        )
        lead = evaluate_role_eligibility(
            row, lead_path, self.rules.gate("主办"), role="lead"
        )
        self.assertTrue(co["eligible"], co)
        self.assertIn("当前结构化责任事实", co["basis"])
        self.assertFalse(lead["eligible"], lead)

    def test_structured_co_relation_overrides_flattened_legacy_relation(self) -> None:
        row = self._row()
        row["responsibility_relation"] = "核心动作"
        row["permission_natures"] = ["核心动作"]
        row["role_eligibility"] = ["协办"]
        result = evaluate_role_eligibility(
            row, row, self.rules.gate("协办"), role="co"
        )
        self.assertTrue(result["eligible"], result)
        self.assertIn("当前结构化责任事实", result["basis"])


if __name__ == "__main__":
    unittest.main()
