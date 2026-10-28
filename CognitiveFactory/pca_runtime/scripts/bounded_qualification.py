"""Bounded semantic completion for current-responsibility qualification.

The model receives a closed list of units already recalled for one WorkItem.
It may select zero or more units and quote source evidence, but it cannot add a
unit, assign a role, or produce the final routing answer.  Valid selections are
compiled back into neutral E2 ``CurrentResponsibilityCall`` objects; normal
lead/co adjudication still decides the role later.
"""

from __future__ import annotations

import json
from typing import Any

from current_responsibility_call import (
    CONTRIBUTION_CALL,
    PARTICIPATION_OBSERVATION,
)
from processing_mode_responsibility_compiler import (
    attach_current_responsibility_call,
    build_current_responsibility_call,
)


BOUNDED_QUALIFICATION_SYSTEM = """你是福田两办公文拟办的当前责任资格校对器。

你不判断主办或协办，只判断候选单位是否被当前WorkItem实质调用。

严格规则：
1. 只能从每个请求给出的候选单位中选择，禁止新增、改写或归一其他单位。
2. 选择依据必须是：该单位对当前动作、对象或交付成果承担了本次现实办理责任；
   仅主题相关、一般能力相关、发文身份或历史背景均不能选择。
   如请求携带场景资格提示，只能用于理解当前对象与责任性质，
   不得将文档主题本身当成已确认责任。
   对领导批示落实所阅材料：来源机关的本级对口只是资格线索。主名称对应的行政主管
   机关在批示要求落实该材料所涉治理问题时可以具备当前资格；括号内牌子对应的服务
   机构，只有当前义务明确调用走访、诉求协调、平台运营等具体服务动作时才可选择。
   候选如果来自“当前主体观察”，只有原文将该主体与当前动作、对象局部绑定时才可选择。
   候选如果来自“独立贡献”，只有该贡献本身就是当前WorkItem的核心动作或
   核心结果时才可选择；仅为另一主体提供配合、审核、输入或属地支持时不可选择。
3. evidence_id必须从请求给出的证据片段列表中选择，禁止自造证据。
4. 无法确定时必须abstain=true并返回空selected_units。
5. 禁止输出lead、co、role、主办、协办等角色字段。

只输出JSON：
{
  "schema_version": "bounded-current-responsibility-qualification/1.0",
  "decisions": [
    {
      "request_id": "原请求ID",
      "selected_units": ["候选单位简称"],
      "abstain": false,
      "evidence_id": "请求中给出的证据片段ID",
      "basis": "说明当前动作、对象或交付如何调用该候选，不作角色判断"
    }
  ]
}
"""


FORBIDDEN_OUTPUT_KEYS = {
    "lead", "co", "role", "lead_units", "co_units", "主办", "协办", "角色"
}


def _contains_forbidden_key(value: Any) -> bool:
    if isinstance(value, dict):
        return bool(FORBIDDEN_OUTPUT_KEYS.intersection(value)) or any(
            _contains_forbidden_key(child) for child in value.values()
        )
    if isinstance(value, list):
        return any(_contains_forbidden_key(child) for child in value)
    return False


def _eligible_lead(row: dict[str, Any]) -> bool:
    return bool(row.get("eligible_for_lead_adjudication"))


def _current_actor_qualification_rows(
    work_item: dict[str, Any] | None,
    ledger_rows: list[dict[str, Any]],
    current_calls: list[dict[str, Any]] | None = None,
    collective_units: set[str] | None = None,
) -> list[dict[str, Any]]:
    """Project governed current actors into the closed qualification set.

    These rows are visible only to the bounded qualification model.  They do
    not enter the lead ledger and cannot become lead candidates unless the
    model selects them and the selection is compiled into a separate
    ``LeadResponsibilityCall``.
    """
    if not isinstance(work_item, dict):
        return []
    ledger_by_unit = {
        str(row.get("unit") or ""): row
        for row in ledger_rows
        if isinstance(row, dict) and str(row.get("unit") or "")
    }
    projected: list[dict[str, Any]] = []
    seen: set[str] = set()
    call_sources: list[tuple[dict[str, Any], dict[str, Any]]] = []
    for actor in work_item.get("actors") or []:
        if not isinstance(actor, dict):
            continue
        if actor.get("identity_only") or actor.get("hierarchy_projection"):
            continue
        call = actor.get("current_responsibility_call")
        if isinstance(call, dict):
            call_sources.append((call, actor))
    work_item_id = str(work_item.get("work_item_id") or "")
    for call in current_calls or []:
        if not isinstance(call, dict):
            continue
        if str(call.get("work_item_id") or "") != work_item_id:
            continue
        call_sources.append((call, {}))

    seen_calls: set[str] = set()
    for call, actor in call_sources:
        call_marker = str(call.get("call_id") or "") or "|".join((
            str(call.get("unit") or ""),
            str(call.get("responsibility_contract") or ""),
            str(call.get("source_mode") or ""),
        ))
        if call_marker in seen_calls or not call.get("current"):
            continue
        seen_calls.add(call_marker)
        contract = str(call.get("responsibility_contract") or "")
        if contract not in {PARTICIPATION_OBSERVATION, CONTRIBUTION_CALL}:
            continue
        unit = str(
            call.get("unit") or actor.get("normalized_unit") or ""
        ).strip()
        if not unit or unit in seen or unit in (collective_units or set()):
            continue
        base = dict(ledger_by_unit.get(unit) or {})
        if base.get("external_org") or base.get("collective_actor"):
            continue
        seen.add(unit)
        recall_paths = list(base.get("recall_paths") or [])
        if "current_actor_qualification_candidate" not in recall_paths:
            recall_paths.append("current_actor_qualification_candidate")
        base.update({
            "unit": unit,
            "是否有效": True,
            "external_org": False,
            "collective_actor": False,
            "suppressed_by": None,
            "excluded_all_responsibilities": False,
            # This role flag is scoped to the closed qualification question;
            # it is never written back to the runtime lead ledger.
            "role_eligibility": ["主办"],
            "eligible_for_lead_adjudication": False,
            "candidate_only_for_bounded_qualification": True,
            "recall_paths": recall_paths,
            "current_actor_observation": {
                "responsibility_contract": contract,
                "contribution_type": str(call.get("contribution_type") or ""),
                "source_mode": str(call.get("source_mode") or ""),
                "actor_surface": str(call.get("actor_surface") or ""),
                "actions": list(call.get("actions") or []),
                "objects": list(call.get("objects") or []),
                "deliverables": list(call.get("deliverables") or []),
                "evidence": dict(call.get("evidence") or {}),
                "decision_boundary": (
                    "仅作封闭主办资格校对候选，未自动取得主办资格"
                ),
            },
        })
        projected.append(base)
    return projected


def _candidate_rows(
    ledger: dict[str, Any], *, max_candidates: int,
    work_item: dict[str, Any] | None = None,
    current_calls: list[dict[str, Any]] | None = None,
    collective_units: set[str] | None = None,
) -> list[dict[str, Any]]:
    ledger_rows = [
        row for row in ledger.get("rows") or [] if isinstance(row, dict)
    ]
    rows = [
        row for row in ledger.get("rows") or []
        if isinstance(row, dict)
        and str(row.get("unit") or "")
        and bool(row.get("是否有效"))
        and not row.get("external_org")
        and not row.get("collective_actor")
        and not row.get("suppressed_by")
        and not row.get("excluded_all_responsibilities")
        and "主办" in {str(x) for x in row.get("role_eligibility") or []}
    ]
    by_unit = {str(row.get("unit") or ""): row for row in rows}
    for row in _current_actor_qualification_rows(
        work_item, ledger_rows, current_calls, collective_units
    ):
        unit = str(row.get("unit") or "")
        if unit:
            by_unit[unit] = row
    rows = list(by_unit.values())
    rows.sort(key=lambda row: (
        not bool(row.get("candidate_only_for_bounded_qualification")),
        str(row.get("evidence_grade") or ""),
        str(row.get("unit") or ""),
    ))
    return rows[:max(1, int(max_candidates))]


def _responsibility_excerpt(
    row: dict[str, Any], responsibility_detail: dict[str, Any]
) -> list[dict[str, Any]]:
    details: list[dict[str, Any]] = []
    for responsibility_id in row.get("responsibility_ids") or []:
        detail = responsibility_detail.get(str(responsibility_id)) or {}
        if not detail:
            continue
        text = str(detail.get("职责原文") or "").strip()
        details.append({
            "职责ID": str(responsibility_id),
            "权限性质": detail.get("权限性质") or detail.get("permission_natures") or [],
            "职责原文": text[:320],
            "锚点": detail.get("锚点"),
        })
        if len(details) >= 3:
            break
    return details


def _evidence_options(request: dict[str, Any]) -> list[dict[str, str]]:
    """Freeze exact source snippets for closed evidence selection."""
    import re

    source = str((request.get("evidence") or {}).get("quote") or "").strip()
    obligation = str(request.get("obligation_text") or "").strip()
    texts: list[str] = []
    for value in (source, obligation):
        for match in re.finditer(r"[^。！？；;\n]+[。！？；;]?", value):
            clause = match.group(0).strip()
            if not clause or clause in texts:
                continue
            if len(clause) <= 600:
                texts.append(clause)
            else:
                texts.extend(
                    clause[start:start + 600]
                    for start in range(0, len(clause), 600)
                )
    if not texts and source:
        texts = [source[:600]]
    return [
        {"evidence_id": f"E{index:02d}", "quote": text}
        for index, text in enumerate(texts[:20], start=1)
    ]


def _request_payload(
    request: dict[str, Any],
    rows: list[dict[str, Any]],
    responsibility_detail: dict[str, Any],
) -> dict[str, Any]:
    source_authority_by_unit: dict[str, list[dict[str, Any]]] = {}
    for value in (
        (request.get("document_context") or {}).get(
            "source_authority_candidates"
        ) or []
    ):
        if not isinstance(value, dict) or not str(value.get("unit") or ""):
            continue
        source_authority_by_unit.setdefault(
            str(value.get("unit") or ""), []
        ).append(value)
    return {
        "request_id": request.get("request_id"),
        "compiler_id": request.get("compiler_id"),
        "work_item_id": request.get("work_item_id"),
        "当前义务": request.get("obligation_text"),
        "动作": request.get("actions") or [],
        "对象": request.get("objects") or [],
        "交付成果": request.get("deliverables") or [],
        "文档上下文": request.get("document_context") or {},
        "场景资格提示": request.get("qualification_guidance") or "",
        "来源机关牌子边界": dict(
            request.get("source_authority_qualification_policy") or {}
        ),
        "证据片段": _evidence_options(request),
        "候选单位": [
            {
                "unit": row.get("unit"),
                "召回依据": list(row.get("recall_paths") or []),
                "命中条件": list(row.get("matched_conditions") or []),
                "职责证据": _responsibility_excerpt(row, responsibility_detail),
                "权威证明候选": list(
                    row.get("authority_proof_evidence") or []
                )[:3],
                "组织属性": dict(row.get("organization_profile") or {}),
                "当前主体观察": dict(
                    row.get("current_actor_observation") or {}
                ),
                "来源机关对口": source_authority_by_unit.get(
                    str(row.get("unit") or ""), []
                ),
            }
            for row in rows
        ],
        "决策边界": request.get("decision_boundary"),
    }


def _apply_source_authority_qualification_boundary(
    request: dict[str, Any], rows: list[dict[str, Any]]
) -> list[dict[str, Any]]:
    """Keep broad governance and concrete service execution distinct.

    The policy is activated only by a governed scene compiler.  It removes a
    parenthetical service-brand counterpart from *lead qualification* when the
    current WorkItem contains no configured concrete service action and the
    primary administrative counterpart is also present.  The unit remains
    available to the independent-contribution/co branch.
    """
    policy = request.get("source_authority_qualification_policy") or {}
    if not isinstance(policy, dict) or not policy.get("enabled"):
        return rows
    source_candidates = (
        (request.get("document_context") or {}).get(
            "source_authority_candidates"
        ) or []
    )
    primary_units = {
        str(row.get("unit") or "")
        for row in source_candidates
        if isinstance(row, dict)
        and str(row.get("mention_kind") or "") == "primary_source_agency"
    }
    service_units = {
        str(row.get("unit") or "")
        for row in source_candidates
        if isinstance(row, dict)
        and str(row.get("mention_kind") or "") == "parenthetical_brand"
    }
    row_units = {str(row.get("unit") or "") for row in rows}
    if not (primary_units & row_units) or not (service_units & row_units):
        return rows
    current_text = "\n".join((
        str(request.get("obligation_text") or ""),
        " ".join(str(value) for value in request.get("actions") or []),
        " ".join(str(value) for value in request.get("objects") or []),
        " ".join(str(value) for value in request.get("deliverables") or []),
    ))
    concrete_terms = [
        str(value).strip()
        for value in policy.get("具体服务动作词") or []
        if str(value).strip()
    ]
    matched_terms = [term for term in concrete_terms if term in current_text]
    if matched_terms:
        request["source_authority_service_action_hits"] = matched_terms
        return rows
    suppressed = sorted(service_units & row_units)
    if not suppressed:
        return rows
    request.setdefault("qualification_candidate_suppressions", []).append({
        "units": suppressed,
        "reason": "parenthetical_service_without_current_concrete_action",
        "boundary": str(policy.get("未命中处理") or ""),
    })
    return [
        row for row in rows if str(row.get("unit") or "") not in suppressed
    ]


def _selected_evidence_quote(
    decision: dict[str, Any], request: dict[str, Any]
) -> str:
    evidence_id = str(decision.get("evidence_id") or "").strip()
    if evidence_id:
        by_id = {
            str(row.get("evidence_id") or ""): str(row.get("quote") or "")
            for row in _evidence_options(request)
        }
        if evidence_id in by_id:
            return by_id[evidence_id]
    # Strict backward-compatible path for older adapters and tests.
    quote = str(decision.get("evidence_quote") or "").strip()
    source = str((request.get("evidence") or {}).get("quote") or "")
    obligation = str(request.get("obligation_text") or "")
    if len(quote) < 4:
        return ""
    return quote if quote in source or quote in obligation else ""


def _verified_contribution_overlap(
    packet: dict[str, Any],
    *,
    work_item_id: str,
    unit: str,
    actions: Any,
    objects: Any,
    deliverables: Any,
) -> dict[str, Any] | None:
    """Return a source-verified co call that covers the same current duty.

    A qualification request is allowed to add a lead call when a unit merely
    has a neutral observation or a different contribution.  It must not add a
    second lead call for the same WorkItem/action/object after the source
    compiler has already bound that unit to a ``ContributionCall``.  That
    duplicate was the reason an explicit co assignment could be promoted to a
    parallel lead by the bounded model call.
    """
    def values(value: Any) -> set[str]:
        result: set[str] = set()
        for row in value or []:
            text = str(
                row.get("text") if isinstance(row, dict) else row
                or ""
            ).strip()
            if text:
                result.add(text)
        return result

    request_actions = values(actions)
    request_objects = values(objects)
    request_deliverables = values(deliverables)
    for call in packet.get("current_responsibility_calls") or []:
        if not isinstance(call, dict):
            continue
        if str(call.get("work_item_id") or "").strip() != str(work_item_id or "").strip():
            continue
        if str(call.get("unit") or "").strip() != str(unit or "").strip():
            continue
        if str(call.get("responsibility_contract") or "") != "ContributionCall":
            continue
        if not bool(call.get("local_relation_verified")):
            continue
        call_actions = values(call.get("actions"))
        call_objects = values(call.get("objects"))
        call_deliverables = values(call.get("deliverables"))
        action_overlap = bool(request_actions and call_actions & request_actions)
        object_overlap = bool(request_objects and call_objects & request_objects)
        deliverable_overlap = bool(
            request_deliverables and call_deliverables & request_deliverables
        )
        # A current action plus either its object or delivery is enough to
        # establish that the two calls describe the same responsibility.
        if action_overlap and (object_overlap or deliverable_overlap):
            return call
    return None


def _candidate_support_only_for_non_financial_item(
    row: dict[str, Any],
    request: dict[str, Any],
    responsibility_detail: dict[str, Any],
    policy: dict[str, Any],
) -> tuple[bool, dict[str, Any]]:
    """Classify a duplicate source-co candidate as horizontal support.

    The check is deliberately semantic and data-driven: it reads the policy
    vocabulary and the candidate's governed duty text.  It does not name a
    department.  A financial candidate remains eligible when the current
    WorkItem itself is a budget, payment, funding or audit delivery.
    """
    boundary = policy.get("横向支撑判别") or {}
    support_terms = {
        str(value).strip() for value in boundary.get("支撑语义") or []
        if str(value).strip()
    }
    core_terms = {
        str(value).strip() for value in boundary.get("核心主管语义") or []
        if str(value).strip()
    }
    request_text = " ".join(
        str(value).strip()
        for value in (
            request.get("actions") or [],
            request.get("objects") or [],
            request.get("deliverables") or [],
            [request.get("obligation_text") or ""],
        )
        for value in value
        if str(value).strip()
    )
    financial_core_terms = {
        "财政", "资金", "经费", "预算", "拨付", "支付", "绩效", "审计",
        "财务", "基金", "承受能力论证",
    }
    if any(term in request_text for term in financial_core_terms):
        return False, {"reason": "current_item_is_financial_or_audit_delivery"}

    ids = [
        str(value).strip() for value in row.get("responsibility_ids") or []
        if str(value).strip()
    ]
    evidence_text: list[str] = []
    for responsibility_id in ids:
        record = responsibility_detail.get(responsibility_id) or {}
        if not isinstance(record, dict):
            continue
        evidence_text.extend(
            str(record.get(key) or "").strip()
            for key in ("职责原文", "原文", "权限性质", "能力用途", "职责关系")
            if str(record.get(key) or "").strip()
        )
    evidence_text.extend(
        str(row.get(key) or "").strip()
        for key in ("职责原文", "权限性质", "能力用途", "职责关系")
        if str(row.get(key) or "").strip()
    )
    evidence = " ".join(evidence_text)
    support_hits = sorted(term for term in support_terms if term in evidence)
    core_hits = sorted(term for term in core_terms if term in evidence)
    # A support phrase in a source-co call is not sufficient by itself.  We
    # only suppress the duplicate lead qualification when the governed duty
    # lacks a stronger document owner signal.
    support_only = bool(support_hits) and not core_hits
    return support_only, {
        "support_hits": support_hits,
        "core_hits": core_hits,
        "responsibility_ids": ids,
    }


def qualify_current_responsibility_requests(
    client: Any,
    packet: dict[str, Any],
    lead_ledgers: list[dict[str, Any]],
    responsibility_detail: dict[str, Any],
    *,
    max_candidates_per_request: int = 8,
    max_selected_units_per_request: int = 3,
    max_tokens: int = 4000,
    verbose: bool = False,
    authority_proof_policy: dict[str, Any] | None = None,
    collective_units: set[str] | None = None,
    lead_role_policy: dict[str, Any] | None = None,
) -> dict[str, Any]:
    """Run one bounded model call and attach validated neutral E2 calls."""
    requests = [
        row for row in packet.get("current_responsibility_qualification_requests") or []
        if isinstance(row, dict) and str(row.get("request_id") or "")
    ]
    ledger_by_work_item = {
        str(ledger.get("work_item_id") or ""): ledger
        for ledger in lead_ledgers
    }
    work_item_by_id = {
        str(item.get("work_item_id") or ""): item
        for item in packet.get("work_items") or []
        if isinstance(item, dict)
    }
    document_actions = {
        str(action.get("text") or action).strip()
        for item in work_item_by_id.values()
        for action in item.get("actions") or []
        if str(action.get("text") if isinstance(action, dict) else action).strip()
    }

    pending: list[tuple[dict[str, Any], list[dict[str, Any]]]] = []
    skipped: list[dict[str, str]] = []
    authority_calls: list[dict[str, Any]] = []
    authority_policy = authority_proof_policy or {}
    lead_role_policy = lead_role_policy or {}
    authority_enabled = bool(authority_policy.get("enabled"))
    allowed_compilers = {
        str(value) for value in authority_policy.get("allowed_compiler_ids") or []
        if str(value)
    }
    source_prefixes = tuple(
        str(value)
        for value in authority_policy.get("allowed_source_id_prefixes") or []
        if str(value)
    )
    allowed_object_matches = {
        str(value) for value in authority_policy.get("allowed_object_matches") or []
        if str(value)
    }
    for request in requests:
        work_item_id = str(request.get("work_item_id") or "")
        ledger = ledger_by_work_item.get(work_item_id) or {}
        # The request exists because no governed current-responsibility call
        # closed this WorkItem.  An unrelated candidate made eligible by a
        # retrieval/rule path must not block qualification of the right unit.
        candidates = _candidate_rows(
            ledger,
            max_candidates=max_candidates_per_request,
            work_item=work_item_by_id.get(work_item_id),
            current_calls=list(packet.get("current_responsibility_calls") or []),
            collective_units=collective_units,
        )
        candidates = _apply_source_authority_qualification_boundary(
            request, candidates
        )
        authority_hits = (
            (((ledger.get("recall_diagnostics") or {}).get("graph_rag") or {})
             .get("authority_proof_shadow") or {}).get("hits") or []
        )
        by_unit: dict[str, list[dict[str, Any]]] = {}
        for hit in authority_hits:
            if not isinstance(hit, dict):
                continue
            unit = str(hit.get("unit") or "")
            if not unit:
                continue
            evidence = {
                "权限性质": str(hit.get("authority") or ""),
                "程序阶段": list(hit.get("stages") or []),
                "责职原文": str(hit.get("evidence_quote") or "")[:320],
                "来源ID": str(hit.get("source_id") or ""),
                "来源锚点": str(hit.get("anchor") or ""),
                "匹配对象": list(hit.get("matched_objects") or []),
                "对象匹配": str(hit.get("object_match") or ""),
                "阶段匹配": bool(hit.get("stage_match")),
                "候选边界": str(hit.get("qualification") or ""),
            }
            if evidence not in by_unit.setdefault(unit, []):
                by_unit[unit].append(evidence)
        candidates = [
            {**row, "authority_proof_evidence": by_unit.get(
                str(row.get("unit") or ""), []
            )}
            for row in candidates
        ]
        authority_qualified_units: set[str] = set()
        if (
            authority_enabled
            and (not allowed_compilers or str(request.get("compiler_id") or "")
                 in allowed_compilers)
        ):
            allowed_units = {str(row.get("unit") or "") for row in candidates}
            item = work_item_by_id.get(work_item_id)
            for hit in authority_hits:
                if not isinstance(hit, dict) or not item:
                    continue
                unit = str(hit.get("unit") or "")
                source_id = str(hit.get("source_id") or "")
                object_match = str(hit.get("object_match") or "")
                jurisdiction = hit.get("jurisdiction_match") or {}
                if unit not in allowed_units or unit in authority_qualified_units:
                    continue
                if source_prefixes and not source_id.startswith(source_prefixes):
                    continue
                if allowed_object_matches and object_match not in allowed_object_matches:
                    continue
                if (
                    authority_policy.get("require_jurisdiction_match")
                    and not bool(jurisdiction.get("matched"))
                ):
                    continue
                evidence = dict(request.get("evidence") or {})
                call = build_current_responsibility_call(
                    work_item=item,
                    surface=unit,
                    unit=unit,
                    relation="execute",
                    evidence=evidence,
                    normalization={
                        "kind": "authority_proof_qualification",
                        "source_surface": unit,
                        "target_unit": unit,
                        "authority_unit_id": str(hit.get("authority_unit_id") or ""),
                    },
                    compiler_id=str(request.get("compiler_id") or ""),
                    source_mode="authority_proof_qualification",
                    evidence_grade="E2",
                    role_candidates=["主办"],
                    call_kind="lead_qualification",
                )
                call["qualification_basis"] = (
                    f"官网职责「{str(hit.get('evidence_quote') or '')[:120]}」"
                    f"与当前对象{list(hit.get('matched_objects') or [])}闭合"
                )
                call["authority_proof"] = {
                    "source_id": source_id,
                    "anchor": str(hit.get("anchor") or ""),
                    "authority": str(hit.get("authority") or ""),
                    "matched_objects": list(hit.get("matched_objects") or []),
                    "object_match": object_match,
                }
                if attach_current_responsibility_call(packet, item, call):
                    authority_calls.append(call)
                    authority_qualified_units.add(unit)
            if authority_qualified_units:
                request["authority_qualified_units"] = sorted(
                    authority_qualified_units
                )
                candidates = [
                    row for row in candidates
                    if str(row.get("unit") or "") not in authority_qualified_units
                ]
        if not candidates:
            if authority_qualified_units:
                request["status"] = "qualified_by_authority_proof"
            else:
                request["status"] = "not_runnable_no_closed_candidates"
                skipped.append({
                    "request_id": str(request.get("request_id") or ""),
                    "reason": "no_closed_candidates",
                })
            continue
        pending.append((request, candidates))

    if not pending:
        trace = {
            "schema_version": "bounded-current-responsibility-qualification/1.0",
            "status": "completed" if authority_calls else "not_called",
            "request_count": len(requests),
            "runnable_count": 0,
            "accepted_call_count": len(authority_calls),
            "accepted_calls": authority_calls,
            "authority_proof_calls": authority_calls,
            "skipped": skipped,
            "decision_boundary": "无待补资格请求时不调用模型",
        }
        packet["bounded_current_responsibility_qualification"] = trace
        return trace

    payload = {
        "schema_version": "bounded-current-responsibility-request-batch/1.0",
        "requests": [
            _request_payload(request, rows, responsibility_detail)
            for request, rows in pending
        ],
        "全局约束": {
            "候选策略": "只能选择每个请求中列出的候选单位",
            "角色策略": "不输出主办协办，只补当前责任资格",
            "证据策略": "evidence_id必须来自对应请求的冻结证据片段",
        },
    }
    raw = client.call_json(
        system=BOUNDED_QUALIFICATION_SYSTEM,
        user=json.dumps(payload, ensure_ascii=False),
        stage="qualify_current_responsibility",
        max_tokens=max_tokens,
        verbose=verbose,
    )
    if _contains_forbidden_key(raw):
        trace = {
            "schema_version": "bounded-current-responsibility-qualification/1.0",
            "status": "rejected_forbidden_role_output",
            "request_count": len(requests),
            "runnable_count": len(pending),
            "accepted_call_count": 0,
            "skipped": skipped,
        }
        packet["bounded_current_responsibility_qualification"] = trace
        return trace

    pending_by_id = {
        str(request.get("request_id") or ""): (request, rows)
        for request, rows in pending
    }
    accepted_calls: list[dict[str, Any]] = list(authority_calls)
    rejected: list[dict[str, str]] = []
    for decision in raw.get("decisions") or []:
        if not isinstance(decision, dict):
            continue
        request_id = str(decision.get("request_id") or "")
        pending_entry = pending_by_id.get(request_id)
        if not pending_entry:
            rejected.append({"request_id": request_id, "reason": "unknown_request"})
            continue
        request, rows = pending_entry
        if decision.get("abstain"):
            request["status"] = "abstained"
            continue
        quote = _selected_evidence_quote(decision, request)
        if not quote:
            rejected.append({"request_id": request_id, "reason": "evidence_not_verbatim"})
            request["status"] = "rejected_invalid_evidence"
            continue
        allowed_units = {str(row.get("unit") or "") for row in rows}
        selected_units = []
        for unit in decision.get("selected_units") or []:
            unit_text = str(unit or "").strip()
            if unit_text in allowed_units and unit_text not in selected_units:
                selected_units.append(unit_text)
        if not selected_units:
            rejected.append({"request_id": request_id, "reason": "no_allowed_unit"})
            request["status"] = "rejected_no_allowed_unit"
            continue
        if len(selected_units) > max_selected_units_per_request:
            rejected.append({"request_id": request_id, "reason": "too_many_units"})
            request["status"] = "rejected_too_many_units"
            continue

        # Do not let the bounded lead-qualification call overwrite a source
        # verified ContributionCall for the same responsibility.  A second
        # lead is only admissible when the candidate has an independent core
        # owner signal; horizontal support evidence remains in the co branch.
        candidate_by_unit = {
            str(row.get("unit") or ""): row
            for row in rows
            if isinstance(row, dict)
        }
        suppressed_support_units: list[str] = []
        support_diagnostics: dict[str, Any] = {}
        for unit in list(selected_units):
            overlap = _verified_contribution_overlap(
                packet,
                work_item_id=str(request.get("work_item_id") or ""),
                unit=unit,
                actions=request.get("actions"),
                objects=request.get("objects"),
                deliverables=request.get("deliverables"),
            )
            if not overlap:
                continue
            support_only, diagnostics = (
                _candidate_support_only_for_non_financial_item(
                    candidate_by_unit.get(unit) or {},
                    request,
                    responsibility_detail,
                    lead_role_policy,
                )
            )
            support_diagnostics[unit] = {
                "call_id": overlap.get("call_id"),
                **diagnostics,
            }
            # A verified source-co call is stronger than a bounded model's
            # generic lead qualification.  Keep it in the co branch even if
            # the static duty text does not contain one of the support labels;
            # the local role predicate is itself the governing evidence.
            if support_only or bool(overlap.get("local_relation_verified")):
                selected_units.remove(unit)
                suppressed_support_units.append(unit)
        if support_diagnostics:
            request.setdefault("qualification_boundary_diagnostics", []).append({
                "kind": "source_co_support_overlap",
                "details": support_diagnostics,
            })
        if suppressed_support_units:
            rejected.append({
                "request_id": request_id,
                "reason": "source_co_support_not_lead:" + ",".join(
                    sorted(suppressed_support_units)
                ),
            })
        if not selected_units:
            request["status"] = "rejected_source_co_support_not_lead"
            continue

        # A consultation request can contain a real forwarding obligation,
        # but forwarding is not the district's core answer.  Keep this as a
        # governed semantic boundary rather than a unit-specific exception:
        # the policy is scoped by processing mode and only applies to the
        # bounded qualification call, before a LeadResponsibilityCall is
        # attached to the packet.
        processing_mode = str(
            (request.get("document_context") or {}).get("processing_mode") or ""
        ).strip()
        mode_policy = (
            (lead_role_policy.get("当前动作边界") or {}).get("按办理模式") or {}
        ).get(processing_mode) or {}
        forbidden_actions = {
            str(value).strip()
            for value in mode_policy.get("禁止作为主办资格动作") or []
            if str(value).strip()
        }
        request_actions = {
            str(value).strip()
            for value in request.get("actions") or []
            if str(value).strip()
        }
        forbidden_hits = sorted(request_actions & forbidden_actions)
        if forbidden_hits:
            request["status"] = "rejected_lead_action_boundary"
            rejected.append({
                "request_id": request_id,
                "reason": "lead_action_boundary:" + ",".join(forbidden_hits),
            })
            continue
        document_forwarding_actions = {
            str(value).strip()
            for value in mode_policy.get("文档级转办动作") or []
            if str(value).strip()
        }
        feedback_only_terms = {
            str(value).strip()
            for value in mode_policy.get("仅反馈不单独确认为主办") or []
            if str(value).strip()
        }
        forwarding_in_document = bool(
            document_actions & document_forwarding_actions
        )
        request_text = " ".join((
            *request_actions,
            *(str(value).strip() for value in request.get("objects") or []),
            *(str(value).strip() for value in request.get("deliverables") or []),
        ))
        feedback_only = bool(
            feedback_only_terms
            and any(term in request_text for term in feedback_only_terms)
        )
        if forwarding_in_document and feedback_only:
            request["status"] = "rejected_feedback_only_with_document_forwarding"
            rejected.append({
                "request_id": request_id,
                "reason": "feedback_only_with_document_forwarding",
            })
            continue
        item = work_item_by_id.get(str(request.get("work_item_id") or ""))
        if not item:
            continue
        evidence = dict(request.get("evidence") or {})
        evidence["quote"] = quote
        for unit in selected_units:
            call = build_current_responsibility_call(
                work_item=item,
                surface=unit,
                unit=unit,
                relation="execute",
                evidence=evidence,
                normalization={
                    "kind": "bounded_closed_candidate_selection",
                    "source_surface": unit,
                    "target_unit": unit,
                    "request_id": request_id,
                },
                compiler_id=str(request.get("compiler_id") or ""),
                source_mode="bounded_llm_qualification",
                evidence_grade="E2",
                role_candidates=["主办"],
                call_kind="lead_qualification",
            )
            call["qualification_basis"] = str(decision.get("basis") or "")
            if attach_current_responsibility_call(packet, item, call):
                accepted_calls.append(call)
        request["status"] = "qualified" if selected_units else "abstained"

    trace = {
        "schema_version": "bounded-current-responsibility-qualification/1.0",
        "status": "completed",
        "request_count": len(requests),
        "runnable_count": len(pending),
        "accepted_call_count": len(accepted_calls),
        "accepted_calls": accepted_calls,
        "authority_proof_calls": authority_calls,
        "rejected": rejected,
        "skipped": skipped,
        "model_decisions": raw.get("decisions") or [],
        "decision_boundary": (
            "模型只在封闭候选中补当前责任资格；最终角色仍由后续裁决确定"
        ),
    }
    packet["bounded_current_responsibility_qualification"] = trace
    return trace
