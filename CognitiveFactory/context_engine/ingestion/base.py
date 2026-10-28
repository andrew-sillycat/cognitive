"""SourceAdapter protocol and a common mapping-to-ABOX implementation."""

from __future__ import annotations

from collections.abc import Mapping
from dataclasses import dataclass
import hashlib
import json
from typing import Any, Protocol

from ..core.contracts import Fact, Relation, SourceKind
from ..core.errors import SourceAdapterError
from ..core.provenance import Provenance


@dataclass(frozen=True)
class SourceProjection:
    facts: tuple[Fact, ...]
    relations: tuple[Relation, ...]


class SourceAdapter(Protocol):
    source_kind: SourceKind

    def adapt(self, record: Mapping[str, Any]) -> SourceProjection:
        ...


def _relation_id(record: Mapping[str, Any], index: int) -> str:
    explicit = str(record.get("relation_id") or record.get("id") or "").strip()
    if explicit:
        return explicit
    encoded = json.dumps(dict(record), ensure_ascii=False, sort_keys=True, default=str)
    digest = hashlib.sha256(f"{index}:{encoded}".encode("utf-8")).hexdigest()[:12]
    return f"relation:{digest}"


def adapt_mapping(record: Mapping[str, Any], source_kind: SourceKind) -> SourceProjection:
    if not isinstance(record, Mapping):
        raise SourceAdapterError("source record must be an object")
    source_id = str(record.get("source_id") or "").strip()
    observed_at = str(record.get("observed_at") or "").strip()
    entity_id = str(record.get("entity_id") or "").strip()
    entity_type = str(record.get("entity_type") or "").strip()
    if not source_id or not observed_at:
        raise SourceAdapterError("source_id and observed_at are required")
    if bool(entity_id) != bool(entity_type):
        raise SourceAdapterError("entity_id and entity_type must be provided together")
    provenance = Provenance(
        source_id=source_id,
        source_kind=source_kind,
        observed_at=observed_at,
        locator=record.get("locator"),
        quote=record.get("quote"),
        version=record.get("version"),
        confidence=float(record.get("confidence", 1.0)),
        evidence_status=str(record.get("evidence_status") or "asserted"),
    )
    facts: list[Fact] = []
    if entity_id:
        facts.append(
            Fact(
                entity_id,
                entity_type,
                dict(record.get("attributes") or {}),
                provenance,
                status=str(record.get("fact_status") or "asserted"),
            )
        )
    relations: list[Relation] = []
    relation_source_id = entity_id
    for index, row in enumerate(record.get("relations") or ()):
        if not isinstance(row, Mapping):
            raise SourceAdapterError("each relation must be an object")
        relation_type = str(row.get("relation_type") or row.get("type") or "").strip()
        target_id = str(row.get("target_id") or row.get("target") or "").strip()
        source_id_for_relation = str(row.get("source_id") or relation_source_id).strip()
        if not relation_type or not source_id_for_relation or not target_id:
            raise SourceAdapterError("relation_type, source_id and target_id are required")
        relations.append(
            Relation(
                _relation_id(row, index),
                relation_type,
                source_id_for_relation,
                target_id,
                provenance,
                status=str(row.get("status") or "asserted"),
                attributes=dict(row.get("attributes") or {}),
            )
        )
    return SourceProjection(tuple(facts), tuple(relations))


class MappingSourceAdapter:
    source_kind: SourceKind

    def __init__(self, source_kind: SourceKind) -> None:
        self.source_kind = source_kind

    def adapt(self, record: Mapping[str, Any]) -> SourceProjection:
        return adapt_mapping(record, self.source_kind)


__all__ = ["MappingSourceAdapter", "SourceAdapter", "SourceProjection", "adapt_mapping"]
