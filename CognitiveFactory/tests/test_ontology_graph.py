import unittest

from context_engine.core.contracts import Fact, Relation
from context_engine.core.provenance import Provenance, SourceKind
from context_engine.ontology.abox import ABoxGraph
from context_engine.ontology.tbox import retail_tbox


PROV = Provenance(
    "test-source", SourceKind.MANUAL_CARD, "2026-08-27T10:00:00+08:00"
)


class OntologyGraphTests(unittest.TestCase):
    def test_retail_tbox_accepts_customer_and_journey_relations(self) -> None:
        tbox = retail_tbox()
        customer = Fact("customer:zhao", "Customer", {}, PROV)
        journey = Fact("journey:j1", "Journey", {}, PROV)
        relation = Relation("r", "HAS_JOURNEY", customer.fact_id, journey.fact_id, PROV)
        self.assertTrue(tbox.validate_fact(customer))
        self.assertTrue(tbox.validate_relation(relation, customer, journey))

    def test_abox_rejects_unknown_relation_endpoint_type(self) -> None:
        graph = ABoxGraph(retail_tbox())
        graph.add_fact(Fact("customer:zhao", "Customer", {}, PROV))
        with self.assertRaises(ValueError):
            graph.add_relation(
                Relation("r", "HAS_JOURNEY", "customer:zhao", "unknown:x", PROV)
            )

    def test_snapshot_is_stable_and_contains_typed_rows(self) -> None:
        graph = ABoxGraph(retail_tbox())
        graph.add_fact(Fact("journey:j1", "Journey", {"status": "active"}, PROV))
        graph.add_fact(Fact("customer:zhao", "Customer", {"name": "赵先生"}, PROV))
        graph.add_relation(
            Relation("r", "HAS_JOURNEY", "customer:zhao", "journey:j1", PROV)
        )
        snapshot = graph.snapshot()
        self.assertEqual([row["id"] for row in snapshot["nodes"]], ["customer:zhao", "journey:j1"])
        self.assertEqual(snapshot["edges"][0]["relation_type"], "HAS_JOURNEY")


if __name__ == "__main__":
    unittest.main()
