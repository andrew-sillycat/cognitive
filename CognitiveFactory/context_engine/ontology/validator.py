"""TBOX/ABOX validation reports for pipeline and evaluation callers."""

from __future__ import annotations

from ..core.contracts import Fact, Relation
from .abox import ABoxGraph


def validate_fact(graph: ABoxGraph, fact: Fact) -> list[str]:
    return [] if graph.tbox.validate_fact(fact) else [f"unknown_fact_class:{fact.class_id}"]


def validate_relation(graph: ABoxGraph, relation: Relation) -> list[str]:
    source = graph.get_fact(relation.source_id)
    target = graph.get_fact(relation.target_id)
    if source is None or target is None:
        return [f"missing_relation_endpoint:{relation.relation_id}"]
    if not graph.tbox.validate_relation(relation, source, target):
        return [f"invalid_relation:{relation.relation_type}"]
    return []


def validate_graph(graph: ABoxGraph) -> list[str]:
    issues: list[str] = []
    for fact in graph.facts.values():
        issues.extend(validate_fact(graph, fact))
    for relation in graph.relations.values():
        issues.extend(validate_relation(graph, relation))
    return issues


__all__ = ["validate_fact", "validate_graph", "validate_relation"]
