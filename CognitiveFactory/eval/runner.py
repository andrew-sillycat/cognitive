"""Reusable evaluation runner; domain cases stay in manifests and gold data."""

from __future__ import annotations

from collections.abc import Callable, Iterable, Mapping
from typing import Any

from .metrics import evaluate_journey


class EvaluationRunner:
    def __init__(self, predictor: Callable[[Mapping[str, Any]], Mapping[str, Any]]) -> None:
        self.predictor = predictor

    def run(self, cases: Iterable[Mapping[str, Any]]) -> dict[str, Any]:
        results = []
        for case in cases:
            expected = dict(case.get("expected") or {})
            actual = dict(self.predictor(case))
            results.append({
                "case_id": case.get("case_id"),
                "metrics": evaluate_journey(expected, actual),
            })
        return {"case_count": len(results), "cases": results}


__all__ = ["EvaluationRunner"]
