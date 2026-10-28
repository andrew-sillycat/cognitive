"""Retail Journey TBOX: classes, attributes and typed relations."""

from __future__ import annotations

from dataclasses import dataclass
import json
from pathlib import Path
from typing import Iterable

from ..core.contracts import Fact, Relation


@dataclass(frozen=True)
class ClassSpec:
    class_id: str
    parent_id: str | None = None
    attributes: tuple[str, ...] = ()


@dataclass(frozen=True)
class RelationSpec:
    relation_type: str
    domain: str
    range: str
    transitive: bool = False


class TBox:
    """In-memory schema registry used to validate an ABOX graph."""

    def __init__(self) -> None:
        self.classes: dict[str, ClassSpec] = {}
        self.relations: dict[str, RelationSpec] = {}

    def register_class(
        self,
        class_id: str,
        parent_id: str | None = None,
        attributes: Iterable[str] = (),
    ) -> None:
        class_id = str(class_id or "").strip()
        if not class_id:
            raise ValueError("class_id must not be blank")
        if parent_id and parent_id not in self.classes:
            raise ValueError(f"unknown parent class: {parent_id}")
        if class_id in self.classes:
            raise ValueError(f"duplicate class: {class_id}")
        self.classes[class_id] = ClassSpec(
            class_id=class_id,
            parent_id=parent_id,
            attributes=tuple(dict.fromkeys(str(a).strip() for a in attributes if str(a).strip())),
        )

    def register_relation(
        self,
        relation_type: str,
        domain: str,
        range: str,
        transitive: bool = False,
    ) -> None:
        relation_type = str(relation_type or "").strip()
        if not relation_type:
            raise ValueError("relation_type must not be blank")
        if domain not in self.classes or range not in self.classes:
            raise ValueError(f"relation endpoint class is not registered: {domain}->{range}")
        if relation_type in self.relations:
            raise ValueError(f"duplicate relation: {relation_type}")
        self.relations[relation_type] = RelationSpec(
            relation_type, domain, range, bool(transitive)
        )

    def is_a(self, actual: str, expected: str) -> bool:
        current = str(actual or "").strip()
        expected = str(expected or "").strip()
        visited: set[str] = set()
        while current and current not in visited:
            if current == expected:
                return True
            visited.add(current)
            spec = self.classes.get(current)
            current = spec.parent_id if spec else ""
        return False

    def validate_fact(self, fact: Fact) -> bool:
        return isinstance(fact, Fact) and fact.class_id in self.classes

    def validate_relation(
        self,
        relation: Relation,
        source_fact: Fact | None = None,
        target_fact: Fact | None = None,
    ) -> bool:
        if not isinstance(relation, Relation):
            return False
        spec = self.relations.get(relation.relation_type)
        if spec is None:
            return False
        if source_fact is not None and not self.is_a(source_fact.class_id, spec.domain):
            return False
        if target_fact is not None and not self.is_a(target_fact.class_id, spec.range):
            return False
        return True

    def relation_spec(self, relation_type: str) -> RelationSpec:
        try:
            return self.relations[relation_type]
        except KeyError as exc:
            raise KeyError(f"unknown relation: {relation_type}") from exc

    @classmethod
    def from_directory(cls, data_dir: str | Path) -> "TBox":
        """Load the schema from EventRouting-style ``runtime/data`` files."""

        root = Path(data_dir).resolve()
        ontology_dir = root / "ontology" if (root / "ontology").is_dir() else root
        schema_path = ontology_dir / "schema.json"
        classes_path = ontology_dir / "classes.json"
        relations_path = ontology_dir / "relations.json"
        for path in (schema_path, classes_path, relations_path):
            if not path.is_file():
                raise FileNotFoundError(f"missing TBOX data file: {path}")
        schema = json.loads(schema_path.read_text(encoding="utf-8"))
        if schema.get("status") not in {"authoritative", "authoritative_projection", "active"}:
            raise ValueError(f"TBOX schema is not publishable: {schema.get('status')}")
        class_payload = json.loads(classes_path.read_text(encoding="utf-8"))
        relation_payload = json.loads(relations_path.read_text(encoding="utf-8"))
        tbox = cls()
        for row in class_payload.get("classes", []):
            tbox.register_class(
                row["id"],
                parent_id=row.get("parent"),
                attributes=row.get("attributes", ()),
            )
        for row in relation_payload.get("relations", []):
            tbox.register_relation(
                row["id"],
                row["domain"],
                row["range"],
                transitive=row.get("transitive", False),
            )
        return tbox


def retail_tbox(data_dir: str | Path | None = None) -> TBox:
    """Compatibility API that loads the auto-retail TBOX from configuration."""

    root = (
        Path(data_dir).resolve()
        if data_dir is not None
        else Path(__file__).resolve().parents[2] / "runtime" / "data"
    )
    industry_ontology = root / "industries" / "auto_retail" / "ontology"
    if (industry_ontology / "classes.json").is_file():
        return TBox.from_directory(industry_ontology)
    if (root / "ontology" / "classes.json").is_file():
        return TBox.from_directory(root)
    raise FileNotFoundError(f"auto-retail TBOX data not found under {root}")


__all__ = ["ClassSpec", "RelationSpec", "TBox", "retail_tbox"]
