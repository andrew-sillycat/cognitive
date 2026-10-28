#!/usr/bin/env python3
"""SQLite shadow reasoning for responsibility assertions.

This store is intentionally separate from ``runtime/data/index/runtime.db``.
It produces candidate proofs for A/B evaluation and never mutates production
candidate recall, adjudication, or drafting results.
"""

from __future__ import annotations

import hashlib
import json
import os
import re
import sqlite3
import tempfile
from collections import deque
from copy import deepcopy
from pathlib import Path
from typing import Any

from responsibility_assertions import (
    compile_assertion_view,
    nest_pending_candidates,
    read_json,
)


SCHEMA_VERSION = "futian-responsibility-assertion-shadow/1.4"


def _json(value: Any) -> str:
    return json.dumps(value, ensure_ascii=False, sort_keys=True, separators=(",", ":"))


def _fingerprint(paths: list[Path]) -> str:
    digest = hashlib.sha256()
    for path in paths:
        digest.update(path.name.encode("utf-8"))
        digest.update(b"\0")
        digest.update(path.read_bytes())
        digest.update(b"\0")
    return digest.hexdigest()


class ResponsibilityAssertionShadowStore:
    def __init__(
        self,
        data_root: Path,
        db_path: Path | None = None,
        *,
        candidate_path: Path | None = None,
        extra_source_paths: list[Path] | None = None,
    ) -> None:
        self.data_root = Path(data_root)
        self.db_path = Path(
            db_path or self.data_root / "index" / "responsibility-shadow.db"
        )
        self.concept_path = self.data_root / "knowledge/03-概念词表.json"
        self.responsibility_path = self.data_root / "knowledge/04-职责知识.json"
        self.ontology_path = self.data_root / "ontology/04-职责与证据.json"
        self.candidate_path = Path(candidate_path) if candidate_path else None
        self.extra_source_paths = [Path(path) for path in extra_source_paths or []]
        self.source_paths = [
            self.concept_path,
            self.responsibility_path,
            self.ontology_path,
        ]
        self.source_paths.extend(
            path for path in self.extra_source_paths if path.is_file()
        )
        if self.candidate_path and self.candidate_path.is_file():
            self.source_paths.append(self.candidate_path)

    def build(self) -> dict[str, Any]:
        concept_payload = read_json(self.concept_path)
        responsibility_payload = read_json(self.responsibility_path)
        ontology_payload = read_json(self.ontology_path)
        if self.extra_source_paths:
            responsibility_payload = deepcopy(responsibility_payload)
            known_source_ids = {
                str(row.get("原文ID") or "")
                for row in responsibility_payload.get("records") or []
                if isinstance(row, dict)
            }
            for extra_path in self.extra_source_paths:
                extra_payload = read_json(extra_path)
                for row in extra_payload.get("records") or []:
                    if not isinstance(row, dict):
                        continue
                    source_id = str(row.get("原文ID") or "")
                    if not source_id or source_id in known_source_ids:
                        continue
                    responsibility_payload.setdefault("records", []).append(
                        deepcopy(row)
                    )
                    known_source_ids.add(source_id)
        if self.candidate_path and self.candidate_path.is_file():
            staged = read_json(self.candidate_path)
            if staged.get("对象概念影子"):
                concept_payload = json.loads(json.dumps(concept_payload))
                existing_concepts = {
                    str(row.get("概念ID") or "")
                    for row in concept_payload.get("对象概念") or []
                    if isinstance(row, dict)
                }
                concept_payload.setdefault("对象概念", []).extend(
                    row for row in staged.get("对象概念影子") or []
                    if str(row.get("概念ID") or "") not in existing_concepts
                )
                existing_relations = {
                    str(row.get("关系ID") or "")
                    for row in concept_payload.get("概念关系") or []
                    if isinstance(row, dict)
                }
                concept_payload.setdefault("概念关系", []).extend(
                    row for row in staged.get("概念关系影子") or []
                    if str(row.get("关系ID") or "") not in existing_relations
                )
            responsibility_payload = nest_pending_candidates(
                responsibility_payload,
                staged.get("职责断言候选") or [],
            )
        assertion_view = compile_assertion_view(
            responsibility_payload,
            concept_payload,
            ontology_payload,
        )
        contract = ontology_payload["职责断言契约"]
        role_by_authority = {
            authority: role
            for role, authorities in (contract.get("权限角色策略") or {}).items()
            for authority in authorities or []
        }

        object_rows = [
            row for row in concept_payload.get("对象概念") or []
            if isinstance(row, dict) and row.get("状态") == "已发布"
        ]
        concept_ids = {str(row.get("概念ID") or "") for row in object_rows}
        relation_rows = [
            row for row in concept_payload.get("概念关系") or []
            if isinstance(row, dict)
            and row.get("状态") == "已发布"
            and str(row.get("子概念") or "") in concept_ids
            and str(row.get("父概念") or "") in concept_ids
        ]

        self.db_path.parent.mkdir(parents=True, exist_ok=True)
        fd, temporary_name = tempfile.mkstemp(
            prefix="responsibility-shadow-",
            suffix=".db",
            dir=self.db_path.parent,
        )
        os.close(fd)
        temporary = Path(temporary_name)
        try:
            with sqlite3.connect(temporary) as connection:
                self._create_schema(connection)
                connection.executemany(
                    "INSERT INTO metadata(key,value) VALUES (?,?)",
                    [
                        ("schema_version", SCHEMA_VERSION),
                        ("source_fingerprint", _fingerprint(self.source_paths)),
                        ("runtime_effect", "shadow_only"),
                        (
                            "inheritable_object_relations",
                            _json(
                                (contract.get("对象关系策略") or {}).get(
                                    "可继承证明"
                                ) or []
                            ),
                        ),
                        (
                            "recall_only_object_relations",
                            _json(
                                (contract.get("对象关系策略") or {}).get(
                                    "只扩展召回"
                                ) or []
                            ),
                        ),
                        (
                            "recall_only_process_stages",
                            _json(
                                (contract.get("程序阶段策略") or {}).get(
                                    "仅召回值"
                                ) or []
                            ),
                        ),
                        (
                            "object_normalization_policy",
                            _json(contract.get("对象归一策略") or {}),
                        ),
                        (
                            "work_item_process_stage_mapping",
                            _json(
                                (contract.get("程序阶段策略") or {}).get(
                                    "WorkItem阶段映射"
                                ) or {}
                            ),
                        ),
                    ],
                )
                for row in object_rows:
                    connection.execute(
                        "INSERT INTO object_concepts VALUES (?,?,?,?,?,?)",
                        (
                            str(row.get("概念ID") or ""),
                            str(row.get("名称") or ""),
                            _json(row.get("词面") or []),
                            str(row.get("定义") or ""),
                            str(row.get("推理用途") or "仅召回"),
                            str(row.get("状态") or ""),
                        ),
                    )
                adjacency: dict[str, list[tuple[str, str, str]]] = {}
                for row in relation_rows:
                    child = str(row.get("子概念") or "")
                    parent = str(row.get("父概念") or "")
                    relation = str(row.get("关系") or "")
                    relation_id = str(row.get("关系ID") or "")
                    connection.execute(
                        "INSERT INTO concept_relations VALUES (?,?,?,?,?)",
                        (relation_id, child, relation, parent, str(row.get("边界") or "")),
                    )
                    adjacency.setdefault(child, []).append((parent, relation, relation_id))
                for descendant in sorted(concept_ids):
                    connection.execute(
                        "INSERT INTO concept_closure VALUES (?,?,?,?,?)",
                        (descendant, descendant, 0, _json([descendant]), _json([])),
                    )
                    queue = deque([(descendant, [descendant], [])])
                    shortest: dict[str, int] = {descendant: 0}
                    while queue:
                        current, path, relations = queue.popleft()
                        for parent, relation, relation_id in adjacency.get(current, []):
                            distance = len(relations) + 1
                            if parent in shortest and shortest[parent] <= distance:
                                continue
                            shortest[parent] = distance
                            next_path = [*path, parent]
                            next_relations = [*relations, {
                                "relation": relation,
                                "relation_id": relation_id,
                            }]
                            connection.execute(
                                "INSERT OR REPLACE INTO concept_closure VALUES (?,?,?,?,?)",
                                (
                                    descendant,
                                    parent,
                                    distance,
                                    _json(next_path),
                                    _json(next_relations),
                                ),
                            )
                            queue.append((parent, next_path, next_relations))
                for row in assertion_view.get("records") or []:
                    authority = str(row.get("权限性质") or "")
                    connection.execute(
                        """INSERT INTO responsibility_assertions(
                               id,source_id,unit,relation,object_class,authority,
                               process_stage,jurisdiction,special_boundary,status,
                               role_eligibility,evidence_text,evidence_anchor,source_type
                           ) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?)""",
                        (
                            str(row.get("断言ID") or ""),
                            str(row.get("原文ID") or ""),
                            str(row.get("主体") or ""),
                            str(row.get("权责关系") or ""),
                            str(row.get("对象类") or ""),
                            authority,
                            str(row.get("程序阶段") or ""),
                            _json(row.get("辖域")),
                            _json(row.get("特殊边界") or []),
                            str(row.get("状态") or ""),
                            str(role_by_authority.get(authority) or "仅召回"),
                            str(row.get("证据原文") or ""),
                            str(row.get("证据位置") or ""),
                            _json(row.get("证据来源") or {}),
                        ),
                    )
                connection.commit()
            os.replace(temporary, self.db_path)
        finally:
            if temporary.exists():
                temporary.unlink()
        return self.status(rebuilt=True)

    @staticmethod
    def _create_schema(connection: sqlite3.Connection) -> None:
        connection.executescript(
            """
            CREATE TABLE metadata(key TEXT PRIMARY KEY,value TEXT NOT NULL);
            CREATE TABLE object_concepts(
                id TEXT PRIMARY KEY,label TEXT NOT NULL,surfaces TEXT NOT NULL,
                definition TEXT NOT NULL,reasoning_use TEXT NOT NULL,
                status TEXT NOT NULL
            );
            CREATE TABLE concept_relations(
                id TEXT PRIMARY KEY,child_id TEXT NOT NULL,relation TEXT NOT NULL,
                parent_id TEXT NOT NULL,boundary TEXT NOT NULL
            );
            CREATE TABLE concept_closure(
                descendant_id TEXT NOT NULL,ancestor_id TEXT NOT NULL,
                distance INTEGER NOT NULL,path TEXT NOT NULL,relations TEXT NOT NULL,
                PRIMARY KEY(descendant_id,ancestor_id)
            );
            CREATE INDEX concept_closure_ancestor_idx
                ON concept_closure(ancestor_id,descendant_id);
            CREATE TABLE responsibility_assertions(
                id TEXT PRIMARY KEY,source_id TEXT NOT NULL,unit TEXT NOT NULL,
                relation TEXT NOT NULL,object_class TEXT NOT NULL,
                authority TEXT NOT NULL,process_stage TEXT NOT NULL,
                jurisdiction TEXT NOT NULL,special_boundary TEXT NOT NULL,
                status TEXT NOT NULL,role_eligibility TEXT NOT NULL,
                evidence_text TEXT NOT NULL,evidence_anchor TEXT NOT NULL,
                source_type TEXT NOT NULL
            );
            CREATE INDEX assertion_object_idx
                ON responsibility_assertions(object_class,status,role_eligibility);
            """
        )

    def ensure(self) -> dict[str, Any]:
        fingerprint = _fingerprint(self.source_paths)
        if self.db_path.is_file():
            try:
                with sqlite3.connect(self.db_path) as connection:
                    metadata = dict(connection.execute("SELECT key,value FROM metadata"))
                if (
                    metadata.get("schema_version") == SCHEMA_VERSION
                    and metadata.get("source_fingerprint") == fingerprint
                ):
                    return self.status(rebuilt=False)
            except sqlite3.Error:
                pass
        return self.build()

    def status(self, *, rebuilt: bool = False) -> dict[str, Any]:
        with sqlite3.connect(self.db_path) as connection:
            metadata = dict(connection.execute("SELECT key,value FROM metadata"))
            counts = {
                "对象概念": connection.execute(
                    "SELECT count(*) FROM object_concepts"
                ).fetchone()[0],
                "直接概念关系": connection.execute(
                    "SELECT count(*) FROM concept_relations"
                ).fetchone()[0],
                "概念闭包": connection.execute(
                    "SELECT count(*) FROM concept_closure"
                ).fetchone()[0],
                "职责断言": connection.execute(
                    "SELECT count(*) FROM responsibility_assertions"
                ).fetchone()[0],
            }
        return {
            "schema_version": metadata.get("schema_version"),
            "runtime_effect": metadata.get("runtime_effect"),
            "source_fingerprint": metadata.get("source_fingerprint"),
            "rebuilt": rebuilt,
            "counts": counts,
        }

    @staticmethod
    def _normalize(value: Any) -> str:
        return "".join(re.findall(r"[\u4e00-\u9fffA-Za-z0-9]+", str(value or "")))

    @staticmethod
    def _object_input_values(
        work_item: dict[str, Any],
        policy: dict[str, Any],
    ) -> list[dict[str, str]]:
        values: list[dict[str, str]] = []
        for source in policy.get("输入来源") or []:
            if not isinstance(source, dict):
                continue
            field = str(source.get("字段") or "")
            raw_value = work_item.get(field)
            if source.get("结构") == "字符串":
                text = str(raw_value or "").strip()
                if text:
                    values.append({
                        "field": field,
                        "text": text,
                        "type": "",
                        "declared": "",
                    })
                continue
            for item in raw_value or []:
                if isinstance(item, str):
                    text = item.strip()
                    if text:
                        values.append({
                            "field": field,
                            "text": text,
                            "type": "",
                            "declared": "",
                        })
                    continue
                if not isinstance(item, dict):
                    continue
                text_fields = [str(value) for value in source.get("文本字段") or []]
                texts = [
                    str(item.get(name) or "").strip()
                    for name in text_fields
                    if name != "type" and str(item.get(name) or "").strip()
                ]
                object_type = str(item.get("type") or "").strip()
                declared_field = str(source.get("声明概念字段") or "")
                declared = str(item.get(declared_field) or "").strip()
                for text in texts or ([object_type] if object_type else []):
                    values.append({
                        "field": field,
                        "text": text,
                        "type": object_type,
                        "declared": declared,
                    })
        return values

    def normalize_objects(self, work_item: dict[str, Any]) -> list[dict[str, Any]]:
        with sqlite3.connect(self.db_path) as connection:
            rows = connection.execute(
                "SELECT id,label,surfaces,reasoning_use FROM object_concepts"
            ).fetchall()
            metadata = dict(connection.execute("SELECT key,value FROM metadata"))
        policy = json.loads(metadata.get("object_normalization_policy") or "{}")
        if not policy:
            policy = {
                "输入来源": [{
                    "字段": "objects",
                    "结构": "数组对象",
                    "文本字段": ["text", "type"],
                    "声明概念字段": "concept_id",
                }]
            }
        catalog = [
            (row[0], row[1], json.loads(row[2] or "[]"), row[3]) for row in rows
        ]
        normalized: list[dict[str, Any]] = []
        seen: set[str] = set()
        for raw in self._object_input_values(work_item, policy):
            declared = raw["declared"]
            text = raw["text"]
            object_type = raw["type"]
            matches: list[tuple[int, str, str, str]] = []
            reasoning_uses: dict[str, str] = {}
            for concept_id, label, surfaces, reasoning_use in catalog:
                reasoning_uses[concept_id] = str(reasoning_use or "仅召回")
                if declared == concept_id:
                    matches.append((10_000, concept_id, label, "declared_id"))
                    continue
                normalized_text = self._normalize(text)
                normalized_type = self._normalize(object_type)
                for surface in [label, *surfaces]:
                    normalized_surface = self._normalize(surface)
                    if normalized_surface and normalized_surface in normalized_text:
                        matches.append((
                            1_000 + len(normalized_surface),
                            concept_id,
                            label,
                            "governed_surface",
                        ))
                    elif normalized_surface and normalized_surface == normalized_type:
                        matches.append((
                            len(normalized_surface),
                            concept_id,
                            label,
                            "work_item_object_type",
                        ))
            if not matches:
                continue
            _, concept_id, label, method = max(matches)
            if concept_id in seen:
                continue
            seen.add(concept_id)
            normalized.append({
                "source_field": raw["field"],
                "source_text": text,
                "source_type": object_type,
                "concept_id": concept_id,
                "concept_name": label,
                "reasoning_use": reasoning_uses.get(concept_id, "仅召回"),
                "method": method,
            })
        return normalized

    def prove(self, work_item: dict[str, Any], *, role: str = "lead") -> dict[str, Any]:
        expected = "主办资格" if role == "lead" else "协办资格"
        normalized_objects = self.normalize_objects(work_item)
        raw_work_item_stages = {
            str(value).strip()
            for value in (
                work_item.get("process_stage")
                or work_item.get("程序阶段")
                or []
            )
            if str(value).strip()
        }
        proofs: list[dict[str, Any]] = []
        with sqlite3.connect(self.db_path) as connection:
            connection.row_factory = sqlite3.Row
            metadata = dict(connection.execute("SELECT key,value FROM metadata"))
            inheritable_relations = set(json.loads(
                metadata.get("inheritable_object_relations") or "[]"
            ))
            recall_only_relations = set(json.loads(
                metadata.get("recall_only_object_relations") or "[]"
            ))
            recall_only_stages = set(json.loads(
                metadata.get("recall_only_process_stages") or "[]"
            ))
            stage_mapping = json.loads(
                metadata.get("work_item_process_stage_mapping") or "{}"
            )
            work_item_stages = set(raw_work_item_stages)
            for stage in raw_work_item_stages:
                work_item_stages.update(
                    str(value).strip()
                    for value in stage_mapping.get(stage) or []
                    if str(value).strip()
                )
            for obj in normalized_objects:
                rows = connection.execute(
                    """SELECT a.*,c.distance,c.path,c.relations
                       FROM concept_closure c
                       JOIN responsibility_assertions a
                         ON a.object_class=c.ancestor_id
                       WHERE c.descendant_id=? AND a.status IN ('待审核','已发布')
                         AND a.role_eligibility=?
                       ORDER BY c.distance,a.unit,a.id""",
                    (obj["concept_id"], expected),
                )
                for row in rows:
                    status = str(row["status"])
                    relation_path = json.loads(row["relations"])
                    path_relations = {
                        str(edge.get("relation") or "")
                        for edge in relation_path
                        if isinstance(edge, dict)
                    }
                    object_path_eligible = (
                        not path_relations
                        or path_relations.issubset(inheritable_relations)
                    ) and not bool(path_relations & recall_only_relations)
                    assertion_stage = str(row["process_stage"] or "").strip()
                    stage_eligible = (
                        assertion_stage not in recall_only_stages
                        and assertion_stage in work_item_stages
                    )
                    concept_eligible = obj.get("reasoning_use") == "证明与召回"
                    eligible_if_published = (
                        concept_eligible and object_path_eligible and stage_eligible
                    )
                    if not concept_eligible:
                        proof_boundary = "上位对象类型只用于覆盖诊断，不进入角色候选"
                    elif not object_path_eligible:
                        proof_boundary = "对象关系仅允许扩展召回，不能形成角色资格"
                    elif not work_item_stages:
                        proof_boundary = "WorkItem缺少程序阶段，只能召回"
                    elif assertion_stage in recall_only_stages:
                        proof_boundary = "职责程序阶段不特定，只能召回"
                    elif not stage_eligible:
                        proof_boundary = "WorkItem与职责程序阶段不一致，只能召回"
                    else:
                        proof_boundary = "对象继承与程序阶段同时闭合"
                    proofs.append({
                        "assertion_id": row["id"],
                        "unit": row["unit"],
                        "role_eligibility": expected,
                        "assertion_status": status,
                        "decision_effect": (
                            "shadow_proof"
                            if status == "已发布" and eligible_if_published
                            else "shadow_review"
                            if status == "待审核" and eligible_if_published
                            else "shadow_recall"
                        ),
                        "proof_boundary": proof_boundary,
                        "eligible_if_published": eligible_if_published,
                        "eligibility_checks": {
                            "concept_use": concept_eligible,
                            "object_path": object_path_eligible,
                            "process_stage": stage_eligible,
                        },
                        "object_fact": obj,
                        "object_scope": row["object_class"],
                        "concept_path": json.loads(row["path"]),
                        "relation_path": relation_path,
                        "authority": row["authority"],
                        "responsibility_relation": row["relation"],
                        "process_stage": row["process_stage"],
                        "source_id": row["source_id"],
                        "evidence_text": row["evidence_text"],
                        "evidence_anchor": row["evidence_anchor"],
                    })
        return {
            "schema_version": "responsibility-assertion-shadow-proof/1.0",
            "runtime_effect": "none",
            "work_item_id": str(work_item.get("work_item_id") or ""),
            "role": role,
            "raw_work_item_process_stage": sorted(raw_work_item_stages),
            "work_item_process_stage": sorted(work_item_stages),
            "normalized_objects": normalized_objects,
            "proofs": proofs,
            "candidate_units": sorted({
                row["unit"] for row in proofs if row["eligible_if_published"]
            }),
            "eligible_candidate_units": sorted({
                row["unit"] for row in proofs if row["eligible_if_published"]
            }),
            "broad_recall_units": sorted({
                row["unit"] for row in proofs if not row["eligible_if_published"]
            }),
        }
