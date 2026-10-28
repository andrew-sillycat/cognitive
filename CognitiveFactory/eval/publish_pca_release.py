#!/usr/bin/env python3
"""Publish an immutable full PCA snapshot only after its evaluation gates pass."""

from __future__ import annotations

import argparse
from datetime import datetime
import hashlib
import json
from pathlib import Path
import sys
import tempfile
from typing import Any


ROOT = Path(__file__).resolve().parents[1]
DEFAULT_PACKAGE_ROOT = Path(
    "/Users/andredw/workspace/CognitiveSolution/福田拟办/package"
)
if str(ROOT) not in sys.path:
    sys.path.insert(0, str(ROOT))

from context_engine.factory import CognitiveFactory, InferenceMachineArtifact, TestReport  # noqa: E402
from eval.run_pca_eval import _bundle_digest  # noqa: E402
from cognitive_factory.runtime_package import build_package  # noqa: E402


def _read(path: Path) -> dict[str, Any]:
    value = json.loads(path.read_text(encoding="utf-8"))
    if not isinstance(value, dict):
        raise ValueError("JSON root must be an object: %s" % path)
    return value


def _file_digest(path: Path) -> str:
    return hashlib.sha256(path.read_bytes()).hexdigest()


def _write_immutable(path: Path, payload: str) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    if path.exists():
        if path.read_text(encoding="utf-8") != payload:
            raise ValueError("immutable release target already exists with different content: %s" % path)
        return
    with path.open("x", encoding="utf-8") as handle:
        handle.write(payload)


def _write_pointer(path: Path, payload: str) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    with tempfile.NamedTemporaryFile(mode="w", encoding="utf-8", dir=path.parent, delete=False) as handle:
        temporary = Path(handle.name)
        handle.write(payload)
    try:
        temporary.replace(path)
    finally:
        temporary.unlink(missing_ok=True)


def _release_gate_failures(
    summary: dict[str, Any],
    *,
    environment: str,
) -> tuple[str, ...]:
    """Return release-blocking reasons before touching the release registry."""

    failures: list[str] = []
    if not bool(summary.get("evaluation_gate")):
        failures.append("evaluation_gate_failed")
    if not bool((summary.get("accuracy_gate") or {}).get("passed")):
        failures.append("accuracy_gate_failed")
    if not bool((summary.get("authority_input_gate") or {}).get("passed")):
        failures.append("authority_input_gate_failed")
    if not bool((summary.get("suite_scope_gate") or {}).get("passed")):
        failures.append("suite_scope_gate_failed")
    if str(environment or "").strip().lower() == "production":
        if not bool((summary.get("official_accuracy_gate") or {}).get("passed")):
            failures.append("official_accuracy_gate_failed")
    return tuple(failures)


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--evaluation-report", type=Path, required=True)
    parser.add_argument("--ab-report", type=Path)
    parser.add_argument("--environment", choices=("qa", "staging", "production"), default="staging")
    parser.add_argument(
        "--package-root",
        type=Path,
        default=DEFAULT_PACKAGE_ROOT,
        help="immutable PCA runtime/release directory (default: CognitiveSolution/福田拟办/package)",
    )
    parser.add_argument("--activate-procedure", action="store_true", help="require a passing A/B gate and record active activation")
    parser.add_argument("--parent-version", help="previous complete package version, not an old artifact-only record")
    parser.add_argument("--package-version", help="full package revision, defaults to domain artifact revision")
    parser.add_argument("--definition-root", type=Path, help="solution definition pack; defaults to Factory pack")
    args = parser.parse_args()
    package_root = args.package_root.resolve()

    evaluation_path = args.evaluation_report.resolve()
    evaluation_report = _read(evaluation_path)
    evaluation_summary = evaluation_report.get("summary") or {}
    gate_failures = _release_gate_failures(
        evaluation_summary,
        environment=args.environment,
    )
    if gate_failures:
        raise SystemExit("release gates failed: %s" % ", ".join(gate_failures))
    ab_path = args.ab_report.resolve() if args.ab_report else None
    ab_report = _read(ab_path) if ab_path else None
    if args.activate_procedure and not bool(((ab_report or {}).get("replacement_gate") or {}).get("passed")):
        raise SystemExit("active procedure mode requires a passing A/B replacement gate")

    factory = CognitiveFactory()
    definition_root = (args.definition_root or (package_root.parent / "definition")).resolve()
    if definition_root.is_file():
        raise SystemExit("definition root must be a directory")
    pack = factory.load_pack("pca-context-engine", data_root=definition_root) if (definition_root / "pack.json").is_file() else factory.load_pack("pca-context-engine")
    build = factory.build(pack)
    artifact = build.artifact
    engine_report = evaluation_report.get("engine") or {}
    for key, expected in (
        ("artifact_id", artifact.artifact_id),
        ("artifact_digest", artifact.digest),
    ):
        if engine_report.get(key) != expected:
            raise SystemExit("evaluation report %s does not match current whole artifact" % key)
    binding = artifact.package.get("runtime_binding") or {}
    if args.activate_procedure and binding.get("procedure_qualifier_mode") != "active":
        raise SystemExit("activation requires an artifact built with active procedure mode")
    runtime_digest = _bundle_digest(ROOT / "pca_runtime")
    if binding.get("runtime_bundle_sha256") != runtime_digest:
        raise SystemExit("runtime bundle digest does not match artifact binding")
    if ab_report is not None:
        if ab_report.get("artifact_id") != artifact.artifact_id or ab_report.get("artifact_digest") != artifact.digest:
            raise SystemExit("A/B report does not match current whole artifact")

    rows = [row for row in evaluation_report.get("results") or [] if isinstance(row, dict)]
    dataset = evaluation_report.get("dataset") or {}
    factory.register_dataset(dataset)
    evaluation = TestReport(
        suite_id="pca-release-evaluation",
        artifact_id=artifact.artifact_id,
        passed=bool(evaluation_summary.get("evaluation_gate")),
        case_count=len(rows),
        cases=tuple({
            "case_id": row.get("case_id"),
            "passed": bool(row.get("execution_ok")),
            "business_exact": row.get("business_exact"),
        } for row in rows),
        mode="pca_procedure_%s" % (
            (evaluation_report.get("experiment") or {}).get("procedure_qualifier_mode")
            or "unknown"
        ),
        dataset_id=str(dataset.get("dataset_id") or "pca-evaluation"),
        dataset_revision=str(dataset.get("revision") or "unversioned"),
        dataset_digest=str(dataset.get("content_digest") or "unbound"),
    )
    verification = factory.verify(build, reports={"test": evaluation})
    if not verification.eligible:
        raise SystemExit("Factory verification blocked release: %s" % ", ".join(verification.failures))
    snapshot = factory.release(
        build,
        environment=args.environment,
        verification=verification,
        actor="pca-whole-package-release",
    )

    # Release pointers belong to the solution control plane, never inside a
    # versioned package directory.
    release_root = package_root.parent / "releases" / "pca-context-engine" / args.environment
    active_path = release_root / "active.json"
    previous = _read(active_path) if active_path.is_file() else {}
    immutable_artifact = (
        package_root.parent / "releases" / "artifacts" / "pca-context-engine"
        / artifact.pack_revision / (artifact.digest + ".json")
    )
    artifact_text = artifact.to_json()
    if immutable_artifact.is_file():
        # Keep its original creation metadata; a rebuild timestamp is not a new release.
        historical = InferenceMachineArtifact.from_json(immutable_artifact.read_text(encoding="utf-8"))
        if historical.digest_payload() != artifact.digest_payload():
            raise SystemExit("historical artifact differs from this build")
        artifact_text = immutable_artifact.read_text(encoding="utf-8")
    with tempfile.TemporaryDirectory(prefix="pca-release-input-") as temporary:
        artifact_input = Path(temporary) / "artifact.json"
        artifact_input.write_text(artifact_text, encoding="utf-8")
        version_root, package_manifest = build_package(
            artifact_input, package_root, parent_version=args.parent_version,
            package_version=args.package_version, definition_root=definition_root if (definition_root / "pack.json").is_file() else None,
        )
    package_digest = package_manifest["package_digest"]
    evaluated_package = engine_report.get("runtime_package_digest")
    if evaluated_package and evaluated_package != package_digest:
        raise SystemExit("evaluation report belongs to a different full runtime package")
    if args.environment == "production" and evaluated_package != package_digest:
        raise SystemExit("production requires evaluation bound to the full runtime package digest")
    # A different filename/schema preserves all old artifact-only release records.
    release_path = release_root / ("%s-package-%s.json" % (package_manifest["version"], package_digest[:16]))
    _write_immutable(immutable_artifact, artifact_text)
    record = {
        "schema_version": "pca-whole-package-release/2.0",
        "release_id": "pca-release:%s:%s:%s" % (
            package_manifest["version"], package_digest[:16], args.environment
        ),
        "created_at": datetime.now().astimezone().isoformat(timespec="seconds"),
        "environment": args.environment,
        "status": "active_pointer" if args.activate_procedure else "staging_shadow",
        "parent_release_id": previous.get("release_id"),
        "factory_snapshot": snapshot.to_dict(),
        "whole_package": {
            "package_path": str(version_root.relative_to(package_root)),
            "package_digest": package_digest,
            "runtime_manifest": str((version_root / "runtime-manifest.yaml").relative_to(package_root)),
            "artifact_id": artifact.artifact_id,
            "artifact_digest": artifact.digest,
            "artifact_path": str(immutable_artifact),
            "pack_revision": artifact.pack_revision,
            "runtime_bundle_revision": binding.get("runtime_bundle_revision"),
            "runtime_bundle_sha256": runtime_digest,
            "procedure_qualifier_revision": (
                ((artifact.package.get("ontology") or {}).get("procedure_qualifier") or {}).get("revision")
            ),
            "procedure_qualifier_mode": "active" if args.activate_procedure else binding.get("procedure_qualifier_mode", "shadow"),
            "invariant": "all runtime files, definitions, skills and deployment entrypoints are one immutable snapshot",
        },
        "evidence": {
            "evaluation_scope": "full_runtime_package" if evaluated_package else "historical_artifact_and_domain_runtime_only",
            "evaluation_report": str(evaluation_path),
            "evaluation_report_sha256": _file_digest(evaluation_path),
            "ab_report": str(ab_path) if ab_path else None,
            "ab_report_sha256": _file_digest(ab_path) if ab_path else None,
            "verification_digest": verification.report_digest,
        },
        "activation": {
            "requested": bool(args.activate_procedure),
            "ab_replacement_gate_passed": bool(
                ((ab_report or {}).get("replacement_gate") or {}).get("passed")
            ),
            "rollback_target": previous.get("release_id"),
        },
    }
    if release_path.is_file():
        existing = _read(release_path)
        for key in ("environment", "status", "whole_package", "evidence"):
            if existing.get(key) != record.get(key):
                raise SystemExit("immutable release record differs: %s" % key)
        # Idempotent publication keeps its first timestamp and parent, not itself.
        record = existing
    record_text = json.dumps(record, ensure_ascii=False, indent=2, sort_keys=True)
    _write_immutable(release_path, record_text)
    _write_pointer(active_path, record_text)
    print(json.dumps({
        "release": str(release_path),
        "artifact": str(immutable_artifact),
        "package": str(version_root),
        "package_digest": package_digest,
        "active_pointer": str(active_path),
        "release_id": record["release_id"],
        "procedure_mode": record["whole_package"]["procedure_qualifier_mode"],
    }, ensure_ascii=False, indent=2))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
