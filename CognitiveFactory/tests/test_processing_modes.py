from __future__ import annotations

import sys
import unittest
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]
SCRIPTS = ROOT / "pca_runtime" / "scripts"
if str(SCRIPTS) not in sys.path:
    sys.path.insert(0, str(SCRIPTS))

from knowledge_gateway import KnowledgeSpace, compile_extraction_slice  # noqa: E402


class ProcessingModeTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls) -> None:
        cls.space = KnowledgeSpace(
            ROOT / "pca_runtime" / "data" / "knowledge",
            graph_rag_mode="off",
        )

    def test_exactly_eight_modes_are_the_only_governed_model(self) -> None:
        modes = self.space.processing_rules["processing_modes"]
        self.assertEqual(
            {row["id"] for row in modes},
            {
                "circulation",
                "consultation",
                "deployment",
                "collect_report",
                "review_decision",
                "coordinate_response",
                "inspect_rectify",
                "formal_response",
            },
        )
        self.assertNotIn("document_scene_detection", self.space.processing_rules)
        self.assertNotIn("scene_branches", self.space.processing_rules)

    def test_each_mode_is_detected_without_an_intermediate_mapping(self) -> None:
        examples = {
            "circulation": ("关于有关材料阅知的通知", "本件仅供阅知。"),
            "consultation": ("关于征求某方案意见的函", "请研提意见并反馈。"),
            "deployment": ("关于印发某行动方案的通知", "现予印发，请贯彻执行。"),
            "collect_report": ("关于报送年度数据的函", "请于周五前报送材料。"),
            "review_decision": ("关于某项目的请示", "现报请批准。"),
            "coordinate_response": ("关于商请协调某事项的函", "请协调解决并办理。"),
            "inspect_rectify": ("关于问题清单整改的通知", "请限期整改并复核销号。"),
            "formal_response": ("关于办理人大建议的函", "请形成正式答复。"),
        }
        for expected, (title, text) in examples.items():
            with self.subTest(expected=expected):
                result = compile_extraction_slice(
                    self.space,
                    text,
                    document_title=title,
                )
                self.assertEqual(result["processing_mode"], expected)
                self.assertEqual(
                    result["processing_plan"]["processing_mode"], expected
                )
                self.assertNotIn("document_scene", result)
                self.assertNotIn("document_disposition_plan", result)


if __name__ == "__main__":
    unittest.main()
