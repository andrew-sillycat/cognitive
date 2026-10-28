from __future__ import annotations

import csv
import json
import sqlite3
import tempfile
import unittest
from pathlib import Path

from pca_runtime.scripts.assignment_event_adapter import (
    load_assignment_event_index,
    load_assignment_events,
    normalize_assignment_events,
)


class AssignmentEventAdapterTests(unittest.TestCase):
    def test_released_contract_matches_fixture_and_transport_boundary(self) -> None:
        schema_path = (
            Path(__file__).resolve().parents[1]
            / "pca_runtime/data/schema/09-当前责任事件契约.json"
        )
        schema = json.loads(schema_path.read_text(encoding="utf-8"))
        fixture_path = (
            Path(__file__).resolve().parents[1]
            / "runtime/data/industries/pca-context-engine/eval/fixtures/assignment-events.example.json"
        )
        fixture = json.loads(fixture_path.read_text(encoding="utf-8"))
        self.assertEqual(schema["status"], "released")
        self.assertEqual(schema["schema_version"], "pca-current-assignment-event-contract/1.0")
        self.assertTrue(set(schema["required_fields"]).issuperset({"event_id", "unit", "role", "source_type", "source_ref"}))
        self.assertTrue(set(fixture[0]).issuperset({"event_id", "unit", "role", "source_type", "source_ref"}))
        self.assertIn(fixture[0]["role"], schema["allowed_roles"])
        self.assertIn(fixture[0]["source_type"], schema["allowed_source_types"])

    def test_normalizes_json_and_rejects_rows_without_identity(self) -> None:
        result = normalize_assignment_events([
            {"事件ID": "OA-1", "事项ID": "WI-1", "单位": "区住建局", "角色": "主办"},
            {"事件ID": "OA-2", "事项ID": "WI-1", "单位": "区财政局"},
        ])
        self.assertEqual(result["accepted_count"], 1)
        self.assertEqual(result["events"][0]["role"], "主办")
        self.assertEqual(result["rejected_count"], 1)

    def test_loads_csv_and_sqlite(self) -> None:
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            csv_path = root / "assignments.csv"
            with csv_path.open("w", encoding="utf-8", newline="") as handle:
                writer = csv.DictWriter(handle, fieldnames=["event_id", "work_item_id", "unit", "role", "source_type"])
                writer.writeheader()
                writer.writerow({"event_id": "CSV-1", "work_item_id": "WI-1", "unit": "甲局", "role": "lead", "source_type": "oa_dispatch"})
            self.assertEqual(load_assignment_events(csv_path)["accepted_count"], 1)

            db_path = root / "assignments.sqlite"
            with sqlite3.connect(db_path) as connection:
                connection.execute("create table events (event_id text, work_item_id text, unit text, role text, source_type text)")
                connection.execute("insert into events values ('DB-1', 'WI-1', '乙局', 'co', 'oa_dispatch')")
                connection.commit()
            loaded = load_assignment_events(db_path)
            self.assertEqual(loaded["source_table"], "events")
            self.assertEqual(loaded["events"][0]["unit"], "乙局")

    def test_json_envelope_is_supported(self) -> None:
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "events.json"
            path.write_text(json.dumps({"assignment_events": [{
                "event_id": "J-1", "work_item_id": "WI-1", "unit": "丙局", "role": "co",
            }]}), encoding="utf-8")
            self.assertEqual(load_assignment_events(path)["events"][0]["event_id"], "J-1")

    def test_accepts_idless_event_when_source_binding_hint_is_present(self) -> None:
        result = normalize_assignment_events([{
            "event_id": "J-BIND",
            "unit": "区住建局",
            "role": "lead",
            "quote": "牵头推进项目建设",
        }])
        self.assertEqual(result["accepted_count"], 1)
        self.assertEqual(result["events"][0]["work_item_id"], "")

    def test_rejects_idless_event_without_binding_hint(self) -> None:
        result = normalize_assignment_events([{
            "event_id": "J-NO-BIND",
            "unit": "区住建局",
            "role": "lead",
        }])
        self.assertEqual(result["accepted_count"], 0)
        self.assertIn("work_item_id", result["diagnostics"][0]["detail"])

    def test_json_case_keyed_batch_is_supported(self) -> None:
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "events.json"
            path.write_text(json.dumps({"C-1": [{
                "event_id": "J-1", "work_item_id": "WI-1", "unit": "丙局", "role": "co",
            }]}), encoding="utf-8")
            loaded = load_assignment_events(path)
            self.assertEqual(loaded["events"][0]["case_id"], "C-1")

    def test_json_root_case_id_is_propagated_to_event_rows(self) -> None:
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "events.json"
            path.write_text(json.dumps({"case_id": "C-ROOT", "events": [{
                "event_id": "J-ROOT", "work_item_id": "WI-1", "unit": "丙局", "role": "lead",
            }]}), encoding="utf-8")
            loaded = load_assignment_events(path)
            self.assertEqual(loaded["events"][0]["case_id"], "C-ROOT")

    def test_case_index_groups_rows_and_infers_directory_case_id(self) -> None:
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            (root / "C-1.json").write_text(json.dumps([{
                "event_id": "J-1", "work_item_id": "W-1", "unit": "住建局",
                "role": "lead", "source_type": "oa_dispatch", "source_ref": "OA-1",
            }]), encoding="utf-8")
            (root / "events.json").write_text(json.dumps({"assignment_events": [{
                "case_id": "C-2", "event_id": "J-2", "work_item_id": "W-2",
                "unit": "财政局", "role": "co", "source_ref": "OA-2",
            }]}), encoding="utf-8")
            index = load_assignment_event_index(root)
            self.assertEqual(index["cases"]["C-1"][0]["event_id"], "J-1")
            self.assertEqual(index["cases"]["C-2"][0]["event_id"], "J-2")
            self.assertTrue(index["content_digest"].startswith("sha256:"))


if __name__ == "__main__":
    unittest.main()
