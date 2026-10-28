from __future__ import annotations

import json
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest


ROOT = Path(__file__).resolve().parents[1]


class PCAABCompareTests(unittest.TestCase):
    def test_responsibility_event_effect_counts_as_ab_change(self) -> None:
        base = {
            "engine": {
                "artifact_id": "artifact:pca:1",
                "artifact_digest": "digest",
                "runtime_bundle_sha256": "runtime",
            },
            "dataset": {"content_digest": "dataset"},
            "model": {"provider": "test", "model": "stub", "co_model": "stub"},
            "results": [{
                "case_id": "C-1",
                "score_status": "provisional_scored",
                "business_exact": True,
                "runtime_metrics": {
                    "procedure_qualified_work_items": 0,
                    "responsibility_data_plane_assignment_event_count": 0,
                    "total_tokens": 10,
                },
            }],
        }
        variant = json.loads(json.dumps(base))
        variant["results"][0]["runtime_metrics"]["responsibility_data_plane_assignment_event_count"] = 1
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            control = root / "control.json"
            candidate = root / "variant.json"
            output = root / "ab.json"
            control.write_text(json.dumps(base), encoding="utf-8")
            candidate.write_text(json.dumps(variant), encoding="utf-8")
            completed = subprocess.run(
                [sys.executable, str(ROOT / "eval" / "compare_pca_procedure_ab.py"),
                 "--control", str(control), "--variant", str(candidate), "--out", str(output)],
                cwd=ROOT,
                capture_output=True,
                text=True,
            )
            self.assertEqual(completed.returncode, 0, completed.stdout + completed.stderr)
            report = json.loads(output.read_text(encoding="utf-8"))
            self.assertTrue(report["replacement_gate"]["effect_observed"])
            self.assertEqual(
                report["metrics"]["responsibility_data_plane_assignment_event_count"]["delta_avg"],
                1.0,
            )


if __name__ == "__main__":
    unittest.main()
