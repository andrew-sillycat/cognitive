"""Read-only discovery and validation for a CognitiveSolution workspace.

The solution workspace contains editable definitions, datasets and compiled
runtime packages for several business domains.  This module gives the
control-plane a small, deterministic index for those roots; it deliberately
does not scan or mutate the large data trees.
"""

from __future__ import annotations

import argparse
from collections import Counter
from dataclasses import dataclass, field
import json
from pathlib import Path
from typing import Any, Mapping

import yaml

from context_engine.factory import ValidationIssue, ValidationReport


CATALOG_SCHEMA = "dintal-solution-catalog/1.0"
SOLUTION_STATUSES = frozenset(
    {"active", "draft", "planned", "legacy", "experimental", "data_only"}
)
PATH_FIELDS = (
    "definition_root",
    "dataset_root",
    "package_root",
    "docs_root",
    "tests_root",
)
REQUIRED_COMMON_PATHS = ("ontology_root", "eval_root", "schemas_root")


def _text(value: Any, name: str, *, required: bool = True) -> str:
    result = str(value or "").strip()
    if required and not result:
        raise ValueError(f"{name} must not be blank")
    return result


def _tuple_text(values: Any) -> tuple[str, ...]:
    if values is None:
        return ()
    if isinstance(values, str):
        values = (values,)
    if not isinstance(values, (list, tuple)):
        raise ValueError("eval_profiles must be a list of strings")
    return tuple(_text(value, "eval_profile") for value in values)


@dataclass(frozen=True)
class SolutionCatalogEntry:
    """One solution root and the standardized sub-roots it exposes."""

    solution_id: str
    label: str
    path: str
    domain: str
    status: str = "draft"
    layout: str = "solution"
    definition_root: str | None = None
    dataset_root: str | None = None
    package_root: str | None = None
    docs_root: str | None = None
    tests_root: str | None = None
    latest_package: str | None = None
    manifest: str | None = None
    eval_profiles: tuple[str, ...] = ()
    notes: str = ""
    metadata: Mapping[str, Any] = field(default_factory=dict)

    @classmethod
    def from_mapping(cls, value: Mapping[str, Any]) -> "SolutionCatalogEntry":
        if not isinstance(value, Mapping):
            raise ValueError("solution entries must be mappings")
        status = _text(value.get("status", "draft"), "status").lower()
        if status not in SOLUTION_STATUSES:
            raise ValueError(f"unsupported solution status: {status}")
        paths = {
            name: (str(value[name]).strip() if value.get(name) is not None else None)
            for name in PATH_FIELDS
        }
        latest_package = value.get("latest_package")
        manifest = value.get("manifest")
        return cls(
            solution_id=_text(value.get("solution_id"), "solution_id"),
            label=_text(value.get("label", value.get("solution_id")), "label"),
            path=_text(value.get("path"), "path"),
            domain=_text(value.get("domain", "unknown"), "domain"),
            status=status,
            layout=_text(value.get("layout", "solution"), "layout"),
            **paths,
            latest_package=(str(latest_package).strip() if latest_package else None),
            manifest=(str(manifest).strip() if manifest else None),
            eval_profiles=_tuple_text(value.get("eval_profiles")),
            notes=str(value.get("notes", "") or "").strip(),
            metadata=dict(value.get("metadata", {}) or {}),
        )

    def root_path(self, catalog_root: Path) -> Path:
        return _resolve_relative(catalog_root, self.path)

    def resolve(self, field_name: str, catalog_root: Path) -> Path | None:
        if field_name not in PATH_FIELDS:
            raise ValueError(f"unsupported solution path field: {field_name}")
        value = getattr(self, field_name)
        return _resolve_relative(self.root_path(catalog_root), value) if value else None

    def to_dict(self) -> dict[str, Any]:
        result: dict[str, Any] = {
            "solution_id": self.solution_id,
            "label": self.label,
            "path": self.path,
            "domain": self.domain,
            "status": self.status,
            "layout": self.layout,
            "eval_profiles": list(self.eval_profiles),
        }
        for name in PATH_FIELDS:
            value = getattr(self, name)
            if value is not None:
                result[name] = value
        if self.latest_package:
            result["latest_package"] = self.latest_package
        if self.manifest:
            result["manifest"] = self.manifest
        if self.notes:
            result["notes"] = self.notes
        if self.metadata:
            result["metadata"] = dict(self.metadata)
        return result


def _resolve_relative(base: Path, value: str) -> Path:
    candidate = Path(value)
    if candidate.is_absolute():
        return candidate
    return (base / candidate).resolve()


class SolutionCatalog:
    """Portable catalog of solution roots under one workspace."""

    def __init__(
        self,
        *,
        catalog_id: str,
        version: str,
        root: Path,
        common: Mapping[str, Any],
        entries: tuple[SolutionCatalogEntry, ...],
        source: Path | None = None,
        metadata: Mapping[str, Any] | None = None,
    ) -> None:
        self.catalog_id = _text(catalog_id, "catalog_id")
        self.version = _text(version, "version")
        self.root = Path(root).resolve()
        self.common = dict(common or {})
        self.entries = tuple(entries)
        self.source = Path(source).resolve() if source else None
        self.metadata = dict(metadata or {})

    @classmethod
    def from_mapping(
        cls,
        payload: Mapping[str, Any],
        *,
        root: Path,
        source: Path | None = None,
    ) -> "SolutionCatalog":
        if not isinstance(payload, Mapping):
            raise ValueError("solution catalog must be a mapping")
        if payload.get("schema_version") != CATALOG_SCHEMA:
            raise ValueError(
                f"unsupported solution catalog schema: {payload.get('schema_version')!r}"
            )
        raw_entries = payload.get("solutions", ())
        if not isinstance(raw_entries, (list, tuple)):
            raise ValueError("solutions must be a list")
        entries = tuple(SolutionCatalogEntry.from_mapping(item) for item in raw_entries)
        return cls(
            catalog_id=_text(payload.get("catalog_id"), "catalog_id"),
            version=_text(payload.get("version"), "version"),
            root=root,
            common=dict(payload.get("common", {}) or {}),
            entries=entries,
            source=source,
            metadata=dict(payload.get("metadata", {}) or {}),
        )

    @classmethod
    def from_file(cls, path: str | Path) -> "SolutionCatalog":
        source = Path(path).expanduser().resolve()
        with source.open("r", encoding="utf-8") as handle:
            payload = yaml.safe_load(handle) or {}
        return cls.from_mapping(payload, root=source.parent, source=source)

    def get(self, solution_id: str) -> SolutionCatalogEntry:
        for entry in self.entries:
            if entry.solution_id == solution_id:
                return entry
        raise KeyError(solution_id)

    def common_path(self, name: str) -> Path | None:
        value = self.common.get(name)
        return _resolve_relative(self.root, str(value)) if value else None

    def manifest_path(self, solution_id: str) -> Path:
        entry = self.get(solution_id)
        if not entry.manifest:
            raise ValueError(f"solution has no manifest: {solution_id}")
        return _resolve_relative(entry.root_path(self.root), entry.manifest)

    def load_manifest(self, solution_id: str):
        """Load a project's manifest through the catalog's stable solution id."""

        from .solution_manifest import load_solution_manifest

        return load_solution_manifest(self.manifest_path(solution_id))

    def validate(self) -> ValidationReport:
        """Validate catalog shape and configured paths without touching data files."""

        issues: list[ValidationIssue] = []
        checks: dict[str, Any] = {
            "catalog_schema": CATALOG_SCHEMA,
            "catalog_source": str(self.source) if self.source else "",
            "solution_count": len(self.entries),
            "common_paths": {},
            "solutions": {},
        }

        seen: set[str] = set()
        for index, entry in enumerate(self.entries):
            path_prefix = f"solutions[{index}]"
            if entry.solution_id in seen:
                issues.append(
                    ValidationIssue(
                        code="duplicate_solution_id",
                        message=f"duplicate solution_id: {entry.solution_id}",
                        path=f"{path_prefix}.solution_id",
                    )
                )
            seen.add(entry.solution_id)
            if Path(entry.path).is_absolute():
                issues.append(
                    ValidationIssue(
                        code="absolute_solution_path",
                        message="solution path must be relative to the catalog",
                        path=f"{path_prefix}.path",
                    )
                )

            root_path = entry.root_path(self.root)
            entry_checks: dict[str, Any] = {
                "root": str(root_path),
                "root_exists": root_path.is_dir(),
                "status": entry.status,
                "paths": {},
            }
            checks["solutions"][entry.solution_id] = entry_checks
            if not root_path.is_dir():
                issues.append(
                    ValidationIssue(
                        code="solution_root_missing",
                        message=f"solution root does not exist: {root_path}",
                        path=f"{path_prefix}.path",
                    )
                )
                continue

            for field_name in PATH_FIELDS:
                resolved = entry.resolve(field_name, self.root)
                if resolved is None:
                    continue
                exists = resolved.is_dir()
                entry_checks["paths"][field_name] = {
                    "path": str(resolved),
                    "exists": exists,
                }
                if not exists:
                    severity = "error" if entry.status == "active" else "warning"
                    issues.append(
                        ValidationIssue(
                            code="configured_path_missing",
                            message=f"{field_name} does not exist: {resolved}",
                            severity=severity,
                            path=f"{path_prefix}.{field_name}",
                        )
                    )

            if entry.latest_package:
                package_root = entry.resolve("package_root", self.root)
                if package_root is None:
                    issues.append(
                        ValidationIssue(
                            code="latest_package_without_package_root",
                            message="latest_package requires package_root",
                            path=f"{path_prefix}.latest_package",
                        )
                    )
                else:
                    latest = _resolve_relative(package_root, entry.latest_package)
                    entry_checks["latest_package"] = {
                        "path": str(latest),
                        "exists": latest.is_file(),
                    }
                    if not latest.is_file():
                        severity = "error" if entry.status == "active" else "warning"
                        issues.append(
                            ValidationIssue(
                                code="latest_package_missing",
                                message=f"latest package does not exist: {latest}",
                                severity=severity,
                                path=f"{path_prefix}.latest_package",
                            )
                        )

            if entry.manifest:
                manifest_path = _resolve_relative(root_path, entry.manifest)
                entry_checks["manifest"] = {
                    "path": str(manifest_path),
                    "exists": manifest_path.is_file(),
                }
                if not manifest_path.is_file():
                    severity = "error" if entry.status == "active" else "warning"
                    issues.append(
                        ValidationIssue(
                            code="solution_manifest_missing",
                            message=f"solution manifest does not exist: {manifest_path}",
                            severity=severity,
                            path=f"{path_prefix}.manifest",
                        )
                    )
                else:
                    try:
                        from .solution_manifest import load_solution_manifest

                        manifest_report = load_solution_manifest(manifest_path).validate()
                        entry_checks["manifest_validation"] = manifest_report.to_dict()
                        for issue in manifest_report.issues:
                            issue_path = (
                                f"{path_prefix}.manifest.{issue.path}"
                                if issue.path
                                else f"{path_prefix}.manifest"
                            )
                            issues.append(
                                ValidationIssue(
                                    code=issue.code,
                                    message=issue.message,
                                    severity=issue.severity,
                                    path=issue_path,
                                )
                            )
                    except (OSError, TypeError, ValueError, yaml.YAMLError) as exc:
                        issues.append(
                            ValidationIssue(
                                code="solution_manifest_invalid",
                                message=str(exc),
                                path=f"{path_prefix}.manifest",
                            )
                        )

        for name in REQUIRED_COMMON_PATHS:
            if name not in self.common:
                issues.append(
                    ValidationIssue(
                        code="required_common_path_missing",
                        message=f"required common path is not configured: {name}",
                        path=f"common.{name}",
                    )
                )

        for name, value in self.common.items():
            if not isinstance(value, str) or not value.strip():
                issues.append(
                    ValidationIssue(
                        code="invalid_common_path",
                        message="common path must be a non-empty relative path",
                        path=f"common.{name}",
                    )
                )
                continue
            if Path(value).is_absolute():
                issues.append(
                    ValidationIssue(
                        code="absolute_common_path",
                        message="common path must be relative to the catalog",
                        path=f"common.{name}",
                    )
                )
            resolved = _resolve_relative(self.root, value)
            exists = resolved.is_dir()
            checks["common_paths"][name] = {"path": str(resolved), "exists": exists}
            if not exists:
                issues.append(
                    ValidationIssue(
                        code="common_path_missing",
                        message=f"common path does not exist: {resolved}",
                        severity="error",
                        path=f"common.{name}",
                    )
                )

        report = ValidationReport(
            target_id=f"solution-catalog:{self.catalog_id}:{self.version}",
            valid=not any(item.severity == "error" for item in issues),
            issues=tuple(issues),
            checks=checks,
        )
        return report

    def to_dict(self) -> dict[str, Any]:
        return {
            "schema_version": CATALOG_SCHEMA,
            "catalog_id": self.catalog_id,
            "version": self.version,
            "root": str(self.root),
            "common": dict(self.common),
            "solutions": [entry.to_dict() for entry in self.entries],
            "metadata": dict(self.metadata),
        }

    def summary(self) -> dict[str, Any]:
        return {
            "catalog_id": self.catalog_id,
            "version": self.version,
            "solution_count": len(self.entries),
            "status_counts": dict(Counter(entry.status for entry in self.entries)),
            "domains": sorted({entry.domain for entry in self.entries}),
        }


def load_solution_catalog(path: str | Path) -> SolutionCatalog:
    return SolutionCatalog.from_file(path)


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description="Validate a CognitiveSolution catalog")
    parser.add_argument("--catalog", required=True, type=Path)
    parser.add_argument("--json", action="store_true", dest="as_json")
    parser.add_argument(
        "--strict",
        action="store_true",
        help="treat warnings as a failed validation",
    )
    args = parser.parse_args(argv)

    try:
        catalog = load_solution_catalog(args.catalog)
        report = catalog.validate()
    except (OSError, ValueError, yaml.YAMLError) as exc:
        payload = {
            "schema_version": "cognitive-engine-validation/1.0",
            "valid": False,
            "error": str(exc),
        }
        if args.as_json:
            print(json.dumps(payload, ensure_ascii=False, indent=2))
        else:
            print(f"无效目录: {exc}")
        return 1

    valid = report.valid and not (args.strict and report.warnings)
    if args.as_json:
        payload = report.to_dict()
        payload["valid"] = valid
        print(json.dumps(payload, ensure_ascii=False, indent=2))
    else:
        print(
            f"{catalog.catalog_id} {catalog.version}: "
            f"{len(catalog.entries)} 个解决方案，"
            f"{len(report.errors)} 个错误，{len(report.warnings)} 个警告"
        )
        for issue in report.issues:
            print(f"[{issue.severity}] {issue.code}: {issue.message}")
    return 0 if valid else 1


if __name__ == "__main__":
    raise SystemExit(main())
