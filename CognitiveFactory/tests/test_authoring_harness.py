import unittest

from context_engine.adapters.authoring_harness.manifest import tool_manifest
from context_engine.adapters.authoring_harness.server import AuthoringHarnessServer


class FakeFactoryClient:
    def __init__(self):
        self.calls = []

    def workspace_context(self, workspace_id):
        self.calls.append(("context", workspace_id))
        return {"workspace_id": workspace_id, "draft": {"cognitions": []}}

    def copilot(self, workspace_id, payload):
        self.calls.append(("copilot", workspace_id, payload))
        return {"workspace_id": workspace_id, "message": "补充证据", "next_actions": ["运行校验"]}

    def candidates(self, workspace_id, payload):
        self.calls.append(("candidates", workspace_id, payload))
        return {"workspace_id": workspace_id, "candidates": []}

    def save_draft(self, workspace_id, draft):
        self.calls.append(("save", workspace_id, draft))
        return None

    def validate(self, workspace_id, payload):
        self.calls.append(("validate", workspace_id, payload))
        return {"status": "passed"}

    def commit_checkpoint(self, workspace_id, payload):
        self.calls.append(("commit", workspace_id, payload))
        return {"commit_id": "commit-test"}


class AuthoringHarnessTests(unittest.TestCase):
    def test_manifest_exposes_design_time_tools(self):
        names = {item["name"] for item in tool_manifest()}
        self.assertEqual(
            names,
            {
                "factory_workspace_context",
                "factory_copilot",
                "factory_generate_candidates",
                "factory_save_draft",
                "factory_validate_draft",
                "factory_commit_checkpoint",
            },
        )

    def test_copilot_is_scoped_to_workspace(self):
        client = FakeFactoryClient()
        server = AuthoringHarnessServer(client, default_workspace_id="ws-default")
        result = server.dispatch("factory_copilot", {"message": "下一步", "goal": "合同评审"})
        self.assertEqual(result["workspace_id"], "ws-default")
        self.assertEqual(client.calls[0][0:2], ("copilot", "ws-default"))
        self.assertEqual(client.calls[0][2]["message"], "下一步")

    def test_checkpoint_requires_explicit_confirmation(self):
        server = AuthoringHarnessServer(FakeFactoryClient(), default_workspace_id="ws-1")
        with self.assertRaisesRegex(ValueError, "confirm=true"):
            server.dispatch("factory_commit_checkpoint", {"confirm": False})
        result = server.dispatch("factory_commit_checkpoint", {"confirm": True})
        self.assertFalse(result["published"])
        self.assertEqual(result["result"]["commit_id"], "commit-test")

    def test_unknown_workspace_is_rejected(self):
        server = AuthoringHarnessServer(FakeFactoryClient())
        with self.assertRaisesRegex(ValueError, "workspace_id is required"):
            server.dispatch("factory_workspace_context", {})


if __name__ == "__main__":
    unittest.main()
