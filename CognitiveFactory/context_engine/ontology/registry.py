"""Runtime registry that exposes one active TBOX and its metadata."""

from __future__ import annotations

from dataclasses import dataclass
from pathlib import Path
from typing import Any

from .loader import load_industry_json, load_tbox
from .tbox import TBox


@dataclass(frozen=True)
class OntologyRegistry:
    tbox: TBox
    revision: str
    metadata: dict[str, Any]

    @classmethod
    def from_data_dir(cls, data_dir: str | Path) -> "OntologyRegistry":
        root = Path(data_dir)
        metadata = load_industry_json(root, "ontology/schema.json")
        return cls(
            tbox=load_tbox(root),
            revision=str(metadata.get("revision") or ""),
            metadata=metadata,
        )

    def has_class(self, class_id: str) -> bool:
        return class_id in self.tbox.classes

    def has_relation(self, relation_type: str) -> bool:
        return relation_type in self.tbox.relations


__all__ = ["OntologyRegistry"]
