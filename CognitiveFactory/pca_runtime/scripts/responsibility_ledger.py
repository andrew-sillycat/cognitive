#!/usr/bin/env python3
"""L4 判别层：编译责任证据台账并执行确定性压制规则。

本模块不计算角色分数、不设置数值阈值，也不产出主办或协办结论。它只把
职责证据、当前事项闭合事实和布尔资格编译成可审计台账；最终角色仍由独立
裁决阶段决定。检索器内部的 BM25/向量距离不进入本台账。
"""

from __future__ import annotations

import json
from copy import deepcopy
from pathlib import Path
from typing import Any

from runtime_evidence import derive_runtime_evidence_grade
from eligibility_policy import evaluate_role_eligibility
from rule_precedence import RuleOrdering
from runtime_validity import is_runtime_valid
from responsibility_semantics import (
    has_permission,
    is_recall_only,
    semantic_projection,
)

RULES_FILENAME = "07-系统路由约束.json"


class DiscriminationRules:
    """L4 规则的只读视图。缺字段直接报错，不静默兜底。"""

    def __init__(self, payload: dict[str, Any]) -> None:
        self.payload = payload
        self.revision = str(payload.get("revision") or "")
        self.grades = self._require("运行时证据分层")["等级定义"]
        self.condition_types = self._require("条件闭合判定")["条件类型"]
        relation_policy = self._require("权限性质分层")
        self.known_permissions = {
            str(value).strip()
            for key in ("主办资格", "协办资格", "补充职责", "仅召回用途")
            for value in relation_policy.get(key) or []
            if str(value).strip()
        }
        self.recall_only_usages = {
            str(value).strip()
            for value in relation_policy.get("仅召回用途")
            or relation_policy.get("仅召回关系")
            or []
            if str(value).strip()
        }
        self.gates = self._require("角色闸门")
        self.eligibility_modes = self.gates.get("资格门运行模式") or {}
        self.placeholders = self._require("占位符集合")["集合"]
        self.suppression = self._require("占位符集合")["压制链"]
        self.rule_ordering = RuleOrdering(
            self._require("规则排序定义")
        )

    def _require(self, key: str) -> dict[str, Any]:
        value = self.payload.get(key)
        if not isinstance(value, dict):
            raise ValueError(f"判别规则缺少 {key}")
        return value

    @classmethod
    def load(cls, data_dir: Path) -> "DiscriminationRules":
        path = Path(data_dir) / RULES_FILENAME
        payload = json.loads(path.read_text(encoding="utf-8"))
        return cls(payload["判别规则"])

    def gate(self, role: str) -> dict[str, Any]:
        gate = self.gates.get(role)
        if not isinstance(gate, dict):
            raise ValueError(f"判别规则缺少角色闸门 {role}")
        return gate

    def eligibility_mode(self, role: str) -> str:
        mode = str(self.eligibility_modes.get(role) or "boolean_v1")
        if mode != "boolean_v1":
            raise ValueError(f"不支持的资格门运行模式: {role}={mode}")
        return mode


def load_unit_normalizer(data_dir: Path) -> tuple[dict[str, str], set[str]]:
    """从组织知识编译单位归一表，返回（写法映射, 区外机构集合）。"""
    payload = json.loads(
        (Path(data_dir) / "01-组织实体.json").read_text(encoding="utf-8")
    )
    surfaces = payload.get("组织词面", {}).get("records") or []
    mapping: dict[str, str] = {}
    ambiguous: set[str] = set()
    for row in surfaces:
        if row.get("知识状态") != "approved":
            continue
        surface = str(row.get("词面") or "").strip()
        canonical = str(row.get("归一单位") or "").strip()
        if not surface or not canonical:
            continue
        previous = mapping.get(surface)
        if previous and previous != canonical:
            ambiguous.add(surface)
        else:
            mapping[surface] = canonical
    for surface in ambiguous:
        mapping.pop(surface, None)
    mapping = {
        str(k): str(v)
        for k, v in mapping.items()
    }
    external = {
        str(k) for k in (payload.get("区外机构") or {})
    }
    return mapping, external


def _condition_hit(
    condition: dict[str, Any],
    matched_concepts: dict[str, list[str]],
) -> tuple[str | None, bool, set[str]]:
    """返回（条件类型键, 是否命中, 实际命中的概念ID集合）。条件里的概念 ID 与命中概念求交非空即命中。"""
    for key, wanted in condition.items():
        pool: set[str] = set()
        if "动作" in key:
            pool = set(matched_concepts.get("动作") or []) | set(
                matched_concepts.get("意图") or []
            )
        elif "事件" in key:
            pool = set(matched_concepts.get("事件类型") or [])
        elif "交付物" in key:
            pool = set(matched_concepts.get("交付物") or [])
        hit_ids = pool & {str(w) for w in wanted or []}
        hit = bool(hit_ids)
        return key, hit, hit_ids
    return None, False, set()


def evaluate_responsibility_evidence(
    responsibility: dict[str, Any],
    matched_concepts: dict[str, list[str]],
    rules: DiscriminationRules,
) -> dict[str, Any] | None:
    """编译一条职责证据；命中不适用条件时返回 None。"""
    for exclusion in responsibility.get("不适用条件") or []:
        if isinstance(exclusion, dict):
            _, hit, _ = _condition_hit(exclusion, matched_concepts)
            if hit:
                return None

    enabled = is_runtime_valid(responsibility)
    semantic = semantic_projection(responsibility)
    permissions = semantic["权限性质"]
    usage = semantic["能力用途"]
    relation = permissions[0] if permissions else usage
    if not enabled:
        return None

    # 历史职责摘要与当前事项权责证明严格分流。即使旧记录偶然带有
    # 可承担角色或命中动作，也只能保留为召回/溯源证据，不能进入任何
    # 角色资格池。当前明示、已发布权责单元和权责函数会以独立职责ID
    # 进入本函数，不会被这一条误伤。
    recall_only_relation = is_recall_only(responsibility) or usage in rules.recall_only_usages

    matched: list[str] = []
    unmatched: list[str] = []
    declared_action_condition = False
    declared_scope_condition = False
    for condition in responsibility.get("适用条件") or []:
        if not isinstance(condition, dict):
            continue
        key, hit, _ = _condition_hit(condition, matched_concepts)
        if key is None or key not in rules.condition_types:
            continue
        if "动作" in key:
            declared_action_condition = True
        if "事件" in key:
            declared_scope_condition = True
        if hit:
            matched.append(key)
        else:
            unmatched.append(key)

    action_matched = any("动作" in key for key in matched)
    scope_matched = any("事件" in key for key in matched)
    object_matched = bool(responsibility.get("当前对象闭合"))
    deliverable_matched = bool(responsibility.get("当前交付物闭合")) or any(
        "交付物" in key for key in matched
    )
    responsibility_topic_matched = bool(
        responsibility.get("当前责任主题闭合")
    )

    evidence_input = responsibility
    if recall_only_relation:
        evidence_input = {
            **responsibility,
            "仅召回": True,
        }
    grade, grade_basis = derive_runtime_evidence_grade(
        evidence_input,
        action_matched=action_matched,
        scope_matched=scope_matched,
        object_matched=object_matched,
        deliverable_matched=deliverable_matched,
        responsibility_topic_matched=responsibility_topic_matched,
    )
    if grade not in rules.grades:
        raise ValueError(f"未知运行时证据等级 {grade}")

    return {
        "职责ID": responsibility.get("职责ID"),
        "evidence_grade": grade,
        "evidence_grade_basis": grade_basis,
        "是否有效": True,
        "responsibility_relation": relation,
        "permission_natures": permissions,
        "ability_usage": usage,
        "role_eligibility": [] if recall_only_relation else list(
            responsibility.get("可承担角色") or []
        ),
        "matched_conditions": matched,
        "unmatched_conditions": unmatched,
        "declared_action_condition": declared_action_condition,
        "declared_scope_condition": declared_scope_condition,
        "action_matched": action_matched,
        "scope_matched": scope_matched,
        "object_matched": object_matched,
        "deliverable_matched": deliverable_matched,
        "responsibility_topic_matched": responsibility_topic_matched,
        "recall_paths": list(responsibility.get("召回路径") or []),
        "运行时证据": responsibility.get("运行时证据"),
        "治理规则证据": responsibility.get("治理规则证据"),
        "证据语义": responsibility.get("证据语义"),
        "主体溯源": responsibility.get("主体溯源"),
        "当前责任明示": bool(responsibility.get("当前责任明示")),
        "当前责任调用": responsibility.get("当前责任调用"),
        "authority_function_proof": responsibility.get("权责函数证明"),
        "组织关系证据": responsibility.get("组织关系证据"),
        "graph_rag_evidence": responsibility.get("GraphRAG证据"),
        "retrieval_only": bool(responsibility.get("仅召回")) or recall_only_relation,
        "仅召回关系": recall_only_relation,
    }


def _evidence_sort_key(item: dict[str, Any]) -> tuple[Any, ...]:
    """按证明层级稳定选择证据，不使用可加总的业务分值。"""
    grade_order = {"E1": 0, "E2": 1, "E3": 2}
    return (
        bool(item.get("retrieval_only")),
        grade_order.get(str(item.get("evidence_grade") or ""), 3),
        not bool(item.get("当前责任明示")),
        not bool(item.get("authority_function_proof")),
        not bool(item.get("当前责任调用")),
        not bool(item.get("object_matched")),
        not bool(item.get("deliverable_matched")),
        str(item.get("职责ID") or ""),
    )


def _role_evidence_sort_key(item: dict[str, Any]) -> tuple[Any, ...]:
    """角色路径沿用同一套确定性证据层级。"""
    return _evidence_sort_key(item)


def _role_path(item: dict[str, Any]) -> dict[str, Any]:
    """把一条职责投影为可审计的角色证据路径。"""
    evidence = item.get("运行时证据")
    return {
        "evidence_grade": item["evidence_grade"],
        "evidence_grade_basis": item.get("evidence_grade_basis"),
        "是否有效": bool(item.get("是否有效")),
        "responsibility_relation": item["responsibility_relation"],
        "permission_natures": list(item.get("permission_natures") or []),
        "ability_usage": item.get("ability_usage"),
        "responsibility_ids": [item["职责ID"]] if item.get("职责ID") else [],
        "evidence_refs": [evidence] if evidence else [],
        "matched_conditions": list(item.get("matched_conditions") or []),
        "unmatched_conditions": list(item.get("unmatched_conditions") or []),
        "declared_action_condition": bool(item.get("declared_action_condition")),
        "declared_scope_condition": bool(item.get("declared_scope_condition")),
        "role_eligibility": list(item.get("role_eligibility") or []),
        "action_matched": bool(item.get("action_matched")),
        "scope_matched": bool(item.get("scope_matched")),
        "object_matched": bool(item.get("object_matched")),
        "deliverable_matched": bool(item.get("deliverable_matched")),
        "responsibility_topic_matched": bool(
            item.get("responsibility_topic_matched")
        ),
        "recall_paths": list(item.get("recall_paths") or []),
        "forced_review": False,
        "governed_rule_evidence": item.get("治理规则证据"),
        "证据语义": item.get("证据语义"),
        "主体溯源": item.get("主体溯源"),
        "当前责任明示": bool(item.get("当前责任明示")),
        "当前责任调用": item.get("当前责任调用"),
        "authority_function_proofs": [item["authority_function_proof"]]
        if isinstance(item.get("authority_function_proof"), dict)
        else [],
        "组织关系证据": item.get("组织关系证据"),
        "graph_rag_evidence": item.get("graph_rag_evidence"),
        "retrieval_only": bool(item.get("retrieval_only")),
    }



def _lead_gate_basis(path: dict[str, Any]) -> str:
    recall_paths = set(path.get("recall_paths") or [])
    if recall_paths & {"e1_explicit", "explicit_responsibility_via_counterpart"}:
        return "explicit_responsibility"
    if "issuer_counterpart_duty_closed" in recall_paths:
        return "issuer_counterpart"
    return "action_responsibility"



def _apply_suppression(
    rows: list[dict[str, Any]],
    rules: DiscriminationRules,
) -> None:
    """占位符压制链。同维度 rank 高者压制低者；平行维度互不压制。

    历史实现在 entity_metadata_registry.json 定义了 specificity_rank 与
    superseded_by_governed_profiles，但全仓 0 处代码读取——规则写了没执行。
    这是 各相关部门 被过纳入的直接原因。这里真正执行它。
    """
    placeholders = rules.placeholders
    active_units = {
        row["unit"]
        for row in rows
        if row.get("eligible_for_co_adjudication")
    }
    concrete_active = {
        unit for unit in active_units if unit not in placeholders
    }

    for row in rows:
        spec = placeholders.get(row["unit"])
        if not spec:
            continue
        # E1 点名的具体单位必须保留；但「各相关部门」等集合仍要
        # 执行数据声明的 approved_decomposition，否则泛化集合会与已解析
        # 的具体单位重复输出。
        if spec.get("主办准入") is False:
            row["eligible_for_lead_adjudication"] = False
            row["lead_exclusion_reason"] = "组织知识标记为动态协办集合"
        rank = int(spec.get("specificity_rank") or 0)
        dimension = str(spec.get("role_dimension") or "")
        parallel = set(spec.get("parallel_role_dimensions") or [])

        # 更具体的集合压制
        for other_unit in active_units:
            other = placeholders.get(other_unit)
            if not other or other_unit == row["unit"]:
                continue
            other_dimension = str(other.get("role_dimension") or "")
            if other_dimension in parallel or dimension in set(
                other.get("parallel_role_dimensions") or []
            ):
                continue
            if int(other.get("specificity_rank") or 0) > rank:
                row["suppressed_by"] = other_unit
                row["suppression_reason"] = (
                    f"同一角色维度内 {other_unit} 的 specificity_rank "
                    f"{other.get('specificity_rank')} 高于本集合 {rank}"
                )
                row["eligible_for_co_adjudication"] = False
                row["eligible_for_lead_adjudication"] = False
                break

        if row.get("suppressed_by"):
            continue

        # 具体单位压制泛化集合
        if spec.get("supersession_policy") == "approved_decomposition" and (
            concrete_active and not spec.get("不被具体部门压制")
        ):
            row["suppressed_by"] = sorted(concrete_active)[0]
            row["suppression_reason"] = (
                "同一事项已有具体单位达到协办阈值，泛化集合只保留召回痕迹"
            )
            row["eligible_for_co_adjudication"] = False
            row["eligible_for_lead_adjudication"] = False


def _refresh_eligibility(
    rows: list[dict[str, Any]],
    rules: DiscriminationRules,
    lead_gate: dict[str, Any],
    co_gate: dict[str, Any],
) -> None:
    """计算主办、协办布尔资格并写入活动资格字段。"""
    for row in rows:
        role_evidence = row.get("role_evidence") or {}
        row["eligibility"] = {
            "lead": evaluate_role_eligibility(
                row,
                role_evidence.get("主办"),
                lead_gate,
                role="lead",
            ),
            "co": evaluate_role_eligibility(
                row,
                role_evidence.get("协办"),
                co_gate,
                role="co",
            ),
        }
        row["eligible_for_lead_adjudication"] = bool(
            row["eligibility"]["lead"]["eligible"]
        )
        row["eligible_for_co_adjudication"] = bool(
            row["eligibility"]["co"]["eligible"]
        )


def _apply_governed_rule_precedence(
    rows: list[dict[str, Any]],
    rules: DiscriminationRules,
) -> None:
    """按治理知识解决同一 WorkItem 内的主办规则冲突。

    冲突组、目标角色和规则层级全部来自规则数据。本函数只压制更低层级
    的规则候选，不把胜出候选自动确认为主办；原文 E1 明示责任不参与
    规则压制，最终角色仍由裁决器结合当前 WorkItem 独立判断。
    """

    def lead_rules(row: dict[str, Any]) -> list[dict[str, Any]]:
        return [
            evidence
            for evidence in row.get("governed_rule_evidence") or []
            if isinstance(evidence, dict)
            and str(evidence.get("目标角色") or "") == "lead"
            and str(evidence.get("冲突组") or "")
        ]

    grouped: dict[
        str,
        list[tuple[tuple[Any, ...], dict[str, Any], dict[str, Any]]],
    ] = {}
    for row in rows:
        if not row.get("eligible_for_lead_adjudication"):
            continue
        if row.get("evidence_grade") == "E1" or "e1_explicit" in set(
            row.get("recall_paths") or []
        ):
            continue
        for evidence in lead_rules(row):
            group = str(evidence.get("冲突组") or "")
            grouped.setdefault(group, []).append((
                rules.rule_ordering.key(evidence), row, evidence
            ))

    for group, candidates in grouped.items():
        highest = max(order for order, _, _ in candidates)
        winners = [
            (row, evidence)
            for rank, row, evidence in candidates
            if rank == highest
        ]
        winner_units = sorted({
            str(row.get("unit") or "") for row, _ in winners
            if str(row.get("unit") or "")
        })
        winner_rules = sorted({
            str(evidence.get("规则ID") or "") for _, evidence in winners
            if str(evidence.get("规则ID") or "")
        })
        for order, row, evidence in candidates:
            if order >= highest:
                continue
            row["eligible_for_lead_adjudication"] = False
            row["suppressed_by"] = winner_units[0] if winner_units else None
            row["suppression_reason"] = (
                f"规则冲突组 {group} 中，{','.join(winner_rules)} 的规则层级 "
                f"高于 {evidence.get('规则ID')}"
            )
            row["rule_conflict_suppression"] = {
                "conflict_group": group,
                "suppressed_rule": str(evidence.get("规则ID") or ""),
                "winning_rules": winner_rules,
                "winning_order": list(highest),
            }


def build_responsibility_ledger(
    work_item_id: str,
    candidates: list[dict[str, Any]],
    matched_concepts: dict[str, list[str]],
    rules: DiscriminationRules,
    *,
    unit_variants: dict[str, str] | None = None,
    external_units: set[str] | None = None,
) -> dict[str, Any]:
    """产出责任证据台账。保留全部候选，不按资格删除记录。"""
    unit_variants = unit_variants or {}
    external_units = external_units or set()
    lead_gate = rules.gate("主办")
    co_gate = rules.gate("协办")

    rows: list[dict[str, Any]] = []
    for candidate in candidates:
        raw_unit = str(candidate.get("unit") or "").strip()
        unit = unit_variants.get(raw_unit, raw_unit)
        if not unit:
            continue

        candidate_recall_paths = {
            str(path)
            for path in candidate.get("recall_paths") or []
            if str(path)
        }
        current_structured_input = any(
            isinstance(fact, dict)
            and str(fact.get("grade") or fact.get("evidence_grade") or "E1") == "E1"
            and str(fact.get("status") or fact.get("knowledge_status") or "approved")
            in {"approved", "verified"}
            and str(fact.get("scope") or "")
            in {
                "current_territory_task",
                "current_territory_collective_matrix",
                "current_territory_dimension",
                "city_parallel_task",
            }
            for fact in candidate.get("structured_source_facts") or []
        )
        evaluated = [
            result
            for responsibility in candidate.get("responsibilities") or []
            if (result := evaluate_responsibility_evidence(
                {
                    **responsibility,
                    "召回路径": sorted(
                        set(responsibility.get("召回路径") or [])
                        | candidate_recall_paths
                    ),
                    "当前责任明示": bool(
                        responsibility.get("当前责任明示")
                        or current_structured_input
                    ),
                },
                matched_concepts,
                rules,
            )) is not None
        ]
        if not evaluated:
            rows.append({
                "unit": unit,
                "evidence_grade": None,
                "是否有效": False,
                "responsibility_relation": None,
                "responsibility_ids": [],
                "matched_conditions": [],
                "unmatched_conditions": [],
                "role_eligibility": [],
                "eligible_for_lead_adjudication": False,
                "eligible_for_co_adjudication": False,
                "suppressed_by": None,
                "suppression_reason": None,
                "forced_review": False,
                "external_org": unit in external_units,
                "excluded_all_responsibilities": True,
            })
            continue

        # 不累加同单位的多条职责，避免职责条目多的部门天然占优；按证据
        # 层级为每个角色选择代表路径，并保留其余独立证据。
        best = min(evaluated, key=_evidence_sort_key)
        candidate_recall_paths = {
            str(path)
            for path in candidate.get("recall_paths") or []
            if str(path)
        }
        role_evidence: dict[str, dict[str, Any]] = {}
        for role in ("主办", "协办"):
            eligible = [
                item for item in evaluated
                if role in (item.get("role_eligibility") or [])
            ]
            if eligible:
                role_gate = lead_gate if role == "主办" else co_gate
                allowed_permissions = {
                    str(value)
                    for value in role_gate.get("允许权限性质")
                    or role_gate.get("允许职责关系")
                    if str(value)
                }
                governed_exception_paths = {
                    str(value)
                    for value in (
                        (role_gate.get("裁决候选资格") or {}).get(
                            "允许候选例外路径"
                        )
                        or []
                    )
                    if str(value)
                }
                semantically_eligible = [
                    item for item in eligible
                    if not allowed_permissions
                    or bool(
                        set(item.get("permission_natures") or [])
                        & allowed_permissions
                    )
                    or str(item.get("responsibility_relation") or "")
                    in allowed_permissions
                    or bool(
                        set(item.get("recall_paths") or [])
                        & governed_exception_paths
                    )
                ]
                # 先按角色责任语义选路径，再按证据层级排序。
                selected_pool = semantically_eligible or eligible
                path = _role_path(min(selected_pool, key=_role_evidence_sort_key))
                # 裁决器必须看到同一角色的其他独立证据，尤其是正式责任表
                # 与市区对口证据。
                path["responsibility_ids"] = sorted({
                    str(item.get("职责ID") or "")
                    for item in eligible
                    if str(item.get("职责ID") or "")
                })
                evidence_refs: list[dict[str, Any]] = []
                seen_evidence: set[tuple[str, str]] = set()
                for item in eligible:
                    evidence = item.get("运行时证据")
                    if not isinstance(evidence, dict):
                        continue
                    key = (
                        str(evidence.get("locator") or ""),
                        str(evidence.get("quote") or ""),
                    )
                    if key in seen_evidence:
                        continue
                    seen_evidence.add(key)
                    evidence_refs.append(evidence)
                path["evidence_refs"] = evidence_refs
                role_recall_paths = {
                    recall_path
                    for item in eligible
                    for recall_path in item.get("recall_paths") or []
                } | candidate_recall_paths
                # 责任行的“当前事项”语义只作为协办侧的当前证据路径，
                # 避免无排序责任列表被投影成主办明示路径。
                if role == "协办" and candidate.get("structured_source_facts"):
                    role_recall_paths.add("inline_responsibility_row")
                path["recall_paths"] = sorted(role_recall_paths)
                path["authority_function_proofs"] = list({
                    str(proof.get("函数ID") or ""): proof
                    for item in eligible
                    for proof in [item.get("authority_function_proof")]
                    if isinstance(proof, dict)
                    and str(proof.get("函数ID") or "")
                }.values())
                role_evidence[role] = path
        lead_path = role_evidence.get("主办")
        responsibility_ids = sorted({
            responsibility_id
            for evidence in role_evidence.values()
            for responsibility_id in evidence.get("responsibility_ids") or []
        })
        evidence_refs = [
            evidence
            for path in role_evidence.values()
            for evidence in path.get("evidence_refs") or []
        ]
        recall_paths = sorted({
            path
            for responsibility in candidate.get("responsibilities") or []
            for path in responsibility.get("召回路径") or []
        } | candidate_recall_paths)
        governed_rule_evidence = [
            item["治理规则证据"]
            for item in evaluated
            if isinstance(item.get("治理规则证据"), dict)
            and str(item["治理规则证据"].get("规则ID") or "")
        ]
        # 候选可能同时由 FTS/向量弱检索和受治理的当前责任路径产生。
        # 只有所有职责证据都仅用于检索时，整个候选才是 retrieval-only；
        # 否则候选级旧标记会把合法的市区对口、明示责任或治理规则一起拦掉。
        retrieval_only = bool(evaluated) and all(
            bool(item.get("retrieval_only")) for item in evaluated
        )
        structured_source_facts = deepcopy(
            candidate.get("structured_source_facts") or []
        )
        structured_assignment_scopes = sorted({
            str(fact.get("scope") or "")
            for fact in structured_source_facts
            if isinstance(fact, dict) and str(fact.get("scope") or "")
        } | {
            str(value)
            for value in candidate.get("structured_assignment_scopes") or []
            if str(value)
        })
        row = {
            "unit": unit,
            "collective_actor": unit in rules.placeholders,
            "evidence_grade": best["evidence_grade"],
            "是否有效": bool(best.get("是否有效")),
            "responsibility_relation": best["responsibility_relation"],
            "permission_natures": list(best.get("permission_natures") or []),
            "ability_usage": best.get("ability_usage"),
            "responsibility_ids": responsibility_ids,
            "evidence_refs": evidence_refs,
            "matched_conditions": best["matched_conditions"],
            "unmatched_conditions": best["unmatched_conditions"],
            "role_eligibility": [
                role for role in ("主办", "协办") if role in role_evidence
            ],
            "role_evidence": role_evidence,
            "action_matched": best["action_matched"],
            "recall_paths": recall_paths,
            "governed_rule_ids": sorted({
                str(item.get("规则ID") or "")
                for item in governed_rule_evidence
                if str(item.get("规则ID") or "")
            }),
            "governed_rule_evidence": governed_rule_evidence,
            "当前责任明示": bool(best.get("当前责任明示")),
            "当前责任调用": best.get("当前责任调用"),
            "主体溯源": best.get("主体溯源"),
            "actor_projections": list(candidate.get("actor_projections") or []),
            "graph_rag_evidence": list(candidate.get("graph_rag_evidence") or []),
            "authority_function_proofs": list({
                str(proof.get("函数ID") or ""): proof
                for proof in [
                    *(candidate.get("authority_function_proofs") or []),
                    *(
                        proof
                        for path in role_evidence.values()
                        for proof in path.get("authority_function_proofs") or []
                    ),
                ]
                if isinstance(proof, dict)
                and str(proof.get("函数ID") or "")
            }.values()),
            "structured_source_facts": structured_source_facts,
            "structured_assignment_scopes": structured_assignment_scopes,
            "retrieval_only": retrieval_only,
            "suppressed_by": None,
            "suppression_reason": None,
            "forced_review": bool(retrieval_only),
            "external_org": unit in external_units,
        }
        co_path = role_evidence.get("协办")
        row["eligible_for_lead_adjudication"] = bool(
            lead_path
            and evaluate_role_eligibility(
                row, lead_path, lead_gate, role="lead"
            )["eligible"]
            and not retrieval_only
        )
        if row["eligible_for_lead_adjudication"]:
            row["lead_gate_basis"] = _lead_gate_basis(lead_path)
        row["eligible_for_co_adjudication"] = bool(
            co_path
            and evaluate_role_eligibility(
                row, co_path, co_gate, role="co"
            )["eligible"]
            and not retrieval_only
        )
        rows.append(row)

    _apply_governed_rule_precedence(rows, rules)
    _refresh_eligibility(rows, rules, lead_gate, co_gate)
    _apply_suppression(rows, rules)
    # 压制链可能改变当前证据可见性，重新计算最终布尔资格。
    _refresh_eligibility(rows, rules, lead_gate, co_gate)
    grade_order = {"E1": 0, "E2": 1, "E3": 2}
    rows.sort(key=lambda item: (
        not bool(item.get("eligible_for_lead_adjudication")),
        not bool(item.get("eligible_for_co_adjudication")),
        grade_order.get(str(item.get("evidence_grade") or ""), 3),
        bool(item.get("retrieval_only")),
        str(item.get("unit") or ""),
    ))
    for row in rows:
        row.pop("action_matched", None)

    return {
        "schema_version": "responsibility-evidence-ledger/2.0",
        "work_item_id": work_item_id,
        "rules_revision": rules.revision,
        "rows": rows,
        "gate_snapshot": {
            "lead": {
                "候选资格字段": "eligible_for_lead_adjudication",
                "资格门模式": rules.eligibility_mode("主办"),
                "资格依据": "当前主办责任布尔闭合",
            },
            "co": {
                "候选资格字段": "eligible_for_co_adjudication",
                "资格门模式": rules.eligibility_mode("协办"),
                "资格依据": "当前独立贡献布尔闭合",
            },
        },
        "决策边界": (
            "本台账只提供证据闭合、资格与压制关系，不产出角色。"
            "未取得资格的候选保留用于审计和人工复核。"
        ),
    }

