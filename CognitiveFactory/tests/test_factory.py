"""Control-plane tests for the CognitiveFactory facade."""

from dataclasses import replace
import json
from pathlib import Path
import tempfile
import unittest

from context_engine import (
    CognitiveEngineArtifact,
    CognitiveFactory,
    CognitiveRuntime,
    ContextEngine,
    ReleaseBlockedError,
)
from context_engine.packs.loader import load_industry_pack


class CognitiveFactoryTests(unittest.TestCase):
    def setUp(self) -> None:
        self.factory = CognitiveFactory()

    def test_build_is_deterministic_and_excludes_runtime_state(self) -> None:
        first = self.factory.build("auto_retail")
        second = self.factory.build("auto_retail")

        self.assertIsInstance(first.artifact, CognitiveEngineArtifact)
        self.assertEqual(first.artifact.artifact_id, second.artifact.artifact_id)
        self.assertEqual(first.artifact.digest, second.artifact.digest)
        self.assertEqual(first.artifact.digest, first.artifact.computed_digest)
        self.assertFalse(first.artifact.metadata["abox_included"])
        self.assertFalse(first.artifact.metadata["runtime_state_included"])
        self.assertNotIn("facts", first.artifact.to_dict())
        self.assertNotIn("signals", first.artifact.to_dict())

    def test_artifact_manifest_round_trip(self) -> None:
        build = self.factory.build("auto_retail")
        with tempfile.TemporaryDirectory() as temp_dir:
            path = Path(temp_dir) / "artifact.json"
            written = self.factory.write_artifact(build, path)
            self.assertEqual(written, path)
            loaded = CognitiveEngineArtifact.from_json(path.read_text(encoding="utf-8"))

        self.assertEqual(loaded.to_dict(), build.artifact.to_dict())
        self.assertTrue(self.factory.verify(loaded).eligible)

    def test_build_and_release_records_verification_references(self) -> None:
        result = self.factory.build_and_release("auto_retail", environment="staging")

        self.assertTrue(result["verification"]["eligible"])
        release = result["release"]
        self.assertEqual(release["status"], "staging")
        self.assertEqual(release["artifact_digest"], result["build"]["artifact"]["build_digest"])
        self.assertEqual(release["validation_report_digest"], result["verification"]["validation_digest"])
        self.assertEqual(self.factory.release_registry.active("staging").snapshot_id, release["snapshot_id"])

    def test_failed_gate_does_not_promote(self) -> None:
        build = self.factory.build("auto_retail")
        failed = self.factory.test(build, suite="contract")
        failed = replace(failed, passed=False)
        verification = self.factory.verify(build, {"test": failed})

        self.assertFalse(verification.eligible)
        with self.assertRaises(ReleaseBlockedError):
            self.factory.release(build, verification=verification)
        self.assertIsNone(self.factory.release_registry.active("staging"))

    def test_runtime_alias_is_compatible_but_factory_owns_building(self) -> None:
        build = self.factory.build("auto_retail")
        runtime = self.factory.load_runtime(build)

        self.assertIsInstance(runtime, ContextEngine)
        self.assertIs(runtime.__class__, CognitiveRuntime)
        self.assertEqual(runtime.artifact_id, build.artifact.artifact_id)
        self.assertEqual(runtime.artifact_digest, build.artifact.digest)
        self.assertEqual(runtime.graph.facts, {})

    def test_invalid_revision_and_invalid_context_block_are_reported(self) -> None:
        pack = load_industry_pack("auto_retail")
        invalid_revision = replace(pack, revision="")
        report = self.factory.validate(invalid_revision)
        self.assertFalse(report.valid)
        self.assertIn("pack_revision_missing", {issue.code for issue in report.errors})

        malformed_blocks = replace(pack, context_blocks=(object(),))
        malformed_report = self.factory.validate(malformed_blocks)
        self.assertFalse(malformed_report.valid)
        self.assertIn("context_block_invalid", {issue.code for issue in malformed_report.errors})

    def test_pack_rejects_answer_side_fields_before_artifact_build(self) -> None:
        pack = load_industry_pack("auto_retail")
        poisoned = replace(pack, rules=pack.rules + ({"id": "bad", "gold": ["answer"]},))
        report = self.factory.validate(poisoned)
        self.assertFalse(report.valid)
        self.assertIn(
            "answer_side_field_forbidden",
            {issue.code for issue in report.errors},
        )
        self.assertFalse(report.checks["answer_side_fields_absent"])


if __name__ == "__main__":
    unittest.main()
