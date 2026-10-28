#!/usr/bin/env python3
"""Compare off/active PCA runs made from the same immutable whole artifact."""

from __future__ import annotations

import argparse
from datetime import datetime
import json
from pathlib import Path
from typing import Any


def _read(path: Path) -> dict[str, Any]:
    value = json.loads(path.read_text(encoding="utf-8"))
    if not isinstance(value, dict):
        raise ValueError("report must be an object: %s" % path)
    return value


def _rows(report: dict[str, Any]) -> dict[str, dict[str, Any]]:
    return {
        str(row.get("case_id")): row
        for row in report.get("results") or []
        if isinstance(row, dict) and row.get("case_id")
    }


def _average(rows: list[dict[str, Any]], key: str) -> float:
    values = [int((row.get("runtime_metrics") or {}).get(key) or 0) for row in rows]
    return round(sum(values) / len(values), 3) if values else 0.0


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--control", type=Path, required=True)
    parser.add_argument("--variant", type=Path, required=True)
    parser.add_argument("--out", type=Path, required=True)
    args = parser.parse_args()
    control = _read(args.control.resolve())
    variant = _read(args.variant.resolve())
    control_engine = control.get("engine") or {}
    variant_engine = variant.get("engine") or {}
    errors: list[str] = []
    for key in ("artifact_id", "artifact_digest", "runtime_bundle_sha256"):
        if control_engine.get(key) != variant_engine.get(key):
            errors.append("different_%s" % key)
    if (control.get("dataset") or {}).get("content_digest") != (variant.get("dataset") or {}).get("content_digest"):
        errors.append("different_dataset_digest")
    if control.get("model") != variant.get("model"):
        errors.append("different_model_configuration")
    control_rows = _rows(control)
    variant_rows = _rows(variant)
    if set(control_rows) != set(variant_rows):
        errors.append("different_case_set")
    common = sorted(set(control_rows) & set(variant_rows))
    left = [control_rows[case_id] for case_id in common]
    right = [variant_rows[case_id] for case_id in common]
    metric_keys = (
        "procedure_qualified_work_items",
        "procedure_stage_injected_work_items",
        "candidate_count",
        "eligible_lead_candidate_count",
        "eligible_co_candidate_count",
        "closed_authority_proof_count",
        "responsibility_data_plane_assignment_event_count",
        "responsibility_data_plane_active_assignment_count",
        "responsibility_data_plane_closed_proof_count",
        "responsibility_data_plane_conflict_count",
        "responsibility_data_plane_gap_count",
        "total_tokens",
    )
    metric_comparison = {
        key: {
            "control_avg": _average(left, key),
            "variant_avg": _average(right, key),
            "delta_avg": round(_average(right, key) - _average(left, key), 3),
        }
        for key in metric_keys
    }
    scored_left = [row for row in left if row.get("score_status") == "provisional_scored"]
    scored_right = [row for row in right if row.get("score_status") == "provisional_scored"]
    business_left = sum(bool(row.get("business_exact")) for row in scored_left)
    business_right = sum(bool(row.get("business_exact")) for row in scored_right)
    control_review = sum(bool((row.get("runtime_metrics") or {}).get("review_required")) for row in left)
    variant_review = sum(bool((row.get("runtime_metrics") or {}).get("review_required")) for row in right)
    changed = [
        case_id for case_id in common
        if (
            control_rows[case_id].get("lead_exact"),
            control_rows[case_id].get("co_exact"),
            (control_rows[case_id].get("runtime_metrics") or {}).get("review_required"),
        ) != (
            variant_rows[case_id].get("lead_exact"),
            variant_rows[case_id].get("co_exact"),
            (variant_rows[case_id].get("runtime_metrics") or {}).get("review_required"),
        )
    ]
    same_scored_count = len(scored_left) == len(scored_right)
    effect_metrics = (
        "candidate_count",
        "eligible_lead_candidate_count",
        "eligible_co_candidate_count",
        "closed_authority_proof_count",
        "responsibility_data_plane_assignment_event_count",
        "responsibility_data_plane_active_assignment_count",
        "responsibility_data_plane_closed_proof_count",
        "responsibility_data_plane_conflict_count",
        "responsibility_data_plane_gap_count",
    )
    effect_observed = (
        business_right != business_left
        or variant_review != control_review
        or any(metric_comparison[key]["delta_avg"] != 0 for key in effect_metrics)
    )
    replacement_gate = (
        not errors
        and same_scored_count
        and business_right >= business_left
        and metric_comparison["total_tokens"]["variant_avg"]
        <= metric_comparison["total_tokens"]["control_avg"]
        and effect_observed
    )
    report = {
        "schema_version": "pca-procedure-qualifier-ab/1.0",
        "generated_at": datetime.now().astimezone().isoformat(timespec="seconds"),
        "control": str(args.control.resolve()),
        "variant": str(args.variant.resolve()),
        "artifact_id": control_engine.get("artifact_id"),
        "artifact_digest": control_engine.get("artifact_digest"),
        "case_count": len(common),
        "errors": errors,
        "quality": {
            "control_business_exact_count": business_left,
            "variant_business_exact_count": business_right,
            "business_exact_delta": business_right - business_left,
            "control_review_required_cases": control_review,
            "variant_review_required_cases": variant_review,
            "review_required_delta": variant_review - control_review,
            "changed_cases": changed,
        },
        "metrics": metric_comparison,
        "replacement_gate": {
            "passed": replacement_gate,
            "effect_observed": effect_observed,
            "rule": "same artifact/dataset/model/cases; procedure qualification or responsibility-event metrics must change; business_exact must not regress; average total_tokens must not increase",
        },
    }
    args.out.parent.mkdir(parents=True, exist_ok=True)
    args.out.write_text(json.dumps(report, ensure_ascii=False, indent=2), encoding="utf-8")
    print(json.dumps(report, ensure_ascii=False, indent=2))
    return 0 if replacement_gate else 2


if __name__ == "__main__":
    raise SystemExit(main())
