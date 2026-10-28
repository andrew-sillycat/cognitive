import unittest

from context_engine import ContextEngine
from eval.simulation import SimulationCase, release_gate, run_context_simulation


class SimulationTests(unittest.TestCase):
    def setUp(self) -> None:
        self.engine = ContextEngine.from_pack("auto_retail")
        self.engine.ingest({
            "source_kind": "cdc",
            "source_id": "sim:journey",
            "observed_at": "2026-08-27T10:00:00+08:00",
            "entity_id": "journey:sim",
            "entity_type": "Journey",
            "attributes": {"journey_type": "retail_vehicle_purchase", "status": "active"},
        })

    def test_simulation_distinguishes_initial_and_unlocked_context(self) -> None:
        report = run_context_simulation(self.engine, [
            SimulationCase(
                "initial",
                "journey:sim",
                expected_included_blocks=("block:tool:need-capture", "block:glossary:retail", "block:response:brand"),
                expected_omitted_reasons=("condition_not_met",),
            ),
            SimulationCase(
                "compare",
                "journey:sim",
                runtime={"authenticated": True},
                observation={"topic": "competitor_compare"},
                disclosure_level=1,
                expected_included_blocks=("block:knowledge:competitor-compare", "block:workflow:competitor-compare", "block:policy:competitor-claim"),
            ),
        ])
        self.assertTrue(report["eligible"])
        self.assertEqual(report["passed"], 2)
        self.assertTrue(release_gate(report)["eligible"])


if __name__ == "__main__":
    unittest.main()
