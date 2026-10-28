import json
import os
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch
import sys

ROOT = Path(__file__).resolve().parents[1]
SCRIPTS = ROOT / "pca_runtime" / "scripts"
if str(SCRIPTS) not in sys.path:
    sys.path.insert(0, str(SCRIPTS))

from model_client import OpenAICompatClient  # noqa: E402


class FakeClient(OpenAICompatClient):
    def __init__(self, content: str) -> None:
        self.content = content
        self.network_calls = 0
        super().__init__(
            settings={
                "provider": "test",
                "base_url": "http://example.invalid/v1",
                "api_key": "must-not-be-persisted",
                "models": ["test-model"],
                "primary_model": "test-model",
            }
        )

    def _request(self, body):
        self.network_calls += 1
        return {
            "choices": [
                {
                    "finish_reason": "stop",
                    "message": {"content": self.content},
                }
            ],
            "usage": {"prompt_tokens": 3, "completion_tokens": 2},
        }


class ModelCallSnapshotTest(unittest.TestCase):
    def test_identical_call_replays_without_request_or_secret_in_snapshot(self) -> None:
        with tempfile.TemporaryDirectory() as directory, patch.dict(
            os.environ,
            {
                "PCA_MODEL_CALL_SNAPSHOT_DIR": directory,
                "PCA_MODEL_CALL_SNAPSHOT_MODE": "reuse_or_create",
            },
        ):
            first = FakeClient('{"value":"first"}')
            second = FakeClient('{"value":"different"}')

            self.assertEqual(
                first.call_json(system="source-secret", user="same-prompt"),
                {"value": "first"},
            )
            self.assertEqual(
                second.call_json(system="source-secret", user="same-prompt"),
                {"value": "first"},
            )
            self.assertEqual(first.network_calls, 1)
            self.assertEqual(second.network_calls, 0)
            self.assertEqual(second.usage["snapshot_hits"], 1)

            files = list(Path(directory).rglob("*.json"))
            self.assertEqual(len(files), 1)
            persisted = files[0].read_text(encoding="utf-8")
            self.assertNotIn("source-secret", persisted)
            self.assertNotIn("same-prompt", persisted)
            self.assertNotIn("must-not-be-persisted", persisted)
            self.assertEqual(
                json.loads(persisted)["schema_version"],
                "pca-model-call-snapshot/1.0",
            )


if __name__ == "__main__":
    unittest.main()
