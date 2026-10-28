"""Packaging tests do not call a model or read evaluation Gold."""

from __future__ import annotations

import json
from contextlib import redirect_stdout
import io
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import patch

from cognitive_factory.runtime_package import build_package, compare_packages, ROOT
from context_engine.factory import CognitiveFactory
from deployment.pca.bootstrap import digest, file_hashes, MANIFEST, verify
from eval import publish_pca_release


class RuntimePackageTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.temp = tempfile.TemporaryDirectory(prefix="pca-package-tests-")
        cls.addClassCleanup(cls.temp.cleanup)
        cls.root = Path(cls.temp.name)
        cls.artifact = cls.root / "artifact.json"
        cls.artifact.write_text(CognitiveFactory().build("pca-context-engine").artifact.to_json(), encoding="utf-8")
        cls.package, cls.manifest = build_package(cls.artifact, cls.root / "package")

    def test_snapshot_is_self_contained_and_offline(self):
        result = subprocess.run(
            [sys.executable, "-I", "-B", str(self.package / "bootstrap.py"), "--check"],
            cwd=self.root, text=True, capture_output=True, timeout=30, check=True,
        )
        report = json.loads(result.stdout)
        self.assertEqual(report["status"], "passed")
        self.assertTrue(report["index_built"])
        self.assertTrue(report["case_store_opened"])
        self.assertFalse(report["model_called"])
        self.assertEqual(verify(self.package), self.manifest)
        files = set(self.manifest["files"])
        self.assertFalse(any("auto_retail" in p or "/gold/" in p or ".env" in p for p in files))
        self.assertIn("indexes/knowledge.sqlite", files)
        self.assertIn("indexes/runtime.lbdb", files)
        config = json.loads((self.package / "config" / "runtime.json").read_text(encoding="utf-8"))
        self.assertEqual(config["graph_rag"]["db_path"], "indexes/knowledge.sqlite")
        self.assertEqual(config["graph_rag"]["graph_db_path"], "indexes/runtime.lbdb")
        self.assertFalse(any(
            p.endswith((".sqlite", ".db", ".lbdb")) and not p.startswith("indexes/")
            for p in files
        ))
        for directory in ("api", "kernel", "adapters", "ontology", "knowledge", "scripts", "skills", "schemas", "config", "indexes"):
            self.assertTrue((self.package / directory).is_dir(), directory)
        self.assertFalse((self.package / "data").exists())
        self.assertFalse((self.package / "pca_runtime").exists())
        self.assertEqual({p.split("/")[2] for p in files if p.startswith("kernel/eval/")},
                         {"__init__.py", "dataset_registry.py", "runner.py", "metrics.py", "simulation.py"})

    def test_build_index_loads_package_snapshot_into_external_state(self):
        with tempfile.TemporaryDirectory(prefix="pca-index-state-test-") as temporary:
            state = Path(temporary)
            result = subprocess.run(
                [sys.executable, "-I", "-B", str(self.package / "bootstrap.py"),
                 "--build-index", "--state-dir", str(state)],
                cwd=self.root, text=True, capture_output=True, timeout=30, check=True,
            )
            report = json.loads(result.stdout)
            self.assertEqual(report["check"], "runtime-index-build")
            self.assertFalse(report["index"]["rebuilt"])
            digest = report["package_digest"]
            runtime_state = state / digest
            self.assertTrue((runtime_state / "knowledge.sqlite").is_file())
            self.assertTrue((runtime_state / "runtime.lbdb").is_file())
            self.assertFalse((self.package / "scripts" / "__pycache__").exists())

    def test_repeated_build_reuses_identical_snapshot(self):
        path, manifest = build_package(self.artifact, self.root / "package")
        self.assertEqual(path, self.package)
        self.assertEqual(manifest, self.manifest)

    def test_same_version_different_content_is_rejected(self):
        def changed_copy(source, target):
            shutil.copyfile(source, target)
            if source.name == "README.md" and source.parent.name == "pca":
                target.write_text(target.read_text(encoding="utf-8") + "\nchanged", encoding="utf-8")
        with patch("cognitive_factory.runtime_package._copy") as copying:
            def copy(source, target):
                target.parent.mkdir(parents=True, exist_ok=True)
                changed_copy(source, target)
            copying.side_effect = copy
            with self.assertRaisesRegex(ValueError, "immutable version"):
                build_package(self.artifact, self.root / "package")
        self.assertEqual(verify(self.package), self.manifest)

    def test_manifest_detects_added_changed_and_linked_files(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary) / "snapshot"
            shutil.copytree(self.package, root)
            extra = root / "unexpected.py"
            extra.write_text("# injected", encoding="utf-8")
            with self.assertRaisesRegex(ValueError, "unexpectedly added"):
                verify(root)
            extra.unlink()
            (root / "README.md").write_text("changed", encoding="utf-8")
            with self.assertRaisesRegex(ValueError, "files changed"):
                verify(root)
            (root / "README.md").unlink()
            (root / "README.md").symlink_to(self.package / "README.md")
            with self.assertRaisesRegex(ValueError, "symlinks"):
                verify(root)

    def test_diff_reports_files_and_components_not_accuracy(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary) / "snapshot"
            shutil.copytree(self.package, root)
            (root / "README.md").write_text("new deployment docs", encoding="utf-8")
            manifest = dict(self.manifest)
            manifest["files"] = file_hashes(root)
            manifest["component_digests"] = dict(manifest["component_digests"], deployment="changed")
            manifest["package_digest"] = digest({k: v for k, v in manifest.items() if k != "package_digest"})
            (root / MANIFEST).write_text(json.dumps(manifest), encoding="utf-8")
            result = compare_packages(self.package, root)
            self.assertEqual(result["changed"], ["README.md"])
            self.assertEqual(result["components_changed"], ["deployment"])
            self.assertIn("not measured", result["accuracy"])

    def test_state_in_package_is_rejected(self):
        result = subprocess.run(
            [sys.executable, "-I", "-B", str(self.package / "bootstrap.py"),
             "--state-dir", str(self.package / "state")],
            cwd=self.root, text=True, capture_output=True, timeout=10,
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("outside the immutable package", result.stderr)
        self.assertEqual(verify(self.package), self.manifest)

    def test_failed_release_gate_does_not_create_or_overwrite_package(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            report = root / "failed.json"
            report.write_text(json.dumps({"summary": {"evaluation_gate": False}}), encoding="utf-8")
            package = root / "package"
            with patch.object(sys, "argv", ["publish", "--evaluation-report", str(report), "--package-root", str(package)]):
                with self.assertRaisesRegex(SystemExit, "release gates failed"):
                    publish_pca_release.main()
            self.assertFalse(package.exists())

    def test_publish_binds_full_snapshot_and_is_idempotent(self):
        # Synthetic gate fixture, confined to a temporary registry; not a benchmark.
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            artifact = json.loads(self.artifact.read_text(encoding="utf-8"))
            payload = {
                "engine": {k: artifact[k] for k in ("artifact_id", "artifact_digest")},
                "summary": {"evaluation_gate": True, **{k: {"passed": True} for k in
                            ("accuracy_gate", "authority_input_gate", "suite_scope_gate")}},
                "dataset": {"dataset_id": "synthetic-publication-contract", "revision": "1",
                            "kind": "regression", "splits": {"test": 1}, "content_digest": "0" * 64},
                "results": [{"case_id": "synthetic", "execution_ok": True}],
            }
            report = root / "evaluation.json"
            report.write_text(json.dumps(payload), encoding="utf-8")
            package = root / "package"
            argv = ["publish", "--evaluation-report", str(report), "--package-root", str(package)]
            with patch.object(sys, "argv", argv), redirect_stdout(io.StringIO()):
                publish_pca_release.main()
                active = package.parent / "releases/pca-context-engine/staging/active.json"
                before = active.read_bytes()
                publish_pca_release.main()
            self.assertEqual(active.read_bytes(), before)
            record = json.loads(before)
            whole = record["whole_package"]
            self.assertEqual(verify(package / whole["package_path"])["package_digest"], whole["package_digest"])
            self.assertEqual(record["evidence"]["evaluation_scope"], "historical_artifact_and_domain_runtime_only")
            self.assertFalse((package / "data").exists())
            self.assertFalse((package / "pca_runtime").exists())


if __name__ == "__main__":
    unittest.main()
