import unittest
import json
from pathlib import Path
from tempfile import TemporaryDirectory

from context_engine.ingestion.base import SourceProjection
from context_engine.packs.loader import load_industry_pack
from context_engine.runtime.service import ContextEngine


class GenericEngineTests(unittest.TestCase):
    def test_auto_retail_is_a_pack_not_a_runtime_class(self) -> None:
        pack = load_industry_pack("auto_retail")
        self.assertEqual(pack.pack_id, "auto_retail")
        self.assertIn("Customer", pack.tbox.classes)
        self.assertEqual(pack.journey_templates[0].journey_type, "retail_vehicle_purchase")
        self.assertIn("dialogue", pack.mappings)

    def test_engine_ingests_standard_source_record_and_analyzes_journey(self) -> None:
        engine = ContextEngine.from_pack("auto_retail")
        engine.ingest({
            "source_kind": "cdc",
            "source_id": "crm:customer:c2",
            "observed_at": "2026-08-27T10:00:00+08:00",
            "entity_id": "journey:j2",
            "entity_type": "Journey",
            "attributes": {"journey_type": "retail_vehicle_purchase", "status": "active"},
        })
        engine.ingest({
            "source_kind": "cdc",
            "source_id": "crm:customer:c2",
            "observed_at": "2026-08-27T10:00:01+08:00",
            "entity_id": "customer:c2",
            "entity_type": "Customer",
            "attributes": {"name": "李先生"},
            "relations": [{"relation_type": "HAS_JOURNEY", "target_id": "journey:j2"}],
        })
        analysis = engine.analyze("journey:j2")
        self.assertEqual(analysis["current_step"], "step:entry")
        self.assertIn("context", analysis)
        self.assertIn("subgraph", analysis)

    def test_source_projection_is_a_stable_adapter_boundary(self) -> None:
        projection = SourceProjection(facts=(), relations=())
        self.assertEqual(projection.facts, ())
        self.assertEqual(projection.relations, ())

    def test_loader_accepts_a_new_industry_without_engine_code(self) -> None:
        with TemporaryDirectory() as temp:
            root = Path(temp) / "data"
            pack_dir = root / "industries" / "insurance"
            ontology = pack_dir / "ontology"
            ontology.mkdir(parents=True)
            (pack_dir / "pack.json").write_text(json.dumps({
                "schema_version": "contextengine-industry-pack/1.0",
                "pack_id": "insurance",
                "label": "保险",
                "revision": "test-1",
                "tbox_dir": "ontology",
                "journey_templates": "ontology/journey_templates.json",
                "knowledge_files": [],
                "mapping_files": []
            }), encoding="utf-8")
            (ontology / "schema.json").write_text(json.dumps({"status": "authoritative", "revision": "test-1"}), encoding="utf-8")
            (ontology / "classes.json").write_text(json.dumps({"classes": [
                {"id": "BusinessObject", "attributes": []},
                {"id": "JourneyNode", "parent": "BusinessObject", "attributes": []},
                {"id": "Journey", "parent": "JourneyNode", "attributes": []},
                {"id": "Stage", "parent": "JourneyNode", "attributes": []},
                {"id": "Step", "parent": "JourneyNode", "attributes": []},
                {"id": "Event", "parent": "JourneyNode", "attributes": []}
            ]}), encoding="utf-8")
            (ontology / "relations.json").write_text(json.dumps({"relations": [
                {"id": "HAS_STAGE", "domain": "Journey", "range": "Stage"}
            ]}), encoding="utf-8")
            (ontology / "journey_templates.json").write_text(json.dumps({"templates": [{
                "journey_type": "insurance_claim",
                "stages": [{"stage_code": "report", "name": "报案", "sequence": 1, "steps": [
                    {"step_id": "step:report", "name": "提交报案", "sequence": 1, "next_steps": []}
                ]}]
            }]}), encoding="utf-8")
            pack = load_industry_pack("insurance", data_root=root)
            self.assertEqual(pack.journey_templates[0].journey_type, "insurance_claim")


if __name__ == "__main__":
    unittest.main()
