#!/usr/bin/env python3
"""Bind a merged PCA suite report to CognitiveFactory verification/release."""

from __future__ import annotations

import argparse
import json
from pathlib import Path

from context_engine.factory import CognitiveFactory, TestReport


MANIFESTS = {
    "102": Path(__file__).resolve().parent / "manifests" / "pca-eventrouting-102.json",
    "300": Path(__file__).resolve().parent / "manifests" / "pca-eventrouting-300.json",
}


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--suite", choices=tuple(MANIFESTS), required=True)
    parser.add_argument("--report", type=Path, required=True)
    parser.add_argument("--environment", default="staging")
    args = parser.parse_args()
    merged_path = args.report.resolve()
    merged = json.loads(merged_path.read_text(encoding="utf-8"))
    if not isinstance(merged, dict):
        raise SystemExit("merged report must be an object")
    factory = CognitiveFactory()
    dataset = factory.register_dataset(json.loads(MANIFESTS[args.suite].read_text(encoding="utf-8")))
    build = factory.build("pca-context-engine")
    summary = merged.get("summary") or {}
    accuracy_gate = summary.get("accuracy_gate") or {}
    authority_input_gate = summary.get("authority_input_gate") or {}
    # A legacy merged report may say that all calls executed successfully but
    # omit the whole-suite accuracy gate.  Such a report is not releasable.
    evaluation_passed = (
        bool(summary.get("evaluation_gate"))
        and bool(accuracy_gate.get("passed"))
        and bool(authority_input_gate.get("passed"))
    )
    if args.environment == "production":
        if not bool((summary.get("official_accuracy_gate") or {}).get("passed")):
            evaluation_passed = False
    evaluation = TestReport(
        suite_id="pca-regression",
        artifact_id=build.artifact.artifact_id,
        passed=evaluation_passed,
        case_count=len(merged.get("results") or []),
        cases=tuple(
            {
                "case_id": row.get("case_id"),
                "passed": bool(row.get("execution_ok")),
                "score_status": row.get("score_status"),
                "business_exact": row.get("business_exact"),
            }
            for row in merged.get("results") or []
            if isinstance(row, dict)
        ),
        mode="migrated_pca_runtime_sharded",
        dataset_id=dataset.dataset_id,
        dataset_revision=dataset.revision,
        dataset_digest=dataset.content_digest,
    )
    verification = factory.verify(build, reports={"test": evaluation})
    release = None
    if verification.eligible:
        release = factory.release(
            build,
            environment=args.environment,
            verification=verification,
            actor="pca-context-engine-suite-attestation",
        )
    attestation = {
        "schema_version": "pca-context-engine-suite-attestation/1.0",
        "suite": args.suite,
        "report": str(merged_path),
        "dataset": dataset.to_dict(),
        "artifact": build.artifact.to_dict(),
        "evaluation": evaluation.to_dict(),
        "accuracy_gate": accuracy_gate,
        "authority_input_gate": authority_input_gate,
        "official_accuracy_gate": summary.get("official_accuracy_gate") or {},
        "verification": verification.to_dict(),
        "release": release.to_dict() if release is not None else None,
    }
    out = merged_path.with_name(merged_path.stem + "-attestation.json")
    out.write_text(json.dumps(attestation, ensure_ascii=False, indent=2), encoding="utf-8")
    print(json.dumps({"suite": args.suite, "eligible": verification.eligible, "release": release.snapshot_id if release else None, "out": str(out)}, ensure_ascii=False, indent=2))
    return 0 if verification.eligible else 2


if __name__ == "__main__":
    raise SystemExit(main())
