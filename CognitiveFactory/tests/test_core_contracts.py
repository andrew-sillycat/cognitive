import unittest

from context_engine.core.contracts import Fact, Relation, SourceKind
from context_engine.core.provenance import Provenance


class CoreContractsTests(unittest.TestCase):
    def setUp(self) -> None:
        self.prov = Provenance(
            "dialogue-001",
            SourceKind.DIALOGUE,
            "2026-08-27T10:00:00+08:00",
            locator="turn:3",
            quote="关注三排空间",
        )

    def test_fact_and_relation_keep_source_evidence(self) -> None:
        fact = Fact("customer:zhao", "Customer", {"name": "赵先生"}, self.prov)
        relation = Relation(
            "r1", "HAS_NEED", "customer:zhao", "need:third_row", self.prov
        )
        self.assertEqual(fact.to_dict()["provenance"]["source_id"], "dialogue-001")
        self.assertEqual(relation.to_dict()["provenance"]["quote"], "关注三排空间")

    def test_source_kind_is_closed_set(self) -> None:
        self.assertEqual(SourceKind.MANUAL_CARD.value, "manual_card")

    def test_invalid_confidence_and_blank_ids_are_rejected(self) -> None:
        with self.assertRaises(ValueError):
            Provenance("", SourceKind.DIALOGUE, "2026-08-27T10:00:00+08:00")
        with self.assertRaises(ValueError):
            Provenance(
                "dialogue-001",
                SourceKind.DIALOGUE,
                "2026-08-27T10:00:00+08:00",
                confidence=1.2,
            )


if __name__ == "__main__":
    unittest.main()
