#!/usr/bin/env python3
"""runtime 知识网关：把 L1-L4 编译成 KnowledgeSlice。

两阶段，对应父 Skill 的执行顺序：

1. `compile_extraction_slice(text)` — 抽取阶段切片。按 L2 词面激活概念，
   投影抽取契约、单位归一表与判别规则。此时还没有 WorkItem。
2. `compile_work_item_spaces(packet)` — 抽取完成后按 WorkItem 召回。
   走图谱真实边做多跳：概念 -[反向 ABOUT_*]-> 职责 -[反向 HAS_RESPONSIBILITY]-> 组织。

基础概念召回只接受同一职责内的动作与事件闭合。原文点名、规则、组织关系
和检索路径独立保留并标注来源，交由 L4 与裁决阶段收敛。

召回上限是工程参数（runtime.json），不是业务知识；阈值与基数在 L4，两者不混。
"""

from __future__ import annotations

import hashlib
import html
import json
import re
from collections import defaultdict
from copy import deepcopy
from pathlib import Path
from typing import Any

from graph_rag_store import GraphRAGStore
from authority_function_engine import AuthorityFunctionEngine
from knowledge_views import compile_runtime_views, runtime_fingerprint
from ontology_contracts import compile_ontology_contracts, contract_receipt
from rule_precedence import RuleOrdering
from runtime_rule_catalog import compose_routing_policy
from runtime_validity import is_runtime_valid, runtime_projection
from responsibility_knowledge import (
    RESPONSIBILITY_KNOWLEDGE_FILE,
    load_responsibility_views,
)
from responsibility_semantics import (
    is_recall_only,
    semantic_projection,
)

ITEM_ONTOLOGY_FILE = "ontology/01-拟办事项.json"
CONCEPT_ONTOLOGY_FILE = "ontology/02-意图路由体系.json"
RELATION_ONTOLOGY_FILE = "ontology/03-组织与主体关系.json"
RESPONSIBILITY_ONTOLOGY_FILE = "ontology/04-职责与证据.json"
ACTION_CLAIM_SCHEMA_FILE = "ontology/05-行动声明.json"
ORGANIZATION_KNOWLEDGE_FILE = "01-组织实体.json"
ORGANIZATION_RELATIONS_KNOWLEDGE_FILE = "02-组织关系.json"
CONCEPT_KNOWLEDGE_FILE = "03-概念词表.json"
BUSINESS_RULES_FILE = "06-业务路由规则.json"
SYSTEM_RULES_FILE = "07-系统路由约束.json"
CARDS_KNOWLEDGE_FILE = "09-裁决知识卡.json"
WRITING_KNOWLEDGE_FILE = "10-拟文规则.json"
ROLE_SOLVER_POLICY_FILE = "11-责任求解规则.json"
COORDINATION_MECHANISM_KNOWLEDGE_FILE = "05-协调机制知识.json"
KNOWLEDGE_FILES = (
    ORGANIZATION_KNOWLEDGE_FILE,
    ORGANIZATION_RELATIONS_KNOWLEDGE_FILE,
    CONCEPT_KNOWLEDGE_FILE,
    RESPONSIBILITY_KNOWLEDGE_FILE,
    COORDINATION_MECHANISM_KNOWLEDGE_FILE,
    BUSINESS_RULES_FILE,
    SYSTEM_RULES_FILE,
    CARDS_KNOWLEDGE_FILE,
    WRITING_KNOWLEDGE_FILE,
    ROLE_SOLVER_POLICY_FILE,
)
ONTOLOGY_FILES = (
    ITEM_ONTOLOGY_FILE,
    CONCEPT_ONTOLOGY_FILE,
    RELATION_ONTOLOGY_FILE,
    RESPONSIBILITY_ONTOLOGY_FILE,
    ACTION_CLAIM_SCHEMA_FILE,
)
SCHEMA_FILES = (
    "schema/01-阶段契约.json",
    "schema/02-运行结果不变式.json",
)


def _compile_actor_surface_registry(
    processing_rules: dict[str, Any],
) -> dict[str, list[dict[str, str]]]:
    """按主体解析规则编译上下文词面，不把它们升级为全局组织别名。"""
    payload = processing_rules.get("上下文主体词面") or {}
    records = payload.get("records") or []
    if not records:
        return {}
    if not isinstance(records, list):
        raise ValueError("上下文主体词面.records 必须是数组")

    by_rule: dict[str, list[dict[str, str]]] = {}
    seen: dict[tuple[str, str], str] = {}
    for record in records:
        if not isinstance(record, dict):
            raise ValueError("上下文主体词面.records 中存在非对象记录")
        if record.get("是否有效") is False:
            continue
        surface = str(record.get("词面") or "").strip()
        unit = str(record.get("单位") or "").strip()
        rule_ids = [
            str(value).strip()
            for value in record.get("适用规则") or []
            if str(value).strip()
        ]
        if not surface or not unit or not rule_ids:
            raise ValueError("上下文主体词面必须提供词面、单位和适用规则")
        for rule_id in rule_ids:
            key = (rule_id, surface)
            previous = seen.get(key)
            if previous and previous != unit:
                raise ValueError(
                    f"上下文主体词面冲突: {rule_id}/{surface} 同时映射到 "
                    f"{previous} 和 {unit}"
                )
            if previous:
                continue
            seen[key] = unit
            by_rule.setdefault(rule_id, []).append({
                "surface": surface,
                "unit": unit,
            })
    return by_rule


class KnowledgeSpace:
    """L1-L4 的只读视图 + 图谱反向索引。构造一次，多次编译切片。"""

    def __init__(
        self,
        data_dir: Path,
        *,
        graph_rag_mode: str | None = None,
    ) -> None:
        self.data_dir = Path(data_dir)
        ontology_documents = {
            name.removeprefix("ontology/"): self._load(name)
            for name in ONTOLOGY_FILES
        }
        schema_documents = {
            name.removeprefix("schema/"): self._load(name)
            for name in SCHEMA_FILES
        }
        self.runtime_contract_bundle = compile_ontology_contracts(
            ontology_documents,
            schema_documents,
        )
        self.runtime_contracts = self.runtime_contract_bundle["contracts"]
        # Compatibility aliases for historical packets and downstream readers.
        # The compiled bundle now combines L1 ontology and L2 schema, so new
        # runtime code should use the runtime_contract names above.
        self.ontology_contract_bundle = self.runtime_contract_bundle
        self.ontology_contracts = self.runtime_contracts
        concept_ontology = ontology_documents[CONCEPT_ONTOLOGY_FILE.removeprefix("ontology/")]
        responsibility_ontology = ontology_documents[RESPONSIBILITY_ONTOLOGY_FILE.removeprefix("ontology/")]
        organization_knowledge = self._load(ORGANIZATION_KNOWLEDGE_FILE)
        organization_relations_knowledge = self._load(
            ORGANIZATION_RELATIONS_KNOWLEDGE_FILE
        )
        coordination_mechanism_knowledge = self._load(
            COORDINATION_MECHANISM_KNOWLEDGE_FILE
        )
        concept_knowledge = self._load(CONCEPT_KNOWLEDGE_FILE)
        (
            self.responsibility_knowledge,
            responsibility_source,
            responsibility_knowledge,
        ) = load_responsibility_views(
            self.data_dir / RESPONSIBILITY_KNOWLEDGE_FILE
        )
        runtime_responsibility_knowledge = {
            **responsibility_knowledge,
            "records": [
                runtime_projection(record)
                for record in responsibility_knowledge.get("records") or []
                if isinstance(record, dict) and is_runtime_valid(record)
            ],
        }
        policy_knowledge = compose_routing_policy(
            self._load(BUSINESS_RULES_FILE),
            self._load(SYSTEM_RULES_FILE),
        )
        self.views = compile_runtime_views(
            organizations=organization_knowledge,
            relations=organization_relations_knowledge,
            concepts=concept_knowledge,
            responsibilities=runtime_responsibility_knowledge,
            rules=policy_knowledge,
            cards=self._load(CARDS_KNOWLEDGE_FILE),
        )
        self.rule_catalog = self.views["rule_catalog"]
        extraction_contract = self.ontology_contracts["extraction"]["contract"]
        normalization_contract = self.ontology_contracts["normalization"]["contract"]
        retrieval_contract = self.ontology_contracts["retrieval"]["contract"]
        validation_contract = self.ontology_contracts["validation"]["contract"]
        self.facts = extraction_contract["事实抽取字典"]
        self.artifacts = concept_knowledge["产物类型"]
        self.concepts = concept_knowledge
        self.organizations = organization_knowledge["组织实体"]
        self.organization_surfaces = organization_knowledge["组织词面"]
        self.organization_collections = organization_knowledge.get("集合映射") or {}
        self.collective_subject_catalog = (
            organization_knowledge.get("集合主体目录") or []
        )
        self.external_organizations = organization_knowledge.get("区外机构") or {}
        self.administrative_entities = (
            organization_knowledge.get("行政层级数据") or {}
        )
        self.administrative_hierarchy = normalization_contract["行政层级体系"]
        self.organization_relations = organization_relations_knowledge["组织关系"]
        self.coordination_mechanisms = coordination_mechanism_knowledge
        self.relation_definitions = retrieval_contract["关系类型"]
        self.corpus = responsibility_source
        self.graph = runtime_responsibility_knowledge
        self.rules = policy_knowledge["判别规则"]
        self.rule_ordering = RuleOrdering(
            self.rules.get("规则排序定义") or {}
        )
        self.processing_rules = policy_knowledge["任务拆分与办理模式规则"]
        self.actor_surface_aliases_by_rule = _compile_actor_surface_registry(
            self.processing_rules
        )
        self.cards = self._load(CARDS_KNOWLEDGE_FILE)
        self.writing_rules = self._load(WRITING_KNOWLEDGE_FILE)
        self.role_solver_policy = self._load(ROLE_SOLVER_POLICY_FILE)
        self.schema = concept_ontology
        self.action_claim_schema = extraction_contract["行动声明契约"]
        self.responsibility_ontology = responsibility_ontology
        # proof-v2 is a compiled, source-grounded index.  It is loaded as a
        # read-only execution aid; missing or invalid cache must not make the
        # ordinary recall path fail.  The runtime never treats a direction
        # function or a partial execution as a role proof.
        self.authority_function_index: dict[str, Any] = {}
        self.authority_function_engine: AuthorityFunctionEngine | None = None
        proof_index_path = self.data_dir.parent / "index" / "proof-v2" / "authority-functions.json"
        if proof_index_path.exists():
            try:
                self.authority_function_index = json.loads(
                    proof_index_path.read_text(encoding="utf-8")
                )
                self.authority_function_engine = AuthorityFunctionEngine(
                    self.authority_function_index,
                    concept_knowledge,
                    self.role_solver_policy,
                    organization_knowledge,
                    stage_strategy=(
                        (responsibility_ontology.get("权责单元契约") or {})
                        .get("程序阶段策略") or {}
                    ),
                )
            except (OSError, ValueError, TypeError, json.JSONDecodeError):
                # A stale optional cache is observable in diagnostics, but it
                # cannot silently replace the governed knowledge gateway.
                self.authority_function_index = {}
                self.authority_function_engine = None
        self.authority_function_status = {
            "enabled": self.authority_function_engine is not None,
            "path": str(proof_index_path),
            "function_count": len(
                (self.authority_function_index or {}).get("functions") or []
            ),
            "index_sha256": str(
                (self.authority_function_index or {}).get("index_sha256") or ""
            ),
            "source_knowledge_sha256": str(
                (self.authority_function_index or {}).get(
                    "source_knowledge_sha256"
                ) or ""
            ),
            "source_concepts_sha256": str(
                (self.authority_function_index or {}).get(
                    "source_concepts_sha256"
                ) or ""
            ),
            "solver_policy_revision": str(
                self.role_solver_policy.get("revision") or ""
            ),
            "decision_boundary": (
                "只接受证明闭合的权责函数进入证明候选；责任方向函数和部分命中只作诊断。"
            ),
        }
        self.authority_runtime_policy = dict(
            (responsibility_ontology.get("权责单元契约") or {}).get(
                "运行接入策略"
            ) or {}
        )
        legacy_recall_only = (
            self.authority_runtime_policy.get("旧职责单元接入") or {}
        )
        source_payload = self.responsibility_knowledge
        legacy_units = [
            unit
            for source in source_payload.get("records") or []
            if isinstance(source, dict)
            for unit in source.get("职责单元") or []
            if isinstance(unit, dict)
        ]
        published_authority_units = [
            unit
            for source in source_payload.get("records") or []
            if isinstance(source, dict)
            for unit in source.get("权责单元") or []
            if isinstance(unit, dict)
            and unit.get("是否有效") in (True, "true", "有效", "已发布")
        ]
        published_authority_sources = {
            str(source.get("原文ID") or "")
            for source in source_payload.get("records") or []
            if isinstance(source, dict)
            and any(
                isinstance(unit, dict)
                and unit.get("是否有效") in (True, "true", "有效", "已发布")
                for unit in source.get("权责单元") or []
            )
            and str(source.get("原文ID") or "")
        }
        self.knowledge_runtime_partition = {
            "legacy_responsibility_units": len(legacy_units),
            "legacy_recall_only_usage": sorted({
                str(value).strip()
                for value in (
                    legacy_recall_only.get("仅召回用途")
                    or legacy_recall_only.get("仅召回关系")
                    or []
                )
                if str(value).strip()
            }),
            "published_authority_units": len(published_authority_units),
            "published_authority_sources": len(published_authority_sources),
            "decision_boundary": "旧职责单元仅召回；已发布权责单元进入当前对象/阶段闭合；当前明示和权责函数按各自契约进入角色资格。",
        }
        self.current_responsibility_claim_schema = dict(
            validation_contract["当前责任声明"]
        )
        self.validation_contract = validation_contract
        runtime_config = self._load_runtime_config()
        self.runtime_config = runtime_config
        # The routing identity is governed business metadata.  Keep the config
        # value only as a compatibility fallback while older deployments are
        # migrated; current knowledge is authoritative when present.
        self.routing_identity = dict(
            self.administrative_entities.get("当前办理身份")
            or runtime_config.get("routing_identity")
            or {}
        )
        # Keep the runtime packet contract stable while the governed entity
        # file uses Chinese business labels.  This is a field-name adapter,
        # not a second identity source.
        identity_aliases = {
            "handling_body": "办理主体",
            "jurisdiction": "管辖区域",
            "administrative_level": "行政层级",
            "direct_routing_scope": "可直接分办层级",
            "upper_level_actor_effect": "上级主体效果",
            "external_actor_effect": "外部主体效果",
        }
        for wire_name, data_name in identity_aliases.items():
            if wire_name not in self.routing_identity and data_name in self.routing_identity:
                self.routing_identity[wire_name] = self.routing_identity[data_name]
        self.graph_rag_config = dict(runtime_config.get("graph_rag") or {})
        if graph_rag_mode is not None:
            modes = {
                "off": (False, []),
                "graph": (True, ["graph"]),
                "graph_fts": (True, ["graph", "fts", "source_fts"]),
                "graph_hybrid": (
                    True, ["graph", "fts", "source_fts", "vector"]
                ),
            }
            if graph_rag_mode not in modes:
                raise ValueError(f"不支持的 GraphRAG 运行模式: {graph_rag_mode}")
            enabled, channels = modes[graph_rag_mode]
            self.graph_rag_config["enabled"] = enabled
            self.graph_rag_config["channels"] = channels
            self.graph_rag_config["evaluation_override"] = graph_rag_mode
        graph_rag_path = Path(
            str(self.graph_rag_config.get("db_path") or "index/runtime.db")
        )
        if not graph_rag_path.is_absolute():
            graph_rag_path = self.data_dir.parent / graph_rag_path
        graph_db_path = self.graph_rag_config.get("graph_db_path")
        if graph_db_path:
            graph_db_path = Path(str(graph_db_path))
            if not graph_db_path.is_absolute():
                graph_db_path = self.data_dir.parent / graph_db_path
        self.graph_rag = GraphRAGStore(
            self.data_dir.parent,
            graph_rag_path,
            vector_config=dict(self.graph_rag_config.get("vector") or {}),
            qualification_config=dict(
                self.graph_rag_config.get("qualification") or {}
            ),
            graph_backend=str(self.graph_rag_config.get("graph_backend") or "sqlite"),
            graph_db_path=graph_db_path,
        )
        self._graph_rag_status: dict[str, Any] | None = None
        self.fingerprint = runtime_fingerprint(
            self.data_dir.parent,
            (f"knowledge/{name}" for name in KNOWLEDGE_FILES),
            (*ONTOLOGY_FILES, *SCHEMA_FILES),
        )

        # 概念类型名、语义角色分组、词面阈值全部来自 schema，代码不写字面量。
        # 这套约定跨 L2/L3/L4 与运行时，散在多文件各写一遍就得全仓 grep 才能改。
        self.action_types = tuple(normalization_contract["动作概念类型"])
        self.scope_types = tuple(normalization_contract["范围概念类型"])
        self.passthrough_types = tuple(normalization_contract["透传类型"] or {})
        self.work_item_concept_types = (
            *self.action_types,
            *self.scope_types,
            *self.passthrough_types,
        )
        word_parameters = normalization_contract["词面参数"]
        self.min_term_len = int(word_parameters["最短词面长度"])
        self.catalog_term_limit = int(
            word_parameters["概念目录词面上限"]
        )
        self.menu_term_limit = int(word_parameters["概念菜单词面上限"])

        self.concept_by_id = {
            str(c["概念ID"]): c for c in self.concepts.get("concepts") or []
        }
        # Action role tendencies are governed business knowledge.  They are
        # projected as a compact hint for adjudication, never used here to
        # assign lead/co roles or to create candidates.
        self.action_role_profiles = {
            concept_id: {
                "id": concept_id,
                "name": str(concept.get("名称") or ""),
                "tendency": dict(concept.get("角色倾向") or {}),
            }
            for concept_id, concept in self.concept_by_id.items()
            if concept_id.startswith("action:")
        }
        self.responsibility_by_id = {
            str(r["职责ID"]): r for r in self.graph.get("records") or []
        }
        self.counterpart_by_surface: dict[str, dict[str, Any]] = {}
        self.counterpart_relations_by_surface: dict[str, list[dict[str, Any]]] = (
            defaultdict(list)
        )
        relation_by_id = {
            str(row.get("relation_id") or ""): row
            for row in self.organization_relations.get("records") or []
        }
        relation_index = self.views["responsibility_relations"]
        for surface, relation_ids in (
            relation_index.get("counterpart_relation_ids_by_surface") or {}
        ).items():
            for relation_id in relation_ids:
                relation = relation_by_id.get(str(relation_id))
                if not relation:
                    continue
                self.counterpart_relations_by_surface[str(surface)].append(relation)
                self.counterpart_by_surface.setdefault(str(surface), relation)
        # The published relation index may contain only the most common
        # surface forms.  A counterpart record itself is authoritative for
        # all of its declared aliases; index them here so explicit city-level
        # mentions can be normalized before adjudication.  This is a derived
        # lookup index, not a second knowledge source.
        for relation in self.organization_relations.get("records") or []:
            if relation.get("relation_type") != "CITY_DISTRICT_COUNTERPART":
                continue
            surfaces = [
                relation.get("from_org"),
                *(relation.get("from_aliases") or []),
            ]
            for surface in surfaces:
                key = str(surface or "").strip()
                if not key:
                    continue
                if relation not in self.counterpart_relations_by_surface[key]:
                    self.counterpart_relations_by_surface[key].append(relation)
                self.counterpart_by_surface.setdefault(key, relation)
        # 地点只作为受治理的属地解析索引，不注册为组织别名。一个地点
        # 命中后仅能把对应街道加入当前责任资格候选，不能直接生成角色。
        # 索引内容完全来自组织关系知识中的 jurisdiction_points，避免在
        # Python 中维护第二套地点字典。
        self.territorial_points_by_surface: dict[
            str, list[dict[str, Any]]
        ] = defaultdict(list)
        for relation in self.organization_relations.get("records") or []:
            if relation.get("relation_type") != "TERRITORIAL_JURISDICTION":
                continue
            if relation.get("knowledge_status") != "approved":
                continue
            for point in relation.get("jurisdiction_points") or []:
                if not isinstance(point, dict):
                    continue
                if point.get("knowledge_status") != "approved":
                    continue
                surfaces = [point.get("name"), *(point.get("aliases") or [])]
                for surface in surfaces:
                    key = str(surface or "").strip()
                    if not key:
                        continue
                    record = {"relation": relation, "point": point}
                    if record not in self.territorial_points_by_surface[key]:
                        self.territorial_points_by_surface[key].append(record)
        self.runtime_relation_ids: dict[str, str] = {}
        permission_layers = self.rules.get("权限性质分层") or {}
        weighted_relations = {
            str(value)
            for key in ("主办资格", "协办资格", "补充职责", "仅召回用途")
            for value in permission_layers.get(key) or []
            if str(value)
        }
        for relation in self.relation_definitions.get("runtime_relations") or []:
            relation_id = str(relation.get("id") or "").strip()
            aliases = [
                str(value).strip()
                for value in relation.get("aliases") or []
                if str(value).strip()
            ]
            canonical = next(
                (value for value in [relation_id, *aliases] if value in weighted_relations),
                relation_id,
            )
            semantic = semantic_projection({"职责关系": canonical})
            if semantic["权限性质"]:
                canonical = semantic["权限性质"][0]
            for value in [relation_id, *aliases]:
                self.runtime_relation_ids[value] = canonical
        self._build_indices()

    def runtime_contract(self, stage: str) -> dict[str, Any]:
        try:
            return self.runtime_contracts[stage]
        except KeyError as exc:
            raise ValueError(f"未知运行契约阶段: {stage}") from exc

    def ontology_contract(self, stage: str) -> dict[str, Any]:
        """Compatibility alias; use runtime_contract for new consumers."""
        return self.runtime_contract(stage)

    def _load(self, name: str) -> dict[str, Any]:
        path = (
            self.data_dir.parent / name
            if name.startswith(("ontology/", "schema/"))
            else self.data_dir / name
        )
        return json.loads(path.read_text(encoding="utf-8"))

    def _load_runtime_config(self) -> dict[str, Any]:
        path = self.data_dir.parent / "config/runtime.json"
        return json.loads(path.read_text(encoding="utf-8")) if path.is_file() else {}

    def query_graph_rag(
        self,
        work_item: dict[str, Any],
        *,
        role: str | None,
        graph_limit: int,
    ) -> dict[str, Any]:
        if not self.graph_rag_config.get("enabled"):
            return {
                "work_item_id": str(work_item.get("work_item_id") or ""),
                "role_branch": role or "audit",
                "status": "disabled",
                "reason": "runtime_config.graph_rag.enabled=false",
                "channels": {},
            }
        if self._graph_rag_status is None:
            self._graph_rag_status = self.graph_rag.ensure()
        channels = set(self.graph_rag_config.get("channels") or ["graph", "fts"])
        result = self.graph_rag.query_work_item(
            work_item,
            role=role,
            graph_limit=graph_limit,
            rag_limit=int(self.graph_rag_config.get("fts_top_k") or 12),
        )
        if "graph" not in channels:
            result["channels"]["graph_exact"] = []
            result["receipt"]["graph_hit_count"] = 0
        if "fts" not in channels:
            result["channels"]["responsibility_fts"] = []
            result["receipt"]["fts_hit_count"] = 0
        if "source_fts" not in channels:
            result["channels"]["source_fts"] = []
            result["receipt"]["source_fts_hit_count"] = 0
        if "vector" not in channels:
            result["channels"]["vector"] = {
                "status": "disabled",
                "reason": "vector_channel_not_enabled",
                "hits": [],
            }
            result["receipt"]["vector_hit_count"] = 0
            result["receipt"]["vector_status"] = "disabled"
        result["index_status"] = self._graph_rag_status
        result["status"] = "active"
        return result

    def compile_extraction_slice(
        self,
        document_text: str,
        *,
        case_id: str = "",
        document_title: str = "",
    ) -> dict[str, Any]:
        """返回包含 runtime 抽取治理知识的阶段切片。"""
        return compile_extraction_slice(
            self,
            document_text,
            case_id=case_id,
            document_title=document_title,
        )

    def _fingerprint(self) -> str:
        digest = hashlib.sha256()
        for name in (*KNOWLEDGE_FILES, *ONTOLOGY_FILES, *SCHEMA_FILES):
            path = (
                self.data_dir.parent / name
                if name.startswith(("ontology/", "schema/"))
                else self.data_dir / name
            )
            digest.update(path.read_bytes())
        return digest.hexdigest()

    def _build_indices(self) -> None:
        """读取编译索引，不在 Runtime 重新生成第二套隐形知识。"""
        relation_index = self.views["responsibility_relations"]
        concept_index = self.views["concept_terms"]
        entity_index = self.views["entity_aliases"]
        self.concept_to_responsibilities = defaultdict(
            set,
            {
                str(concept_id): set(values)
                for concept_id, values in (
                    relation_index.get("responsibility_ids_by_concept") or {}
                ).items()
            },
        )
        self.responsibility_to_org = {
            str(key): str(value)
            for key, value in (
                relation_index.get("organization_by_responsibility") or {}
            ).items()
        }
        self.term_index = [
            (
                str(row.get("term") or ""),
                str(row.get("concept_id") or ""),
                str(row.get("concept_type") or ""),
            )
            for row in concept_index.get("records") or []
            if len(str(row.get("term") or "")) >= self.min_term_len
        ]
        self.unit_aliases = {
            str(surface): str(canonical)
            for surface, canonical in (
                entity_index.get("canonical_by_surface") or {}
            ).items()
        }

    def _register_unit_alias(self, surface: Any, canonical: Any) -> None:
        surface_text = str(surface or "").strip()
        canonical_text = str(canonical or "").strip()
        if surface_text and canonical_text:
            self.unit_aliases[surface_text] = canonical_text

    def canonical_unit(self, value: str) -> str | None:
        """把原文单位写法归一为 L2/L3 共享简称。

        精确别名优先；再应用有限的行政区/机构后缀变体（例如
        ``区发改局`` → ``发改局``、``区文广旅体局`` → ``文体局``、
        ``市生态局福田局`` → ``市生态局福田``），只有变换后的词面
        在已发布实体别名表中**精确且唯一**命中时才接受。最后才在长名称
        存在唯一后缀匹配时兜底，兼容省略行政区前缀的同一名称。多义匹配不猜，
        返回 None 进入复核。变体只改变实体表示，不创建职责或角色。
        """
        raw = str(value or "").strip()
        if not raw:
            return None
        direct = self.unit_aliases.get(raw)
        if direct:
            return direct

        # Counterpart relations may publish a short surface (for example
        # ``规自局``) even when the organization entity's alias table keeps
        # only the fully qualified form.  This is still a governed exact
        # mapping: accept it only when one approved relation has one target.
        counterpart_rows = getattr(self, "counterpart_relations_by_surface", {}).get(raw, [])
        counterpart_targets = {
            str(row.get("to_org") or "").strip()
            for row in counterpart_rows
            if str(row.get("to_org") or "").strip()
        }
        if len(counterpart_targets) == 1:
            target = next(iter(counterpart_targets))
            return self.unit_aliases.get(target) or target

        # OCR frequently drops the closing Chinese parenthesis in a unit
        # surface such as ``区三防办（区应急局``.  Do not fuzzy-match the whole
        # string; try only the base and the parenthesized alias, each through
        # the exact published entity/counterpart mappings.
        parenthetical_parts: list[str] = []
        for opening in ("（", "("):
            if opening in raw:
                base, inner = raw.split(opening, 1)
                inner = inner.strip("）) ，,、")
                if base.strip():
                    parenthetical_parts.append(base.strip())
                if inner:
                    parenthetical_parts.append(inner)
                break
        for part in parenthetical_parts:
            part_variants = [part]
            if part.startswith("区") and len(part) > 2:
                part_variants.append(part[1:])
            if part.endswith("局") and len(part) > 3:
                part_variants.append(part[:-1])
            for variant in dict.fromkeys(part_variants):
                mapped = self.unit_aliases.get(variant)
                if mapped:
                    return mapped
                rows = getattr(self, "counterpart_relations_by_surface", {}).get(variant, [])
                targets = {
                    str(row.get("to_org") or "").strip()
                    for row in rows
                    if str(row.get("to_org") or "").strip()
                }
                if len(targets) == 1:
                    target = next(iter(targets))
                    return self.unit_aliases.get(target) or target

        # Current OA forms frequently add the local administrative prefix or
        # repeat the generic ``局`` suffix around a governed alias.  Resolve
        # these shapes only through an exact lookup in the published alias
        # table; do not fuzzy-match arbitrary department names.
        variants: list[str] = []
        if raw.startswith("区") and len(raw) > 2:
            variants.append(raw[1:])
            if raw.endswith("局") and len(raw) > 3:
                variants.append(raw[1:-1])
        if raw.endswith("局") and len(raw) > 3:
            variants.append(raw[:-1])
        for variant in dict.fromkeys(variants):
            mapped = self.unit_aliases.get(variant)
            if mapped:
                return mapped
        if len(raw) < 4:
            return None
        matches = {
            canonical
            for surface, canonical in self.unit_aliases.items()
            if len(surface) >= 4 and (surface.endswith(raw) or raw.endswith(surface))
        }
        return next(iter(matches)) if len(matches) == 1 else None

    def resolve_counterpart(
        self,
        surface: str,
        *,
        work_item_text: str,
    ) -> tuple[str | None, dict[str, Any] | None]:
        """按关系记录中的机器可读边界解析市到区对口。

        普通行政对口直接投影；动作限定对口必须命中同一 WorkItem 的激活词，
        未命中时使用知识记录声明的 fallback，而不是让代码猜业务分支。
        """
        relations = self.counterpart_relations_by_surface.get(
            str(surface or "").strip(),
            [],
        )
        for relation in relations:
            mapping_type = str(relation.get("mapping_type") or "")
            if mapping_type == "action_scoped_vertical_execution_counterpart":
                activation = dict(relation.get("activation") or {})
                terms = [
                    str(value).strip()
                    for value in activation.get("same_work_item_any_terms") or []
                    if str(value).strip()
                ]
                if terms and any(term in work_item_text for term in terms):
                    target = str(relation.get("to_org") or "").strip()
                    return self.canonical_unit(target) or target, relation
                fallback = str(relation.get("fallback_to_org") or "").strip()
                if fallback:
                    return self.canonical_unit(fallback) or fallback, relation
                continue
            target = str(relation.get("to_org") or "").strip()
            if target:
                return self.canonical_unit(target) or target, relation
        return None, None

    def resolve_territorial_points(self, text: str) -> list[dict[str, Any]]:
        """Resolve governed location surfaces to street candidates.

        Longest surfaces are consumed first so ``廊桥国际小区`` is not
        counted again as ``廊桥国际``. If one surface is governed by more
        than one street, it is deliberately omitted and left for review.
        The return value is an identity/qualification receipt, not a role.
        """
        source = str(text or "")
        if not source:
            return []
        occupied: list[tuple[int, int]] = []
        resolved: list[dict[str, Any]] = []
        seen: set[tuple[str, str]] = set()
        surfaces = sorted(
            self.territorial_points_by_surface,
            key=lambda value: (-len(value), value),
        )
        for surface in surfaces:
            start = source.find(surface)
            while start >= 0:
                end = start + len(surface)
                if any(left <= start and end <= right for left, right in occupied):
                    start = source.find(surface, start + 1)
                    continue
                records = self.territorial_points_by_surface[surface]
                targets = {
                    str((row.get("relation") or {}).get("to_org") or "").strip()
                    for row in records
                    if str((row.get("relation") or {}).get("to_org") or "").strip()
                }
                if len(targets) != 1:
                    start = source.find(surface, start + 1)
                    continue
                target = next(iter(targets))
                record = records[0]
                point = record["point"]
                relation = record["relation"]
                marker = (str(point.get("point_id") or surface), target)
                if marker not in seen:
                    seen.add(marker)
                    occupied.append((start, end))
                    resolved.append({
                        "surface": surface,
                        "start": start,
                        "end": end,
                        "point_id": str(point.get("point_id") or ""),
                        "point_name": str(point.get("name") or surface),
                        "unit": self.canonical_unit(target) or target,
                        "relation_id": str(relation.get("relation_id") or ""),
                        "relation_type": str(relation.get("relation_type") or ""),
                        "boundary": str(relation.get("boundary") or ""),
                        "evidence_ref": str(point.get("evidence_ref") or ""),
                        "evidence_quote": str(point.get("evidence_quote") or ""),
                        "role_effect": "candidate_only",
                    })
                break
        return resolved

    @property
    def unit_normalizer(self) -> dict[str, Any]:
        entity_index = self.views["entity_aliases"]
        return {
            "别名映射": entity_index.get("canonical_by_surface") or {},
            "变体映射": {},
            "单位词面": entity_index.get("surface_forms") or [],
            "集合映射": entity_index.get("collection_mapping") or {},
            "区外机构": entity_index.get("external_organizations") or {},
        }

    @property
    def unit_surface_forms(self) -> list[str]:
        return list(self.unit_normalizer.get("单位词面") or [])

    def _mask_unit_names(self, text: str) -> str:
        """遮蔽单位写法再做词面匹配。

        「街道办事处」里的「办事」会误命中政务服务事件类型。单位识别是抽取阶段
        actors 的职责，不该由概念激活承担。词面表已按长度降序，先遮长名。
        """
        for form in self.unit_surface_forms:
            if form in text:
                text = text.replace(form, "　" * len(form))
        return text

    def active_coordination_mechanisms(
        self,
        text: str,
        *,
        include_candidate: bool = True,
    ) -> list[dict[str, Any]]:
        """按机制名称/别名做受限召回，不把机制身份直接升级为角色。

        机制实例目前允许以 candidate 状态进入提示和溯源，方便 FDE 复核；
        只有 ``approved`` 实例才允许被后续机制策略作为运行时证明依据。
        这里不做开放式主题匹配，避免“生态”“安全”等普通词面把所有机制
        都激活。
        """
        body = str(text or "")
        rows: list[dict[str, Any]] = []
        for record in self.coordination_mechanisms.get("记录") or []:
            if not isinstance(record, dict):
                continue
            status = str(record.get("知识状态") or "candidate")
            if status == "expired" or (not include_candidate and status != "approved"):
                continue
            surfaces = [
                str(record.get("机制名称") or "").strip(),
                *(str(value).strip() for value in record.get("别名") or []),
            ]
            matched = sorted({surface for surface in surfaces if surface and surface in body}, key=len, reverse=True)
            if not matched:
                continue
            rows.append({
                "机制ID": record.get("机制ID"),
                "机制名称": record.get("机制名称"),
                "机制类型": record.get("机制类型"),
                "命中词面": matched,
                "挂靠单位": record.get("挂靠单位"),
                "成员单位": record.get("成员单位") or [],
                "覆盖对象": record.get("覆盖对象") or [],
                "授权范围": record.get("授权范围") or [],
                "发文投影": record.get("发文投影") or {},
                "角色边界": record.get("角色边界") or {},
                "有效期": record.get("有效期") or {},
                "知识状态": status,
                "运行时效果": record.get("运行时效果") or "仅召回与人工复核",
                "来源": record.get("来源") or [],
            })
        return rows

    @property
    def revisions(self) -> dict[str, str]:
        revisions = {
            "权威原文库": str(self.corpus.get("revision") or ""),
            "组织元数据": str(self.organizations.get("revision") or ""),
            "组织关系": str(self.organization_relations.get("revision") or ""),
            "协调机制知识": str(
                self.coordination_mechanisms.get("revision") or ""
            ),
            "概念层": str(self.concepts.get("revision") or ""),
            "职责证据字典": str(self.graph.get("revision") or ""),
            "判别规则": str(self.rules.get("revision") or ""),
            "任务拆分与办理模式规则": str(self.processing_rules.get("revision") or ""),
            "拟文生成规则": str(self.writing_rules.get("revision") or ""),
        }
        if self.authority_function_status.get("enabled"):
            revisions["权责函数索引"] = str(
                self.authority_function_status.get("index_sha256") or ""
            )
            revisions["责任求解规则"] = str(
                self.authority_function_status.get("solver_policy_revision") or ""
            )
        return revisions

    def activate_concepts(self, text: str) -> dict[str, Any]:
        """按词面激活概念，只作**召回预筛**。

        权威的概念归一由抽取阶段 LLM 产出——「组织」是动词还是党建领域是语义题，
        词面匹配做不了。这里宁宽不严，允许误激活，后面由交集召回与 L4 收紧。
        """
        masked = self._mask_unit_names(str(text or ""))
        hits: dict[str, dict[str, Any]] = {}
        for term, concept_id, concept_type in self.term_index:
            if term not in masked:
                continue
            row = hits.setdefault(
                concept_id,
                {
                    "概念ID": concept_id,
                    "概念类型": concept_type,
                    "名称": self.concept_by_id[concept_id].get("名称"),
                    "命中词面": [],
                },
            )
            if term not in row["命中词面"]:
                row["命中词面"].append(term)

        by_type: dict[str, list[str]] = defaultdict(list)
        for concept_id, row in hits.items():
            by_type[row["概念类型"]].append(concept_id)
        return {
            "matched": sorted(hits.values(), key=lambda r: r["概念ID"]),
            "by_type": {k: sorted(v) for k, v in sorted(by_type.items())},
            "边界": (
                "词面预筛结果，允许误激活。权威概念归一由抽取阶段 LLM 产出。"
            ),
        }

    def _responsibilities_for(self, concept_ids: list[str]) -> set[str]:
        found: set[str] = set()
        for concept_id in concept_ids:
            found |= self.concept_to_responsibilities.get(concept_id, set())
        return found

    def recall_candidates(
        self,
        matched_by_type: dict[str, list[str]],
        *,
        recall_limit: int = 24,
        role: str | None = None,
    ) -> tuple[list[dict[str, Any]], dict[str, Any]]:
        """按角色执行图谱召回，返回候选与召回诊断。

        主办和协办共享概念图与职责事实，但只允许动作与事件在同一职责
        内闭合后形成基础候选。事件不能单独扩展责任单位。
        role=None 仅供兼容与离线审计。
        """
        if role not in (None, "lead", "co"):
            raise ValueError(f"不支持的召回分支: {role}")
        action_ids = [
            cid
            for key in self.action_types
            for cid in matched_by_type.get(key) or []
        ]
        scope_ids = [
            cid
            for key in self.scope_types
            for cid in matched_by_type.get(key) or []
        ]
        action_hits = self._responsibilities_for(action_ids)
        scope_hits = self._responsibilities_for(scope_ids)
        intersected = action_hits & scope_hits
        action_only = action_hits - scope_hits
        scope_only = scope_hits - action_hits
        union = intersected if scope_ids else set()
        # 移除角色过滤：让召回只负责相关性，角色判定交给模型运行时推断
        # 原逻辑 L945-956：根据"可承担角色"字段过滤，导致 99.5% 职责单元被拒
        # 新逻辑：union 直接使用概念匹配结果，不做角色预判
        # 参考：docs/engineering/final-decision-tree-20260830.md 范式转变
        intersected &= union
        action_only &= union
        scope_only &= union

        paths_by_responsibility: dict[str, set[str]] = defaultdict(set)
        for responsibility_id in intersected:
            paths_by_responsibility[responsibility_id].add("action_event")

        by_unit: dict[str, list[str]] = defaultdict(list)
        for responsibility_id in union:
            org_node = self.responsibility_to_org.get(responsibility_id)
            if not org_node:
                continue
            by_unit[org_node.removeprefix("org:")].append(responsibility_id)

        # 召回排序：职责命中条数多的优先。这是工程排序，用于卡上限，
        # 这是检索器内部的技术排序，不进入 L4 角色资格。
        path_rank = {
            "action_event": 0,
        }
        def unit_sort_key(item: tuple[str, list[str]]) -> tuple[Any, ...]:
            unit, responsibility_ids = item
            return (
                min(path_rank[path] for rid in responsibility_ids for path in paths_by_responsibility[rid]),
                -len(responsibility_ids),
                unit,
            )

        ordered = sorted(
            by_unit.items(),
            key=unit_sort_key,
        )
        truncated = ordered[:recall_limit]

        candidates = [
            {
                "unit": unit,
                "responsibilities": [
                    {
                        **self.responsibility_by_id[rid],
                        "召回路径": sorted(paths_by_responsibility[rid]),
                    }
                    for rid in sorted(responsibility_ids)
                    if rid in self.responsibility_by_id
                ],
                "recall_paths": sorted({
                    path
                    for rid in responsibility_ids
                    for path in paths_by_responsibility[rid]
                }),
            }
            for unit, responsibility_ids in truncated
        ]
        diagnostics = {
            "role_branch": role or "shared_audit",
            "action_concept_ids": sorted(set(action_ids)),
            "scope_concept_ids": sorted(set(scope_ids)),
            "action_only_responsibilities": len(action_hits - scope_hits),
            "scope_only_responsibilities": len(scope_hits - action_hits),
            "intersected_responsibilities": len(intersected),
            "union_responsibilities": len(union),
            "units_before_limit": len(ordered),
            "units_after_limit": len(truncated),
            "recall_limit": recall_limit,
            "recall_rule": (
                "事件型事项使用同一职责内动作与事件闭合；未命中事件时不做"
                "纯动作基础召回，由对象/交付物检索尝试完成职责闭合"
            ),
            "recall_paths": (
                ["action_event"] if union else (
                    ["event_optional_object_retrieval"]
                    if (
                        action_ids
                        and not scope_ids
                        and bool(
                            (
                                (self.graph_rag_config.get("qualification") or {})
                                .get("action_object_closure") or {}
                            ).get("enabled")
                        )
                    )
                    else ["no_base_recall"]
                )
            ),
        }
        return candidates, diagnostics


# 中文公文的编号形态：一、 / （一） / 1. / 1) 。与 build_authority_corpus.py
# 处理科室责任用的是同一套形态，那边已在 362 个科室上验证过。
_CLAUSE_PREFIX = re.compile(
    r"^\s*(?:[（(][一二三四五六七八九十百]+[)）]"
    r"|\d+[.．、)）]"
    r"|[一二三四五六七八九十]+[、.])\s*"
)
MIN_SEGMENT_CHARS = 6


def segment_document(document_text: str) -> list[dict[str, Any]]:
    """为全文添加稳定的证据定位边界，确定性执行，不调模型。

    所有段落仍在同一次事实抽取调用中发送。切分只提供 locator，不是模型调用
    或 WorkItem 划分边界；是否构成办理义务仍由抽取阶段统一判断。
    """
    normalized = html.unescape(str(document_text or "")).replace("　", " ")
    segments: list[dict[str, Any]] = []
    offset = 0
    for raw_line in normalized.splitlines(keepends=True):
        line = raw_line.strip()
        stripped_len = len(raw_line)
        if len(line) >= MIN_SEGMENT_CHARS:
            numbered = bool(_CLAUSE_PREFIX.match(line))
            segments.append({
                "segment_id": f"seg-{len(segments) + 1:03d}",
                "locator": f"正文:{offset}-{offset + len(raw_line.rstrip())}",
                "text": line,
                "编号段": numbered,
            })
        offset += stripped_len
    return segments


def _merge_concept_buckets(
    space: KnowledgeSpace,
    target: dict[str, list[str]],
    supplied: dict[str, Any] | None,
) -> None:
    """Merge valid concept IDs from a model/runtime projection without trusting unknown IDs."""
    for concept_type, values in (supplied or {}).items():
        if concept_type not in space.work_item_concept_types:
            continue
        for value in values or []:
            concept_id = str(value).strip()
            if concept_id in space.concept_by_id and concept_id not in target[concept_type]:
                target[concept_type].append(concept_id)


def derive_matched_concepts(
    space: KnowledgeSpace,
    work_item: dict[str, Any],
    *,
    scope_context: dict[str, dict[str, list[str]]] | None = None,
) -> dict[str, list[str]]:
    """从 WorkItem 的概念字段确定性推导 matched_concepts。

    确定性推导而非让模型重复输出一遍。模型只需在 actions/objects 里给出
    「来文原词 + concept_id」，按概念类型归到语义角色桶是机械工作——让模型
    再输出一份 matched_concepts 纯属冗余，实测占每个 work_item 约 40% 体积。

    未知 concept_id 直接丢弃，不静默塞进桶里：概念 ID 必须能在 L2 里查到。

    透传类型（交付物）例外：它是自由文本而非 L2 概念，无法从 concept_id 推导。
    两条来源都认——`deliverables[].text`，以及调用方已备好的
    `matched_concepts` 里的透传桶。
    """
    buckets: dict[str, list[str]] = defaultdict(list)

    # A model can cite one paragraph as evidence for several WorkItems and
    # then copy the paragraph's complete scope list into every item.  That
    # makes an unrelated responsibility look like the same domain (for
    # example, a facade item inherits "观景平台" and vice versa).  Keep
    # explicit ID-only scopes and governed document/inherited scopes, but for
    # surface-bearing local scopes require the surface to occur in the
    # WorkItem's own semantic anchors.  This is a provenance boundary, not a
    # new business rule: the source text still remains untouched.
    local_anchor_parts: list[str] = []
    scope_anchor_parts: list[str] = []
    for field in (
        "intent", "actions", "objects", "requested_change",
        "deliverables", "purpose",
    ):
        values = work_item.get(field) or []
        if isinstance(values, (str, dict)):
            values = [values]
        for row in values:
            if isinstance(row, dict):
                for key in ("text", "target"):
                    value = str(row.get(key) or "").strip()
                    if value:
                        local_anchor_parts.append(value)
                        if field in {"objects", "requested_change", "deliverables"}:
                            scope_anchor_parts.append(value)
            elif str(row).strip():
                local_anchor_parts.append(str(row).strip())
                if field in {"objects", "requested_change", "deliverables"}:
                    scope_anchor_parts.append(str(row).strip())
    local_anchor = "".join(local_anchor_parts)
    # Event words that only occur in a generic action are too broad to identify
    # the current event. Prefer the object/output anchor.
    scope_anchor = "".join(scope_anchor_parts) or local_anchor
    for field in ("intent", "actions", "objects", "scopes", "deliverables"):
        values = work_item.get(field) or []
        if isinstance(values, (str, dict)):
            values = [values]
        for row in values:
            if isinstance(row, dict):
                concept_id = str(
                    row.get("concept_id") or row.get("概念ID") or ""
                ).strip()
                # The compact extraction contract uses ``type`` for the
                # semantic kind (for example ``event:...`` can be returned by
                # a model). Accept it only when it is an actual
                # governed concept ID; arbitrary type labels such as "资金"
                # never become routing concepts.
                if not concept_id:
                    typed_value = str(row.get("type") or "").strip()
                    if typed_value in space.concept_by_id:
                        concept_id = typed_value
                surface = str(row.get("text") or "").strip()
            else:
                concept_id = str(row).strip()
                surface = ""
            concept = space.concept_by_id.get(concept_id)
            if (
                field == "scopes"
                and surface
                and not concept
                and scope_anchor
                and surface not in scope_anchor
                and scope_anchor not in surface
            ):
                # 无 concept_id 的词面范围可能是从共享段落复制的文档级
                # 主题，要求其出现在本 WorkItem 的对象/交付物锚点中。
                # LLM 显式分配且通过 L2 校验的 concept_id 不受此限——
                # 那是模型的语义判断，运行时不应以词面包含关系否决。
                continue
            if concept:
                concept_type = str(concept.get("概念类型") or "")
                if concept_id not in buckets[concept_type]:
                    buckets[concept_type].append(concept_id)

            # 模型保留语义判断权，但原文字段又能确定命中受控词面时，
            # 追加概念而不覆盖模型结果。只在字段内激活，不拿全文主题
            # 灌入每个 WorkItem。
            if not surface:
                continue
            allowed_types = (
                set(space.action_types)
                if field in ("intent", "actions")
                else set(space.scope_types)
                if field in ("objects", "scopes")
                else set()
            )
            # Object rows may already carry a governed semantic type.  Do not
            # let a generic surface such as “消防” infer every event type
            # that happens to reuse that word.
            # This keeps candidate recall bounded to the WorkItem's local
            # object instead of turning a common word into a document-wide
            # topic expansion.
            if field == "objects" and isinstance(row, dict):
                object_type = str(row.get("type") or "").strip()
                if object_type.startswith("event:"):
                    allowed_types = {"事件类型"}
            for term, inferred_id, inferred_type in space.term_index:
                if (
                    inferred_type in allowed_types
                    and term in surface
                    and inferred_id not in buckets[inferred_type]
                ):
                    buckets[inferred_type].append(inferred_id)

    supplied = work_item.get("matched_concepts") or {}
    # A valid model projection is retained as a semantic signal; the runtime still
    # validates every ID against the versioned concept layer.
    _merge_concept_buckets(space, buckets, supplied)
    for level in ("document", "inherited", "local"):
        _merge_concept_buckets(
            space,
            buckets,
            (scope_context or {}).get(level),
        )
    for passthrough in space.passthrough_types:
        for row in work_item.get("deliverables") or []:
            if isinstance(row, dict) and str(row.get("text") or "").strip():
                text = str(row["text"]).strip()
                if text not in buckets[passthrough]:
                    buckets[passthrough].append(text)
        for value in supplied.get(passthrough) or []:
            text = str(value).strip()
            if text and text not in buckets[passthrough]:
                buckets[passthrough].append(text)

    return {
        key: buckets.get(key, [])
        for key in space.work_item_concept_types
    }


def batch_segments(
    segments: list[dict[str, Any]],
    batch_size: int,
) -> list[list[dict[str, Any]]]:
    """按批切分。batch_size 是工程参数，来自 runtime.json。"""
    if batch_size < 1:
        raise ValueError(f"batch_size 必须 >= 1，收到 {batch_size}")
    return [
        segments[start : start + batch_size]
        for start in range(0, len(segments), batch_size)
    ]


def _knowledge_sources() -> list[str]:
    return [
        *(f"runtime/data/knowledge/{name}" for name in KNOWLEDGE_FILES),
        *(f"runtime/data/{name}" for name in ONTOLOGY_FILES),
        *(f"runtime/data/{name}" for name in SCHEMA_FILES),
    ]


def _extraction_rule_projection(space: KnowledgeSpace) -> dict[str, Any]:
    """抽取阶段只需要证据语言门，不携带完整路由 DSL。"""
    source = space.processing_rules
    return {
        "revision": source.get("revision"),
        "evidence_language_gates": source.get("evidence_language_gates") or {},
    }


def _extraction_contract(space: KnowledgeSpace) -> dict[str, Any]:
    """抽取契约：告诉抽取 Skill 要抽什么、归一到哪些概念。

    只投影概念的类型与词面，不投影职责与单位——抽取阶段不得看到单位候选。
    """
    return deepcopy(
        space.runtime_contract("extraction")["contract"]["提示投影"]
    )


def _concept_catalog(space: KnowledgeSpace) -> list[dict[str, Any]]:
    """Bounded L2 concept menu for semantic normalization by the extractor."""
    return [
        {
            "概念ID": str(concept["概念ID"]),
            "概念类型": str(concept.get("概念类型") or ""),
            "名称": concept.get("名称"),
            "词面": [
                str(value)
                for value in (concept.get("词面") or [])[
                    : space.catalog_term_limit
                ]
            ],
        }
        for concept in space.concepts.get("concepts") or []
    ]


def compile_extraction_slice(
    space: KnowledgeSpace,
    document_text: str,
    *,
    case_id: str = "",
    document_title: str = "",
) -> dict[str, Any]:
    """抽取阶段切片。此时还没有 WorkItem，所以 work_item_spaces 为空。"""
    activation = space.activate_concepts(document_text)
    coordination_mechanisms = space.active_coordination_mechanisms(
        document_text,
        include_candidate=True,
    )
    mode_detection = detect_processing_mode(
        space,
        document_text,
        document_title=document_title,
    )
    processing_plan = {
        "processing_mode": mode_detection.get("processing_mode") or "",
        "processing_mode_label": mode_detection.get("processing_mode_label") or "",
        "routing_profile": mode_detection.get("routing_profile") or "",
        "document_type": _document_type(document_title),
        "core_request": str(document_title or "").strip(),
        "confidence": mode_detection.get("confidence") or "none",
        "extraction_scope": mode_detection.get("extraction_scope") or "",
        "evidence": dict(mode_detection.get("evidence") or {}),
        "decision_boundary": "上下文场景只决定事实抽取；routing_profile 只决定拟办分派结构，不检测或等待后续反馈。",
    }
    return {
        "schema_version": "knowledge-slice-runtime/1.0",
        "case_id": case_id,
        "stage": "responsibility_extraction",
        "knowledge_fingerprint": space.fingerprint,
        "ontology_contract": contract_receipt(
            space.runtime_contract("extraction")
        ),
        "normalization_contract": contract_receipt(
            space.runtime_contract("normalization")
        ),
        "knowledge_revisions": space.revisions,
        "authority_function_status": dict(space.authority_function_status),
        "concept_activation": activation,
        "concept_catalog": _concept_catalog(space),
        "extraction_contract": _extraction_contract(space),
        "processing_rules": _extraction_rule_projection(space),
        "rule_catalog": {
            "schema_version": space.rule_catalog.get("schema_version"),
            "revision": space.rule_catalog.get("revision"),
            "record_count": len(space.rule_catalog.get("records") or []),
        },
        "processing_mode": mode_detection.get("processing_mode") or "",
        "processing_mode_hints": mode_detection,
        "processing_plan": processing_plan,
        "coordination_mechanisms": coordination_mechanisms,
        "work_item_spaces": [],
        "knowledge_sources": _knowledge_sources(),
    }


def _document_type(title: str) -> str:
    title = str(title or "").strip()
    for suffix in ("会议纪要", "纪要", "通知", "请示", "意见", "函", "令"):
        if title.endswith(suffix) or suffix in title[-12:]:
            return suffix
    return "未识别"


def detect_processing_mode(
    space: KnowledgeSpace,
    document_text: str,
    *,
    document_title: str = "",
) -> dict[str, Any]:
    """识别八种上下文场景，并投影到拟办路由配置。

    八种场景只负责抽取提示；路由 profile 由同一条治理记录声明，最终
    PCA 只在分派建议形成时结束，不等待承办反馈。
    """
    mode_configs = sorted(
        [
        row for row in space.processing_rules.get("processing_modes") or []
        if isinstance(row, dict) and str(row.get("id") or "").strip()
        ],
        key=lambda row: int(row.get("detection_priority") or 100),
    )
    title = str(document_title or "").strip()
    body = str(document_text or "")

    def result(
        mode_id: str,
        config: dict[str, Any] | None,
        *,
        title_hits: list[str],
        body_hits: list[str],
        mixed_hits: list[str],
        structural_hits: list[str],
        excluded_hits: list[str],
        source: str,
        confidence: str,
    ) -> dict[str, Any]:
        config = config or {}
        mixed_threshold = int(config.get("min_mixed_signal_hits") or 2)
        structure_threshold = int(config.get("min_structure_units") or 2)
        mixed_candidate = (
            not excluded_hits
            and bool(mode_id)
            and (
                len(dict.fromkeys(mixed_hits)) >= mixed_threshold
                or len(structural_hits) >= structure_threshold
            )
        )
        return {
            "processing_mode": mode_id,
            "processing_mode_label": str(config.get("business_label") or config.get("label") or ""),
            "routing_profile": str(config.get("routing_profile") or ""),
            "extraction_scope": str(config.get("extraction_scope") or ""),
            "scope_policy": dict(config.get("scope_policy") or {}),
            "text_scope_policy": dict(config.get("text_scope_policy") or {}),
            "mixed_multi_item_candidate": mixed_candidate,
            "atomicity_status": "requires_work_item_validation" if mixed_candidate else "not_triggered",
            "confidence": confidence,
            "source": source,
            "evidence": {
                "title_hits": list(dict.fromkeys(title_hits)),
                "body_hits": list(dict.fromkeys(body_hits)),
                "mixed_item_hits": list(dict.fromkeys(mixed_hits)),
                "structural_units": structural_hits,
                "excluded_hits": list(dict.fromkeys(excluded_hits)),
            },
            "rule_id": f"processing-mode:{mode_id}" if mode_id else "",
        }

    for config in mode_configs:
        mode_id = str(config.get("id") or "")
        title_hits = [
            str(term) for term in config.get("title_terms") or []
            if str(term) and str(term) in title
        ]
        title_excluded_hits = [
            str(term) for term in config.get("title_exclude_terms") or []
            if str(term) and str(term) in title
        ]
        body_hits = [
            str(term) for term in config.get("body_terms") or []
            if str(term) and str(term) in body
        ]
        mixed_hits = [
            str(term) for term in config.get("mixed_item_terms") or []
            if str(term) and str(term) in body
        ]
        structural_hits = [
            match.group(0).strip()
            for pattern in config.get("structure_patterns") or []
            for match in re.finditer(str(pattern), body)
        ]
        excluded_hits = [
            str(term) for term in config.get("exclude_terms") or []
            if str(term) and str(term) in f"{title}\n{body}"
        ]
        # A body may quote historical division-of-work language such as
        # "责任单位/牵头/会同".  For report-like titles configured by the
        # knowledge layer, those body terms cannot promote the document to a
        # current assignment scene unless the title itself explicitly names an
        # assignment/meeting scene.  This only controls extraction mode; it
        # does not create or remove any routing role.
        if title_excluded_hits and not title_hits:
            continue
        if excluded_hits:
            continue
        min_body_hits = int(config.get("min_body_hits") or 1)
        if not title_hits and len(body_hits) < min_body_hits:
            continue
        return result(
            mode_id,
            config,
            title_hits=title_hits,
            body_hits=body_hits,
            mixed_hits=mixed_hits,
            structural_hits=structural_hits,
            excluded_hits=excluded_hits,
            source="deterministic_document_scan",
            confidence="high" if title_hits and body_hits else "medium",
        )
    for config in mode_configs:
        suffixes = [
            str(value) for value in config.get("fallback_title_suffixes") or []
            if str(value)
        ]
        if not any(title.endswith(value) or value in title[-12:] for value in suffixes):
            continue
        return result(
            str(config.get("id") or ""),
            config,
            title_hits=[],
            body_hits=[],
            mixed_hits=[],
            structural_hits=[],
            excluded_hits=[],
            source="governed_document_type_fallback",
            confidence="low",
        )
    default_config = next(
        (config for config in mode_configs if config.get("default") is True),
        None,
    )
    if default_config is not None:
        return result(
            str(default_config.get("id") or ""),
            default_config,
            title_hits=[],
            body_hits=[],
            mixed_hits=[],
            structural_hits=[],
            excluded_hits=[],
            source="governed_default_processing_mode",
            confidence="low",
        )
    return {
        "processing_mode": "",
        "processing_mode_label": "",
        "routing_profile": "",
        "extraction_scope": "",
        "scope_policy": {},
        "text_scope_policy": {},
        "mixed_multi_item_candidate": False,
        "atomicity_status": "not_triggered",
        "confidence": "none",
        "source": "deterministic_document_scan",
        "evidence": {"title_hits": [], "body_hits": [], "mixed_item_hits": [], "structural_units": [], "excluded_hits": []},
        "rule_id": "",
    }


def _compact_decision_card(card: dict[str, Any]) -> dict[str, Any]:
    """只投影裁决所需字段，避免把整个知识卡库灌入 prompt。"""
    return {
        key: card[key]
        for key in (
            "knowledge_card_id",
            "name",
            "decision_target",
            "inferable_conclusions",
            "prohibited_inferences",
            "counterexamples_or_boundaries",
            "review_conditions",
            "applicable_responsibility_relations",
            "source",
        )
        if card.get(key)
    }


def compile_adjudication_guidance(
    space: KnowledgeSpace,
    work_items: list[dict[str, Any]],
    *,
    role: str,
) -> dict[str, Any]:
    """按当前角色和 WorkItem 词面编译紧凑裁决知识。

    业务边界来自 05/06 JSON；本函数只负责角色过滤、词面激活和字段投影。
    """
    if role not in {"lead", "co"}:
        raise ValueError(f"unsupported adjudication role: {role}")

    event_text = "\n".join(_work_item_rule_text(item) for item in work_items)
    role_stage = "主办通路" if role == "lead" else "协办通路"
    opposite_stage = "协办通路" if role == "lead" else "主办通路"
    selected_cards: list[dict[str, Any]] = []
    activated: list[dict[str, Any]] = []
    for card in space.cards.get("cards") or []:
        stage_name = str((card.get("pipeline_stage") or {}).get("stage_name") or "")
        if stage_name == opposite_stage:
            continue
        profile = card.get("retrieval_profile") or {}
        cues = [str(value) for value in profile.get("surface_cues") or [] if str(value)]
        matched_cues = [cue for cue in cues if cue in event_text]
        always_recall = bool(profile.get("always_recall"))
        if stage_name == role_stage:
            active = always_recall or bool(matched_cues)
        else:
            active = always_recall or bool(matched_cues)
        if not active:
            continue
        selected_cards.append(_compact_decision_card(card))
        activated.append({
            "knowledge_card_id": str(card.get("knowledge_card_id") or ""),
            "matched_cues": matched_cues,
            "always_recall": always_recall,
        })

    role_name = "主办" if role == "lead" else "协办"
    ontology_stage = (
        "lead_adjudication" if role == "lead" else "co_adjudication"
    )
    ontology_role_contract = space.runtime_contract(ontology_stage)
    role_boundaries = space.rules.get("角色语义边界") or {}
    role_gates = space.rules.get("角色闸门") or {}
    return {
        "schema_version": "adjudication-guidance-runtime/1.0",
        "role_branch": role,
        "knowledge_revision": {
            "discrimination_rules": str(space.rules.get("revision") or ""),
            "decision_cards": str(space.cards.get("revision") or ""),
        },
        "governed_boundaries": {
            "全局不变式": list(space.rules.get("承重不变式") or []),
            "E1原文责任证据": space.rules.get("E1责任关系证据") or {},
            f"{role_name}语义边界": role_boundaries.get(role_name) or {},
            f"{role_name}闸门": role_gates.get(role_name) or {},
            "本体推理证明": (
                ontology_role_contract["contract"].get("本体推理规则") or {}
            ),
        },
        "ontology_contract": contract_receipt(ontology_role_contract),
        "current_responsibility_claim_contract": (
            ontology_role_contract["contract"]["当前责任声明"]
        ),
        "activated_cards": selected_cards,
        "activation_trace": activated,
        "coordination_mechanisms": [
            space.active_coordination_mechanisms(event_text, include_candidate=True)
        ][0],
    }


def topic_owner_candidates(
    space: KnowledgeSpace,
    *,
    work_item: dict[str, Any],
    matched_concepts: dict[str, list[str]],
    role: str | None,
    document_title: str,
) -> tuple[list[dict[str, Any]], dict[str, Any]]:
    """激活受治理的主题主管候选，不直接生成主办结论。

    ``topic_owner_rules`` 是已发布知识中的主题候选规则。它只根据标题
    和排除词召回主办候选，再把当前 WorkItem 的动作/事件作为资格条件交
    给 StrengthLedger 与裁决模型；规则本身不会绕过 WorkItem。
    """
    if role not in (None, "lead"):
        return [], {"topic_owner_rule_matches": []}
    title = str(document_title or "").strip()
    event_text = _work_item_rule_text(work_item)
    action_ids = sorted({
        str(value)
        for key in space.action_types
        for value in matched_concepts.get(key) or []
    })
    scope_ids = sorted({
        str(value)
        for key in space.scope_types
        for value in matched_concepts.get(key) or []
    })
    candidates: list[dict[str, Any]] = []
    matches: list[dict[str, Any]] = []
    for rule in space.processing_rules.get("topic_owner_rules") or []:
        if not isinstance(rule, dict):
            continue
        if str(rule.get("knowledge_status") or "") != "approved":
            continue
        any_terms = [
            str(value) for value in rule.get("any_terms") or [] if str(value)
        ]
        exclude_terms = [
            str(value) for value in rule.get("exclude_terms") or [] if str(value)
        ]
        all_terms = [
            str(value) for value in rule.get("all_terms") or [] if str(value)
        ]
        # match_scope 决定搜索范围：document_title 仅查标题，
        # 其他值（如 document_title_and_event）查标题+事项文本。
        match_scope = str(rule.get("match_scope") or "document_title")
        if match_scope == "document_title":
            search_text = title
        else:
            search_text = f"{title}\n{event_text}"
        # all_terms 必须全部命中（AND 语义）；缺失任一则不激活。
        if all_terms and not all(term in search_text for term in all_terms):
            continue
        if any_terms and not any(term in search_text for term in any_terms):
            continue
        if any(term in search_text for term in exclude_terms):
            continue
        unit = space.canonical_unit(str(rule.get("candidate_unit") or ""))
        if not unit:
            continue
        conditions: list[dict[str, list[str]]] = []
        if action_ids:
            conditions.append({"来文需命中动作概念": action_ids})
        if scope_ids:
            conditions.append({"来文需命中事件概念": scope_ids})
        evidence = {
            "locator": "document.title",
            "quote": title,
            "source_ref": str(rule.get("id") or ""),
        }
        responsibility = {
            "职责ID": f"topic-owner:{rule.get('id')}",
            "单位简称": unit,
            "职责原文": str(rule.get("boundary") or ""),
            "能力用途": "责任能力",
            "权限性质": ["核心交付"],
            "是否有效": True,
            "可承担角色": ["主办"],
            "命中概念": {"动作": action_ids, "事件类型": scope_ids},
            "适用条件": conditions,
            "不适用条件": [],
            "召回路径": ["topic_owner_rule"],
            "运行时证据": evidence,
            "治理规则证据": {
                "规则ID": str(rule.get("id") or ""),
                "命中条件": {
                    "标题或事项词面": [
                        term for term in any_terms
                        if term in search_text
                    ],
                    **({"all_terms": [t for t in all_terms if t in search_text]} if all_terms else {}),
                },
                "独立义务": str(rule.get("role_signal") or ""),
                "目标角色": "lead",
                "知识依据": str(rule.get("evidence_ref") or ""),
                "适用边界": str(rule.get("boundary") or ""),
                "排除词": exclude_terms,
                "决策效果": str(rule.get("decision_semantics") or "candidate_only"),
            },
        }
        candidates.append({
            "unit": unit,
            "responsibilities": [responsibility],
            "recall_paths": ["topic_owner_rule"],
        })
        matches.append({
            "rule_id": str(rule.get("id") or ""),
            "unit": unit,
            "matched_terms": [
                term for term in any_terms
                if term in search_text
            ],
            **({"matched_all_terms": [t for t in all_terms if t in search_text]} if all_terms else {}),
        })
    return candidates, {
        "topic_owner_rule_matches": matches,
        "topic_owner_rule_units": sorted({row["unit"] for row in matches}),
    }


def issuer_counterpart_candidates(
    space: KnowledgeSpace,
    *,
    packet: dict[str, Any],
    work_item: dict[str, Any],
    matched_concepts: dict[str, list[str]],
    role: str | None,
) -> tuple[list[dict[str, Any]], dict[str, Any]]:
    """把已批准的市级发文单位对口投影为主办候选。

    这里只激活 05 数据中的发文单位对口规则，并且仅产出 E2 候选；
    发文身份不是主办结论，最终仍由主办裁决器核验当前动作、交付物
    和职责边界。
    """
    if role not in (None, "lead"):
        return [], {}
    active_scenes = _active_processing_modes(
        space,
        work_item,
        processing_mode=str(packet.get("processing_mode") or ""),
    )
    event_text = _work_item_rule_text(work_item)
    identities = _document_issuer_identities(space, packet)
    if not identities:
        return [], {"issuer_counterpart_rule_active": False}
    # The ordinary issuer-counterpart rules require a unique approved
    # counterpart.  A joint title has several senders, so applying that rule
    # independently to every sender would turn each counterpart into a lead.
    # Keep those rows as identity candidates unless the governed rule explicitly
    # opts into multi-issuer closure (for example, a separately governed
    # primary/secondary issuer projection).
    resolved_issuer_keys: set[tuple[str, str]] = set()
    for identity in identities:
        resolved_unit, resolved_relation = space.resolve_counterpart(
            str(identity.get("surface") or ""),
            work_item_text=event_text,
        )
        if resolved_unit and isinstance(resolved_relation, dict):
            resolved_issuer_keys.add((
                str(resolved_unit),
                str(resolved_relation.get("relation_id") or ""),
            ))
    multiple_issuers = len(resolved_issuer_keys) > 1
    matching_rules = [
        row for row in space.processing_rules.get("processing_mode_rules") or []
        if isinstance(row, dict)
        and str(row.get("category") or "") == "lead_routing"
        and str(row.get("precedence") or "") == "issuer_counterpart"
        and active_scenes
        & {str(value) for value in row.get("applies_to") or []}
        and any(
            str(term) in event_text
            for term in row.get("trigger_terms") or []
            if str(term)
        )
    ]
    if multiple_issuers:
        # 联合署名只有在知识中显式发布了“逐主体核心职责闭合”策略时，
        # 才允许每个对口独立尝试闭合。普通唯一对口规则不能被放宽。
        multi_rules = [
            row for row in matching_rules
            if bool(row.get("allow_multiple_issuer_close"))
            and str(row.get("multi_issuer_closure_policy") or "")
            == "per_issuer_approved_core_duty"
        ]
        rule = max(
            multi_rules or matching_rules,
            key=space.rule_ordering.key,
            default=None,
        )
    else:
        unique_rules = [
            row for row in matching_rules
            if str(row.get("multi_issuer_closure_policy") or "")
            != "per_issuer_approved_core_duty"
        ]
        rule = max(
            unique_rules or matching_rules,
            key=space.rule_ordering.key,
            default=None,
        )
    if not isinstance(rule, dict):
        return [], {"issuer_counterpart_rule_active": False}
    allow_multiple_issuer_close = bool(
        rule.get("allow_multiple_issuer_close")
    )

    action_ids = sorted({
        str(value)
        for key in space.action_types
        for value in matched_concepts.get(key) or []
    })
    response_scene = bool(active_scenes & {"consultation", "collect_report"})
    response_intent = bool(
        set(matched_concepts.get("意图") or [])
        & {"intent:L1-02", "intent:L1-04"}
    )
    current_source_text = "\n".join([
        str(work_item.get("obligation_text") or ""),
        *(
            str(value.get("quote") or "")
            for value in work_item.get("evidence_refs") or []
            if isinstance(value, dict)
        ),
    ])
    current_deliverable_matches = [
        str(term)
        for term in rule.get("current_deliverable_terms") or []
        if str(term) and str(term) in current_source_text
    ]
    current_deliverable_rule_closed = bool(
        rule.get("allow_scope_free_current_deliverable")
        and (not multiple_issuers or allow_multiple_issuer_close)
        and response_scene
        and response_intent
        and current_deliverable_matches
        and any(
            str(value.get("quote") or "").strip()
            for value in work_item.get("evidence_refs") or []
            if isinstance(value, dict)
        )
    )
    scope_ids = sorted({
        str(value)
        for key in space.scope_types
        for value in matched_concepts.get(key) or []
    })
    evidence_refs = [
        dict(value) for value in work_item.get("evidence_refs") or []
        if isinstance(value, dict) and str(value.get("quote") or "")
    ]
    output: list[dict[str, Any]] = []
    multi_issuer_supporting: dict[tuple[str, str], list[dict[str, Any]]] = {}
    multi_issuer_policy = str(
        rule.get("multi_issuer_closure_policy") or ""
    )
    diagnostics: dict[str, Any] = {
        "issuer_counterpart_rule_active": False,
        "issuer_identities": [
            {
                "surface": identity["surface"],
                "source_locator": identity["source_locator"],
                "source_position": identity["source_position"],
            }
            for identity in identities
        ],
        "issuer_counterpart_action_ids": action_ids,
    }
    seen: set[tuple[str, str]] = set()
    for identity in identities:
        source_surface = identity["surface"]
        unit, relation = space.resolve_counterpart(
            source_surface,
            work_item_text=event_text,
        )
        if not unit or not isinstance(relation, dict):
            continue
        relation_id = str(relation.get("relation_id") or "")
        key = (unit, relation_id)
        if key in seen:
            continue
        seen.add(key)
        allowed_lead_permissions = {
            str(value)
            for value in (
                ((space.rules.get("角色闸门") or {}).get("主办") or {}).get(
                    "允许权限性质"
                )
                or []
            )
            if str(value)
        }
        # A city-to-district counterpart is a different evidence path from a
        # free-standing static responsibility row.  When the current sender,
        # current WorkItem scope and an approved unit record that explicitly
        # allows the lead role all agree, a DIRECT_BUSINESS_RESPONSIBILITY row
        # closes the counterpart duty.  It is compiled below as
        # OWNS_PRIMARY_ACTION; the global lead gate remains closed to DIRECT
        # rows, so unrelated static capability cannot become lead.
        counterpart_allowed_permissions = set(allowed_lead_permissions)
        counterpart_allowed_permissions.add("直接业务职责")
        supporting_responsibilities: list[dict[str, Any]] = []
        for responsibility_id, org_id in space.responsibility_to_org.items():
            if org_id != f"org:{unit}":
                continue
            record = space.responsibility_by_id.get(responsibility_id)
            if not isinstance(record, dict):
                continue
            if not is_runtime_valid(record):
                continue
            # 移除角色过滤：issuer_counterpart 通道也不预判主办角色
            # 让模型根据"权限性质"和文档上下文运行时推断
            if counterpart_allowed_permissions and not (
                set(semantic_projection(record)["权限性质"])
                & counterpart_allowed_permissions
            ):
                continue
            concepts = record.get("命中概念") or {}
            record_actions = {
                str(value)
                for key in space.action_types
                for value in concepts.get(key) or []
            }
            record_scopes = {
                str(value)
                for key in space.scope_types
                for value in concepts.get(key) or []
            }
            # 行政对口只提供“从上级到本级”的身份投影。只有同一条已批准
            # 主办职责同时覆盖当前业务范围，且其动作条件不冲突时，才把
            # 对口候选提升为当前主动作候选；否则只能进入人工复核。
            if (
                multiple_issuers
                and not allow_multiple_issuer_close
            ):
                # A multi-sender title is not a unique counterpart proof.  The
                # candidate remains visible for LLM review and traceability,
                # but cannot close the lead gate through the ordinary issuer
                # projection alone.
                continue
            elif (
                not current_deliverable_rule_closed
                and (not scope_ids or not record_scopes.intersection(scope_ids))
            ):
                continue
            if action_ids and record_actions and not record_actions.intersection(action_ids):
                # In consultation/reporting scenes the current deliverable is
                # the formal opinion, feedback or report itself.  A governed
                # counterpart's approved domain duty may therefore close the
                # lead path even when its operational action vocabulary does
                # not literally contain "研提意见" or "报送".  The scope
                # intersection and scene/intent guard keep this from turning
                # a generic action mismatch into a global lead shortcut.
                if not (response_scene and response_intent and record_scopes.intersection(scope_ids)):
                    continue
            supporting_responsibilities.append(record)

        if multiple_issuers and multi_issuer_policy:
            # 联合发文采用“全体对口闭合”语义：先收集每个主体的
            # approved 核心职责，循环结束后再统一决定是否并列主办。
            # 这样一个主体偶然命中、另一个主体未命中时不会产生部分
            # 并列主办。
            multi_issuer_supporting[key] = list(supporting_responsibilities)

        duty_closed = bool(
            supporting_responsibilities or current_deliverable_rule_closed
        )
        if multiple_issuers and multi_issuer_policy:
            duty_closed = False
        recall_path = (
            "issuer_counterpart_duty_closed"
            if duty_closed
            else "issuer_counterpart_identity_only"
        )
        responsibility = {
            "职责ID": f"issuer-counterpart:{relation_id}",
            "单位简称": unit,
            "职责原文": str(
                rule.get("instruction") or relation.get("boundary") or ""
            ),
            "能力用途": "责任能力",
            "权限性质": ["核心动作" if duty_closed else "直接业务职责"],
            # 这是可运行的对口候选资产；是否形成当前主办责任仍由
            # duty_closed、当前证据和语义裁决决定，不能把“未闭合”误作
            # 知识无效，否则模型连层级对应候选都看不到。
            "是否有效": str(
                relation.get("knowledge_status") or "approved"
            ) not in {"quarantined", "quarantine", "disabled", "deprecated"},
            "可承担角色": ["主办"],
            "命中概念": {"动作": action_ids, "事件类型": scope_ids},
            "适用条件": (
                [
                    *([{"来文需命中动作概念": action_ids}] if action_ids else []),
                    *([{"来文需命中事件概念": scope_ids}] if scope_ids else []),
                ]
                if duty_closed
                # 未闭合时仍附加动作条件：动作命中提供当前事项关联，
                # 使动作加分生效；范围条件不附加，因为范围未闭合正是
                # identity_only 与 duty_closed 的区别。
                else (
                    [{"来文需命中动作概念": action_ids}] if action_ids else []
                )
            ),
            "不适用条件": [],
            "召回路径": [recall_path],
            "运行时证据": evidence_refs[0] if evidence_refs else None,
            "组织关系证据": {
                "relation_id": relation.get("relation_id"),
                "relation_type": relation.get("relation_type"),
                "from_org": relation.get("from_org"),
                "to_org": relation.get("to_org"),
                "boundary": relation.get("boundary"),
                "evidence_ref": relation.get("evidence_ref"),
            },
            "发文身份": {
                "source_surface": source_surface,
                "source_locator": identity["source_locator"],
                "source_position": identity["source_position"],
                "identity_projection": "approved_city_district_counterpart",
            },
            "治理规则证据": {
                "规则ID": str(rule.get("id") or ""),
                "命中条件": {
                    "发文单位": source_surface,
                    "当前动作": action_ids,
                    "当前范围": scope_ids,
                    "当前交付物词面": current_deliverable_matches,
                    "发文身份来源": identity["source_locator"],
                    "闭合方式": (
                        "current_deliverable_rule"
                        if current_deliverable_rule_closed
                        else "approved_scope_responsibility"
                    ),
                    "闭合主办职责": [
                        str(value.get("职责ID") or "")
                        for value in supporting_responsibilities
                        if str(value.get("职责ID") or "")
                    ],
                },
                "独立义务": str(rule.get("instruction") or ""),
                "适用边界": str(rule.get("prohibited_inference") or ""),
                "知识依据": str(rule.get("evidence_ref") or ""),
                "目标角色": str(rule.get("target_role") or "lead"),
                "决策效果": str(rule.get("decision_effect") or ""),
                "冲突组": str(rule.get("conflict_group") or ""),
                **space.rule_ordering.describe(rule),
            },
        }
        output.append({
            "unit": unit,
            "responsibilities": [
                responsibility,
                *supporting_responsibilities,
            ],
            "recall_paths": [recall_path],
            "issuer_identity": {
                "surface": source_surface,
                "source_locator": identity["source_locator"],
                "source_position": identity["source_position"],
                "relation_id": relation_id,
            },
        })
        diagnostics.update({
            "issuer_counterpart_rule_active": True,
            "issuer_counterpart_unit": unit,
            "issuer_counterpart_relation_id": relation_id,
            "issuer_counterpart_duty_closed": duty_closed,
            "issuer_counterpart_current_deliverable_matches": (
                current_deliverable_matches
            ),
            "issuer_counterpart_multiple_issuers": multiple_issuers,
            "issuer_counterpart_multi_issuer_closure": (
                allow_multiple_issuer_close
            ),
            "issuer_counterpart_closure_basis": (
                "current_deliverable_rule"
                if current_deliverable_rule_closed
                else "approved_scope_responsibility"
                if supporting_responsibilities
                else "identity_only"
            ),
            "issuer_counterpart_supporting_responsibility_ids": [
                str(value.get("职责ID") or "")
                for value in supporting_responsibilities
                if str(value.get("职责ID") or "")
            ],
        })
    if multiple_issuers and multi_issuer_policy == "per_issuer_approved_core_duty":
        expected_keys = set(resolved_issuer_keys)
        all_issuers_closed = bool(expected_keys) and all(
            multi_issuer_supporting.get(key)
            for key in expected_keys
        )
        diagnostics["issuer_counterpart_multi_issuer_all_closed"] = (
            all_issuers_closed
        )
        diagnostics["issuer_counterpart_multi_issuer_closure"] = (
            all_issuers_closed
        )
        if all_issuers_closed:
            for candidate in output:
                identity = candidate.get("issuer_identity") or {}
                relation_id = str(identity.get("relation_id") or "")
                unit = str(candidate.get("unit") or "")
                supporting = multi_issuer_supporting.get(
                    (unit, relation_id), []
                )
                if not supporting:
                    continue
                existing_ids = {
                    str(row.get("职责ID") or "")
                    for row in candidate.get("responsibilities") or []
                }
                for responsibility in candidate.get("responsibilities") or []:
                    if not str(responsibility.get("职责ID") or "").startswith(
                        "issuer-counterpart:"
                    ):
                        continue
                    responsibility["能力用途"] = "责任能力"
                    responsibility["权限性质"] = ["核心动作"]
                    responsibility["是否有效"] = str(
                        rule.get("knowledge_status") or "approved"
                    ) not in {"quarantined", "quarantine", "disabled", "deprecated"}
                    responsibility["召回路径"] = [
                        "issuer_counterpart_duty_closed"
                    ]
                    governed = responsibility.get("治理规则证据") or {}
                    conditions = governed.get("命中条件") or {}
                    conditions["闭合方式"] = "per_issuer_approved_core_duty"
                    governed["命中条件"] = conditions
                    responsibility["治理规则证据"] = governed
                for responsibility in supporting:
                    responsibility_id = str(
                        responsibility.get("职责ID") or ""
                    )
                    if responsibility_id and responsibility_id not in existing_ids:
                        candidate.setdefault("responsibilities", []).append(
                            responsibility
                        )
                candidate["recall_paths"] = [
                    "issuer_counterpart_duty_closed"
                ]
            diagnostics["issuer_counterpart_duty_closed"] = True
            diagnostics["issuer_counterpart_closure_basis"] = (
                "per_issuer_approved_core_duty"
            )
            diagnostics["issuer_counterpart_supporting_responsibility_ids"] = [
                str(record.get("职责ID") or "")
                for records in multi_issuer_supporting.values()
                for record in records
                if str(record.get("职责ID") or "")
            ]
    if not output:
        diagnostics["issuer_counterpart_reason"] = "no_approved_title_or_sender_mapping"
    return output, diagnostics


def _document_issuer_identities(
    space: KnowledgeSpace,
    packet: dict[str, Any],
) -> list[dict[str, str]]:
    """从署名和标题前缀恢复发文机关身份，不把标题直接当路由结论。

    V6 的标题署名投影解决了结构化来源中 sender 被归并为“市府办”时的
    信息损失。这里只识别已发布对口索引中的词面，并保留证据位置；没有
    对口关系就不猜单位，不把标题主题机构当成主办。
    """
    sender = str(packet.get("document_sender") or "").strip()
    title = str(packet.get("document_title") or "").strip()
    prefix = title.split("关于", 1)[0].strip()
    prefix = re.sub(
        r"^\s*(?:\d{1,2}[.．\-/]\d{1,2}|\d{1,2}月\d{1,2}日)\s*",
        "",
        prefix,
    )
    candidates: list[dict[str, str]] = []
    if sender:
        candidates.append({
            "surface": sender,
            "source_locator": "document.sender",
            "source_position": "current_document_sender",
        })
    if prefix:
        surfaces = sorted(
            (str(value).strip() for value in space.counterpart_relations_by_surface),
            key=lambda value: (-len(value), value),
        )
        occupied: list[tuple[int, int]] = []
        for surface in surfaces:
            if len(surface) < 3:
                continue
            for match in re.finditer(re.escape(surface), prefix):
                start, end = match.span()
                if any(start < right and end > left for left, right in occupied):
                    continue
                occupied.append((start, end))
                candidates.append({
                    "surface": surface,
                    "source_locator": "document.title:issuer-prefix",
                    "source_position": "current_title_issuer",
                })
    deduped: list[dict[str, str]] = []
    seen: set[tuple[str, str]] = set()
    for identity in candidates:
        key = (identity["surface"], identity["source_locator"])
        if key in seen:
            continue
        seen.add(key)
        deduped.append(identity)
    return deduped


def compile_work_item_spaces(
    space: KnowledgeSpace,
    packet: dict[str, Any],
    *,
    recall_limit: int = 24,
    role: str | None = None,
    excluded_units: set[str] | None = None,
    document_text: str = "",
    document_title: str = "",
) -> list[dict[str, Any]]:
    """抽取完成后按 WorkItem 召回。每个 space 可编译为责任证据台账。

    matched_concepts 由 actions / objects 的 concept_id 确定性推导，不读模型
    自己输出的那一份——契约已把它移出模型职责。旧 packet 若带该字段则忽略。
    """
    spaces: list[dict[str, Any]] = []
    document_scope = packet.get("document_scope") or {}
    responsibility_topics = {
        str(row.get("topic_id") or ""): row
        for row in packet.get("responsibility_topics") or []
        if isinstance(row, dict) and str(row.get("topic_id") or "")
    }
    for work_item in packet.get("work_items") or []:
        mechanism_context = space.active_coordination_mechanisms(
            "\n".join(
                value for value in (
                    document_title,
                    document_text,
                    str(work_item.get("obligation_text") or ""),
                )
                if value
            ),
            include_candidate=True,
        )
        scope_context = {
            "document": document_scope,
            "inherited": work_item.get("inherited_scope") or {},
            "local": work_item.get("local_scope") or {},
        }
        by_type = derive_matched_concepts(
            space,
            work_item,
            scope_context=scope_context,
        )
        candidates, diagnostics = space.recall_candidates(
            by_type, recall_limit=recall_limit, role=role
        )
        governed_candidates, governed_diagnostics = governed_rule_candidates(
            space,
            packet=packet,
            work_item=work_item,
            matched_concepts=by_type,
            role=role,
            document_text=document_text,
            document_title=document_title,
        )
        _merge_candidates(candidates, governed_candidates)
        topic_candidates, topic_diagnostics = topic_owner_candidates(
            space,
            work_item=work_item,
            matched_concepts=by_type,
            role=role,
            document_title=document_title,
        )
        _merge_candidates(candidates, topic_candidates)
        issuer_candidates, issuer_diagnostics = issuer_counterpart_candidates(
            space,
            packet=packet,
            work_item=work_item,
            matched_concepts=by_type,
            role=role,
        )
        _merge_candidates(candidates, issuer_candidates)
        actor_candidates, actor_diagnostics = actor_resolution_candidates(
            space,
            work_item=work_item,
            matched_concepts=by_type,
            role=role,
            document_text=document_text,
        )
        _merge_candidates(candidates, actor_candidates)
        resolved_topics = [
            responsibility_topics[topic_id]
            for topic_id in work_item.get("responsibility_topic_refs") or []
            if topic_id in responsibility_topics
        ]
        graph_rag_query = space.query_graph_rag(
            {
                **work_item,
                "matched_concepts": by_type,
                "responsibility_topics": resolved_topics,
            },
            role=role,
            graph_limit=recall_limit,
        )
        graph_rag_candidates = _graph_rag_candidates(
            space, graph_rag_query
        )
        _merge_candidates(candidates, graph_rag_candidates)
        authority_candidates = _authority_graph_candidates(
            space, graph_rag_query, role=role, work_item=work_item
        )
        _merge_candidates(candidates, authority_candidates)
        # proof-v2 权责函数不是 GraphRAG 召回结果。它直接消费冻结的
        # WorkItem 事实，只有对象+阶段+边界全部闭合时才进入正式证明候选。
        # 未闭合函数仍留在 proof-v2 影子诊断中，不扩大本次台账。
        counterpart_projection: dict[str, Any] | None = None
        if (
            role == "lead"
            and issuer_diagnostics.get("issuer_counterpart_rule_active")
            and not issuer_diagnostics.get("issuer_counterpart_multiple_issuers")
            and str(issuer_diagnostics.get("issuer_counterpart_unit") or "")
            and str(issuer_diagnostics.get("issuer_counterpart_relation_id") or "")
        ):
            issuer_identities = issuer_diagnostics.get("issuer_identities") or []
            issuer_identity = next(
                (row for row in issuer_identities if isinstance(row, dict)),
                {},
            )
            counterpart_projection = {
                "投影类型": "已发布市区对口",
                "唯一对口": True,
                "上级主体": str(issuer_identity.get("surface") or ""),
                "本级单位": str(
                    issuer_diagnostics.get("issuer_counterpart_unit") or ""
                ),
                "关系ID": str(
                    issuer_diagnostics.get("issuer_counterpart_relation_id") or ""
                ),
                "原文位置": str(
                    issuer_identity.get("source_locator") or ""
                ),
            }
        authority_function_candidates = _authority_function_candidates(
            space,
            work_item=work_item,
            role=role,
            counterpart_projection=counterpart_projection,
        )
        _merge_candidates(candidates, authority_function_candidates)
        diagnostics.update(governed_diagnostics)
        diagnostics.update(topic_diagnostics)
        diagnostics.update(issuer_diagnostics)
        diagnostics.update(actor_diagnostics)
        diagnostics["authority_function_status"] = dict(
            space.authority_function_status
        )
        diagnostics["runtime_knowledge_partition"] = dict(
            getattr(space, "knowledge_runtime_partition", {})
        )
        diagnostics["graph_rag"] = {
            "status": graph_rag_query.get("status"),
            "query_terms": graph_rag_query.get("query_terms") or [],
            "concept_ids": graph_rag_query.get("concept_ids") or [],
            "query_plan": graph_rag_query.get("query_plan") or {},
            "receipt": graph_rag_query.get("receipt") or {},
            "index_status": graph_rag_query.get("index_status") or {},
            "authority_proof_shadow": (
                graph_rag_query.get("channels", {}).get(
                    "authority_proof_shadow"
                ) or {
                    "status": "not_available",
                    "hits": [],
                    "shadow": True,
                }
            ),
            "candidate_units": sorted({
                str(row.get("unit") or "")
                for row in [*graph_rag_candidates, *authority_candidates]
                if str(row.get("unit") or "")
            }),
            "authority_candidate_units": sorted({
                str(row.get("unit") or "")
                for row in authority_candidates
                if str(row.get("unit") or "")
            }),
            "authority_function_candidate_units": sorted({
                str(row.get("unit") or "")
                for row in authority_function_candidates
                if str(row.get("unit") or "")
            }),
        }
        closed_actor_units = set(
            actor_diagnostics.get("closed_actor_rule_units") or []
        )
        if role == "co" and closed_actor_units:
            candidates = [
                candidate for candidate in candidates
                if str(candidate.get("unit") or "") in closed_actor_units
            ]
            diagnostics["closed_actor_rule_candidates"] = sorted(
                closed_actor_units
            )
        # Explicit current assignments are runtime evidence, not static graph data.
        # A collective statement (for example ``属地街道``) may itself be E1, but
        # HAS_MEMBER is only an identity relation: it must never copy that E1 edge
        # to every member.  When the current source also contains a governed
        # structured dimension, bind the collective relation to those concrete
        # members and let the concrete source fact supersede the broad collective.
        actors = [
            actor for actor in work_item.get("actors") or []
            if isinstance(actor, dict)
        ]
        collection_mapping = space.unit_normalizer.get("集合映射") or {}
        structured_by_unit: dict[str, list[dict[str, Any]]] = defaultdict(list)
        for actor in actors:
            if not actor.get("structured_source_fact"):
                continue
            raw_unit = str(
                actor.get("normalized_unit") or actor.get("text") or ""
            ).strip()
            unit = space.canonical_unit(raw_unit) or raw_unit
            if unit:
                structured_by_unit[unit].append(actor)

        refined_collective_units: set[str] = set()
        projected_actors: list[dict[str, Any]] = []
        projected_specific_units: set[str] = set()
        for actor in actors:
            raw_unit = str(
                actor.get("normalized_unit") or actor.get("text") or ""
            ).strip()
            unit = space.canonical_unit(raw_unit) or raw_unit
            member_units = {
                space.canonical_unit(str(value)) or str(value)
                for value in collection_mapping.get(unit, [])
                if str(value).strip()
            }
            specific_rows = [
                row
                for member in member_units
                for row in structured_by_unit.get(member, [])
                if str(row.get("structured_assignment_scope") or "")
                and str(row.get("structured_source_evidence_grade") or "") == "E1"
            ]
            source_relation = str(actor.get("relation_hint") or "").strip()
            if member_units and specific_rows and source_relation in {
                "lead", "co", "joint"
            }:
                refined_collective_units.add(unit)
                for specific in specific_rows:
                    projected = deepcopy(specific)
                    projected["relation_hint"] = source_relation
                    projected["source_relation"] = str(
                        actor.get("source_relation") or source_relation
                    )
                    projected["evidence_grade"] = str(
                        specific.get("structured_source_evidence_grade") or "E1"
                    )
                    projected["knowledge_status"] = str(
                        specific.get("structured_source_knowledge_status")
                        or "approved"
                    )
                    projected["structured_relation_binding"] = {
                        "collective_actor": unit,
                        "specific_actor": str(
                            specific.get("normalized_unit")
                            or specific.get("text")
                            or ""
                        ),
                        "relation": source_relation,
                        "boundary": (
                            "集合责任只提供当前动作关系；具体主体来自同一"
                            "WorkItem 的受治理结构化来源，不向其他成员传播"
                        ),
                    }
                    projected_actors.append(projected)
                    specific_unit = space.canonical_unit(str(
                        projected.get("normalized_unit") or ""
                    )) or str(projected.get("normalized_unit") or "")
                    if specific_unit:
                        projected_specific_units.add(specific_unit)
                continue
            projected_actors.append(actor)

        if refined_collective_units:
            candidates = [
                candidate for candidate in candidates
                if (space.canonical_unit(str(candidate.get("unit") or ""))
                    or str(candidate.get("unit") or ""))
                not in refined_collective_units
            ]
            diagnostics["structured_specific_supersedes_collective"] = {
                "collectives": sorted(refined_collective_units),
                "specific_units": sorted(projected_specific_units),
            }

        # Merge each source actor by its own identity.  In particular, never
        # expand collection_mapping here: membership can recall a candidate but
        # cannot manufacture a current E1 responsibility for every member.
        # 同一单位可以先有中性的 ParticipationObservation，随后再经受限
        # 资格补全获得 LeadResponsibilityCall / ContributionCall。两者不是
        # 重复事实：前者只说明“参与当前动作”，后者才提供角色分支资格。
        # 若仍只按“单位 + relation_hint”去重，后写入的角色资格会被中性
        # 观察吞掉，造成资格模型已选中但后续台账看不到该单位。
        seen_runtime_actor_keys: set[tuple[str, str, str, str]] = set()
        for actor in projected_actors:
            actor_unit = str(actor.get("normalized_unit") or "").strip()
            current_call = (
                actor.get("current_responsibility_call")
                if isinstance(actor.get("current_responsibility_call"), dict)
                else {}
            )
            call_identity = str(
                current_call.get("call_id")
                or current_call.get("responsibility_contract")
                or "no-current-call"
            )
            actor_key = (
                space.canonical_unit(actor_unit) or actor_unit,
                str(actor.get("relation_hint") or ""),
                str(actor.get("structured_assignment_scope") or ""),
                call_identity,
            )
            if actor_key in seen_runtime_actor_keys:
                continue
            seen_runtime_actor_keys.add(actor_key)
            runtime_candidate = build_runtime_e1_candidate(
                space,
                actor=actor,
                obligation_text=str(work_item.get("obligation_text") or ""),
                evidence_refs=list(work_item.get("evidence_refs") or []),
                matched_concepts=by_type,
                target_role=role,
            )
            if runtime_candidate is None:
                continue
            runtime_roles = set(
                runtime_candidate["responsibilities"][0].get("可承担角色")
                or []
            )
            expected_role = "主办" if role == "lead" else "协办"
            if role is not None and expected_role not in runtime_roles:
                continue
            existing = next(
                (row for row in candidates if row.get("unit") == runtime_candidate["unit"]),
                None,
            )
            if existing is None:
                candidates.append(runtime_candidate)
            else:
                _merge_candidates(candidates, [runtime_candidate])
            diagnostics["runtime_e1_units"] = sorted(
                set(diagnostics.get("runtime_e1_units") or [])
                | {runtime_candidate["unit"]}
            )
        # 集合主体展开：当 WorkItem 存在 E1 集合地址（如"各部门按职责"）
        # 且具体单位有 approved 静态职责匹配当前动作/事件时，为这些具体
        # 单位追加 collective_matrix_current 当前证据路径。该路径派生 E2，
        # 使具体单位可过协办闸；集合占位符本身由后续压制逻辑在有具体
        # 单位过闸时被压制。仅协办角色启用，主办不适用。
        collective_matrix_expanded: set[str] = set()
        if role == "co":
            placeholders = {
                str(value)
                for value in (
                    (space.rules.get("占位符集合") or {}).get("集合") or {}
                )
                if str(value)
            }
            # 检测本 WorkItem 是否有集合 E1 协办地址（非 identity_only，
            # 且已产生 runtime-e1 候选）。
            collective_e1_co = False
            for actor in work_item.get("actors") or []:
                if not isinstance(actor, dict) or actor.get("identity_only"):
                    continue
                if str(actor.get("relation_hint") or "") != "co":
                    continue
                raw_unit = str(
                    actor.get("normalized_unit") or actor.get("text") or ""
                ).strip()
                actor_unit = space.canonical_unit(raw_unit) or raw_unit
                if actor_unit in placeholders:
                    collective_e1_co = True
                    break
            if collective_e1_co:
                # 概念匹配路径：只有通过动作与事件闭合召回的静态职责才
                # 能被集合地址展开；图检索/FTS 路径不展开。
                concept_recall_paths = {
                    "action_event",
                }
                for candidate in candidates:
                    unit = str(candidate.get("unit") or "")
                    if not unit or unit in placeholders:
                        continue
                    updated = False
                    for resp in candidate.get("responsibilities") or []:
                        if not isinstance(resp, dict):
                            continue
                        # 只展开嵌套职责知识编译出的静态职责，不展开 runtime-e1
                        rid = str(resp.get("职责ID") or "")
                        if rid.startswith("runtime-") or rid.startswith("topic-owner:") or rid.startswith("issuer-counterpart:"):
                            continue
                        if not is_runtime_valid(resp):
                            continue
                        # 移除协办角色过滤：让模型根据职责内容和文档上下文推断
                        resp_paths = set(resp.get("召回路径") or [])
                        if not (resp_paths & concept_recall_paths):
                            continue
                        if "collective_matrix_current" not in resp_paths:
                            resp["召回路径"] = sorted(
                                resp_paths | {"collective_matrix_current"}
                            )
                            updated = True
                    if updated:
                        candidate_paths = set(candidate.get("recall_paths") or [])
                        candidate["recall_paths"] = sorted(
                            candidate_paths | {"collective_matrix_current"}
                        )
                        collective_matrix_expanded.add(unit)
                if collective_matrix_expanded:
                    diagnostics["collective_matrix_expanded_units"] = sorted(
                        collective_matrix_expanded
                    )
        # 层级投影是跨角色共享的候选来源事实。即使源文关系是 co，区级
        # 对口单位仍可能因当前子事项的核心职责进入主办裁决；这里只把
        # “上级点名 -> 本级候选”的轨迹附到候选，绝不改变角色资格。
        projection_by_unit: dict[str, list[dict[str, Any]]] = {}
        for actor in work_item.get("actors") or []:
            projection = actor.get("hierarchy_projection") or {}
            target = space.canonical_unit(
                str(projection.get("target_actor") or "")
            )
            if not target or projection.get("role_effect") != "candidate_only":
                continue
            projection_by_unit.setdefault(target, []).append({
                **dict(projection),
                "source_relation": str(actor.get("source_relation") or ""),
                "source_explicit": bool(actor.get("source_explicit")),
                "evidence_refs": list(actor.get("evidence_refs") or []),
            })
        attached_projection_units: set[str] = set()
        for candidate in candidates:
            unit = space.canonical_unit(str(candidate.get("unit") or ""))
            projections = projection_by_unit.get(unit) or []
            if not projections:
                continue
            candidate["actor_projections"] = projections
            attached_projection_units.add(unit)
        if projection_by_unit:
            diagnostics["hierarchy_projection_units"] = sorted(projection_by_unit)
            diagnostics["unattached_hierarchy_projection_units"] = sorted(
                set(projection_by_unit) - attached_projection_units
            )
        matrix_policy = (
            (space.rules.get("角色语义边界") or {}).get("正式分工表投影")
            or {}
        )
        if matrix_policy.get("启用"):
            matrix_scopes = {
                str(value)
                for value in matrix_policy.get("适用范围") or []
                if str(value)
            }
            structured_units: set[str] = set()
            for actor in work_item.get("actors") or []:
                if actor.get("identity_only"):
                    continue
                assignment_scope = str(
                    actor.get("structured_assignment_scope") or ""
                )
                if not assignment_scope or (
                    matrix_scopes and assignment_scope not in matrix_scopes
                ):
                    continue
                relation = str(actor.get("relation_hint") or "")
                if role == "lead" and relation not in {"lead", "joint"}:
                    continue
                if role == "co" and relation not in {"co", "joint"}:
                    continue
                unit = space.canonical_unit(
                    str(actor.get("normalized_unit") or "")
                )
                if unit:
                    structured_units.add(unit)
            if structured_units:
                candidates = [
                    candidate for candidate in candidates
                    if str(candidate.get("unit") or "") in structured_units
                ]
                diagnostics["formal_matrix_closed_candidates"] = sorted(
                    structured_units
                )
        # 责任表/源事实是候选的当前适用范围，而不是一条普通职责词面。
        # 把它挂到候选上，后续布尔资格门才能区分“本区当前任务”和“仅市级
        # 平行任务”；完整源事实仍保留在 WorkItem 与审计台账中。
        source_facts_by_unit: dict[str, list[dict[str, Any]]] = defaultdict(list)
        for actor in work_item.get("actors") or []:
            if not isinstance(actor, dict) or not actor.get("structured_source_fact"):
                continue
            raw_unit = str(
                actor.get("normalized_unit") or actor.get("text") or ""
            ).strip()
            unit = space.canonical_unit(raw_unit) or raw_unit
            if not unit:
                continue
            source_facts_by_unit[unit].append({
                "scope": str(actor.get("structured_assignment_scope") or ""),
                "kind": str(actor.get("structured_source_fact_kind") or ""),
                "relation": str(actor.get("relation_hint") or ""),
                "grade": str(actor.get("structured_source_evidence_grade") or ""),
                "status": str(
                    actor.get("structured_source_knowledge_status") or ""
                ),
                "parse_status": str(
                    actor.get("structured_source_parse_status") or ""
                ),
            })
        for candidate in candidates:
            unit = space.canonical_unit(str(candidate.get("unit") or ""))
            facts = source_facts_by_unit.get(unit) or []
            if facts:
                candidate["structured_source_facts"] = facts
                candidate["structured_assignment_scopes"] = sorted({
                    fact["scope"] for fact in facts if fact.get("scope")
                })
        # 动作安全网：当所有强通道（明示主体、动作+事件、规则、对口）
        # 合计候选不足时，补充少量纯动作候选。这些候选标记为
        # action_only_supplementary，证据等级为 E3，只能保留为召回。
        # graph_exact 属于检索通道，不计入强通道候选数。
        strong_channel_count = sum(
            1 for c in candidates
            if "graph_exact" not in (c.get("recall_paths") or [])
        )
        if (
            role == "co"
            and strong_channel_count < 3
            and not diagnostics.get("formal_matrix_closed_candidates")
            and not diagnostics.get("closed_actor_rule_candidates")
        ):
            action_ids = by_type.get("动作", [])
            if action_ids:
                action_hits: set[str] = set()
                for concept_id in action_ids:
                    action_hits |= set(
                        space.concept_to_responsibilities.get(concept_id, ())
                    )
                role_eligible = set()
                for rid in action_hits:
                    resp = space.responsibility_by_id.get(rid)
                    if not resp:
                        continue
                    if not is_runtime_valid(resp):
                        continue
                    if is_recall_only(resp):
                        continue
                    # 移除协办角色过滤：所有有效职责都进入候选，模型运行时判断
                    role_eligible.add(rid)
                existing_units = {
                    str(c.get("unit") or "") for c in candidates
                }
                supplementary: list[dict[str, Any]] = []
                by_unit_supp: dict[str, list[str]] = defaultdict(list)
                for rid in role_eligible:
                    org_node = space.responsibility_to_org.get(rid)
                    if not org_node:
                        continue
                    unit = org_node.removeprefix("org:")
                    if unit in existing_units:
                        continue
                    by_unit_supp[unit].append(rid)
                for unit, resp_ids in sorted(
                    by_unit_supp.items(),
                    key=lambda item: -len(item[1]),
                )[:5]:
                    resp_list = []
                    for rid in resp_ids:
                        resp = space.responsibility_by_id.get(rid)
                        if not resp:
                            continue
                        resp_copy = dict(resp)
                        resp_copy["召回路径"] = ["action_only_supplementary"]
                        resp_list.append(resp_copy)
                    supplementary.append({
                        "unit": unit,
                        "responsibilities": resp_list,
                        "recall_paths": ["action_only_supplementary"],
                        "retrieval_only": True,
                    })
                if supplementary:
                    _merge_candidates(candidates, supplementary)
                    diagnostics["action_only_supplementary_count"] = len(
                        supplementary
                    )
        excluded = excluded_units or set()
        if excluded:
            candidates = [
                candidate for candidate in candidates
                if str(candidate.get("unit") or "") not in excluded
            ]
        diagnostics["excluded_by_prior_phase"] = sorted(excluded)
        channel_paths = {
            "原文明示责任": {
                "e1_explicit", "actor_rule", "actor_resolution",
                "inline_responsibility_row", "attachment_current_input",
            },
            "法定职责闭合": {
                "action_event", "action_object", "action_deliverable",
            },
            "协调机制激活": {
                "governed_rule", "collective_matrix_current",
            },
            "组织关系投影": {
                "issuer_counterpart", "issuer_counterpart_duty_closed",
                "issuer_counterpart_identity_only",
                "explicit_responsibility_via_counterpart",
            },
        }
        diagnostics["候选通道"] = {
            channel: sorted({
                str(candidate.get("unit") or "")
                for candidate in candidates
                if set(candidate.get("recall_paths") or []) & paths
                and str(candidate.get("unit") or "")
            })
            for channel, paths in channel_paths.items()
        }
        diagnostics["候选通道边界"] = (
            "四个通道只生成候选和证据；主办、协办分别裁决。"
            "没有闭合证据时保留复核，不强制输出非空角色。"
        )
        # 构建动作角色倾向查找表：从概念词表中提取所有动作概念的角色倾向
        action_tendencies = {
            cid: {
                "主办倾向": float(rt.get("主办倾向", 0.5)),
                "协办倾向": float(rt.get("协办倾向", 0.5)),
                "中性": bool(rt.get("中性", False)),
                "共同主办可能": bool(rt.get("共同主办可能", False)),
                "独立义务": rt.get("独立义务", ""),
                "角色反转条件": rt.get("角色反转条件", ""),
                "裁决需结合": rt.get("裁决需结合", []),
            }
            for cid, concept in space.concept_by_id.items()
            if concept.get("概念类型") == "动作"
            and isinstance(concept.get("角色倾向"), dict)
            for rt in [concept["角色倾向"]]
        }
        spaces.append({
            "role_branch": role or "shared_audit",
            "ontology_contract": contract_receipt(
                space.runtime_contract("retrieval")
            ),
            "work_item_id": str(work_item.get("work_item_id") or ""),
            "obligation_text": work_item.get("obligation_text"),
            "matched_concepts": by_type,
            "action_tendencies": action_tendencies,
            "coordination_mechanisms": mechanism_context,
            "scope_context": scope_context,
            "candidates": candidates,
            "recall_diagnostics": diagnostics,
            "evidence_refs": list(work_item.get("evidence_refs") or []),
        })
    return spaces


def _merge_candidates(
    candidates: list[dict[str, Any]],
    additions: list[dict[str, Any]],
) -> None:
    """按单位合并多条召回路径，保留每条职责的独立溯源。"""
    by_unit = {
        str(candidate.get("unit") or ""): candidate for candidate in candidates
    }
    for addition in additions:
        unit = str(addition.get("unit") or "")
        existing = by_unit.get(unit)
        if existing is None:
            candidates.append(addition)
            by_unit[unit] = addition
            continue
        existing_responsibilities = existing.setdefault("responsibilities", [])
        known_by_id = {
            str(item.get("职责ID")): item
            for item in existing_responsibilities
            if str(item.get("职责ID"))
        }
        for item in addition.get("responsibilities") or []:
            responsibility_id = str(item.get("职责ID") or "")
            current = known_by_id.get(responsibility_id)
            if current is None:
                existing_responsibilities.append(item)
                if responsibility_id:
                    known_by_id[responsibility_id] = item
                continue
            # 同一职责可能同时从概念图和对象检索命中。职责事实只保留
            # 一份，但当前 WorkItem 的闭合证据必须合并，否则先到达的
            # action_event 路径会吞掉后到达的 action_object 路径。
            current["召回路径"] = sorted(set(
                current.get("召回路径") or []
            ) | set(item.get("召回路径") or []))
            for key in ("当前对象闭合", "当前交付物闭合"):
                current[key] = bool(current.get(key) or item.get(key))
            for key in (
                "当前程序阶段闭合",
                "已发布权责对象闭合",
            ):
                current[key] = bool(current.get(key) or item.get(key))
            # 同一权责函数可能先从 GraphRAG 以仅召回形态到达，随后由
            # proof-v2 对当前 WorkItem 完成对象、阶段和边界闭合。合并时
            # 必须保留后者的证明载荷，否则候选虽留下证明路径，却仍被
            # 编译成 E3 仅召回记录。
            if item.get("当前责任调用") or item.get("权责函数证明"):
                for key in (
                    "能力用途",
                    "权限性质",
                    "可承担角色",
                    "运行时证据",
                    "当前责任调用",
                    "权责函数证明",
                    "权责来源证据",
                ):
                    if item.get(key) is not None:
                        current[key] = item[key]
            if item.get("GraphRAG证据"):
                current["GraphRAG证据"] = item["GraphRAG证据"]
            current["仅召回"] = bool(
                current.get("仅召回", False) and item.get("仅召回", False)
            )
        existing["recall_paths"] = sorted(set(
            existing.get("recall_paths") or []
        ) | set(addition.get("recall_paths") or []))
        existing["retrieval_only"] = bool(
            existing.get("retrieval_only", False)
            and addition.get("retrieval_only", False)
        )
        existing["graph_rag_evidence"] = [
            *(existing.get("graph_rag_evidence") or []),
            *(addition.get("graph_rag_evidence") or []),
        ]
        authority_proofs = [
            proof
            for proof in [
                *(existing.get("authority_function_proofs") or []),
                *(addition.get("authority_function_proofs") or []),
            ]
            if isinstance(proof, dict)
        ]
        existing["authority_function_proofs"] = list({
            str(proof.get("函数ID") or ""): proof
            for proof in authority_proofs
            if str(proof.get("函数ID") or "")
        }.values())


def _graph_rag_candidates(
    space: KnowledgeSpace,
    query: dict[str, Any],
) -> list[dict[str, Any]]:
    """Project GraphRAG hits into the existing candidate contract.

    Exact graph paths preserve their typed relation.  FTS-only hits are marked
    recall-only and therefore cannot pass a deterministic role gate by
    themselves; the adjudicator receives their boundary evidence for review.
    """
    by_unit: dict[str, dict[str, Any]] = {}
    channels = query.get("channels") or {}
    role_name = (
        "主办" if query.get("role_branch") == "lead"
        else "协办" if query.get("role_branch") == "co"
        else ""
    )
    channel_rows = {
        "graph_exact": channels.get("graph_exact") or [],
        "responsibility_fts": channels.get("responsibility_fts") or [],
        "source_fts": channels.get("source_fts") or [],
        "vector": (channels.get("vector") or {}).get("hits") or [],
    }
    for channel_name, hits in channel_rows.items():
        for hit in hits:
            unit = space.canonical_unit(str(hit.get("unit") or ""))
            if not unit:
                continue
            is_source_hit = (
                channel_name == "source_fts"
                or (
                    channel_name == "vector"
                    and hit.get("document_kind") == "source"
                )
            )
            if is_source_hit:
                source_id = str(hit.get("source_id") or "")
                prefix = "source-vector" if channel_name == "vector" else "source-rag"
                responsibility_id = f"{prefix}:{source_id}:{role_name or 'audit'}"
                record = {
                    "职责ID": responsibility_id,
                    "单位简称": unit,
                    "职责原文": str(hit.get("text") or ""),
                    "能力用途": "一般能力",
                    "权限性质": [],
                    "可承担角色": [role_name] if role_name else ["主办", "协办"],
                    "适用条件": [],
                    "不适用条件": [],
                    "是否有效": False,
                    "运行时证据": {
                        "locator": str(hit.get("anchor") or ""),
                        "quote": str(hit.get("text") or ""),
                        "source_ref": source_id,
                    },
                }
            else:
                responsibility_id = str(hit.get("responsibility_id") or "")
                record = space.responsibility_by_id.get(responsibility_id)
                if not record:
                    continue
            legacy_recall_only = is_recall_only(record)
            row = by_unit.setdefault(unit, {
                "unit": unit,
                "responsibilities": [],
                "recall_paths": [],
                "retrieval_only": True,
                "graph_rag_evidence": [],
            })
            recall_path = (
                channel_name
            )
            graph_qualified = (
                channel_name == "graph_exact"
                and hit.get("qualification") == "action_scope_same_responsibility"
                and not legacy_recall_only
            )
            semantic_qualified = (
                channel_name == "responsibility_fts"
                and hit.get("qualification")
                in {
                    "action_object_same_responsibility",
                    "action_deliverable_same_responsibility",
                    "action_responsibility_topic_same_responsibility",
                }
                and not legacy_recall_only
            )
            closure_path = {
                "action_object_same_responsibility": "action_object",
                "action_deliverable_same_responsibility": "action_deliverable",
                "action_responsibility_topic_same_responsibility": (
                    "action_responsibility_topic"
                ),
            }.get(str(hit.get("qualification") or ""))
            retrieval_only = not (graph_qualified or semantic_qualified)
            projected_paths = [recall_path]
            if closure_path:
                projected_paths.append(closure_path)
            projected = {
                **record,
                "召回路径": projected_paths,
                "当前对象闭合": bool(hit.get("matched_business_objects")),
                "当前交付物闭合": bool(hit.get("matched_deliverables")),
                "当前责任主题闭合": bool(
                    hit.get("matched_responsibility_topics")
                ),
                "GraphRAG证据": {
                    key: hit.get(key)
                    for key in (
                        "channel", "graph_paths", "qualification", "rank", "applicable",
                        "inapplicable", "anchor", "retrieval_only", "source_id",
                        "section", "governance_status", "document_kind", "distance",
                        "matched_action_concepts", "matched_business_objects",
                        "matched_deliverables",
                        "matched_responsibility_topics",
                    )
                    if hit.get(key) is not None
                },
                # 只有同一职责内的动作×事件或动作×显著对象/交付物闭合，
                # 才能把检索命中升级为裁决候选。单边图命中、原文块和向量
                # 相似仍然只能扩大候选，不能直接跨越角色闸门。
                "仅召回": retrieval_only,
                "旧职责单元仅召回": legacy_recall_only,
            }
            if legacy_recall_only:
                # 旧 GENERAL_CAPABILITY 等历史关系不再把静态摘要伪装成
                # 角色可承担性；保留原文和召回路径供模型理解边界、供审计
                # 追踪，但资格只能由新权责单元/当前责任证据另行闭合。
                projected["可承担角色"] = []
                projected["仅召回"] = True
                projected["职责资格"] = "仅召回"
            known = {
                str(value.get("职责ID") or "")
                for value in row["responsibilities"]
            }
            if responsibility_id not in known:
                row["responsibilities"].append(projected)
            row["recall_paths"].extend(projected_paths)
            row["retrieval_only"] = bool(
                row["retrieval_only"] and retrieval_only
            )
            row["graph_rag_evidence"].append(projected["GraphRAG证据"])
    for row in by_unit.values():
        row["recall_paths"] = sorted(set(row["recall_paths"]))
    return list(by_unit.values())


def _authority_graph_candidates(
    space: KnowledgeSpace,
    query: dict[str, Any],
    *,
    role: str | None,
    work_item: dict[str, Any] | None = None,
) -> list[dict[str, Any]]:
    """Project exact published authority hits into semantic candidates.

    The authority fact proves only that a governed organization owns a
    source-grounded authority over the matched object.  It never determines a
    runtime role.  Approximate-object and jurisdiction-rejected hits remain in
    GraphRAG diagnostics and are deliberately excluded here.
    """

    policy = space.authority_runtime_policy
    if not bool(policy.get("启用")) or role not in {"lead", "co"}:
        return []
    role_name = "主办" if role == "lead" else "协办"
    relation_field = "主办关系" if role == "lead" else "协办关系"
    exact_path = str(policy.get("精确对象路径") or "").strip()
    stage_path = str(policy.get("阶段闭合路径") or "").strip()
    mappings = policy.get("权责性质映射") or {}
    hits = (
        ((query.get("channels") or {}).get("authority_proof_shadow") or {})
        .get("hits")
        or []
    )
    by_semantics: dict[tuple[str, str, tuple[str, ...], tuple[str, ...]], dict[str, Any]] = {}
    for hit in hits:
        if hit.get("qualification") == "对象命中但辖域边界未满足":
            continue
        if hit.get("qualification") == "对象仅从当前义务原文补回且权责单位未明示，仅召回":
            continue
        if hit.get("object_match") not in {
            "对象ID一致",
            "对象词面精确一致",
            "交付成果词面精确一致",
        }:
            continue
        unit = space.canonical_unit(str(hit.get("unit") or ""))
        authority = str(hit.get("authority") or "").strip()
        mapping = mappings.get(authority) or {}
        relation = str(mapping.get(relation_field) or "").strip()
        required_intents = {
            str(value).strip()
            for value in mapping.get("主办办理意图") or []
            if str(value).strip()
        } if role == "lead" else set()
        if required_intents:
            current_intents = {
                str(value.get("text") or value.get("concept_id") or "").strip()
                if isinstance(value, dict) else str(value).strip()
                for value in (work_item or {}).get("intent") or []
            }
            if not current_intents & required_intents:
                continue
        authority_id = str(hit.get("authority_unit_id") or "").strip()
        if not unit or not relation or not authority_id or not exact_path:
            continue
        objects = tuple(sorted(
            str(value) for value in hit.get("matched_objects") or [] if str(value)
        ))
        stages = tuple(sorted(
            str(value) for value in hit.get("stages") or [] if str(value)
        ))
        key = (unit, authority, objects, stages)
        if key in by_semantics:
            continue
        stage_closed = hit.get("qualification") in {
            "对象与程序阶段闭合",
            "交付成果与程序阶段闭合",
        }
        recall_paths = [exact_path]
        if stage_closed and stage_path:
            recall_paths.append(stage_path)
        evidence = {
            "locator": str(hit.get("anchor") or ""),
            "quote": str(hit.get("evidence_quote") or ""),
            "source_ref": authority_id,
        }
        responsibility = {
            "职责ID": authority_id,
            "单位简称": unit,
            "职责原文": str(hit.get("evidence_quote") or ""),
            "能力用途": semantic_projection({"职责关系": relation})["能力用途"],
            "权限性质": semantic_projection({"职责关系": relation})["权限性质"],
            "可承担角色": [role_name],
            "适用条件": [],
            "不适用条件": [],
            "是否有效": True,
            "召回路径": recall_paths,
            "当前对象闭合": True,
            "当前程序阶段闭合": stage_closed,
            "已发布权责对象闭合": True,
            "仅召回": False,
            "运行时证据": evidence,
            "GraphRAG证据": {
                key: hit.get(key)
                for key in (
                    "authority_unit_id", "authority", "matched_objects",
                    "stages", "jurisdiction", "exclusions", "qualification",
                    "object_match", "evidence_quote", "anchor",
                    "object_evidence_mode",
                )
                if hit.get(key) not in (None, "", [])
            },
        }
        by_semantics[key] = {
            "unit": unit,
            "responsibilities": [responsibility],
            "recall_paths": recall_paths,
            "retrieval_only": False,
            "graph_rag_evidence": [responsibility["GraphRAG证据"]],
        }
    return list(by_semantics.values())


def _authority_function_candidates(
    space: KnowledgeSpace,
    *,
    work_item: dict[str, Any],
    role: str | None,
    counterpart_projection: dict[str, Any] | None = None,
) -> list[dict[str, Any]]:
    """把 proof-v2 中已闭合的权责函数接入当前候选台账。

    这是唯一从编译权责函数进入正式 runtime 的窄入口：

    * 只接受 ``证明闭合`` 且用途为 ``角色证明`` 的函数；
    * 对象、阶段、排除条件和职责来源均由 ``AuthorityFunctionEngine``
      确定性检查，方向性函数不会升级；
    * 主办接受当前主体明确绑定，或已发布且唯一的市区对口当前办理绑定；
      市区对口只补主体维度，不能替代对象、阶段或官网权责证明；
    * 协办只接受标记为“法定独立贡献”的权威来源，并要求当前义务、
      对象或成果、阶段、辖域和排除边界同时闭合，再编译为
      ContributionCall；一般静态职责仍不能自动成为协办。

    该函数不创建单位、不读取 Gold、不使用相似度或排序，只投影已发布
    权责函数的证明回执，供 L4 资格门和 function-first 裁决消费。
    """
    if role not in {"lead", "co"} or space.authority_function_engine is None:
        return []
    proof_work_item = dict(work_item)
    if counterpart_projection:
        proof_work_item["_governed_counterpart_projection"] = dict(
            counterpart_projection
        )
    executions = space.authority_function_engine.execute(
        space.authority_function_engine.compile_fact(proof_work_item)
    )
    policy = space.authority_runtime_policy
    mappings = policy.get("权责性质映射") or {}
    by_unit: dict[str, dict[str, Any]] = {}
    for execution in executions:
        if str(execution.get("函数用途") or "") != "角色证明":
            continue
        nature = str(execution.get("权责性质") or "").strip()
        mapping = mappings.get(nature) or {}
        relation_key = "主办关系" if role == "lead" else "协办关系"
        relation = str(mapping.get(relation_key) or "").strip()
        if not relation:
            continue
        if role == "lead":
            if not execution.get("证明闭合"):
                continue
            # 法规和政策来源先用于协办独立贡献证明；既有主办路径只消费
            # 已发布政府官网职能，保证本轮接入对主办零漂移。
            if str(execution.get("来源类型") or "") != "政府官网主要职能":
                continue
        else:
            contribution_closed = bool(
                str(execution.get("知识用途") or "") == "法定独立贡献"
                and execution.get("当前义务成立")
                and (
                    execution.get("对象闭合")
                    or execution.get("交付成果闭合")
                )
                and execution.get("程序阶段闭合")
                and execution.get("辖域闭合")
                and execution.get("排除检查通过")
                and relation in {"独立执行", "必要输入", "专业审核", "属地实施"}
            )
            if not contribution_closed:
                continue
        unit = space.canonical_unit(str(execution.get("单位") or "")) or str(
            execution.get("单位") or ""
        ).strip()
        if not unit:
            continue
        source_evidence = {
            "locator": str(
                (execution.get("职责依据") or [{}])[0].get("原文位置") or ""
            ),
            "quote": str(
                (execution.get("职责依据") or [{}])[0].get("证据片段") or ""
            ),
            "source_ref": str(
                (execution.get("职责依据") or [{}])[0].get("来源原文ID") or ""
            ),
            "evidence_kind": "published_authority_function",
        }
        current_evidence = next((
            dict(row) for row in work_item.get("evidence_refs") or []
            if isinstance(row, dict) and str(row.get("quote") or "").strip()
        ), {})
        evidence = current_evidence or source_evidence
        paths = ["authority_function_proof", "authority_object_exact"]
        if execution.get("程序阶段闭合"):
            paths.append("authority_object_stage_closed")
        if role == "co":
            paths.extend([
                "authority_function_contribution",
                "current_responsibility_call",
            ])
        contribution_type = {
            "独立执行": "独立执行",
            "专业审核": "法定审核",
            "必要输入": "必要输入",
            "属地实施": "属地实施",
        }.get(relation)
        responsibility = {
            "职责ID": str(execution.get("函数ID") or ""),
            "单位简称": unit,
            "职责原文": evidence["quote"],
            "能力用途": "责任能力",
            "权限性质": [relation],
            "可承担角色": ["主办" if role == "lead" else "协办"],
            "适用条件": [],
            "不适用条件": [],
            "是否有效": True,
            "召回路径": paths,
            "当前对象闭合": bool(execution.get("对象闭合")),
            "当前交付物闭合": bool(execution.get("交付成果闭合")),
            "当前程序阶段闭合": bool(execution.get("程序阶段闭合")),
            "已发布权责对象闭合": bool(execution.get("对象闭合")),
            "仅召回": False,
            "运行时证据": evidence,
            "权责函数证明": execution,
            "当前责任调用": {
                "current": True,
                "evidence_grade": "E2",
                "source_mode": (
                    "authority_function_proof"
                    if role == "lead" else "authority_function_contribution"
                ),
                "responsibility_contract": (
                    "AuthorityFunctionProof" if role == "lead" else "ContributionCall"
                ),
                "contribution_type": contribution_type if role == "co" else None,
                "call_id": (
                    f"authority-call:{execution.get('事项ID')}:{execution.get('函数ID')}"
                ),
                "evidence": current_evidence if role == "co" else None,
                "local_relation_verified": True,
            },
            "权责来源证据": source_evidence,
        }
        row = by_unit.setdefault(unit, {
            "unit": unit,
            "responsibilities": [],
            "recall_paths": [],
            "retrieval_only": False,
            "graph_rag_evidence": [],
            "authority_function_proofs": [],
        })
        row["responsibilities"].append(responsibility)
        row["recall_paths"] = sorted(set(row["recall_paths"]) | set(paths))
        row["authority_function_proofs"].append(execution)
    return list(by_unit.values())


def _work_item_rule_text(work_item: dict[str, Any]) -> str:
    """把 WorkItem 已抽取的业务事实组成规则事件范围。"""
    values: list[str] = [str(work_item.get("obligation_text") or "")]
    for key in (
        "intent", "actions", "objects", "scopes", "requested_change",
        "purpose", "deliverables", "process_stage", "jurisdiction",
        "constraints", "actors",
    ):
        value = work_item.get(key)
        if isinstance(value, dict):
            values.extend(str(item) for item in value.values())
        elif isinstance(value, list):
            for item in value:
                if isinstance(item, dict):
                    values.extend(str(value) for value in item.values())
                else:
                    values.append(str(item))
        elif value:
            values.append(str(value))
    return "\n".join(value for value in values if value)


def _active_processing_modes(
    space: KnowledgeSpace,
    work_item: dict[str, Any],
    *,
    processing_mode: str = "",
) -> set[str]:
    intent_ids = {
        str(row.get("concept_id") or "")
        for row in work_item.get("intent") or []
        if isinstance(row, dict)
    }
    intent_ids |= {
        value.partition(":")[2] for value in intent_ids if ":" in value
    }
    normalized_mode = str(processing_mode or "").strip()
    return {
        str(mode.get("id") or "")
        for mode in space.processing_rules.get("processing_modes") or []
        if (
            intent_ids
            & {str(value) for value in mode.get("l1_intents") or []}
        )
        or (
            normalized_mode
            and normalized_mode == str(mode.get("id") or "")
        )
    }


def _match_governed_term_groups(
    rule: dict[str, Any],
    *,
    document_title: str,
    document_text: str,
    event_text: str,
) -> tuple[bool, dict[str, list[str]]]:
    """执行规则 JSON 声明的 all/any 条件组，不解释业务词义。"""
    combined = f"{document_text}\n{event_text}"
    evidence: dict[str, list[str]] = {}
    for key, raw_values in rule.items():
        if not key.endswith("_terms") or not isinstance(raw_values, list):
            continue
        values = [str(value) for value in raw_values if str(value)]
        if not values:
            continue
        if key.startswith("title_"):
            scope = document_title
            group = key.removeprefix("title_")
        elif key.startswith("document_"):
            scope = document_text
            group = key.removeprefix("document_")
        elif key.startswith("event_"):
            scope = event_text
            group = key.removeprefix("event_")
        else:
            scope = combined
            group = key
        matched = [value for value in values if value in scope]
        evidence[key] = matched
        if "exclusion" in group or group.startswith("exclude_"):
            if matched:
                return False, evidence
        elif group.startswith("all_") and len(matched) != len(values):
            return False, evidence
        elif group.startswith("any_") and not matched:
            return False, evidence

    # 少数综合事项需要“至少命中 N 个不同业务词面”。计数逻辑是通用的，
    # 具体词面、作用域、阈值和是否为硬门槛全部由知识配置声明。
    scopes = {
        "title": document_title,
        "document": document_text,
        "event": event_text,
        "combined": combined,
    }
    for index, raw_group in enumerate(rule.get("minimum_match_groups") or []):
        if not isinstance(raw_group, dict):
            continue
        group_id = str(raw_group.get("id") or f"group_{index + 1}")
        scope_name = str(raw_group.get("scope") or "combined")
        scope = scopes.get(scope_name, combined)
        terms = [
            str(value) for value in raw_group.get("terms") or [] if str(value)
        ]
        matched = sorted({value for value in terms if value in scope})
        evidence[f"minimum:{group_id}"] = matched
        minimum = max(0, int(raw_group.get("minimum") or 0))
        if raw_group.get("required", True) and len(matched) < minimum:
            return False, evidence
    return True, evidence


def _unit_is_explicit(
    space: KnowledgeSpace,
    unit: str,
    document_text: str,
    rule: dict[str, Any],
) -> bool:
    surfaces = {
        str(rule.get("candidate_unit") or ""),
        *(str(value) for value in rule.get("candidate_aliases") or []),
        *(
            surface
            for surface, canonical in space.unit_aliases.items()
            if canonical == unit
        ),
    }
    surfaces.update(
        surface
        for surface, relations in space.counterpart_relations_by_surface.items()
        if any(
            (space.canonical_unit(str(relation.get("to_org") or ""))
             or str(relation.get("to_org") or "")) == unit
            for relation in relations
        )
    )
    return any(surface and surface in document_text for surface in surfaces)


def governed_rule_candidates(
    space: KnowledgeSpace,
    *,
    packet: dict[str, Any],
    work_item: dict[str, Any],
    matched_concepts: dict[str, list[str]],
    role: str | None,
    document_text: str,
    document_title: str,
) -> tuple[list[dict[str, Any]], dict[str, Any]]:
    """把已治理场景规则编译为当前 WorkItem 的可审计职责候选。

    本函数只执行数据声明的范围和条件，不在代码中决定部门、
    业务关系或主协办结论。
    """
    event_text = _work_item_rule_text(work_item)
    active_scenes = _active_processing_modes(
        space,
        work_item,
        processing_mode=str(packet.get("processing_mode") or ""),
    )
    actors = {
        space.canonical_unit(str(row.get("normalized_unit") or row.get("text") or ""))
        or str(row.get("normalized_unit") or row.get("text") or "").strip()
        for row in work_item.get("actors") or []
        if isinstance(row, dict)
        and not row.get("identity_only")
        and str(row.get("normalized_unit") or row.get("text") or "").strip()
    }
    candidates: list[dict[str, Any]] = []
    activated: list[dict[str, Any]] = []
    collective_profiles = {
        str(profile.get("id") or ""): profile
        for profile in (
            space.collective_subject_catalog
        )
        if isinstance(profile, dict) and str(profile.get("id") or "")
    }
    unresolved_collective_profiles: list[dict[str, str]] = []
    skipped_rules: list[dict[str, Any]] = []
    # 普通“发文单位对口”规则要求唯一发文机关。联合署名时，不能把每个
    # 发文机关各自的区级对口都编译成主办候选；多发文的专门投影规则若要
    # 允许并列，必须在知识规则中显式声明 allow_multiple_issuer_close=true。
    resolved_issuer_keys: set[tuple[str, str]] = set()
    for identity in _document_issuer_identities(space, packet):
        resolved_unit, resolved_relation = space.resolve_counterpart(
            str(identity.get("surface") or ""),
            work_item_text=event_text,
        )
        if resolved_unit and isinstance(resolved_relation, dict):
            resolved_issuer_keys.add((
                str(resolved_unit),
                str(resolved_relation.get("relation_id") or ""),
            ))
    multiple_issuers = len(resolved_issuer_keys) > 1
    for group in space.processing_rules.get("governed_rule_groups") or []:
        for rule in group.get("rules") or []:
            if not isinstance(rule, dict):
                continue
            target_role = str(rule.get("target_role") or "co")
            owner_target_role = str(rule.get("owner_target_role") or "").strip()
            supported_roles = {target_role}
            if owner_target_role:
                supported_roles.add(owner_target_role)
            if role is not None and role not in supported_roles:
                continue
            if (
                target_role == "lead"
                and multiple_issuers
                and rule.get("requires_unique_issuer")
                and not rule.get("allow_multiple_issuer_close")
            ):
                skipped_rules.append({
                    "rule_id": str(rule.get("id") or ""),
                    "reason": "multiple_issuers_not_unique",
                })
                continue
            allowed_scenes = {
                str(value) for value in rule.get("processing_modes") or []
            }
            if allowed_scenes:
                if active_scenes and not (allowed_scenes & active_scenes):
                    continue
                if not active_scenes and not rule.get("allow_when_scene_unknown"):
                    continue
            matched, term_evidence = _match_governed_term_groups(
                rule,
                document_title=document_title,
                document_text=document_text,
                event_text=event_text,
            )
            if not matched:
                continue
            profile_id = str(
                rule.get("collective_actor_profile_id") or ""
            ).strip()
            profile = collective_profiles.get(profile_id) if profile_id else None
            if profile_id and profile is None:
                unresolved_collective_profiles.append({
                    "rule_id": str(rule.get("id") or ""),
                    "collective_actor_profile_id": profile_id,
                })
                continue
            candidate_specs: list[dict[str, str]] = []
            if role is None or target_role == role:
                raw_units = [
                    str((profile or {}).get("candidate_unit") or "").strip(),
                    str(rule.get("candidate_unit") or "").strip(),
                ]
                raw_units.extend(
                    str(value) for value in rule.get("candidate_units") or []
                )
                candidate_specs.extend({
                    "raw_unit": raw_unit,
                    "target_role": target_role,
                    "responsibility_relation": str(
                        rule.get("responsibility_relation") or ""
                    ),
                    "independent_action": str(rule.get("independent_action") or ""),
                    "decision_effect": str(rule.get("decision_effect") or ""),
                    "projection_kind": "candidate",
                } for raw_unit in dict.fromkeys(
                    value for value in raw_units if value
                ))
            if (
                owner_target_role
                and (role is None or owner_target_role == role)
                and str(rule.get("owner_unit") or "").strip()
            ):
                candidate_specs.append({
                    "raw_unit": str(rule.get("owner_unit") or "").strip(),
                    "target_role": owner_target_role,
                    "responsibility_relation": str(
                        rule.get("owner_responsibility_relation") or ""
                    ),
                    "independent_action": str(rule.get("owner_action") or ""),
                    "decision_effect": str(
                        rule.get("owner_decision_effect") or "candidate_only"
                    ),
                    "projection_kind": "mechanism_owner",
                })
            for candidate_spec in candidate_specs:
                raw_unit = candidate_spec["raw_unit"]
                candidate_target_role = candidate_spec["target_role"]
                unit = space.canonical_unit(raw_unit) or raw_unit
                if unit in {
                    str(value) for value in packet.get("suppressed_collective_units") or []
                }:
                    continue
                if rule.get("candidate_must_be_explicit_in_document") and not (
                    unit in actors or _unit_is_explicit(space, unit, document_text, rule)
                ):
                    continue
                if rule.get("candidate_must_be_current_actor"):
                    component_forms = {
                        str(value).strip()
                        for value in (profile or {}).get("actor_component_forms") or []
                        if str(value).strip()
                    }
                    current_actor_match = unit in actors or any(
                        actor != unit
                        and any(actor.endswith(form) for form in component_forms)
                        for actor in actors
                    )
                    if not current_actor_match:
                        skipped_rules.append({
                            "rule_id": str(rule.get("id") or ""),
                            "reason": "candidate_not_current_work_item_actor",
                        })
                        continue
                relation = space.runtime_relation_ids.get(
                    candidate_spec["responsibility_relation"],
                    "核心动作" if candidate_target_role == "lead"
                    else "独立执行",
                )
                action_ids = sorted({
                    str(value)
                    for key in space.action_types
                    for value in matched_concepts.get(key) or []
                })
                scope_ids = sorted({
                    str(value)
                    for key in space.scope_types
                    for value in matched_concepts.get(key) or []
                })
                conditions: list[dict[str, list[str]]] = []
                if action_ids:
                    conditions.append({"来文需命中动作概念": action_ids})
                if scope_ids:
                    conditions.append({"来文需命中事件概念": scope_ids})
                evidence_refs = [
                    dict(value) for value in work_item.get("evidence_refs") or []
                    if isinstance(value, dict)
                ]
                responsibility = {
                    "职责ID": f"governed-rule:{rule.get('id')}",
                    "单位简称": unit,
                    "职责原文": candidate_spec["independent_action"],
                    "能力用途": semantic_projection({"职责关系": relation})["能力用途"],
                    "权限性质": semantic_projection({"职责关系": relation})["权限性质"],
                    "是否有效": (
                        str(rule.get("knowledge_status") or "candidate")
                        == "approved"
                    ),
                    "可承担角色": [
                        "主办" if candidate_target_role == "lead" else "协办"
                    ],
                    "命中概念": {
                        "动作": action_ids,
                        "事件类型": scope_ids,
                    },
                    "适用条件": conditions,
                    "不适用条件": [],
                    "召回路径": [
                        "governed_rule",
                        *(
                            ["governed_mechanism_owner"]
                            if candidate_spec["projection_kind"]
                            == "mechanism_owner"
                            else []
                        ),
                    ],
                    "运行时证据": evidence_refs[0] if evidence_refs else None,
                    "治理规则证据": {
                        "规则ID": str(rule.get("id") or ""),
                        "能力ID": str(rule.get("capability_id") or ""),
                        "规则类型": str(rule.get("rule_type") or ""),
                        "命中条件": term_evidence,
                        "独立义务": candidate_spec["independent_action"],
                        "目标角色": candidate_target_role,
                        "投影类型": candidate_spec["projection_kind"],
                        "机制责任人类型": str(rule.get("owner_role") or ""),
                        "激活场景": sorted(active_scenes),
                        "知识依据": str(rule.get("evidence_ref") or ""),
                        "适用边界": str(rule.get("boundary") or ""),
                        "决策效果": candidate_spec["decision_effect"],
                        "冲突组": str(rule.get("conflict_group") or ""),
                        **space.rule_ordering.describe(rule),
                        "规则来源层级": str(rule.get("source_tier") or ""),
                        "集合行动者配置": profile_id,
                        "集合行动者状态": str(
                            (profile or {}).get("actor_status") or ""
                        ),
                        "集合投影策略": str(
                            (profile or {}).get("document_projection_policy") or ""
                        ),
                        "集合投影边界": str(
                            (profile or {}).get("document_projection_boundary") or ""
                        ),
                    },
                }
                candidates.append({
                    "unit": unit,
                    "responsibilities": [responsibility],
                    "recall_paths": list(responsibility["召回路径"]),
                })
                activated.append({
                    "rule_id": str(rule.get("id") or ""),
                    "unit": unit,
                    "target_role": candidate_target_role,
                    "projection_kind": candidate_spec["projection_kind"],
                    "collective_actor_profile_id": profile_id,
                    "matched_term_groups": term_evidence,
                })
    return candidates, {
        "active_processing_modes": sorted(active_scenes),
        "governed_rule_ids": sorted({row["rule_id"] for row in activated}),
        "governed_rule_matches": activated,
        "unresolved_collective_profiles": unresolved_collective_profiles,
        "governed_rule_skips": skipped_rules,
        "governed_rule_multiple_issuers": multiple_issuers,
    }


def _work_item_source_spans(
    work_item: dict[str, Any],
    document_text: str,
) -> list[tuple[int, int, str]]:
    """从原文定位构造 WorkItem 的可解析范围，不在全文扫单位词面。"""
    spans: list[tuple[int, int, str]] = []
    for reference in work_item.get("evidence_refs") or []:
        if not isinstance(reference, dict):
            continue
        locator = str(reference.get("locator") or "")
        match = re.search(r"(正文|body)\s*:\s*(\d+)\s*-\s*(\d+)", locator)
        if match:
            start = max(0, int(match.group(2)))
            end = min(len(document_text), int(match.group(3)))
            if end > start:
                spans.append((start, end, document_text[start:end]))
                continue
        quote = str(reference.get("quote") or "")
        start = document_text.find(quote)
        if start >= 0:
            spans.append((start, start + len(quote), quote))
    return spans


def _split_sentence_spans(text: str) -> list[tuple[int, int, str]]:
    """按中文句末标点切分文本，返回 (start, end, sentence) 列表。"""
    spans: list[tuple[int, int, str]] = []
    start = 0
    for match in re.finditer(r"[。！？；\n]", text):
        end = match.end()
        sentence = text[start:end].strip()
        if sentence:
            spans.append((start, end, text[start:end]))
        start = end
    if start < len(text):
        rest = text[start:].strip()
        if rest:
            spans.append((start, len(text), text[start:]))
    return spans


def actor_resolution_candidates(
    space: KnowledgeSpace,
    *,
    work_item: dict[str, Any],
    matched_concepts: dict[str, list[str]],
    role: str | None,
    document_text: str,
) -> tuple[list[dict[str, Any]], dict[str, Any]]:
    """将 WorkItem 原文范围内的受治理职能称谓解析为候选。

    解析只恢复「谁被当前动作点名」的证据，仍不产出协办结论。
    候选还要经责任证据台账和协办裁决。
    """
    if role == "lead" or not document_text:
        return [], {"actor_rule_ids": [], "actor_rule_matches": []}
    action_ids = sorted({
        str(value)
        for key in space.action_types
        for value in matched_concepts.get(key) or []
    })
    if not action_ids:
        return [], {"actor_rule_ids": [], "actor_rule_matches": []}
    scope_ids = sorted({
        str(value)
        for key in space.scope_types
        for value in matched_concepts.get(key) or []
    })
    spans = _work_item_source_spans(work_item, document_text)
    rules = (
        (space.processing_rules.get("global_invariants") or {}).get(
            "actor_resolution_rules"
        ) or []
    )
    candidates: list[dict[str, Any]] = []
    matches: list[dict[str, Any]] = []
    closed_candidate_units: set[str] = set()
    for rule in rules:
        if not isinstance(rule, dict):
            continue
        rule_id = str(rule.get("id") or "")
        pattern = str(rule.get("activation_pattern") or "").strip()
        scope_terms = [str(value) for value in rule.get("scope_terms") or []]
        for span_start, _, source_span in spans:
            search_ranges: list[tuple[int, int, str, list[str]]] = []
            if pattern:
                try:
                    pattern_matches = list(re.finditer(pattern, source_span))
                except re.error:
                    pattern_matches = []
                for pattern_match in pattern_matches:
                    try:
                        start, end = pattern_match.span("actors")
                    except (IndexError, KeyError):
                        start, end = pattern_match.span()
                    search_ranges.append((
                        start,
                        end,
                        pattern_match.group(0),
                        [pattern_match.group(0)],
                    ))
            else:
                scope_hits = [term for term in scope_terms if term in source_span]
                if scope_terms and not scope_hits:
                    continue
                # 无 pattern 时，只在包含 scope_term 的句子内搜索别名，
                # 避免领域枚举（如"应急管理领域、水务领域"）被误匹配为部门。
                sentence_spans = _split_sentence_spans(source_span)
                for sent_start, sent_end, sent_text in sentence_spans:
                    sent_hits = [t for t in scope_hits if t in sent_text]
                    if sent_hits:
                        search_ranges.append((
                            sent_start, sent_end, sent_text, sent_hits,
                        ))
            for range_start, range_end, activation_quote, scope_hits in search_ranges:
                actor_text = source_span[range_start:range_end]
                aliases = space.actor_surface_aliases_by_rule.get(rule_id)
                if aliases is None:
                    aliases = rule.get("aliases") or []
                for alias in aliases:
                    if not isinstance(alias, dict):
                        continue
                    surface = str(alias.get("surface") or "").strip()
                    unit = space.canonical_unit(str(alias.get("unit") or ""))
                    if not surface or not unit or surface not in actor_text:
                        continue
                    relation = space.runtime_relation_ids.get(
                        str(rule.get("responsibility_relation") or "CO_EXECUTE"),
                        "独立执行",
                    )
                    evidence_start = span_start + max(0, range_start)
                    evidence_quote = activation_quote.strip() or source_span
                    evidence = {
                        "locator": (
                            f"正文:{evidence_start}-"
                            f"{evidence_start + len(evidence_quote)}"
                        ),
                        "quote": evidence_quote,
                    }
                    responsibility = {
                        "职责ID": f"actor-rule:{rule_id}:{unit}",
                        "单位简称": unit,
                        "职责原文": str(
                            rule.get("independent_action")
                            or rule.get("decision_boundary")
                            or ""
                        ),
                        "能力用途": semantic_projection({"职责关系": relation})["能力用途"],
                        "权限性质": semantic_projection({"职责关系": relation})["权限性质"],
                        "是否有效": (
                            str(rule.get("knowledge_status") or "approved")
                            == "approved"
                        ),
                        "可承担角色": ["协办"],
                        "命中概念": {"动作": action_ids, "事件类型": scope_ids},
                        "适用条件": [
                            {"来文需命中动作概念": action_ids},
                            *([{"来文需命中事件概念": scope_ids}]
                              if scope_ids else []),
                        ],
                        "不适用条件": [],
                        "召回路径": ["actor_resolution"],
                        "运行时证据": evidence,
                        "主体解析证据": {
                            "规则ID": rule_id,
                            "命中词面": surface,
                            "范围命中": scope_hits,
                            "适用边界": str(rule.get("decision_boundary") or ""),
                        },
                    }
                    candidates.append({
                        "unit": unit,
                        "responsibilities": [responsibility],
                        "recall_paths": ["actor_resolution"],
                    })
                    if rule.get("candidate_set_policy") == (
                        "closed_current_instruction"
                    ):
                        closed_candidate_units.add(unit)
                    matches.append({
                        "rule_id": rule_id,
                        "unit": unit,
                        "surface": surface,
                        "evidence": evidence,
                    })
    return candidates, {
        "actor_rule_ids": sorted({row["rule_id"] for row in matches}),
        "actor_rule_matches": matches,
        "closed_actor_rule_units": sorted(closed_candidate_units),
    }


def build_runtime_e1_candidate(
    space: KnowledgeSpace,
    *,
    actor: dict[str, Any],
    obligation_text: str,
    evidence_refs: list[dict[str, Any]],
    matched_concepts: dict[str, list[str]],
    target_role: str | None = None,
) -> dict[str, Any] | None:
    """Build an in-memory E1 responsibility for an explicit current assignment.

    The extractor supplies a normalized semantic relation. This function does
    not infer assignments from unit mentions or Chinese trigger words.
    """
    if actor.get("identity_only"):
        return None
    relation_hint = str(actor.get("relation_hint") or "").strip().lower()
    current_call = (
        actor.get("current_responsibility_call")
        if isinstance(actor.get("current_responsibility_call"), dict)
        else {}
    )
    current_call_roles = {
        str(value)
        for value in current_call.get("role_candidates") or []
        if str(value) in {"主办", "协办"}
    }
    current_call_contract = str(
        current_call.get("responsibility_contract") or ""
    ).strip()
    expected_role = "主办" if target_role == "lead" else "协办"
    if target_role in {"lead", "co"} and current_call and (
        expected_role not in current_call_roles
    ):
        # 受限资格请求是角色特定的闭集选择。主办资格模型产生的调用
        # 不能被协办分支复用；协办必须由明示配合、必要输入、专业审核
        # 或属地实施等独立贡献事实另行证明。
        return None
    if target_role == "lead" and current_call_contract and (
        current_call_contract != "LeadResponsibilityCall"
    ):
        return None
    if target_role == "co" and current_call_contract and (
        current_call_contract != "ContributionCall"
    ):
        return None
    counterpart_candidate = bool(
        not relation_hint
        and str(actor.get("source_relation") or "") == "counterpart_candidate"
    )
    role_profile = {
        "lead": ("核心动作", ["主办"]),
        "co": ("独立执行", ["协办"]),
        # 在“ A、B 会同 C、D ”句式中，连接词前的 A、B 是共同主责
        # 主体；C、D 由 relation_hint=co 编译为协办。这里保留源文
        # relation_hint=joint，但用主责关系进入主办闸门，避免共同主责
        # 被旧的通用关系 DIRECT_BUSINESS_RESPONSIBILITY 降级成静态能力。
        "joint": ("核心动作", ["主办"]),
    }.get(relation_hint)
    if relation_hint == "execute":
        # 当前执行只是参与观察。只有上游已经编译为角色特定调用时，
        # 才能投影为对应角色的运行时职责；不能在这里把中性 execute
        # 同时扩成主办和协办。
        if (
            target_role == "lead"
            and current_call_contract == "LeadResponsibilityCall"
        ):
            role_profile = ("核心动作", ["主办"])
        elif (
            target_role == "co"
            and current_call_contract == "ContributionCall"
        ):
            role_profile = ("独立执行", ["协办"])
        else:
            role_profile = None
    if role_profile is None and counterpart_candidate:
        # 市级责任单位经市区对口关系落到本区，只能进入协办候选池；
        # 对口边本身不证明当前事项需要该单位独立办理。
        role_profile = ("必要输入", ["协办"])
    if role_profile is None:
        return None

    actor_text = str(actor.get("text") or "").strip()
    counterpart_unit, counterpart_relation = space.resolve_counterpart(
        actor_text,
        work_item_text=obligation_text,
    )
    if counterpart_relation:
        unit = counterpart_unit
        # 市级单位经对口关系投影到区级时，若该单位出现在"会同/联合"
        # 之后（如"A会同B、C"中的 B、C），LLM 常误标为 joint，
        # 但 B、C 实为协办。投影本身是间接证据，不足以支撑区级主办。
        if relation_hint == "joint":
            joint_quote = ""
            for ref in [*(actor.get("evidence_refs") or []), *evidence_refs]:
                if isinstance(ref, dict) and ref.get("quote"):
                    joint_quote = str(ref.get("quote"))
                    break
            if not joint_quote:
                joint_quote = obligation_text
            actor_pos = joint_quote.find(actor_text)
            if actor_pos >= 0:
                clause_start = max(
                    (joint_quote.rfind(p, 0, actor_pos)
                     for p in ("。", "！", "？", "；", "\n")),
                    default=-1,
                )
                clause_before = joint_quote[clause_start + 1:actor_pos]
                if "会同" in clause_before or "联合" in clause_before:
                    role_profile = (
                        "CO_EXECUTES_REQUIRED_ACTION", ["协办"]
                    )
    else:
        raw_unit = str(
            actor.get("normalized_unit") or actor_text
        ).strip()
        unit = space.canonical_unit(raw_unit)
    known_units = {
        node.removeprefix("org:")
        for node in space.responsibility_to_org.values()
        if node.startswith("org:")
    }
    if not unit or unit not in known_units:
        return None
    placeholders = (
        (space.rules.get("占位符集合") or {}).get("集合") or {}
    )
    # 「各单位」等表达是责任范围，不是可独立送审的主办实体。
    # 它们仍可在协办分支根据集合治理规则进入候选。
    if role_profile[1] == ["主办"] and unit in placeholders:
        return None

    action_ids = [
        str(value)
        for key in space.action_types
        for value in matched_concepts.get(key) or []
        if str(value) in space.concept_by_id
    ]

    obligation = str(obligation_text or "")
    actor_evidence_refs = list(actor.get("evidence_refs") or [])
    e1_rules = space.rules.get("E1责任关系证据") or {}
    role_predicates = (e1_rules.get("角色谓词") or {}).get(relation_hint) or []
    joint_predicates = (
        (e1_rules.get("角色谓词") or {}).get("joint") or []
    )
    structured_assignment = bool(actor.get("structured_assignment_scope"))
    structured_current_input = bool(
        structured_assignment
        and str(actor.get("structured_source_evidence_grade") or "") == "E1"
    )
    review_context_only = bool(actor.get("review_context_only"))
    governed_current_input = bool(actor.get("governed_current_input"))
    governed_syntax_binding = bool(actor.get("governed_syntax_binding"))
    current_responsibility_call = dict(current_call)
    current_call_grade = str(
        current_responsibility_call.get("evidence_grade") or ""
    ).strip()
    semantic_qualification_call = bool(
        current_responsibility_call and current_call_grade == "E2"
    )
    def has_local_lead_before_joint_predicate(quote: str) -> bool:
        """Treat ``A 会同 B`` as current lead evidence for A only.

        The extractor already supplies the semantic ``lead`` relation.  This
        fallback restores the Chinese coordination syntax that expresses that
        relation without repeating ``牵头``/``负责``.  It is deliberately
        clause-local and directional so a later ``会同`` cannot upgrade an
        earlier background mention, and the unit after ``会同`` cannot become
        lead by position alone.
        """
        compact_quote = re.sub(r"\s+", "", quote)
        compact_actor = re.sub(r"\s+", "", actor_text)
        if not compact_quote or not compact_actor:
            return False
        actor_positions = [
            match.start()
            for match in re.finditer(re.escape(compact_actor), compact_quote)
        ]
        predicate_positions = [
            match.start()
            for predicate in joint_predicates
            if str(predicate).strip()
            for match in re.finditer(
                re.escape(str(predicate).strip()), compact_quote
            )
        ]
        clause_spans = [
            (match.start(), match.end())
            for match in re.finditer(r"[^。！？；\n]+", compact_quote)
        ]
        return any(
            actor_start < predicate_start
            and any(
                clause_start <= actor_start < clause_end
                and clause_start <= predicate_start < clause_end
                for clause_start, clause_end in clause_spans
            )
            for actor_start in actor_positions
            for predicate_start in predicate_positions
        )

    def has_local_role_predicate(quote: str, predicates: list[str]) -> bool:
        """Check that the actor and a role predicate share a clause.

        For co actors, broad evidence quotes (e.g. an entire attachment) may
        contain a co predicate thousands of characters away from the actor.
        Require at least one occurrence of the actor to share a Chinese
        clause with one of the predicates.
        """
        compact_quote = re.sub(r"\s+", "", quote)
        compact_actor = re.sub(r"\s+", "", actor_text)
        if not compact_quote or not compact_actor:
            return False
        actor_positions = [
            match.start()
            for match in re.finditer(re.escape(compact_actor), compact_quote)
        ]
        if not actor_positions:
            return False
        clause_spans = [
            (match.start(), match.end())
            for match in re.finditer(r"[^。！？；\n]+", compact_quote)
        ]
        for predicate in predicates:
            pred = str(predicate).strip()
            if not pred:
                continue
            for pred_match in re.finditer(re.escape(pred), compact_quote):
                pred_start = pred_match.start()
                for actor_start in actor_positions:
                    if any(
                        clause_start <= actor_start < clause_end
                        and clause_start <= pred_start < clause_end
                        for clause_start, clause_end in clause_spans
                    ):
                        return True
        return False

    def _predicate_bound_in_quote(
        quote: str, actor: str, predicates: list[str]
    ) -> bool:
        """For short quotes a simple substring check suffices; for long
        quotes require the actor and predicate in the same clause to
        prevent broad attachment ranges from manufacturing E1."""
        compact = re.sub(r"\s+", "", quote)
        if len(compact) <= 200:
            return any(str(p) in quote for p in predicates)
        return has_local_role_predicate(quote, predicates)

    call_evidence = (
        dict(current_responsibility_call.get("evidence") or {})
        if semantic_qualification_call
        and isinstance(current_responsibility_call.get("evidence"), dict)
        else {}
    )
    call_quote = str(call_evidence.get("quote") or "")
    allowed_evidence_quotes = {
        str(row.get("quote") or "")
        for row in [*actor_evidence_refs, *evidence_refs]
        if isinstance(row, dict) and str(row.get("quote") or "")
    }
    # A bounded semantic qualification call may select a governed unit which
    # is not literally named in the current clause.  Its evidence still has to
    # be a verbatim span of the WorkItem evidence; only the actor-name presence
    # requirement is relaxed.  Such a call is E2, never an E1 explicit fact.
    evidence = (
        call_evidence
        if semantic_qualification_call
        and call_quote
        and (
            call_quote in obligation
            or obligation in call_quote
            or call_quote in allowed_evidence_quotes
            or any(call_quote in quote for quote in allowed_evidence_quotes)
        )
        else None
    )
    if evidence is None:
        evidence = next(
        (
            row
            for row in [*actor_evidence_refs, *evidence_refs]
            if isinstance(row, dict)
            and str(row.get("quote") or "")
            and re.sub(r"\s+", "", actor_text)
            in re.sub(r"\s+", "", str(row.get("quote") or ""))
            and (
                structured_assignment
                or review_context_only
                or governed_syntax_binding
                or (
                    relation_hint == "lead"
                    and has_local_lead_before_joint_predicate(
                        str(row.get("quote") or "")
                    )
                )
                or _predicate_bound_in_quote(
                    str(row.get("quote") or ""),
                    actor_text,
                    role_predicates,
                )
            )
            and (
                row in actor_evidence_refs
                or str(row.get("quote") or "") in obligation
                or obligation in str(row.get("quote") or "")
            )
        ),
        None,
        )
    if evidence is None:
        return None

    evidence_quote = str(evidence.get("quote") or "")

    # 拒绝过宽的证据范围：当 evidence locator 是 chars:START-END 且
    # 跨度超过 500 字，且 actor 没有受治理的结构化分配范围时，该证据
    # 无法将主体与当前责任绑定（典型场景：征求意见附件整篇被当作证据）。
    evidence_locator = str(evidence.get("locator") or "")
    locator_match = re.match(
        r"^(?:chars|正文):(\d+)-(\d+)$", evidence_locator
    )
    if (
        locator_match
        and not structured_assignment
        and not governed_current_input
        and not governed_syntax_binding
        and int(locator_match.group(2)) - int(locator_match.group(1)) > 500
    ):
        return None

    # 泛化集合主体（各相关部门、各有关单位等，specificity_rank 较低）的
    # E1 协办需要强协办谓词：会同、配合、协助、按职责分工等。一般事务性
    # 动词（组织、提供、反馈、协调等）在普发性通知中只表示普遍要求，不
    # 构成独立协办义务。具体集合（各街道办、各成员单位等）不适用此限。
    if (
        target_role == "co"
        and relation_hint in {"co", "execute"}
        and unit in placeholders
        and not structured_assignment
        and not governed_current_input
    ):
        collective_rank = None
        for catalog_entry in space.collective_subject_catalog:
            if str(catalog_entry.get("candidate_unit") or "") == unit:
                collective_rank = catalog_entry.get("specificity_rank")
                break
        if collective_rank is None or int(collective_rank) < 30:
            strong_predicates = (
                (e1_rules.get("集合主体强协办谓词") or [])
            )
            # ``execute`` only proves that the broad scope is asked to act;
            # it does not prove an independent contribution.  Do not let the
            # neutral subject-action binding bypass the collective co gate.
            # A governed co syntax binding still has to carry one of the
            # configured strong co predicates in the same accepted evidence.
            if strong_predicates and not any(
                str(pred) in evidence_quote for pred in strong_predicates
            ):
                return None

    # “joint” 不是并列名单的同义词，必须由同一局部句法窗口内的会同/
    # 共同牵头等谓词支持。模型经常把一个长段中远处的“会同”复制到
    # 其他单位，若直接把 joint 编译为 OWNS_PRIMARY_ACTION，会把静态
    # 或审批背景错误升级为主办。窗口约束只收紧 joint；显式 co/lead
    # 仍按原有责任句证据处理。
    if relation_hint == "joint":
        compact_quote = re.sub(r"\s+", "", evidence_quote)
        compact_actor = re.sub(r"\s+", "", actor_text)
        actor_positions = [
            match.start()
            for match in re.finditer(re.escape(compact_actor), compact_quote)
        ] if compact_actor else []
        predicate_positions = [
            match.start()
            for predicate in role_predicates
            if str(predicate).strip()
            for match in re.finditer(
                re.escape(str(predicate).strip()), compact_quote
            )
        ]
        # Prefer the same Chinese clause over a raw character window.  A
        # paragraph can contain a later “会同” hundreds of characters after
        # an approval/background mention; punctuation is the stable local
        # syntax boundary available in the source evidence.
        clause_spans = [
            (match.start(), match.end())
            for match in re.finditer(r"[^。！？；\n]+", compact_quote)
        ]
        has_local_joint_predicate = any(
            clause_start <= actor_position < clause_end
            and any(clause_start <= predicate_position < clause_end
                    for predicate_position in predicate_positions)
            for actor_position in actor_positions
            for clause_start, clause_end in clause_spans
        )
        if not has_local_joint_predicate:
            return None

    relation, roles = role_profile
    configured_relation = str(actor.get("responsibility_relation") or "").strip()
    if configured_relation:
        configured_relation = space.runtime_relation_ids.get(
            configured_relation,
            configured_relation,
        )
        permission_layers = space.rules.get("权限性质分层") or {}
        known_relations = {
            str(value)
            for key in ("主办资格", "协办资格", "补充职责", "仅召回用途")
            for value in permission_layers.get(key) or []
            if str(value)
        }
        if configured_relation in known_relations:
            relation = configured_relation
    configured_roles = [
        str(value) for value in actor.get("role_eligibility") or []
        if str(value) in {"主办", "协办"}
    ]
    if configured_roles:
        roles = configured_roles
    scope_ids = [
        str(value)
        for key in space.scope_types
        for value in matched_concepts.get(key) or []
        if str(value) in space.concept_by_id
    ]
    conditions: list[dict[str, list[str]]] = []
    if action_ids:
        conditions.append({"来文需命中动作概念": sorted(set(action_ids))})
    if scope_ids:
        conditions.append({"来文需命中事件概念": sorted(set(scope_ids))})

    quote = evidence_quote
    locator = str(evidence.get("locator") or "")
    digest = hashlib.sha256(
        f"{unit}|{relation}|{locator}|{quote}".encode("utf-8")
    ).hexdigest()[:16]
    responsibility = {
        "职责ID": (
            f"runtime-review-candidate:{digest}"
            if review_context_only else f"runtime-e1:{digest}"
        ),
        "单位简称": unit,
        "职责原文": quote,
        "能力用途": semantic_projection({"职责关系": relation})["能力用途"],
        "权限性质": semantic_projection({"职责关系": relation})["权限性质"],
        "可承担角色": roles,
        "当前责任明示": bool(
            not review_context_only
            and not counterpart_relation
            and not semantic_qualification_call
            and (
                # 能进入本函数的非对口候选，已经通过“主体 + 当前责任
                # 谓词/受治理结构化绑定 + 原文证据”校验。当前证据身份
                # 应由这条绑定事实确定，而不是从静态职责记录读取 E1。
                evidence is not None
                or
                actor.get("source_explicit")
                or structured_current_input
                or governed_current_input
                or governed_syntax_binding
            )
        ),
        "当前证据类型": (
            "受限语义资格"
            if semantic_qualification_call else
            "当前文明确责任"
            if not review_context_only and not counterpart_relation
            else "市区对口投影"
            if counterpart_relation
            else "附件审阅候选"
        ),
        "证据语义": (
            "受限场景编译或封闭候选选择建立当前责任资格，不表示原文明示角色"
            if semantic_qualification_call else
            "受治理结构化来源绑定当前责任动作"
            if structured_current_input else
            "受治理责任句法绑定当前指派、主体与动作"
            if governed_syntax_binding else
            "附件显式职责对当前反馈形成专业输入责任"
            if governed_current_input else
            "附件审阅上下文中的责任候选，需绑定当前反馈义务后裁决"
            if review_context_only else
            "市区业务对口候选，需结合当前事项裁决"
            if counterpart_relation
            else "原文明示责任"
        ),
        "适用条件": conditions,
        "不适用条件": [],
        "命中概念": {
            "动作": sorted(set(action_ids)),
            "事件类型": sorted(set(scope_ids)),
        },
        "是否有效": bool(
            not review_context_only
            and str(actor.get("knowledge_status") or "approved") == "approved"
        ),
        "原文ID": None,
        "锚点": locator,
        "运行时证据": {"locator": locator, "quote": quote},
        "主体溯源": {
            "原始词面": str(actor.get("original_surface") or actor_text),
            "原文明示": bool(actor.get("source_explicit")),
            "源文关系": str(actor.get("source_relation") or relation_hint),
            "名称归一": dict(actor.get("normalization_provenance") or {}),
            "层级投影": dict(actor.get("hierarchy_projection") or {}),
        },
        "当前责任调用": current_responsibility_call,
    }
    if counterpart_relation:
        responsibility["组织关系证据"] = {
            "relation_id": counterpart_relation.get("relation_id"),
            "relation_type": counterpart_relation.get("relation_type"),
            "from_org": counterpart_relation.get("from_org"),
            "to_org": counterpart_relation.get("to_org"),
            "boundary": counterpart_relation.get("boundary"),
            "evidence_ref": counterpart_relation.get("evidence_ref"),
            "role_effect": "candidate_only",
            "boundary_note": (
                "映射保留原文明示来源，但不等于原文直接点名区级单位；"
                "最终角色仍按当前 WorkItem 独立裁决"
            ),
        }
    if governed_current_input:
        responsibility["治理规则证据"] = dict(
            actor.get("governed_rule_evidence") or {}
        )
    if governed_syntax_binding:
        responsibility["治理规则证据"] = dict(
            actor.get("governed_syntax_evidence") or {}
        )
    recall_path = (
        "current_responsibility_call"
        if current_responsibility_call else
        "attachment_current_input"
        if structured_current_input else
        "attachment_current_input"
        if governed_current_input else
        "attachment_review_candidate"
        if review_context_only else
        "explicit_responsibility_via_counterpart"
        if counterpart_relation
        else "e1_explicit"
    )
    return {
        "unit": unit,
        "recall_paths": [recall_path],
        "responsibilities": [{**responsibility, "召回路径": [recall_path]}],
    }
