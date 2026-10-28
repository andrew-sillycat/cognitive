#!/usr/bin/env python3
"""SQLite-backed GraphRAG query projection for governed routing knowledge.

The JSON files under ``runtime/data/knowledge`` and ``runtime/data/ontology``
remain authoritative.  This module builds a disposable SQLite projection with
three responsibilities:

* typed node/edge traversal for exact graph recall;
* FTS5 trigram retrieval over responsibility evidence and source text;
* query receipts that make every returned candidate attributable.

Vector retrieval is advertised only when an actual vector extension and an
embedding provider are configured.  Lexical similarity is never mislabeled as
vector search.
"""

from __future__ import annotations

import hashlib
import json
import os
import re
import sqlite3
import tempfile
from collections import defaultdict
from pathlib import Path
from typing import Any, Iterable

from embedding_client import (
    EmbeddingError,
    OpenAIEmbeddingClient,
    resolve_embedding_settings,
)
from ontology_contracts import compile_ontology_contracts, contract_receipt
from runtime_validity import is_runtime_valid, runtime_projection
from responsibility_semantics import semantic_projection
from responsibility_knowledge import (
    RESPONSIBILITY_KNOWLEDGE_FILE,
    load_authority_unit_views,
    load_responsibility_views,
)
from ladybug_graph_projection import LadybugGraphProjection


KNOWLEDGE_FILES = (
    "01-组织实体.json",
    "02-组织关系.json",
    "03-概念词表.json",
    RESPONSIBILITY_KNOWLEDGE_FILE,
    "06-业务路由规则.json",
    "07-系统路由约束.json",
    "09-裁决知识卡.json",
    "10-拟文规则.json",
)
ONTOLOGY_FILES = (
    "01-拟办事项.json",
    "02-意图路由体系.json",
    "03-组织与主体关系.json",
    "04-职责与证据.json",
    "05-行动声明.json",
)
SCHEMA_FILES = (
    "01-阶段契约.json",
    "02-运行结果不变式.json",
)
SCHEMA_VERSION = "futian-graphrag-index/1.9"


def _normalized_fact_text(value: Any) -> str:
    """保留中英文和数字，供事实片段做确定性同文匹配。"""
    return "".join(re.findall(r"[\u4e00-\u9fffA-Za-z0-9]+", str(value or "")))


def _condition_concept_ids(
    conditions: Iterable[dict[str, Any]],
    semantic_key: str,
) -> set[str]:
    values: set[str] = set()
    for condition in conditions:
        if not isinstance(condition, dict):
            continue
        for key, configured in condition.items():
            if semantic_key not in str(key):
                continue
            values.update(str(value) for value in configured or [] if str(value))
    return values


def _matched_fact_terms(
    terms: Iterable[str],
    evidence_text: str,
    *,
    minimum_chars: int = 4,
) -> list[str]:
    """返回职责证据中逐字出现的显著事实片段。

    这里只做文本同一性检查，不维护业务同义词，也不从案例答案反推单位。
    小于四个字符的对象过于宽泛，不能把检索命中升级为责任闭合。
    """
    normalized_evidence = _normalized_fact_text(evidence_text)
    matched: list[str] = []
    for term in terms:
        normalized = _normalized_fact_text(term)
        if len(normalized) < minimum_chars:
            continue
        if normalized in normalized_evidence:
            matched.append(str(term))
    return list(dict.fromkeys(matched))


def _read_json(path: Path) -> dict[str, Any]:
    return json.loads(path.read_text(encoding="utf-8"))


def _json(value: Any) -> str:
    return json.dumps(value, ensure_ascii=False, sort_keys=True, separators=(",", ":"))


def _authority_semantic_bindings(unit: dict[str, Any]) -> list[dict[str, str]]:
    bindings: list[dict[str, str]] = []
    fields = (
        ("业务对象", "business_object", "对象ID"),
        ("交付成果", "deliverable", "概念ID"),
        ("作用范围", "scope", "概念ID"),
        ("职责活动", "activity", "概念ID"),
    )
    # ``业务对象`` is the production contract field. ``对象绑定`` remains a
    # read-only migration alias for early shadow fixtures and is never emitted
    # by the release compiler.
    for field, binding_type, id_field in fields:
        raw_bindings = unit.get(field)
        if field == "业务对象" and raw_bindings is None:
            raw_bindings = unit.get("对象绑定")
        raw_bindings = raw_bindings or []
        if not isinstance(raw_bindings, list):
            continue
        for raw in raw_bindings:
            if not isinstance(raw, dict):
                continue
            concept_id = str(
                raw.get(id_field)
                or raw.get("对象ID")
                or raw.get("概念ID")
                or ""
            ).strip()
            surface = str(raw.get("原文词面") or raw.get("对象词面") or "").strip()
            if concept_id or surface:
                bindings.append({
                    "绑定类型": binding_type,
                    "概念ID": concept_id,
                    "原文词面": surface,
                })
    object_ids = unit.get("对象ID") or unit.get("对象IDs") or []
    if isinstance(object_ids, str):
        object_ids = [object_ids]
    surfaces = unit.get("对象词面") or []
    if isinstance(surfaces, str):
        surfaces = [surfaces]
    for object_id, surface in zip(object_ids, surfaces):
        item = {
            "绑定类型": "business_object",
            "概念ID": str(object_id or "").strip(),
            "原文词面": str(surface or "").strip(),
        }
        if item["概念ID"] or item["原文词面"]:
            bindings.append(item)
    if not bindings:
        bindings.extend(
            {
                "绑定类型": "business_object",
                "概念ID": "",
                "原文词面": str(value).strip(),
            }
            for value in surfaces
            if str(value).strip()
        )
    seen: set[tuple[str, str, str]] = set()
    result: list[dict[str, str]] = []
    for item in bindings:
        key = (item["绑定类型"], item["概念ID"], item["原文词面"])
        if key not in seen:
            seen.add(key)
            result.append(item)
    return result


def _authority_object_bindings(unit: dict[str, Any]) -> list[dict[str, str]]:
    """Compatibility projection used by older callers and tests."""

    return [
        {"对象ID": row["概念ID"], "原文词面": row["原文词面"]}
        for row in _authority_semantic_bindings(unit)
        if row["绑定类型"] == "business_object"
    ]


def _authority_quote(unit: dict[str, Any]) -> str:
    evidence = unit.get("证据") or {}
    if isinstance(evidence, dict):
        return str(
            evidence.get("原文片段")
            or evidence.get("证据片段")
            or evidence.get("quote")
            or ""
        ).strip()
    return str(unit.get("证据片段") or "").strip()


def _work_item_text_values(work_item: dict[str, Any], fields: Iterable[str]) -> list[str]:
    values: list[str] = []
    for field in fields:
        raw = work_item.get(field) or []
        if isinstance(raw, (str, int, float)):
            raw = [raw]
        for item in raw:
            if isinstance(item, dict):
                for key in ("text", "name", "value", "type"):
                    value = str(item.get(key) or "").strip()
                    if value:
                        values.append(value)
            else:
                value = str(item or "").strip()
                if value:
                    values.append(value)
    return list(dict.fromkeys(values))


def _source_files(data_root: Path) -> list[Path]:
    return [
        *(data_root / "knowledge" / name for name in KNOWLEDGE_FILES),
        *(data_root / "ontology" / name for name in ONTOLOGY_FILES),
        *(data_root / "schema" / name for name in SCHEMA_FILES),
    ]


def source_fingerprint(data_root: Path) -> str:
    digest = hashlib.sha256()
    for path in _source_files(data_root):
        if not path.is_file():
            raise FileNotFoundError(f"GraphRAG权威源不存在: {path}")
        # The published package maps source/schema to package/schemas. Keep
        # that packaging rename out of the semantic source fingerprint.
        logical_path = path.relative_to(data_root).as_posix()
        if logical_path.startswith("schemas/"):
            schema_prefix = "schema" + "/"
            logical_path = schema_prefix + logical_path[len("schemas/"):]
        digest.update(logical_path.encode("utf-8"))
        digest.update(b"\0")
        digest.update(path.read_bytes())
        digest.update(b"\0")
    return digest.hexdigest()


def _flatten_concepts(row: dict[str, Any]) -> Iterable[tuple[str, str]]:
    for concept_kind, values in (row.get("命中概念") or {}).items():
        for concept_id in values or []:
            value = str(concept_id or "").strip()
            if value:
                yield str(concept_kind), value


def _edge_type(
    concept_kind: str,
    concept_id: str,
    concept_by_id: dict[str, dict[str, Any]],
    action_types: set[str],
) -> str:
    concept_type = str((concept_by_id.get(concept_id) or {}).get("概念类型") or concept_kind)
    return "ABOUT_ACTION" if concept_type in action_types else "ABOUT_SCOPE"


class GraphRAGStore:
    """Keep SQLite retrieval indexes and optionally project graph facts to LadybugDB."""

    def __init__(
        self,
        data_root: Path,
        db_path: Path | None = None,
        *,
        vector_config: dict[str, Any] | None = None,
        qualification_config: dict[str, Any] | None = None,
        embedding_client: Any | None = None,
        graph_backend: str = "sqlite",
        graph_db_path: Path | None = None,
    ) -> None:
        self.data_root = Path(data_root)
        self.db_path = Path(db_path or self.data_root / "index" / "runtime.db")
        self.graph_backend = str(graph_backend or "sqlite").strip().lower()
        if self.graph_backend not in {"sqlite", "ladybug"}:
            raise ValueError("graph_backend must be 'sqlite' or 'ladybug'")
        self.graph_db_path = Path(
            graph_db_path
            or self.db_path.parent / "runtime.lbdb"
        )
        self.ladybug = (
            LadybugGraphProjection(self.graph_db_path)
            if self.graph_backend == "ladybug"
            else None
        )
        self.vector_config = dict(vector_config or {})
        self.qualification_config = dict(qualification_config or {})
        self.embedding_client = embedding_client
        self._query_vector_cache: dict[str, list[float]] = {}
        ontology_documents = {
            name: _read_json(self.data_root / "ontology" / name)
            for name in ONTOLOGY_FILES
        }
        schema_documents = {
            name: _read_json(self.data_root / "schema" / name)
            for name in SCHEMA_FILES
        }
        ontology_bundle = compile_ontology_contracts(
            ontology_documents,
            schema_documents,
        )
        self.retrieval_contract = ontology_bundle["contracts"]["retrieval"]
        retrieval_metadata = self.retrieval_contract["contract"]
        self.action_concept_types = set(
            retrieval_metadata["动作概念类型"]
        )
        self.scope_concept_types = set(
            retrieval_metadata["范围概念类型"]
        )
        responsibility_ontology = ontology_documents["04-职责与证据.json"]
        authority_contract = responsibility_ontology.get("权责单元契约") or {}
        self.object_normalization_policy = dict(
            authority_contract.get("对象归一策略") or {}
        )
        self.authority_jurisdiction_policy = dict(
            authority_contract.get("辖域边界策略") or {}
        )
        self.authority_stages = set(
            str(value).strip()
            for value in authority_contract.get("程序阶段") or []
            if str(value).strip()
        )
        stage_strategy = authority_contract.get("程序阶段策略") or {}
        authority_stage_map = {
            str(key).strip(): str(value).strip()
            for key, value in (stage_strategy.get("权责阶段映射") or {}).items()
            if str(key).strip() and str(value).strip()
        }
        self.work_item_stage_map = {
            str(key).strip(): [mapped for mapped in (
                authority_stage_map.get(str(value).strip(), str(value).strip())
                for value in values or []
                if str(value).strip()
            ) if mapped]
            for key, values in (stage_strategy.get("WorkItem阶段映射") or {}).items()
            if str(key).strip()
        }
        role_mapping = retrieval_metadata["权限性质角色映射"]
        self.relations_by_role = {
            role: sorted(
                relation
                for relation, roles in role_mapping.items()
                if role in (roles or [])
            )
            for role in ("主办", "协办")
        }

    def _vector_profile_fingerprint(self) -> str:
        index_keys = {
            "enabled",
            "engine",
            "model",
            "dimensions",
            "request_dimensions",
            "distance_metric",
            "max_input_chars",
            "base_url_env",
            "api_key_env",
            "model_env",
            "base_url",
        }
        profile = {
            key: value
            for key, value in self.vector_config.items()
            if key in index_keys
        }
        if self.vector_config.get("enabled"):
            try:
                settings = resolve_embedding_settings(self.vector_config)
                profile["resolved_endpoint"] = settings["base_url"]
                profile["resolved_model"] = settings["model"]
                profile["credentials_available"] = True
            except (EmbeddingError, RuntimeError) as exc:
                profile["runtime_configuration"] = str(exc)
                profile["credentials_available"] = False
        return hashlib.sha256(_json(profile).encode("utf-8")).hexdigest()

    def ensure(self) -> dict[str, Any]:
        expected = source_fingerprint(self.data_root)
        if self.db_path.is_file():
            try:
                with sqlite3.connect(self.db_path) as connection:
                    metadata = dict(connection.execute("SELECT key, value FROM metadata"))
                if (
                    metadata.get("schema_version") == SCHEMA_VERSION
                    and metadata.get("source_fingerprint") == expected
                    and metadata.get("vector_profile_fingerprint")
                    == self._vector_profile_fingerprint()
                ):
                    if self.ladybug is not None:
                        self.ladybug.ensure(self.db_path, expected)
                    return self.status(rebuilt=False)
            except (sqlite3.Error, OSError):
                pass
        self.build(expected_fingerprint=expected)
        return self.status(rebuilt=True)

    def build(self, *, expected_fingerprint: str | None = None) -> None:
        fingerprint = expected_fingerprint or source_fingerprint(self.data_root)
        knowledge = self.data_root / "knowledge"
        organizations = _read_json(knowledge / "01-组织实体.json")
        organization_relations = _read_json(knowledge / "02-组织关系.json")
        concepts = _read_json(knowledge / "03-概念词表.json")
        _, sources, responsibilities = load_responsibility_views(
            knowledge / RESPONSIBILITY_KNOWLEDGE_FILE
        )
        _, authority_units = load_authority_unit_views(
            knowledge / RESPONSIBILITY_KNOWLEDGE_FILE
        )
        retrieval_metadata = self.retrieval_contract["contract"]
        hierarchy = retrieval_metadata["行政层级体系"]
        action_types = set(retrieval_metadata["动作概念类型"])
        concept_by_id = {
            str(row.get("概念ID") or ""): row
            for row in concepts.get("concepts") or []
        }
        referenced_source_ids = {
            str(row.get("原文ID") or "").strip()
            for row in responsibilities.get("records") or []
            if str(row.get("原文ID") or "").strip()
        }

        self.db_path.parent.mkdir(parents=True, exist_ok=True)
        fd, temporary_name = tempfile.mkstemp(
            prefix="runtime-graphrag-", suffix=".db", dir=self.db_path.parent
        )
        os.close(fd)
        temporary = Path(temporary_name)
        try:
            with sqlite3.connect(temporary) as connection:
                self._create_schema(connection)
                vector_documents: list[dict[str, Any]] = []
                connection.executemany(
                    "INSERT INTO metadata(key, value) VALUES (?, ?)",
                    [
                        ("schema_version", SCHEMA_VERSION),
                        ("source_fingerprint", fingerprint),
                        ("fts_engine", "sqlite-fts5-trigram"),
                        ("vector_engine", "disabled"),
                        ("vector_reason", "vector_build_not_started"),
                        ("vector_profile_fingerprint", self._vector_profile_fingerprint()),
                        ("vector_model", str(self.vector_config.get("model") or "")),
                        ("vector_dimensions", "0"),
                        ("vector_document_count", "0"),
                        ("vector_embedding_calls", "0"),
                        ("vector_embedding_input_tokens", "0"),
                    ],
                )
                organization_by_short = {
                    str(row.get("单位简称") or "").strip(): row
                    for row in organizations.get("组织实体", {}).get("records") or []
                    if str(row.get("单位简称") or "").strip()
                }
                node_ids: set[str] = set()
                for row in organizations.get("组织实体", {}).get("records") or []:
                    node_id = str(row.get("组织ID") or "").strip()
                    if not node_id:
                        continue
                    node_ids.add(node_id)
                    connection.execute(
                        "INSERT OR REPLACE INTO nodes VALUES (?, ?, ?, ?, ?, ?)",
                        (
                            node_id,
                            (
                                "CollectiveActor"
                                if row.get("本体类型") == "集合主体"
                                else "Organization"
                            ),
                            str(row.get("单位简称") or ""),
                            str(row.get("知识状态") or "candidate"),
                            str(organizations.get("revision") or ""),
                            str(row.get("来源锚点") or ""),
                        ),
                    )
                level_nodes = {
                    str(row.get("id") or ""): row
                    for row in hierarchy.get("levels") or []
                    if str(row.get("id") or "").strip()
                }
                level_by_name = {
                    str(row.get("名称") or ""): level_id
                    for level_id, row in level_nodes.items()
                    if str(row.get("名称") or "").strip()
                }
                for level_id, row in level_nodes.items():
                    node_id = f"level:{level_id}"
                    node_ids.add(node_id)
                    connection.execute(
                        "INSERT OR REPLACE INTO nodes VALUES (?, ?, ?, ?, ?, ?)",
                        (
                            node_id,
                            "AdministrativeLevel",
                            str(row.get("名称") or level_id),
                            "approved",
                            str(hierarchy.get("schema_version") or ""),
                            "runtime/data/ontology/03-组织与主体关系.json#行政层级体系",
                        ),
                    )
                for row in (organizations.get("行政层级数据") or {}).get("行政主体") or []:
                    node_id = str(row.get("组织ID") or "").strip()
                    if not node_id:
                        continue
                    node_ids.add(node_id)
                    connection.execute(
                        "INSERT OR REPLACE INTO nodes VALUES (?, ?, ?, ?, ?, ?)",
                        (
                            node_id,
                            "AdministrativeAuthority",
                            str(row.get("单位简称") or ""),
                            str(row.get("知识状态") or "approved"),
                            str(organizations.get("revision") or ""),
                            str(row.get("来源锚点") or ""),
                        ),
                    )
                    level_id = level_by_name.get(str(row.get("行政层级") or ""))
                    if level_id:
                        connection.execute(
                            "INSERT INTO edges(source_id, relation, target_id, status, boundary, evidence_ref) VALUES (?, ?, ?, ?, ?, ?)",
                            (
                                node_id,
                                "HAS_ADMINISTRATIVE_LEVEL",
                                f"level:{level_id}",
                                str(row.get("知识状态") or "approved"),
                                "行政主体层级身份事实",
                                "runtime/data/ontology/03-组织与主体关系.json#行政层级体系",
                            ),
                        )
                for row in organizations.get("组织实体", {}).get("records") or []:
                    node_id = str(row.get("组织ID") or "").strip()
                    level_id = level_by_name.get(str(row.get("行政层级") or ""))
                    if node_id and level_id:
                        connection.execute(
                            "INSERT INTO edges(source_id, relation, target_id, status, boundary, evidence_ref) VALUES (?, ?, ?, ?, ?, ?)",
                            (
                                node_id,
                                "HAS_ADMINISTRATIVE_LEVEL",
                                f"level:{level_id}",
                                str(row.get("知识状态") or "candidate"),
                                "组织实体唯一行政层级身份事实",
                                str(row.get("来源锚点") or ""),
                            ),
                        )
                for row in concepts.get("concepts") or []:
                    node_id = str(row.get("概念ID") or "").strip()
                    if not node_id:
                        continue
                    connection.execute(
                        "INSERT OR REPLACE INTO nodes VALUES (?, ?, ?, ?, ?, ?)",
                        (
                            node_id,
                            "Concept",
                            str(row.get("名称") or ""),
                            "approved",
                            str(concepts.get("revision") or ""),
                            str(row.get("锚点") or ""),
                        ),
                    )
                for row in concepts.get("对象概念") or []:
                    if not isinstance(row, dict) or row.get("状态") != "已发布":
                        continue
                    node_id = str(row.get("概念ID") or "").strip()
                    if not node_id:
                        continue
                    node_ids.add(node_id)
                    connection.execute(
                        "INSERT OR REPLACE INTO nodes VALUES (?, ?, ?, ?, ?, ?)",
                        (
                            node_id,
                            "BusinessObject",
                            str(row.get("名称") or ""),
                            "有效",
                            str(concepts.get("revision") or ""),
                            str(row.get("锚点") or ""),
                        ),
                    )
                    connection.execute(
                        "INSERT OR REPLACE INTO object_concepts VALUES (?, ?, ?, ?, ?)",
                        (
                            node_id,
                            str(row.get("名称") or ""),
                            _json(row.get("词面") or []),
                            str(row.get("推理用途") or "仅召回"),
                            "已发布",
                        ),
                    )
                for row in concepts.get("概念关系") or []:
                    if not isinstance(row, dict) or row.get("状态") != "已发布":
                        continue
                    source_id = str(row.get("子概念") or "").strip()
                    target_id = str(row.get("父概念") or "").strip()
                    relation = str(row.get("关系") or "").strip()
                    if not source_id or not target_id or not relation:
                        continue
                    connection.execute(
                        "INSERT INTO edges(source_id, relation, target_id, status, boundary, evidence_ref) VALUES (?, ?, ?, ?, ?, ?)",
                        (
                            source_id,
                            relation,
                            target_id,
                            "有效",
                            str(row.get("边界") or ""),
                            str(row.get("关系ID") or ""),
                        ),
                    )
                for row in responsibilities.get("records") or []:
                    if not is_runtime_valid(row):
                        continue
                    row = runtime_projection(row)
                    semantic = semantic_projection(row)
                    relation_text = "、".join(semantic["权限性质"]) or semantic["能力用途"]
                    responsibility_id = str(row.get("职责ID") or "").strip()
                    unit = str(row.get("单位简称") or "").strip()
                    if not responsibility_id:
                        continue
                    boundary = "\n".join([
                        *(str(value) for value in row.get("适用条件") or []),
                        *(str(value) for value in row.get("业务适用条件") or []),
                        *(str(value) for value in row.get("不适用条件") or []),
                    ])
                    connection.execute(
                        "INSERT OR REPLACE INTO nodes VALUES (?, ?, ?, ?, ?, ?)",
                        (
                            responsibility_id,
                            "ResponsibilityEvidence",
                            str(row.get("职责原文") or ""),
                            "有效",
                            str(responsibilities.get("revision") or ""),
                            str(row.get("锚点") or ""),
                        ),
                    )
                    connection.execute(
                        """INSERT INTO responsibilities(
                               id, unit, text, relation, roles, enabled,
                               applicable, inapplicable, source_id, anchor
                           ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)""",
                        (
                            responsibility_id,
                            unit,
                            str(row.get("职责原文") or ""),
                            relation_text,
                            _json(row.get("可承担角色") or []),
                            1,
                            _json([
                                *(row.get("适用条件") or []),
                                *(row.get("业务适用条件") or []),
                            ]),
                            _json(row.get("不适用条件") or []),
                            str(row.get("原文ID") or ""),
                            str(row.get("锚点") or ""),
                        ),
                    )
                    connection.execute(
                        "INSERT INTO responsibilities_fts(resp_id, unit, text, boundary) VALUES (?, ?, ?, ?)",
                        (responsibility_id, unit, str(row.get("职责原文") or ""), boundary),
                    )
                    vector_documents.append({
                        "document_id": f"resp:{responsibility_id}",
                        "kind": "responsibility",
                        "record_id": responsibility_id,
                        "unit": unit,
                        "text": "\n".join(
                            value for value in (
                                str(row.get("职责原文") or "").strip(),
                                boundary.strip(),
                            ) if value
                        ),
                        "roles": _json(row.get("可承担角色") or []),
                        "status": "有效",
                        "anchor": str(row.get("锚点") or ""),
                    })
                    org_id = f"org:{unit}"
                    connection.execute(
                        "INSERT INTO edges(source_id, relation, target_id, status, boundary, evidence_ref) VALUES (?, ?, ?, ?, ?, ?)",
                        (
                            org_id,
                            "HAS_RESPONSIBILITY",
                            responsibility_id,
                            "有效",
                            boundary,
                            str(row.get("锚点") or ""),
                        ),
                    )
                    for concept_kind, concept_id in _flatten_concepts(row):
                        connection.execute(
                            "INSERT INTO edges(source_id, relation, target_id, status, boundary, evidence_ref) VALUES (?, ?, ?, ?, ?, ?)",
                            (
                                responsibility_id,
                                _edge_type(concept_kind, concept_id, concept_by_id, action_types),
                                concept_id,
                                "有效",
                                boundary,
                                str(row.get("锚点") or ""),
                            ),
                        )
                for row in authority_units.get("records") or []:
                    if not isinstance(row, dict):
                        continue
                    authority_id = str(row.get("权责ID") or "").strip()
                    unit = str(row.get("组织") or row.get("单位简称") or "").strip()
                    if not authority_id or not unit:
                        continue
                    bindings = _authority_semantic_bindings(row)
                    stages = [
                        str(value).strip()
                        for value in row.get("程序阶段") or []
                        if str(value).strip()
                    ]
                    quote = _authority_quote(row)
                    source_id = str(row.get("原文ID") or "").strip()
                    connection.execute(
                        "INSERT OR REPLACE INTO authority_units("
                        "id, unit, authority, stages, jurisdiction, exclusions, "
                        "evidence_quote, source_id, anchor, enabled, status) "
                        "VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
                        (
                            authority_id,
                            unit,
                            str(row.get("权责性质") or ""),
                            _json(stages),
                            _json(row.get("辖域") or []),
                            _json(row.get("排除边界") or []),
                            quote,
                            source_id,
                            str(row.get("证据位置") or row.get("锚点") or ""),
                            1,
                            "有效",
                        ),
                    )
                    connection.execute(
                        "INSERT OR REPLACE INTO nodes VALUES (?, ?, ?, ?, ?, ?)",
                        (
                            authority_id,
                            "AuthorityUnit",
                            str(row.get("证据片段") or quote),
                            "有效",
                            str(authority_units.get("revision") or ""),
                            str(row.get("证据位置") or row.get("锚点") or ""),
                        ),
                    )
                    connection.execute(
                        "INSERT INTO edges(source_id, relation, target_id, status, boundary, evidence_ref) VALUES (?, ?, ?, ?, ?, ?)",
                        (
                            f"org:{unit}",
                            "HAS_AUTHORITY_UNIT",
                            authority_id,
                            "有效",
                            "已发布权责单元",
                            str(row.get("证据位置") or row.get("锚点") or ""),
                        ),
                    )
                    if source_id:
                        connection.execute(
                            "INSERT INTO edges(source_id, relation, target_id, status, boundary, evidence_ref) VALUES (?, ?, ?, ?, ?, ?)",
                            (
                                authority_id,
                                "SUPPORTED_BY",
                                source_id,
                                "有效",
                                "父职责原文证据",
                                str(row.get("证据位置") or row.get("锚点") or ""),
                            ),
                        )
                    for binding in bindings:
                        binding_type = binding["绑定类型"]
                        object_id = binding["概念ID"]
                        surface = binding["原文词面"]
                        connection.execute(
                            "INSERT OR IGNORE INTO authority_unit_objects("
                            "unit_id, binding_type, object_id, surface) VALUES (?, ?, ?, ?)",
                            (authority_id, binding_type, object_id, surface),
                        )
                        if object_id and binding_type == "business_object":
                            connection.execute(
                                "INSERT OR IGNORE INTO edges(source_id, relation, target_id, status, boundary, evidence_ref) VALUES (?, ?, ?, ?, ?, ?)",
                                (
                                    authority_id,
                                    "APPLIES_TO_OBJECT",
                                    object_id,
                                    "有效",
                                    "权责单元业务对象",
                                    str(row.get("证据位置") or row.get("锚点") or ""),
                                ),
                            )
                for row in sources.get("records") or []:
                    source_id = str(row.get("原文ID") or "").strip()
                    if not source_id:
                        continue
                    connection.execute(
                        "INSERT OR REPLACE INTO nodes VALUES (?, ?, ?, ?, ?, ?)",
                        (
                            source_id,
                            "SourceEvidence",
                            str(row.get("单位简称") or ""),
                            "有效",
                            str(sources.get("revision") or ""),
                            str(row.get("锚点") or ""),
                        ),
                    )
                    connection.execute(
                        """INSERT INTO source_chunks(
                               id, unit, section, text, anchor
                           ) VALUES (?, ?, ?, ?, ?)""",
                        (
                            source_id,
                            str(row.get("单位简称") or ""),
                            str(row.get("科室") or ""),
                            str(row.get("原文") or ""),
                            str(row.get("锚点") or ""),
                        ),
                    )
                    connection.execute(
                        "INSERT INTO source_chunks_fts(source_id, unit, text) VALUES (?, ?, ?)",
                        (source_id, str(row.get("单位简称") or ""), str(row.get("原文") or "")),
                    )
                    if source_id not in referenced_source_ids:
                        vector_documents.append({
                            "document_id": f"source:{source_id}",
                            "kind": "source",
                            "record_id": source_id,
                            "unit": str(row.get("单位简称") or ""),
                            "text": "\n".join(
                                value for value in (
                                    str(row.get("科室") or "").strip(),
                                    str(row.get("原文") or "").strip(),
                                ) if value
                            ),
                            "roles": "[]",
                            "status": "raw_source",
                            "anchor": str(row.get("锚点") or ""),
                        })
                for row in organization_relations.get("组织关系", {}).get("records") or []:
                    source = str(row.get("from_org") or "").strip()
                    target = str(row.get("to_org") or "").strip()
                    relation = str(row.get("relation_type") or "").strip()
                    if not source or not target or not relation:
                        continue
                    source_id = str(row.get("from_org_id") or "").strip()
                    target_id = str(row.get("to_org_id") or "").strip()
                    if not source_id:
                        source_id = (
                            str(organization_by_short[source].get("组织ID") or "")
                            if source in organization_by_short
                            else f"external:{source}"
                        )
                    if not target_id:
                        target_id = (
                            str(organization_by_short[target].get("组织ID") or "")
                            if target in organization_by_short
                            else f"external:{target}"
                        )
                    if source_id not in node_ids:
                        node_ids.add(source_id)
                        connection.execute(
                            "INSERT OR REPLACE INTO nodes VALUES (?, ?, ?, ?, ?, ?)",
                            (
                                source_id,
                                "ExternalOrganization",
                                source,
                                str(row.get("knowledge_status") or "candidate"),
                                str(organization_relations.get("revision") or ""),
                                str(row.get("evidence_ref") or ""),
                            ),
                        )
                    if target_id not in node_ids:
                        node_ids.add(target_id)
                        connection.execute(
                            "INSERT OR REPLACE INTO nodes VALUES (?, ?, ?, ?, ?, ?)",
                            (
                                target_id,
                                "ExternalOrganization",
                                target,
                                str(row.get("knowledge_status") or "candidate"),
                                str(organization_relations.get("revision") or ""),
                                str(row.get("evidence_ref") or ""),
                            ),
                        )
                    from_level = str(row.get("from_level") or "").strip()
                    to_level = str(row.get("to_level") or "").strip()
                    if from_level and source_id in node_ids:
                        source_row = organization_by_short.get(source)
                        source_type = "Organization" if source_row else "ExternalOrganization"
                        if source_id.startswith("authority:"):
                            source_type = "AdministrativeAuthority"
                        if source_type == "ExternalOrganization":
                            level_id = level_by_name.get(from_level)
                            if level_id:
                                connection.execute(
                                    "INSERT INTO edges(source_id, relation, target_id, status, boundary, evidence_ref) VALUES (?, ?, ?, ?, ?, ?)",
                                    (source_id, "HAS_ADMINISTRATIVE_LEVEL", f"level:{level_id}", str(row.get("knowledge_status") or "candidate"), "外部主体相对层级身份事实", f"{row.get('evidence_ref') or ''}#level"),
                                )
                    if target_id in node_ids and target_id.startswith("external:") and to_level:
                        level_id = level_by_name.get(to_level)
                        if level_id:
                            connection.execute(
                                "INSERT INTO edges(source_id, relation, target_id, status, boundary, evidence_ref) VALUES (?, ?, ?, ?, ?, ?)",
                                (target_id, "HAS_ADMINISTRATIVE_LEVEL", f"level:{level_id}", str(row.get("knowledge_status") or "candidate"), "外部主体相对层级身份事实", f"{row.get('evidence_ref') or ''}#level"),
                            )
                    connection.execute(
                        "INSERT INTO edges(source_id, relation, target_id, status, boundary, evidence_ref) VALUES (?, ?, ?, ?, ?, ?)",
                        (
                            source_id,
                            relation,
                            target_id,
                            str(row.get("knowledge_status") or "candidate"),
                            str(row.get("boundary") or ""),
                            str(row.get("evidence_ref") or ""),
                        ),
                    )
                dangling = connection.execute(
                    """SELECT count(*) FROM edges e
                       LEFT JOIN nodes s ON s.id=e.source_id
                       LEFT JOIN nodes t ON t.id=e.target_id
                       WHERE s.id IS NULL OR t.id IS NULL"""
                ).fetchone()[0]
                if dangling:
                    raise ValueError(f"GraphRAG 索引存在悬空边: {dangling}")
                self._build_vector_index(connection, vector_documents)
                connection.commit()
            os.replace(temporary, self.db_path)
            if self.ladybug is not None:
                self.ladybug.build_from_sqlite(self.db_path, fingerprint)
        finally:
            if temporary.exists():
                temporary.unlink()

    @staticmethod
    def _create_schema(connection: sqlite3.Connection) -> None:
        connection.executescript(
            """
            PRAGMA foreign_keys = OFF;
            CREATE TABLE metadata(key TEXT PRIMARY KEY, value TEXT NOT NULL);
            CREATE TABLE nodes(
                id TEXT PRIMARY KEY,
                type TEXT NOT NULL,
                label TEXT NOT NULL,
                status TEXT NOT NULL,
                version TEXT NOT NULL,
                anchor TEXT NOT NULL
            );
            CREATE TABLE edges(
                source_id TEXT NOT NULL,
                relation TEXT NOT NULL,
                target_id TEXT NOT NULL,
                status TEXT NOT NULL,
                boundary TEXT NOT NULL,
                evidence_ref TEXT NOT NULL,
                UNIQUE(source_id, relation, target_id, evidence_ref)
            );
            CREATE INDEX edge_source_idx ON edges(source_id, relation, status);
            CREATE INDEX edge_target_idx ON edges(target_id, relation, status);
            CREATE TABLE responsibilities(
                id TEXT PRIMARY KEY,
                unit TEXT NOT NULL,
                text TEXT NOT NULL,
                relation TEXT NOT NULL,
                roles TEXT NOT NULL,
                enabled INTEGER NOT NULL CHECK(enabled IN (0, 1)),
                applicable TEXT NOT NULL,
                inapplicable TEXT NOT NULL,
                source_id TEXT NOT NULL,
                anchor TEXT NOT NULL
            );
            CREATE INDEX responsibility_unit_idx ON responsibilities(unit, enabled);
            CREATE TABLE authority_units(
                id TEXT PRIMARY KEY,
                unit TEXT NOT NULL,
                authority TEXT NOT NULL,
                stages TEXT NOT NULL,
                jurisdiction TEXT NOT NULL,
                exclusions TEXT NOT NULL,
                evidence_quote TEXT NOT NULL,
                source_id TEXT NOT NULL,
                anchor TEXT NOT NULL,
                enabled INTEGER NOT NULL CHECK(enabled IN (0, 1)),
                status TEXT NOT NULL
            );
            CREATE INDEX authority_unit_unit_idx ON authority_units(unit, enabled);
            CREATE TABLE authority_unit_objects(
                unit_id TEXT NOT NULL,
                binding_type TEXT NOT NULL,
                object_id TEXT NOT NULL,
                surface TEXT NOT NULL,
                UNIQUE(unit_id, binding_type, object_id, surface)
            );
            CREATE INDEX authority_object_surface_idx
                ON authority_unit_objects(binding_type, surface, object_id);
            CREATE INDEX authority_object_id_idx
                ON authority_unit_objects(object_id, unit_id);
            CREATE TABLE object_concepts(
                id TEXT PRIMARY KEY,
                label TEXT NOT NULL,
                surfaces TEXT NOT NULL,
                reasoning_use TEXT NOT NULL,
                status TEXT NOT NULL
            );
            CREATE TABLE source_chunks(
                id TEXT PRIMARY KEY,
                unit TEXT NOT NULL,
                section TEXT NOT NULL,
                text TEXT NOT NULL,
                anchor TEXT NOT NULL
            );
            CREATE TABLE vector_documents(
                document_id TEXT PRIMARY KEY,
                kind TEXT NOT NULL,
                record_id TEXT NOT NULL,
                unit TEXT NOT NULL,
                text TEXT NOT NULL,
                roles TEXT NOT NULL,
                status TEXT NOT NULL,
                anchor TEXT NOT NULL
            );
            CREATE INDEX vector_document_kind_idx
                ON vector_documents(kind, unit, status);
            CREATE VIRTUAL TABLE responsibilities_fts USING fts5(
                resp_id UNINDEXED, unit, text, boundary, tokenize='trigram'
            );
            CREATE VIRTUAL TABLE source_chunks_fts USING fts5(
                source_id UNINDEXED, unit, text, tokenize='trigram'
            );
            """
        )

    @staticmethod
    def _set_metadata(connection: sqlite3.Connection, key: str, value: Any) -> None:
        connection.execute(
            "INSERT OR REPLACE INTO metadata(key, value) VALUES (?, ?)",
            (key, str(value)),
        )

    def _client(self) -> Any:
        if self.embedding_client is not None:
            return self.embedding_client
        self.embedding_client = OpenAIEmbeddingClient(self.vector_config)
        return self.embedding_client

    def _build_vector_index(
        self,
        connection: sqlite3.Connection,
        documents: list[dict[str, Any]],
    ) -> None:
        if not self.vector_config.get("enabled"):
            self._set_metadata(connection, "vector_reason", "runtime_config.vector.enabled=false")
            return
        try:
            import sqlite_vec
        except ImportError:
            self._set_metadata(connection, "vector_reason", "sqlite_vec_not_installed")
            return

        max_chars = max(256, int(self.vector_config.get("max_input_chars") or 4000))
        batch_size = max(1, int(self.vector_config.get("batch_size") or 16))
        prepared = [
            {**row, "text": str(row.get("text") or "")[:max_chars]}
            for row in documents
            if str(row.get("text") or "").strip()
        ]
        if not prepared:
            self._set_metadata(connection, "vector_reason", "no_vector_documents")
            return
        try:
            # Some Python builds expose sqlite3 but were compiled without
            # loadable-extension support.  In that environment vector search
            # is optional; keep the graph/FTS projection usable instead of
            # failing the whole routing run during index construction.
            if not hasattr(connection, "enable_load_extension") or not hasattr(
                connection, "load_extension"
            ):
                raise EmbeddingError("当前 Python sqlite3 不支持加载 sqlite-vec 扩展")
            client = self._client()
            first_batch = prepared[:batch_size]
            first_vectors = client.embed([row["text"] for row in first_batch])
            dimensions = len(first_vectors[0])
            configured_dimensions = int(self.vector_config.get("dimensions") or 0)
            if configured_dimensions and dimensions != configured_dimensions:
                raise EmbeddingError(
                    f"embedding 维度不匹配: expected={configured_dimensions}, actual={dimensions}"
                )
            connection.enable_load_extension(True)
            sqlite_vec.load(connection)
            connection.enable_load_extension(False)
            metric = str(self.vector_config.get("distance_metric") or "cosine")
            if metric not in {"cosine", "l2"}:
                raise EmbeddingError(f"不支持的向量距离: {metric}")
            connection.execute(
                "CREATE VIRTUAL TABLE vector_embeddings USING vec0("
                f"document_id text primary key, embedding float[{dimensions}] "
                f"distance_metric={metric})"
            )
            offset = 0
            for batch in (
                prepared[index : index + batch_size]
                for index in range(0, len(prepared), batch_size)
            ):
                vectors = (
                    first_vectors if offset == 0
                    else client.embed([row["text"] for row in batch])
                )
                if len(vectors) != len(batch):
                    raise EmbeddingError("embedding 批次结果数量不一致")
                connection.executemany(
                    "INSERT INTO vector_documents VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
                    [(
                        row["document_id"], row["kind"], row["record_id"],
                        row["unit"], row["text"], row["roles"], row["status"],
                        row["anchor"],
                    ) for row in batch],
                )
                connection.executemany(
                    "INSERT INTO vector_embeddings(document_id, embedding) VALUES (?, ?)",
                    [
                        (row["document_id"], sqlite_vec.serialize_float32(vector))
                        for row, vector in zip(batch, vectors, strict=True)
                    ],
                )
                offset += len(batch)
            self._set_metadata(connection, "vector_engine", f"sqlite-vec/{sqlite_vec.__version__ if hasattr(sqlite_vec, '__version__') else '0.1.9'}")
            self._set_metadata(connection, "vector_reason", "")
            self._set_metadata(connection, "vector_model", getattr(client, "model", self.vector_config.get("model") or ""))
            self._set_metadata(connection, "vector_dimensions", dimensions)
            self._set_metadata(connection, "vector_document_count", len(prepared))
            usage = dict(getattr(client, "usage", {}) or {})
            self._set_metadata(connection, "vector_embedding_calls", usage.get("calls") or 0)
            self._set_metadata(
                connection,
                "vector_embedding_input_tokens",
                usage.get("input_tokens") or 0,
            )
        except (EmbeddingError, RuntimeError, OSError, sqlite3.Error, ValueError) as exc:
            connection.execute("DROP TABLE IF EXISTS vector_embeddings")
            connection.execute("DELETE FROM vector_documents")
            self._set_metadata(
                connection,
                "vector_reason",
                f"{type(exc).__name__}: {str(exc)[:300]}",
            )

    def status(self, *, rebuilt: bool = False) -> dict[str, Any]:
        with sqlite3.connect(self.db_path) as connection:
            metadata = dict(connection.execute("SELECT key, value FROM metadata"))
            counts = {
                table: connection.execute(f"SELECT count(*) FROM {table}").fetchone()[0]
                for table in (
                    "nodes",
                    "edges",
                    "responsibilities",
                    "authority_units",
                    "authority_unit_objects",
                    "object_concepts",
                    "source_chunks",
                )
            }
        report = {
            "schema_version": metadata.get("schema_version"),
            "source_fingerprint": metadata.get("source_fingerprint"),
            "fts_engine": metadata.get("fts_engine"),
            "vector_engine": metadata.get("vector_engine"),
            "vector_reason": metadata.get("vector_reason"),
            "vector_model": metadata.get("vector_model"),
            "vector_dimensions": int(metadata.get("vector_dimensions") or 0),
            "vector_document_count": int(metadata.get("vector_document_count") or 0),
            "vector_embedding_calls": int(metadata.get("vector_embedding_calls") or 0),
            "vector_embedding_input_tokens": int(
                metadata.get("vector_embedding_input_tokens") or 0
            ),
            "db_path": str(self.db_path),
            "rebuilt": rebuilt,
            "counts": counts,
        }
        if self.ladybug is not None:
            report["graph_backend"] = "ladybug"
            report["graph_db_path"] = str(self.graph_db_path)
            report["graph"] = self.ladybug.status()
        else:
            report["graph_backend"] = "sqlite"
        return report

    def graph_recall(
        self,
        concept_ids: Iterable[str],
        *,
        role: str | None = None,
        limit: int = 24,
    ) -> list[dict[str, Any]]:
        concepts = sorted({str(value).strip() for value in concept_ids if str(value).strip()})
        if not concepts:
            return []
        if self.ladybug is not None:
            return self.ladybug.graph_recall(concepts, role, limit)
        placeholders = ",".join("?" for _ in concepts)
        role_name = "主办" if role == "lead" else "协办" if role == "co" else ""
        sql = f"""
            SELECT r.id, r.unit, r.text, r.relation, r.roles,
                   r.enabled, r.applicable, r.inapplicable,
                   r.anchor, e.relation, e.target_id
            FROM edges e
            JOIN responsibilities r ON r.id = e.source_id
            JOIN edges owner
              ON owner.target_id = r.id
             AND owner.relation = 'HAS_RESPONSIBILITY'
            WHERE e.target_id IN ({placeholders})
              AND e.relation IN ('ABOUT_ACTION', 'ABOUT_SCOPE')
              AND r.enabled = 1
            ORDER BY CASE e.relation WHEN 'ABOUT_ACTION' THEN 0 ELSE 1 END,
                     r.id
            LIMIT ?
        """
        by_responsibility: dict[str, dict[str, Any]] = {}
        with sqlite3.connect(self.db_path) as connection:
            connection.row_factory = sqlite3.Row
            for row in connection.execute(sql, [*concepts, max(1, int(limit))]):
                roles = json.loads(row["roles"] or "[]")
                if role_name and role_name not in roles:
                    continue
                item = by_responsibility.setdefault(row["id"], {
                    "responsibility_id": row["id"],
                    "unit": row["unit"],
                    "text": row["text"],
                    "responsibility_relation": row["relation"],
                    "roles": roles,
                    "是否有效": bool(row["enabled"]),
                    "applicable": json.loads(row["applicable"] or "[]"),
                    "inapplicable": json.loads(row["inapplicable"] or "[]"),
                    "anchor": row["anchor"],
                    "channel": "graph_exact",
                    "graph_paths": [],
                    "matched_action_concepts": [],
                    "matched_scope_concepts": [],
                })
                item["graph_paths"].append([
                    row["target_id"],
                    row["relation"],
                    row["id"],
                    "HAS_RESPONSIBILITY",
                    f"org:{row['unit']}",
                ])
                target_key = (
                    "matched_action_concepts"
                    if row["relation"] == "ABOUT_ACTION"
                    else "matched_scope_concepts"
                )
                item[target_key].append(row["target_id"])
        results = list(by_responsibility.values())
        for item in results:
            item["matched_action_concepts"] = sorted(set(item["matched_action_concepts"]))
            item["matched_scope_concepts"] = sorted(set(item["matched_scope_concepts"]))
            if item["matched_action_concepts"] and item["matched_scope_concepts"]:
                item["qualification"] = "action_scope_same_responsibility"
            elif item["matched_scope_concepts"]:
                item["qualification"] = "scope_only_partial"
            else:
                item["qualification"] = "action_only_partial"
        return results

    def compile_execution_requirements(
        self,
        work_item: dict[str, Any],
        *,
        role: str | None,
        concept_ids: Iterable[str],
    ) -> dict[str, Any]:
        """Compile a governed, role-specific query plan from extracted facts."""
        requirements: list[dict[str, Any]] = []

        def values(field: str, keys: tuple[str, ...]) -> list[str]:
            result: list[str] = []
            for row in work_item.get(field) or []:
                if not isinstance(row, dict):
                    continue
                result.extend(
                    str(row.get(key) or "").strip()
                    for key in keys
                    if str(row.get(key) or "").strip()
                )
            return list(dict.fromkeys(result))

        dimensions = (
            ("current_action", values("actions", ("text",))),
            ("business_object", values("objects", ("text", "type"))),
            ("requested_change", values("requested_change", ("text", "target", "change_type"))),
            ("deliverable", values("deliverables", ("text", "artifact_type"))),
            ("territory", [str(value) for value in work_item.get("jurisdiction") or []]),
        )
        for requirement_type, terms in dimensions:
            normalized = list(dict.fromkeys(value for value in terms if value))
            if normalized:
                requirements.append({
                    "type": requirement_type,
                    "terms": normalized,
                    "source": "work_item_fact",
                })
        constraints = work_item.get("constraints") or {}
        if isinstance(constraints, dict):
            for key, values_ in constraints.items():
                normalized = [str(value) for value in values_ or [] if str(value)]
                if normalized:
                    requirements.append({
                        "type": f"constraint:{key}",
                        "terms": normalized,
                        "source": "work_item_fact",
                    })
        role_name = "主办" if role == "lead" else "协办" if role == "co" else ""
        return {
            "work_item_id": str(work_item.get("work_item_id") or ""),
            "role_branch": role or "audit",
            "ontology_contract": contract_receipt(self.retrieval_contract),
            "requirements": requirements,
            "concept_ids": sorted({str(value) for value in concept_ids if str(value)}),
            "acceptable_responsibility_relations": (
                self.relations_by_role.get(role_name, []) if role_name else []
            ),
            "automatic_qualification": (
                "same responsibility must match current action and event, or current "
                "action and a verbatim business object/deliverable; independent E1 or "
                "governed-rule evidence also qualifies. Partial graph, source FTS and "
                "vector paths remain recall-only"
            ),
        }

    @staticmethod
    def _fts_query(terms: Iterable[str]) -> tuple[str, list[str]]:
        usable = sorted({
            str(value).strip()
            for value in terms
            if len(str(value).strip()) >= 3
        }, key=lambda value: (-len(value), value))
        # Trigram FTS does not segment Chinese compounds.  A model may extract
        # “城市第六立面” while the governed evidence contains “第六立面”.
        # Add deterministic four-character windows as recall-only query terms;
        # this is language mechanics, not a business synonym table.
        expanded = set(usable)
        for term in usable:
            if len(term) > 4:
                expanded.update(term[index : index + 4] for index in range(len(term) - 3))
        ordered = sorted(expanded, key=lambda value: (-len(value), value))
        return " OR ".join(
            f'"{term.replace(chr(34), chr(34) * 2)}"' for term in ordered
        ), usable

    def search_responsibilities(
        self,
        terms: Iterable[str],
        *,
        role: str | None = None,
        limit: int = 12,
    ) -> dict[str, Any]:
        query, usable = self._fts_query(terms)
        if not query:
            return {"query_terms": usable, "hits": [], "engine": "sqlite-fts5-trigram"}
        role_name = "主办" if role == "lead" else "协办" if role == "co" else ""
        hits: list[dict[str, Any]] = []
        with sqlite3.connect(self.db_path) as connection:
            connection.row_factory = sqlite3.Row
            rows = connection.execute(
                """SELECT f.resp_id, bm25(responsibilities_fts) AS rank,
                          r.unit, r.text, r.relation, r.roles,
                          r.enabled, r.applicable, r.inapplicable, r.anchor
                   FROM responsibilities_fts f
                   JOIN responsibilities r ON r.id = f.resp_id
                   WHERE responsibilities_fts MATCH ?
                     AND r.enabled = 1
                   ORDER BY rank
                   LIMIT ?""",
                (query, max(1, int(limit) * 2)),
            )
            for row in rows:
                roles = json.loads(row["roles"] or "[]")
                if role_name and role_name not in roles:
                    continue
                hits.append({
                    "responsibility_id": row["resp_id"],
                    "unit": row["unit"],
                    "text": row["text"],
                    "responsibility_relation": row["relation"],
                    "roles": roles,
                    "是否有效": bool(row["enabled"]),
                    "applicable": json.loads(row["applicable"] or "[]"),
                    "inapplicable": json.loads(row["inapplicable"] or "[]"),
                    "anchor": row["anchor"],
                    "channel": "responsibility_fts",
                    "rank": float(row["rank"]),
                    "retrieval_only": True,
                })
                if len(hits) >= limit:
                    break
        return {
            "query_terms": usable,
            "hits": hits,
            "engine": "sqlite-fts5-trigram",
        }

    def search_source_chunks(
        self,
        terms: Iterable[str],
        *,
        limit: int = 12,
    ) -> dict[str, Any]:
        """Recall authoritative raw duty passages without assigning a role.

        Source passages are evidence awaiting governance, not executable
        responsibility units.  They are therefore always retrieval-only even
        when the lexical match is unique.
        """
        query, usable = self._fts_query(terms)
        if not query:
            return {"query_terms": usable, "hits": [], "engine": "sqlite-fts5-trigram"}
        hits: list[dict[str, Any]] = []
        with sqlite3.connect(self.db_path) as connection:
            connection.row_factory = sqlite3.Row
            rows = connection.execute(
                """SELECT f.source_id, bm25(source_chunks_fts) AS rank,
                          s.unit, s.section, s.text, s.anchor
                   FROM source_chunks_fts f
                   JOIN source_chunks s ON s.id = f.source_id
                   WHERE source_chunks_fts MATCH ?
                   ORDER BY rank, s.unit, s.id
                   LIMIT ?""",
                (query, max(1, int(limit))),
            )
            for row in rows:
                hits.append({
                    "source_id": row["source_id"],
                    "unit": row["unit"],
                    "section": row["section"],
                    "text": row["text"],
                    "anchor": row["anchor"],
                    "channel": "source_fts",
                    "rank": float(row["rank"]),
                    "retrieval_only": True,
                    "governance_status": "raw_source_requires_role_qualification",
                })
        return {
            "query_terms": usable,
            "hits": hits,
            "engine": "sqlite-fts5-trigram",
        }

    def _query_embedding(self, text: str) -> list[float]:
        key = hashlib.sha256(text.encode("utf-8")).hexdigest()
        cached = self._query_vector_cache.get(key)
        if cached is not None:
            return cached
        vector = self._client().embed([text])[0]
        self._query_vector_cache[key] = vector
        return vector

    def search_vectors(
        self,
        query_text: str,
        *,
        role: str | None = None,
        limit: int = 12,
    ) -> dict[str, Any]:
        """Semantic recall over duties and source passages; never a role verdict."""
        text = str(query_text or "").strip()
        if not text:
            return {"status": "disabled", "reason": "empty_vector_query", "hits": []}
        with sqlite3.connect(self.db_path) as connection:
            metadata = dict(connection.execute("SELECT key, value FROM metadata"))
        engine = str(metadata.get("vector_engine") or "disabled")
        if not engine.startswith("sqlite-vec/"):
            return {
                "status": "disabled",
                "reason": str(metadata.get("vector_reason") or "vector_index_unavailable"),
                "engine": engine,
                "hits": [],
            }
        # The index may have been produced by a different interpreter.  Do
        # not turn an unavailable optional extension into a routing failure.
        with sqlite3.connect(self.db_path) as connection:
            if not hasattr(connection, "enable_load_extension") or not hasattr(
                connection, "load_extension"
            ):
                return {
                    "status": "disabled",
                    "reason": "当前 Python sqlite3 不支持加载 sqlite-vec 扩展",
                    "engine": engine,
                    "hits": [],
                }
        try:
            import sqlite_vec
            query_vector = self._query_embedding(text)
            expected = int(metadata.get("vector_dimensions") or 0)
            if expected and len(query_vector) != expected:
                raise EmbeddingError(
                    f"query embedding 维度不匹配: expected={expected}, actual={len(query_vector)}"
                )
            role_name = "主办" if role == "lead" else "协办" if role == "co" else ""
            fetch_limit = max(1, int(limit) * 4)
            with sqlite3.connect(self.db_path) as connection:
                connection.enable_load_extension(True)
                sqlite_vec.load(connection)
                connection.enable_load_extension(False)
                connection.row_factory = sqlite3.Row
                rows = connection.execute(
                    """SELECT v.document_id, v.distance, d.kind, d.record_id,
                              d.unit, d.text, d.roles, d.status, d.anchor
                       FROM vector_embeddings v
                       JOIN vector_documents d ON d.document_id=v.document_id
                       WHERE v.embedding MATCH ? AND k = ?
                       ORDER BY v.distance""",
                    (sqlite_vec.serialize_float32(query_vector), fetch_limit),
                )
                hits: list[dict[str, Any]] = []
                max_distance = float(self.vector_config.get("max_distance") or 0)
                for row in rows:
                    if max_distance and float(row["distance"]) > max_distance:
                        continue
                    roles = json.loads(row["roles"] or "[]")
                    if row["kind"] == "responsibility" and role_name and role_name not in roles:
                        continue
                    hits.append({
                        "document_id": row["document_id"],
                        "document_kind": row["kind"],
                        "responsibility_id": (
                            row["record_id"] if row["kind"] == "responsibility" else ""
                        ),
                        "source_id": row["record_id"] if row["kind"] == "source" else "",
                        "unit": row["unit"],
                        "text": row["text"],
                        "roles": roles,
                        "是否有效": bool(
                            row["kind"] == "responsibility"
                            and row["status"] == "有效"
                        ),
                        "anchor": row["anchor"],
                        "channel": "vector",
                        "distance": float(row["distance"]),
                        "retrieval_only": True,
                    })
                    if len(hits) >= limit:
                        break
            return {
                "status": "active",
                "engine": engine,
                "model": metadata.get("vector_model"),
                "dimensions": expected,
                "hits": hits,
            }
        except (EmbeddingError, OSError, sqlite3.Error, ValueError) as exc:
            return {
                "status": "error",
                "reason": f"{type(exc).__name__}: {str(exc)[:300]}",
                "engine": engine,
                "hits": [],
            }

    @staticmethod
    def _authority_object_inputs(
        work_item: dict[str, Any],
        policy: dict[str, Any],
    ) -> list[dict[str, str]]:
        values: list[dict[str, str]] = []
        for source in policy.get("输入来源") or []:
            if not isinstance(source, dict):
                continue
            field = str(source.get("字段") or "")
            raw_value = work_item.get(field)
            if str(source.get("结构") or "") == "字符串":
                text = str(raw_value or "").strip()
                if text:
                    values.append({
                        "source_field": field,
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
                            "source_field": field,
                            "text": text,
                            "type": "",
                            "declared": "",
                        })
                    continue
                if not isinstance(item, dict):
                    continue
                text_fields = [
                    str(value) for value in source.get("文本字段") or []
                ]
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
                        "source_field": field,
                        "text": text,
                        "type": object_type,
                        "declared": declared,
                    })
        return values

    def normalize_authority_objects(
        self,
        work_item: dict[str, Any],
    ) -> list[dict[str, Any]]:
        """Project WorkItem facts to published object IDs without assigning units."""

        with sqlite3.connect(self.db_path) as connection:
            rows = connection.execute(
                "SELECT id,label,surfaces,reasoning_use FROM object_concepts "
                "WHERE status='已发布'"
            ).fetchall()
        catalog = [
            {
                "concept_id": str(row[0]),
                "label": str(row[1]),
                "surfaces": [str(value) for value in json.loads(row[2] or "[]")],
                "reasoning_use": str(row[3] or "仅召回"),
            }
            for row in rows
        ]
        normalized: list[dict[str, Any]] = []
        seen: set[str] = set()
        for raw in self._authority_object_inputs(
            work_item, self.object_normalization_policy
        ):
            declared = raw["declared"]
            normalized_text = _normalized_fact_text(raw["text"])
            normalized_type = _normalized_fact_text(raw["type"])
            matches: dict[str, dict[str, Any]] = {}
            for concept in catalog:
                concept_id = concept["concept_id"]
                if declared and declared == concept_id:
                    matches[concept_id] = {
                        **concept,
                        "score": 10_000,
                        "method": "declared_id",
                        "matched_surface": declared,
                        "normalized_surface": declared,
                    }
                    continue
                for surface in [concept["label"], *concept["surfaces"]]:
                    normalized_surface = _normalized_fact_text(surface)
                    if not normalized_surface:
                        continue
                    score = 0
                    method = ""
                    if normalized_surface == normalized_text:
                        score = 5_000 + len(normalized_surface)
                        method = "governed_surface_exact"
                    elif normalized_surface == normalized_type:
                        score = 4_000 + len(normalized_surface)
                        method = "work_item_object_type"
                    elif (
                        len(normalized_surface) >= 4
                        and normalized_surface in normalized_text
                    ):
                        score = 1_000 + len(normalized_surface)
                        method = "governed_surface_contained"
                    elif (
                        len(normalized_text) >= 4
                        and normalized_text in normalized_surface
                    ):
                        # A concise WorkItem object may omit a generic head
                        # such as “工程的”.  All concepts containing the same
                        # short fact share the same ambiguity key below; the
                        # mapping is accepted only when it remains unique.
                        score = 800 + len(normalized_text)
                        method = "source_text_within_governed_surface"
                    elif raw["source_field"] == "obligation_text":
                        # The current obligation may contain a concise legal
                        # procedure name while the governed source keeps a
                        # grammatical head, e.g. “工程的施工许可” vs
                        # “施工许可”.  Recover only the governed suffix;
                        # candidate eligibility is separately gated by an
                        # explicit actor in the same WorkItem.
                        suffix = normalized_surface.rsplit("的", 1)[-1]
                        if (
                            suffix != normalized_surface
                            and len(suffix) >= 4
                            and suffix in normalized_text
                        ):
                            score = 700 + len(suffix)
                            method = "governed_suffix_in_current_obligation"
                    if not score:
                        continue
                    current = matches.get(concept_id)
                    if current is None or score > int(current["score"]):
                        matches[concept_id] = {
                            **concept,
                            "score": score,
                            "method": method,
                            "matched_surface": surface,
                            "normalized_surface": (
                                normalized_text
                                if method == "source_text_within_governed_surface"
                                else suffix
                                if method == "governed_suffix_in_current_obligation"
                                else normalized_surface
                            ),
                        }
            if not matches:
                continue
            # A longer governed surface subsumes a shorter surface in the same
            # input fact. Disjoint surfaces remain separate object facts.
            pruned: list[dict[str, Any]] = []
            for match in matches.values():
                surface = str(match["normalized_surface"])
                if any(
                    surface != str(other["normalized_surface"])
                    and surface in str(other["normalized_surface"])
                    for other in matches.values()
                ):
                    continue
                pruned.append(match)
            surfaces_to_ids: dict[str, set[str]] = defaultdict(set)
            for match in pruned:
                surfaces_to_ids[str(match["normalized_surface"])].add(
                    str(match["concept_id"])
                )
            for match in sorted(
                pruned,
                key=lambda row: (-int(row["score"]), str(row["concept_id"])),
            ):
                concept_id = str(match["concept_id"])
                if concept_id in seen:
                    continue
                if len(surfaces_to_ids[str(match["normalized_surface"])]) != 1:
                    continue
                seen.add(concept_id)
                normalized.append({
                    "source_field": raw["source_field"],
                    "source_text": raw["text"],
                    "source_type": raw["type"],
                    "concept_id": concept_id,
                    "concept_name": match["label"],
                    "reasoning_use": match["reasoning_use"],
                    "method": match["method"],
                    "matched_surface": match["matched_surface"],
                })
        return normalized

    def _authority_jurisdiction_match(
        self,
        boundaries: list[str],
        work_item: dict[str, Any],
        normalized_objects: list[dict[str, Any]],
    ) -> dict[str, Any]:
        policy = self.authority_jurisdiction_policy
        generic = {
            _normalized_fact_text(value)
            for value in policy.get("通用辖域词面") or []
            if _normalized_fact_text(value)
        }
        removable = sorted(
            {
                _normalized_fact_text(value)
                for value in policy.get("泛化限定词") or []
                if _normalized_fact_text(value)
            },
            key=len,
            reverse=True,
        )
        minimum = int(policy.get("最短实质词长度") or 2)
        required: list[str] = []
        for boundary in boundaries:
            compact = _normalized_fact_text(boundary)
            if not compact or compact in generic:
                continue
            core = compact
            for token in removable:
                core = core.replace(token, "")
            if len(core) >= minimum:
                required.append(core)
        if not required:
            return {
                "matched": True,
                "required_terms": [],
                "matched_terms": [],
                "reason": "无实质辖域限定",
            }
        contexts = {
            _normalized_fact_text(row.get("source_text"))
            for row in normalized_objects
            if _normalized_fact_text(row.get("source_text"))
        }
        contexts.update(
            _normalized_fact_text(value)
            for value in _work_item_text_values(work_item, ("objects",))
            if _normalized_fact_text(value)
        )
        contexts.update(
            _normalized_fact_text(value)
            for value in work_item.get("jurisdiction") or []
            if _normalized_fact_text(value)
        )
        matched_terms = [
            term for term in required
            if any(
                term in context
                or (len(context) >= minimum and context in term)
                for context in contexts
            )
        ]
        return {
            "matched": len(matched_terms) == len(required),
            "required_terms": required,
            "matched_terms": matched_terms,
            "reason": (
                "辖域边界闭合"
                if len(matched_terms) == len(required)
                else "当前事项未命中实质辖域限定"
            ),
        }

    def query_authority_units(
        self,
        work_item: dict[str, Any],
        *,
        limit: int = 24,
    ) -> dict[str, Any]:
        """Query published authority facts without producing a role verdict."""

        normalized_objects = self.normalize_authority_objects(work_item)
        object_terms = list(dict.fromkeys([
            *_work_item_text_values(work_item, ("objects",)),
            *(
                str(row.get("source_text") or "")
                for row in normalized_objects
                if str(row.get("source_text") or "")
                and str(row.get("source_field") or "") != "obligation_text"
            ),
        ]))
        object_ids = {
            str(item.get("concept_id") or "").strip()
            for item in work_item.get("objects") or []
            if isinstance(item, dict) and str(item.get("concept_id") or "").strip()
        }
        object_ids.update(
            str(row.get("concept_id") or "")
            for row in normalized_objects
            if str(row.get("concept_id") or "")
        )
        semantic_terms = {
            "business_object": object_terms,
            "deliverable": _work_item_text_values(work_item, ("deliverables",)),
            "scope": _work_item_text_values(work_item, ("scopes",)),
            "activity": _work_item_text_values(work_item, ("actions",)),
        }
        object_sources: dict[str, set[str]] = defaultdict(set)
        for row in normalized_objects:
            concept_id = str(row.get("concept_id") or "").strip()
            source_field = str(row.get("source_field") or "").strip()
            if concept_id and source_field:
                object_sources[concept_id].add(source_field)
        explicit_actor_units = set()
        for actor in work_item.get("actors") or []:
            if not isinstance(actor, dict) or bool(actor.get("identity_only")):
                continue
            relation = actor.get("source_relation") or actor.get("relation_hint")
            if not bool(actor.get("source_explicit")) or relation in (None, ""):
                continue
            unit = str(
                actor.get("normalized_unit")
                or actor.get("unit")
                or actor.get("text")
                or ""
            ).strip()
            if unit:
                explicit_actor_units.add(unit)
        raw_stages = _work_item_text_values(
            work_item,
            ("程序阶段", "process_stage", "procedure_stage", "stages"),
        )
        stages: set[str] = set()
        for value in raw_stages:
            if value in self.authority_stages:
                stages.add(value)
            stages.update(self.work_item_stage_map.get(value) or [])
        if not any(semantic_terms.values()) and not object_ids:
            return {
                "status": "not_activated",
                "reason": "WorkItem没有可匹配的对象、成果、范围或活动",
                "object_terms": [],
                "stages": sorted(stages),
                "normalized_objects": normalized_objects,
                "hits": [],
                "shadow": True,
            }

        if self.ladybug is not None:
            rows = self.ladybug.authority_rows()
        else:
            with sqlite3.connect(self.db_path) as connection:
                connection.row_factory = sqlite3.Row
                rows = connection.execute(
                    """
                    SELECT a.id, a.unit, a.authority, a.stages, a.jurisdiction,
                           a.exclusions, a.evidence_quote, a.source_id, a.anchor,
                           o.binding_type, o.object_id, o.surface
                    FROM authority_units a
                    JOIN authority_unit_objects o ON o.unit_id = a.id
                    WHERE a.enabled = 1
                    ORDER BY a.id, o.surface
                    """
                ).fetchall()

        by_unit: dict[str, dict[str, Any]] = {}
        for row in rows:
            surface = str(row["surface"] or "").strip()
            object_id = str(row["object_id"] or "").strip()
            binding_type = str(row["binding_type"] or "business_object").strip()
            normalized_surface = _normalized_fact_text(surface)
            id_match = bool(
                binding_type == "business_object"
                and object_id
                and object_id in object_ids
            )
            normalized_terms = {
                _normalized_fact_text(term)
                for term in semantic_terms.get(binding_type) or []
                if _normalized_fact_text(term)
            }
            exact_surface_match = normalized_surface in normalized_terms
            nested_surface_match = any(
                len(term) >= 4
                and len(normalized_surface) >= 4
                and (term in normalized_surface or normalized_surface in term)
                for term in normalized_terms
            )
            if not id_match and not exact_surface_match and not nested_surface_match:
                continue
            if binding_type == "business_object":
                object_match = (
                    "对象ID一致"
                    if id_match
                    else "对象词面精确一致"
                    if exact_surface_match
                    else "对象词面近似匹配"
                )
            elif binding_type == "deliverable":
                object_match = (
                    "交付成果词面精确一致"
                    if exact_surface_match
                    else "交付成果词面近似匹配"
                )
            elif binding_type == "scope":
                object_match = "作用范围命中，仅召回"
            else:
                object_match = "职责活动命中，仅召回"
            item = by_unit.setdefault(
                str(row["id"]),
                {
                    "authority_unit_id": str(row["id"]),
                    "unit": str(row["unit"] or ""),
                    "authority": str(row["authority"] or ""),
                    "stages": json.loads(str(row["stages"] or "[]")),
                    "jurisdiction": json.loads(str(row["jurisdiction"] or "[]")),
                    "exclusions": json.loads(str(row["exclusions"] or "[]")),
                    "evidence_quote": str(row["evidence_quote"] or ""),
                    "source_id": str(row["source_id"] or ""),
                    "anchor": str(row["anchor"] or ""),
                    "matched_objects": [],
                    "matched_object_ids": [],
                    "matched_semantic_types": [],
                    "object_match": object_match,
                },
            )
            if object_match == "对象ID一致":
                item["object_match"] = object_match
            elif (
                object_match in {"对象词面精确一致", "交付成果词面精确一致"}
                and item.get("object_match")
                not in {"对象ID一致", "对象词面精确一致"}
            ):
                item["object_match"] = object_match
            if surface and surface not in item["matched_objects"]:
                item["matched_objects"].append(surface)
            if object_id and object_id not in item["matched_object_ids"]:
                item["matched_object_ids"].append(object_id)
            if binding_type not in item["matched_semantic_types"]:
                item["matched_semantic_types"].append(binding_type)

        hits: list[dict[str, Any]] = []
        for item in by_unit.values():
            unit_stages = {str(value) for value in item["stages"] or []}
            stage_match = not stages or bool(unit_stages & stages)
            jurisdiction = self._authority_jurisdiction_match(
                item.get("jurisdiction") or [],
                work_item,
                normalized_objects,
            )
            exact_object = item.get("object_match") in {
                "对象ID一致",
                "对象词面精确一致",
                "交付成果词面精确一致",
            }
            matched_ids = {
                str(value) for value in item.get("matched_object_ids") or []
                if str(value)
            }
            obligation_only = bool(matched_ids) and all(
                object_sources.get(object_id) == {"obligation_text"}
                for object_id in matched_ids
            )
            actor_bound_recovery = bool(
                obligation_only and str(item.get("unit") or "") in explicit_actor_units
            )
            retrieval_only_semantic = item.get("object_match") in {
                "作用范围命中，仅召回",
                "职责活动命中，仅召回",
            }
            if not jurisdiction["matched"]:
                qualification = "对象命中但辖域边界未满足"
            elif retrieval_only_semantic:
                qualification = str(item.get("object_match") or "仅召回")
            elif obligation_only and not actor_bound_recovery:
                qualification = "对象仅从当前义务原文补回且权责单位未明示，仅召回"
            elif not exact_object:
                qualification = "对象词面近似匹配，仅召回"
            elif not stages:
                qualification = (
                    "交付成果命中，阶段未知，仅召回"
                    if item.get("object_match") == "交付成果词面精确一致"
                    else "对象命中，阶段未知，仅召回"
                )
            elif stage_match:
                qualification = (
                    "交付成果与程序阶段闭合"
                    if item.get("object_match") == "交付成果词面精确一致"
                    else "对象与程序阶段闭合"
                )
            else:
                qualification = (
                    "交付成果命中但程序阶段不符"
                    if item.get("object_match") == "交付成果词面精确一致"
                    else "对象命中但程序阶段不符"
                )
            hits.append({
                **item,
                "stage_match": stage_match,
                "jurisdiction_match": jurisdiction,
                "object_evidence_mode": (
                    "actor_bound_obligation_recovery"
                    if actor_bound_recovery
                    else "obligation_recovery_only"
                    if obligation_only
                    else "structured_object"
                ),
                "qualification": qualification,
                "candidate_only": True,
                "shadow": True,
            })
        hits.sort(
            key=lambda row: (
                row["qualification"] not in {
                    "对象与程序阶段闭合",
                    "交付成果与程序阶段闭合",
                },
                row.get("object_match") in {
                    "对象词面近似匹配",
                    "交付成果词面近似匹配",
                    "作用范围命中，仅召回",
                    "职责活动命中，仅召回",
                },
                row["unit"],
                row["authority_unit_id"],
            )
        )
        return {
            "status": "active" if hits else "no_match",
            "object_terms": object_terms,
            "object_ids": sorted(object_ids),
            "semantic_terms": semantic_terms,
            "stages": sorted(stages),
            "normalized_objects": normalized_objects,
            "hits": hits[: max(1, int(limit))],
            "shadow": True,
        }

    def query_work_item(
        self,
        work_item: dict[str, Any],
        *,
        role: str | None = None,
        graph_limit: int = 24,
        rag_limit: int = 12,
    ) -> dict[str, Any]:
        terms: list[str] = []
        primary_terms: list[str] = []
        action_terms: list[str] = []
        object_terms: list[str] = []
        deliverable_terms: list[str] = []
        responsibility_topic_terms: list[str] = []
        concept_ids: list[str] = []
        for field in ("objects", "deliverables", "scopes", "actions"):
            for row in work_item.get(field) or []:
                if not isinstance(row, dict):
                    continue
                values = [
                    str(row.get(key) or "").strip()
                    for key in ("text", "type", "artifact_type")
                    if str(row.get(key) or "").strip()
                ]
                terms.extend(values)
                if field == "actions":
                    action_terms.extend(values)
                else:
                    primary_terms.extend(values)
                if field == "objects":
                    object_text = str(row.get("text") or "").strip()
                    if object_text:
                        object_terms.append(object_text)
                elif field == "deliverables":
                    deliverable_terms.extend(values)
                concept_id = str(row.get("concept_id") or "").strip()
                if concept_id:
                    concept_ids.append(concept_id)
        for row in work_item.get("responsibility_topics") or []:
            if isinstance(row, dict):
                topic = str(row.get("text") or "").strip()
            else:
                topic = str(row or "").strip()
            if topic:
                responsibility_topic_terms.append(topic)
        matched = work_item.get("matched_concepts") or {}
        for values in matched.values():
            concept_ids.extend(str(value) for value in values or [] if str(value))
        for field in ("requested_change", "raw_requested_changes"):
            for row in work_item.get(field) or []:
                if isinstance(row, dict):
                    values = [
                        str(row.get(key) or "").strip()
                        for key in ("text", "target", "change_type")
                        if str(row.get(key) or "").strip()
                    ]
                    terms.extend(values)
                    primary_terms.extend(values)
        purpose = work_item.get("purpose")
        if isinstance(purpose, str):
            terms.append(purpose)
            primary_terms.append(purpose)
        elif isinstance(purpose, list):
            values = [str(value) for value in purpose if str(value)]
            terms.extend(values)
            primary_terms.extend(values)
        for row in work_item.get("intent") or []:
            if isinstance(row, dict) and str(row.get("text") or "").strip():
                primary_terms.append(str(row.get("text")).strip())
        terms = list(dict.fromkeys(value for value in terms if value))
        primary_terms = list(dict.fromkeys(value for value in primary_terms if value))
        action_terms = list(dict.fromkeys(value for value in action_terms if value))
        object_terms = list(dict.fromkeys(value for value in object_terms if value))
        deliverable_terms = list(dict.fromkeys(
            value for value in deliverable_terms if value
        ))
        responsibility_topic_terms = list(dict.fromkeys(
            value for value in responsibility_topic_terms if value
        ))
        concept_ids = list(dict.fromkeys(concept_ids))
        matched = work_item.get("matched_concepts") or {}
        current_action_ids = {
            str(value)
            for key in self.action_concept_types
            for value in matched.get(key) or []
            if str(value)
        }
        current_action_ids.update(
            str(row.get("concept_id") or "")
            for row in work_item.get("actions") or []
            if isinstance(row, dict) and str(row.get("concept_id") or "")
        )
        semantic_parts = [
            str(work_item.get("obligation_text") or "").strip(),
            *terms,
        ]
        semantic_text = "；".join(dict.fromkeys(
            value for value in semantic_parts if value
        ))
        instruction = str(self.vector_config.get("query_instruction") or "").strip()
        vector_query_text = (
            f"{instruction}\n查询：{semantic_text}" if instruction else semantic_text
        )
        query_plan = self.compile_execution_requirements(
            work_item,
            role=role,
            concept_ids=concept_ids,
        )
        graph_hits = self.graph_recall(concept_ids, role=role, limit=graph_limit)
        # Duties are searched by the current request's object/result first.
        # Generic actions only fill an otherwise empty/short candidate list.
        responsibility_query_terms = primary_terms or terms
        rag = self.search_responsibilities(
            responsibility_query_terms, role=role, limit=rag_limit
        )
        source_rag = self.search_source_chunks(
            responsibility_query_terms, limit=rag_limit
        )
        if action_terms and len(rag["hits"]) < rag_limit:
            fallback = self.search_responsibilities(
                action_terms, role=role, limit=rag_limit - len(rag["hits"])
            )
            seen = {row["responsibility_id"] for row in rag["hits"]}
            for row in fallback["hits"]:
                if row["responsibility_id"] in seen:
                    continue
                row["channel"] = "responsibility_fts_action_fallback"
                rag["hits"].append(row)
                seen.add(row["responsibility_id"])
                if len(rag["hits"]) >= rag_limit:
                    break
        object_closure = dict(
            self.qualification_config.get("action_object_closure") or {}
        )
        object_closure_enabled = bool(object_closure.get("enabled"))
        topic_closure = dict(
            self.qualification_config.get(
                "action_responsibility_topic_closure"
            ) or {}
        )
        topic_closure_enabled = bool(topic_closure.get("enabled"))
        minimum_verbatim_chars = int(
            object_closure.get("minimum_verbatim_chars") or 4
        )
        for hit in rag["hits"]:
            duty_action_ids = _condition_concept_ids(
                hit.get("applicable") or [], "动作"
            )
            matched_action_ids = sorted(current_action_ids & duty_action_ids)
            evidence_text = "；".join([
                str(hit.get("text") or ""),
                *(
                    str(value)
                    for value in hit.get("applicable") or []
                ),
            ])
            matched_objects = _matched_fact_terms(
                object_terms,
                evidence_text,
                minimum_chars=minimum_verbatim_chars,
            )
            matched_deliverables = _matched_fact_terms(
                deliverable_terms, evidence_text
            )
            declared_topics = _condition_concept_ids(
                hit.get("applicable") or [], "责任主题"
            )
            matched_responsibility_topics = _matched_fact_terms(
                declared_topics,
                "；".join(responsibility_topic_terms),
                minimum_chars=2,
            )
            if object_closure_enabled and matched_action_ids and matched_objects:
                hit["qualification"] = "action_object_same_responsibility"
            elif (
                object_closure_enabled
                and matched_action_ids
                and matched_deliverables
            ):
                hit["qualification"] = "action_deliverable_same_responsibility"
            elif (
                topic_closure_enabled
                and matched_action_ids
                and matched_responsibility_topics
            ):
                hit["qualification"] = (
                    "action_responsibility_topic_same_responsibility"
                )
            else:
                hit["qualification"] = "retrieval_only_partial"
            hit["matched_action_concepts"] = matched_action_ids
            hit["matched_business_objects"] = matched_objects
            hit["matched_deliverables"] = matched_deliverables
            hit["matched_responsibility_topics"] = (
                matched_responsibility_topics
            )
        vector = self.search_vectors(
            vector_query_text,
            role=role,
            limit=int(self.vector_config.get("top_k") or rag_limit),
        )
        authority_shadow = self.query_authority_units(
            work_item,
            limit=rag_limit,
        )
        return {
            "work_item_id": str(work_item.get("work_item_id") or ""),
            "role_branch": role or "audit",
            "query_terms": terms,
            "primary_query_terms": primary_terms,
            "action_fallback_terms": action_terms,
            "object_terms": object_terms,
            "deliverable_terms": deliverable_terms,
            "responsibility_topic_terms": responsibility_topic_terms,
            "concept_ids": concept_ids,
            "query_plan": query_plan,
            "channels": {
                "graph_exact": graph_hits,
                "responsibility_fts": rag["hits"],
                "source_fts": source_rag["hits"],
                "authority_proof_shadow": authority_shadow,
                "vector": vector,
                "precedent": {
                    "status": "disabled",
                    "reason": "no_governed_confirmed_precedent_store",
                },
            },
            "receipt": {
                "graph_hit_count": len(graph_hits),
                "fts_hit_count": len(rag["hits"]),
                "source_fts_hit_count": len(source_rag["hits"]),
                "authority_proof_shadow_hit_count": len(
                    authority_shadow.get("hits") or []
                ),
                "vector_hit_count": len(vector.get("hits") or []),
                "vector_status": vector.get("status"),
                "vector_engine": vector.get("engine"),
                "vector_model": vector.get("model"),
                "fts_engine": rag["engine"],
                "retrieval_strategy": "object_result_first_action_fallback",
                "action_object_closure": (
                    "enabled" if object_closure_enabled else "experimental_disabled"
                ),
                "action_responsibility_topic_closure": (
                    "enabled" if topic_closure_enabled else "disabled"
                ),
            },
        }
