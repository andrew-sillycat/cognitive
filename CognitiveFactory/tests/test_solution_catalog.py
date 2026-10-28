"""Contracts for the read-only CognitiveSolution catalog."""

from __future__ import annotations

import json
from pathlib import Path
import tempfile
import unittest

from cognitive_factory import SolutionCatalog, load_solution_catalog


class SolutionCatalogTests(unittest.TestCase):
    def test_real_catalog_validates_registered_project_manifests(self) -> None:
        catalog = load_solution_catalog(
            "/Users/andredw/workspace/CognitiveSolution/solution-catalog.yaml"
        )
        report = catalog.validate()

        self.assertTrue(report.valid, report.to_dict())
        self.assertIn("manifest_validation", report.checks["solutions"]["hongduo_bid"])
        self.assertIn("manifest_validation", report.checks["solutions"]["futian_pca"])

    def test_loads_and_resolves_standard_roots(self) -> None:
        with tempfile.TemporaryDirectory() as temp_dir:
            root = Path(temp_dir)
            (root / "common" / "ontology").mkdir(parents=True)
            (root / "common" / "eval").mkdir(parents=True)
            (root / "common" / "schemas").mkdir(parents=True)
            (root / "投标").joinpath("definition").mkdir(parents=True)
            (root / "投标" / "dataset").mkdir()
            (root / "投标" / "package").mkdir()
            (root / "投标" / "package" / "release.json").write_text("{}", encoding="utf-8")
            catalog_path = root / "solution-catalog.yaml"
            catalog_path.write_text(
                """
schema_version: dintal-solution-catalog/1.0
catalog_id: test
version: 1
common:
  ontology_root: common/ontology
  eval_root: common/eval
  schemas_root: common/schemas
solutions:
  - solution_id: bid
    label: 投标
    path: 投标
    domain: 投标响应
    status: active
    definition_root: definition
    dataset_root: dataset
    package_root: package
    latest_package: release.json
""",
                encoding="utf-8",
            )

            catalog = load_solution_catalog(catalog_path)
            report = catalog.validate()

        self.assertTrue(report.valid)
        self.assertEqual(catalog.get("bid").resolve("package_root", catalog.root).name, "package")
        self.assertEqual(catalog.summary()["solution_count"], 1)

    def test_missing_active_path_is_an_error_and_strict_warnings_fail(self) -> None:
        with tempfile.TemporaryDirectory() as temp_dir:
            root = Path(temp_dir)
            for name in ("ontology", "eval", "schemas"):
                (root / "common" / name).mkdir(parents=True)
            (root / "draft").mkdir()
            catalog_path = root / "solution-catalog.yaml"
            catalog_path.write_text(
                """
schema_version: dintal-solution-catalog/1.0
catalog_id: test
version: 1
common:
  ontology_root: common/ontology
  eval_root: common/eval
  schemas_root: common/schemas
solutions:
  - solution_id: active
    label: Active
    path: missing
    domain: test
    status: active
  - solution_id: draft
    label: Draft
    path: draft
    domain: test
    status: draft
    package_root: package
""",
                encoding="utf-8",
            )
            report = SolutionCatalog.from_file(catalog_path).validate()

        self.assertFalse(report.valid)
        self.assertIn("solution_root_missing", {issue.code for issue in report.errors})
        self.assertIn("configured_path_missing", {issue.code for issue in report.warnings})
        payload = report.to_dict()
        self.assertEqual(payload["schema_version"], "cognitive-engine-validation/1.0")
        json.dumps(payload, ensure_ascii=False)

    def test_duplicate_and_absolute_paths_are_rejected_by_validation(self) -> None:
        with tempfile.TemporaryDirectory() as temp_dir:
            root = Path(temp_dir)
            (root / "common").mkdir()
            for name in ("ontology_root", "eval_root", "schemas_root"):
                (root / "common" / name).mkdir()
            (root / "solution").mkdir()
            catalog = SolutionCatalog.from_mapping(
                {
                    "schema_version": "dintal-solution-catalog/1.0",
                    "catalog_id": "test",
                    "version": "1",
                    "common": {
                        "ontology_root": "common/ontology_root",
                        "eval_root": "common/eval_root",
                        "schemas_root": "common/schemas_root",
                    },
                    "solutions": [
                        {
                            "solution_id": "same",
                            "label": "one",
                            "path": "solution",
                            "domain": "test",
                        },
                        {
                            "solution_id": "same",
                            "label": "two",
                            "path": str(root / "solution"),
                            "domain": "test",
                        },
                    ],
                },
                root=root,
            )
            report = catalog.validate()

        codes = {issue.code for issue in report.errors}
        self.assertIn("duplicate_solution_id", codes)
        self.assertIn("absolute_solution_path", codes)


if __name__ == "__main__":
    unittest.main()
