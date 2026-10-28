"""Protocol smoke tests for the DeepSeek Harness MCP reference adapter."""

import json
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest
from types import SimpleNamespace
from unittest.mock import patch

from cognitive_factory import CognitiveFactory


class DeepSeekHarnessAdapterTests(unittest.TestCase):
    def _artifact_and_fixture(self, directory: Path) -> tuple[Path, Path]:
        factory = CognitiveFactory()
        artifact_path = directory / "auto-retail-artifact.json"
        factory.write_artifact(factory.build("auto_retail"), artifact_path)
        fixture_path = directory / "bootstrap.json"
        fixture_path.write_text(
            json.dumps([
                {
                    "source_kind": "manual_card",
                    "source_id": "fixture:adapter:retail-journey",
                    "observed_at": "2026-08-31T09:00:00+08:00",
                    "entity_id": "journey:adapter-1",
                    "entity_type": "Journey",
                    "attributes": {"journey_type": "retail_vehicle_purchase"},
                }
            ]),
            encoding="utf-8",
        )
        return artifact_path, fixture_path

    def test_stdio_protocol_lists_tools_and_runs_context(self) -> None:
        with tempfile.TemporaryDirectory() as raw_dir:
            directory = Path(raw_dir)
            artifact, fixture = self._artifact_and_fixture(directory)
            process = subprocess.Popen(
                [
                    sys.executable,
                    "-m",
                    "context_engine.adapters.deepseek_harness.server",
                    "--artifact",
                    str(artifact),
                    "--bootstrap",
                    str(fixture),
                ],
                cwd=Path(__file__).parents[1],
                env={"PYTHONPATH": str(Path(__file__).parents[1])},
                stdin=subprocess.PIPE,
                stdout=subprocess.PIPE,
                stderr=subprocess.PIPE,
                text=True,
            )
            assert process.stdin is not None
            assert process.stdout is not None
            requests = [
                {"jsonrpc": "2.0", "id": 1, "method": "initialize", "params": {"protocolVersion": "2025-06-18"}},
                {"jsonrpc": "2.0", "id": 2, "method": "tools/list", "params": {}},
                {"jsonrpc": "2.0", "id": 3, "method": "tools/call", "params": {"name": "reasoning_run", "arguments": {"journey_id": "journey:adapter-1"}}},
            ]
            for request in requests:
                process.stdin.write(json.dumps(request) + "\n")
            process.stdin.close()
            responses = [json.loads(process.stdout.readline()) for _ in requests]
            process.wait(timeout=5)
            process.stdout.close()
            assert process.stderr is not None
            process.stderr.close()

        self.assertEqual(responses[0]["result"]["serverInfo"]["name"], "cognitivefactory-runtime")
        names = {row["name"] for row in responses[1]["result"]["tools"]}
        self.assertIn("reasoning_run", names)
        reasoning_schema = next(
            row for row in responses[1]["result"]["tools"] if row["name"] == "reasoning_run"
        )["inputSchema"]
        self.assertIn("assignment_events", reasoning_schema["properties"])
        reasoning = responses[2]["result"]["structuredContent"]
        self.assertEqual(reasoning["status"], "context_ready")
        self.assertEqual(reasoning["result"]["current_step"], "step:entry")
        self.assertEqual(reasoning["artifact_id"].split(":", 2)[1], "auto_retail")

    def test_action_propose_cannot_self_assert_authentication(self) -> None:
        with tempfile.TemporaryDirectory() as raw_dir:
            directory = Path(raw_dir)
            artifact, _ = self._artifact_and_fixture(directory)
            process = subprocess.Popen(
                [sys.executable, "-m", "context_engine.adapters.deepseek_harness.server", "--artifact", str(artifact)],
                cwd=Path(__file__).parents[1],
                env={"PYTHONPATH": str(Path(__file__).parents[1])},
                stdin=subprocess.PIPE,
                stdout=subprocess.PIPE,
                stderr=subprocess.PIPE,
                text=True,
            )
            assert process.stdin is not None
            assert process.stdout is not None
            process.stdin.write(json.dumps({"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": {"name": "action_propose", "arguments": {"proposal": {"id": "proposal:1", "journey_id": "journey:1", "subject_id": "matter:1", "action_type": "submit_route", "idempotency_key": "idem:1"}, "runtime": {"authenticated": True}}}}) + "\n")
            process.stdin.close()
            response = json.loads(process.stdout.readline())
            process.wait(timeout=5)
            process.stdout.close()
            assert process.stderr is not None
            process.stderr.close()

        guard = response["result"]["structuredContent"]["guard"]
        self.assertFalse(guard["allowed"])
        self.assertFalse(response["result"]["structuredContent"]["permission_context"]["trusted"])

    def test_loader_binds_pca_runtime_from_artifact(self) -> None:
        from context_engine.adapters.deepseek_harness.package_loader import load_package

        factory = CognitiveFactory()
        with tempfile.TemporaryDirectory() as raw_dir:
            artifact_path = Path(raw_dir) / "pca-artifact.json"
            case_db_path = Path(raw_dir) / "pca-cases.sqlite"
            factory.write_artifact(factory.build("pca-context-engine"), artifact_path)
            loaded = load_package(artifact_path, case_db_path=case_db_path)
            self.assertIsNotNone(loaded.pca_runtime)
            self.assertEqual(loaded.pca_runtime.engine_id, "pca-context-engine")
            self.assertEqual(
                loaded.pca_runtime.procedure_qualifier_catalog["revision"],
                "2026-09-01.3",
            )
            self.assertEqual(loaded.pca_runtime.procedure_qualifier_mode, "shadow")
            self.assertEqual(loaded.pca_runtime.case_store.path, str(case_db_path))
            self.assertTrue(case_db_path.is_file())
            loaded.pca_runtime.case_store.close()

    def test_loader_rejects_runtime_bundle_digest_drift(self) -> None:
        from context_engine.adapters.deepseek_harness import package_loader
        from context_engine.adapters.deepseek_harness.package_loader import load_package

        factory = CognitiveFactory()
        with tempfile.TemporaryDirectory() as raw_dir:
            artifact_path = Path(raw_dir) / "pca-artifact.json"
            factory.write_artifact(factory.build("pca-context-engine"), artifact_path)
            with patch.object(package_loader, "_bundle_digest", return_value="tampered"):
                with self.assertRaisesRegex(ValueError, "runtime bundle digest mismatch"):
                    load_package(artifact_path)

    def test_pca_context_get_reads_routing_case_without_journey(self) -> None:
        from context_engine.adapters.deepseek_harness.package_loader import load_package
        from context_engine.adapters.deepseek_harness.server import McpReferenceServer

        factory = CognitiveFactory()
        with tempfile.TemporaryDirectory() as raw_dir:
            artifact_path = Path(raw_dir) / "pca-artifact.json"
            factory.write_artifact(factory.build("pca-context-engine"), artifact_path)
            loaded = load_package(artifact_path)
            assert loaded.pca_runtime is not None
            loaded.pca_runtime.case_store.start("case:adapter", source_document_ids=("doc:1",))
            result = McpReferenceServer(loaded).context_get({"case_id": "case:adapter"})

        self.assertEqual(result["status"], "pca_context_ready")
        self.assertEqual(result["context"]["routing_case"]["id"], "case:adapter")
        self.assertNotIn("journey_instance", result["context"])

    def test_pca_reasoning_forwards_current_assignment_events(self) -> None:
        from context_engine.adapters.deepseek_harness.server import McpReferenceServer

        captured: dict[str, object] = {}

        class StubPCA:
            def run_case(self, case, **kwargs):
                captured["case"] = case
                captured.update(kwargs)
                return {"model_result": {}, "pca_model": {"role_assignments": [], "pca_proposal": {}}}

        factory = CognitiveFactory()
        loaded = SimpleNamespace(
            artifact=factory.build("pca-context-engine").artifact,
            runtime=SimpleNamespace(ingest=lambda record: None),
            pca_runtime=StubPCA(),
        )
        server = McpReferenceServer(loaded)
        events = [{"event_id": "OA-1", "work_item_id": "WI-1", "unit": "住建局", "role": "lead"}]
        server.reasoning_run({
            "document_text": "当前办理事项",
            "assignment_events": events,
            "responsibility_data_plane_mode": "active",
            "answer_requires_closed_proof": True,
            "source_document_proof_mode": "on",
        })
        self.assertEqual(captured["assignment_events"], events)
        self.assertEqual(captured["responsibility_data_plane_mode"], "active")
        self.assertTrue(captured["answer_requires_closed_proof"])
        self.assertEqual(captured["source_document_proof_mode"], "on")


if __name__ == "__main__":
    unittest.main()
