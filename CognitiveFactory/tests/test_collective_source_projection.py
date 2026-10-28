from __future__ import annotations

import sys
import unittest
from pathlib import Path
from types import SimpleNamespace


ROOT = Path(__file__).resolve().parents[1]
SCRIPTS = ROOT / "pca_runtime" / "scripts"
if str(SCRIPTS) not in sys.path:
    sys.path.insert(0, str(SCRIPTS))

from responsibility_data_plane import build_responsibility_data_plane  # noqa: E402
from routing_runtime import _merge_explicit_collective_source_actors  # noqa: E402


class CollectiveSourceProjectionTests(unittest.TestCase):
    def setUp(self) -> None:
        self.space = SimpleNamespace(
            collective_subject_catalog=[
                {
                    "candidate_unit": "各街道办",
                    "surface_forms": ["各街道办事处", "各街道办"],
                    "actor_status": "collective_executor",
                    "role_dimension": "vertical_territorial_execution",
                },
                {
                    "candidate_unit": "各相关部门",
                    "surface_forms": ["各相关部门"],
                    "actor_status": "candidate_only",
                    "role_dimension": "generic_dynamic_scope",
                },
            ]
        )
        self.space.canonical_unit = lambda value: {
            "各街道办事处": "各街道办",
            "各街道办": "各街道办",
            "各相关部门": "各相关部门",
        }.get(str(value).strip())

    def test_explicit_collective_clause_materializes_source_event_and_item(self) -> None:
        clause = "各街道办事处：负责落实辖区内排查整改工作。"
        packet = {"work_items": []}
        case = {
            "case_id": "C-COL-1",
            "source_content": {"primary_text": clause},
        }
        trace = _merge_explicit_collective_source_actors(packet, case, self.space)
        self.assertEqual(len(trace), 1)
        self.assertEqual(trace[0]["unit"], "各街道办")
        self.assertEqual(len(packet["work_items"]), 1)
        actor = packet["work_items"][0]["actors"][0]
        self.assertEqual(actor["relation_hint"], "co")
        self.assertEqual(actor["structured_source_fact_kind"], "explicit_collective_current_clause")
        self.assertEqual(len(case["assignment_events"]), 1)
        self.assertEqual(case["assignment_events"][0]["assignment_basis"], "explicit_current_collective_role")

        plane = build_responsibility_data_plane(
            packet,
            case,
            [],
            {},
        )
        self.assertEqual(
            plane["closed_units_by_work_item"][trace[0]["work_item_id"]]["co_units"],
            ["各街道办"],
        )

    def test_generic_collective_without_strong_coordination_is_not_projected(self) -> None:
        packet = {"work_items": []}
        case = {
            "case_id": "C-COL-2",
            "source_content": {
                "primary_text": "各相关部门负责做好日常工作。"
            },
        }
        trace = _merge_explicit_collective_source_actors(packet, case, self.space)
        self.assertEqual(trace, [])
        self.assertEqual(packet["work_items"], [])
        self.assertNotIn("assignment_events", case)


if __name__ == "__main__":
    unittest.main()
