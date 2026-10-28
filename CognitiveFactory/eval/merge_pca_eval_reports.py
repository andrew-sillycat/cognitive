#!/usr/bin/env python3
"""Merge resumable PCA evaluation shards into a suite-level report."""

from __future__ import annotations

import argparse
from datetime import datetime
import json
from pathlib import Path


SUITE_ROOTS = {
    "102": Path("/Users/andredw/workspace/EventRouting/eval/benchmark_cases"),
    "300": Path("/Users/andredw/workspace/EventRouting/eval/benchmark_cases_300"),
}


def _read(path: Path) -> dict:
    value = json.loads(path.read_text(encoding="utf-8"))
    if not isinstance(value, dict):
        raise ValueError("report must be an object: %s" % path)
    return value


def _identity(report: dict, key: str) -> str:
    """Return a shard identity value without treating missing fields as equal."""
    value = report.get(key)
    if isinstance(value, dict):
        return json.dumps(value, ensure_ascii=False, sort_keys=True, separators=(",", ":"))
    return str(value or "")


def _engine_identity(report: dict) -> dict[str, str]:
    engine = report.get("engine") or {}
    model = report.get("model") or {}
    experiment = report.get("experiment") or {}
    return {
        "artifact_id": str(engine.get("artifact_id") or ""),
        "artifact_digest": str(engine.get("artifact_digest") or ""),
        "runtime_bundle_sha256": str(engine.get("runtime_bundle_sha256") or ""),
        "provider": str(model.get("provider") or ""),
        "model": str(model.get("model") or ""),
        "co_model": str(model.get("co_model") or ""),
        "candidate_ranking_mode": str(experiment.get("candidate_ranking_mode") or ""),
        "procedure_qualifier_mode": str(experiment.get("procedure_qualifier_mode") or ""),
        "source_side_candidate_mode": str(experiment.get("source_side_candidate_mode") or ""),
        "source_document_proof_mode": str(experiment.get("source_document_proof_mode") or ""),
        "responsibility_data_plane_mode": str(experiment.get("responsibility_data_plane_mode") or ""),
        "model_call_snapshot_mode": str(experiment.get("model_call_snapshot_mode") or "off"),
        "model_call_snapshot_dir": str(experiment.get("model_call_snapshot_dir") or ""),
    }


def _accuracy_gate(rows: list[dict], target: float) -> dict:
    """Recompute the same whole-suite blind gate used by the runner.

    A shard can report execution health independently.  The merged report is
    the release decision boundary, so it must not mark ``evaluation_gate``
    true merely because every case executed; it also has to meet the declared
    business-exact target on the merged provisional denominator.
    """
    scored = [row for row in rows if row.get("score_status") == "provisional_scored"]
    denominator = len(scored)
    lead = sum(bool(row.get("lead_exact")) for row in scored)
    co = sum(bool(row.get("co_exact")) for row in scored)
    business = sum(bool(row.get("business_exact")) for row in scored)
    return {
        "target": round(float(target), 4),
        "status": "scored" if denominator else "unavailable",
        "denominator": denominator,
        "lead_exact_count": lead,
        "co_exact_count": co,
        "business_exact_count": business,
        "lead_exact_rate": round(lead / denominator, 6) if denominator else None,
        "co_exact_rate": round(co / denominator, 6) if denominator else None,
        "business_exact_rate": round(business / denominator, 6) if denominator else None,
        "passed": bool(denominator and business / denominator >= float(target)),
        "basis": "whole_suite_provisional_blind_score",
    }


def _authority_input_gate(rows: list[dict]) -> dict:
    """Require current responsibility evidence for every completed case."""

    completed = [row for row in rows if row.get("execution_ok")]
    ready = [
        row for row in completed
        if bool((row.get("source_observability") or {}).get("current_assignment_channel_ready"))
    ]
    return {
        "status": "ready" if completed and len(ready) == len(completed) else "blocked",
        "denominator": len(completed),
        "ready_cases": len(ready),
        "missing_cases": len(completed) - len(ready),
        "coverage_rate": round(len(ready) / len(completed), 6) if completed else None,
        "passed": bool(completed and len(ready) == len(completed)),
        "decision_boundary": (
            "每个执行案例必须有当前 OA/督办/交办/会签或等价源文权威来源；"
            "不能用Gold、历史拟办、候选召回或缩小评分分母替代"
        ),
    }


def _official_accuracy_gate(accuracy_gate: dict) -> dict:
    """Expose whether the complete provisional denominator is reviewed."""

    denominator = int(accuracy_gate.get("denominator") or 0)
    official_denominator = int(accuracy_gate.get("official_denominator") or 0)
    return {
        "denominator": denominator,
        "official_denominator": official_denominator,
        "passed": bool(denominator and official_denominator == denominator),
        "decision_boundary": "production只能使用完整分母的official Gold；provisional reference仅用于开发期",
    }


def _stage_recall_summary(rows: list[dict]) -> dict:
    summary: dict[str, dict] = {}
    for role in ("lead", "co"):
        summary[role] = {}
        role_rows = [
            (row.get("stage_recall") or {}).get(role) or {}
            for row in rows
            if row.get("score_status") == "provisional_scored"
        ]
        for stage in ("candidate", "eligible", "final"):
            stages = [row.get(stage) or {} for row in role_rows if row.get(stage)]
            expected = sum(int(item.get("expected_count") or 0) for item in stages)
            matched = sum(int(item.get("matched_count") or 0) for item in stages)
            nonempty = [item for item in stages if int(item.get("expected_count") or 0)]
            complete = sum(bool(item.get("complete")) for item in nonempty)
            summary[role][stage] = {
                "expected_unit_count": expected,
                "matched_unit_count": matched,
                "micro_recall": round(matched / expected, 6) if expected else None,
                "nonempty_case_count": len(nonempty),
                "complete_case_count": complete,
                "complete_case_rate": round(complete / len(nonempty), 6) if nonempty else None,
            }
        losses = [row.get("loss_reasons") or {} for row in role_rows if row.get("loss_reasons")]
        reason_names = {
            reason
            for item in losses
            for reason in (item.get("eligibility_missing_reason_counts") or {})
        }
        summary[role]["loss_reasons"] = {
            key: sum(int(item.get(key) or 0) for item in losses)
            for key in (
                "candidate_missing_unit_count",
                "candidate_missing_source_mentioned_count",
                "candidate_missing_source_absent_count",
                "eligibility_lost_unit_count",
                "final_drop_after_eligibility_unit_count",
            )
        }
        summary[role]["loss_reasons"]["candidate_missing_source_channel_counts"] = {
            channel: sum(
                int((item.get("candidate_missing_source_channel_counts") or {}).get(channel) or 0)
                for item in losses
            )
            for channel in (
                "source_obligation",
                "inline_responsibility",
                "route_bearing_section",
                "source_side_candidate",
            )
        }
        summary[role]["loss_reasons"]["eligibility_missing_reason_counts"] = {
            reason: sum(
                int((item.get("eligibility_missing_reason_counts") or {}).get(reason) or 0)
                for item in losses
            )
            for reason in sorted(reason_names)
        }
    return summary


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--suite", choices=tuple(SUITE_ROOTS), required=True)
    parser.add_argument("--report", action="append", type=Path, required=True)
    parser.add_argument("--out", type=Path, required=True)
    parser.add_argument(
        "--accuracy-target",
        type=float,
        default=0.90,
        help="whole-suite provisional business-exact target (default: 0.90)",
    )
    parser.add_argument("--allow-retries", action="store_true", help="allow a later report to replace an earlier failed case")
    args = parser.parse_args()

    rows: list[dict] = []
    reports: list[dict] = []
    for path in args.report:
        report = _read(path)
        reports.append(report)
        rows.extend(row for row in report.get("results") or [] if isinstance(row, dict))
    # Shards are resumable, but they are not interchangeable experiments.  A
    # merged score is publishable only when every shard uses the same immutable
    # runtime artifact, model, and A/B modes.  Dataset content digests are
    # intentionally shard-local because each report contains only its selected
    # rows; the suite membership check below supplies the complete boundary.
    identity_errors: list[str] = []
    if reports:
        reference_identity = _engine_identity(reports[0])
        for index, report in enumerate(reports[1:], start=2):
            current_identity = _engine_identity(report)
            for key, expected_value in reference_identity.items():
                actual_value = current_identity.get(key, "")
                if actual_value != expected_value:
                    identity_errors.append(
                        "shard_identity_mismatch:%d:%s:%s!=%s"
                        % (index, key, actual_value or "<missing>", expected_value or "<missing>")
                    )
    by_case: dict[str, dict] = {}
    duplicate_cases: list[str] = []
    retry_overwrites: list[str] = []
    for row in rows:
        case_id = str(row.get("case_id") or "").strip()
        if not case_id:
            continue
        if case_id in by_case:
            if not args.allow_retries:
                duplicate_cases.append(case_id)
            else:
                retry_overwrites.append(case_id)
        by_case[case_id] = row
    expected = {
        path.name[: -len(".source.json")]
        for path in (SUITE_ROOTS[args.suite] / "source_cases").glob("*.source.json")
    }
    ordered_rows = [by_case[case_id] for case_id in sorted(by_case)]
    errors = identity_errors + [
        "duplicate_case:%s" % case_id for case_id in sorted(set(duplicate_cases))
    ]
    errors.extend("missing_case:%s" % case_id for case_id in sorted(expected - set(by_case)))
    errors.extend("unexpected_case:%s" % case_id for case_id in sorted(set(by_case) - expected))
    completed = [row for row in ordered_rows if row.get("execution_ok")]
    scored = [row for row in completed if row.get("score_status") == "provisional_scored"]
    contract_errors: list[str] = []
    for row in completed:
        case_id = str(row.get("case_id") or "")
        model = row.get("standard_model") or {}
        if not (
            model.get("routing_case_id")
            and model.get("pca_proposal_id")
            and int(model.get("routing_case_event_count") or 0) > 0
        ):
            contract_errors.append("routing_contract_missing:%s" % case_id)
        state = str(model.get("routing_case_state") or "")
        if state not in {"proposed", "review_required"}:
            contract_errors.append("routing_case_terminal_state_invalid:%s" % case_id)
        if int(model.get("work_item_count") or 0) == 0 and state != "review_required":
            contract_errors.append("empty_work_items_not_review:%s" % case_id)
    errors.extend(contract_errors)
    accuracy_gate = _accuracy_gate(ordered_rows, args.accuracy_target)
    authority_input_gate = _authority_input_gate(ordered_rows)
    official_accuracy_gate = _official_accuracy_gate(accuracy_gate)
    proposed = [
        row for row in completed
        if (row.get("standard_model") or {}).get("routing_case_state") == "proposed"
    ]
    review_required = [
        row for row in completed
        if (row.get("standard_model") or {}).get("routing_case_state") == "review_required"
    ]
    empty_work_item_reviews = [
        row for row in review_required
        if int((row.get("standard_model") or {}).get("work_item_count") or 0) == 0
    ]
    summary = {
        "selected_cases": len(expected),
        "reported_cases": len(ordered_rows),
        "completed_cases": len(completed),
        "execution_error_cases": len(ordered_rows) - len(completed),
        "provisional_scored_cases": len(scored),
        "lead_exact_count": sum(bool(row.get("lead_exact")) for row in scored),
        "co_exact_count": sum(bool(row.get("co_exact")) for row in scored),
        "business_exact_count": sum(bool(row.get("business_exact")) for row in scored),
        "routing_case_contract_valid_cases": len(completed) - len({item.rsplit(":", 1)[-1] for item in contract_errors}),
        "routing_case_contract_error_cases": len({item.rsplit(":", 1)[-1] for item in contract_errors}),
        "proposed_cases": len(proposed),
        "review_required_cases": len(review_required),
        "empty_work_item_review_cases": len(empty_work_item_reviews),
        "evaluation_gate": (
            not errors
            and len(completed) == len(expected)
            and bool(accuracy_gate["passed"])
            and bool(authority_input_gate["passed"])
        ),
        "accuracy_gate": accuracy_gate,
        "authority_input_gate": authority_input_gate,
        "official_accuracy_gate": official_accuracy_gate,
        "stage_recall": _stage_recall_summary(ordered_rows),
        "retry_overwrite_cases": len(set(retry_overwrites)),
    }
    runtime_metric_keys = (
        "procedure_qualified_work_items",
        "procedure_stage_injected_work_items",
        "source_side_candidate_count",
        "source_side_visible_candidate_count",
        "source_side_bound_candidate_count",
        "source_side_materialized_work_item_count",
        "source_side_projected_actor_count",
        "source_document_proof_count",
        "source_document_projected_claim_count",
        "candidate_count",
        "eligible_lead_candidate_count",
        "eligible_co_candidate_count",
        "authority_proof_count",
        "closed_authority_proof_count",
        "model_call_snapshot_hits",
        "total_tokens",
        "candidate_ranked_count",
        "responsibility_data_plane_assignment_event_count",
        "responsibility_data_plane_bound_event_count",
        "responsibility_data_plane_ambiguous_event_count",
        "responsibility_data_plane_unbound_event_count",
        "responsibility_data_plane_active_assignment_count",
        "responsibility_data_plane_proof_count",
        "responsibility_data_plane_closed_proof_count",
        "responsibility_data_plane_conflict_count",
        "responsibility_data_plane_gap_count",
        "responsibility_data_plane_projected_claim_count",
        "responsibility_data_plane_overridden_claim_count",
        "responsibility_data_plane_source_document_overridden_claim_count",
    )
    metric_totals = {
        key: sum(int((row.get("runtime_metrics") or {}).get(key) or 0) for row in completed)
        for key in runtime_metric_keys
    }
    summary.update(metric_totals)
    summary.update({
        "procedure_qualifier_modes": sorted({
            str((row.get("runtime_metrics") or {}).get("procedure_qualifier_mode") or "off")
            for row in completed
        }),
        "avg_candidate_count": round(metric_totals["candidate_count"] / len(completed), 3) if completed else 0.0,
        "avg_closed_authority_proof_count": round(
            metric_totals["closed_authority_proof_count"] / len(completed), 3
        ) if completed else 0.0,
        "avg_total_tokens": round(metric_totals["total_tokens"] / len(completed), 3) if completed else 0.0,
        "candidate_ranker_modes": sorted({
            mode
            for row in completed
            for mode in (row.get("runtime_metrics") or {}).get(
                "candidate_ranker_mode", []
            )
            if mode
        }),
        "candidate_ranker_training_required": any(
            bool((row.get("runtime_metrics") or {}).get(
                "candidate_ranker_training_required"
            ))
            for row in completed
        ),
        "catalog_injected_into_prompt": any(
            bool((row.get("runtime_metrics") or {}).get("catalog_injected_into_prompt"))
            for row in completed
        ),
        "source_side_candidate_modes": sorted({
            str((row.get("runtime_metrics") or {}).get("source_side_candidate_mode") or "")
            for row in completed
            if str((row.get("runtime_metrics") or {}).get("source_side_candidate_mode") or "")
        }),
        "source_document_proof_modes": sorted({
            str((row.get("runtime_metrics") or {}).get("source_document_proof_mode") or "")
            for row in completed
            if str((row.get("runtime_metrics") or {}).get("source_document_proof_mode") or "")
        }),
        "responsibility_data_plane_modes": sorted({
            str((row.get("runtime_metrics") or {}).get("responsibility_data_plane_mode") or "")
            for row in completed
            if str((row.get("runtime_metrics") or {}).get("responsibility_data_plane_mode") or "")
        }),
    })
    # A shard's artifact may be independently releasable, but the suite-level
    # gate is only eligible when every expected case is represented and ran.
    report = {
        "schema_version": "pca-context-engine-sharded-eval/1.0",
        "generated_at": datetime.now().astimezone().isoformat(timespec="seconds"),
        "suite": args.suite,
        "summary": summary,
        "errors": errors,
        "shards": [
            {
                "path": str(path),
                "summary": (report.get("summary") or {}),
                "dataset": (report.get("dataset") or {}).get("dataset_id"),
            }
            for path, report in zip(args.report, reports)
        ],
        "results": ordered_rows,
        "release": None if not summary["evaluation_gate"] else {"eligible": True, "requires_factory_verify": True},
    }
    args.out.parent.mkdir(parents=True, exist_ok=True)
    args.out.write_text(json.dumps(report, ensure_ascii=False, indent=2), encoding="utf-8")
    print(json.dumps(summary, ensure_ascii=False, indent=2))
    print("report=%s" % args.out.resolve())
    return 0 if summary["evaluation_gate"] else 2


if __name__ == "__main__":
    raise SystemExit(main())
