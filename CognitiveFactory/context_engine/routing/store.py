"""SQLite-backed event history and state machine for PCA RoutingCase."""

from __future__ import annotations

from datetime import datetime, timezone
import json
from pathlib import Path
import sqlite3
from threading import RLock
from typing import Any, Mapping

from ..core.business import RoutingCase, RoutingCaseEvent


CASE_TYPE_ID = "government.pca-routing"

_ALLOWED_TRANSITIONS = {
    "received": {"evidence_ready", "failed"},
    "evidence_ready": {"matter_compiled", "failed"},
    "matter_compiled": {"reasoning", "failed"},
    "reasoning": {"adjudicating", "failed"},
    "adjudicating": {"proof_checked", "failed"},
    "proof_checked": {"proposed", "review_required", "failed"},
    "proposed": {"released", "review_required", "received", "failed"},
    "review_required": {"received", "released", "failed"},
    "released": {"received"},
    "failed": {"received"},
}

_STATE_STATUS = {
    "received": "open",
    "evidence_ready": "in_progress",
    "matter_compiled": "in_progress",
    "reasoning": "in_progress",
    "adjudicating": "in_progress",
    "proof_checked": "in_progress",
    "proposed": "proposed",
    "review_required": "review_required",
    "released": "released",
    "failed": "failed",
}


class RoutingCaseTransitionError(ValueError):
    """Raised when code attempts a transition not declared by the workflow."""


def _now() -> str:
    return datetime.now(timezone.utc).isoformat(timespec="milliseconds")


def _json(value: Any) -> str:
    return json.dumps(value, ensure_ascii=False, sort_keys=True, separators=(",", ":"), default=str)


class RoutingCaseStore:
    """Durable case state; ``:memory:`` is useful for tests and stateless workers."""

    def __init__(self, path: str | Path = ":memory:") -> None:
        self.path = str(path)
        self._connection = sqlite3.connect(self.path, check_same_thread=False)
        self._connection.row_factory = sqlite3.Row
        self._lock = RLock()
        if self.path != ":memory:":
            self._connection.execute("PRAGMA journal_mode = WAL")
        self._connection.executescript(
            """
            PRAGMA foreign_keys = ON;
            CREATE TABLE IF NOT EXISTS routing_cases (
                case_id TEXT PRIMARY KEY,
                case_type_id TEXT NOT NULL,
                current_state TEXT NOT NULL,
                status TEXT NOT NULL,
                source_document_ids TEXT NOT NULL,
                responsibility_matter_ids TEXT NOT NULL,
                work_item_ids TEXT NOT NULL,
                proposal_id TEXT,
                knowledge_revision TEXT NOT NULL,
                runtime_revision TEXT NOT NULL,
                updated_at TEXT NOT NULL
            );
            CREATE TABLE IF NOT EXISTS routing_case_events (
                sequence INTEGER PRIMARY KEY AUTOINCREMENT,
                event_id TEXT NOT NULL UNIQUE,
                case_id TEXT NOT NULL,
                event_type TEXT NOT NULL,
                occurred_at TEXT NOT NULL,
                from_state TEXT,
                to_state TEXT,
                payload TEXT NOT NULL,
                FOREIGN KEY(case_id) REFERENCES routing_cases(case_id)
            );
            CREATE INDEX IF NOT EXISTS idx_routing_case_events_case
                ON routing_case_events(case_id, sequence);
            """
        )
        self._connection.commit()

    def close(self) -> None:
        with self._lock:
            self._connection.close()

    def _next_event_id(self, case_id: str) -> str:
        row = self._connection.execute(
            "SELECT COUNT(*) AS count FROM routing_case_events WHERE case_id = ?",
            (case_id,),
        ).fetchone()
        return f"event:{case_id}:{int(row['count']) + 1:04d}"

    def start(
        self,
        case_id: str,
        *,
        source_document_ids: tuple[str, ...] = (),
        knowledge_revision: str = "",
        runtime_revision: str = "",
        payload: Mapping[str, Any] | None = None,
    ) -> RoutingCase:
        case_id = str(case_id or "").strip()
        if not case_id:
            raise ValueError("case_id must not be blank")
        with self._lock:
            existing = self._connection.execute(
                "SELECT current_state FROM routing_cases WHERE case_id = ?", (case_id,)
            ).fetchone()
            now = _now()
            if existing is None:
                self._connection.execute(
                    """INSERT INTO routing_cases(
                        case_id, case_type_id, current_state, status,
                        source_document_ids, responsibility_matter_ids, work_item_ids,
                        proposal_id, knowledge_revision, runtime_revision, updated_at
                    ) VALUES (?, ?, 'received', 'open', ?, '[]', '[]', NULL, ?, ?, ?)""",
                    (case_id, CASE_TYPE_ID, _json(list(source_document_ids)), knowledge_revision, runtime_revision, now),
                )
                event_type = "document.received"
                from_state = None
            else:
                from_state = str(existing["current_state"])
                if from_state != "received" and "received" not in _ALLOWED_TRANSITIONS.get(from_state, set()):
                    raise RoutingCaseTransitionError(f"cannot reopen RoutingCase from {from_state}")
                self._connection.execute(
                    """UPDATE routing_cases SET current_state='received', status='open',
                       source_document_ids=?, responsibility_matter_ids='[]', work_item_ids='[]',
                       proposal_id=NULL, knowledge_revision=?, runtime_revision=?, updated_at=?
                       WHERE case_id=?""",
                    (_json(list(source_document_ids)), knowledge_revision, runtime_revision, now, case_id),
                )
                event_type = "case.reopened" if from_state != "received" else "document.received"
            self._insert_event(case_id, event_type, now, from_state, "received", payload or {})
            self._connection.commit()
        return self.get(case_id)

    def record_runtime_event(self, case_id: str, event: Mapping[str, Any]) -> RoutingCaseEvent:
        with self._lock:
            now = _now()
            return self._insert_event(
                case_id,
                "runtime.stage",
                now,
                None,
                None,
                dict(event),
                commit=True,
            )

    def transition(
        self,
        case_id: str,
        to_state: str,
        *,
        event_type: str,
        payload: Mapping[str, Any] | None = None,
        responsibility_matter_ids: tuple[str, ...] | None = None,
        work_item_ids: tuple[str, ...] | None = None,
        proposal_id: str | None = None,
    ) -> RoutingCase:
        to_state = str(to_state or "").strip().lower()
        with self._lock:
            row = self._connection.execute(
                "SELECT * FROM routing_cases WHERE case_id = ?", (case_id,)
            ).fetchone()
            if row is None:
                raise KeyError(f"RoutingCase not found: {case_id}")
            from_state = str(row["current_state"])
            if to_state == from_state:
                self.record_runtime_event(case_id, {"event_type": event_type, **dict(payload or {})})
                return self.get(case_id)
            if to_state not in _ALLOWED_TRANSITIONS.get(from_state, set()):
                raise RoutingCaseTransitionError(f"invalid RoutingCase transition: {from_state} -> {to_state}")
            now = _now()
            matters = list(responsibility_matter_ids) if responsibility_matter_ids is not None else json.loads(row["responsibility_matter_ids"])
            work_items = list(work_item_ids) if work_item_ids is not None else json.loads(row["work_item_ids"])
            next_proposal = proposal_id if proposal_id is not None else row["proposal_id"]
            self._connection.execute(
                """UPDATE routing_cases SET current_state=?, status=?,
                   responsibility_matter_ids=?, work_item_ids=?, proposal_id=?, updated_at=?
                   WHERE case_id=?""",
                (to_state, _STATE_STATUS[to_state], _json(matters), _json(work_items), next_proposal, now, case_id),
            )
            self._insert_event(case_id, event_type, now, from_state, to_state, payload or {})
            self._connection.commit()
        return self.get(case_id)

    def _insert_event(
        self,
        case_id: str,
        event_type: str,
        occurred_at: str,
        from_state: str | None,
        to_state: str | None,
        payload: Mapping[str, Any],
        *,
        commit: bool = False,
    ) -> RoutingCaseEvent:
        event_id = self._next_event_id(case_id)
        self._connection.execute(
            """INSERT INTO routing_case_events(
                event_id, case_id, event_type, occurred_at, from_state, to_state, payload
            ) VALUES (?, ?, ?, ?, ?, ?, ?)""",
            (event_id, case_id, event_type, occurred_at, from_state, to_state, _json(dict(payload))),
        )
        if commit:
            self._connection.commit()
        return RoutingCaseEvent(
            event_id=event_id,
            case_id=case_id,
            event_type=event_type,
            occurred_at=occurred_at,
            from_state=from_state,
            to_state=to_state,
            payload=dict(payload),
        )

    def get(self, case_id: str) -> RoutingCase:
        with self._lock:
            row = self._connection.execute(
                "SELECT * FROM routing_cases WHERE case_id = ?", (case_id,)
            ).fetchone()
            if row is None:
                raise KeyError(f"RoutingCase not found: {case_id}")
            event_rows = self._connection.execute(
                "SELECT * FROM routing_case_events WHERE case_id = ? ORDER BY sequence", (case_id,)
            ).fetchall()
        events = tuple(
            RoutingCaseEvent(
                event_id=item["event_id"], case_id=item["case_id"], event_type=item["event_type"],
                occurred_at=item["occurred_at"], from_state=item["from_state"],
                to_state=item["to_state"], payload=json.loads(item["payload"]),
            )
            for item in event_rows
        )
        return RoutingCase(
            case_id=row["case_id"], case_type_id=row["case_type_id"],
            current_state=row["current_state"], status=row["status"],
            source_document_ids=tuple(json.loads(row["source_document_ids"])),
            responsibility_matter_ids=tuple(json.loads(row["responsibility_matter_ids"])),
            work_item_ids=tuple(json.loads(row["work_item_ids"])), proposal_id=row["proposal_id"],
            event_history=events, knowledge_revision=row["knowledge_revision"],
            runtime_revision=row["runtime_revision"],
        )


__all__ = ["CASE_TYPE_ID", "RoutingCaseStore", "RoutingCaseTransitionError"]
