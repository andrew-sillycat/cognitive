from __future__ import annotations

import json
import sys
from pathlib import Path
import unittest


ROOT = Path(__file__).resolve().parents[1]
SCRIPTS = ROOT / "pca_runtime" / "scripts"
if str(SCRIPTS) not in sys.path:
    sys.path.insert(0, str(SCRIPTS))

import routing_runtime  # noqa: E402


class _Delegate:
    settings = {"primary_model": "test"}
    usage = {}

    def __init__(self) -> None:
        self.stages: list[str] = []

    def call_json(self, **kwargs):
        self.stages.append(str(kwargs.get("stage") or ""))
        return {"delegated": True}


class EmptyLeadCoRetryTests(unittest.TestCase):
    def test_replay_selects_only_existing_work_item_candidate(self) -> None:
        delegate = _Delegate()
        client = routing_runtime._LeadReplayClient(
            delegate,
            {("WI-1", "甲")},
        )
        payload = client.call_json(
            system="",
            user=json.dumps({
                "候选": [
                    ["L001", "WI-1", "甲", True],
                    ["L002", "WI-1", "乙", True],
                    ["L003", "WI-2", "甲", True],
                    ["L004", "WI-1", "甲", False],
                ],
            }, ensure_ascii=False),
            stage="adjudicate_lead",
        )
        self.assertEqual(payload["status"], "confirmed")
        self.assertEqual(payload["decisions"][0][0], "L001")
        self.assertEqual(len(payload["decisions"]), 1)
        self.assertEqual(delegate.stages, [])

    def test_non_lead_stage_is_delegated_to_real_model(self) -> None:
        delegate = _Delegate()
        client = routing_runtime._LeadReplayClient(delegate, {( "WI-1", "甲")})
        result = client.call_json(
            system="",
            user="{}",
            stage="adjudicate_co",
        )
        self.assertEqual(result, {"delegated": True})
        self.assertEqual(delegate.stages, ["adjudicate_co"])


if __name__ == "__main__":
    unittest.main()
