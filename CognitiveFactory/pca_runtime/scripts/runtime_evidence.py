"""Derive evidence grades from the current WorkItem context.

Evidence grades are runtime conclusions, not persisted responsibility metadata:

* E1: the current source explicitly assigns an actor and responsibility.
* E2: one valid responsibility closes the current action with its scope or
  business object/deliverable.
* E3: partial, broad, or retrieval-only relevance.

Static knowledge stores duty text, applicability, provenance, and validity.
It must not pre-label itself as E1/E2/E3 before a WorkItem exists.
"""

from __future__ import annotations

from typing import Any


RUNTIME_EVIDENCE_GRADES = ("E1", "E2", "E3")
STATIC_EVIDENCE_FIELDS = ("证据等级", "证据等级上限")


def derive_runtime_evidence_grade(
    responsibility: dict[str, Any],
    *,
    action_matched: bool,
    scope_matched: bool,
    object_matched: bool,
    deliverable_matched: bool,
    responsibility_topic_matched: bool = False,
) -> tuple[str, str]:
    """Return ``(grade, basis)`` for one responsibility in one WorkItem.

    The function deliberately ignores legacy static ``证据等级`` fields.
    """
    recall_paths = {
        str(value)
        for value in responsibility.get("召回路径") or []
        if str(value)
    }
    current_call = responsibility.get("当前责任调用") or {}
    call_grade = str(current_call.get("evidence_grade") or "").strip()
    if current_call and call_grade in {"E1", "E2"}:
        return call_grade, (
            "原文局部责任句明确调用"
            if call_grade == "E1"
            else "场景语义对当前责任调用形成受限资格"
        )
    current_explicit = bool(responsibility.get("当前责任明示")) or (
        "e1_explicit" in recall_paths
    )
    if current_explicit:
        return "E1", "当前文明确责任"

    if responsibility.get("仅召回"):
        return "E3", "仅检索召回"

    # Published authority knowledge is source-governed and is joined to the
    # current WorkItem only after an exact object match and jurisdiction check.
    # E2 makes the unit visible to semantic adjudication; it is not a role
    # verdict, and a procedure-stage mismatch remains explicit model evidence.
    if responsibility.get("已发布权责对象闭合"):
        return "E2", "已发布权责与当前事项对象精确闭合"

    if (
        action_matched
        and isinstance(responsibility.get("治理规则证据"), dict)
        and "governed_rule" in recall_paths
    ):
        return "E2", "当前事项命中受治理场景规则"
    if action_matched and "issuer_counterpart_duty_closed" in recall_paths:
        return "E2", "市区对口与当前职责闭合"
    # 已发布主题规则在动作命中时与受治理场景规则同等对待：
    # 规则本身是 approved 知识，动作命中证明当前事项与规则主题闭合。
    if (
        action_matched
        and "topic_owner_rule" in recall_paths
        and isinstance(responsibility.get("治理规则证据"), dict)
    ):
        return "E2", "当前事项命中已发布主题主管规则"
    # 原文明确点名市局并绑定责任谓词，经批准的市区对口关系投影到区局。
    # 唯一缺口是原文名称在市级、区局名称由受治理关系投影，因此定为 E2
    # 而非 E1；动作命中证明当前事项与点名责任闭合。
    if action_matched and "explicit_responsibility_via_counterpart" in recall_paths:
        return "E2", "原文明示责任经批准对口关系投影"
    # 市区对口身份只说明“可能由谁办理”，不说明该单位在当前事项中
    # 被调用。即使命中一个通用动作，也只能作为 E3 候选；只有同一职责
    # 闭合或当前责任调用才能进入 E1/E2 角色资格。
    if "issuer_counterpart_identity_only" in recall_paths:
        return "E3", "仅市区对口身份候选"
    # 集合 E1 地址（"各部门按职责"）+ 具体单位 approved 职责匹配当前
    # 动作：集合地址证明当前存在按职责分工的义务，静态职责证明该单位
    # 在职责矩阵中有对应义务。原文未直接点名该单位，故为 E2 而非 E1。
    if action_matched and "collective_matrix_current" in recall_paths:
        return "E2", "集合责任地址与当前职责矩阵闭合"

    if action_matched and scope_matched:
        return "E2", "当前动作与适用范围在同一职责闭合"
    if action_matched and object_matched:
        return "E2", "当前动作与事项对象在同一职责闭合"
    if action_matched and deliverable_matched:
        return "E2", "当前动作与交付物在同一职责闭合"
    if action_matched and responsibility_topic_matched:
        return "E2", "当前动作与责任主题在同一职责闭合"

    if action_matched:
        return "E3", "仅命中动作"
    if scope_matched:
        return "E3", "仅命中范围"
    if object_matched:
        return "E3", "仅命中事项对象"
    if deliverable_matched:
        return "E3", "仅命中交付物"
    if responsibility_topic_matched:
        return "E3", "仅命中责任主题"
    return "E3", "仅一般能力或弱相关"
