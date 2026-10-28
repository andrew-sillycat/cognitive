import json
from pathlib import Path
import tempfile
import unittest

from context_engine import (
    CognitiveFactory,
    PrimitiveDraft,
    PrimitiveGenerator,
    PrimitiveWorkspace,
    validate_draft,
)


class PrimitiveAuthoringTests(unittest.TestCase):
    def test_model_output_becomes_source_backed_draft(self) -> None:
        seen = {}

        def model(prompt):
            seen.update(prompt)
            return {
                "changes": [
                    {
                        "kind": "object",
                        "id": "customer",
                        "payload": {"label": "客户"},
                        "source_refs": ["doc:customer-policy"],
                        "rationale": "材料定义了客户及其属性",
                        "confidence": 0.91,
                    }
                ]
            }

        draft = PrimitiveGenerator().generate(
            "建立客户模型",
            materials=[{"id": "doc:customer-policy", "title": "客户制度"}],
            model=model,
            base_revision="rev:1",
        )

        self.assertEqual(draft.changes[0].kind, "object")
        self.assertEqual(draft.material_refs, ("doc:customer-policy",))
        self.assertEqual(seen["request"], "建立客户模型")
        self.assertIn("journey", seen["allowed_kinds"])
        self.assertTrue(validate_draft(draft).valid)

    def test_factory_can_save_load_and_review_draft(self) -> None:
        factory = CognitiveFactory()
        draft = factory.generate_primitives(
            "建立拟办事项",
            materials=[{"id": "doc:1"}],
            draft_id="draft:1",
        )
        self.assertTrue(factory.validate_primitive_draft(draft).valid)
        with tempfile.TemporaryDirectory() as directory:
            path = factory.save_primitive_draft(draft, Path(directory) / "draft.json")
            loaded = factory.load_primitive_draft(path)
        self.assertEqual(loaded.to_dict(), draft.to_dict())
        reviewed = factory.review_primitive_draft(
            loaded, approved=True, reviewer="user:1", note="确认候选对象"
        )
        self.assertEqual(reviewed.status, "approved")
        self.assertEqual(reviewed.reviewer, "user:1")

    def test_invalid_ai_change_is_blocked_from_approval(self) -> None:
        factory = CognitiveFactory()
        draft = PrimitiveDraft.from_mapping(
            {
                "draft_id": "draft:invalid",
                "request": "建立对象",
                "changes": [
                    {
                        "kind": "object",
                        "id": "object:1",
                        "payload": {"label": "对象"},
                        "origin": "ai",
                    }
                ],
            }
        )
        report = validate_draft(draft)
        self.assertFalse(report.valid)
        self.assertIn("source_refs_missing", {issue.code for issue in report.errors})
        with self.assertRaises(Exception):
            factory.review_primitive_draft(draft, approved=True, reviewer="user:1")

    def test_human_crud_change_can_be_source_free(self) -> None:
        draft = PrimitiveDraft.from_mapping(
            {
                "draft_id": "draft:manual",
                "request": "人工修正对象",
                "changes": [
                    {
                        "kind": "property",
                        "id": "customer.level",
                        "origin": "human",
                        "payload": {"type": "string"},
                        "rationale": "业务人员确认字段",
                    }
                ],
            }
        )
        self.assertTrue(validate_draft(draft).valid)

    def test_approved_draft_updates_workspace_and_keeps_provenance(self) -> None:
        factory = CognitiveFactory()
        workspace = PrimitiveWorkspace("solution:futian")
        draft = PrimitiveDraft.from_mapping(
            {
                "draft_id": "draft:object",
                "request": "建立拟办事项",
                "status": "approved",
                "changes": [
                    {
                        "kind": "object",
                        "id": "routing_case",
                        "payload": {"label": "拟办事项"},
                        "origin": "human",
                        "rationale": "确认业务对象",
                    }
                ],
            }
        )
        updated = factory.apply_primitive_draft(workspace, draft)
        record = updated.primitives["object"]["routing_case"]
        self.assertEqual(record["label"], "拟办事项")
        self.assertEqual(record["_authoring"]["origin"], "human")
        self.assertNotEqual(updated.revision, workspace.revision)
        with tempfile.TemporaryDirectory() as directory:
            path = factory.save_primitive_workspace(updated, Path(directory) / "workspace.json")
            loaded = factory.load_primitive_workspace(path)
        self.assertEqual(loaded.to_dict(), updated.to_dict())

    def test_unapproved_draft_cannot_update_workspace_by_default(self) -> None:
        workspace = PrimitiveWorkspace("solution:test")
        draft = PrimitiveGenerator().generate("建立客户对象", materials=[{"id": "doc:1"}])
        with self.assertRaises(ValueError):
            workspace.apply(draft)

    def test_blank_workspace_can_start_from_user_request(self) -> None:
        draft = PrimitiveGenerator().generate("建立客户对象")
        self.assertTrue(validate_draft(draft).valid)
        self.assertTrue(draft.changes[0].source_refs[0].startswith("request:"))


if __name__ == "__main__":
    unittest.main()
