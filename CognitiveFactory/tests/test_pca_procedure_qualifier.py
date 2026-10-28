from __future__ import annotations

import json
from pathlib import Path
import sys
import unittest


ROOT = Path(__file__).resolve().parents[1]
SCRIPTS = ROOT / "pca_runtime" / "scripts"
if str(SCRIPTS) not in sys.path:
    sys.path.insert(0, str(SCRIPTS))

from authority_function_engine import (  # noqa: E402
    AuthorityFunctionEngine,
    compile_work_item_fact,
    PublishedObjectCatalog,
)
from procedure_qualifier import apply_procedure_qualifier, qualify_work_item  # noqa: E402


CATALOG_PATH = (
    ROOT
    / "runtime"
    / "data"
    / "industries"
    / "pca-context-engine"
    / "ontology"
    / "procedure_qualifiers.json"
)


def _catalog() -> dict:
    return json.loads(CATALOG_PATH.read_text(encoding="utf-8"))


def _item(text: str, *, quote: str | None = None) -> dict:
    return {
        "work_item_id": "WI-001",
        "obligation_text": text,
        "actions": [],
        "deliverables": [],
        "process_stage": [],
        "applicability_status": "current_required",
        "modality": "must",
        "evidence_refs": [{
            "evidence_id": "EV-001",
            "locator": "main#p1",
            "quote": quote if quote is not None else text,
        }],
    }


class ProcedureQualifierTests(unittest.TestCase):
    def test_shadow_records_exact_source_backed_match_without_changing_stage(self) -> None:
        item = _item("请组织开展竣工验收并反馈结果")
        receipt = qualify_work_item(item, _catalog(), mode="shadow")
        self.assertEqual(receipt["status"], "matched")
        self.assertEqual(item["procedure_ref"], "procedure:completion-acceptance")
        self.assertEqual(item["procedure_evidence_ref"], "EV-001")
        self.assertEqual(item["process_stage"], [])
        self.assertEqual(item["procedure_qualifier_effect"], "shadow")

    def test_active_adds_one_stage_and_exact_authority_discriminator(self) -> None:
        item = _item("请组织开展竣工验收并反馈结果")
        receipt = qualify_work_item(item, _catalog(), mode="active")
        self.assertTrue(receipt["stage_injected"])
        self.assertEqual(item["process_stage"], ["验收"])
        fact = compile_work_item_fact(item, PublishedObjectCatalog({}))
        self.assertEqual(fact["程序权责阶段"], ["验收移交"])
        self.assertEqual(fact["程序限定证据"], "EV-001")

    def test_shadow_never_enters_authority_stage(self) -> None:
        item = _item("请组织开展竣工验收并反馈结果")
        qualify_work_item(item, _catalog(), mode="shadow")
        fact = compile_work_item_fact(item, PublishedObjectCatalog({}))
        self.assertEqual(fact["程序权责阶段"], [])

    def test_active_authority_stage_can_close_only_the_matching_function_stage(self) -> None:
        engine = AuthorityFunctionEngine(
            {"functions": []},
            {},
            {},
        )
        fact = {"程序阶段": [], "程序权责阶段": ["验收移交"]}
        matched, paths = engine._stage_match(fact, {"适用阶段": ["验收移交"]})
        rejected, _ = engine._stage_match(fact, {"适用阶段": ["审核审批"]})
        self.assertTrue(matched)
        self.assertEqual(paths, ["验收移交"])
        self.assertFalse(rejected)

    def test_text_match_without_evidence_binding_does_not_qualify(self) -> None:
        item = _item("请办理施工许可", quote="请推进项目建设")
        receipt = qualify_work_item(item, _catalog(), mode="active")
        self.assertEqual(receipt["status"], "evidence_missing")
        self.assertNotIn("procedure_ref", item)
        self.assertEqual(item["process_stage"], [])

    def test_independent_multiple_procedures_are_ambiguous(self) -> None:
        item = _item("请办理施工许可并组织竣工验收")
        receipt = qualify_work_item(item, _catalog(), mode="active")
        self.assertEqual(receipt["status"], "ambiguous")
        self.assertNotIn("procedure_ref", item)

    def test_off_is_a_clean_control_and_catalog_never_enters_packet(self) -> None:
        packet = {"work_items": [_item("请组织开展竣工验收并反馈结果")]}
        receipt = apply_procedure_qualifier(packet, _catalog(), mode="off")
        self.assertEqual(receipt["mode"], "off")
        self.assertFalse(receipt["catalog_injected_into_prompt"])
        self.assertNotIn("procedure_ref", packet["work_items"][0])
        self.assertNotIn("procedures", packet)


if __name__ == "__main__":
    unittest.main()
