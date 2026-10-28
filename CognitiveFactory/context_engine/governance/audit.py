"""Small JSON audit trace used at the context/orchestration boundary."""

from __future__ import annotations

from dataclasses import dataclass, field
from datetime import datetime, timezone
import json
from typing import Any, Mapping, Optional


def _safe(value: Any) -> Any:
    if value is None or isinstance(value, (str, int, float, bool)):
        return value
    if isinstance(value, Mapping):
        return {str(key): _safe(item) for key, item in value.items()}
    if isinstance(value, (list, tuple, set, frozenset)):
        return [_safe(item) for item in value]
    if hasattr(value, "to_dict") and callable(value.to_dict):
        return _safe(value.to_dict())
    if hasattr(value, "isoformat") and callable(value.isoformat):
        return value.isoformat()
    return str(value)


@dataclass(frozen=True)
class TraceEvent:
    """One explainable event in a run (selection, gate, action or outcome)."""

    event_id: str
    kind: str
    payload: Mapping[str, Any] = field(default_factory=dict)
    occurred_at: str = ""

    def __post_init__(self) -> None:
        event_id = str(self.event_id or "").strip()
        kind = str(self.kind or "").strip()
        if not event_id or not kind:
            raise ValueError("event_id and kind must not be blank")
        object.__setattr__(self, "event_id", event_id)
        object.__setattr__(self, "kind", kind)
        object.__setattr__(self, "payload", _safe(dict(self.payload or {})))
        occurred = str(self.occurred_at or "").strip()
        if not occurred:
            occurred = datetime.now(timezone.utc).isoformat()
        object.__setattr__(self, "occurred_at", occurred)

    def to_dict(self) -> dict[str, Any]:
        return {
            "event_id": self.event_id,
            "kind": self.kind,
            "payload": _safe(self.payload),
            "occurred_at": self.occurred_at,
        }


@dataclass
class AuditTrace:
    """Append-only-in-use trace; callers can serialize it at each checkpoint."""

    trace_id: str
    journey_id: str
    context_revision: str = ""
    events: list[TraceEvent] = field(default_factory=list)

    def __post_init__(self) -> None:
        self.trace_id = str(self.trace_id or "").strip()
        self.journey_id = str(self.journey_id or "").strip()
        if not self.trace_id or not self.journey_id:
            raise ValueError("trace_id and journey_id must not be blank")
        self.context_revision = str(self.context_revision or "").strip()
        self.events = list(self.events or [])

    def record(self, kind: str, payload: Optional[Mapping[str, Any]] = None, *, event_id: Optional[str] = None, occurred_at: str = "") -> TraceEvent:
        event = TraceEvent(
            event_id=event_id or "%s:%d" % (self.trace_id, len(self.events) + 1),
            kind=kind,
            payload=payload or {},
            occurred_at=occurred_at,
        )
        self.events.append(event)
        return event

    def to_dict(self) -> dict[str, Any]:
        return {
            "schema_version": "contextengine-audit-trace/1.0",
            "trace_id": self.trace_id,
            "journey_id": self.journey_id,
            "context_revision": self.context_revision,
            "events": [event.to_dict() for event in self.events],
        }

    def to_json(self, **kwargs: Any) -> str:
        options = {"ensure_ascii": False, "sort_keys": True}
        options.update(kwargs)
        return json.dumps(self.to_dict(), **options)


__all__ = ["AuditTrace", "TraceEvent"]
