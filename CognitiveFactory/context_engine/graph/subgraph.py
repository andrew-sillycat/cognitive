"""Bounded, deterministic ABOX subgraph queries with an audit trace."""

from __future__ import annotations

from collections import deque
from collections.abc import Iterable

from ..ontology.abox import ABoxGraph


def query_subgraph(
    graph: ABoxGraph,
    seed_ids: Iterable[str],
    *,
    hops: int = 2,
    allowed_relations: Iterable[str] | None = None,
) -> dict:
    """Return the induced subgraph around seeds, never exceeding two hops."""

    if not isinstance(hops, int) or hops < 0 or hops > 2:
        raise ValueError("hops must be an integer between 0 and 2")
    seeds = list(dict.fromkeys(str(seed).strip() for seed in seed_ids if str(seed).strip()))
    allowed = set(allowed_relations) if allowed_relations is not None else None
    selected: set[str] = set()
    traces: list[dict] = []
    warnings: list[str] = []

    for seed in seeds:
        if graph.get_fact(seed) is None:
            warnings.append(f"seed_not_found:{seed}")
            traces.append({"seed": seed, "walked_edges": [], "expected_but_missing": []})
            continue
        distance = {seed: 0}
        queue: deque[str] = deque([seed])
        walked: list[dict] = []
        missing: list[dict] = []
        while queue:
            current = queue.popleft()
            selected.add(current)
            if distance[current] >= hops:
                continue
            for relation, neighbor in graph.neighbors(current):
                if relation.status == "quarantined":
                    missing.append(
                        {
                            "relation_id": relation.relation_id,
                            "relation_type": relation.relation_type,
                            "reason": "quarantined",
                        }
                    )
                    continue
                if allowed is not None and relation.relation_type not in allowed:
                    missing.append(
                        {
                            "relation_id": relation.relation_id,
                            "relation_type": relation.relation_type,
                            "reason": "filtered_by_allowlist",
                        }
                    )
                    continue
                if graph.get_fact(neighbor) is None or graph.get_fact(neighbor).status == "quarantined":
                    continue
                walked.append(
                    {
                        "relation_id": relation.relation_id,
                        "relation_type": relation.relation_type,
                        "from": current,
                        "to": neighbor,
                        "distance": distance[current] + 1,
                    }
                )
                if neighbor not in distance:
                    distance[neighbor] = distance[current] + 1
                    queue.append(neighbor)
        traces.append(
            {
                "seed": seed,
                "walked_edges": sorted(
                    walked,
                    key=lambda row: (
                        row["distance"],
                        row["relation_type"],
                        row["relation_id"],
                        row["from"],
                        row["to"],
                    ),
                ),
                "expected_but_missing": sorted(
                    missing,
                    key=lambda row: (row["relation_type"], row["relation_id"], row["reason"]),
                ),
            }
        )

    edges = [
        relation
        for relation in graph.relations.values()
        if relation.status != "quarantined"
        and relation.source_id in selected
        and relation.target_id in selected
        and (allowed is None or relation.relation_type in allowed)
    ]
    return {
        "schema_version": "contextengine-subgraph/0.1",
        "query": {"seed_ids": seeds, "hops": hops, "allowed_relations": sorted(allowed) if allowed is not None else None},
        "nodes": [graph.facts[node_id].to_dict() for node_id in sorted(selected)],
        "edges": [relation.to_dict() for relation in sorted(edges, key=lambda item: item.relation_id)],
        "trace": traces,
        "warnings": sorted(dict.fromkeys(warnings)),
    }


__all__ = ["query_subgraph"]
