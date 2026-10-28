"""Standard manifest for loading one solution's source pack and artifact."""

from __future__ import annotations

import argparse
from dataclasses import dataclass, field
import json
from pathlib import Path
from typing import Any, Mapping

import yaml

from context_engine.factory import InferenceMachineArtifact, ValidationIssue, ValidationReport


MANIFEST_SCHEMA = "dintal-solution-manifest/1.0"
SOURCE_KINDS = frozenset({"industry_pack", "artifact_only"})


def _text(value: Any, name: str, *, required: bool = True) -> str:
    result = str(value or "").strip()
    if required and not result:
        raise ValueError(f"{name} must not be blank")
    return result


def _tuple_text(value: Any, name: str) -> tuple[str, ...]:
    if value is None:
        return ()
    if isinstance(value, str):
        value = (value,)
    if not isinstance(value, (list, tuple)):
        raise ValueError(f"{name} must be a list of strings")
    return tuple(_text(item, name) for item in value)


def _resolve(base: Path, value: str) -> Path:
    candidate = Path(value)
    return candidate if candidate.is_absolute() else (base / candidate).resolve()


@dataclass(frozen=True)
class SolutionManifest:
    """A small, portable pointer to source definitions, datasets and package."""

    solution_id: str
    pack_id: str
    label: str
    revision: str
    root: Path
    source_kind: str
    source_data_root: str | None
    artifact_path: str
    dataset_roots: tuple[str, ...] = ()
    dataset_manifest_paths: tuple[str, ...] = ()
    eval_profiles: tuple[str, ...] = ()
    runtime: Mapping[str, Any] = field(default_factory=dict)
    metadata: Mapping[str, Any] = field(default_factory=dict)
    source: Path | None = None

    @classmethod
    def from_mapping(
        cls,
        payload: Mapping[str, Any],
        *,
        root: Path,
        source: Path | None = None,
    ) -> "SolutionManifest":
        if not isinstance(payload, Mapping):
            raise ValueError("solution manifest must be a mapping")
        if payload.get("schema_version") != MANIFEST_SCHEMA:
            raise ValueError(
                f"unsupported solution manifest schema: {payload.get('schema_version')!r}"
            )
        source_config = payload.get("source") or {}
        artifact_config = payload.get("artifact") or {}
        datasets = payload.get("datasets") or {}
        if not isinstance(source_config, Mapping):
            raise ValueError("source must be an object")
        if not isinstance(artifact_config, Mapping):
            raise ValueError("artifact must be an object")
        if not isinstance(datasets, Mapping):
            raise ValueError("datasets must be an object")
        source_kind = _text(source_config.get("kind", "industry_pack"), "source.kind").lower()
        if source_kind not in SOURCE_KINDS:
            raise ValueError(f"unsupported source.kind: {source_kind}")
        data_root = source_config.get("data_root")
        return cls(
            solution_id=_text(payload.get("solution_id"), "solution_id"),
            pack_id=_text(payload.get("pack_id"), "pack_id"),
            label=_text(payload.get("label", payload.get("solution_id")), "label"),
            revision=_text(payload.get("revision"), "revision"),
            root=Path(root).resolve(),
            source_kind=source_kind,
            source_data_root=str(data_root).strip() if data_root else None,
            artifact_path=_text(artifact_config.get("path"), "artifact.path"),
            dataset_roots=_tuple_text(datasets.get("roots"), "datasets.root"),
            dataset_manifest_paths=_tuple_text(
                datasets.get("manifest_paths"), "datasets.manifest_path"
            ),
            eval_profiles=_tuple_text(payload.get("eval_profiles"), "eval_profile"),
            runtime=dict(payload.get("runtime", {}) or {}),
            metadata=dict(payload.get("metadata", {}) or {}),
            source=Path(source).resolve() if source else None,
        )

    @classmethod
    def from_file(cls, path: str | Path) -> "SolutionManifest":
        source = Path(path).expanduser().resolve()
        with source.open("r", encoding="utf-8") as handle:
            payload = yaml.safe_load(handle) or {}
        return cls.from_mapping(payload, root=source.parent, source=source)

    def resolve(self, value: str) -> Path:
        return _resolve(self.root, value)

    @property
    def source_root(self) -> Path | None:
        return _resolve(self.root, self.source_data_root) if self.source_data_root else None

    @property
    def artifact_file(self) -> Path:
        return self.resolve(self.artifact_path)

    @property
    def dataset_root_paths(self) -> tuple[Path, ...]:
        return tuple(self.resolve(path) for path in self.dataset_roots)

    @property
    def dataset_manifest_files(self) -> tuple[Path, ...]:
        return tuple(self.resolve(path) for path in self.dataset_manifest_paths)

    def load_pack(self, factory: Any):
        """Load source definitions through the existing Factory loader."""

        if self.source_kind != "industry_pack" or self.source_root is None:
            raise ValueError("manifest has no industry_pack source")
        return factory.load_pack(self.pack_id, data_root=self.source_root)

    def load_artifact(self) -> InferenceMachineArtifact:
        return InferenceMachineArtifact.from_json(
            self.artifact_file.read_text(encoding="utf-8")
        )

    def register_datasets(self, factory: Any) -> tuple[Any, ...]:
        """Register only explicitly listed JSON manifests; never guess data files."""

        return tuple(factory.register_dataset(path) for path in self.dataset_manifest_files)

    def build_and_release(
        self,
        factory: Any,
        *,
        environment: str = "staging",
        suite: str = "contract",
        cases: Any = None,
        dataset: Any = None,
        require_simulation: bool = False,
        actor: str = "cognitive-solution-manifest",
    ) -> dict[str, Any]:
        """Run the existing Factory control-plane pipeline for this solution."""

        manifest_report = self.validate()
        if not manifest_report.valid:
            codes = ", ".join(issue.code for issue in manifest_report.errors)
            raise ValueError(f"cannot run invalid solution manifest: {codes}")
        pack = self.load_pack(factory)
        return factory.build_and_release(
            pack,
            environment=environment,
            suite=suite,
            cases=cases,
            dataset=dataset,
            require_simulation=require_simulation,
            actor=actor,
        )

    def validate(self) -> ValidationReport:
        issues: list[ValidationIssue] = []
        checks: dict[str, Any] = {
            "manifest_schema": MANIFEST_SCHEMA,
            "manifest_source": str(self.source) if self.source else "",
            "solution_id": self.solution_id,
            "pack_id": self.pack_id,
            "source_kind": self.source_kind,
            "paths": {},
        }

        if Path(self.artifact_path).is_absolute():
            issues.append(
                ValidationIssue(
                    "absolute_artifact_path",
                    "artifact.path must be relative to the solution root",
                    path="artifact.path",
                )
            )
        artifact_file = self.artifact_file
        checks["paths"]["artifact"] = {
            "path": str(artifact_file),
            "exists": artifact_file.is_file(),
        }
        artifact: InferenceMachineArtifact | None = None
        if not artifact_file.is_file():
            issues.append(
                ValidationIssue(
                    "artifact_missing",
                    f"artifact does not exist: {artifact_file}",
                    path="artifact.path",
                )
            )
        else:
            try:
                artifact = self.load_artifact()
                checks["artifact"] = {
                    "artifact_id": artifact.artifact_id,
                    "pack_id": artifact.pack_id,
                    "pack_revision": artifact.pack_revision,
                    "digest_matches": artifact.computed_digest == artifact.digest,
                    "id_matches_digest": artifact.artifact_id == artifact.expected_artifact_id,
                }
                if artifact.pack_id != self.pack_id:
                    issues.append(
                        ValidationIssue(
                            "artifact_pack_mismatch",
                            f"artifact pack_id does not match manifest: {artifact.pack_id}",
                            path="artifact.path",
                        )
                    )
                if artifact.pack_revision != self.revision:
                    issues.append(
                        ValidationIssue(
                            "artifact_revision_mismatch",
                            f"artifact revision does not match manifest: {artifact.pack_revision}",
                            path="artifact.path",
                        )
                    )
                if artifact.computed_digest != artifact.digest:
                    issues.append(
                        ValidationIssue(
                            "artifact_digest_mismatch",
                            "artifact content digest does not recompute",
                            path="artifact.path",
                        )
                    )
                if artifact.artifact_id != artifact.expected_artifact_id:
                    issues.append(
                        ValidationIssue(
                            "artifact_id_mismatch",
                            "artifact id does not match its content digest",
                            path="artifact.path",
                        )
                    )
            except (OSError, TypeError, ValueError, json.JSONDecodeError) as exc:
                issues.append(
                    ValidationIssue(
                        "artifact_invalid",
                        str(exc),
                        path="artifact.path",
                    )
                )

        if self.source_kind == "industry_pack":
            if self.source_root is None:
                issues.append(
                    ValidationIssue(
                        "source_root_missing",
                        "industry_pack source requires source.data_root",
                        path="source.data_root",
                    )
                )
            else:
                pack_manifest = (
                    self.source_root / "pack.json"
                    if (self.source_root / "pack.json").is_file()
                    else self.source_root / "industries" / self.pack_id / "pack.json"
                )
                checks["paths"]["source_data_root"] = {
                    "path": str(self.source_root),
                    "exists": self.source_root.is_dir(),
                }
                checks["paths"]["source_pack_manifest"] = {
                    "path": str(pack_manifest),
                    "exists": pack_manifest.is_file(),
                }
                if not pack_manifest.is_file():
                    issues.append(
                        ValidationIssue(
                            "source_pack_missing",
                            f"source pack manifest does not exist: {pack_manifest}",
                            path="source.data_root",
                        )
                    )

        for index, path in enumerate(self.dataset_root_paths):
            exists = path.is_dir()
            checks["paths"][f"dataset_root[{index}]"] = {
                "path": str(path),
                "exists": exists,
            }
            if not exists:
                issues.append(
                    ValidationIssue(
                        "dataset_root_missing",
                        f"dataset root does not exist: {path}",
                        path=f"datasets.roots[{index}]",
                    )
                )

        for index, path in enumerate(self.dataset_manifest_files):
            exists = path.is_file()
            checks["paths"][f"dataset_manifest[{index}]"] = {
                "path": str(path),
                "exists": exists,
            }
            if not exists:
                issues.append(
                    ValidationIssue(
                        "dataset_manifest_missing",
                        f"dataset manifest does not exist: {path}",
                        path=f"datasets.manifest_paths[{index}]",
                    )
                )

        return ValidationReport(
            target_id=f"solution-manifest:{self.solution_id}:{self.revision}",
            valid=not any(issue.severity == "error" for issue in issues),
            issues=tuple(issues),
            checks=checks,
        )

    def to_dict(self) -> dict[str, Any]:
        return {
            "schema_version": MANIFEST_SCHEMA,
            "solution_id": self.solution_id,
            "pack_id": self.pack_id,
            "label": self.label,
            "revision": self.revision,
            "source": {
                "kind": self.source_kind,
                "data_root": self.source_data_root,
            },
            "artifact": {"path": self.artifact_path},
            "datasets": {
                "roots": list(self.dataset_roots),
                "manifest_paths": list(self.dataset_manifest_paths),
            },
            "eval_profiles": list(self.eval_profiles),
            "runtime": dict(self.runtime),
            "metadata": dict(self.metadata),
        }


def load_solution_manifest(path: str | Path) -> SolutionManifest:
    return SolutionManifest.from_file(path)


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description="Validate a DinTal solution manifest")
    parser.add_argument("--manifest", required=True, type=Path)
    parser.add_argument("--json", action="store_true", dest="as_json")
    args = parser.parse_args(argv)
    try:
        manifest = load_solution_manifest(args.manifest)
        report = manifest.validate()
    except (OSError, ValueError, yaml.YAMLError) as exc:
        payload = {"schema_version": "cognitive-engine-validation/1.0", "valid": False, "error": str(exc)}
        if args.as_json:
            print(json.dumps(payload, ensure_ascii=False, indent=2))
        else:
            print(f"无效清单: {exc}")
        return 1
    if args.as_json:
        print(json.dumps(report.to_dict(), ensure_ascii=False, indent=2))
    else:
        print(
            f"{manifest.solution_id} {manifest.revision}: "
            f"{len(report.errors)} 个错误，{len(report.warnings)} 个警告"
        )
        for issue in report.issues:
            print(f"[{issue.severity}] {issue.code}: {issue.message}")
    return 0 if report.valid else 1


if __name__ == "__main__":
    raise SystemExit(main())
