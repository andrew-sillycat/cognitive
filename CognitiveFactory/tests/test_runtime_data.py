import json
from pathlib import Path
import unittest

from context_engine.journey.model import JourneyTemplate
from context_engine.ontology.tbox import retail_tbox


DATA_DIR = Path(__file__).parents[1] / "runtime" / "data"


class RuntimeDataTests(unittest.TestCase):
    def test_eventrouting_style_runtime_layout_exists(self) -> None:
        for relative in (
            "ontology/classes.json",
            "ontology/relations.json",
            "ontology/journey_templates.json",
            "knowledge/context_types.json",
            "config/runtime.json",
            "source/source_registry.json",
        ):
            self.assertTrue((DATA_DIR / relative).is_file(), relative)

    def test_tbox_can_be_loaded_from_ontology_data(self) -> None:
        tbox = retail_tbox(DATA_DIR)
        self.assertIn("Customer", tbox.classes)
        self.assertIn("HAS_JOURNEY", tbox.relations)
        self.assertIn("name", tbox.classes["Customer"].attributes)

    def test_journey_template_is_loaded_from_ontology_data(self) -> None:
        template = JourneyTemplate.default_retail_purchase()
        self.assertEqual(template.journey_type, "retail_vehicle_purchase")
        self.assertEqual(template.stages[0].name, "需求了解")
        self.assertEqual(template.steps[-1].step_id, "step:decision")

    def test_runtime_config_declares_limits_and_sources(self) -> None:
        runtime = json.loads((DATA_DIR / "config/runtime.json").read_text(encoding="utf-8"))
        self.assertEqual(runtime["limits"]["max_subgraph_hops"], 2)
        self.assertEqual(set(runtime["source_kinds"]), {"cdc", "business_pull", "dialogue", "manual_card"})


if __name__ == "__main__":
    unittest.main()
