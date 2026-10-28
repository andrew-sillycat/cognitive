"""Deterministic context-selection simulation and release gate.

This is a local shadow harness, not a claim that a language model or a real
customer channel has been evaluated.  It mirrors the useful part of Sierra's
simulation workflow: replay a scenario with an initial runtime context and
assert that only the intended blocks are disclosed before a release is
promoted.
"""

from __future__ import annotations

from dataclasses import dataclass, field
from typing import Any, Mapping, Optional, Sequence

from context_engine.runtime.service import ContextEngine


@dataclass(frozen=True)
class SimulationCase:
    case_id: str
    journey_id: str
    runtime: Mapping[str, Any] = field(default_factory=dict)
    observation: Mapping[str, Any] = field(default_factory=dict)
    disclosure_level: Optional[int] = None
    expected_included_blocks: Sequence[str] = field(default_factory=tuple)
    expected_omitted_reasons: Sequence[str] = field(default_factory=tuple)
    # Optional sealed-fixture inputs for callers (such as the Factory) that
    # create a fresh runtime for the simulation.  Existing callers that seed
    # the engine once can continue using the original seven fields.
    source_records: Sequence[Mapping[str, Any]] = field(default_factory=tuple)
    state: Mapping[str, Any] = field(default_factory=dict)


def run_context_simulation(engine: ContextEngine, cases: Sequence[SimulationCase]) -> dict[str, Any]:
    rows: list[dict[str, Any]] = []
    for case in cases:
        # A case may carry a small sealed source fixture.  Ingestion remains
        # deterministic and idempotent, while the execution host still owns
        # all external acquisition and credentials.
        source_records = case.source_records
        if isinstance(source_records, Mapping):
            source_records = (source_records,)
        for source_record in source_records or ():
            engine.ingest(source_record)
        try:
            result = engine.analyze(
                case.journey_id,
                runtime=case.runtime,
                observation=case.observation,
                state=case.state or None,
                disclosure_level=case.disclosure_level,
                include_trace=True,
            )
        except Exception as exc:
            # A missing/invalid fixture is a failed simulation case, not a
            # process crash.  This lets the release gate explain why a pack
            # is ineligible and preserves the remaining case results.
            rows.append(
                {
                    "case_id": case.case_id,
                    "passed": False,
                    "included_block_ids": [],
                    "missing_expected_blocks": sorted(set(case.expected_included_blocks)),
                    "unexpected_blocks": [],
                    "omission_reasons": [],
                    "missing_expected_reasons": sorted(set(case.expected_omitted_reasons)),
                    "trace": [],
                    "error": str(exc),
                    "error_type": exc.__class__.__name__,
                }
            )
            continue
        included = set(result["context_selection"].get("included_block_ids", ()))
        expected = set(case.expected_included_blocks)
        missing = sorted(expected - included)
        unexpected = sorted(included - expected) if expected else []
        reasons = {row.get("reason") for row in result.get("context_trace", ()) if row.get("status") == "omitted"}
        missing_reasons = sorted(set(case.expected_omitted_reasons) - reasons)
        passed = not missing and not missing_reasons
        rows.append({
            "case_id": case.case_id,
            "passed": passed,
            "included_block_ids": sorted(included),
            "missing_expected_blocks": missing,
            "unexpected_blocks": unexpected,
            "omission_reasons": sorted(reasons),
            "missing_expected_reasons": missing_reasons,
            "trace": result.get("context_trace", []),
        })
    return {
        "schema_version": "contextengine-context-simulation/1.0",
        "mode": "deterministic_shadow",
        "case_count": len(rows),
        "passed": sum(1 for row in rows if row["passed"]),
        "eligible": bool(rows) and all(row["passed"] for row in rows),
        "cases": rows,
    }


def release_gate(report: Mapping[str, Any]) -> dict[str, Any]:
    """Return a reviewable gate result; it never promotes a release itself."""

    cases = list(report.get("cases") or ())
    failed = [str(row.get("case_id")) for row in cases if not row.get("passed")]
    return {
        "schema_version": "contextengine-release-gate/1.0",
        "eligible": bool(cases) and not failed,
        "failed_case_ids": failed,
        "source_report_schema": report.get("schema_version"),
    }


__all__ = ["SimulationCase", "release_gate", "run_context_simulation"]
