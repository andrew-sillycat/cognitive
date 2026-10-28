"""Domain-neutral graph projection adapted from EventRouting's source graph.

The projector deliberately knows nothing about customers or departments.  It
only enforces the boundary between a source assertion and the ABOX graph.
"""

from __future__ import annotations

from collections.abc import Mapping
from typing import Any

from ..core.contracts import Fact, Relation
from ..ontology.abox import ABoxGraph


FORBIDDEN_KEYS = frozenset(
    {
        "gold",
        "reference",
        "resolved_roles",
        "expected_roles",
        "expected_document_lead",
        "required_units",
    }
)


def _assert_no_forbidden(value: Any) -> None:
    if isinstance(value, Mapping):
        for key, nested in value.items():
            if str(key).lower() in FORBIDDEN_KEYS:
                raise ValueError(f"answer-side field is not allowed in ContextEngine: {key}")
            _assert_no_forbidden(nested)
    elif isinstance(value, (list, tuple)):
        for nested in value:
            _assert_no_forbidden(nested)


def gate_evidence(item: Mapping[str, Any]) -> str:
    """Return ``eligible`` when a candidate has source-side evidence.

    The first three fields mirror EventRouting's candidate gate.  The source
    envelope used by ContextEngine is also accepted: a non-empty source ID and
    observation time are sufficient for CDC/business records without quotes.
    """

    evidence_status = str(item.get("evidence_status") or "").strip()
    if evidence_status == "quarantined":
        return "review_only"
    if item.get("source_tiers") or item.get("include_rules"):
        return "eligible"
    quotes = item.get("evidence_quotes") or []
    if quotes and str(quotes[0]).strip():
        return "eligible"
    provenance = item.get("provenance")
    if isinstance(provenance, Mapping):
        if str(provenance.get("source_id") or "").strip() and str(
            provenance.get("observed_at") or ""
        ).strip():
            return "eligible"
    if str(item.get("source_id") or "").strip() and str(item.get("observed_at") or "").strip():
        return "eligible"
    return "review_only"


class GraphProjector:
    """Project already-normalized facts and relations into an ABOX graph."""

    def __init__(self, graph: ABoxGraph) -> None:
        self.graph = graph

    def project_fact(self, fact: Fact) -> Fact:
        _assert_no_forbidden(fact.to_dict())
        self.graph.add_fact(fact)
        return fact

    def project_relation(self, relation: Relation) -> Relation:
        _assert_no_forbidden(relation.to_dict())
        self.graph.add_relation(relation)
        return relation


__all__ = ["FORBIDDEN_KEYS", "GraphProjector", "gate_evidence"]
