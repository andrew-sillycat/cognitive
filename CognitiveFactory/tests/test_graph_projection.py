import unittest

from context_engine.core.contracts import Fact, Relation
from context_engine.core.provenance import Provenance, SourceKind
from context_engine.graph.projector import GraphProjector, gate_evidence
from context_engine.graph.subgraph import query_subgraph
from context_engine.ontology.abox import ABoxGraph
from context_engine.ontology.tbox import retail_tbox


PROV = Provenance("dialogue-001", SourceKind.DIALOGUE, "2026-08-27T10:00:00+08:00", quote="关注智能化")


class GraphProjectionTests(unittest.TestCase):
    def setUp(self) -> None:
        self.graph = ABoxGraph(retail_tbox())
        self.graph.add_fact(Fact("journey:j1", "Journey", {}, PROV))
        self.graph.add_fact(Fact("event:e1", "Event", {"event_type": "need"}, PROV))
        self.graph.add_fact(Fact("intent:smart", "Intent", {"name": "关注智能化"}, PROV))

    def test_candidate_without_source_evidence_is_quarantined(self) -> None:
        self.assertEqual(
            gate_evidence({"source_tiers": [], "include_rules": [], "evidence_quotes": []}),
            "review_only",
        )

    def test_projector_keeps_provenance_and_relation(self) -> None:
        projector = GraphProjector(self.graph)
        projector.project_relation(Relation("r1", "HAS_EVENT", "journey:j1", "event:e1", PROV))
        projector.project_relation(Relation("r2", "EXPRESSES_INTENT", "event:e1", "intent:smart", PROV))
        self.assertEqual(len(self.graph.relations), 2)
        self.assertEqual(self.graph.get_relation("r1").provenance.source_id, "dialogue-001")

    def test_query_subgraph_is_bounded_and_has_trace(self) -> None:
        projector = GraphProjector(self.graph)
        projector.project_relation(Relation("r1", "HAS_EVENT", "journey:j1", "event:e1", PROV))
        projector.project_relation(Relation("r2", "EXPRESSES_INTENT", "event:e1", "intent:smart", PROV))
        result = query_subgraph(
            self.graph,
            ["journey:j1"],
            hops=2,
            allowed_relations={"HAS_EVENT", "EXPRESSES_INTENT"},
        )
        self.assertTrue(all(edge["relation_type"] in {"HAS_EVENT", "EXPRESSES_INTENT"} for edge in result["edges"]))
        self.assertEqual(result["trace"][0]["seed"], "journey:j1")
        self.assertEqual({node["id"] for node in result["nodes"]}, {"journey:j1", "event:e1", "intent:smart"})

    def test_query_rejects_more_than_two_hops(self) -> None:
        with self.assertRaises(ValueError):
            query_subgraph(self.graph, ["journey:j1"], hops=3)


if __name__ == "__main__":
    unittest.main()
