"""Small, deterministic business metrics for Journey evaluations."""

from __future__ import annotations

from collections.abc import Iterable


def exact_accuracy(expected: object, actual: object) -> float:
    return 1.0 if expected == actual else 0.0


def set_precision_recall(expected: Iterable[str], actual: Iterable[str]) -> dict[str, float | int]:
    expected_set = {str(item) for item in expected}
    actual_set = {str(item) for item in actual}
    true_positive = len(expected_set & actual_set)
    false_positive = len(actual_set - expected_set)
    false_negative = len(expected_set - actual_set)
    precision = true_positive / len(actual_set) if actual_set else (1.0 if not expected_set else 0.0)
    recall = true_positive / len(expected_set) if expected_set else 1.0
    return {
        "true_positive": true_positive,
        "false_positive": false_positive,
        "false_negative": false_negative,
        "precision": precision,
        "recall": recall,
    }


def evaluate_journey(expected: dict, actual: dict) -> dict:
    expected_context = set(expected.get("context_keys", ()))
    actual_context = set(actual.get("context_keys", ()))
    context_coverage = (
        len(expected_context & actual_context) / len(expected_context)
        if expected_context
        else 1.0
    )
    return {
        "stage_accuracy": exact_accuracy(expected.get("stage"), actual.get("stage")),
        "step_accuracy": exact_accuracy(expected.get("step"), actual.get("step")),
        "intent": set_precision_recall(expected.get("intent_ids", ()), actual.get("intent_ids", ())),
        "context_key_coverage": context_coverage,
        "outcome_accuracy": exact_accuracy(expected.get("outcome"), actual.get("outcome")) if "outcome" in expected else None,
    }


__all__ = ["evaluate_journey", "exact_accuracy", "set_precision_recall"]
