import unittest

from context_engine.context.assembler import ContextAssembler
from context_engine.core.contracts import Fact, Relation
from context_engine.core.provenance import Provenance, SourceKind
from context_engine.journey.model import JourneyTemplate
from context_engine.journey.state import JourneyStateMachine
from context_engine.ontology.abox import ABoxGraph
from context_engine.ontology.tbox import retail_tbox


PROV = Provenance("manual-001", SourceKind.MANUAL_CARD, "2026-08-27T10:00:00+08:00")


class JourneyContextTests(unittest.TestCase):
    def setUp(self) -> None:
        self.template = JourneyTemplate.default_retail_purchase()
        self.machine = JourneyStateMachine(self.template)
        self.graph = ABoxGraph(retail_tbox())
        self.graph.add_fact(Fact("journey:j1", "Journey", {"status": "active"}, PROV))
        self.graph.add_fact(Fact("resource:r1", "ContextResource", {"context_type": "knowledge", "title": "产品知识", "content": "三排空间", "status": "approved"}, PROV))
        self.graph.add_relation(Relation("r1", "SUPPLIES_CONTEXT", "journey:j1", "resource:r1", PROV))

    def test_journey_rejects_invalid_step_jump(self) -> None:
        result = self.machine.apply("journey:j1", "event:visit", "step:deal")
        self.assertFalse(result.accepted)
        self.assertIn("not_allowed", result.reason)

    def test_journey_accepts_next_step_and_remembers_state(self) -> None:
        result = self.machine.apply("journey:j1", "event:need", "step:need_capture")
        self.assertTrue(result.accepted)
        self.assertEqual(result.from_step, "step:entry")
        self.assertEqual(self.machine.current_step("journey:j1"), "step:need_capture")

    def test_context_assembler_returns_eight_context_types(self) -> None:
        bundle = ContextAssembler(self.graph).assemble("journey:j1")
        self.assertEqual(
            set(bundle),
            {"journey", "tool", "rule_policy", "workflow", "knowledge", "memory", "glossary", "response"},
        )
        self.assertEqual(bundle["knowledge"][0]["attributes"]["title"], "产品知识")


if __name__ == "__main__":
    unittest.main()
