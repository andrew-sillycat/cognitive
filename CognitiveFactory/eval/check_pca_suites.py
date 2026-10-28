#!/usr/bin/env python3
"""Check the sealed EventRouting source suites without invoking an LLM.

This is the fast, repeatable gate for dataset completeness.  It deliberately
does not claim routing accuracy; that requires a separate model evaluation.
"""

from __future__ import annotations

import argparse
import hashlib
import json
from pathlib import Path
import sys

ROOT = Path(__file__).resolve().parents[1]
if str(ROOT) not in sys.path:
    sys.path.insert(0, str(ROOT))

from pca_runtime.scripts.assignment_event_adapter import (  # noqa: E402
    AssignmentEventAdapterError,
    load_assignment_event_index,
)


ROOTS = {
    "102": Path("/Users/andredw/workspace/EventRouting/eval/benchmark_cases"),
    "300": Path("/Users/andredw/workspace/EventRouting/eval/benchmark_cases_300"),
}


def _read(path: Path) -> dict:
    payload = json.loads(path.read_text(encoding="utf-8"))
    if not isinstance(payload, dict):
        raise ValueError("JSON root must be an object: %s" % path)
    return payload


_CURRENT_ROLE_TERMS = (
    "牵头",
    "主办",
    "负责",
    "具体实施",
    "组织实施",
    "会同",
    "配合",
    "协同",
)


def _equivalent_current_authority(payload: dict) -> tuple[bool, str]:
    """Detect source-side authority without using Gold or inventing a role.

    An OA/dispatch event is the strongest current-assignment channel, but a
    source package may already contain a governed current instruction, an
    explicitly attributed source paragraph, or an approved authority-cover
    projection.  These are equivalent *input coverage* signals only; the
    runtime still has to bind them to a WorkItem and close a proof before a
    role can be emitted.
    """

    facts = payload.get("routing_facts") or {}
    if not isinstance(facts, dict):
        facts = {}
    enrichment = facts.get("source_side_enrichment") or {}
    if isinstance(enrichment, dict):
        for row in enrichment.get("events") or []:
            if not isinstance(row, dict):
                continue
            if str(row.get("speech_act") or "").strip() != "current_instruction":
                continue
            quote = str(row.get("source_quote") or row.get("quote") or "").strip()
            if quote and str(row.get("evidence_level") or "").strip() in {
                "E1_CURRENT_SOURCE",
                "E1",
            }:
                return True, "source_side_current_instruction"

    for row in facts.get("source_obligations") or []:
        if not isinstance(row, dict):
            continue
        if str(row.get("applicability_scope") or "").strip() != "current_office_routing":
            continue
        subject = str(row.get("subject") or "").strip()
        quote = str(row.get("quote") or "").strip()
        if subject and quote and any(term in quote for term in _CURRENT_ROLE_TERMS):
            return True, "current_source_role"

    source_content = payload.get("source_content") or {}
    if isinstance(source_content, dict):
        for row in source_content.get("authority_covers") or []:
            if not isinstance(row, dict):
                continue
            provenance = row.get("provenance") or {}
            if isinstance(provenance, dict) and provenance.get("answer_side") is True:
                continue
            if str(row.get("source_role") or "").strip() == "source_authority_cover":
                if row.get("directive_sentences") or row.get("sha256"):
                    return True, "source_authority_cover"

    return False, "none"


def check_suite(
    suite: str,
    root: Path,
    *,
    assignment_event_index: dict | None = None,
) -> dict:
    source_paths = sorted((root / "source_cases").glob("*.source.json"))
    gold_paths = sorted((root / "hidden_gold").glob("*.gold.json"))
    source_by_id = {p.name[: -len(".source.json")]: p for p in source_paths}
    gold_by_id = {p.name[: -len(".gold.json")]: p for p in gold_paths}
    errors: list[str] = []
    source_schema_versions: set[str] = set()
    official_gold_cases = 0
    provisional_gold_cases = 0
    gold_label_statuses: set[str] = set()
    for case_id, path in source_by_id.items():
        try:
            payload = _read(path)
        except Exception as exc:
            errors.append("%s: %s" % (case_id, exc))
            continue
        source_schema_versions.add(str(payload.get("schema_version") or ""))
        for key in ("case_id", "document", "input_boundary", "source_content", "files"):
            if key not in payload:
                errors.append("%s: missing source field %s" % (case_id, key))
        if str(payload.get("case_id") or "") != case_id:
            errors.append("%s: embedded case_id mismatch" % case_id)
    for case_id, path in gold_by_id.items():
        try:
            payload = _read(path)
        except Exception as exc:
            errors.append("%s gold: %s" % (case_id, exc))
            continue
        if str(payload.get("case_id") or "") != case_id:
            errors.append("%s gold: embedded case_id mismatch" % case_id)
        if "resolved_roles" not in payload:
            errors.append("%s gold: missing resolved_roles" % case_id)
        if bool(payload.get("official_accuracy_eligible")):
            official_gold_cases += 1
        else:
            provisional_gold_cases += 1
        gold_label_status = str(payload.get("label_status") or "").strip()
        if gold_label_status:
            gold_label_statuses.add(gold_label_status)
    source_ids = set(source_by_id)
    gold_ids = set(gold_by_id)
    digest_rows = []
    assignment_event_cases = 0
    assignment_event_count = 0
    equivalent_current_authority_cases = 0
    equivalent_current_authority_channels: dict[str, int] = {}
    structured_source_cases = 0
    source_side_current_instruction_cases = 0
    source_obligation_cases = 0
    embedded_assignment_case_ids: set[str] = set()
    for case_id in sorted(source_by_id):
        path = source_by_id[case_id]
        payload = _read(path)
        authority_ready, authority_channel = _equivalent_current_authority(payload)
        if authority_ready:
            equivalent_current_authority_cases += 1
            equivalent_current_authority_channels[authority_channel] = (
                equivalent_current_authority_channels.get(authority_channel, 0) + 1
            )
        routing_facts = payload.get("routing_facts") or {}
        event_rows = []
        if isinstance(payload.get("assignment_events"), list):
            event_rows.extend(payload["assignment_events"])
        if isinstance(routing_facts, dict):
            for key in ("assignment_events", "current_assignments"):
                if isinstance(routing_facts.get(key), list):
                    event_rows.extend(routing_facts[key])
            if any(routing_facts.get(key) for key in ("source_obligations", "inline_responsibility_rows", "attachment_evidence_packets", "route_bearing_sections")):
                structured_source_cases += 1
            if routing_facts.get("source_obligations"):
                source_obligation_cases += 1
            enrichment = routing_facts.get("source_side_enrichment")
            if isinstance(enrichment, dict) and any(
                isinstance(row, dict)
                and str(row.get("speech_act") or "") == "current_instruction"
                for row in enrichment.get("events") or []
            ):
                source_side_current_instruction_cases += 1
        if event_rows:
            assignment_event_cases += 1
            assignment_event_count += len(event_rows)
            embedded_assignment_case_ids.add(case_id)
        digest_rows.append({
            "case_id": case_id,
            "source_sha256": hashlib.sha256(path.read_bytes()).hexdigest(),
            "source_fingerprint": str(payload.get("source_fingerprint") or ""),
        })
    digest = hashlib.sha256(json.dumps(digest_rows, ensure_ascii=False, sort_keys=True, separators=(",", ":")).encode("utf-8")).hexdigest()
    source_case_count = len(source_ids)
    external_cases = {
        str(case_id)
        for case_id, rows in (assignment_event_index or {}).get("cases", {}).items()
        if isinstance(rows, list) and rows
    }
    external_event_count = sum(
        len(rows)
        for case_id, rows in (assignment_event_index or {}).get("cases", {}).items()
        if str(case_id) in source_ids and isinstance(rows, list)
    )
    effective_assignment_case_ids = embedded_assignment_case_ids | (
        external_cases & source_ids
    )
    effective_assignment_cases = len(effective_assignment_case_ids)
    effective_assignment_coverage_rate = (
        effective_assignment_cases / source_case_count
        if source_case_count
        else 0.0
    )
    equivalent_current_authority_case_ids = {
        case_id
        for case_id in source_ids
        if _equivalent_current_authority(_read(source_by_id[case_id]))[0]
    }
    effective_current_authority_case_ids = (
        effective_assignment_case_ids | equivalent_current_authority_case_ids
    )
    effective_current_authority_cases = len(effective_current_authority_case_ids)
    effective_current_authority_coverage_rate = (
        effective_current_authority_cases / source_case_count
        if source_case_count
        else 0.0
    )
    assignment_coverage_rate = (
        assignment_event_cases / source_case_count
        if source_case_count
        else 0.0
    )
    # Dataset completeness and production accuracy readiness are different
    # gates.  A source/Gold pair can be perfectly paired while the runtime
    # still has no current OA/dispatch assignment channel.  Keep this
    # diagnostic explicit so a complete fixture is never mistaken for a
    # 90%-ready production evaluation.
    production_readiness = {
        "current_assignment_channel_cases": effective_current_authority_cases,
        "current_assignment_channel_coverage_rate": round(
            effective_current_authority_coverage_rate, 6
        ),
        "closed_proof_eval_ready": effective_current_authority_cases > 0,
        "ninety_percent_gate_ready": (
            source_case_count > 0
            and effective_current_authority_cases == source_case_count
        ),
        "status": (
            "ready_for_full_current_assignment_eval"
            if source_case_count > 0 and effective_current_authority_cases == source_case_count
            else "blocked_missing_current_assignment_channel"
        ),
        "decision_boundary": (
            "完整配对只证明数据集边界；90%生产闸还要求每个案例有可定位的"
            "当前分派事件或等价权威来源，不能用Gold、历史拟办或候选召回替代"
        ),
    }
    return {
        "suite": suite,
        "root": str(root),
        "source_cases": len(source_ids),
        "gold_cases": len(gold_ids),
        "paired_cases": len(source_ids & gold_ids),
        "official_gold_cases": official_gold_cases,
        "provisional_gold_cases": provisional_gold_cases,
        "gold_label_statuses": sorted(gold_label_statuses),
        "reference_quality": {
            "official_cases": official_gold_cases,
            "provisional_cases": provisional_gold_cases,
            "official_coverage_rate": round(
                official_gold_cases / len(source_ids), 6
            ) if source_ids else 0.0,
            "status": (
                "official"
                if source_ids and official_gold_cases == len(source_ids)
                else "provisional_only"
                if provisional_gold_cases
                else "missing"
            ),
            "decision_boundary": "provisional Gold 仅用于离线诊断，不能单独证明生产准确率",
        },
        "missing_gold": sorted(source_ids - gold_ids),
        "extra_gold": sorted(gold_ids - source_ids),
        "source_schema_versions": sorted(source_schema_versions),
        "assignment_event_cases": assignment_event_cases,
        "assignment_event_count": assignment_event_count,
        "external_assignment_event_cases": len(external_cases & source_ids),
        "external_assignment_event_count": external_event_count,
        "external_assignment_missing_cases": sorted(source_ids - external_cases),
        "external_assignment_unexpected_cases": sorted(external_cases - source_ids),
        "external_assignment_unscoped_count": len(
            (assignment_event_index or {}).get("unscoped_events") or []
        ),
        "external_assignment_diagnostics": list(
            (assignment_event_index or {}).get("diagnostics") or []
        ),
        "effective_assignment_event_cases": effective_assignment_cases,
        "effective_assignment_event_coverage_rate": round(
            effective_assignment_coverage_rate, 6
        ),
        "equivalent_current_authority_cases": equivalent_current_authority_cases,
        "equivalent_current_authority_channels": dict(
            sorted(equivalent_current_authority_channels.items())
        ),
        "effective_current_authority_cases": effective_current_authority_cases,
        "effective_current_authority_coverage_rate": round(
            effective_current_authority_coverage_rate, 6
        ),
        "structured_source_cases": structured_source_cases,
        "source_obligation_cases": source_obligation_cases,
        "source_side_current_instruction_cases": source_side_current_instruction_cases,
        "current_assignment_channel_ready": assignment_event_cases > 0,
        "production_readiness": production_readiness,
        "content_digest": "sha256:" + digest,
        "valid": not errors and source_ids == gold_ids,
        "errors": errors,
    }


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--suite", choices=("102", "300", "all"), default="all")
    parser.add_argument(
        "--assignment-events",
        type=Path,
        help="optional OA/督办/交办/会签 event directory or JSON/CSV/SQLite source",
    )
    parser.add_argument(
        "--assignment-events-table",
        help="SQLite table name when --assignment-events has multiple tables",
    )
    parser.add_argument("--out", type=Path)
    args = parser.parse_args()
    assignment_event_index = None
    if args.assignment_events:
        try:
            assignment_event_index = load_assignment_event_index(
                args.assignment_events,
                table=args.assignment_events_table,
            )
        except AssignmentEventAdapterError as exc:
            raise SystemExit(f"无法加载外部责任事件: {exc}") from exc
    suites = ROOTS if args.suite == "all" else {args.suite: ROOTS[args.suite]}
    report = {
        suite: check_suite(
            suite,
            root.resolve(),
            assignment_event_index=assignment_event_index,
        )
        for suite, root in suites.items()
    }
    payload = {"schema_version": "pca-dataset-completeness/1.1", "suites": report, "valid": all(row["valid"] for row in report.values())}
    if args.out:
        args.out.parent.mkdir(parents=True, exist_ok=True)
        args.out.write_text(json.dumps(payload, ensure_ascii=False, indent=2), encoding="utf-8")
    print(json.dumps(payload, ensure_ascii=False, indent=2))
    return 0 if payload["valid"] else 2


if __name__ == "__main__":
    raise SystemExit(main())
