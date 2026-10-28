"""ABOX graph storage with deterministic snapshots and typed edge checks."""

from __future__ import annotations

from collections import defaultdict
from typing import Iterable

from ..core.contracts import Fact, Relation
from .tbox import TBox


class ABoxGraph:
    def __init__(self, tbox: TBox) -> None:
        self.tbox = tbox
        self.facts: dict[str, Fact] = {}
        self.relations: dict[str, Relation] = {}
        self._adjacency: dict[str, set[str]] = defaultdict(set)

    def add_fact(self, fact: Fact) -> None:
        if not self.tbox.validate_fact(fact):
            raise ValueError(f"fact class is not in TBOX: {fact.class_id}")
        if fact.fact_id in self.facts:
            raise ValueError(f"duplicate fact id: {fact.fact_id}")
        self.facts[fact.fact_id] = fact

    def add_relation(self, relation: Relation) -> None:
        source = self.facts.get(relation.source_id)
        target = self.facts.get(relation.target_id)
        if source is None or target is None:
            raise ValueError(
                f"relation endpoint not found: {relation.source_id}->{relation.target_id}"
            )
        if not self.tbox.validate_relation(relation, source, target):
            raise ValueError(
                f"relation violates TBOX: {relation.relation_type} "
                f"({source.class_id}->{target.class_id})"
            )
        if relation.relation_id in self.relations:
            raise ValueError(f"duplicate relation id: {relation.relation_id}")
        self.relations[relation.relation_id] = relation
        self._adjacency[relation.source_id].add(relation.relation_id)
        self._adjacency[relation.target_id].add(relation.relation_id)

    def get_fact(self, fact_id: str) -> Fact | None:
        return self.facts.get(fact_id)

    def get_relation(self, relation_id: str) -> Relation | None:
        return self.relations.get(relation_id)

    def neighbors(
        self,
        fact_id: str,
        relation_types: Iterable[str] | None = None,
    ) -> list[tuple[Relation, str]]:
        allowed = set(relation_types) if relation_types is not None else None
        result: list[tuple[Relation, str]] = []
        for relation_id in sorted(self._adjacency.get(fact_id, ())):
            relation = self.relations[relation_id]
            if allowed is not None and relation.relation_type not in allowed:
                continue
            other = (
                relation.target_id
                if relation.source_id == fact_id
                else relation.source_id
            )
            result.append((relation, other))
        return result

    def snapshot(self) -> dict:
        return {
            "schema_version": "contextengine-abox/0.1",
            "nodes": [
                self.facts[fact_id].to_dict() for fact_id in sorted(self.facts)
            ],
            "edges": [
                self.relations[relation_id].to_dict()
                for relation_id in sorted(self.relations)
            ],
        }


__all__ = ["ABoxGraph"]
