"""Immutable-ish release snapshot contracts.

The registry is intentionally local and deterministic.  It models the
release boundary (blocks, policy/knowledge revisions and simulation suite)
without pretending to be Sierra's private deployment API.
"""

from __future__ import annotations

from dataclasses import dataclass, field
from datetime import datetime, timezone
import hashlib
import json
from typing import Any, Iterable, Mapping, Optional


_STATUSES = frozenset({"draft", "qa", "staging", "production", "rolled_back"})


def _required(value: Any, name: str) -> str:
    result = str(value or "").strip()
    if not result:
        raise ValueError("%s must not be blank" % name)
    return result


@dataclass(frozen=True)
class ReleaseSnapshot:
    snapshot_id: str
    pack_id: str
    revision: str
    context_block_ids: tuple[str, ...] = ()
    policy_revision: str = ""
    knowledge_revision: str = ""
    simulation_suite_id: str = ""
    status: str = "draft"
    parent_id: Optional[str] = None
    created_at: str = ""
    metadata: Mapping[str, Any] = field(default_factory=dict)
    # Factory-produced artifacts carry these references so a release can be
    # traced back to the exact build and verification reports.  They are
    # optional to keep the pre-factory ReleaseSnapshot contract compatible.
    artifact_digest: str = ""
    validation_report_digest: str = ""
    test_report_digest: str = ""
    simulation_report_digest: str = ""
    compiler_version: str = ""

    def __post_init__(self) -> None:
        object.__setattr__(self, "snapshot_id", _required(self.snapshot_id, "snapshot_id"))
        object.__setattr__(self, "pack_id", _required(self.pack_id, "pack_id"))
        object.__setattr__(self, "revision", _required(self.revision, "revision"))
        object.__setattr__(self, "context_block_ids", tuple(_required(item, "context_block_id") for item in (self.context_block_ids or ())))
        status = _required(self.status, "status").lower()
        if status not in _STATUSES:
            raise ValueError("unsupported release status: %s" % status)
        object.__setattr__(self, "status", status)
        object.__setattr__(self, "policy_revision", str(self.policy_revision or "").strip())
        object.__setattr__(self, "knowledge_revision", str(self.knowledge_revision or "").strip())
        object.__setattr__(self, "simulation_suite_id", str(self.simulation_suite_id or "").strip())
        object.__setattr__(self, "parent_id", str(self.parent_id).strip() if self.parent_id else None)
        object.__setattr__(self, "created_at", str(self.created_at or "").strip() or datetime.now(timezone.utc).isoformat())
        object.__setattr__(self, "metadata", dict(self.metadata or {}))
        for name in (
            "artifact_digest",
            "validation_report_digest",
            "test_report_digest",
            "simulation_report_digest",
            "compiler_version",
        ):
            object.__setattr__(self, name, str(getattr(self, name) or "").strip())

    def to_dict(self) -> dict[str, Any]:
        return {
            "schema_version": "contextengine-release-snapshot/1.0",
            "snapshot_id": self.snapshot_id,
            "pack_id": self.pack_id,
            "revision": self.revision,
            "context_block_ids": list(self.context_block_ids),
            "policy_revision": self.policy_revision,
            "knowledge_revision": self.knowledge_revision,
            "simulation_suite_id": self.simulation_suite_id,
            "status": self.status,
            "parent_id": self.parent_id,
            "created_at": self.created_at,
            "metadata": dict(self.metadata),
            "artifact_digest": self.artifact_digest,
            "validation_report_digest": self.validation_report_digest,
            "test_report_digest": self.test_report_digest,
            "simulation_report_digest": self.simulation_report_digest,
            "compiler_version": self.compiler_version,
        }

    @property
    def digest(self) -> str:
        encoded = json.dumps(self.to_dict(), ensure_ascii=False, sort_keys=True, separators=(",", ":"))
        return hashlib.sha256(encoded.encode("utf-8")).hexdigest()


class ReleaseRegistry:
    """Versioned snapshots with explicit promote/rollback operations."""

    def __init__(self, snapshots: Iterable[ReleaseSnapshot] = ()) -> None:
        self._snapshots: dict[str, ReleaseSnapshot] = {}
        self._active: dict[str, str] = {}
        self._history: dict[str, list[ReleaseSnapshot]] = {}
        for snapshot in snapshots:
            self.register(snapshot)

    def register(self, snapshot: ReleaseSnapshot) -> ReleaseSnapshot:
        if not isinstance(snapshot, ReleaseSnapshot):
            raise TypeError("snapshot must be a ReleaseSnapshot")
        if snapshot.snapshot_id in self._snapshots:
            raise ValueError("duplicate snapshot: %s" % snapshot.snapshot_id)
        self._snapshots[snapshot.snapshot_id] = snapshot
        self._history.setdefault(snapshot.snapshot_id, []).append(snapshot)
        return snapshot

    def get(self, snapshot_id: str) -> ReleaseSnapshot | None:
        return self._snapshots.get(str(snapshot_id or "").strip())

    def promote(self, snapshot_id: str, environment: str) -> ReleaseSnapshot:
        snapshot = self.get(snapshot_id)
        if snapshot is None:
            raise KeyError("snapshot not found: %s" % snapshot_id)
        env = _required(environment, "environment").lower()
        if env not in {"qa", "staging", "production"}:
            raise ValueError("unsupported environment: %s" % env)
        # Keep the latest row addressable by deterministic id while retaining
        # every state transition in the append-only history.
        promoted = ReleaseSnapshot(
            snapshot_id=snapshot.snapshot_id,
            pack_id=snapshot.pack_id,
            revision=snapshot.revision,
            context_block_ids=snapshot.context_block_ids,
            policy_revision=snapshot.policy_revision,
            knowledge_revision=snapshot.knowledge_revision,
            simulation_suite_id=snapshot.simulation_suite_id,
            status=env,
            parent_id=snapshot.parent_id,
            created_at=snapshot.created_at,
            metadata=snapshot.metadata,
            artifact_digest=snapshot.artifact_digest,
            validation_report_digest=snapshot.validation_report_digest,
            test_report_digest=snapshot.test_report_digest,
            simulation_report_digest=snapshot.simulation_report_digest,
            compiler_version=snapshot.compiler_version,
        )
        self._history.setdefault(snapshot.snapshot_id, []).append(promoted)
        self._snapshots[snapshot.snapshot_id] = promoted
        self._active[env] = snapshot.snapshot_id
        return promoted

    def rollback(self, environment: str, snapshot_id: str) -> ReleaseSnapshot:
        snapshot = self.get(snapshot_id)
        if snapshot is None:
            raise KeyError("snapshot not found: %s" % snapshot_id)
        env = _required(environment, "environment").lower()
        if env not in {"qa", "staging", "production"}:
            raise ValueError("unsupported environment: %s" % env)
        was_active = self._active.get(env) == snapshot.snapshot_id
        rolled = ReleaseSnapshot(
            snapshot_id=snapshot.snapshot_id,
            pack_id=snapshot.pack_id,
            revision=snapshot.revision,
            context_block_ids=snapshot.context_block_ids,
            policy_revision=snapshot.policy_revision,
            knowledge_revision=snapshot.knowledge_revision,
            simulation_suite_id=snapshot.simulation_suite_id,
            status="rolled_back",
            parent_id=snapshot.parent_id,
            created_at=snapshot.created_at,
            metadata=dict(snapshot.metadata, rollback_environment=env, was_active=was_active),
            artifact_digest=snapshot.artifact_digest,
            validation_report_digest=snapshot.validation_report_digest,
            test_report_digest=snapshot.test_report_digest,
            simulation_report_digest=snapshot.simulation_report_digest,
            compiler_version=snapshot.compiler_version,
        )
        self._history.setdefault(snapshot.snapshot_id, []).append(rolled)
        self._snapshots[snapshot.snapshot_id] = rolled
        if was_active:
            if snapshot.parent_id and self.get(snapshot.parent_id) is not None:
                self._active[env] = snapshot.parent_id
            else:
                self._active.pop(env, None)
        return rolled

    def history(self, snapshot_id: str | None = None) -> tuple[ReleaseSnapshot, ...]:
        """Return immutable release-state history for audit/replay."""

        if snapshot_id is not None:
            return tuple(self._history.get(str(snapshot_id or "").strip(), ()))
        rows = [snapshot for values in self._history.values() for snapshot in values]
        return tuple(rows)

    def active(self, environment: str) -> ReleaseSnapshot | None:
        snapshot_id = self._active.get(str(environment or "").strip().lower())
        return self.get(snapshot_id) if snapshot_id else None


__all__ = ["ReleaseRegistry", "ReleaseSnapshot"]
