"""Helpers for exposing graph walks as explainable traces."""

from __future__ import annotations


def trace_subgraph(result: dict) -> tuple[dict, ...]:
    return tuple(result.get("trace", ()))


def trace_summary(result: dict) -> dict[str, int]:
    traces = trace_subgraph(result)
    return {
        "seed_count": len(traces),
        "walked_edge_count": sum(len(item.get("walked_edges", ())) for item in traces),
        "missing_edge_count": sum(len(item.get("expected_but_missing", ())) for item in traces),
    }


__all__ = ["trace_subgraph", "trace_summary"]
