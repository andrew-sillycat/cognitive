#!/usr/bin/env python3
"""LadybugDB projection for the PCA runtime graph.

SQLite remains the editable/增量 knowledge projection (FTS and sqlite-vec).
This module copies only the graph facts into an embedded LadybugDB database;
the runtime never needs a Ladybug server.
"""

from __future__ import annotations

import csv
import hashlib
import json
import os
import sqlite3
import tempfile
from pathlib import Path
from typing import Any, Iterable


SCHEMA_VERSION = "pca-ladybug-graph/1.0"


class LadybugUnavailable(RuntimeError):
    """Raised when a runtime configured for Ladybug has no driver installed."""


def _load_driver() -> Any:
    try:
        import ladybug as driver
    except ImportError as exc:  # pragma: no cover - depends on deployment image
        raise LadybugUnavailable(
            "LadybugDB 未安装；请使用 Python 3.12+ 安装 requirements.txt 中的 ladybug"
        ) from exc
    return driver


def _rows(connection: sqlite3.Connection, sql: str) -> list[dict[str, Any]]:
    connection.row_factory = sqlite3.Row
    return [dict(row) for row in connection.execute(sql)]


def _text(value: Any) -> str:
    return "" if value is None else str(value)


def _json_text(value: Any) -> str:
    if isinstance(value, str):
        return value
    return json.dumps(value if value is not None else [], ensure_ascii=False, sort_keys=True)


_JSON_FIELDS = {"roles", "applicable", "inapplicable", "stages", "jurisdiction", "exclusions", "surfaces"}


def _encode_property(field: str, value: Any) -> Any:
    """Prevent Ladybug from interpreting JSON-looking strings as vectors."""
    text = _text(value)
    return "json:" + text if field in _JSON_FIELDS else text


def _decode_property(value: Any) -> Any:
    text = _text(value)
    return text[5:] if text.startswith("json:") else value


def _binding_id(unit_id: str, binding_type: str, object_id: str, surface: str) -> str:
    key = "\0".join((unit_id, binding_type, object_id, surface)).encode("utf-8")
    return "binding:" + hashlib.sha256(key).hexdigest()[:24]


class LadybugGraphProjection:
    """Build and query the immutable graph projection used by GraphRAG."""

    def __init__(self, db_path: Path) -> None:
        self.db_path = Path(db_path)

    @staticmethod
    def _query(connection: Any, query: str, params: dict[str, Any] | None = None) -> list[dict[str, Any]]:
        result = connection.execute(query, params or {})
        names = result.get_column_names()
        rows = [dict(zip(names, row)) for row in result.get_all()]
        result.close()
        return rows

    def _open(self) -> tuple[Any, Any]:
        driver = _load_driver()
        db = driver.Database(str(self.db_path))
        return db, driver.Connection(db)

    def _metadata(self) -> dict[str, str]:
        db, connection = self._open()
        try:
            return {
                str(row["key"]): str(row["value"])
                for row in self._query(connection, "MATCH (m:GraphMeta) RETURN m.key AS key, m.value AS value")
            }
        finally:
            connection.close()
            db.close()

    def ensure(self, sqlite_path: Path, source_fingerprint: str) -> None:
        if self.db_path.is_file():
            try:
                metadata = self._metadata()
                if (
                    metadata.get("schema_version") == SCHEMA_VERSION
                    and metadata.get("source_fingerprint") == source_fingerprint
                ):
                    return
            except Exception:
                pass
        self.build_from_sqlite(sqlite_path, source_fingerprint)

    def build_from_sqlite(self, sqlite_path: Path, source_fingerprint: str) -> None:
        driver = _load_driver()
        self.db_path.parent.mkdir(parents=True, exist_ok=True)
        fd, temporary_name = tempfile.mkstemp(prefix=".pca-ladybug-", suffix=".lbdb", dir=self.db_path.parent)
        os.close(fd)
        temporary = Path(temporary_name)
        nodes: dict[str, dict[str, Any]] = {}
        edges: list[dict[str, Any]] = []
        with sqlite3.connect(sqlite_path) as source:
            for row in _rows(source, "SELECT id, type, label, status, version, anchor FROM nodes"):
                nodes[row["id"]] = {
                    "id": row["id"], "node_type": row["type"], "label": row["label"],
                    "status": row["status"], "version": row["version"], "anchor": row["anchor"],
                }
            for row in _rows(source, "SELECT * FROM responsibilities"):
                nodes.setdefault(row["id"], {"id": row["id"]}).update({
                    "node_type": "ResponsibilityEvidence", "unit": row["unit"],
                    "label": row["text"], "text": row["text"], "relation": row["relation"],
                    "roles": row["roles"], "enabled": bool(row["enabled"]),
                    "applicable": row["applicable"], "inapplicable": row["inapplicable"],
                    "source_id": row.get("source_id", ""), "anchor": row["anchor"],
                })
            for row in _rows(source, "SELECT * FROM authority_units"):
                nodes.setdefault(row["id"], {"id": row["id"]}).update({
                    "node_type": "AuthorityUnit", "unit": row["unit"],
                    "label": row["evidence_quote"], "text": row["evidence_quote"],
                    "relation": row["authority"], "stages": row["stages"],
                    "jurisdiction": row["jurisdiction"], "exclusions": row["exclusions"],
                    "evidence_quote": row["evidence_quote"], "source_id": row["source_id"],
                    "anchor": row["anchor"], "enabled": bool(row["enabled"]),
                })
            for row in _rows(source, "SELECT * FROM object_concepts"):
                nodes.setdefault(row["id"], {"id": row["id"]}).update({
                    "node_type": "BusinessObject", "label": row["label"],
                    "surfaces": row["surfaces"], "reasoning_use": row["reasoning_use"],
                    "status": row["status"],
                })
            for row in _rows(source, "SELECT * FROM source_chunks"):
                nodes.setdefault(row["id"], {"id": row["id"]}).update({
                    "node_type": "SourceEvidence", "unit": row["unit"],
                    "section": row["section"], "text": row["text"], "label": row["unit"],
                    "anchor": row["anchor"],
                })
            edges.extend(_rows(source, "SELECT source_id, relation, target_id, status, boundary, evidence_ref FROM edges"))
            for row in _rows(source, "SELECT unit_id, binding_type, object_id, surface FROM authority_unit_objects"):
                binding_id = _binding_id(_text(row["unit_id"]), _text(row["binding_type"]), _text(row["object_id"]), _text(row["surface"]))
                nodes[binding_id] = {
                    "id": binding_id, "node_type": "AuthorityBinding", "label": row["surface"],
                    "unit_id": row["unit_id"], "binding_type": row["binding_type"],
                    "object_id": row["object_id"], "surface": row["surface"],
                    "status": "有效", "enabled": True,
                }
                edges.append({"source_id": row["unit_id"], "relation": "HAS_BINDING", "target_id": binding_id,
                              "status": "有效", "boundary": "权责单元语义绑定", "evidence_ref": ""})
                if row["object_id"]:
                    edges.append({"source_id": binding_id, "relation": "BINDS_OBJECT", "target_id": row["object_id"],
                                  "status": "有效", "boundary": "权责单元语义绑定", "evidence_ref": ""})

        for edge in edges:
            for key in ("source_id", "target_id"):
                node_id = _text(edge[key])
                if node_id and node_id not in nodes:
                    nodes[node_id] = {"id": node_id, "node_type": "Reference", "label": node_id, "status": "unknown"}

        schema = """
        CREATE NODE TABLE GraphNode(
          id STRING PRIMARY KEY, node_type STRING, label STRING, status STRING,
          version STRING, anchor STRING, unit STRING, text STRING, relation STRING,
          roles STRING, enabled BOOLEAN, applicable STRING, inapplicable STRING,
          stages STRING, jurisdiction STRING, exclusions STRING, evidence_quote STRING,
          source_id STRING, boundary STRING, surfaces STRING, reasoning_use STRING,
          section STRING, binding_type STRING, object_id STRING, surface STRING, unit_id STRING
        )
        """
        node_fd, node_name = tempfile.mkstemp(prefix=".pca-ladybug-nodes-", suffix=".csv", dir=self.db_path.parent)
        edge_fd, edge_name = tempfile.mkstemp(prefix=".pca-ladybug-edges-", suffix=".csv", dir=self.db_path.parent)
        os.close(node_fd); os.close(edge_fd)
        node_csv, edge_csv = Path(node_name), Path(edge_name)
        fields = ("id", "node_type", "label", "status", "version", "anchor", "unit", "text", "relation", "roles", "enabled", "applicable", "inapplicable", "stages", "jurisdiction", "exclusions", "evidence_quote", "source_id", "boundary", "surfaces", "reasoning_use", "section", "binding_type", "object_id", "surface", "unit_id")
        with node_csv.open("w", encoding="utf-8", newline="") as handle:
            writer = csv.writer(handle, delimiter="\t", lineterminator="\n")
            for node in nodes.values():
                writer.writerow([
                    bool(node.get("enabled", False))
                    if field == "enabled"
                    else _encode_property(field, node.get(field))
                    for field in fields
                ])
        with edge_csv.open("w", encoding="utf-8", newline="") as handle:
            writer = csv.writer(handle, delimiter="\t", lineterminator="\n")
            for edge in edges:
                if edge.get("source_id") and edge.get("target_id"):
                    writer.writerow((_text(edge["source_id"]), _text(edge["target_id"]), _text(edge.get("relation")), _text(edge.get("status")), _text(edge.get("boundary")), _text(edge.get("evidence_ref"))))
        db = driver.Database(str(temporary))
        connection = driver.Connection(db)
        try:
            connection.execute("CREATE NODE TABLE GraphMeta(key STRING PRIMARY KEY, value STRING)")
            connection.execute(schema)
            connection.execute("CREATE REL TABLE GraphEdge(FROM GraphNode TO GraphNode, relation STRING, status STRING, boundary STRING, evidence_ref STRING)")
            connection.execute("BEGIN TRANSACTION")
            for key, value in (("schema_version", SCHEMA_VERSION), ("source_fingerprint", source_fingerprint), ("backend", "ladybug")):
                connection.execute("CREATE (m:GraphMeta {key: $key, value: $value})", {"key": key, "value": value})
            connection.execute(f"COPY GraphNode FROM '{node_csv}' (DELIM='\\t', PARALLEL=FALSE)")
            connection.execute(f"COPY GraphEdge FROM '{edge_csv}' (DELIM='\\t', PARALLEL=FALSE)")
            connection.execute("COMMIT")
        finally:
            connection.close()
            db.close()
            node_csv.unlink(missing_ok=True)
            edge_csv.unlink(missing_ok=True)
        if self.db_path.exists():
            self.db_path.unlink()
        temporary.replace(self.db_path)

    def status(self) -> dict[str, Any]:
        db, connection = self._open()
        try:
            metadata = {str(row["key"]): str(row["value"]) for row in self._query(connection, "MATCH (m:GraphMeta) RETURN m.key AS key, m.value AS value")}
            counts = {
                "nodes": self._query(connection, "MATCH (n:GraphNode) RETURN count(n) AS count")[0]["count"],
                "edges": self._query(connection, "MATCH ()-[e:GraphEdge]->() RETURN count(e) AS count")[0]["count"],
            }
            return {"backend": "ladybug", "db_path": str(self.db_path), "schema_version": metadata.get("schema_version"), "source_fingerprint": metadata.get("source_fingerprint"), "counts": counts}
        finally:
            connection.close()
            db.close()

    def graph_recall(self, concept_ids: Iterable[str], role: str | None, limit: int) -> list[dict[str, Any]]:
        concepts = sorted({str(value).strip() for value in concept_ids if str(value).strip()})
        if not concepts:
            return []
        db, connection = self._open()
        try:
            rows = self._query(connection, """
              MATCH (r:GraphNode)-[e:GraphEdge]->(t:GraphNode)
              MATCH (o:GraphNode)-[owner:GraphEdge]->(r)
              WHERE r.node_type = 'ResponsibilityEvidence'
                AND e.relation IN ['ABOUT_ACTION', 'ABOUT_SCOPE']
                AND t.id IN $concept_ids AND r.enabled = true
              RETURN r.id AS responsibility_id, r.unit AS unit, r.text AS text,
                     r.relation AS responsibility_relation, r.roles AS roles,
                     r.enabled AS enabled, r.applicable AS applicable,
                     r.inapplicable AS inapplicable, r.anchor AS anchor,
                     e.relation AS edge_relation, t.id AS target_id, o.id AS owner_id
              LIMIT $limit
            """, {"concept_ids": concepts, "limit": max(1, int(limit))})
        finally:
            connection.close()
            db.close()
        role_name = "主办" if role == "lead" else "协办" if role == "co" else ""
        result: dict[str, dict[str, Any]] = {}
        for row in rows:
            roles = json.loads(_decode_property(row["roles"]) or "[]")
            if role_name and role_name not in roles:
                continue
            item = result.setdefault(row["responsibility_id"], {
                "responsibility_id": row["responsibility_id"], "unit": row["unit"], "text": row["text"],
                "responsibility_relation": row["responsibility_relation"], "roles": roles,
                "是否有效": bool(row["enabled"]), "applicable": json.loads(_decode_property(row["applicable"]) or "[]"),
                "inapplicable": json.loads(_decode_property(row["inapplicable"]) or "[]"), "anchor": row["anchor"],
                "channel": "graph_exact", "graph_paths": [], "matched_action_concepts": [], "matched_scope_concepts": [],
            })
            item["graph_paths"].append([row["target_id"], row["edge_relation"], row["responsibility_id"], "HAS_RESPONSIBILITY", row["owner_id"]])
            item["matched_action_concepts" if row["edge_relation"] == "ABOUT_ACTION" else "matched_scope_concepts"].append(row["target_id"])
        for item in result.values():
            item["matched_action_concepts"] = sorted(set(item["matched_action_concepts"]))
            item["matched_scope_concepts"] = sorted(set(item["matched_scope_concepts"]))
            item["qualification"] = "action_scope_same_responsibility" if item["matched_action_concepts"] and item["matched_scope_concepts"] else "scope_only_partial" if item["matched_scope_concepts"] else "action_only_partial"
        return list(result.values())

    def authority_rows(self) -> list[dict[str, Any]]:
        db, connection = self._open()
        try:
            rows = self._query(connection, """
              MATCH (a:GraphNode)-[e:GraphEdge]->(b:GraphNode)
              WHERE a.node_type = 'AuthorityUnit' AND e.relation = 'HAS_BINDING'
              RETURN a.id AS id, a.unit AS unit, a.relation AS authority,
                     a.stages AS stages, a.jurisdiction AS jurisdiction,
                     a.exclusions AS exclusions, a.evidence_quote AS evidence_quote,
                     a.source_id AS source_id, a.anchor AS anchor,
                     b.binding_type AS binding_type, b.object_id AS object_id, b.surface AS surface
            """)
            for row in rows:
                for field in ("stages", "jurisdiction", "exclusions"):
                    row[field] = _decode_property(row.get(field))
            return rows
        finally:
            connection.close()
            db.close()
