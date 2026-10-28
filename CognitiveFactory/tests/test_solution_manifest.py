"""Contracts for loading a solution source pack and immutable artifact."""

from __future__ import annotations

from pathlib import Path
import tempfile
import unittest

from cognitive_factory import CognitiveFactory, SolutionManifest, load_solution_manifest
from eval.run_pca_eval import _bundle_digest
from deployment.pca.bootstrap import verify


SOLUTION_ROOT = Path("/Users/andredw/workspace/CognitiveSolution")


class SolutionManifestTests(unittest.TestCase):
    def test_real_hongduo_manifest_loads_source_pack_and_artifact(self) -> None:
        path = SOLUTION_ROOT / "鸿多投标" / "solution-manifest.yaml"
        manifest = load_solution_manifest(path)
        report = manifest.validate()
        self.assertTrue(report.valid, report.to_dict())

        factory = CognitiveFactory()
        pack = manifest.load_pack(factory)
        artifact = manifest.load_artifact()
        self.assertEqual(pack.pack_id, "hongduo_bid")
        self.assertEqual(artifact.pack_id, "hongduo_bid")
        self.assertEqual(artifact.pack_revision, manifest.revision)
        self.assertTrue(factory.validate(pack).valid)
        self.assertEqual(factory.build(pack).artifact.digest, artifact.digest)

    def test_real_pca_manifest_uses_the_published_definition_snapshot(self) -> None:
        manifest = load_solution_manifest(SOLUTION_ROOT / "福田拟办" / "solution-manifest.yaml")
        report = manifest.validate()
        self.assertTrue(report.valid, report.to_dict())
        factory = CognitiveFactory()
        pack = manifest.load_pack(factory)
        artifact = manifest.load_artifact()
        self.assertEqual(pack.pack_id, "pca-context-engine")
        self.assertEqual(pack.revision, manifest.revision)
        self.assertEqual(artifact.artifact_id, artifact.expected_artifact_id)
        self.assertEqual(factory.build(pack).artifact.digest, artifact.digest)

    def test_real_pca_delivery_runtime_matches_artifact_binding(self) -> None:
        manifest = load_solution_manifest(SOLUTION_ROOT / "福田拟办" / "solution-manifest.yaml")
        artifact = manifest.load_artifact()
        binding = artifact.package["runtime_binding"]
        runtime_path = manifest.resolve(manifest.runtime["runtime_bundle"])
        package_manifest = verify(runtime_path)
        self.assertEqual(package_manifest["domain_source_digest"], binding["runtime_bundle_sha256"])
        self.assertEqual(package_manifest["artifact_id"], artifact.artifact_id)

    def test_manifest_does_not_guess_unlisted_dataset_files(self) -> None:
        with tempfile.TemporaryDirectory() as temp_dir:
            root = Path(temp_dir)
            (root / "data" / "industries" / "demo").mkdir(parents=True)
            (root / "data" / "industries" / "demo" / "pack.json").write_text("{}", encoding="utf-8")
            (root / "package.json").write_text("{}", encoding="utf-8")
            manifest = SolutionManifest.from_mapping(
                {
                    "schema_version": "dintal-solution-manifest/1.0",
                    "solution_id": "demo",
                    "pack_id": "demo",
                    "label": "demo",
                    "revision": "1",
                    "source": {"kind": "industry_pack", "data_root": "data"},
                    "artifact": {"path": "package.json"},
                    "datasets": {"roots": ["dataset"], "manifest_paths": []},
                },
                root=root,
            )
            self.assertEqual(manifest.dataset_manifest_files, ())
            self.assertEqual(manifest.register_datasets(CognitiveFactory()), ())

    def test_hongduo_manifest_enters_the_existing_control_plane_pipeline(self) -> None:
        manifest = load_solution_manifest(SOLUTION_ROOT / "鸿多投标" / "solution-manifest.yaml")
        result = manifest.build_and_release(CognitiveFactory(), environment="staging")
        self.assertTrue(result["verification"]["eligible"])
        self.assertEqual(result["release"]["status"], "staging")


if __name__ == "__main__":
    unittest.main()
