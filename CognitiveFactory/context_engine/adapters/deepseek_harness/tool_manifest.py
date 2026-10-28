"""MCP tool schemas published by the DeepSeek Harness reference adapter."""

from __future__ import annotations

from typing import Any


def _common_properties() -> dict[str, Any]:
    return {
        "journey_id": {"type": "string", "description": "Journey instance identifier for Journey packages"},
        "session_id": {"type": "string", "description": "Trusted Harness session identifier"},
        "runtime": {"type": "object", "additionalProperties": True},
        "observation": {"type": "object", "additionalProperties": True},
        "state": {"type": "object", "additionalProperties": True},
        "disclosure_level": {"type": "integer", "minimum": 0},
        # PCA artifacts accept a complete source case (preferred), a path to
        # one, or a minimal document text envelope.  These remain optional so
        # the same MCP tool continues to serve generic Journey artifacts.
        "source_case": {"type": "object", "additionalProperties": True},
        "case": {"type": "object", "additionalProperties": True},
        "source_case_path": {"type": "string"},
        "document_text": {"type": "string"},
        "document": {"type": "object", "additionalProperties": True},
        "case_id": {"type": "string"},
        "fact_snapshot_mode": {"type": "string"},
        "assignment_events": {
            "type": "array",
            "description": "Trusted current OA/dispatch/meeting assignment events; proof closure remains runtime-governed",
            "items": {"type": "object", "additionalProperties": True},
        },
        "responsibility_data_plane_mode": {
            "type": "string",
            "enum": ["shadow", "active"],
            "description": "Per-call responsibility proof mode for PCA artifacts",
        },
        "answer_requires_closed_proof": {
            "type": "boolean",
            "description": "Active mode gate: demote confirmed roles without a closed proof",
        },
        "source_document_proof_mode": {
            "type": "string",
            "enum": ["off", "shadow", "on"],
            "description": "A/B mode for explicit E1 lead facts in the current source document",
        },
    }


def tool_manifest() -> list[dict[str, Any]]:
    common = _common_properties()
    return [
        {
            "name": "context_get",
            "title": "Get governed context",
            "description": "Return governed context for either a Journey or a PCA RoutingCase.",
            "inputSchema": _reasoning_input(common),
        },
        {
            "name": "reasoning_run",
            "title": "Run deterministic reasoning",
            "description": "Run package reasoning; PCA artifacts also accept source_case/source_case_path/document_text and return RoutingResult.",
            "inputSchema": _reasoning_input(common),
        },
        {
            "name": "reasoning_explain",
            "title": "Explain reasoning",
            "description": "Return the context selection trace; PCA artifacts can explain a supplied source case.",
            "inputSchema": _reasoning_input(common),
        },
        {
            "name": "action_propose",
            "title": "Evaluate action proposal",
            "description": "Apply deterministic ActionGuard checks to a proposal; never executes an external side effect.",
            "inputSchema": {
                "type": "object",
                "properties": {
                    "proposal": {"type": "object", "additionalProperties": True},
                    "runtime": {"type": "object", "additionalProperties": True},
                    "session_id": {"type": "string"},
                },
                "required": ["proposal"],
            },
        },
        {
            "name": "trace_submit",
            "title": "Submit trace",
            "description": "Idempotently accept a trace record for the caller-owned durable sink.",
            "inputSchema": {
                "type": "object",
                "properties": {"trace": {"type": "object", "additionalProperties": True}},
                "required": ["trace"],
            },
        },
    ]


def _reasoning_input(common: dict[str, Any]) -> dict[str, Any]:
    return {
        "type": "object",
        "properties": common,
        "anyOf": [
            {"required": ["journey_id"]},
            {"required": ["source_case"]},
            {"required": ["case"]},
            {"required": ["source_case_path"]},
            {"required": ["document_text"]},
            {"required": ["case_id"]},
        ],
    }


__all__ = ["tool_manifest"]
