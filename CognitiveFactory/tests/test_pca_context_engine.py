from __future__ import annotations

import hashlib
import json
from dataclasses import replace
from pathlib import Path
import unittest

from context_engine.adapters.pca import PCAContextEngine
from context_engine.factory import CognitiveFactory


ROOT = Path(__file__).resolve().parents[1]


class PCAContextEngineTests(unittest.TestCase):
    def test_migrated_bundle_loads_without_eventrouting_checkout(self) -> None:
        engine = PCAContextEngine(graph_rag_mode="off")
        self.assertEqual(engine.engine_id, "pca-context-engine")
        self.assertGreater(len(engine.store.responsibility_by_id), 1000)
        self.assertTrue(engine.store.authority_function_status["enabled"])
        self.assertFalse((ROOT / "context_engine" / "adapters" / "pca" / "runtime").exists())

    def test_pca_pack_binds_migrated_runtime_and_survives_artifact_round_trip(self) -> None:
        factory = CognitiveFactory()
        pack = factory.load_pack("pca-context-engine")
        report = factory.validate(pack)
        self.assertTrue(report.valid, report.to_dict())
        self.assertEqual(pack.runtime_binding["kind"], "pca_context_engine")
        self.assertEqual(pack.procedure_qualifier["revision"], "2026-09-01.3")
        self.assertNotIn("OutcomeReceipt", pack.tbox.classes)
        self.assertNotIn("RESULTS_IN", pack.tbox.relations)
        self.assertEqual(
            {row["route_id"] for row in pack.route_definitions if row.get("route_kind") == "handling"},
            {
                "route:read-circulate",
                "route:reply-consultation",
                "route:assign-execution",
                "route:implement-resolution",
                "route:submit-material",
                "route:escalate-upward",
            },
        )
        self.assertEqual(
            pack.case_workflow()["journey_definition"]["allowed_actions"][-1],
            "proposal.release",
        )
        build = factory.build(pack)
        self.assertEqual(
            build.artifact.package["runtime_binding"]["entrypoint"],
            "context_engine.adapters.pca.instance:PCAContextEngine",
        )
        runtime_pack = factory._pack_from_artifact(build.artifact)
        self.assertEqual(runtime_pack.runtime_binding["engine_id"], "pca-context-engine")
        self.assertEqual(
            runtime_pack.procedure_qualifier,
            build.artifact.package["ontology"]["procedure_qualifier"],
        )
        self.assertFalse(build.artifact.metadata["abox_included"])
        self.assertEqual(build.artifact.computed_digest, build.artifact.digest)

    def test_factory_rejects_procedure_to_department_or_role_mapping(self) -> None:
        factory = CognitiveFactory()
        pack = factory.load_pack("pca-context-engine")
        catalog = dict(pack.procedure_qualifier)
        procedures = [dict(row) for row in catalog["procedures"]]
        procedures[0]["department"] = "发展改革局"
        catalog["procedures"] = procedures
        report = factory.validate(replace(pack, procedure_qualifier=catalog))
        self.assertFalse(report.valid)
        self.assertIn(
            "procedure_role_mapping_forbidden",
            {issue.code for issue in report.errors},
        )

    def test_runtime_bundle_digest_is_stable_and_matches_pack_manifest(self) -> None:
        root = ROOT / "pca_runtime"
        digest = hashlib.sha256()
        files = [
            path
            for path in root.rglob("*")
            if path.is_file()
            and "__pycache__" not in path.parts
            and not (
                path.parent.name == "index"
                and path.suffix in {".db", ".sqlite", ".sqlite3", ".lbdb"}
            )
        ]
        for path in sorted(files):
            digest.update(path.relative_to(root).as_posix().encode("utf-8"))
            digest.update(b"\0")
            digest.update(path.read_bytes())
            digest.update(b"\0")
        pack = CognitiveFactory().load_pack("pca-context-engine")
        self.assertEqual(digest.hexdigest(), pack.runtime_binding["runtime_bundle_sha256"])

    def test_migrated_skill_sop_manifest_is_complete(self) -> None:
        skill_root = ROOT / "pca_runtime" / "skills"
        manifest = json.loads((skill_root / "manifest.json").read_text(encoding="utf-8"))
        self.assertEqual(manifest["schema_version"], "skill-manifest/1.0")
        self.assertEqual(manifest["migration_revision"], "2026-09-01.5")
        self.assertEqual(len(manifest["skills"]), 9)
        for row in manifest["skills"]:
            skill_path = ROOT / "pca_runtime" / row["path"]
            self.assertTrue(skill_path.is_file(), row["id"])
            text = skill_path.read_text(encoding="utf-8")
            self.assertIn("name: " + row["id"], text)

    def test_current_form_unit_variants_resolve_only_through_published_aliases(self) -> None:
        engine = PCAContextEngine(graph_rag_mode="off")
        self.assertEqual(engine.store.canonical_unit("区发改局"), "发改局")
        self.assertEqual(engine.store.canonical_unit("区文广旅体局"), "文体局")
        self.assertEqual(engine.store.canonical_unit("市生态局福田局"), "市生态局福田")
        # A shorthand without a published alias remains unresolved instead of
        # being guessed into a responsibility-bearing organization.
        self.assertIsNone(engine.store.canonical_unit("区金融服务中心"))

    def test_current_form_counterpart_and_ocr_parenthetical_variants_are_governed(self) -> None:
        engine = PCAContextEngine(graph_rag_mode="off")
        # ``规自局`` is declared by the approved city/district counterpart
        # relation, while the second form is an OCR-truncated parenthetical
        # alias.  Neither mapping is maintained in Python as a case answer.
        self.assertEqual(engine.store.canonical_unit("规自局"), "市规局福田")
        self.assertEqual(
            engine.store.canonical_unit("区三防办（区应急局"),
            "应急局",
        )

    def test_final_role_views_preserve_written_form_after_unit_normalization(self) -> None:
        engine = PCAContextEngine(graph_rag_mode="off")
        decision = {
            "decisions": [{"unit": "区发改局", "role": "lead"}],
            "lead_units": ["区发改局"],
            "co_units": ["区文广旅体局"],
            "lead_confirmation": {
                "decisions": [{"unit": "区发改局", "role": "lead"}],
                "lead_units": ["区发改局"],
            },
            "co_confirmation": {
                "decisions": [{"unit": "区文广旅体局", "role": "co"}],
                "co_units": ["区文广旅体局"],
            },
        }
        engine._runtime.normalize_decision_units(decision, engine.store)
        self.assertEqual(decision["lead_units"], ["发改局"])
        self.assertEqual(decision["co_units"], ["文体局"])
        self.assertEqual(decision["decisions"][0]["unit"], "发改局")
        self.assertEqual(decision["decisions"][0]["unit_as_written"], "区发改局")



if __name__ == "__main__":
    unittest.main()
