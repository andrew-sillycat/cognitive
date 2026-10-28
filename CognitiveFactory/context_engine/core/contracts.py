"""Small, JSON-safe contracts shared by graph and Journey modules."""

from __future__ import annotations

from dataclasses import dataclass, field
from typing import Any, Mapping

from .provenance import Provenance, SourceKind


VALID_STATUSES = frozenset({"asserted", "candidate", "quarantined"})


def _required_id(value: str, field_name: str) -> str:
    value = str(value or "").strip()
    if not value:
        raise ValueError(f"{field_name} must not be blank")
    return value


@dataclass(frozen=True)
class Fact:
    fact_id: str
    class_id: str
    attributes: Mapping[str, Any]
    provenance: Provenance
    status: str = "asserted"

    def __post_init__(self) -> None:
        object.__setattr__(self, "fact_id", _required_id(self.fact_id, "fact_id"))
        object.__setattr__(self, "class_id", _required_id(self.class_id, "class_id"))
        if not isinstance(self.provenance, Provenance):
            raise TypeError("provenance must be a Provenance instance")
        status = str(self.status or "").strip()
        if status not in VALID_STATUSES:
            raise ValueError(f"unsupported fact status: {status!r}")
        object.__setattr__(self, "status", status)
        object.__setattr__(self, "attributes", dict(self.attributes or {}))

    def to_dict(self) -> dict[str, Any]:
        return {
            "kind": "fact",
            "id": self.fact_id,
            "class_id": self.class_id,
            "attributes": dict(self.attributes),
            "provenance": self.provenance.to_dict(),
            "status": self.status,
        }


@dataclass(frozen=True)
class Relation:
    relation_id: str
    relation_type: str
    source_id: str
    target_id: str
    provenance: Provenance
    status: str = "asserted"
    attributes: Mapping[str, Any] = field(default_factory=dict)

    def __post_init__(self) -> None:
        for field_name in ("relation_id", "relation_type", "source_id", "target_id"):
            object.__setattr__(
                self,
                field_name,
                _required_id(getattr(self, field_name), field_name),
            )
        if not isinstance(self.provenance, Provenance):
            raise TypeError("provenance must be a Provenance instance")
        status = str(self.status or "").strip()
        if status not in VALID_STATUSES:
            raise ValueError(f"unsupported relation status: {status!r}")
        object.__setattr__(self, "status", status)
        object.__setattr__(self, "attributes", dict(self.attributes or {}))

    def to_dict(self) -> dict[str, Any]:
        return {
            "kind": "relation",
            "id": self.relation_id,
            "relation_type": self.relation_type,
            "source_id": self.source_id,
            "target_id": self.target_id,
            "attributes": dict(self.attributes),
            "provenance": self.provenance.to_dict(),
            "status": self.status,
        }


__all__ = ["Fact", "Relation", "SourceKind"]
