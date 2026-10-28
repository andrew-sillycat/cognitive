"""把分层规则源编译成统一的运行时规则目录。

源 JSON 仍保留各类规则的业务字段；运行时索引、评测展示和模型上下文只
消费这里生成的统一目录，避免每个消费者递归猜测 DSL 结构。
"""

from __future__ import annotations

from typing import Any, Iterable


DISABLED_STATES = {"disabled", "deprecated", "quarantined", "quarantine"}
NUMERIC_PRIORITY_KEYS = {"优先级", "priority", "precedence_rank"}
ROUTING_PROFILE_IDS = frozenset({
    "read_circulate",
    "reply_consultation",
    "assign_execution",
    "submit_material",
    "implement_resolution",
    "escalate_upward",
})


def _object_list(value: Any, label: str) -> list[dict[str, Any]]:
    if not isinstance(value, list):
        raise ValueError(f"06-业务路由规则.json 必须提供 {label} 数组")
    if not all(isinstance(row, dict) for row in value):
        raise ValueError(f"{label} 中存在非对象记录")
    return value


def _unique_ids(records: list[dict[str, Any]], label: str) -> set[str]:
    ids = [str(row.get("id") or "").strip() for row in records]
    if any(not rule_id for rule_id in ids):
        raise ValueError(f"{label} 中存在缺少 id 的记录")
    duplicates = sorted({rule_id for rule_id in ids if ids.count(rule_id) > 1})
    if duplicates:
        raise ValueError(f"{label} id 重复: {duplicates}")
    return set(ids)


def _business_runtime_view(source: dict[str, Any]) -> dict[str, Any]:
    """校验八种上下文场景与六种拟办路由 profile。"""
    processing_modes = _object_list(source.get("办理模式"), "办理模式")
    mode_rules = _object_list(source.get("办理规则"), "办理规则")
    groups = _object_list(source.get("规则组"), "规则组")
    topic_rules = _object_list(source.get("全局主题规则"), "全局主题规则")

    mode_ids = _unique_ids(processing_modes, "办理模式")
    mode_rule_ids = _unique_ids(mode_rules, "办理规则")
    group_ids = _unique_ids(groups, "规则组")
    topic_rule_ids = _unique_ids(topic_rules, "全局主题规则")
    if len(mode_ids) != 8:
        raise ValueError(f"办理模式必须且只能有八种上下文场景，当前为 {len(mode_ids)}")
    missing_profiles = sorted(
        mode_id for mode_id in mode_ids
        if str(next(row for row in processing_modes if str(row.get("id") or "") == mode_id).get("routing_profile") or "")
        not in ROUTING_PROFILE_IDS
    )
    if missing_profiles:
        raise ValueError(f"办理模式缺少有效 routing_profile: {missing_profiles}")

    all_rule_ids = mode_rule_ids | topic_rule_ids
    compiled_groups: list[dict[str, Any]] = []
    groups_by_mode: dict[str, set[str]] = {mode_id: set() for mode_id in mode_ids}
    for group in groups:
        group_id = str(group["id"])
        group_modes = _texts(group.get("processing_modes"))
        unknown_modes = sorted(set(group_modes) - mode_ids)
        if unknown_modes:
            raise ValueError(f"规则组 {group_id} 引用未知办理模式: {unknown_modes}")
        for mode_id in group_modes:
            groups_by_mode[mode_id].add(group_id)
        child_rules = _object_list(group.get("子规则"), f"规则组 {group_id}.子规则")
        child_ids = _unique_ids(child_rules, f"规则组 {group_id}.子规则")
        duplicates = sorted(all_rule_ids & child_ids)
        if duplicates:
            raise ValueError(f"业务规则 id 重复: {duplicates}")
        all_rule_ids.update(child_ids)
        compiled_rules: list[dict[str, Any]] = []
        for rule in child_rules:
            if rule.get("rule_group_id") or rule.get("processing_modes"):
                raise ValueError(
                    f"子规则 {rule['id']} 不得重复声明 rule_group_id 或 processing_modes"
                )
            compiled_rule = {
                **rule,
                "rule_group_id": group_id,
                "processing_modes": list(group_modes),
                "precedence": str(rule.get("precedence") or group.get("precedence") or ""),
                "conflict_group": str(
                    rule.get("conflict_group") or group.get("conflict_group") or ""
                ),
            }
            if rule.get("allow_when_scene_unknown") or group.get("allow_when_scene_unknown"):
                compiled_rule["allow_when_scene_unknown"] = True
            compiled_rules.append(compiled_rule)
        compiled_groups.append({
            **{key: value for key, value in group.items() if key != "子规则"},
            "rule_count": len(compiled_rules),
            "rule_ids": [str(rule["id"]) for rule in compiled_rules],
            "rules": compiled_rules,
        })

    rules_by_mode: dict[str, set[str]] = {
        mode_id: set() for mode_id in mode_ids
    }
    for rule in mode_rules:
        rule_id = str(rule["id"])
        applies_to = _texts(rule.get("applies_to"))
        unknown_modes = sorted(set(applies_to) - mode_ids)
        if unknown_modes:
            raise ValueError(f"办理规则 {rule_id} 引用未知办理模式: {unknown_modes}")
        for mode_id in applies_to:
            rules_by_mode[mode_id].add(rule_id)

    for mode in processing_modes:
        mode_id = str(mode["id"])
        declared_rules = set(_texts(mode.get("办理规则")))
        declared_groups = set(_texts(mode.get("规则组")))
        if declared_rules != rules_by_mode[mode_id]:
            raise ValueError(f"办理模式 {mode_id} 的办理规则连线与规则定义不一致")
        if declared_groups != groups_by_mode[mode_id]:
            raise ValueError(f"办理模式 {mode_id} 的规则组连线与规则定义不一致")

    return {
        **source,
        "processing_modes": processing_modes,
        "routing_profiles": sorted(ROUTING_PROFILE_IDS),
        "processing_mode_rules": mode_rules,
        "governed_rule_groups": compiled_groups,
        "topic_owner_rules": topic_rules,
    }


def _rule_source_locator(mode_source: dict[str, Any], rule_id: str) -> str:
    for index, rule in enumerate(mode_source.get("办理规则") or []):
        if isinstance(rule, dict) and str(rule.get("id") or "") == rule_id:
            return f"办理规则/{index}"
    for group_index, group in enumerate(mode_source.get("规则组") or []):
        if not isinstance(group, dict):
            continue
        for rule_index, rule in enumerate(group.get("子规则") or []):
            if isinstance(rule, dict) and str(rule.get("id") or "") == rule_id:
                return f"规则组/{group_index}/子规则/{rule_index}"
    for index, rule in enumerate(mode_source.get("全局主题规则") or []):
        if isinstance(rule, dict) and str(rule.get("id") or "") == rule_id:
            return f"全局主题规则/{index}"
    return "未知规则"


def compose_routing_policy(
    business: dict[str, Any],
    system: dict[str, Any],
) -> dict[str, Any]:
    """在内存中组合业务规则和系统约束。

    两个源文件保持独立所有权；组合对象只为兼容运行时现有读取接口，
    不持久化，也不复制回知识目录。
    """
    revision = str(business.get("revision") or system.get("revision") or "")
    business_rules = _business_runtime_view(business.get("业务路由规则") or {})
    system_constraints = system.get("任务拆分与办理模式约束") or {}
    discrimination = {
        "revision": revision,
        **(system.get("判别规则") or {}),
    }
    if not business_rules or not system_constraints or not discrimination:
        raise ValueError("路由规则源不完整：业务规则和系统约束均为必需")
    revisions = {
        str(business.get("revision") or ""),
        str(system.get("revision") or ""),
    }
    revisions.discard("")
    if len(revisions) != 1:
        raise ValueError(f"路由规则源版本不一致: {sorted(revisions)}")
    return {
        "schema_version": "futian-routing-policy-composed/1.0",
        "revision": next(iter(revisions)),
        "purpose": "运行时内存组合的路由规则视图",
        "规则目录定义": system.get("规则目录定义") or {},
        "判别规则": discrimination,
        "任务拆分与办理模式规则": {
            "revision": revision,
            **system_constraints,
            **business_rules,
        },
    }


def _list(value: Any) -> list[Any]:
    if value in (None, ""):
        return []
    return list(value) if isinstance(value, (list, tuple, set)) else [value]


def _texts(value: Any) -> list[str]:
    return [str(item).strip() for item in _list(value) if str(item).strip()]


def _trigger_terms(value: Any) -> set[str]:
    terms: set[str] = set()
    if isinstance(value, dict):
        for key, child in value.items():
            lowered = str(key).lower()
            if any(token in lowered for token in (
                "term", "keyword", "surface", "trigger", "词面", "触发",
            )):
                terms.update(_texts(child))
            terms.update(_trigger_terms(child))
    elif isinstance(value, list):
        for child in value:
            terms.update(_trigger_terms(child))
    return terms


def _enabled(rule: dict[str, Any]) -> bool:
    status = str(
        rule.get("knowledge_status")
        or rule.get("status")
        or "active"
    ).strip().lower()
    return status not in DISABLED_STATES


def _rule_name(rule: dict[str, Any], rule_id: str) -> str:
    for field in ("name", "label", "capability_name", "title"):
        value = str(rule.get(field) or "").strip()
        if value:
            return value
    return rule_id


def _boundary(rule: dict[str, Any]) -> list[str]:
    values: list[str] = []
    for field in (
        "prohibited_inference", "exclude", "boundary",
        "counterexamples_or_boundaries", "negative_examples",
    ):
        values.extend(_texts(rule.get(field)))
    return list(dict.fromkeys(values))


def _evidence_requirements(rule: dict[str, Any]) -> list[Any]:
    for field in ("required_evidence", "input_fact_conditions", "when"):
        value = rule.get(field)
        if value not in (None, "", [], {}):
            return _list(value)
    return []


def _effects(rule: dict[str, Any]) -> list[str]:
    values: list[str] = []
    for field in (
        "decision_effect", "include", "inferable_conclusions", "instruction",
    ):
        values.extend(_texts(rule.get(field)))
    return list(dict.fromkeys(values))


def _system_rule_specs(
    policy: dict[str, Any],
) -> list[tuple[str, str, str, Any, str]]:
    """读取规则目录契约声明的系统规则源段。

    系统规则没有逐条 ``id``，因此使用稳定的 ``SYS-<section>-<field>``
    编号。字段清单来自 07-系统路由约束.json 的目录契约，避免评测台和运行时
    各自维护一套“哪些算系统规则”的硬编码。
    """
    contract = policy.get("规则目录定义") or {}
    specs: list[tuple[str, str, str, Any, str]] = []
    sections = {
        "判别规则": policy.get("判别规则") or {},
        "任务拆分与办理模式规则": policy.get("任务拆分与办理模式规则") or {},
    }
    for group in contract.get("源分组") or []:
        if not isinstance(group, dict) or group.get("来源类型") != "系统规则":
            continue
        runtime_path = str(
            group.get("运行时路径") or group.get("路径") or ""
        ).strip()
        section_name = runtime_path.split(".", 1)[0]
        section = sections.get(section_name)
        if section is None:
            continue
        for field in group.get("字段") or []:
            key = str(field).strip()
            if not key or key not in section or section[key] in (None, "", [], {}):
                continue
            specs.append((
                f"SYS-{section_name}-{key}",
                key,
                str(group.get("执行阶段") or "平台校验"),
                section[key],
                f"{str(group.get('路径') or section_name)}/{key}",
            ))
    return specs


def _source_group(policy: dict[str, Any], path: str) -> dict[str, Any]:
    for group in (policy.get("规则目录定义") or {}).get("源分组") or []:
        if not isinstance(group, dict):
            continue
        declared = str(group.get("运行时路径") or group.get("路径") or "")
        if declared == path:
            return group
    return {}


def _assert_source_contract(policy: dict[str, Any]) -> None:
    """在加载边界拒绝回退到数字优先级或不完整目录契约。"""
    contract = policy.get("规则目录定义") or {}
    fields = contract.get("目录字段") or []
    if not contract.get("唯一规则编号") or not fields:
        raise ValueError("07-系统路由约束.json 缺少规则目录契约")

    def walk(value: Any, path: str = "") -> None:
        if isinstance(value, dict):
            for key, child in value.items():
                if key in NUMERIC_PRIORITY_KEYS:
                    raise ValueError(f"规则源禁止数字优先级: {path}/{key}")
                walk(child, f"{path}/{key}")
        elif isinstance(value, list):
            for index, child in enumerate(value):
                walk(child, f"{path}/{index}")

    walk(policy)


def _record(
    rule: dict[str, Any],
    *,
    rule_id: str,
    source_type: str,
    stage: str,
    source_path: str,
    inherited_scenes: Iterable[str] = (),
    inherited_layer: str = "",
    inherited_conflict_group: str = "",
) -> dict[str, Any]:
    modes = _texts(rule.get("applies_to") or rule.get("processing_modes"))
    if not modes:
        modes = _texts(inherited_scenes)
    return {
        "规则ID": rule_id,
        "名称": _rule_name(rule, rule_id),
        "来源类型": source_type,
        "执行阶段": stage,
        "适用办理模式": modes,
        "规则类别": str(rule.get("category") or rule.get("rule_type") or ""),
        "目标角色": str(rule.get("target_role") or ""),
        "规则层级代码": str(rule.get("precedence") or inherited_layer or ""),
        "冲突组": str(rule.get("conflict_group") or inherited_conflict_group or ""),
        "触发词": sorted(_trigger_terms(rule)),
        "证据要求": _evidence_requirements(rule),
        "排除边界": _boundary(rule),
        "执行效果": _effects(rule),
        "是否有效": _enabled(rule),
        "来源路径": source_path,
    }


def compile_runtime_rule_catalog(
    policy: dict[str, Any],
    cards: dict[str, Any],
) -> dict[str, Any]:
    """返回字段统一、ID 唯一的运行时规则目录。"""
    _assert_source_contract(policy)
    mode_source = policy.get("任务拆分与办理模式规则") or {}
    records: list[dict[str, Any]] = []

    for rule_id, name, stage, value, source_path in _system_rule_specs(policy):
        records.append(_record(
            {
                "id": rule_id,
                "name": name,
                "description": str(value),
                "instruction": value,
                "category": "平台保护",
                "status": "approved",
            },
            rule_id=rule_id,
            source_type="系统规则",
            stage=stage,
            source_path=source_path,
        ))

    global_invariants = mode_source.get("global_invariants") or {}
    invariant_meta = _source_group(policy, "任务拆分与办理模式规则")
    for group_name, stage in (
        ("routing_extraction_rules", "事实抽取与校验"),
        ("assist_evidence_rules", "协办候选召回"),
        ("actor_resolution_rules", "主体解析"),
    ):
        for index, rule in enumerate(global_invariants.get(group_name) or []):
            if not isinstance(rule, dict):
                continue
            rule_id = str(rule.get("id") or rule.get("rule_id") or "").strip()
            if not rule_id:
                continue
            records.append(_record(
                rule,
                rule_id=rule_id,
                source_type="全局规则",
                stage=stage,
                source_path=(
                    f"{str(invariant_meta.get('路径') or '07-系统路由约束.json/任务拆分与办理模式约束')}"
                    f"/global_invariants/{group_name}/{index}"
                ),
            ))

    mode_meta = _source_group(policy, "任务拆分与办理模式规则.processing_mode_rules")
    for rule in mode_source.get("processing_mode_rules") or []:
        if not isinstance(rule, dict):
            continue
        rule_id = str(rule.get("id") or "").strip()
        if not rule_id:
            continue
        records.append(_record(
            rule,
            rule_id=rule_id,
            source_type=str(mode_meta.get("来源类型") or "办理规则"),
            stage=str(rule.get("category") or mode_meta.get("执行阶段") or "办理模式处理"),
            source_path=(
                f"{str(mode_meta.get('路径') or '06-业务路由规则.json/业务路由规则/办理规则')}/"
                f"{_rule_source_locator(mode_source, rule_id).removeprefix('办理规则/')}"
            ),
        ))

    governed_meta = _source_group(policy, "任务拆分与办理模式规则.governed_rule_groups")
    for group in mode_source.get("governed_rule_groups") or []:
        if not isinstance(group, dict):
            continue
        for rule in group.get("rules") or []:
            if not isinstance(rule, dict):
                continue
            rule_id = str(rule.get("id") or "").strip()
            if not rule_id:
                continue
            role = str(rule.get("target_role") or "")
            stage = (
                "主办候选裁决" if role == "lead"
                else "协办候选裁决" if role == "co"
                else "候选召回"
            )
            records.append(_record(
                rule,
                rule_id=rule_id,
                source_type=str(governed_meta.get("来源类型") or "职责能力规则"),
                stage=stage,
                source_path=(
                    f"{str(governed_meta.get('路径') or '06-业务路由规则.json/业务路由规则/规则组')}/"
                    f"{_rule_source_locator(mode_source, rule_id).removeprefix('规则组/')}"
                ),
                inherited_scenes=group.get("processing_modes") or [],
                inherited_layer=str(group.get("precedence") or ""),
                inherited_conflict_group=str(group.get("conflict_group") or ""),
            ))

    topic_meta = _source_group(policy, "任务拆分与办理模式规则.topic_owner_rules")
    for rule in mode_source.get("topic_owner_rules") or []:
        if not isinstance(rule, dict):
            continue
        rule_id = str(rule.get("id") or "").strip()
        if not rule_id:
            continue
        records.append(_record(
            rule,
            rule_id=rule_id,
            source_type=str(topic_meta.get("来源类型") or "主题召回规则"),
            stage=str(topic_meta.get("执行阶段") or "主办候选召回"),
            source_path=(
                f"{str(topic_meta.get('路径') or '06-业务路由规则.json/业务路由规则/全局主题规则')}/"
                f"{_rule_source_locator(mode_source, rule_id).removeprefix('全局主题规则/')}"
            ),
        ))

    card_meta = _source_group(policy, "09-裁决知识卡.json.cards")
    for index, card in enumerate(cards.get("cards") or []):
        if not isinstance(card, dict):
            continue
        rule_id = str(card.get("knowledge_card_id") or "").strip()
        if not rule_id:
            continue
        stage = str(
            (card.get("pipeline_stage") or {}).get("stage_name")
            or "裁决知识"
        )
        records.append(_record(
            card,
            rule_id=rule_id,
            source_type=str(card_meta.get("来源类型") or "裁决知识卡"),
            stage=stage or str(card_meta.get("执行阶段") or "裁决辅助"),
            source_path=(
                f"{str(card_meta.get('路径') or '09-裁决知识卡.json/cards')}"
                f"/{index}"
            ),
        ))

    by_id: dict[str, dict[str, Any]] = {}
    duplicates: list[str] = []
    for record in records:
        rule_id = record["规则ID"]
        if rule_id in by_id:
            duplicates.append(rule_id)
            continue
        by_id[rule_id] = record
    if duplicates:
        raise ValueError(f"运行时规则ID重复: {sorted(set(duplicates))}")

    declared_fields = set(
        str(field) for field in ((policy.get("规则目录定义") or {}).get("目录字段") or [])
    )
    if any(set(record) != declared_fields for record in records):
        raise ValueError("规则目录记录字段与 07-系统路由约束.json 的目录契约不一致")

    return {
        "schema_version": "runtime-rule-catalog/1.0",
        "revision": str(policy.get("revision") or ""),
        "source_contract": policy.get("规则目录定义") or {},
        "records": [by_id[key] for key in sorted(by_id)],
    }
