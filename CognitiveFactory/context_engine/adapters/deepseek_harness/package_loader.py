"""Load and verify a CognitiveFactory artifact for a Harness sidecar."""

from __future__ import annotations

from dataclasses import dataclass
import hashlib
import json
import os
from pathlib import Path
from typing import Any

from ...factory import CognitiveFactory, InferenceMachineArtifact, VerificationReport
from ...runtime.service import ContextEngine


@dataclass(frozen=True)
class LoadedPackage:
    """Artifact, verification attestation and fresh runtime for one process."""

    artifact: InferenceMachineArtifact
    verification: VerificationReport
    runtime: ContextEngine
    pca_runtime: Any | None = None


def _bundle_digest(root: Path) -> str:
    """Compute the same content digest that the PCA pack manifest declares."""

    if not root.is_dir():
        raise ValueError("runtime bundle does not exist: %s" % root)
    digest = hashlib.sha256()
    files = [
        path
        for path in root.rglob("*")
        if path.is_file()
        and "__pycache__" not in path.parts
        # Derived indexes are release artifacts, not part of the logical
        # runtime-source digest. They are checked by the package manifest.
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


def _verify_pca_runtime_binding(binding: Any, package_root: Path | None = None) -> None:
    """Refuse to run a PCA artifact against a different local runtime bundle."""

    if not isinstance(binding, dict):
        raise ValueError("PCA artifact runtime_binding must be an object")
    declared_root = str(binding.get("runtime_root") or "").strip()
    declared_digest = str(binding.get("runtime_bundle_sha256") or "").strip()
    if not declared_root or not declared_digest:
        raise ValueError("PCA artifact runtime bundle binding is incomplete")
    project_root = package_root or Path(__file__).resolve().parents[3]
    runtime_root = (project_root / declared_root).resolve()
    logical_files = None
    manifest_path = project_root / "runtime-manifest.yaml"
    if package_root and manifest_path.is_file():
        package_manifest = json.loads(manifest_path.read_text(encoding="utf-8"))
        logical_files = package_manifest.get("domain_files")
        if logical_files:
            runtime_root = project_root
    try:
        runtime_root.relative_to(project_root)
    except ValueError as exc:
        raise ValueError("PCA artifact runtime_root escapes the project root") from exc
    if logical_files:
        package_files = {}
        for relative, mapped in sorted(logical_files.items()):
            path = (project_root / mapped).resolve()
            try:
                path.relative_to(project_root)
            except ValueError as exc:
                raise ValueError("domain file map escapes package") from exc
            package_files[mapped] = hashlib.sha256(path.read_bytes()).hexdigest()
        if package_files != (package_manifest.get("domain_package_files") or {}):
            raise ValueError("PCA packaged domain digest mismatch")
        if package_manifest.get("domain_source_digest") != declared_digest:
            raise ValueError("PCA source runtime digest mismatch")
        actual_digest = declared_digest
    else:
        actual_digest = _bundle_digest(runtime_root)
    if actual_digest != declared_digest:
        raise ValueError(
            "PCA runtime bundle digest mismatch: declared=%s actual=%s"
            % (declared_digest, actual_digest)
        )


def load_package(
    path: str | Path,
    *,
    env_path: str | Path | None = None,
    provider: str | None = None,
    model: str | None = None,
    co_model: str | None = None,
    case_db_path: str | Path | None = None,
    knowledge_index_path: str | Path | None = None,
    graph_rag_mode: str = "graph_fts",
) -> LoadedPackage:
    """Load an artifact, recompute its contract gate, and create a fresh runtime.

    The server refuses tampered or invalid artifacts before opening stdin. For
    a ``pca_context_engine`` binding it also attaches the migrated PCA runtime;
    generic Journey artifacts continue to use the built-in runtime. A
    production deployment may additionally supply a serialized attestation and
    require a simulation gate; this reference loader keeps the local contract
    gate self-contained and deterministic.
    """

    artifact = InferenceMachineArtifact.from_json(Path(path).read_text(encoding="utf-8"))
    factory = CognitiveFactory()
    verification = factory.verify(artifact)
    if not verification.eligible:
        failures = ", ".join(verification.failures) or "unknown verification failure"
        raise ValueError("artifact verification failed: %s" % failures)
    runtime = factory.load_runtime(
        artifact,
        verification=verification,
        require_verified=True,
    )
    pca_runtime = None
    binding = (artifact.package.get("runtime_binding") or {}) if artifact.package else {}
    if isinstance(binding, dict) and binding.get("kind") == "pca_context_engine":
        package_root = Path(path).resolve().parent
        _verify_pca_runtime_binding(binding, package_root if (package_root / "runtime-manifest.yaml").is_file() else None)
        from ..pca import PCAContextEngine

        declared_revision = str(binding.get("runtime_bundle_revision") or "").strip()
        if declared_revision and declared_revision != PCAContextEngine.capability_revision:
            raise ValueError(
                "PCA runtime bundle revision mismatch: declared=%s actual=%s"
                % (declared_revision, PCAContextEngine.capability_revision)
            )

        ontology = (artifact.package.get("ontology") or {}) if artifact.package else {}
        procedure_qualifier = (
            ontology.get("procedure_qualifier") or {}
            if isinstance(ontology, dict)
            else {}
        )
        pca_runtime = PCAContextEngine(
            env_path=env_path,
            provider=provider,
            model=model,
            co_model=co_model,
            case_db_path=case_db_path or os.environ.get("COGNITIVE_SQLITE_PATH") or ":memory:",
            knowledge_index_path=knowledge_index_path,
            graph_rag_mode=graph_rag_mode,
            procedure_qualifier_catalog=procedure_qualifier,
            procedure_qualifier_mode=(
                binding.get("procedure_qualifier_mode")
                or procedure_qualifier.get("default_mode")
            ),
        )
    return LoadedPackage(artifact, verification, runtime, pca_runtime)


__all__ = ["LoadedPackage", "load_package"]
