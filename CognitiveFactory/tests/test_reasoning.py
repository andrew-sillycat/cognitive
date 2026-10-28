import unittest

from context_engine.core.contracts import Fact
from context_engine.core.provenance import Provenance, SourceKind
from context_engine.ontology.abox import ABoxGraph
from context_engine.ontology.tbox import retail_tbox
from context_engine.reasoning.relation_rules import RelationRule, RelationRuleEngine
from context_engine.reasoning.type_closure import TypeClosure


PROV = Provenance("test-rule", SourceKind.BUSINESS_PULL, "2026-08-27T10:00:00+08:00")


class ReasoningTests(unittest.TestCase):
    def test_type_closure_keeps_domain_specific_classes_under_common_parent(self) -> None:
        closure = TypeClosure(retail_tbox())
        self.assertTrue(closure.is_instance_of("Event", "JourneyNode"))
        self.assertTrue(closure.is_instance_of("Customer", "BusinessObject"))

    def test_relation_rule_derives_candidate_relation_without_scores(self) -> None:
        tbox = retail_tbox()
        graph = ABoxGraph(tbox)
        graph.add_fact(Fact("customer:zhao", "Customer", {"segment": "家庭增购"}, PROV))
        graph.add_fact(Fact("cohort:family", "Cohort", {"name": "家庭增购"}, PROV))
        rules = RelationRuleEngine(tbox, [
            RelationRule(
                "AR-COHORT-001",
                "segment maps to cohort",
                "HAS_COHORT",
                "Customer",
                "Cohort",
                {"segment": "家庭增购"},
            )
        ])
        derived = rules.derive(graph, PROV)
        self.assertEqual(len(derived), 1)
        self.assertEqual(derived[0].status, "candidate")
        self.assertEqual(derived[0].attributes["rule_id"], "AR-COHORT-001")


if __name__ == "__main__":
    unittest.main()
