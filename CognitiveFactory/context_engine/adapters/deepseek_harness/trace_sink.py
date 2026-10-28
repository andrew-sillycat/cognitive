"""Small idempotent trace sink used by the reference MCP adapter."""

from __future__ import annotations

from typing import Any, Mapping


class TraceSink:
    """Keep submitted traces process-local until a durable sink is configured."""

    def __init__(self) -> None:
        self._traces: dict[str, dict[str, Any]] = {}

    def submit(self, trace: Mapping[str, Any]) -> dict[str, Any]:
        if not isinstance(trace, Mapping):
            raise TypeError("trace must be an object")
        trace_id = str(trace.get("trace_ref") or trace.get("trace_id") or "").strip()
        if not trace_id:
            raise ValueError("trace_ref is required")
        row = dict(trace)
        existing = self._traces.get(trace_id)
        if existing is not None and existing != row:
            raise ValueError("conflicting trace_ref: %s" % trace_id)
        self._traces.setdefault(trace_id, row)
        return {"trace_ref": trace_id, "status": "accepted", "duplicate": existing is not None}


__all__ = ["TraceSink"]
