#!/usr/bin/env python3
"""Load current assignment events from JSON, CSV, or SQLite.

The adapter is intentionally a transport boundary: it maps columns to the
governed assignment-event contract and does not decide roles.  Proof closure
remains in ``responsibility_data_plane``.
"""

from __future__ import annotations

import csv
import hashlib
import json
import sqlite3
from pathlib import Path
from typing import Any, Mapping


class AssignmentEventAdapterError(ValueError):
    """Raised when an external assignment source cannot be read safely."""


ALIASES = {
    "case_id": ("case_id", "case", "案件ID", "案件编号"),
    "event_id": ("event_id", "assignment_id", "id", "事件ID", "分派ID"),
    "work_item_id": ("work_item_id", "routing_work_item_id", "事项ID", "工作项ID"),
    "unit": ("unit", "unit_id", "department", "单位", "承办单位", "责任单位"),
    "role": ("role", "relation", "责任角色", "角色"),
    "action": ("action", "action_text", "办理动作", "动作"),
    "deliverable": ("deliverable", "deliverable_text", "交付物", "成果"),
    "source_type": ("source_type", "source_kind", "来源类型"),
    "source_ref": ("source_ref", "source_id", "evidence_ref", "依据", "来源ID"),
    "quote": ("quote", "evidence_quote", "原文"),
    "locator": ("locator", "source_locator", "位置"),
    "effective_from": ("effective_from", "生效时间"),
    "effective_to": ("effective_to", "失效时间"),
    "observed_at": ("observed_at", "observed_time", "观察时间"),
    "supersedes_event_id": ("supersedes_event_id", "supersedes", "替代事件ID"),
    "status": ("status", "knowledge_status", "状态"),
    "independent_contribution": ("independent_contribution", "独立贡献"),
    "assignment_scope": ("assignment_scope", "分派作用域"),
}


def _text(value: Any) -> str:
    return str(value or "").strip()


def _records(payload: Any) -> list[Mapping[str, Any]]:
    if isinstance(payload, list):
        return [row for row in payload if isinstance(row, Mapping)]
    if isinstance(payload, Mapping):
        for key in ("assignment_events", "events", "data", "records"):
            value = payload.get(key)
            if isinstance(value, list):
                return [row for row in value if isinstance(row, Mapping)]
        # Batch exports are sometimes keyed by case id rather than carrying a
        # repeated ``case_id`` column.  Preserve that scope explicitly.
        grouped = [
            (str(key), value)
            for key, value in payload.items()
            if isinstance(value, list)
        ]
        if grouped and all(
            isinstance(row, Mapping)
            for _, rows in grouped
            for row in rows
        ):
            return [
                {"case_id": case_id, **dict(row)}
                for case_id, rows in grouped
                for row in rows
            ]
        return [payload]
    raise AssignmentEventAdapterError("assignment source must be an object or array")


def normalize_assignment_event(row: Mapping[str, Any], *, index: int = 0) -> dict[str, Any]:
    """Map one external row to the stable event field names."""
    result: dict[str, Any] = {}
    for target, keys in ALIASES.items():
        for key in keys:
            if key in row and row[key] not in (None, ""):
                result[target] = row[key]
                break
    # WorkItem IDs are often allocated by the routing runtime after an OA
    # export was produced.  Permit an omitted ID only when the row carries a
    # deterministic binding hint; the data plane will bind it to a packet
    # item by quote/locator/action and refuse ambiguity.  Rows with neither an
    # ID nor a hint remain invalid transport records.
    binding_hint = any(
        _text(result.get(key))
        for key in ("source_ref", "quote", "locator", "action", "deliverable")
    )
    required_keys = ("event_id", "unit", "role")
    for key in required_keys:
        if not _text(result.get(key)):
            raise AssignmentEventAdapterError(
                f"assignment event {index} missing required field: {key}"
            )
    if not _text(result.get("work_item_id")) and not binding_hint:
        raise AssignmentEventAdapterError(
            f"assignment event {index} missing required field: work_item_id "
            "(or source_ref/quote/locator/action/deliverable binding hint)"
        )
    result["event_id"] = _text(result["event_id"])
    result["work_item_id"] = _text(result.get("work_item_id"))
    result["unit"] = _text(result["unit"])
    result["role"] = _text(result["role"])
    if "case_id" in result:
        result["case_id"] = _text(result["case_id"])
    if "independent_contribution" in result:
        value = result["independent_contribution"]
        result["independent_contribution"] = value is True or _text(value).lower() in {"1", "true", "yes", "是"}
    return result


def normalize_assignment_events(rows: list[Mapping[str, Any]]) -> dict[str, Any]:
    events: list[dict[str, Any]] = []
    diagnostics: list[dict[str, Any]] = []
    for index, row in enumerate(rows):
        try:
            events.append(normalize_assignment_event(row, index=index))
        except AssignmentEventAdapterError as exc:
            diagnostics.append({"index": index, "code": "invalid_assignment_event", "detail": str(exc)})
    return {
        "schema_version": "assignment-event-adapter/1.1",
        "events": events,
        "diagnostics": diagnostics,
        "accepted_count": len(events),
        "rejected_count": len(diagnostics),
    }


def load_assignment_events(path: str | Path, *, table: str | None = None) -> dict[str, Any]:
    """Read a governed external source without touching evaluation Gold."""
    source = Path(path).expanduser().resolve()
    if not source.is_file():
        raise AssignmentEventAdapterError(f"assignment source does not exist: {source}")
    suffix = source.suffix.lower()
    if suffix == ".json":
        payload = json.loads(source.read_text(encoding="utf-8"))
        records = _records(payload)
        root_case_id = _text(payload.get("case_id")) if isinstance(payload, Mapping) else ""
        if root_case_id:
            records = [
                ({"case_id": root_case_id, **dict(row)} if not _text(row.get("case_id")) else row)
                for row in records
            ]
        return normalize_assignment_events(records)
    if suffix in {".csv", ".tsv"}:
        delimiter = "\t" if suffix == ".tsv" else ","
        with source.open("r", encoding="utf-8", newline="") as handle:
            return normalize_assignment_events(list(csv.DictReader(handle, delimiter=delimiter)))
    if suffix not in {".db", ".sqlite", ".sqlite3"}:
        raise AssignmentEventAdapterError("supported assignment sources: .json, .csv, .tsv, .db, .sqlite, .sqlite3")
    with sqlite3.connect(str(source)) as connection:
        connection.row_factory = sqlite3.Row
        table_name = table
        if not table_name:
            tables = [
                str(row[0]) for row in connection.execute(
                    "select name from sqlite_master where type='table' and name not like 'sqlite_%' order by name"
                )
            ]
            if len(tables) != 1:
                raise AssignmentEventAdapterError("SQLite source requires --table when it has zero or multiple tables")
            table_name = tables[0]
        if not table_name.replace("_", "").isalnum():
            raise AssignmentEventAdapterError("unsafe SQLite table name")
        columns = [str(row[1]) for row in connection.execute(f'pragma table_info("{table_name}")')]
        if not columns:
            raise AssignmentEventAdapterError(f"SQLite table not found or empty schema: {table_name}")
        rows = [dict(row) for row in connection.execute(f'select * from "{table_name}"')]
    result = normalize_assignment_events(rows)
    result["source_table"] = table_name
    return result


def load_assignment_event_index(
    source: str | Path,
    *,
    table: str | None = None,
) -> dict[str, Any]:
    """Load external events grouped by ``case_id`` for batch evaluation.

    ``source`` may be a directory containing ``<case_id>.json/.csv/.tsv``
    files, or one JSON/CSV/SQLite source whose accepted rows carry a
    ``case_id`` column.  This function only groups transport records; proof
    closure remains the responsibility of the runtime data plane.
    """
    root = Path(source).expanduser().resolve()
    if not root.exists():
        raise AssignmentEventAdapterError(f"assignment source does not exist: {root}")

    loaded: list[dict[str, Any]] = []
    diagnostics: list[dict[str, Any]] = []
    paths = sorted(
        path for path in root.rglob("*")
        if path.is_file() and path.suffix.lower() in {".json", ".csv", ".tsv", ".db", ".sqlite", ".sqlite3"}
    ) if root.is_dir() else [root]
    for path in paths:
        try:
            result = load_assignment_events(path, table=table)
        except (OSError, ValueError, json.JSONDecodeError, sqlite3.Error) as exc:
            diagnostics.append({"path": str(path), "code": "assignment_source_error", "detail": str(exc)})
            continue
        for row in result.get("events") or []:
            if isinstance(row, Mapping):
                item = {**dict(row), "_source_path": str(path)}
                # A directory convention of ``<case_id>.json`` is useful for
                # one-case exports that omit a case column.
                if not _text(item.get("case_id")) and root.is_dir():
                    item["case_id"] = path.stem
                loaded.append(item)
        for row in result.get("diagnostics") or []:
            diagnostics.append({"path": str(path), **dict(row)})

    by_case: dict[str, list[dict[str, Any]]] = {}
    unscoped: list[dict[str, Any]] = []
    for row in loaded:
        case_id = _text(row.get("case_id"))
        row.pop("_source_path", None)
        if case_id:
            by_case.setdefault(case_id, []).append(row)
        else:
            unscoped.append(row)
    canonical = json.dumps(
        {"cases": by_case, "unscoped_events": unscoped, "diagnostics": diagnostics},
        ensure_ascii=False,
        sort_keys=True,
        separators=(",", ":"),
    ).encode("utf-8")
    return {
        "schema_version": "assignment-event-index/1.1",
        "cases": {key: value for key, value in sorted(by_case.items())},
        "unscoped_events": unscoped,
        "diagnostics": diagnostics,
        "source_count": len(paths),
        "event_count": len(loaded),
        "content_digest": "sha256:" + hashlib.sha256(canonical).hexdigest(),
    }


__all__ = [
    "AssignmentEventAdapterError",
    "load_assignment_event_index",
    "load_assignment_events",
    "normalize_assignment_event",
    "normalize_assignment_events",
]
