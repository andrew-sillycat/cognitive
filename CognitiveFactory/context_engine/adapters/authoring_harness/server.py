"""MCP stdio bridge for design-time CognitiveFactory authoring.

The bridge is intentionally thin: a Harness can discover one stable tool
surface while the Go service remains the authority for workspace state,
evidence, validation, commits and release gates.
"""

from __future__ import annotations

import argparse
import json
import sys
from collections.abc import Mapping
from typing import Any

from .client import FactoryAuthoringClient
from .manifest import tool_manifest

MCP_PROTOCOL_VERSION = "2025-06-18"


def _text_result(value: Any) -> dict[str, Any]:
    return {"content": [{"type": "text", "text": json.dumps(value, ensure_ascii=False, sort_keys=True)}], "structuredContent": value}


class AuthoringHarnessServer:
    def __init__(self, client: FactoryAuthoringClient | None = None, *, default_workspace_id: str = "") -> None:
        self.client = client or FactoryAuthoringClient()
        self.default_workspace_id = default_workspace_id

    @staticmethod
    def _workspace(arguments: Mapping[str, Any], default: str = "") -> str:
        workspace_id = str(arguments.get("workspace_id") or default).strip()
        if not workspace_id:
            raise ValueError("workspace_id is required")
        return workspace_id

    def dispatch(self, name: str, arguments: Mapping[str, Any]) -> Mapping[str, Any]:
        if not isinstance(arguments, Mapping):
            raise TypeError("tool arguments must be an object")
        workspace_id = self._workspace(arguments, self.default_workspace_id)
        if name == "factory_workspace_context":
            return self.client.workspace_context(workspace_id)
        if name == "factory_copilot":
            message = str(arguments.get("message") or "").strip()
            if not message:
                raise ValueError("message is required")
            payload = {key: arguments[key] for key in ("message", "goal", "materials", "evidence") if key in arguments}
            return self.client.copilot(workspace_id, payload)
        if name == "factory_generate_candidates":
            goal = str(arguments.get("goal") or "").strip()
            if not goal:
                raise ValueError("goal is required")
            payload = {key: arguments[key] for key in ("goal", "materials", "evidence", "dataset_id", "dataset_revision", "dataset_digest") if key in arguments}
            return self.client.candidates(workspace_id, payload)
        if name == "factory_save_draft":
            draft = arguments.get("draft")
            if not isinstance(draft, Mapping):
                raise ValueError("draft must be an object")
            return {"status": "draft_saved", "result": self.client.save_draft(workspace_id, draft), "published": False}
        if name == "factory_validate_draft":
            mode = str(arguments.get("mode") or "").strip()
            if mode not in {"structure", "dataset", "simulate", "shadow"}:
                raise ValueError("mode must be structure, dataset, simulate or shadow")
            payload = {key: arguments[key] for key in ("mode", "revision", "input", "facts") if key in arguments}
            return self.client.validate(workspace_id, payload)
        if name == "factory_commit_checkpoint":
            if arguments.get("confirm") is not True:
                raise ValueError("commit checkpoint requires explicit confirm=true")
            payload = {"branch": arguments.get("branch", "main"), "message": arguments.get("message", "保存 Harness 语义检查点"), "actor": arguments.get("actor", "authoring-harness")}
            return {"status": "checkpoint_committed", "published": False, "result": self.client.commit_checkpoint(workspace_id, payload)}
        raise ValueError("unknown tool: %s" % name)

    def serve(self) -> None:
        for line in sys.stdin:
            if not line.strip():
                continue
            request_id: Any = None
            try:
                request = json.loads(line)
                if not isinstance(request, Mapping):
                    raise ValueError("request must be an object")
                request_id = request.get("id")
                method = request.get("method")
                params = request.get("params") or {}
                if method == "initialize":
                    result: Any = {"protocolVersion": params.get("protocolVersion", MCP_PROTOCOL_VERSION), "capabilities": {"tools": {"listChanged": False}}, "serverInfo": {"name": "cognitivefactory-authoring", "version": "0.1.0"}}
                elif method == "notifications/initialized":
                    continue
                elif method == "tools/list":
                    result = {"tools": tool_manifest()}
                elif method == "tools/call":
                    result = _text_result(self.dispatch(str(params.get("name") or ""), params.get("arguments") or {}))
                elif method == "ping":
                    result = {}
                else:
                    if request_id is None:
                        continue
                    raise ValueError("unsupported MCP method: %s" % method)
                if request_id is not None:
                    sys.stdout.write(json.dumps({"jsonrpc": "2.0", "id": request_id, "result": result}, ensure_ascii=False, separators=(",", ":")) + "\n")
                    sys.stdout.flush()
            except Exception as exc:
                if request_id is not None:
                    sys.stdout.write(json.dumps({"jsonrpc": "2.0", "id": request_id, "error": {"code": -32000, "message": str(exc)}}, ensure_ascii=False, separators=(",", ":")) + "\n")
                    sys.stdout.flush()


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description="CognitiveFactory design-time MCP bridge")
    parser.add_argument("--base-url", default=None, help="CognitiveFactory service URL")
    parser.add_argument("--workspace-id", default="", help="default project workspace id")
    parser.add_argument("--timeout", type=float, default=30.0, help="service request timeout in seconds")
    args = parser.parse_args(argv)
    AuthoringHarnessServer(FactoryAuthoringClient(args.base_url, timeout=args.timeout), default_workspace_id=args.workspace_id).serve()
    return 0


if __name__ == "__main__":
    raise SystemExit(main())


__all__ = ["AuthoringHarnessServer", "main"]
