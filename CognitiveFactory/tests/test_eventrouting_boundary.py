import unittest
from pathlib import Path

from examples.replay_retail_journey import build_sample_payload


class EventRoutingBoundaryTests(unittest.TestCase):
    def test_contextengine_does_not_load_eventrouting_domain_data(self) -> None:
        source = Path(__file__).parents[1] / "context_engine"
        forbidden = list(source.rglob("*拟办*")) + list(source.rglob("*routing_rule*"))
        self.assertEqual(forbidden, [])

    def test_sample_replay_has_all_four_source_kinds(self) -> None:
        payload = build_sample_payload()
        self.assertEqual(
            {row["provenance"]["source_kind"] for row in payload["facts"]},
            {"dialogue", "cdc", "business_pull", "manual_card"},
        )

    def test_sample_replay_contains_traceable_subgraph_and_context(self) -> None:
        payload = build_sample_payload()
        self.assertGreaterEqual(len(payload["subgraph"]["nodes"]), 3)
        self.assertTrue(payload["subgraph"]["trace"])
        self.assertEqual(set(payload["context"]), {"journey", "tool", "rule_policy", "workflow", "knowledge", "memory", "glossary", "response"})
        self.assertTrue(all(row["accepted"] for row in payload["transitions"]))


if __name__ == "__main__":
    unittest.main()
