from __future__ import annotations

import json
import tempfile
import unittest
from pathlib import Path

from eval.expand_source_cases import expand_case, expand_directory
from eval.attach_official_forms import (
    _explicit_routing_directives,
    attach_case,
    attach_directory,
)


class SourceCaseExpanderTests(unittest.TestCase):
    def _fixture(self, root: Path) -> tuple[Path, Path]:
        source_root = root / "source_cases"
        document_root = root / "documents"
        source_root.mkdir()
        case_id = "case-001"
        folder = document_root / f"{case_id}_sample"
        folder.mkdir(parents=True)
        (folder / "main.docx.md").write_text("主文正文", encoding="utf-8")
        (folder / "附件责任表.docx.md").write_text(
            "责任单位：区住建局。请按要求报送验收材料。", encoding="utf-8"
        )
        (folder / "公文表单.ofd.md").write_text(
            "拟办意见：请区财政局牵头。", encoding="utf-8"
        )
        payload = {
            "schema_version": "futian-structured-source-case/1.0",
            "case_id": case_id,
            "files": [{"file_id": "main", "name": "main.docx.md", "agent_input_allowed": True}],
            "source_content": {"primary_text": "主文正文"},
            "governance": {"answer_side_excluded": True},
        }
        source = source_root / f"{case_id}.source.json"
        source.write_text(json.dumps(payload, ensure_ascii=False), encoding="utf-8")
        return source, document_root

    def test_adds_route_bearing_attachment_and_excludes_form(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            source, document_root = self._fixture(Path(tmp))
            expanded = expand_case(source, document_root=document_root)
            packets = (expanded["source_content"])["attachment_evidence_packets"]
            self.assertEqual(len(packets), 1)
            self.assertIn("责任单位", packets[0]["route_bearing_sections"][0]["source_quote"])
            names = {row["name"] for row in expanded["files"]}
            self.assertIn("附件责任表.docx.md", names)
            self.assertNotIn("公文表单.ofd.md", names)
            self.assertFalse(expanded["governance"]["hidden_reference_read"])

    def test_directory_manifest_is_deterministic_and_source_only(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            source, document_root = self._fixture(Path(tmp))
            out = Path(tmp) / "expanded"
            manifest = expand_directory(source.parent, document_root=document_root, output_root=out)
            self.assertEqual(len(manifest["rows"]), 1)
            self.assertTrue((out / "manifest.json").is_file())
            written = json.loads((out / source.name).read_text(encoding="utf-8"))
            self.assertEqual(
                written["source_content"]["attachment_expansion"]["profile"],
                "governed_supporting_attachments",
            )

    def test_form_view_attaches_candidates_without_gold(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            source, document_root = self._fixture(Path(tmp))
            expanded = attach_case(source, document_root=document_root)
            self.assertEqual(len(expanded["official_form_candidates"]), 1)
            self.assertEqual(
                expanded["governance"]["derived_input_view"],
                "current_document_assignment_candidates",
            )
            self.assertFalse(expanded["governance"]["hidden_reference_read"])
            self.assertIsNone(expanded["official_form_candidates"][0]["work_item_id"])

    def test_form_directory_manifest_is_source_only(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            source, document_root = self._fixture(Path(tmp))
            out = Path(tmp) / "forms"
            manifest = attach_directory(
                source.parent,
                document_root=document_root,
                output_root=out,
            )
            self.assertEqual(manifest["rows"][0]["candidate_count"], 1)
            self.assertFalse(manifest["hidden_reference_read"])

    def test_form_directive_is_observed_without_role_inference(self) -> None:
        directives = _explicit_routing_directives(
            "拟办意见：此件呈区领导阅示，并转区督查室阅。"
        )
        self.assertEqual(directives, ["并转区督查室阅"])


if __name__ == "__main__":
    unittest.main()
