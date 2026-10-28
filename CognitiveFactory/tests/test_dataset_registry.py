"""Dataset manifest and registry contracts for Context Engine testing."""

import json
from pathlib import Path
import tempfile
import unittest

from cognitive_factory import CognitiveFactory
from eval.dataset_registry import (
    DatasetManifest,
    DatasetRegistry,
    SQLiteDatasetRegistry,
    content_digest,
)


class DatasetRegistryTests(unittest.TestCase):
    def test_manifest_is_content_addressed_and_status_is_versioned(self) -> None:
        content = [{"case_id": "c1", "input": {"journey_id": "j1"}}]
        manifest = DatasetManifest(
            dataset_id="context.smoke",
            revision="2026.08.28",
            kind="simulation",
            splits={"test": 1},
            content_digest=content_digest(content),
            labels=("context_selection",),
        )
        registry = DatasetRegistry()
        registry.register(manifest)
        registry.transition("context.smoke", "2026.08.28", "validated")
        sealed = registry.transition("context.smoke", "2026.08.28", "sealed")

        self.assertEqual(sealed.status, "sealed")
        self.assertEqual(len(registry.history("context.smoke", "2026.08.28")), 3)
        with self.assertRaises(ValueError):
            registry.transition("context.smoke", "2026.08.28", "draft")

    def test_factory_registers_dataset_file_and_rejects_secret_like_fields(self) -> None:
        factory = CognitiveFactory()
        with tempfile.TemporaryDirectory() as temp_dir:
            path = Path(temp_dir) / "dataset.json"
            path.write_text(
                json.dumps(
                    {
                        "dataset_id": "context.fixture",
                        "revision": "1",
                        "kind": "fixture",
                        "splits": {"test": 1},
                        "cases": [{"case_id": "c1", "value": "safe"}],
                    }
                ),
                encoding="utf-8",
            )
            registered = factory.register_dataset(path)
        self.assertEqual(registered.dataset_id, "context.fixture")
        self.assertEqual(factory.get_dataset("context.fixture", "1"), registered)
        self.assertEqual(len(factory.list_datasets()), 1)

        with tempfile.TemporaryDirectory() as temp_dir:
            path = Path(temp_dir) / "secret.json"
            path.write_text(
                json.dumps(
                    {
                        "dataset_id": "context.secret",
                        "revision": "1",
                        "kind": "fixture",
                        "splits": {"test": 1},
                        "cases": [{"api_key": "must-not-enter-dataset"}],
                    }
                ),
                encoding="utf-8",
            )
            with self.assertRaises(ValueError):
                factory.register_dataset(path)

    def test_sqlite_registry_survives_reopen(self) -> None:
        content = {"cases": [{"case_id": "c1"}]}
        with tempfile.TemporaryDirectory() as temp_dir:
            path = Path(temp_dir) / "datasets.sqlite"
            registry = SQLiteDatasetRegistry(path)
            registry.register(
                {
                    "dataset_id": "context.sqlite",
                    "revision": "1",
                    "kind": "regression",
                    "splits": {"test": 1},
                },
                content=content,
            )
            registry.transition("context.sqlite", "1", "validated")
            registry.close()

            reopened = SQLiteDatasetRegistry(path)
            loaded = reopened.get("context.sqlite", "1")
            reopened.close()
        self.assertIsNotNone(loaded)
        self.assertEqual(loaded.status, "validated")
        self.assertEqual(loaded.content_digest, content_digest(content))

    def test_factory_binds_test_report_to_registered_dataset(self) -> None:
        factory = CognitiveFactory()
        dataset = factory.register_dataset(
            {
                "dataset_id": "context.contract",
                "revision": "1",
                "kind": "regression",
                "splits": {"test": 1},
            },
            content=[{"case_id": "c1"}],
        )
        build = factory.build("auto_retail")
        report = factory.test(build, suite="contract", dataset={"dataset_id": dataset.dataset_id, "revision": dataset.revision})
        self.assertEqual(report.dataset_id, dataset.dataset_id)
        self.assertEqual(report.dataset_revision, dataset.revision)
        self.assertEqual(report.dataset_digest, dataset.content_digest)
        self.assertTrue(factory.verify(build, {"test": report}).eligible)


if __name__ == "__main__":
    unittest.main()
