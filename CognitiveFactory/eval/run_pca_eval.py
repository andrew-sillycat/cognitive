#!/usr/bin/env python3
"""Evaluate and release the migrated PCA ContextEngine.

The complete Futian source corpus is delivered at
``/Users/andredw/workspace/CognitiveSolution/福田拟办/dataset``.  The evaluator
defaults to the normalized, sealed envelopes under ``eval/expanded_cases_*``;
each envelope keeps its source-document pointer into that delivery corpus.
A caller may still supply ``--source-root`` for another sealed dataset.
Provisional references remain in EventRouting (or a caller-supplied Gold root);
no Gold is copied into the runtime package.
"""

from __future__ import annotations

import argparse
from datetime import datetime
import hashlib
import json
import os
from pathlib import Path
import re
import sys
from typing import Any, Mapping

ROOT = Path(__file__).resolve().parents[1]
if str(ROOT) not in sys.path:
    sys.path.insert(0, str(ROOT))

from context_engine.adapters.pca import PCAContextEngine  # noqa: E402
from context_engine.factory import CognitiveFactory, TestReport  # noqa: E402
from eval.dataset_registry import DatasetManifest  # noqa: E402
from pca_runtime.scripts.assignment_event_adapter import (  # noqa: E402
    AssignmentEventAdapterError,
    load_assignment_event_index,
)


DELIVERY_DATASET_ROOT = Path(
    "/Users/andredw/workspace/CognitiveSolution/福田拟办/dataset"
)
DEFAULT_SOURCE_ROOT = ROOT / "eval" / "expanded_cases_102_forms"
DEFAULT_GOLD_ROOT = Path(
    "/Users/andredw/workspace/EventRouting/eval/benchmark_cases/hidden_gold"
)
SUITE_ROOTS = {
    "102": (DEFAULT_SOURCE_ROOT, DEFAULT_GOLD_ROOT),
    "300": (
        ROOT / "eval" / "expanded_cases_300_forms",
        Path("/Users/andredw/workspace/EventRouting/eval/benchmark_cases_300/hidden_gold"),
    ),
}


def _read(path: Path) -> dict[str, Any]:
    value = json.loads(path.read_text(encoding="utf-8"))
    if not isinstance(value, dict):
        raise ValueError("JSON root must be an object: %s" % path)
    return value


def _source_case_id(path: Path) -> str:
    suffix = ".source.json"
    return path.name[: -len(suffix)] if path.name.endswith(suffix) else path.stem


def _bundle_digest(root: Path) -> str:
    digest = hashlib.sha256()
    files = [
        path
        for path in root.rglob("*")
        if path.is_file()
        and "__pycache__" not in path.parts
        and not (
            path.parent.name == "index"
            and path.suffix in {".db", ".sqlite", ".sqlite3", ".lbdb"}
        )
    ]
    for path in sorted(files):
        digest.update(path.relative_to(root).as_posix().encode("utf-8"))
        digest.update(b"\0")
        digest.update(path.read_bytes())
        digest.update(b"\0")
    return digest.hexdigest()


def _dataset_rows(paths: list[Path]) -> list[dict[str, str]]:
    rows = []
    for path in paths:
        payload = _read(path)
        rows.append(
            {
                "case_id": _source_case_id(path),
                "source_sha256": hashlib.sha256(path.read_bytes()).hexdigest(),
                "source_fingerprint": str(payload.get("source_fingerprint") or ""),
            }
        )
    return rows


def _load_assignment_index(
    path: Path | None,
    *,
    table: str | None = None,
) -> dict[str, Any]:
    """Load optional current-task events outside the source/Gold boundary."""
    if path is None:
        return {
            "schema_version": "assignment-event-index/1.1",
            "cases": {},
            "unscoped_events": [],
            "diagnostics": [],
            "source_count": 0,
            "event_count": 0,
            "content_digest": None,
        }
    try:
        return load_assignment_event_index(path, table=table)
    except AssignmentEventAdapterError as exc:
        raise SystemExit(f"无法加载外部责任事件: {exc}") from exc


def _source_observability(
    case: Mapping[str, Any],
    assignment_events: list[Mapping[str, Any]] | None = None,
) -> dict[str, Any]:
    """Describe which *runtime-visible* responsibility channels exist.

    This is a diagnostic dimension, never an accuracy filter.  A provisional
    label can only be reproduced when the source supplied to the runtime
    contains the current assignment channel (OA/督办/交办/会签) or a governed
    current-source fact.  The report must expose that distinction instead of
    silently treating an absent channel as an algorithm defect or adjusting
    the scoring denominator.
    """
    facts = case.get("routing_facts")
    facts = facts if isinstance(facts, Mapping) else {}
    source_side = facts.get("source_side_enrichment")
    source_side = source_side if isinstance(source_side, Mapping) else {}
    current_events = [
        row for row in (assignment_events or []) if isinstance(row, Mapping)
    ]
    source_events = [
        row for row in source_side.get("events") or []
        if isinstance(row, Mapping)
    ]
    current_instruction_events = [
        row for row in source_events
        if str(row.get("speech_act") or "").strip() == "current_instruction"
    ]
    inline_rows = [
        row for row in facts.get("inline_responsibility_rows") or []
        if isinstance(row, Mapping)
    ]
    form_candidates = [
        row for row in case.get("official_form_candidates") or []
        if isinstance(row, Mapping)
    ]
    form_source = (case.get("source_content") or {}).get(
        "official_form_assignment_source"
    )
    form_source = form_source if isinstance(form_source, Mapping) else {}
    form_directive_count = int(
        form_source.get("explicit_routing_directive_count") or 0
    )
    # Some migrated source packages contain the responsibility matrix only in
    # the primary text and omit the older ``routing_facts`` projection.  Count
    # those governed labels for diagnostics as well.  This remains a
    # candidate-only channel; it never flips ``current_assignment_channel_ready``.
    primary_text = str(
        (case.get("source_content") or {}).get("primary_text") or ""
    )
    inline_text_matches = re.findall(
        r"(?:责任单位|贵任单位|责任部门|牵头单位|协办单位|配合单位|"
        r"牵头部门|配合部门|承办单位|负责单位)\s*[:：]",
        primary_text,
    )
    inline_row_count = len(inline_rows) + len(inline_text_matches)
    authority_covers = [
        row for row in (case.get("source_content") or {}).get("authority_covers") or []
        if isinstance(row, Mapping)
    ]
    current_source_role_rows = [
        row for row in facts.get("source_obligations") or []
        if isinstance(row, Mapping)
        and str(row.get("applicability_scope") or "") == "current_office_routing"
        and str(row.get("subject") or "").strip()
        and str(row.get("quote") or "").strip()
        and any(
            term in str(row.get("quote") or "")
            for term in ("牵头", "主办", "负责", "具体实施", "组织实施", "会同", "配合", "协同")
        )
    ]
    if current_events:
        channel = "external_assignment_events"
    elif current_instruction_events:
        channel = "source_side_current_instruction"
    elif current_source_role_rows:
        channel = "current_source_role"
    elif authority_covers:
        channel = "source_authority_cover"
    elif inline_row_count:
        # Responsibility matrices are useful candidates, but do not by
        # themselves prove the current OA/督办 assignment for this case.
        channel = "inline_responsibility_matrix_only"
    elif form_candidates:
        channel = "current_document_form_candidates"
    elif form_directive_count:
        # A form can carry an explicit current disposition without naming
        # lead/co roles.  It is authoritative for input observability, but it
        # must not manufacture a responsibility assignment.
        channel = "current_document_form_routing_directive"
    else:
        channel = "none"
    return {
        "channel": channel,
        "current_assignment_event_count": len(current_events),
        "source_side_current_instruction_count": len(current_instruction_events),
        "inline_responsibility_row_count": inline_row_count,
        "current_source_role_count": len(current_source_role_rows),
        "current_document_form_candidate_count": len(form_candidates),
        "current_document_form_routing_directive_count": form_directive_count,
        "authority_cover_count": len(authority_covers),
        "current_assignment_channel_ready": bool(
            current_events
            or current_instruction_events
            or current_source_role_rows
            or authority_covers
            or form_candidates
            or form_directive_count
        ),
        "scoring_denominator_adjusted": False,
        "decision_boundary": (
            "仅用于诊断输入可观测性；不读取Gold、不改变准确率分母"
        ),
    }


def _canonical_units(store: Any, values: Any) -> tuple[list[str], list[str]]:
    normalized: set[str] = set()
    unresolved: set[str] = set()
    for value in values or []:
        raw = str(value or "").strip()
        if not raw:
            continue
        canonical = store.canonical_unit(raw)
        if canonical:
            normalized.add(canonical)
        else:
            unresolved.add(raw)
    return sorted(normalized), sorted(unresolved)


def _recall_stage(expected: set[str], observed: set[str]) -> dict[str, Any]:
    matched = len(expected & observed)
    return {
        "expected_count": len(expected),
        "observed_count": len(observed),
        "matched_count": matched,
        "recall": round(matched / len(expected), 6) if expected else None,
        "complete": expected <= observed,
    }


def _candidate_recall_diagnostics(
    result: Mapping[str, Any],
    *,
    store: Any,
    expected_lead: list[str],
    expected_co: list[str],
    source_case: Mapping[str, Any] | None = None,
) -> dict[str, Any]:
    """Compare pipeline stages only inside the evaluator; never expose units.

    Gold is used after runtime completion solely to count where an expected
    role disappeared: recall, eligibility, or final adjudication.  The
    diagnostics contain counts and booleans, not answer-bearing unit names.
    """

    ledgers = (result.get("model_result") or {}).get("responsibility_ledgers") or []
    candidates = [
        row
        for ledger in ledgers
        if isinstance(ledger, Mapping)
        for row in ledger.get("rows") or []
        if isinstance(row, Mapping)
    ]

    rows_by_unit: dict[str, list[Mapping[str, Any]]] = {}
    for row in candidates:
        unit = store.canonical_unit(str(row.get("unit") or "").strip())
        if unit:
            rows_by_unit.setdefault(unit, []).append(row)

    def canonical_candidate_units(predicate) -> set[str]:
        values = [
            row.get("unit")
            for row in candidates
            if predicate(row)
        ]
        normalized, _ = _canonical_units(store, values)
        return set(normalized)

    all_candidates = canonical_candidate_units(lambda row: True)
    eligible_lead = canonical_candidate_units(
        lambda row: bool(row.get("eligible_for_lead_adjudication"))
    )
    eligible_co = canonical_candidate_units(
        lambda row: bool(row.get("eligible_for_co_adjudication"))
    )
    prediction = result.get("prediction") or {}
    predicted_lead, _ = _canonical_units(store, prediction.get("lead_units"))
    predicted_co, _ = _canonical_units(store, prediction.get("co_units"))
    expected = {"lead": set(expected_lead), "co": set(expected_co)}

    def collect_text(value: Any) -> list[str]:
        if isinstance(value, str):
            return [value]
        if isinstance(value, Mapping):
            return [text for item in value.values() for text in collect_text(item)]
        if isinstance(value, list):
            return [text for item in value for text in collect_text(item)]
        return []

    source_text = "\n".join(
        collect_text((source_case or {}).get("source_content") or {})
        + collect_text((source_case or {}).get("routing_facts") or {})
    )

    routing_facts = (source_case or {}).get("routing_facts") or {}
    source_records = {
        "source_obligation": [
            row for row in routing_facts.get("source_obligations") or []
            if isinstance(row, Mapping)
        ],
        "inline_responsibility": [
            row for row in routing_facts.get("inline_responsibility_rows") or []
            if isinstance(row, Mapping)
        ],
        "route_bearing_section": [
            row for row in routing_facts.get("route_bearing_sections") or []
            if isinstance(row, Mapping)
        ],
        "source_side_candidate": [
            row
            for role in ("lead_candidate_evidence", "co_candidate_evidence")
            for row in (routing_facts.get("source_side_enrichment") or {}).get(role) or []
            if isinstance(row, Mapping)
        ],
    }

    def source_mentions(unit: str) -> bool:
        aliases = [
            surface
            for surface, canonical in getattr(store, "unit_aliases", {}).items()
            if canonical == unit and len(str(surface).strip()) >= 2
        ]
        return any(str(surface) in source_text for surface in aliases)

    def source_channel_flags(unit: str) -> dict[str, bool]:
        aliases = [
            str(surface)
            for surface, canonical in getattr(store, "unit_aliases", {}).items()
            if canonical == unit and len(str(surface).strip()) >= 2
        ]
        return {
            channel: any(
                any(alias in " ".join(collect_text(row)) for alias in aliases)
                for row in records
            )
            for channel, records in source_records.items()
        }

    def loss_reasons(role: str, eligible_units: set[str], final_units: set[str]) -> dict[str, Any]:
        candidate_missing = expected[role] - all_candidates
        ineligible = (expected[role] & all_candidates) - eligible_units
        final_drop = (expected[role] & eligible_units) - final_units
        missing_reasons: dict[str, int] = {}
        for unit in ineligible:
            reasons = {
                str(reason)
                for row in rows_by_unit.get(unit, [])
                for reason in (
                    ((row.get("eligibility") or {}).get(role) or {}).get("missing")
                    or []
                )
                if str(reason).strip()
            }
            for reason in reasons or {"未给出资格失败原因"}:
                missing_reasons[reason] = missing_reasons.get(reason, 0) + 1
        return {
            "candidate_missing_unit_count": len(candidate_missing),
            "candidate_missing_source_mentioned_count": sum(
                source_mentions(unit) for unit in candidate_missing
            ),
            "candidate_missing_source_absent_count": sum(
                not source_mentions(unit) for unit in candidate_missing
            ),
            "candidate_missing_source_channel_counts": {
                channel: sum(
                    source_channel_flags(unit).get(channel, False)
                    for unit in candidate_missing
                )
                for channel in source_records
            },
            "eligibility_lost_unit_count": len(ineligible),
            "eligibility_missing_reason_counts": dict(sorted(missing_reasons.items())),
            "final_drop_after_eligibility_unit_count": len(final_drop),
        }

    return {
        "boundary": "仅记录阶段召回计数；不写出Gold单位、不返回runtime、不进入artifact",
        "lead": {
            "candidate": _recall_stage(expected["lead"], all_candidates),
            "eligible": _recall_stage(expected["lead"], eligible_lead),
            "final": _recall_stage(expected["lead"], set(predicted_lead)),
            "loss_reasons": loss_reasons(
                "lead", eligible_lead, set(predicted_lead)
            ),
        },
        "co": {
            "candidate": _recall_stage(expected["co"], all_candidates),
            "eligible": _recall_stage(expected["co"], eligible_co),
            "final": _recall_stage(expected["co"], set(predicted_co)),
            "loss_reasons": loss_reasons("co", eligible_co, set(predicted_co)),
        },
    }


def _stage_recall_summary(rows: list[dict[str, Any]]) -> dict[str, Any]:
    summary: dict[str, Any] = {}
    for role in ("lead", "co"):
        summary[role] = {}
        role_rows = [
            (row.get("stage_recall") or {}).get(role) or {}
            for row in rows
            if row.get("score_status") == "provisional_scored"
        ]
        for stage in ("candidate", "eligible", "final"):
            stages = [
                row.get(stage) or {}
                for row in role_rows
                if isinstance(row.get(stage), Mapping)
            ]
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
                "complete_case_rate": (
                    round(complete / len(nonempty), 6) if nonempty else None
                ),
            }
        losses = [
            row.get("loss_reasons") or {}
            for row in role_rows
            if isinstance(row.get("loss_reasons"), Mapping)
        ]
        reason_names = {
            reason
            for item in losses
            for reason in (item.get("eligibility_missing_reason_counts") or {})
        }
        summary[role]["loss_reasons"] = {
            "candidate_missing_unit_count": sum(
                int(item.get("candidate_missing_unit_count") or 0) for item in losses
            ),
            "candidate_missing_source_mentioned_count": sum(
                int(item.get("candidate_missing_source_mentioned_count") or 0)
                for item in losses
            ),
            "candidate_missing_source_absent_count": sum(
                int(item.get("candidate_missing_source_absent_count") or 0)
                for item in losses
            ),
            "eligibility_lost_unit_count": sum(
                int(item.get("eligibility_lost_unit_count") or 0) for item in losses
            ),
            "eligibility_missing_reason_counts": {
                reason: sum(
                    int((item.get("eligibility_missing_reason_counts") or {}).get(reason) or 0)
                    for item in losses
                )
                for reason in sorted(reason_names)
            },
            "final_drop_after_eligibility_unit_count": sum(
                int(item.get("final_drop_after_eligibility_unit_count") or 0)
                for item in losses
            ),
            "candidate_missing_source_channel_counts": {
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
            },
        }
    return summary


def _score_prediction(
    result: Mapping[str, Any],
    *,
    gold_root: Path,
    store: Any,
    source_case: Mapping[str, Any] | None = None,
) -> dict[str, Any]:
    """Score only against an external provisional reference, never in runtime."""

    case_id = str(result.get("case_id") or "")
    gold_path = gold_root / (case_id + ".gold.json")
    if not gold_path.is_file():
        return {"score_status": "missing_reference"}
    gold = _read(gold_path)
    roles = dict(gold.get("resolved_roles") or {})
    if roles.get("status") != "provisional_available":
        return {
            "score_status": "not_scorable",
            "official_accuracy_eligible": bool(gold.get("official_accuracy_eligible")),
        }
    expected_lead, unresolved_lead = _canonical_units(store, roles.get("lead_units"))
    expected_co, unresolved_co = _canonical_units(store, roles.get("co_units"))
    prediction = result.get("prediction") or {}
    predicted_lead, unresolved_predicted_lead = _canonical_units(
        store, prediction.get("lead_units")
    )
    predicted_co, unresolved_predicted_co = _canonical_units(
        store, prediction.get("co_units")
    )
    lead_exact = set(predicted_lead) == set(expected_lead)
    co_exact = set(predicted_co) == set(expected_co)
    return {
        "score_status": "provisional_scored",
        "official_accuracy_eligible": bool(gold.get("official_accuracy_eligible")),
        "reference_normalization_complete": not (unresolved_lead or unresolved_co),
        "reference_unresolved_count": len(unresolved_lead) + len(unresolved_co),
        "prediction_unresolved_count": len(
            unresolved_predicted_lead + unresolved_predicted_co
        ),
        "lead_exact": lead_exact,
        "co_exact": co_exact,
        "business_exact": lead_exact and co_exact,
        "stage_recall": _candidate_recall_diagnostics(
            result,
            store=store,
            expected_lead=expected_lead,
            expected_co=expected_co,
            source_case=source_case,
        ),
    }


def _runtime_metrics(result: Mapping[str, Any]) -> dict[str, Any]:
    """Extract comparable procedure/candidate/proof/context metrics."""

    model_result = result.get("model_result") or {}
    packet = model_result.get("responsibility_evidence") or {}
    qualifier = packet.get("procedure_qualifier_receipt") or {}
    source_side = packet.get("source_side_candidate_projection") or {}
    ledgers = [
        row for row in model_result.get("responsibility_ledgers") or []
        if isinstance(row, Mapping)
    ]
    candidates = [
        row
        for ledger in ledgers
        for row in ledger.get("rows") or []
        if isinstance(row, Mapping)
    ]
    proofs: dict[str, Mapping[str, Any]] = {}
    for candidate in candidates:
        for proof in candidate.get("authority_function_proofs") or []:
            if not isinstance(proof, Mapping):
                continue
            proof_id = str(proof.get("函数ID") or proof.get("proof_id") or "").strip()
            if proof_id:
                proofs[proof_id] = proof
    usage = result.get("usage") or {}
    total_tokens = int(
        usage.get("total_tokens")
        or usage.get("total")
        or (int(usage.get("prompt_tokens") or 0) + int(usage.get("completion_tokens") or 0))
    )
    standard_model = result.get("pca_model") or {}
    stage_usage = (model_result.get("trace") or {}).get("stage_usage") or {}
    snapshot_hits = sum(
        int((row or {}).get("snapshot_hits") or 0)
        for row in stage_usage.values()
        if isinstance(row, Mapping)
    )
    responsibility_data_plane = model_result.get("responsibility_data_plane") or {}
    data_plane_coverage = responsibility_data_plane.get("coverage") or {}
    assignment_projection = (model_result.get("routing_decision") or {}).get(
        "assignment_projection"
    ) or {}
    source_document_projection = (model_result.get("routing_decision") or {}).get(
        "source_document_projection"
    ) or {}
    assignment_diagnostics = (
        responsibility_data_plane.get("assignment_events") or {}
    ).get("diagnostics") or []
    final_work_items = [
        row for row in standard_model.get("work_items") or []
        if isinstance(row, Mapping)
    ]
    final_ids = {str(row.get("id") or "") for row in final_work_items}
    injected_ids = {
        str(row.get("work_item_id") or "")
        for row in qualifier.get("items") or []
        if isinstance(row, Mapping) and row.get("stage_injected")
    }
    ranking_receipts = [
        dict(ledger.get("candidate_ranking") or {})
        for ledger in ledgers
        if isinstance(ledger.get("candidate_ranking"), Mapping)
    ]
    ranked_candidates = sum(
        1
        for candidate in candidates
        if isinstance(candidate.get("candidate_ranking"), Mapping)
    )
    return {
        "procedure_qualifier_mode": str(qualifier.get("mode") or "off"),
        "source_side_candidate_mode": str(
            (result.get("model_result") or {}).get("trace", {}).get(
                "source_side_candidate_mode"
            )
            or source_side.get("mode")
            or "on"
        ),
        "source_side_candidate_count": int(source_side.get("candidate_count") or 0),
        "source_side_visible_candidate_count": int(
            source_side.get("visible_candidate_count") or 0
        ),
        "source_side_bound_candidate_count": int(
            source_side.get("bound_candidate_count") or 0
        ),
        "source_side_materialized_work_item_count": int(
            source_side.get("materialized_work_item_count") or 0
        ),
        "source_side_projected_actor_count": int(
            source_side.get("projected_actor_count") or 0
        ),
        "source_document_proof_mode": str(
            (result.get("model_result") or {}).get("trace", {}).get(
                "source_document_proof_mode"
            )
            or "shadow"
        ),
        "source_document_proof_count": int(
            source_document_projection.get("proof_count") or 0
        ),
        "source_document_projected_claim_count": int(
            len(source_document_projection.get("added") or [])
        ),
        "procedure_qualified_work_items": sum(
            bool(row.get("procedure_ref")) for row in final_work_items
        ),
        "procedure_qualified_pre_scope_work_items": int(qualifier.get("matched_count") or 0),
        "procedure_ambiguous_work_items": int(qualifier.get("ambiguous_count") or 0),
        "procedure_evidence_missing_work_items": int(qualifier.get("evidence_missing_count") or 0),
        "procedure_stage_injected_work_items": len(injected_ids & final_ids),
        "candidate_count": len(candidates),
        "eligible_lead_candidate_count": sum(
            bool(row.get("eligible_for_lead_adjudication")) for row in candidates
        ),
        "eligible_co_candidate_count": sum(
            bool(row.get("eligible_for_co_adjudication")) for row in candidates
        ),
        "authority_proof_count": len(proofs),
        "closed_authority_proof_count": sum(
            bool(row.get("证明闭合") or row.get("proof_closed"))
            for row in proofs.values()
        ),
        "review_required": (
            (standard_model.get("routing_case") or {}).get("current_state")
            == "review_required"
        ),
        "model_call_snapshot_hits": snapshot_hits,
        "total_tokens": total_tokens,
        "candidate_ranker_mode": sorted({
            str(row.get("mode") or "") for row in ranking_receipts
        }),
        "candidate_ranker_training_required": any(
            bool(row.get("training_required")) for row in ranking_receipts
        ),
        "candidate_ranked_count": ranked_candidates,
        "catalog_injected_into_prompt": bool(
            qualifier.get("catalog_injected_into_prompt", False)
        ),
        "responsibility_data_plane_mode": str(
            responsibility_data_plane.get("mode") or "disabled"
        ),
        "responsibility_data_plane_assignment_event_count": int(
            data_plane_coverage.get("assignment_event_count") or 0
        ),
        "responsibility_data_plane_bound_event_count": sum(
            str(row.get("code") or "").strip() == "assignment_event_bound_by_source"
            for row in assignment_diagnostics
            if isinstance(row, Mapping)
        ),
        "responsibility_data_plane_ambiguous_event_count": sum(
            str(row.get("code") or "").strip() == "assignment_event_ambiguous_binding"
            for row in assignment_diagnostics
            if isinstance(row, Mapping)
        ),
        "responsibility_data_plane_unbound_event_count": sum(
            str(row.get("code") or "").strip() == "assignment_event_unbound_work_item"
            for row in assignment_diagnostics
            if isinstance(row, Mapping)
        ),
        "responsibility_data_plane_active_assignment_count": int(
            data_plane_coverage.get("active_assignment_count") or 0
        ),
        "responsibility_data_plane_proof_count": int(
            data_plane_coverage.get("proof_count") or 0
        ),
        "responsibility_data_plane_closed_proof_count": int(
            data_plane_coverage.get("closed_proof_count") or 0
        ),
        "responsibility_data_plane_conflict_count": int(
            data_plane_coverage.get("conflict_count") or 0
        ),
        "responsibility_data_plane_gap_count": int(
            data_plane_coverage.get("gap_count") or 0
        ),
        "responsibility_data_plane_projected_claim_count": int(
            len(assignment_projection.get("added") or [])
        ),
        "responsibility_data_plane_overridden_claim_count": int(
            len(assignment_projection.get("overridden") or [])
        ),
        "responsibility_data_plane_source_document_overridden_claim_count": int(
            len(source_document_projection.get("overridden") or [])
        ),
    }


def _metric_summary(rows: list[dict[str, Any]]) -> dict[str, Any]:
    completed = [row for row in rows if row.get("execution_ok")]
    count = len(completed)
    totals = {
        key: sum(int((row.get("runtime_metrics") or {}).get(key) or 0) for row in completed)
        for key in (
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
            "total_tokens",
        )
    }

    return {
        "procedure_qualifier_modes": sorted({
            str((row.get("runtime_metrics") or {}).get("procedure_qualifier_mode") or "off")
            for row in completed
        }),
        **totals,
        "review_required_cases": sum(
            bool((row.get("runtime_metrics") or {}).get("review_required"))
            for row in completed
        ),
        "avg_candidate_count": round(totals["candidate_count"] / count, 3) if count else 0.0,
        "avg_closed_authority_proof_count": round(
            totals["closed_authority_proof_count"] / count, 3
        ) if count else 0.0,
        "avg_total_tokens": round(totals["total_tokens"] / count, 3) if count else 0.0,
        "candidate_ranker_modes": sorted({
            mode
            for row in completed
            for mode in (row.get("runtime_metrics") or {}).get(
                "candidate_ranker_mode", []
            )
            if mode
        }),
        "responsibility_data_plane_modes": sorted({
            str((row.get("runtime_metrics") or {}).get("responsibility_data_plane_mode") or "disabled")
            for row in completed
        }),
        "candidate_ranked_count": sum(
            int((row.get("runtime_metrics") or {}).get("candidate_ranked_count") or 0)
            for row in completed
        ),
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
    }


def _source_observability_summary(rows: list[dict[str, Any]]) -> dict[str, Any]:
    """Aggregate runtime-visible responsibility-source coverage.

    The counts are deliberately reported beside, not inside, the accuracy
    gate.  This keeps a missing OA channel visible without manufacturing a
    favorable denominator.
    """
    completed = [
        row for row in rows
        if row.get("execution_ok") and isinstance(row.get("source_observability"), Mapping)
    ]
    channels = {
        str((row.get("source_observability") or {}).get("channel") or "none")
        for row in completed
    }
    channel_counts = {
        channel: sum(
            str((row.get("source_observability") or {}).get("channel") or "none")
            == channel
            for row in completed
        )
        for channel in sorted(channels)
    }
    ready = sum(
        bool((row.get("source_observability") or {}).get("current_assignment_channel_ready"))
        for row in completed
    )
    return {
        "completed_cases": len(completed),
        "current_assignment_channel_ready_cases": ready,
        "current_assignment_channel_ready_rate": round(ready / len(completed), 6) if completed else None,
        "channel_counts": channel_counts,
        "scoring_denominator_adjusted": False,
        "decision_boundary": "输入源可观测性仅作诊断，不改变盲评分母",
    }


def _accuracy_gate(rows: list[dict[str, Any]], target: float) -> dict[str, Any]:
    """Apply a whole-suite accuracy gate without tuning on individual cases.

    The gate is intentionally separate from execution health.  A run can
    finish all requests and still be ineligible for release when its sealed
    provisional blind score is below the declared target.  Officially
    reviewed labels are reported separately when they exist; until then the
    300-case provisional split is the visible development denominator.
    """
    scored = [row for row in rows if row.get("score_status") == "provisional_scored"]
    denominator = len(scored)
    business = sum(bool(row.get("business_exact")) for row in scored)
    lead = sum(bool(row.get("lead_exact")) for row in scored)
    co = sum(bool(row.get("co_exact")) for row in scored)
    official = [row for row in scored if row.get("official_accuracy_eligible")]
    return {
        "target": round(float(target), 4),
        "status": "scored" if denominator else "unavailable",
        "denominator": denominator,
        "business_exact_count": business,
        "business_exact_rate": round(business / denominator, 6) if denominator else None,
        "lead_exact_rate": round(lead / denominator, 6) if denominator else None,
        "co_exact_rate": round(co / denominator, 6) if denominator else None,
        "official_denominator": len(official),
        "official_business_exact_rate": (
            round(sum(bool(row.get("business_exact")) for row in official) / len(official), 6)
            if official else None
        ),
        "passed": bool(denominator and business / denominator >= float(target)),
        "basis": "whole_suite_provisional_blind_score",
        "decision_boundary": "不得按单案挑选、回写Gold或以执行成功替代准确率闸",
    }


def _authority_input_gate(rows: list[dict[str, Any]]) -> dict[str, Any]:
    """Require a current responsibility source for every executed case.

    Accuracy is never allowed to hide cases that had no current assignment
    channel.  The source-observability profile may be an OA/dispatch event or
    an explicitly governed current-source projection; neither changes the
    scoring denominator.
    """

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
            "每个执行案例必须有 OA/督办/交办/会签或等价的当前源文权威来源；"
            "不能用Gold、历史拟办、候选召回或缩小评分分母替代"
        ),
    }


def _suite_scope_gate(
    *,
    expected_cases: int,
    selected_cases: int,
    case_filters: list[str],
    offset: int,
    limit: int | None,
) -> dict[str, Any]:
    """Prevent a partial/single-case run from becoming a release result."""

    passed = (
        expected_cases > 0
        and selected_cases == expected_cases
        and not case_filters
        and max(0, int(offset)) == 0
        and limit is None
    )
    return {
        "expected_cases": expected_cases,
        "selected_cases": selected_cases,
        "offset": max(0, int(offset)),
        "limit": limit,
        "case_filter_count": len(case_filters),
        "passed": passed,
        "decision_boundary": "单案、分片和带--limit的局部运行只能做诊断，不能通过发布门禁",
    }


def _official_accuracy_gate(
    accuracy_gate: Mapping[str, Any],
    *,
    environment: str,
) -> dict[str, Any]:
    """Require reviewed labels when the runner is asked to release production."""

    required = str(environment or "").strip().lower() == "production"
    denominator = int(accuracy_gate.get("denominator") or 0)
    official_denominator = int(accuracy_gate.get("official_denominator") or 0)
    passed = (
        not required
        or (
            denominator > 0
            and official_denominator == denominator
            and bool(accuracy_gate.get("passed"))
        )
    )
    return {
        "required": required,
        "denominator": denominator,
        "official_denominator": official_denominator,
        "passed": passed,
        "decision_boundary": "production只能使用完整分母的official Gold；provisional reference仅用于开发期",
    }


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--suite", choices=tuple(SUITE_ROOTS), default="102", help="EventRouting sealed source suite")
    parser.add_argument("--source-root", type=Path, help="override the selected suite source directory")
    parser.add_argument("--gold-root", type=Path, help="override the selected suite reference directory")
    parser.add_argument("--case", action="append", default=[])
    parser.add_argument("--offset", type=int, default=0, help="offset within the selected suite (for resumable shards)")
    parser.add_argument(
        "--limit",
        type=int,
        default=None,
        help="limit cases for diagnostics; omitted means the complete suite (partial runs cannot release)",
    )
    parser.add_argument(
        "--accuracy-target",
        type=float,
        default=0.90,
        help="whole-suite provisional business-exact target required for release (default: 0.90)",
    )
    parser.add_argument("--provider", default="sensenova")
    parser.add_argument("--model", default="deepseek-v4-flash")
    parser.add_argument("--co-model")
    parser.add_argument("--extraction-ir-mode", choices=("action_claim", "direct_work_item"), help="override the governed extraction IR for long-case retries")
    parser.add_argument("--env-path", type=Path)
    parser.add_argument("--graph-rag-mode", choices=("off", "graph", "graph_fts", "graph_hybrid"), default="graph_fts")
    parser.add_argument(
        "--candidate-ranking-mode",
        choices=("off", "rrf_evidence"),
        help="A/B override for the training-free candidate display ranker",
    )
    parser.add_argument(
        "--procedure-qualifier-mode",
        choices=("off", "shadow", "active"),
        default="shadow",
        help="A/B switch for the source-backed WorkItem procedure qualifier",
    )
    parser.add_argument("--environment", default="staging")
    parser.add_argument("--fact-snapshot-dir", type=Path)
    parser.add_argument(
        "--assignment-events",
        type=Path,
        help=(
            "optional OA/督办/交办/会签 event source (directory of case JSONs, "
            "or JSON/CSV/SQLite with case_id); never read as Gold"
        ),
    )
    parser.add_argument(
        "--assignment-events-table",
        help="when --assignment-events points to SQLite with multiple tables, select the governed event table",
    )
    parser.add_argument(
        "--responsibility-data-plane-mode",
        choices=("shadow", "active"),
        help="per-run responsibility proof mode; overrides runtime.json",
    )
    parser.add_argument(
        "--answer-requires-closed-proof",
        action="store_true",
        help="in active mode, demote confirmed roles without a closed source proof",
    )
    parser.add_argument(
        "--fact-snapshot-mode",
        choices=("off", "reuse_or_create", "refresh"),
        default="off",
        help="freeze source-only extraction so off/active runs compare the same WorkItems",
    )
    parser.add_argument(
        "--model-call-snapshot-dir",
        type=Path,
        help="external content-addressed model response snapshots for reproducible A/B; never packaged",
    )
    parser.add_argument(
        "--model-call-snapshot-mode",
        choices=("off", "reuse_or_create", "refresh"),
        default="off",
        help="freeze identical model calls so repeated A/B does not measure sampling noise",
    )
    parser.add_argument(
        "--source-side-candidate-mode",
        choices=("off", "shadow", "on"),
        help="A/B override for source-grounded candidate projection; candidates never become roles directly",
    )
    parser.add_argument(
        "--source-document-proof-mode",
        choices=("off", "shadow", "on"),
        help=(
            "A/B override for explicit E1 lead facts in the current source document; "
            "OA proofs remain stronger and co facts are never closed by this path"
        ),
    )
    parser.add_argument("--out", type=Path)
    parser.add_argument(
        "--no-write-artifact",
        action="store_true",
        help="do not rewrite the shared artifact path (useful for concurrent evaluation shards)",
    )
    args = parser.parse_args(argv)

    suite_source, suite_gold = SUITE_ROOTS[args.suite]
    source_root = (args.source_root or suite_source).resolve()
    gold_root = (args.gold_root or suite_gold).resolve()
    all_paths = sorted(source_root.glob("*.source.json"), key=_source_case_id)
    expected_case_count = len(all_paths)
    paths = list(all_paths)
    if args.case:
        wanted = set(args.case)
        paths = [path for path in paths if _source_case_id(path) in wanted]
    if args.offset:
        paths = paths[max(0, args.offset):]
    if args.limit is not None:
        paths = paths[: max(0, args.limit)]
    if not paths:
        raise SystemExit("没有选中 PCA 评测案例: %s" % source_root)
    official_form_candidate_case_count = sum(
        bool(_read(path).get("official_form_candidates"))
        for path in paths
    )

    assignment_index = _load_assignment_index(
        args.assignment_events,
        table=args.assignment_events_table,
    )
    if args.model_call_snapshot_mode != "off":
        if args.model_call_snapshot_dir is None:
            raise SystemExit("启用模型调用快照时必须配置 --model-call-snapshot-dir")
        os.environ["PCA_MODEL_CALL_SNAPSHOT_DIR"] = str(
            args.model_call_snapshot_dir.resolve()
        )
        os.environ["PCA_MODEL_CALL_SNAPSHOT_MODE"] = args.model_call_snapshot_mode

    rows = _dataset_rows(paths)
    dataset_inputs = {
        "source_rows": rows,
        # The current-task source is part of the evaluation input, but its
        # contents still stay outside the Factory artifact and Gold boundary.
        "assignment_event_content_digest": assignment_index.get("content_digest"),
    }
    content_digest = "sha256:" + hashlib.sha256(
        json.dumps(dataset_inputs, ensure_ascii=False, sort_keys=True, separators=(",", ":")).encode("utf-8")
    ).hexdigest()
    dataset_id = "pca-eventrouting-source-%s" % args.suite
    dataset_revision = "2026-08-31.%d-%s" % (len(rows), content_digest[-12:])
    dataset = DatasetManifest(
        dataset_id=dataset_id,
        revision=dataset_revision,
        kind="evaluation",
        status="draft",
        description="EventRouting source cases executed by the migrated PCA ContextEngine; provisional Gold remains external.",
        source_refs=tuple(
            value for value in (str(source_root), str(args.assignment_events.resolve()) if args.assignment_events else "")
            if value
        ),
        splits={"selected": len(rows)},
        content_digest=content_digest,
        redaction="source-controlled",
        labels=("eventrouting", "pca", "provisional-reference"),
        generator_version="pca-eval/1.0",
        metadata={
            "source_case_count": len(rows),
            "suite": args.suite,
            "offset": max(0, args.offset),
            "hidden_reference_visible_to_runtime": False,
            "assignment_event_content_digest": assignment_index.get("content_digest"),
            "rows": rows,
        },
    )

    factory = CognitiveFactory()
    registered = factory.register_dataset(dataset)
    registered = factory.transition_dataset(dataset_id, dataset_revision, "validated")
    registered = factory.transition_dataset(dataset_id, dataset_revision, "sealed")
    build = factory.build("pca-context-engine")
    contract = factory.test(build, suite="contract", dataset=registered)
    engine = PCAContextEngine(
        env_path=args.env_path,
        provider=args.provider,
        model=args.model,
        co_model=args.co_model,
        graph_rag_mode=args.graph_rag_mode,
        procedure_qualifier_mode=args.procedure_qualifier_mode,
        candidate_ranking_mode=args.candidate_ranking_mode,
    )

    results: list[dict[str, Any]] = []
    for path in paths:
        try:
            case_id = _source_case_id(path)
            case_assignment_events = list(
                assignment_index.get("cases", {}).get(case_id) or []
            )
            source_case = _read(path)
            result = engine.run_case(
                path,
                threshold=12,
                work_item_route_threshold=4,
                extraction_ir_mode=args.extraction_ir_mode,
                fact_snapshot_dir=args.fact_snapshot_dir,
                fact_snapshot_mode=args.fact_snapshot_mode,
                assignment_events=case_assignment_events,
                official_form_candidates=(
                    source_case.get("official_form_candidates") or []
                ),
                responsibility_data_plane_mode=args.responsibility_data_plane_mode,
                answer_requires_closed_proof=(
                    True if args.answer_requires_closed_proof else None
                ),
                source_side_candidate_mode=args.source_side_candidate_mode,
                source_document_proof_mode=args.source_document_proof_mode,
            )
            standard_model = result.get("pca_model") or {}
            results.append(
                {
                    "case_id": result.get("case_id"),
                    "status": result.get("status"),
                    "prediction_view": result.get("prediction_view"),
                    "prediction_units": {
                        "lead_units": sorted(
                            str(value) for value in (result.get("prediction") or {}).get("lead_units") or []
                        ),
                        "co_units": sorted(
                            str(value) for value in (result.get("prediction") or {}).get("co_units") or []
                        ),
                    },
                    "lead_count": len((result.get("prediction") or {}).get("lead_units") or []),
                    "co_count": len((result.get("prediction") or {}).get("co_units") or []),
                    "usage": result.get("usage") or {},
                    "latency_seconds": result.get("latency_seconds"),
                    "validation_violation_count": len(
                        ((result.get("model_result") or {}).get("validation_violations") or [])
                    ),
                    "runtime_metrics": _runtime_metrics(result),
                    "source_observability": _source_observability(
                        source_case,
                        case_assignment_events,
                    ),
                    "standard_model": {
                        "entity_mention_count": len(standard_model.get("entity_mentions") or []),
                        "handling_object_count": len(standard_model.get("handling_objects") or []),
                        "responsibility_matter_count": len(standard_model.get("responsibility_matters") or []),
                        "work_item_count": len(standard_model.get("work_items") or []),
                        "routing_case_id": (standard_model.get("routing_case") or {}).get("id"),
                        "routing_case_state": (standard_model.get("routing_case") or {}).get("current_state"),
                        "routing_case_status": (standard_model.get("routing_case") or {}).get("status"),
                        "routing_case_event_count": len(
                            (standard_model.get("routing_case") or {}).get("event_history") or []
                        ),
                        "pca_proposal_id": (standard_model.get("pca_proposal") or {}).get("id"),
                        "route_id": (standard_model.get("route_definition") or {}).get("id"),
                    },
                    "execution_ok": True,
                    **_score_prediction(
                        result,
                        gold_root=gold_root,
                        store=engine.store,
                        source_case=source_case,
                    ),
                }
            )
        except Exception as exc:  # keep the batch report complete and auditable
            results.append(
                {
                    "case_id": _source_case_id(path),
                    "execution_ok": False,
                    "execution_error": "%s: %s" % (type(exc).__name__, exc),
                    "score_status": "execution_error",
                }
            )

    execution_gate = all(bool(row.get("execution_ok")) for row in results)
    accuracy_gate = _accuracy_gate(results, args.accuracy_target)
    authority_input_gate = _authority_input_gate(results)
    suite_scope_gate = _suite_scope_gate(
        expected_cases=expected_case_count,
        selected_cases=len(paths),
        case_filters=args.case,
        offset=args.offset,
        limit=args.limit,
    )
    official_accuracy_gate = _official_accuracy_gate(
        accuracy_gate,
        environment=args.environment,
    )
    evaluation_passed = (
        execution_gate
        and bool(accuracy_gate["passed"])
        and bool(authority_input_gate["passed"])
        and bool(suite_scope_gate["passed"])
        and bool(official_accuracy_gate["passed"])
    )
    evaluation_test = TestReport(
        suite_id="pca-regression",
        artifact_id=build.artifact.artifact_id,
        passed=evaluation_passed,
        case_count=len(results),
        cases=tuple(
            {
                "case_id": row.get("case_id"),
                "passed": bool(row.get("execution_ok")),
                "score_status": row.get("score_status"),
                "business_exact": row.get("business_exact"),
            }
            for row in results
        ),
        mode="migrated_pca_runtime",
        dataset_id=registered.dataset_id,
        dataset_revision=registered.revision,
        dataset_digest=registered.content_digest,
    )
    verification = factory.verify(build, reports={"test": evaluation_test})
    release = None
    if verification.eligible:
        release = factory.release(
            build,
            environment=args.environment,
            verification=verification,
            actor="pca-context-engine-migration",
        )

    scored = [row for row in results if row.get("score_status") == "provisional_scored"]
    report = {
        "schema_version": "pca-context-engine-eval/1.0",
        "generated_at": datetime.now().astimezone().isoformat(timespec="seconds"),
        "engine": {
            "engine_id": engine.engine_id,
            "capability_revision": engine.capability_revision,
            "runtime_bundle_sha256": _bundle_digest(engine.runtime_root),
            "knowledge_fingerprint": engine.knowledge_fingerprint,
            "knowledge_revisions": engine.knowledge_revisions,
            "artifact_id": build.artifact.artifact_id,
            "artifact_digest": build.artifact.digest,
        },
        "dataset": registered.to_dict(),
        "shard": {"suite": args.suite, "offset": max(0, args.offset), "limit": args.limit},
        "input_boundary": {
            "source_root": str(source_root),
            "gold_root": str(gold_root),
            "hidden_reference_visible_to_runtime": False,
            "raw_source_embedded_in_artifact": False,
        },
        "model": {"provider": args.provider, "model": args.model, "co_model": args.co_model or args.model},
        "experiment": {
            "procedure_qualifier_mode": args.procedure_qualifier_mode,
            "candidate_ranking_mode": args.candidate_ranking_mode or "runtime_config",
            "source_side_candidate_mode": args.source_side_candidate_mode or "runtime_config",
            "source_document_proof_mode": args.source_document_proof_mode or "runtime_config",
            "same_whole_artifact": True,
            "catalog_injected_into_prompt": False,
            "fact_snapshot_mode": args.fact_snapshot_mode,
            "fact_snapshot_dir": str(args.fact_snapshot_dir.resolve()) if args.fact_snapshot_dir else None,
            "model_call_snapshot_mode": args.model_call_snapshot_mode,
            "model_call_snapshot_dir": (
                str(args.model_call_snapshot_dir.resolve())
                if args.model_call_snapshot_dir else None
            ),
            "assignment_event_source": str(args.assignment_events.resolve()) if args.assignment_events else None,
            "assignment_event_source_table": args.assignment_events_table,
            "assignment_event_source_count": int(assignment_index.get("source_count") or 0),
            "assignment_event_input_count": int(assignment_index.get("event_count") or 0),
            "assignment_event_unscoped_count": len(assignment_index.get("unscoped_events") or []),
            "assignment_event_content_digest": assignment_index.get("content_digest"),
            "assignment_event_diagnostics": assignment_index.get("diagnostics") or [],
            "responsibility_data_plane_mode": args.responsibility_data_plane_mode,
            "answer_requires_closed_proof": bool(args.answer_requires_closed_proof),
            "official_form_candidate_source": (
                "source_case.official_form_candidates"
                if official_form_candidate_case_count
                else None
            ),
            "official_form_candidate_case_count": official_form_candidate_case_count,
        },
        "contract_test": contract.to_dict(),
        "evaluation_test": evaluation_test.to_dict(),
        "summary": {
            "selected_cases": len(paths),
            "completed_cases": sum(bool(row.get("execution_ok")) for row in results),
            "execution_error_cases": sum(not bool(row.get("execution_ok")) for row in results),
            "provisional_scored_cases": len(scored),
            "lead_exact_count": sum(bool(row.get("lead_exact")) for row in scored),
            "co_exact_count": sum(bool(row.get("co_exact")) for row in scored),
            "business_exact_count": sum(bool(row.get("business_exact")) for row in scored),
            "execution_gate": execution_gate,
            "accuracy_gate": accuracy_gate,
            "authority_input_gate": authority_input_gate,
            "suite_scope_gate": suite_scope_gate,
            "official_accuracy_gate": official_accuracy_gate,
            "evaluation_gate": evaluation_passed,
            "source_observability": _source_observability_summary(results),
            "stage_recall": _stage_recall_summary(results),
            **_metric_summary(results),
        },
        "results": results,
        "verification": verification.to_dict(),
        "release": release.to_dict() if release is not None else None,
    }
    output = args.out or (ROOT / "eval" / "reports" / "pca-context-engine-latest.json")
    output.parent.mkdir(parents=True, exist_ok=True)
    output.write_text(json.dumps(report, ensure_ascii=False, indent=2), encoding="utf-8")
    artifact_path = ROOT / "runtime" / "artifacts" / "pca-context-engine.json"
    if not args.no_write_artifact:
        artifact_path.parent.mkdir(parents=True, exist_ok=True)
        artifact_path.write_text(build.artifact.to_json(), encoding="utf-8")
    print(json.dumps(report["summary"], ensure_ascii=False, indent=2))
    print("artifact=%s" % (artifact_path if not args.no_write_artifact else "unchanged"))
    print("report=%s" % output)
    print("release=%s" % ((release.snapshot_id if release is not None else "blocked")))
    return 0 if verification.eligible else 2


if __name__ == "__main__":
    raise SystemExit(main())
