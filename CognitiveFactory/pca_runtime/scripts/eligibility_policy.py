#!/usr/bin/env python3
"""L3 角色资格策略。

本模块只判断候选是否满足进入角色语义裁决的最低证据条件，不计算分数，
也不产生主办/协办结论。返回值用于影子评测、台账诊断和后续资格门切换。
业务条件由 ``07-系统路由约束.json`` 的 ``裁决候选资格`` 提供。
"""

from __future__ import annotations

from typing import Any

from runtime_validity import is_runtime_valid
from responsibility_semantics import semantic_projection


def _as_set(value: Any) -> set[str]:
    if isinstance(value, (list, tuple, set)):
        return {str(item) for item in value if str(item)}
    return {str(value)} if value not in (None, "") else set()


def _path_values(row: dict[str, Any], path: dict[str, Any] | None) -> dict[str, Any]:
    values = dict(row)
    if path:
        values.update(path)
    return values


def _current_structured_fact(
    row: dict[str, Any], *, role: str, scopes: set[str]
) -> bool:
    expected_relations = {
        "lead": {"lead", "joint"},
        "co": {"co", "input", "review", "territory"},
    }[role]
    for fact in row.get("structured_source_facts") or []:
        if not isinstance(fact, dict):
            continue
        scope = str(fact.get("scope") or "")
        relation = str(fact.get("relation") or "")
        grade = str(fact.get("grade") or fact.get("evidence_grade") or "E1")
        status = str(
            fact.get("status") or fact.get("knowledge_status") or "approved"
        )
        if (
            scope in scopes
            and relation in expected_relations
            and grade in {"E1", "E2"}
            and status in {"approved", "verified"}
        ):
            return True
    return False


def _structured_permissions(
    row: dict[str, Any], *, role: str, scopes: set[str]
) -> set[str]:
    """Project a current structured source relation into permission semantics.

    Source-side extraction is intentionally kept separate from the legacy
    ``responsibility_relation`` field.  A row can still carry that field as
    ``核心动作`` even when a governed current source fact explicitly says
    ``co``/``input``/``review``/``territory``.  The projection is only used for
    the boolean eligibility gate; it never selects a unit or emits a role
    decision.
    """
    if role != "co":
        return set()
    relation_permissions = {
        "co": "独立执行",
        "input": "必要输入",
        "review": "专业审核",
        "territory": "属地实施",
    }
    permissions: set[str] = set()
    for fact in row.get("structured_source_facts") or []:
        if not isinstance(fact, dict):
            continue
        scope = str(fact.get("scope") or "")
        relation = str(fact.get("relation") or "")
        grade = str(fact.get("grade") or fact.get("evidence_grade") or "E1")
        status = str(
            fact.get("status") or fact.get("knowledge_status") or "approved"
        )
        permission = relation_permissions.get(relation)
        if (
            permission
            and scope in scopes
            and grade in {"E1", "E2"}
            and status in {"approved", "verified"}
        ):
            permissions.add(permission)
    return permissions


def _responsibility_call(values: dict[str, Any]) -> dict[str, Any]:
    for key in ("当前责任调用", "current_responsibility_call"):
        call = values.get(key)
        if isinstance(call, dict):
            return call
    return {}


def evaluate_role_eligibility(
    row: dict[str, Any],
    path: dict[str, Any] | None,
    gate: dict[str, Any],
    *,
    role: str,
) -> dict[str, Any]:
    """返回候选进入指定角色裁决的布尔资格及原因。

    ``eligible`` 是唯一资格结论；``basis``/``missing`` 仅用于审计和对照。
    本函数不接受或读取任何角色分数、权重或数值阈值。
    """
    if role not in {"lead", "co"}:
        raise ValueError(f"unsupported role: {role}")

    contract = gate.get("裁决候选资格") or {}
    basis: list[str] = []
    missing: list[str] = []
    values = _path_values(row, path)
    if not path:
        return {
            "mode": "shadow_boolean_v1",
            "eligible": False,
            "basis": [],
            "missing": ["缺少角色职责证据"],
        }

    if contract.get("要求运行有效", True) and not (
        is_runtime_valid(row) and is_runtime_valid(path)
    ):
        missing.append("运行知识无效")
    if values.get("external_org"):
        missing.append("区外机构")
    if values.get("retrieval_only"):
        missing.append("仅召回候选")
    if values.get("suppressed_by"):
        missing.append("被集合压制")
    if values.get("excluded_all_responsibilities"):
        missing.append("命中不适用条件")
    if role == "lead" and contract.get("集合主体不得主办") and values.get(
        "collective_actor"
    ):
        missing.append("集合主体不得主办")

    required_role = str(contract.get("要求可承担角色") or "")
    if required_role and required_role not in _as_set(values.get("role_eligibility")):
        missing.append(f"职责不支持{required_role}")

    current_scopes = _as_set(contract.get("当前责任范围")) or {
        "current_territory_task",
        "current_territory_collective_matrix",
        "current_territory_dimension",
    }
    structured_current = _current_structured_fact(
        row, role=role, scopes=current_scopes
    )
    structured_scopes = {
        str(fact.get("scope") or "")
        for fact in row.get("structured_source_facts") or []
        if isinstance(fact, dict) and str(fact.get("scope") or "")
    }
    if structured_scopes and not (structured_scopes & current_scopes):
        missing.append("结构化责任事实不属于当前辖域")

    allowed_grades = _as_set(contract.get("允许证据等级"))
    recall_paths = _as_set(values.get("recall_paths"))
    exception_paths = _as_set(contract.get("允许候选例外路径"))
    grade_ok = not allowed_grades or str(values.get("evidence_grade") or "") in allowed_grades
    exception_hit = bool(recall_paths & exception_paths)
    if not grade_ok and not exception_hit and not structured_current:
        missing.append("证据等级不满足")
    elif exception_hit and not grade_ok:
        basis.append("受治理候选例外路径")

    if missing:
        return {
            "mode": "shadow_boolean_v1",
            "eligible": False,
            "basis": basis,
            "missing": sorted(set(missing)),
        }

    current_paths = _as_set(contract.get("当前事项证据路径"))
    current_hit_paths = recall_paths & current_paths
    # Some paths prove only that a unit belongs in the closed candidate set.
    # They do not prove that the current WorkItem calls an independent co-duty.
    # A ContributionCall or another governed current-duty path may still close
    # the same candidate, but candidate generation itself cannot do so.
    candidate_only_paths = _as_set(contract.get("仅候选不得独立确权路径"))
    candidate_only_hits = current_hit_paths & candidate_only_paths
    current_hit_paths -= candidate_only_paths
    current_hit = bool(current_hit_paths)
    current_call = _responsibility_call(values)
    call_contract = str(
        current_call.get("responsibility_contract") or ""
    ).strip()
    if "current_responsibility_call" in current_hit_paths:
        required_contract = (
            "LeadResponsibilityCall" if role == "lead" else "ContributionCall"
        )
        if call_contract != required_contract:
            # ``current_responsibility_call`` is an evidence path, not evidence
            # by itself.  A row can also carry a separately closed current-duty
            # path (for example a governed topic/counterpart proof).  The old
            # implementation treated the orphan call path as a global failure
            # and appended a missing-proof error even when that other path was
            # valid, which incorrectly downgraded otherwise eligible candidates.
            current_hit_paths.discard("current_responsibility_call")
            current_hit = bool(current_hit_paths)
            basis.append("孤立当前责任调用路径已忽略")
            if not current_hit:
                missing.append(
                    "当前责任调用不属于主办核心责任"
                    if role == "lead"
                    else "当前责任调用不属于协办独立贡献"
                )
    if structured_current:
        basis.append("当前结构化责任事实")
    if candidate_only_hits:
        basis.append("候选生成路径不构成当前责任")

    if role == "lead":
        if current_hit:
            basis.append("当前事项证据路径")
        action_scope = bool(
            contract.get("允许同一职责内动作与范围闭合")
            and values.get("action_matched")
            and values.get("scope_matched")
        )
        action_object = bool(
            contract.get("允许同一职责内动作与对象闭合")
            and values.get("action_matched")
            and values.get("object_matched")
            and "action_object" in recall_paths
        )
        action_topic = bool(
            contract.get("允许同一职责内动作与责任主题闭合")
            and values.get("action_matched")
            and values.get("responsibility_topic_matched")
            and "action_responsibility_topic" in recall_paths
        )
        projection = bool(
            contract.get("允许当前主体层级投影")
            and values.get("actor_projections")
            and values.get("action_matched", True)
        )
        if action_scope:
            basis.append("动作与范围闭合")
        if action_object:
            basis.append("动作与对象闭合")
        if action_topic:
            basis.append("动作与责任主题闭合")
        if projection:
            basis.append("当前主体层级投影")
        eligible = bool(
            structured_current or current_hit or action_scope or action_object
            or action_topic or projection
        )
        if not eligible:
            missing.append("缺少当前主办责任闭合")
    else:
        relation = str(values.get("responsibility_relation") or "")
        allowed_permissions = _as_set(
            contract.get("独立贡献权限性质")
            or contract.get("独立贡献职责关系")
        )
        permissions = set(semantic_projection(values)["权限性质"])
        # Current source facts are authoritative for the *kind* of current
        # contribution, while the model still decides whether that candidate
        # should be selected.  Do not let a stale/flattened legacy relation
        # hide a governed ``co``/``input``/``review``/``territory`` fact.
        permissions.update(
            _structured_permissions(values, role=role, scopes=current_scopes)
        )
        if allowed_permissions and not (
            permissions & allowed_permissions or relation in allowed_permissions
        ):
            missing.append("职责关系不表示独立协办贡献")
        contribution_signals = _as_set(contract.get("贡献闭合字段"))
        signal_values = {
            "action_matched": bool(values.get("action_matched")),
            "object_matched": bool(values.get("object_matched")),
            "deliverable_matched": bool(values.get("deliverable_matched")),
            "responsibility_topic_matched": bool(
                values.get("responsibility_topic_matched")
            ),
            "structured_source_fact": structured_current,
        }
        contribution_hit = any(signal_values.get(key, False) for key in contribution_signals)
        explicit = bool(
            contract.get("允许明示责任独立闭合")
            and (
                recall_paths
                & _as_set(contract.get("明示责任路径"))
                - candidate_only_paths
            )
        )
        if call_contract == "ContributionCall":
            contribution_type = str(
                current_call.get("contribution_type") or ""
            ).strip()
            allowed_types = _as_set(contract.get("允许独立贡献类型"))
            if allowed_types and contribution_type not in allowed_types:
                missing.append("协办独立贡献类型不受支持")
            else:
                basis.append(f"独立贡献调用:{contribution_type}")
        if current_hit:
            basis.append("当前事项证据路径")
        if explicit:
            basis.append("原文明示责任")
        if contribution_hit:
            basis.append("独立贡献闭合")
        if not (structured_current or current_hit or explicit):
            missing.append("缺少当前协办证据路径")
        if not contribution_hit and not explicit:
            missing.append("缺少独立贡献闭合")
        eligible = not missing

    return {
        "mode": "shadow_boolean_v1",
        "eligible": bool(eligible and not missing),
        "basis": sorted(set(basis)),
        "missing": sorted(set(missing)),
    }
