"""MCP tool manifest for the design-time CognitiveFactory bridge."""

from __future__ import annotations

from typing import Any


def _workspace() -> dict[str, Any]:
    return {"type": "string", "description": "CognitiveFactory project workspace id"}


def tool_manifest() -> list[dict[str, Any]]:
    return [
        {
            "name": "factory_workspace_context",
            "title": "Read project workspace",
            "description": "Read the current project draft, source references, evidence and Copilot audit. Read-only.",
            "inputSchema": {"type": "object", "properties": {"workspace_id": _workspace()}, "required": ["workspace_id"]},
        },
        {
            "name": "factory_copilot",
            "title": "Ask Builder Copilot",
            "description": "Ask a project-scoped Copilot to explain, clarify or propose the next semantic-engineering step.",
            "inputSchema": {
                "type": "object",
                "properties": {"workspace_id": _workspace(), "message": {"type": "string"}, "goal": {"type": "string"}, "materials": {"type": "array", "items": {"type": "string"}}, "evidence": {"type": "array", "items": {"type": "object"}}},
                "required": ["workspace_id", "message"],
            },
        },
        {
            "name": "factory_generate_candidates",
            "title": "Generate semantic candidates",
            "description": "Generate reviewable Object/Relation/Logic/Action/Journey candidates. Candidates remain pending until a human accepts them.",
            "inputSchema": {
                "type": "object",
                "properties": {"workspace_id": _workspace(), "goal": {"type": "string"}, "materials": {"type": "array", "items": {"type": "string"}}, "evidence": {"type": "array", "items": {"type": "object"}}, "dataset_id": {"type": "string"}, "dataset_revision": {"type": "string"}, "dataset_digest": {"type": "string"}},
                "required": ["workspace_id", "goal"],
            },
        },
        {
            "name": "factory_save_draft",
            "title": "Save semantic draft",
            "description": "Save a project draft only. This never publishes a release or executes an external action.",
            "inputSchema": {"type": "object", "properties": {"workspace_id": _workspace(), "draft": {"type": "object"}}, "required": ["workspace_id", "draft"]},
        },
        {
            "name": "factory_validate_draft",
            "title": "Validate semantic draft",
            "description": "Run CognitiveFactory structural, reference or dataset validation against the current project draft.",
            "inputSchema": {"type": "object", "properties": {"workspace_id": _workspace(), "mode": {"type": "string", "enum": ["structure", "dataset", "simulate", "shadow"]}, "revision": {"type": "string"}, "input": {"type": "string"}, "facts": {"type": "object"}}, "required": ["workspace_id", "mode"]},
        },
        {
            "name": "factory_commit_checkpoint",
            "title": "Commit reviewed checkpoint",
            "description": "Create a semantic checkpoint only after the caller explicitly sets confirm=true. It is not a production release.",
            "inputSchema": {"type": "object", "properties": {"workspace_id": _workspace(), "confirm": {"type": "boolean"}, "branch": {"type": "string"}, "message": {"type": "string"}, "actor": {"type": "string"}}, "required": ["workspace_id", "confirm"]},
        },
    ]


__all__ = ["tool_manifest"]
