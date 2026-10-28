"""Auditable memory and signal contracts for the Context Engine.

The first migration used ``ContextResource`` for every kind of context.  These
small contracts make two important distinctions explicit:

* a memory is an observation about a subject that can be carried across
  sessions/channels; and
* a signal is a derived or source-side change that may trigger a new decision.

They are deliberately storage-neutral.  A production adapter can persist
them in a warehouse, event stream, or a system of record without changing the
context assembly API.
"""

from __future__ import annotations

from dataclasses import dataclass, field
from datetime import datetime
from typing import Any, Iterable, Mapping

from ..core.provenance import Provenance


def _text(value: Any, name: str) -> str:
    result = str(value or "").strip()
    if not result:
        raise ValueError(f"{name} must not be blank")
    return result


def _timestamp(value: datetime | str) -> str:
    if isinstance(value, datetime):
        return value.isoformat()
    raw = _text(value, "observed_at")
    try:
        return datetime.fromisoformat(raw.replace("Z", "+00:00")).isoformat()
    except ValueError as exc:
        raise ValueError(f"observed_at must be ISO-8601: {value!r}") from exc


def _json_safe(value: Any) -> Any:
    if value is None or isinstance(value, (str, int, float, bool)):
        return value
    if isinstance(value, (datetime,)):
        return value.isoformat()
    if isinstance(value, Mapping):
        return {str(key): _json_safe(item) for key, item in value.items()}
    if isinstance(value, (list, tuple, set, frozenset)):
        return [_json_safe(item) for item in value]
    if hasattr(value, "to_dict") and callable(value.to_dict):
        return _json_safe(value.to_dict())
    return str(value)


@dataclass(frozen=True)
class MemoryRecord:
    """A durable, subject-scoped interaction observation.

    ``content`` is intentionally opaque: adapters may store a concise
    sentence, a structured object, or a reference to an external record.  The
    source/evidence fields still make the observation auditable.
    """

    memory_id: str
    subject_id: str
    content: Any
    observed_at: datetime | str
    channel: str | None = None
    confidence: float = 1.0
    provenance: Provenance | None = None
    status: str = "asserted"
    metadata: Mapping[str, Any] = field(default_factory=dict)

    def __post_init__(self) -> None:
        object.__setattr__(self, "memory_id", _text(self.memory_id, "memory_id"))
        object.__setattr__(self, "subject_id", _text(self.subject_id, "subject_id"))
        object.__setattr__(self, "observed_at", _timestamp(self.observed_at))
        confidence = float(self.confidence)
        if not 0.0 <= confidence <= 1.0:
            raise ValueError("confidence must be between 0 and 1")
        object.__setattr__(self, "confidence", confidence)
        status = str(self.status or "").strip()
        if status not in {"asserted", "candidate", "quarantined"}:
            raise ValueError(f"unsupported memory status: {status!r}")
        object.__setattr__(self, "status", status)
        if self.provenance is not None and not isinstance(self.provenance, (Provenance, Mapping)):
            raise TypeError("provenance must be a Provenance, mapping or None")
        object.__setattr__(self, "metadata", dict(self.metadata or {}))

    def to_dict(self) -> dict[str, Any]:
        return {
            "kind": "memory",
            "id": self.memory_id,
            "subject_id": self.subject_id,
            "content": _json_safe(self.content),
            "observed_at": self.observed_at,
            "channel": self.channel,
            "confidence": self.confidence,
            "provenance": _json_safe(self.provenance),
            "status": self.status,
            "metadata": _json_safe(self.metadata),
        }


@dataclass(frozen=True)
class Signal:
    """A source or derived signal that can affect a Journey decision."""

    signal_id: str
    subject_id: str
    signal_type: str
    value: Any
    observed_at: datetime | str
    derived_from: tuple[str, ...] = ()
    confidence: float = 1.0
    provenance: Provenance | None = None
    status: str = "candidate"
    metadata: Mapping[str, Any] = field(default_factory=dict)

    def __post_init__(self) -> None:
        for name in ("signal_id", "subject_id", "signal_type"):
            object.__setattr__(self, name, _text(getattr(self, name), name))
        object.__setattr__(self, "observed_at", _timestamp(self.observed_at))
        derived = (self.derived_from,) if isinstance(self.derived_from, str) else (self.derived_from or ())
        object.__setattr__(self, "derived_from", tuple(_text(item, "derived_from") for item in derived))
        confidence = float(self.confidence)
        if not 0.0 <= confidence <= 1.0:
            raise ValueError("confidence must be between 0 and 1")
        object.__setattr__(self, "confidence", confidence)
        if self.provenance is not None and not isinstance(self.provenance, (Provenance, Mapping)):
            raise TypeError("provenance must be a Provenance, mapping or None")
        status = str(self.status or "").strip()
        if status not in {"asserted", "candidate", "quarantined"}:
            raise ValueError(f"unsupported signal status: {status!r}")
        # A signal without source provenance is allowed only as a candidate;
        # it must not silently become an asserted business fact.
        if status == "asserted" and self.provenance is None and not self.derived_from:
            raise ValueError("asserted signals require provenance or derived_from evidence")
        object.__setattr__(self, "status", status)
        object.__setattr__(self, "metadata", dict(self.metadata or {}))

    def to_dict(self) -> dict[str, Any]:
        return {
            "kind": "signal",
            "id": self.signal_id,
            "subject_id": self.subject_id,
            "signal_type": self.signal_type,
            "value": _json_safe(self.value),
            "observed_at": self.observed_at,
            "derived_from": list(self.derived_from),
            "confidence": self.confidence,
            "provenance": _json_safe(self.provenance),
            "status": self.status,
            "metadata": _json_safe(self.metadata),
        }


class SignalStore:
    """Deterministic in-memory signal index used by tests and local replay."""

    def __init__(self, signals: Iterable[Signal] = ()) -> None:
        self._signals: dict[str, Signal] = {}
        for signal in signals:
            self.add(signal)

    def add(self, signal: Signal) -> None:
        if not isinstance(signal, Signal):
            raise TypeError("signal must be a Signal instance")
        if signal.signal_id in self._signals:
            raise ValueError(f"duplicate signal id: {signal.signal_id}")
        self._signals[signal.signal_id] = signal

    def get(self, signal_id: str) -> Signal | None:
        return self._signals.get(str(signal_id or "").strip())

    def for_subject(self, subject_id: str) -> tuple[Signal, ...]:
        wanted = str(subject_id or "").strip()
        return tuple(
            self._signals[key]
            for key in sorted(self._signals)
            if self._signals[key].subject_id == wanted
        )

    def snapshot(self) -> list[dict[str, Any]]:
        return [self._signals[key].to_dict() for key in sorted(self._signals)]


__all__ = ["MemoryRecord", "Signal", "SignalStore"]
