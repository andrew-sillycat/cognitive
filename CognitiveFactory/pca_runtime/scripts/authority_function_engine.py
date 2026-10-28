#!/usr/bin/env python3
"""Deterministic authority-function execution for the proof-v2 shadow path.

No retrieval ranking, vector similarity, model answer, score or benchmark Gold
is accepted by this module.  It closes only published object relations, strict
source surfaces, compatible process stages and explicit exclusion boundaries.
"""

from __future__ import annotations

import re
from collections import defaultdict, deque
from difflib import SequenceMatcher
from typing import Any


def normalize_text(value: Any) -> str:
    return re.sub(r"[\s\u3000，。；：、,.!?！？（）()《》\[\]【】\-—_\"“”'‘’]", "", str(value or "")).lower()


def _texts(values: Any) -> list[str]:
    output: list[str] = []
    for value in values or []:
        if isinstance(value, dict):
            text = str(value.get("text") or value.get("原文词面") or "").strip()
        else:
            text = str(value or "").strip()
        if text and text not in output:
            output.append(text)
    return output


def _shared_source_fragment(left: Any, right: Any, *, minimum_chars: int = 4) -> str | None:
    """Return an exact shared Chinese fragment for candidate direction only.

    This deliberately does not return a similarity score and can never close a
    role proof.  It only recovers a verbatim topic fragment already present on
    both sides, such as ``安全生产``.  The proof path still requires a
    governed object/deliverable and a compatible stage.
    """
    source = normalize_text(left)
    target = normalize_text(right)
    if len(source) < minimum_chars or len(target) < minimum_chars:
        return None
    match = SequenceMatcher(None, source, target, autojunk=False).find_longest_match()
    if match.size < minimum_chars:
        return None
    return source[match.a:match.a + match.size]


class PublishedObjectCatalog:
    """Published object nodes and deterministic child-to-parent traversal."""

    def __init__(self, concepts: dict[str, Any]) -> None:
        self.rows = {
            str(row.get("概念ID") or ""): dict(row)
            for row in concepts.get("对象概念") or []
            if isinstance(row, dict)
            and row.get("状态") == "已发布"
            and str(row.get("概念ID") or "")
        }
        self.proof_ids = {
            concept_id for concept_id, row in self.rows.items()
            if "证明" in str(row.get("推理用途") or "")
        }
        self.recall_only_aliases: set[str] = set()
        self.aliases: dict[str, set[str]] = defaultdict(set)
        for concept_id, row in self.rows.items():
            for surface in [row.get("名称"), *(row.get("词面") or [])]:
                normalized = normalize_text(surface)
                if concept_id not in self.proof_ids and len(normalized) >= 2:
                    self.recall_only_aliases.add(normalized)
                elif concept_id in self.proof_ids and len(normalized) >= 2:
                    self.aliases[normalized].add(concept_id)
        self.parents: dict[str, set[str]] = defaultdict(set)
        for relation in concepts.get("概念关系") or []:
            if not isinstance(relation, dict) or relation.get("状态") != "已发布":
                continue
            if str(relation.get("关系") or "") != "属于":
                continue
            child = str(relation.get("子概念") or "")
            parent = str(relation.get("父概念") or "")
            if child in self.proof_ids and parent in self.proof_ids:
                self.parents[child].add(parent)

    def map_terms(self, terms: list[str]) -> list[dict[str, Any]]:
        claims: list[dict[str, Any]] = []
        for term in terms:
            normalized = normalize_text(term)
            matches: list[tuple[int, str, str]] = []
            for alias, concept_ids in self.aliases.items():
                if alias == normalized or (len(alias) >= 3 and alias in normalized):
                    for concept_id in concept_ids:
                        matches.append((len(alias), alias, concept_id))
            if not matches:
                claims.append({"原词": term, "对象ID": None, "依据": "未映射"})
                continue
            longest = max(row[0] for row in matches)
            best = sorted({(alias, cid) for length, alias, cid in matches if length == longest})
            if len({cid for _, cid in best}) != 1:
                claims.append({"原词": term, "对象ID": None, "依据": "词面歧义"})
                continue
            alias, concept_id = best[0]
            claims.append({
                "原词": term,
                "对象ID": concept_id,
                "对象名称": self.rows[concept_id].get("名称"),
                "依据": "已发布词面精确命中" if alias == normalized else "已发布词面包含命中",
                "命中词面": alias,
            })
        return claims

    def map_object_claims(self, values: Any) -> list[dict[str, Any]]:
        """保留 WorkItem 已经完成的受控对象归一，再回退到词面映射。

        ``ActionClaim``/``WorkItem`` 契约中的 ``concept_id`` 是抽取阶段从
        发布对象菜单中选择的事实，不应在证明编译时被丢弃。旧实现只取
        ``text``，导致一个已经归一到证明对象的事项重新变成未映射词面，
        从而错失对象闭合。这里只接受目录中已发布且允许证明的 ID；未知
        或仅召回 ID 仍按原词处理，不会放宽证明边界。
        """
        claims: list[dict[str, Any]] = []
        fallback_terms: list[str] = []
        seen_ids: set[str] = set()
        for value in values or []:
            if isinstance(value, dict):
                text = str(value.get("text") or value.get("原文词面") or "").strip()
                concept_id = str(value.get("concept_id") or value.get("对象ID") or "").strip()
            else:
                text = str(value or "").strip()
                concept_id = ""
            if concept_id and concept_id in self.proof_ids:
                if concept_id in seen_ids:
                    continue
                seen_ids.add(concept_id)
                claims.append({
                    "原词": text,
                    "对象ID": concept_id,
                    "对象名称": self.rows[concept_id].get("名称"),
                    "依据": "WorkItem已发布对象ID",
                    "命中词面": text or self.rows[concept_id].get("名称"),
                })
                continue
            if text:
                fallback_terms.append(text)
        for claim in self.map_terms(fallback_terms):
            concept_id = str(claim.get("对象ID") or "")
            if concept_id and concept_id in seen_ids:
                continue
            if concept_id:
                seen_ids.add(concept_id)
            claims.append(claim)
        return claims

    def path(self, child: str, parent: str) -> list[str] | None:
        if not child or not parent or child not in self.proof_ids or parent not in self.proof_ids:
            return None
        if child == parent:
            return [child]
        queue = deque([(child, [child])])
        visited = {child}
        while queue:
            node, path = queue.popleft()
            for next_node in sorted(self.parents.get(node, set())):
                if next_node == parent:
                    return [*path, next_node]
                if next_node not in visited:
                    visited.add(next_node)
                    queue.append((next_node, [*path, next_node]))
        return None

    def source_surface_is_specific(self, surface: str) -> bool:
        """Allow exact source identity without turning generic nouns into proof."""
        normalized = normalize_text(surface)
        if len(normalized) < 4:
            return False
        generic_hits = [alias for alias in self.recall_only_aliases if alias in normalized]
        if not generic_hits:
            return True
        longest = max(len(alias) for alias in generic_hits)
        return len(normalized) >= longest * 2 + 2


def compile_work_item_fact(
    work_item: dict[str, Any],
    catalog: PublishedObjectCatalog,
    known_units: set[str] | None = None,
) -> dict[str, Any]:
    object_values = list(work_item.get("objects") or [])
    object_terms = _texts(object_values)
    deliverable_values = list(work_item.get("deliverables") or [])
    deliverables = _texts(deliverable_values)
    object_claims: list[dict[str, Any]] = []
    seen_object_claims: set[tuple[str, str]] = set()
    for source_field, values in (
        ("事项对象", object_values),
        ("交付物", deliverable_values),
    ):
        for claim in catalog.map_object_claims(values):
            key = (
                str(claim.get("对象ID") or ""),
                normalize_text(claim.get("原词")),
            )
            if key in seen_object_claims:
                continue
            seen_object_claims.add(key)
            object_claims.append({**claim, "来源字段": source_field})
    applicability = str(work_item.get("applicability_status") or "").strip()
    modality = str(work_item.get("modality") or "").strip()
    current = applicability in {
        "current", "current_required", "current_conditional", "当前有效",
    } and modality not in {"informational"}
    evidence = [
        dict(row) for row in work_item.get("evidence_refs") or []
        if isinstance(row, dict)
    ]
    actors = []
    for actor in work_item.get("actors") or []:
        if not isinstance(actor, dict):
            continue
        unit = str(actor.get("normalized_unit") or "").strip() or None
        if known_units is not None and unit not in known_units:
            unit = None
        relation_evidence = actor.get("source_relation_evidence") or {}
        actors.append({
            "单位": unit,
            "原文词面": str(actor.get("original_surface") or actor.get("text") or "").strip(),
            "责任关系": str(actor.get("relation_hint") or "unknown"),
            "原文明示": bool(actor.get("source_explicit") or actor.get("evidence_refs")),
            "仅身份提及": bool(actor.get("identity_only")),
            "责任谓词": [str(value) for value in relation_evidence.get("predicates") or [] if str(value)],
            "证据": actor.get("evidence_refs") or [],
        })
    return {
        "事项ID": str(work_item.get("work_item_id") or ""),
        "processing_mode": None,
        "当前义务": current,
        # 优先消费 WorkItem 契约中已经归一的发布对象 ID；未归一项才走
        # 严格词面映射。证明引擎不调用向量、相似度或 LLM。
        # 权责来源可能把方案、清单、测算表等建模为作用对象，而来文侧
        # 会把同一语义抽成交付物。两种字段都进入已发布对象归一，但保留
        # 来源字段，避免把自由文本交付物静默当成对象证明。
        "核心对象": object_claims,
        "核心对象原词": [*object_terms, *deliverables],
        "程序阶段": [str(value) for value in work_item.get("process_stage") or [] if str(value)],
        # This exact authority-stage discriminator is admitted only when the
        # source-backed qualifier runs in active mode. Shadow matches remain
        # observable on the WorkItem but cannot change proof closure.
        "程序限定": str(work_item.get("procedure_ref") or ""),
        "程序权责阶段": [
            str(work_item.get("procedure_authority_stage"))
        ] if (
            str(work_item.get("procedure_qualifier_effect") or "") == "active"
            and str(work_item.get("procedure_authority_stage") or "")
        ) else [],
        "程序限定证据": str(work_item.get("procedure_evidence_ref") or ""),
        "要求结果": deliverables,
        "动作": _texts(work_item.get("actions")),
        "业务范围": _texts(work_item.get("scopes")),
        "明示主体": actors,
        "辖域": _texts(work_item.get("jurisdiction")),
        "排除事实": _texts(work_item.get("constraints")),
        "原文证据": evidence,
        "原始义务": str(work_item.get("obligation_text") or ""),
    }


class AuthorityFunctionEngine:
    def __init__(
        self,
        functions: dict[str, Any],
        concepts: dict[str, Any],
        policy: dict[str, Any],
        organizations: dict[str, Any] | None = None,
        stage_strategy: dict[str, Any] | None = None,
    ) -> None:
        self.functions = [
            dict(row) for row in functions.get("functions") or []
            if isinstance(row, dict) and row.get("有效") is True
        ]
        records = (((organizations or {}).get("组织实体") or {}).get("records") or [])
        self.known_units = {
            str(row.get("单位简称") or "")
            for row in records if isinstance(row, dict) and str(row.get("单位简称") or "")
        } if organizations is not None else None
        self.catalog = PublishedObjectCatalog(concepts)
        self.stage_group: dict[str, str] = {}
        for index, group in enumerate(policy.get("阶段等价组") or []):
            key = f"stage:{index}"
            for value in group or []:
                self.stage_group[normalize_text(value)] = key
        # 阶段标准化来自职责本体，而不是在 Python 中另造一套词典。
        # WorkItem 的运行阶段（例如“监督检查”）先映射到职责阶段
        # （例如“监督执法”），再与权责函数比较。未配置的值保持原词，
        # 仍可通过既有的阶段等价组匹配。
        stage_strategy = stage_strategy or {}
        self.work_item_stage_mapping = {
            normalize_text(key): [
                str(value).strip()
                for value in values or []
                if str(value).strip()
            ]
            for key, values in (
                stage_strategy.get("WorkItem阶段映射") or {}
            ).items()
        }
        self.authority_stage_mapping = {
            normalize_text(key): str(value).strip()
            for key, value in (
                stage_strategy.get("权责阶段映射") or {}
            ).items()
            if str(value).strip()
        }
        self.action_stage_mapping = {
            normalize_text(key): [
                str(value).strip()
                for value in values or []
                if str(value).strip()
            ]
            for key, values in (
                stage_strategy.get("动作阶段映射") or {}
            ).items()
            if normalize_text(key)
        }

    def compile_fact(self, work_item: dict[str, Any]) -> dict[str, Any]:
        fact = compile_work_item_fact(work_item, self.catalog, self.known_units)
        if not fact.get("程序阶段"):
            action_texts = [
                *(fact.get("动作") or []),
                str(fact.get("原始义务") or ""),
            ]
            derived_stages: list[str] = []
            matched_actions: list[str] = []
            for action_text in action_texts:
                normalized_action = normalize_text(action_text)
                for trigger, stages in self.action_stage_mapping.items():
                    if trigger and trigger in normalized_action:
                        matched_actions.append(trigger)
                        for stage in stages:
                            if stage not in derived_stages:
                                derived_stages.append(stage)
            if derived_stages:
                fact["程序阶段"] = derived_stages
                fact["阶段派生依据"] = {
                    "来源": "职责本体.程序阶段策略.动作阶段映射",
                    "命中动作": sorted(set(matched_actions)),
                    "派生阶段": derived_stages,
                }
        projection = work_item.get("_governed_counterpart_projection")
        if isinstance(projection, dict):
            fact["当前办理投影"] = dict(projection)
        return fact

    def _stage_match(self, fact: dict[str, Any], function: dict[str, Any]) -> tuple[bool, list[str]]:
        fact_stages: list[str] = []
        for value in fact.get("程序阶段") or []:
            raw = normalize_text(value)
            mapped = self.work_item_stage_mapping.get(raw) or [str(value)]
            for stage in mapped:
                normalized = normalize_text(stage)
                canonical = self.authority_stage_mapping.get(normalized, stage)
                if normalize_text(canonical) not in fact_stages:
                    fact_stages.append(normalize_text(canonical))
        # A procedure qualifier already names the canonical authority stage.
        # Do not run it through the broader WorkItem-stage mapping again.
        for value in fact.get("程序权责阶段") or []:
            raw = normalize_text(value)
            canonical = self.authority_stage_mapping.get(raw, value)
            if normalize_text(canonical) not in fact_stages:
                fact_stages.append(normalize_text(canonical))
        function_stages: list[str] = []
        for value in function.get("适用阶段") or []:
            raw = normalize_text(value)
            canonical = self.authority_stage_mapping.get(raw, value)
            if normalize_text(canonical) not in function_stages:
                function_stages.append(normalize_text(canonical))
        matches = []
        for left in fact_stages:
            for right in function_stages:
                same_group = self.stage_group.get(left) and self.stage_group.get(left) == self.stage_group.get(right)
                if left == right or same_group:
                    matches.append(f"{left}≈{right}" if left != right else left)
        return bool(matches), sorted(set(matches))

    def _object_match(self, fact: dict[str, Any], function: dict[str, Any]) -> tuple[bool, list[list[str]], list[str]]:
        fact_ids = [str(row.get("对象ID") or "") for row in fact.get("核心对象") or [] if row.get("对象ID")]
        paths: list[list[str]] = []
        bases: list[str] = []
        for binding in function.get("作用对象") or []:
            function_id = str(binding.get("对象ID") or "")
            function_surface = normalize_text(binding.get("原文词面"))
            if function_id:
                for fact_id in fact_ids:
                    path = self.catalog.path(fact_id, function_id)
                    if path:
                        paths.append(path)
                        bases.append("已发布对象ID一致" if len(path) == 1 else "已发布下位到上位关系")
            # A governed official-duty source surface may close only strict
            # object identity.  Generic short nouns remain diagnostic-only.
            if not function_id and function_surface and len(function_surface) >= 3:
                for source_term in fact.get("核心对象原词") or []:
                    source = normalize_text(source_term)
                    same = function_surface == source
                    contained = function_surface in source and len(function_surface) * 2 >= len(source)
                    if (same or contained) and self.catalog.source_surface_is_specific(function_surface):
                        paths.append([str(binding.get("原文词面") or "")])
                        bases.append("权责原文具体对象词面同一")
                    elif same or contained:
                        bases.append("泛化权责对象词面仅作诊断")
        return bool(paths), paths, sorted(set(bases))

    @staticmethod
    def _current_actor_match(
        fact: dict[str, Any], function: dict[str, Any]
    ) -> tuple[bool, list[str], str]:
        """Check that the current WorkItem binds this function to its unit.

        A published duty says what an organisation is capable/authorised to
        do; it does not by itself say that the organisation owns this specific
        incoming task.  Deterministic role proof therefore needs a current
        actor fact as well.  Explicit co/support/review bindings are never
        upgraded to lead.
        """
        unit = str(function.get("单位") or "").strip()
        if not unit:
            return False, [], "权责函数缺少单位"
        blocked = {"co", "support", "review", "excluded", "配合", "协办", "支持", "审核"}
        matches: list[str] = []
        for actor in fact.get("明示主体") or []:
            actor_unit = str(actor.get("单位") or "").strip()
            if actor_unit != unit:
                continue
            relation = str(actor.get("责任关系") or "").strip().lower()
            if relation in blocked:
                return False, [], f"当前主体明确为{relation}"
            if actor.get("仅身份提及"):
                continue
            if actor.get("原文明示") or relation in {"lead", "execute", "牵头", "负责", "主办", "current_action_executor"}:
                matches.append(actor_unit)
        if matches:
            return True, sorted(set(matches)), "当前事项明确绑定权责单位"
        projection = fact.get("当前办理投影") or {}
        if (
            isinstance(projection, dict)
            and projection.get("唯一对口") is True
            and str(projection.get("投影类型") or "")
            == "已发布市区对口"
            and str(projection.get("本级单位") or "").strip() == unit
            and str(projection.get("关系ID") or "").strip()
            and str(projection.get("上级主体") or "").strip()
        ):
            return (
                True,
                [
                    str(projection.get("上级主体") or ""),
                    str(projection.get("关系ID") or ""),
                    unit,
                ],
                "唯一市区对口提供当前办理绑定；仍须对象、阶段和官网权责闭合",
            )
        return False, [], "当前事项未明确绑定权责单位"

    @staticmethod
    def _jurisdiction_match(
        fact: dict[str, Any], function: dict[str, Any]
    ) -> tuple[bool, list[str], str]:
        """Require a scoped duty to be compatible with the current matter.

        An object and a process stage are not sufficient for a proof when the
        source duty is limited to a sub-jurisdiction (for example
        ``区管水工程范围内``).  Broad administrative scopes are compatible
        with a district fact; specific scopes must be explicitly present in
        the WorkItem jurisdiction.  This is deterministic and deliberately
        does not infer jurisdiction from vector/topic similarity.
        """
        bindings = [
            str(value).strip()
            for value in function.get("辖域") or []
            if str(value).strip()
        ]
        if not bindings:
            return True, [], "职责未限定辖域"
        fact_values = [
            str(value).strip()
            for value in fact.get("辖域") or []
            if str(value).strip()
        ]
        if not fact_values:
            return False, [], "当前事项缺少辖域事实"
        broad = {"辖区内", "全区", "本区", "福田区", "区级辖区"}
        matches: list[str] = []
        for binding in bindings:
            binding_norm = normalize_text(binding)
            if binding in broad or any(token in binding_norm for token in ("辖区内", "全区", "本区")):
                matches.append(f"{binding}（区级辖域兼容）")
                continue
            for fact_value in fact_values:
                fact_norm = normalize_text(fact_value)
                if binding_norm == fact_norm or binding_norm in fact_norm or fact_norm in binding_norm:
                    matches.append(f"{binding}≈{fact_value}")
        if matches:
            return True, sorted(set(matches)), "职责辖域与事项辖域闭合"
        return False, [], "职责限定辖域未在当前事项辖域中出现"

    @staticmethod
    def _deliverable_match(fact: dict[str, Any], function: dict[str, Any]) -> tuple[bool, list[str]]:
        matches = []
        fact_values = [normalize_text(value) for value in fact.get("要求结果") or []]
        for binding in function.get("交付成果") or []:
            surface = normalize_text(binding.get("原文词面"))
            if len(surface) < 2:
                continue
            for fact_value in fact_values:
                if surface == fact_value or (len(surface) >= 3 and surface in fact_value):
                    matches.append(str(binding.get("原文词面") or ""))
        # Deliverable concept IDs are not yet governed in the current source
        # units.  Surface-only deliverables cannot close a proof path.
        return False, sorted(set(matches))

    @staticmethod
    def _direction_match(
        fact: dict[str, Any], function: dict[str, Any]
    ) -> list[dict[str, str]]:
        """Match scope/activity evidence without upgrading it to proof.

        Scope and activity phrases are compared with the extracted objects,
        scopes and actions.  Only a verbatim shared fragment is accepted; the
        result is an auditable candidate-direction receipt, never a role gate.
        """
        fact_terms = list(dict.fromkeys([
            *(fact.get("核心对象原词") or []),
            *(fact.get("业务范围") or []),
            *(fact.get("动作") or []),
        ]))
        matches: list[dict[str, str]] = []
        for field in ("作用范围", "职责活动"):
            for binding in function.get(field) or []:
                source = str(binding.get("原文词面") or "").strip()
                for term in fact_terms:
                    shared = _shared_source_fragment(source, term)
                    if not shared:
                        continue
                    row = {
                        "语义类型": field,
                        "权责词面": source,
                        "事项词面": str(term),
                        "共同原文片段": shared,
                    }
                    if row not in matches:
                        matches.append(row)
        return matches

    def execute(self, fact: dict[str, Any]) -> list[dict[str, Any]]:
        executions: list[dict[str, Any]] = []
        for function in self.functions:
            object_ok, object_paths, object_bases = self._object_match(fact, function)
            deliverable_ok, deliverables = self._deliverable_match(fact, function)
            stage_ok, stage_matches = self._stage_match(fact, function)
            jurisdiction_ok, jurisdiction_matches, jurisdiction_basis = (
                self._jurisdiction_match(fact, function)
            )
            actor_ok, actor_matches, actor_basis = self._current_actor_match(
                fact, function
            )
            direction_matches = self._direction_match(fact, function)
            exclusions = function.get("排除条件") or []
            exclusion_clear = not exclusions
            function_use = str(function.get("函数用途") or "").strip() or (
                "角色证明"
                if function.get("作用对象") or function.get("交付成果")
                else "责任方向证据"
            )
            closed = bool(
                function_use == "角色证明"
                and
                fact.get("当前义务")
                and (object_ok or deliverable_ok)
                and stage_ok
                and jurisdiction_ok
                and actor_ok
                and exclusion_clear
            )
            if not (object_ok or deliverable_ok or direction_matches):
                continue
            executions.append({
                "事项ID": fact.get("事项ID"),
                "函数ID": function.get("函数ID"),
                "单位": function.get("单位"),
                "权责性质": function.get("权责性质"),
                "函数用途": function_use,
                "来源类型": function.get("来源类型"),
                "知识用途": function.get("知识用途"),
                "当前义务成立": bool(fact.get("当前义务")),
                "对象闭合": object_ok,
                "对象路径": object_paths,
                "对象依据": object_bases,
                "交付成果闭合": deliverable_ok,
                "命中交付成果": deliverables,
                "程序阶段闭合": stage_ok,
                "阶段路径": stage_matches,
                "辖域闭合": jurisdiction_ok,
                "辖域路径": jurisdiction_matches,
                "辖域依据": jurisdiction_basis,
                "当前主体闭合": actor_ok,
                "主体路径": actor_matches,
                "主体依据": actor_basis,
                "责任方向命中": bool(direction_matches),
                "责任方向依据": direction_matches,
                "排除检查通过": exclusion_clear,
                "未自动判断排除条件": exclusions,
                "证明闭合": closed,
                "事实证据": fact.get("原文证据") or [],
                "职责依据": [{
                    "来源原文ID": function.get("来源原文ID"),
                    "原文位置": function.get("原文位置"),
                    "证据片段": function.get("证据片段"),
                }],
            })
        return executions
