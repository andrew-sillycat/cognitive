"""Source evidence carried by every fact and relation."""

from __future__ import annotations

from dataclasses import dataclass
from datetime import datetime
from enum import Enum
from typing import Any


class SourceKind(str, Enum):
    """Closed set of input channels supported by the first runtime slice."""

    CDC = "cdc"
    BUSINESS_PULL = "business_pull"
    DIALOGUE = "dialogue"
    MANUAL_CARD = "manual_card"


def _normalize_timestamp(value: datetime | str) -> str:
    if isinstance(value, datetime):
        return value.isoformat()
    raw = str(value or "").strip()
    if not raw:
        raise ValueError("observed_at must not be blank")
    try:
        parsed = datetime.fromisoformat(raw.replace("Z", "+00:00"))
    except ValueError as exc:
        raise ValueError(f"observed_at must be ISO-8601: {value!r}") from exc
    return parsed.isoformat()


@dataclass(frozen=True)
class Provenance:
    """Traceability metadata for a source-side assertion.

    ``quote`` and ``locator`` are deliberately optional because CDC and
    business-pull records may not have a text span.  The source identity,
    observation time, version and evidence status are always required.
    """

    source_id: str
    source_kind: SourceKind | str
    observed_at: datetime | str
    locator: str | None = None
    quote: str | None = None
    version: str | None = None
    confidence: float = 1.0
    evidence_status: str = "asserted"

    def __post_init__(self) -> None:
        source_id = str(self.source_id or "").strip()
        if not source_id:
            raise ValueError("source_id must not be blank")
        try:
            source_kind = (
                self.source_kind
                if isinstance(self.source_kind, SourceKind)
                else SourceKind(str(self.source_kind))
            )
        except ValueError as exc:
            raise ValueError(f"unsupported source_kind: {self.source_kind!r}") from exc
        confidence = float(self.confidence)
        if not 0.0 <= confidence <= 1.0:
            raise ValueError("confidence must be between 0 and 1")
        status = str(self.evidence_status or "").strip()
        if status not in {"asserted", "candidate", "quarantined"}:
            raise ValueError(f"unsupported evidence_status: {status!r}")
        object.__setattr__(self, "source_id", source_id)
        object.__setattr__(self, "source_kind", source_kind)
        object.__setattr__(self, "observed_at", _normalize_timestamp(self.observed_at))
        object.__setattr__(self, "confidence", confidence)
        object.__setattr__(self, "evidence_status", status)

    def to_dict(self) -> dict[str, Any]:
        return {
            "source_id": self.source_id,
            "source_kind": self.source_kind.value,
            "observed_at": self.observed_at,
            "locator": self.locator,
            "quote": self.quote,
            "version": self.version,
            "confidence": self.confidence,
            "evidence_status": self.evidence_status,
        }
