"""Versioned request/response helpers for the Harness adapter."""

from __future__ import annotations

from typing import Any, Mapping


PROTOCOL_VERSION = "cognitive-runtime/1.0"


def _text(value: Any, name: str, *, required: bool = True) -> str:
    result = str(value or "").strip()
    if required and not result:
        raise ValueError("%s is required" % name)
    return result


def request_context(arguments: Mapping[str, Any], *, artifact_id: str, artifact_digest: str, knowledge_release: str) -> dict[str, Any]:
    """Normalize trusted adapter metadata and model-visible request fields."""

    if not isinstance(arguments, Mapping):
        raise TypeError("tool arguments must be an object")
    return {
        "protocol_version": PROTOCOL_VERSION,
        "artifact_id": artifact_id,
        "artifact_digest": artifact_digest,
        "knowledge_release": knowledge_release,
        "session_id": _text(arguments.get("session_id") or "mcp-session", "session_id"),
        "journey_id": _text(arguments.get("journey_id"), "journey_id"),
        "runtime": dict(arguments.get("runtime") or {}),
        "observation": dict(arguments.get("observation") or {}),
        "state": dict(arguments.get("state") or {}),
        "disclosure_level": arguments.get("disclosure_level"),
        # The reference sidecar has no caller identity provider.  It is
        # intentionally explicit so production integration cannot mistake
        # this development default for a trusted permission context.
        "permission_context": {"source": "reference-sidecar", "trusted": False},
    }


def envelope(payload: Mapping[str, Any], *, trace_ref: str | None = None) -> dict[str, Any]:
    result = dict(payload)
    result.setdefault("protocol_version", PROTOCOL_VERSION)
    if trace_ref:
        result["trace_ref"] = trace_ref
    return result


__all__ = ["PROTOCOL_VERSION", "envelope", "request_context"]
