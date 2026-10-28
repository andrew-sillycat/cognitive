#!/usr/bin/env python3
"""Compile governed ontology documents into stage-specific runtime contracts.

Ontology files are authoritative semantic metadata.  Runtime stages should not
know which nested JSON key happens to contain a definition; they consume one
bounded contract compiled here.  The compiler contains no business vocabulary,
unit mapping, threshold, or case answer.
"""

from __future__ import annotations

import hashlib
import json
from copy import deepcopy
from typing import Any, Mapping


CONTRACT_SCHEMA = "futian-runtime-consumption-contract/2.0"
STAGE_SCHEMA_DOCUMENT = "01-阶段契约.json"
RESULT_SCHEMA_DOCUMENT = "02-运行结果不变式.json"
STAGES = (
    "extraction",
    "normalization",
    "retrieval",
    "lead_adjudication",
    "co_adjudication",
    "validation",
)


class OntologyContractError(ValueError):
    """Raised when ontology metadata cannot form an executable contract."""


def _required(mapping: Mapping[str, Any], key: str, source: str) -> Any:
    value = mapping.get(key)
    if value in (None, "", [], {}):
        raise OntologyContractError(f"{source} 缺少必需定义: {key}")
    return value


def _fingerprint(documents: Mapping[str, Mapping[str, Any]]) -> str:
    digest = hashlib.sha256()
    for name in sorted(documents):
        digest.update(name.encode("utf-8"))
        digest.update(b"\0")
        digest.update(json.dumps(
            documents[name],
            ensure_ascii=False,
            sort_keys=True,
            separators=(",", ":"),
        ).encode("utf-8"))
        digest.update(b"\0")
    return digest.hexdigest()


def _resolve_binding(
    ontology_documents: Mapping[str, Mapping[str, Any]],
    bindings: Mapping[str, Any],
    name: str,
) -> Any:
    binding = bindings.get(name)
    if not isinstance(binding, Mapping):
        raise OntologyContractError(f"阶段契约缺少 source_bindings.{name}")
    source = str(binding.get("file") or "")
    if not source.startswith("ontology/"):
        raise OntologyContractError(
            f"source_bindings.{name}.file 必须指向 ontology/: {source!r}"
        )
    document_name = source.removeprefix("ontology/")
    if document_name not in ontology_documents:
        raise OntologyContractError(
            f"source_bindings.{name} 引用未知本体文件: {source}"
        )
    value: Any = ontology_documents[document_name]
    path = binding.get("path") or []
    if not isinstance(path, list) or not path:
        raise OntologyContractError(f"source_bindings.{name}.path 必须是非空数组")
    traversed: list[str] = []
    for key in path:
        key_text = str(key)
        traversed.append(key_text)
        if not isinstance(value, Mapping) or key_text not in value:
            raise OntologyContractError(
                f"source_bindings.{name} 无法解析: {source}#/{'/'.join(traversed)}"
            )
        value = value[key_text]
    return value


def _required_binding(
    ontology_documents: Mapping[str, Mapping[str, Any]],
    bindings: Mapping[str, Any],
    name: str,
) -> Any:
    value = _resolve_binding(ontology_documents, bindings, name)
    if value in (None, "", [], {}):
        raise OntologyContractError(f"source_bindings.{name} 解析结果为空")
    return value


def _project_fact(fact: Mapping[str, Any]) -> dict[str, Any]:
    projected: dict[str, Any] = {
        "id": str(fact.get("fact_id") or ""),
        "名称": fact.get("fact_name"),
        "必抽": bool(fact.get("required")),
        "定义": fact.get("definition"),
    }
    optional_fields = (
        ("条件必抽", fact.get("required_when")),
        ("条件契约", fact.get("conditional_requirement")),
        ("值域或抽取要求", fact.get("allowed_values_or_extraction_requirements")),
        ("空值策略", fact.get("empty_value_policy")),
    )
    for key, value in optional_fields:
        if value not in (None, [], {}):
            projected[key] = deepcopy(value)
    if fact.get("fact_id") == "FACT-REQUESTED-CHANGE":
        projected["开放事实"] = deepcopy(fact.get("output_shape") or {})
        projected["归一规则"] = deepcopy(fact.get("normalization") or {})
        projected["抽取策略"] = deepcopy(fact.get("extraction_policy") or [])
    return projected


def _stage(
    stage_id: str,
    ontology_fingerprint: str,
    schema_fingerprint: str,
    contract_fingerprint: str,
    sources: list[dict[str, str]],
    *,
    consumes: list[str],
    produces: list[str],
    contract: Mapping[str, Any],
) -> dict[str, Any]:
    return {
        "contract_schema": CONTRACT_SCHEMA,
        "contract_id": f"runtime-contract:{stage_id}",
        "ontology_fingerprint": ontology_fingerprint,
        "schema_fingerprint": schema_fingerprint,
        "contract_fingerprint": contract_fingerprint,
        "sources": deepcopy(sources),
        "consumes": consumes,
        "produces": produces,
        "contract": deepcopy(dict(contract)),
    }


def compile_ontology_contracts(
    documents: Mapping[str, Mapping[str, Any]],
    schema_documents: Mapping[str, Mapping[str, Any]],
) -> dict[str, Any]:
    """Compile L1 ontology + L2 schema into six executable stage contracts."""
    if not isinstance(schema_documents, Mapping):
        raise OntologyContractError("必须提供独立的 L2 schema 文档")
    stage_schema = schema_documents.get(STAGE_SCHEMA_DOCUMENT)
    result_schema = schema_documents.get(RESULT_SCHEMA_DOCUMENT)
    if not isinstance(stage_schema, Mapping) or not isinstance(result_schema, Mapping):
        raise OntologyContractError(
            f"schema 必须包含 {STAGE_SCHEMA_DOCUMENT} 和 {RESULT_SCHEMA_DOCUMENT}"
        )
    required_documents = set(stage_schema.get("required_ontology_documents") or [])
    expected_documents = {
        "01-拟办事项.json",
        "02-意图路由体系.json",
        "03-组织与主体关系.json",
        "04-职责与证据.json",
        "05-行动声明.json",
    }
    if required_documents != expected_documents:
        raise OntologyContractError(
            "阶段契约的 required_ontology_documents 与当前 TBox 不一致"
        )
    missing = sorted(required_documents - set(documents))
    if missing:
        raise OntologyContractError(f"缺少 Ontology 文件: {missing}")

    stage_definitions = stage_schema.get("stages") or {}
    if set(stage_definitions) != set(STAGES):
        raise OntologyContractError(
            f"阶段契约必须完整定义 {list(STAGES)}，实际为 {sorted(stage_definitions)}"
        )
    schema_bindings = stage_schema.get("source_bindings") or {}

    item = documents["01-拟办事项.json"]
    concepts = documents["02-意图路由体系.json"]
    relations = documents["03-组织与主体关系.json"]
    responsibility = documents["04-职责与证据.json"]
    action_claim = documents["05-行动声明.json"]

    fact_dictionary = _required_binding(
        documents, schema_bindings, "fact_dictionary"
    )
    item_definition = _required_binding(
        documents, schema_bindings, "item_definition"
    )
    facts = _required(fact_dictionary, "facts", "01-拟办事项.json#事实抽取字典")
    fact_ids = [str(row.get("fact_id") or "") for row in facts if isinstance(row, dict)]
    if not fact_ids or len(fact_ids) != len(set(fact_ids)) or any(not value for value in fact_ids):
        raise OntologyContractError("事实抽取字典 fact_id 必须非空且唯一")
    for required_fact in stage_schema.get("required_core_facts") or []:
        if required_fact not in fact_ids:
            raise OntologyContractError(f"事实抽取字典缺少核心事实: {required_fact}")

    semantic_roles = _required_binding(
        documents, schema_bindings, "semantic_roles"
    )
    action_types = list(_required(
        _required(semantic_roles, "action", "02-意图路由体系.json#语义角色"),
        "包含类型",
        "02-意图路由体系.json#语义角色.action",
    ))
    scope_types = list(_required(
        _required(semantic_roles, "scope", "02-意图路由体系.json#语义角色"),
        "包含类型",
        "02-意图路由体系.json#语义角色.scope",
    ))
    word_parameters = _required_binding(
        documents, schema_bindings, "word_parameters"
    )
    relation_definitions = _required_binding(
        documents, schema_bindings, "relation_definitions"
    )
    runtime_relations = _required(
        relation_definitions,
        "runtime_relations",
        "03-组织与主体关系.json#关系定义",
    )
    hierarchy = _required_binding(
        documents, schema_bindings, "administrative_hierarchy"
    )
    role_semantics = _required_binding(
        documents, schema_bindings, "responsibility_role_semantics"
    )
    role_mapping = _required(
        role_semantics,
        "映射",
        "04-职责与证据.json#权限性质与角色",
    )
    allowed_roles = {"主办", "协办"}
    invalid_roles = sorted({
        str(role)
        for roles in role_mapping.values()
        for role in (roles or [])
        if str(role) not in allowed_roles
    })
    if invalid_roles:
        raise OntologyContractError(f"职责关系存在非法角色: {invalid_roles}")
    current_claim = _required_binding(
        documents, schema_bindings, "current_responsibility_claim"
    )
    current_call = _required_binding(
        documents, schema_bindings, "current_responsibility_call"
    )
    current_qualification_request = _required_binding(
        documents,
        schema_bindings,
        "current_responsibility_qualification_request",
    )
    ontology_reasoning = _required_binding(
        documents, schema_bindings, "responsibility_reasoning"
    )
    for role_key in ("主办依据", "协办依据"):
        _required(current_claim, role_key, f"04-职责与证据.json#当前责任声明")
    entities = _required_binding(
        documents, schema_bindings, "action_claim_entities"
    )
    for entity in ("ActorScope", "ActionClaim", "ResponsibilityMatter", "ResponsibilityChain"):
        _required(entities, entity, "05-行动声明.json#entities")
    action_wire_contract = _required_binding(
        documents, schema_bindings, "action_claim_wire_contract"
    )
    action_compilation_policy = _required_binding(
        documents, schema_bindings, "action_claim_compilation_policy"
    )

    ontology_fingerprint = _fingerprint(documents)
    schema_fingerprint = _fingerprint(schema_documents)
    contract_fingerprint = _fingerprint({
        "ontology": {"fingerprint": ontology_fingerprint},
        "schema": {"fingerprint": schema_fingerprint},
    })
    sources = [
        {
            "path": f"runtime/data/ontology/{name}",
            "schema_version": str(documents[name].get("schema_version") or ""),
            "revision": str(documents[name].get("revision") or ""),
        }
        for name in sorted(required_documents)
    ]
    sources.extend(
        {
            "path": f"runtime/data/schema/{name}",
            "schema_version": str(schema_documents[name].get("schema_version") or ""),
            "revision": str(schema_documents[name].get("revision") or ""),
        }
        for name in sorted(schema_documents)
    )

    extraction_prompt = {
        "版本": item_definition.get("版本"),
        "单元边界": item_definition.get("purpose"),
        "字段中文语义": deepcopy(item_definition.get("字段中文语义") or {}),
        "核心字段": [str(value) for value in item_definition.get("核心字段") or []],
        "条件字段": [str(value) for value in item_definition.get("条件字段") or []],
        "事实语义": [_project_fact(row) for row in facts if isinstance(row, dict)],
        "不变式": list(item_definition.get("不变式") or []),
        "阶段边界": "只抽事实，不判断单位或主办协办；运行时派生字段不由模型输出",
    }
    concept_types = deepcopy(
        _resolve_binding(documents, schema_bindings, "concept_types")
    )
    passthrough_types = deepcopy(
        _resolve_binding(documents, schema_bindings, "passthrough_types")
    )
    normalization = {
        "概念类型": concept_types,
        "动作概念类型": action_types,
        "范围概念类型": scope_types,
        "透传类型": passthrough_types,
        "词面参数": deepcopy(word_parameters),
        "路由提示边界": deepcopy(
            _resolve_binding(documents, schema_bindings, "routing_prompt_boundary")
        ),
        "行政层级体系": deepcopy(hierarchy),
        "组织关系": deepcopy(runtime_relations),
        "当前责任调用": deepcopy(current_call),
        "当前责任资格请求": deepcopy(current_qualification_request),
    }
    retrieval = {
        "动作概念类型": action_types,
        "范围概念类型": scope_types,
        "透传类型": passthrough_types,
        "权限性质角色映射": deepcopy(role_mapping),
        "关系类型": deepcopy(relation_definitions),
        "边类型派发": deepcopy(
            _resolve_binding(documents, schema_bindings, "responsibility_edge_dispatch")
        ),
        "行政层级体系": deepcopy(hierarchy),
        "当前责任调用": deepcopy(current_call),
        "当前责任资格请求": deepcopy(current_qualification_request),
        "边界": "只生成候选与证据路径，不直接产生主办或协办结论",
    }

    common_claim = {
        key: deepcopy(value)
        for key, value in current_claim.items()
        if key not in {"主办依据", "协办依据"}
    }

    def role_contract(role_name: str) -> dict[str, Any]:
        basis_key = f"{role_name}依据"
        eligible_relations = sorted(
            relation
            for relation, roles in role_mapping.items()
            if role_name in (roles or [])
        )
        claim = {**deepcopy(common_claim), basis_key: deepcopy(current_claim[basis_key])}
        return {
            "角色": role_name,
            "允许权限性质": eligible_relations,
            "当前责任声明": claim,
            "本体推理规则": deepcopy(ontology_reasoning),
            "决策边界": current_claim.get("决策边界"),
        }

    validation = {
        "WorkItem不变式": list(item_definition.get("不变式") or []),
        "行动声明不变式": {
            name: list((definition or {}).get("invariants") or [])
            for name, definition in entities.items()
            if isinstance(definition, dict)
        },
        "行动声明编译策略": deepcopy(action_compilation_policy),
        "组织关系约束": deepcopy(
            _resolve_binding(documents, schema_bindings, "record_requirements")
        ),
        "职责与证据校验": list(
            _resolve_binding(
                documents, schema_bindings, "responsibility_validation_rules"
            )
            or []
        ),
        "当前责任声明": deepcopy(current_claim),
        "当前责任资格请求": deepcopy(current_qualification_request),
        "本体推理规则": deepcopy(ontology_reasoning),
        "运行结果不变式": deepcopy(result_schema.get("routing_result") or {}),
        "不变式来源": deepcopy(result_schema.get("invariant_sources") or []),
    }

    contracts = {
        "extraction": _stage(
            "extraction", ontology_fingerprint, schema_fingerprint,
            contract_fingerprint, sources,
            consumes=list(stage_definitions["extraction"].get("consumes") or []),
            produces=list(stage_definitions["extraction"].get("produces") or []),
            contract={
                "事实抽取字典": deepcopy(fact_dictionary),
                "提示投影": extraction_prompt,
                "行动声明契约": {
                    "entities": deepcopy(entities),
                    "wire_contract": deepcopy(action_wire_contract),
                    "compilation_policy": deepcopy(action_compilation_policy),
                },
            },
        ),
        "normalization": _stage(
            "normalization", ontology_fingerprint, schema_fingerprint,
            contract_fingerprint, sources,
            consumes=list(stage_definitions["normalization"].get("consumes") or []),
            produces=list(stage_definitions["normalization"].get("produces") or []),
            contract=normalization,
        ),
        "retrieval": _stage(
            "retrieval", ontology_fingerprint, schema_fingerprint,
            contract_fingerprint, sources,
            consumes=list(stage_definitions["retrieval"].get("consumes") or []),
            produces=list(stage_definitions["retrieval"].get("produces") or []),
            contract=retrieval,
        ),
        "lead_adjudication": _stage(
            "lead_adjudication", ontology_fingerprint, schema_fingerprint,
            contract_fingerprint, sources,
            consumes=list(stage_definitions["lead_adjudication"].get("consumes") or []),
            produces=list(stage_definitions["lead_adjudication"].get("produces") or []),
            contract=role_contract("主办"),
        ),
        "co_adjudication": _stage(
            "co_adjudication", ontology_fingerprint, schema_fingerprint,
            contract_fingerprint, sources,
            consumes=list(stage_definitions["co_adjudication"].get("consumes") or []),
            produces=list(stage_definitions["co_adjudication"].get("produces") or []),
            contract=role_contract("协办"),
        ),
        "validation": _stage(
            "validation", ontology_fingerprint, schema_fingerprint,
            contract_fingerprint, sources,
            consumes=list(stage_definitions["validation"].get("consumes") or []),
            produces=list(stage_definitions["validation"].get("produces") or []),
            contract=validation,
        ),
    }
    if tuple(contracts) != STAGES:
        raise OntologyContractError("运行阶段契约不完整")
    return {
        "schema_version": CONTRACT_SCHEMA,
        "ontology_fingerprint": ontology_fingerprint,
        "schema_fingerprint": schema_fingerprint,
        "contract_fingerprint": contract_fingerprint,
        "sources": sources,
        "contracts": contracts,
    }


def contract_receipt(stage_contract: Mapping[str, Any]) -> dict[str, Any]:
    """Return a compact trace receipt without copying the full contract."""
    return {
        "contract_id": str(stage_contract.get("contract_id") or ""),
        "contract_schema": str(stage_contract.get("contract_schema") or ""),
        "ontology_fingerprint": str(stage_contract.get("ontology_fingerprint") or ""),
        "schema_fingerprint": str(stage_contract.get("schema_fingerprint") or ""),
        "contract_fingerprint": str(stage_contract.get("contract_fingerprint") or ""),
        "consumes": list(stage_contract.get("consumes") or []),
        "produces": list(stage_contract.get("produces") or []),
    }
