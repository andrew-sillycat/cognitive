"""Optional deterministic relation rules supplied by an industry pack."""

from __future__ import annotations

from dataclasses import dataclass, field
from typing import Any, Iterable

from ..core.contracts import Fact, Relation
from ..core.provenance import Provenance
from ..ontology.abox import ABoxGraph
from ..ontology.tbox import TBox


@dataclass(frozen=True)
class RelationRule:
    rule_id: str
    name: str
    relation_type: str
    source_class: str
    target_class: str
    source_attributes: dict[str, Any] = field(default_factory=dict)

    def matches(self, source: Fact, target: Fact, tbox: TBox) -> bool:
        if not tbox.is_a(source.class_id, self.source_class):
            return False
        if not tbox.is_a(target.class_id, self.target_class):
            return False
        return all(source.attributes.get(key) == value for key, value in self.source_attributes.items())


class RelationRuleEngine:
    def __init__(self, tbox: TBox, rules: Iterable[RelationRule] = ()) -> None:
        self.tbox = tbox
        self.rules = tuple(rules)

    def validate(self) -> list[str]:
        issues: list[str] = []
        for rule in self.rules:
            if rule.relation_type not in self.tbox.relations:
                issues.append(f"unknown_rule_relation:{rule.relation_type}")
        return issues

    def derive(self, graph: ABoxGraph, provenance: Provenance) -> list[Relation]:
        """Derive only explicit, typed relations; never invent target IDs."""

        derived: list[Relation] = []
        facts = tuple(graph.facts.values())
        for rule in self.rules:
            for source in facts:
                for target in facts:
                    if source.fact_id == target.fact_id or not rule.matches(source, target, self.tbox):
                        continue
                    relation_id = f"derived:{rule.rule_id}:{source.fact_id}:{target.fact_id}"
                    if relation_id in graph.relations:
                        continue
                    relation = Relation(
                        relation_id,
                        rule.relation_type,
                        source.fact_id,
                        target.fact_id,
                        provenance,
                        status="candidate",
                        attributes={"rule_id": rule.rule_id},
                    )
                    if self.tbox.validate_relation(relation, source, target):
                        derived.append(relation)
        return derived


__all__ = ["RelationRule", "RelationRuleEngine"]
