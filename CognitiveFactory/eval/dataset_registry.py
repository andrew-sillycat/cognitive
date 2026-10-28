"""Versioned evaluation-dataset manifests and a small SQLite registry.

Datasets are control-plane inputs to Context Engine generation and testing.
The registry stores metadata and content digests; it does not copy raw samples
into a Runtime artifact and it never makes a sealed dataset mutable in place.
"""

from __future__ import annotations

from collections.abc import Iterable, Mapping
from dataclasses import dataclass, field, replace
from datetime import datetime, timezone
import hashlib
import json
from pathlib import Path
import re
import sqlite3
from typing import Any, Optional


DATASET_SCHEMA = "cognitive-dataset/1.0"
DATASET_KINDS = frozenset({"fixture", "replay", "gold", "boundary", "simulation", "regression", "evaluation"})
DATASET_STATUSES = frozenset({"draft", "validated", "sealed", "released", "deprecated"})
_SECRET_KEY = re.compile(r"(?:api[_-]?key|password|passwd|secret|token|private[_-]?key)", re.IGNORECASE)


def _canonical(value: Any) -> Any:
    if value is None or isinstance(value, (str, int, float, bool)):
        return value
    if isinstance(value, Mapping):
        return {str(key): _canonical(item) for key, item in sorted(value.items(), key=lambda row: str(row[0]))}
    if isinstance(value, (list, tuple)):
        return [_canonical(item) for item in value]
    if isinstance(value, (set, frozenset)):
        return sorted((_canonical(item) for item in value), key=repr)
    return str(value)


def content_digest(value: Any) -> str:
    encoded = json.dumps(
        _canonical(value), ensure_ascii=False, sort_keys=True, separators=(",", ":")
    ).encode("utf-8")
    return "sha256:" + hashlib.sha256(encoded).hexdigest()


def _text(value: Any, name: str) -> str:
    result = str(value or "").strip()
    if not result:
        raise ValueError("%s must not be blank" % name)
    return result


def _secret_paths(value: Any, path: str = "") -> list[str]:
    findings: list[str] = []
    if isinstance(value, Mapping):
        for key, item in value.items():
            child = "%s.%s" % (path, key) if path else str(key)
            if _SECRET_KEY.search(str(key)):
                findings.append(child)
            findings.extend(_secret_paths(item, child))
    elif isinstance(value, (list, tuple)):
        for index, item in enumerate(value):
            findings.extend(_secret_paths(item, "%s[%d]" % (path, index)))
    return findings


@dataclass(frozen=True)
class DatasetManifest:
    """Immutable metadata for one dataset revision."""

    dataset_id: str
    revision: str
    kind: str = "evaluation"
    status: str = "draft"
    description: str = ""
    source_refs: tuple[str, ...] = ()
    splits: Mapping[str, int] = field(default_factory=dict)
    schema: str = DATASET_SCHEMA
    content_digest: str = ""
    parent_revision: Optional[str] = None
    redaction: str = "deidentified"
    labels: tuple[str, ...] = ()
    generator_version: str = ""
    metadata: Mapping[str, Any] = field(default_factory=dict)
    created_at: str = ""

    def __post_init__(self) -> None:
        object.__setattr__(self, "dataset_id", _text(self.dataset_id, "dataset_id"))
        object.__setattr__(self, "revision", _text(self.revision, "revision"))
        kind = _text(self.kind, "kind").lower()
        if kind not in DATASET_KINDS:
            raise ValueError("unsupported dataset kind: %s" % kind)
        object.__setattr__(self, "kind", kind)
        status = _text(self.status, "status").lower()
        if status not in DATASET_STATUSES:
            raise ValueError("unsupported dataset status: %s" % status)
        object.__setattr__(self, "status", status)
        object.__setattr__(self, "description", str(self.description or "").strip())
        object.__setattr__(self, "source_refs", tuple(_text(item, "source_ref") for item in (self.source_refs or ())))
        normalized_splits: dict[str, int] = {}
        if not isinstance(self.splits, Mapping):
            raise TypeError("splits must be a mapping")
        for name, count in self.splits.items():
            split = _text(name, "split")
            try:
                value = int(count)
            except (TypeError, ValueError) as exc:
                raise TypeError("split count must be an integer") from exc
            if value < 0:
                raise ValueError("split count must be non-negative")
            normalized_splits[split] = value
        object.__setattr__(self, "splits", dict(sorted(normalized_splits.items())))
        object.__setattr__(self, "schema", _text(self.schema, "schema"))
        object.__setattr__(self, "content_digest", str(self.content_digest or "").strip())
        if self.parent_revision is not None:
            object.__setattr__(self, "parent_revision", _text(self.parent_revision, "parent_revision"))
        object.__setattr__(self, "redaction", _text(self.redaction, "redaction").lower())
        object.__setattr__(self, "labels", tuple(_text(item, "label") for item in (self.labels or ())))
        object.__setattr__(self, "generator_version", str(self.generator_version or "").strip())
        object.__setattr__(self, "metadata", _canonical(dict(self.metadata or {})))
        object.__setattr__(
            self,
            "created_at",
            str(self.created_at or datetime.now(timezone.utc).isoformat()),
        )

    @property
    def case_count(self) -> int:
        return sum(self.splits.values())

    def digest_payload(self) -> dict[str, Any]:
        return {
            "dataset_id": self.dataset_id,
            "revision": self.revision,
            "kind": self.kind,
            "description": self.description,
            "source_refs": list(self.source_refs),
            "splits": self.splits,
            "schema": self.schema,
            "content_digest": self.content_digest,
            "parent_revision": self.parent_revision,
            "redaction": self.redaction,
            "labels": list(self.labels),
            "generator_version": self.generator_version,
            "metadata": self.metadata,
        }

    @property
    def manifest_digest(self) -> str:
        return content_digest(self.digest_payload())

    @classmethod
    def from_mapping(
        cls,
        payload: Mapping[str, Any],
        *,
        content: Any = None,
    ) -> "DatasetManifest":
        if not isinstance(payload, Mapping):
            raise TypeError("dataset manifest must be an object")
        data = dict(payload.get("dataset", payload))
        digest = str(data.get("content_digest") or "").strip()
        if content is not None:
            computed = content_digest(content)
            if digest and digest != computed:
                raise ValueError("dataset content_digest does not match content")
            digest = computed
        return cls(
            dataset_id=data.get("dataset_id", data.get("id")),
            revision=data.get("revision"),
            kind=data.get("kind", "evaluation"),
            status=data.get("status", "draft"),
            description=data.get("description", ""),
            source_refs=data.get("source_refs", ()),
            splits=data.get("splits", {}),
            schema=data.get("schema", DATASET_SCHEMA),
            content_digest=digest,
            parent_revision=data.get("parent_revision"),
            redaction=data.get("redaction", "deidentified"),
            labels=data.get("labels", ()),
            generator_version=data.get("generator_version", ""),
            metadata=data.get("metadata", {}),
            created_at=data.get("created_at", ""),
        )

    def to_dict(self) -> dict[str, Any]:
        return {
            "schema_version": DATASET_SCHEMA,
            "dataset_id": self.dataset_id,
            "revision": self.revision,
            "kind": self.kind,
            "status": self.status,
            "description": self.description,
            "source_refs": list(self.source_refs),
            "splits": dict(self.splits),
            "schema": self.schema,
            "content_digest": self.content_digest,
            "parent_revision": self.parent_revision,
            "redaction": self.redaction,
            "labels": list(self.labels),
            "generator_version": self.generator_version,
            "metadata": dict(self.metadata),
            "created_at": self.created_at,
            "manifest_digest": self.manifest_digest,
        }


def validate_dataset_payload(payload: Any) -> tuple[str, ...]:
    """Return deterministic findings without accepting or mutating a dataset."""

    findings = _secret_paths(payload)
    return tuple("secret_like_field:%s" % path for path in sorted(set(findings)))


class DatasetRegistry:
    """Process-local registry used by Factory tests and dataset tooling."""

    _TRANSITIONS = {
        "draft": {"validated", "deprecated"},
        "validated": {"sealed", "deprecated"},
        "sealed": {"released", "deprecated"},
        "released": {"deprecated"},
        "deprecated": set(),
    }

    def __init__(self, manifests: Iterable[DatasetManifest] = ()) -> None:
        self._latest: dict[tuple[str, str], DatasetManifest] = {}
        self._history: dict[tuple[str, str], list[DatasetManifest]] = {}
        for manifest in manifests:
            self.register(manifest)

    def register(
        self,
        manifest: DatasetManifest | Mapping[str, Any],
        *,
        content: Any = None,
    ) -> DatasetManifest:
        item = manifest if isinstance(manifest, DatasetManifest) else DatasetManifest.from_mapping(manifest, content=content)
        if content is not None:
            computed_digest = content_digest(content)
            if item.content_digest and item.content_digest != computed_digest:
                raise ValueError("dataset content_digest does not match content")
            item = replace(item, content_digest=computed_digest)
        if not item.content_digest:
            raise ValueError("dataset content_digest is required")
        findings = validate_dataset_payload(item.to_dict())
        if findings:
            raise ValueError("dataset manifest contains forbidden fields: %s" % ", ".join(findings))
        key = (item.dataset_id, item.revision)
        if key in self._latest:
            raise ValueError("duplicate dataset revision: %s@%s" % key)
        self._latest[key] = item
        self._history[key] = [item]
        return item

    def register_file(self, path: str | Path) -> DatasetManifest:
        source = Path(path).resolve()
        if not source.is_file():
            raise FileNotFoundError(source)
        payload = json.loads(source.read_text(encoding="utf-8"))
        if not isinstance(payload, Mapping):
            raise ValueError("dataset file root must be an object")
        content = payload.get("cases", payload)
        findings = validate_dataset_payload(payload)
        if findings:
            raise ValueError("dataset contains forbidden fields: %s" % ", ".join(findings))
        return self.register(payload, content=content)

    def get(self, dataset_id: str, revision: str) -> DatasetManifest | None:
        return self._latest.get((str(dataset_id).strip(), str(revision).strip()))

    def latest(self, dataset_id: str, *, statuses: Iterable[str] | None = None) -> DatasetManifest | None:
        wanted = {str(item).strip().lower() for item in statuses} if statuses is not None else None
        rows = [item for (item_id, _), item in self._latest.items() if item_id == str(dataset_id).strip()]
        if wanted is not None:
            rows = [item for item in rows if item.status in wanted]
        return max(rows, key=lambda item: item.revision) if rows else None

    def list(self, dataset_id: str | None = None) -> tuple[DatasetManifest, ...]:
        rows = tuple(self._latest.values())
        if dataset_id is not None:
            rows = tuple(item for item in rows if item.dataset_id == str(dataset_id).strip())
        return tuple(sorted(rows, key=lambda item: (item.dataset_id, item.revision)))

    def transition(self, dataset_id: str, revision: str, status: str) -> DatasetManifest:
        current = self.get(dataset_id, revision)
        if current is None:
            raise KeyError("dataset revision not found: %s@%s" % (dataset_id, revision))
        wanted = _text(status, "status").lower()
        if wanted not in DATASET_STATUSES:
            raise ValueError("unsupported dataset status: %s" % wanted)
        if wanted not in self._TRANSITIONS[current.status]:
            raise ValueError("invalid dataset status transition: %s -> %s" % (current.status, wanted))
        updated = replace(current, status=wanted)
        key = (updated.dataset_id, updated.revision)
        self._latest[key] = updated
        self._history[key].append(updated)
        return updated

    def history(self, dataset_id: str, revision: str) -> tuple[DatasetManifest, ...]:
        return tuple(self._history.get((str(dataset_id).strip(), str(revision).strip()), ()))


class SQLiteDatasetRegistry(DatasetRegistry):
    """Durable metadata registry backed only by Python's standard ``sqlite3``."""

    def __init__(self, database: str | Path = ":memory:") -> None:
        self._database = str(database)
        self._connection = sqlite3.connect(self._database)
        self._connection.row_factory = sqlite3.Row
        self._connection.execute(
            """
            CREATE TABLE IF NOT EXISTS dataset_manifest (
                dataset_id TEXT NOT NULL,
                revision TEXT NOT NULL,
                status TEXT NOT NULL,
                manifest_json TEXT NOT NULL,
                PRIMARY KEY (dataset_id, revision)
            )
            """
        )
        self._connection.commit()
        super().__init__()
        for row in self._connection.execute("SELECT manifest_json FROM dataset_manifest"):
            item = DatasetManifest.from_mapping(json.loads(row["manifest_json"]))
            self._latest[(item.dataset_id, item.revision)] = item
            self._history[(item.dataset_id, item.revision)] = [item]

    def register(self, manifest: DatasetManifest | Mapping[str, Any], *, content: Any = None) -> DatasetManifest:
        item = super().register(manifest, content=content)
        self._connection.execute(
            "INSERT INTO dataset_manifest(dataset_id, revision, status, manifest_json) VALUES (?, ?, ?, ?)",
            (item.dataset_id, item.revision, item.status, json.dumps(item.to_dict(), ensure_ascii=False, sort_keys=True)),
        )
        self._connection.commit()
        return item

    def transition(self, dataset_id: str, revision: str, status: str) -> DatasetManifest:
        item = super().transition(dataset_id, revision, status)
        self._connection.execute(
            "UPDATE dataset_manifest SET status = ?, manifest_json = ? WHERE dataset_id = ? AND revision = ?",
            (item.status, json.dumps(item.to_dict(), ensure_ascii=False, sort_keys=True), item.dataset_id, item.revision),
        )
        self._connection.commit()
        return item

    def close(self) -> None:
        self._connection.close()


__all__ = [
    "DATASET_KINDS",
    "DATASET_SCHEMA",
    "DATASET_STATUSES",
    "DatasetManifest",
    "DatasetRegistry",
    "SQLiteDatasetRegistry",
    "content_digest",
    "validate_dataset_payload",
]
