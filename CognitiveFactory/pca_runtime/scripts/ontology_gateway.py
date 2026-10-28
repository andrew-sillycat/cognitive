#!/usr/bin/env python3
"""OAG shadow gateway for governed responsibility context assembly.

The gateway does not adjudicate roles.  It combines current source facts,
structured authority functions and retrieval evidence into one auditable
context package.  Retrieval may add evidence, but never closes a role proof.
"""

from __future__ import annotations

import hashlib
import json
from collections import Counter, defaultdict
from pathlib import Path
from typing import Any

from authority_function_engine import AuthorityFunctionEngine, normalize_text
from knowledge_gateway import KnowledgeSpace, compile_work_item_spaces
from responsibility_proof_engine import ResponsibilityProofEngine
from responsibility_semantics import semantic_projection


def _digest(value: Any) -> str:
    material = json.dumps(
        value, ensure_ascii=False, sort_keys=True, separators=(",", ":")
    ).encode("utf-8")
    return hashlib.sha256(material).hexdigest()


def _dedupe_dicts(rows: list[dict[str, Any]], keys: tuple[str, ...]) -> list[dict[str, Any]]:
    output: list[dict[str, Any]] = []
    seen: set[tuple[str, ...]] = set()
    for row in rows:
        key = tuple(str(row.get(name) or "") for name in keys)
        if key in seen:
            continue
        seen.add(key)
        output.append(row)
    return output


class OntologyAccessGateway:
    """Read-only OAG facade used by the hybrid shadow experiment."""

    def __init__(
        self,
        *,
        data_root: Path,
        authority_functions: dict[str, Any],
        concepts: dict[str, Any],
        policy: dict[str, Any],
        organizations: dict[str, Any],
        context_contract: dict[str, Any],
        graph_rag_mode: str = "graph_fts",
        knowledge_space: KnowledgeSpace | None = None,
    ) -> None:
        self.data_root = Path(data_root)
        self.policy = policy
        self.context_contract = context_contract
        self.function_engine = AuthorityFunctionEngine(
            authority_functions, concepts, policy, organizations
        )
        self.proof_engine = ResponsibilityProofEngine(policy)
        self.space = knowledge_space or KnowledgeSpace(
            self.data_root / "knowledge", graph_rag_mode=graph_rag_mode
        )
        self.version = {
            "知识指纹": str(getattr(self.space, "fingerprint", "")),
            "权责函数指纹": _digest(authority_functions),
            "责任求解规则指纹": _digest(policy),
            "上下文契约版本": str(context_contract.get("schema_version") or ""),
        }
        self.collective_status_by_unit = {
            str(row.get("candidate_unit") or row.get("label") or ""): str(
                row.get("actor_status") or ""
            )
            for row in organizations.get("集合主体目录") or []
            if isinstance(row, dict)
            and str(row.get("candidate_unit") or row.get("label") or "")
        }
        catalog = getattr(self.space, "rule_catalog", {}) or {}
        self.rule_metadata = {
            str(row.get("规则ID") or ""): dict(row)
            for row in catalog.get("records") or []
            if isinstance(row, dict) and str(row.get("规则ID") or "")
        }
        semantics = context_contract.get("决策效果语义") or {}
        self.decision_effect_levels = {
            level: {str(value) for value in values or []}
            for level, values in semantics.items()
            if isinstance(values, list)
        }

    @staticmethod
    def _new_card(unit: str) -> dict[str, Any]:
        return {
            "单位": unit,
            "证据层级": [],
            "明示责任": [],
            "权责函数": [],
            "权威职责": [],
            "业务规则": [],
            "检索补证": [],
            "角色信号": [],
            "资格状态": "仅检索补证",
            "证据缺口": [],
        }

    @staticmethod
    def _proof_terms(work_item: dict[str, Any], query: dict[str, Any]) -> list[str]:
        terms: list[str] = []
        authority = (query.get("channels") or {}).get("authority_proof_shadow") or {}
        for row in authority.get("normalized_objects") or []:
            if "证明" not in str(row.get("reasoning_use") or ""):
                continue
            text = str(row.get("source_text") or row.get("concept_name") or "").strip()
            if text:
                terms.append(text)
        for row in work_item.get("objects") or []:
            if not isinstance(row, dict):
                continue
            text = str(row.get("text") or "").strip()
            if len(normalize_text(text)) >= 4:
                terms.append(text)
        return list(dict.fromkeys(terms))

    @staticmethod
    def _lexical_support(text: str, terms: list[str]) -> list[str]:
        normalized = normalize_text(text)
        hits = []
        for term in terms:
            key = normalize_text(term)
            if len(key) >= 2 and key in normalized:
                hits.append(term)
        return list(dict.fromkeys(hits))

    @staticmethod
    def _exact_excerpt(text: Any, terms: list[str], limit: int) -> dict[str, Any]:
        """Return an unmodified source substring plus its offset receipt."""
        source = str(text or "")
        if len(source) <= limit:
            return {"原文片段": source, "截取范围": [0, len(source)], "是否截取": False}
        positions = [source.find(term) for term in terms if term and source.find(term) >= 0]
        center = min(positions) if positions else 0
        start = max(0, center - limit // 3)
        end = min(len(source), start + limit)
        start = max(0, end - limit)
        return {
            "原文片段": source[start:end],
            "截取范围": [start, end],
            "是否截取": True,
        }

    @staticmethod
    def _role_signal(card: dict[str, Any], *, role: str, source: str, basis: str) -> None:
        row = {"角色": role, "来源": source, "依据": basis}
        if row not in card["角色信号"]:
            card["角色信号"].append(row)

    def _decision_effect_level(self, effect: Any) -> str:
        values = (
            {str(value) for value in effect or []}
            if isinstance(effect, list)
            else {str(effect or "")}
        )
        for level in ("当前责任强证据", "当前角色候选", "仅候选或检索"):
            if values & self.decision_effect_levels.get(level, set()):
                return level
        return "未分类"

    def _enrich_rule_match(self, row: dict[str, Any]) -> dict[str, Any]:
        enriched = dict(row)
        metadata = self.rule_metadata.get(str(row.get("rule_id") or ""), {})
        # The runtime catalog normalizes source decision_effect to a list in
        # 执行效果.  Keep every value instead of collapsing it to one label.
        known_effects = set().union(*self.decision_effect_levels.values())
        catalog_effects = [
            str(value) for value in metadata.get("执行效果") or [] if str(value)
        ]
        effects = [value for value in catalog_effects if value in known_effects]
        execution_notes = [value for value in catalog_effects if value not in known_effects]
        source_effect = str(row.get("decision_effect") or "")
        if source_effect and source_effect not in effects:
            effects.append(source_effect)
        enriched["规则名称"] = metadata.get("名称")
        enriched["规则类别"] = metadata.get("规则类别")
        enriched["目标角色"] = metadata.get("目标角色") or row.get("target_role")
        enriched["决策效果"] = effects
        enriched["决策效果级别"] = self._decision_effect_level(effects)
        enriched["证据要求"] = metadata.get("证据要求") or []
        enriched["排除边界"] = metadata.get("排除边界") or []
        enriched["执行效果"] = effects
        enriched["执行说明"] = execution_notes
        enriched["规则有效"] = metadata.get("是否有效")
        return enriched

    def _candidate_rule_matches(
        self, candidate: dict[str, Any], *, unit: str
    ) -> list[dict[str, Any]]:
        """Recover governed-rule receipts already attached to responsibilities."""
        rows: list[dict[str, Any]] = []
        for responsibility in candidate.get("responsibilities") or []:
            if not isinstance(responsibility, dict):
                continue
            governance = responsibility.get("治理规则证据") or {}
            if not isinstance(governance, dict) or not governance.get("规则ID"):
                continue
            rows.append(self._enrich_rule_match({
                "rule_id": governance.get("规则ID"),
                "unit": unit,
                "target_role": governance.get("目标角色"),
                "matched_term_groups": governance.get("命中条件") or {},
                "decision_effect": governance.get("决策效果"),
                "independent_action": governance.get("独立义务"),
                "applicability_boundary": governance.get("适用边界"),
                "knowledge_evidence": governance.get("知识依据"),
                "evidence": responsibility.get("运行时证据"),
            }))
        return rows

    def _add_explicit(
        self, cards: dict[str, dict[str, Any]], fact: dict[str, Any]
    ) -> None:
        for actor in fact.get("明示主体") or []:
            unit = str(actor.get("单位") or "").strip()
            if not unit or actor.get("仅身份提及"):
                continue
            card = cards.setdefault(unit, self._new_card(unit))
            card["证据层级"].append("当前原文明示")
            row = {
                "责任关系": actor.get("责任关系"),
                "原文词面": actor.get("原文词面"),
                "责任谓词": actor.get("责任谓词") or [],
                "证据": actor.get("证据") or [],
            }
            card["明示责任"].append(row)
            relation = str(actor.get("责任关系") or "")
            if relation in {"lead", "joint", "主办", "牵头", "共同主责"}:
                self._role_signal(card, role="主办", source="当前原文明示", basis=relation)
            elif relation in {"co", "协办", "配合", "会同"}:
                self._role_signal(card, role="协办", source="当前原文明示", basis=relation)

    def _add_structured(
        self,
        cards: dict[str, dict[str, Any]],
        executions: list[dict[str, Any]],
        proofs: list[dict[str, Any]],
        query: dict[str, Any],
    ) -> None:
        for execution in executions:
            if execution.get("函数用途") == "责任方向证据":
                continue
            unit = str(execution.get("单位") or "").strip()
            if not unit:
                continue
            card = cards.setdefault(unit, self._new_card(unit))
            card["证据层级"].append("结构化权责")
            card["权责函数"].append(execution)
        for proof in proofs:
            unit = str(proof.get("单位") or "").strip()
            if not unit:
                continue
            card = cards.setdefault(unit, self._new_card(unit))
            card["证据层级"].append("结构化权责")
            if proof.get("证明状态") == "闭合":
                self._role_signal(
                    card,
                    role=str(proof.get("拟议角色") or "复核"),
                    source="闭合责任证明",
                    basis=str(proof.get("证明类型") or ""),
                )
        authority = (query.get("channels") or {}).get("authority_proof_shadow") or {}
        for hit in authority.get("hits") or []:
            unit = str(hit.get("unit") or "").strip()
            if not unit:
                continue
            card = cards.setdefault(unit, self._new_card(unit))
            card["证据层级"].append("结构化权责")
            card["权威职责"].append({
                "权责ID": hit.get("authority_unit_id"),
                "权责性质": hit.get("authority"),
                "对象": hit.get("matched_objects") or [],
                "程序阶段": hit.get("stages") or [],
                "辖域": hit.get("jurisdiction") or [],
                "排除边界": hit.get("exclusions") or [],
                "职责原文": hit.get("evidence_quote"),
                "来源": hit.get("anchor"),
                "查询资格": hit.get("qualification"),
                "对象匹配": hit.get("object_match"),
                "阶段闭合": bool(hit.get("stage_match")),
                "辖域闭合": bool((hit.get("jurisdiction_match") or {}).get("matched")),
            })

    @staticmethod
    def _add_direction_enrichment(
        cards: dict[str, dict[str, Any]], executions: list[dict[str, Any]]
    ) -> None:
        """Attach scope/activity evidence only to an already grounded unit.

        A responsibility direction may clarify why a recalled unit matters,
        but it cannot create a candidate by itself.  This keeps broad phrases
        such as ``安全生产`` from expanding every sector unit.
        """
        for execution in executions:
            if not execution.get("责任方向命中"):
                continue
            unit = str(execution.get("单位") or "").strip()
            if not unit or unit not in cards:
                continue
            card = cards[unit]
            card["证据层级"].append("结构化权责")
            card["权责函数"].append(execution)

    def _add_retrieval(
        self,
        cards: dict[str, dict[str, Any]],
        query: dict[str, Any],
        support_terms: list[str],
    ) -> Counter[str]:
        counts: Counter[str] = Counter()
        channels = query.get("channels") or {}
        for channel in ("responsibility_fts", "source_fts"):
            for row in channels.get(channel) or []:
                unit = str(row.get("unit") or "").strip()
                text = str(row.get("text") or "")
                matched = self._lexical_support(text, support_terms)
                if not unit or not matched:
                    counts[f"{channel}_rejected"] += 1
                    continue
                card = cards.setdefault(unit, self._new_card(unit))
                card["证据层级"].append("权威原文补证")
                card["检索补证"].append({
                    "通道": channel,
                    "职责ID": row.get("responsibility_id"),
                    "来源原文ID": row.get("source_id"),
                    "职责原文": text,
                    "来源": row.get("anchor"),
                    "命中对象": matched,
                    "治理状态": row.get("governance_status"),
                    "检索边界": "只补充证据，不形成角色资格",
                })
                counts[f"{channel}_accepted"] += 1
        # Exact graph rows that only match a generic action do not create a
        # new candidate.  They may supplement a unit already grounded by a
        # current fact, authority function or object-bearing source excerpt.
        for row in channels.get("graph_exact") or []:
            unit = str(row.get("unit") or "").strip()
            if not unit or unit not in cards:
                counts["graph_exact_rejected"] += 1
                continue
            card = cards[unit]
            card["检索补证"].append({
                "通道": "graph_exact",
                "职责ID": row.get("responsibility_id"),
                "职责原文": row.get("text"),
                "来源": row.get("anchor"),
                "查询资格": row.get("qualification"),
                "检索边界": "只补充证据，不形成角色资格",
            })
            counts["graph_exact_accepted"] += 1
        vector = channels.get("vector") or {}
        for row in vector.get("hits") or []:
            unit = str(row.get("unit") or "").strip()
            if not unit or unit not in cards:
                counts["vector_rejected"] += 1
                continue
            cards[unit]["证据层级"].append("检索线索")
            cards[unit]["检索补证"].append({
                "通道": "vector",
                "职责ID": row.get("responsibility_id"),
                "职责原文": row.get("text"),
                "来源": row.get("anchor"),
                "检索边界": "只补充证据，不形成角色资格",
            })
            counts["vector_accepted"] += 1
        return counts

    @staticmethod
    def _policy_path_allowed(paths: list[str]) -> bool:
        policy_paths = {
            "governed_rule",
            "collective_matrix_current",
            "actor_resolution",
            "topic_owner_rule",
            "explicit_responsibility_via_counterpart",
            "issuer_counterpart_identity_only",
            "issuer_counterpart_duty_closed",
            "attachment_current_input",
        }
        return bool(set(paths) & policy_paths)

    def policy_candidates_for_case(
        self, case: dict[str, Any]
    ) -> dict[str, list[dict[str, Any]]]:
        """Project governed policy/actor candidates, excluding generic recall."""
        packet = {
            "document_sender": case.get("document_sender"),
            "document_title": case.get("title"),
            "processing_mode": case.get("processing_mode"),
            "work_items": case.get("work_items") or [],
        }
        document_text = "\n".join(
            str(row.get("obligation_text") or "")
            for row in packet["work_items"]
        )
        by_item: dict[str, list[dict[str, Any]]] = defaultdict(list)
        seen: set[tuple[str, str, str, tuple[str, ...]]] = set()
        for role in ("lead", "co"):
            spaces = compile_work_item_spaces(
                self.space,
                packet,
                role=role,
                document_text=document_text,
                document_title=str(case.get("title") or ""),
            )
            for space in spaces:
                item_id = str(space.get("work_item_id") or "")
                diagnostics = space.get("recall_diagnostics") or {}
                diagnostic_rows = [
                    *[row for row in diagnostics.get("governed_rule_matches") or [] if isinstance(row, dict)],
                    *[row for row in diagnostics.get("topic_owner_rule_matches") or [] if isinstance(row, dict)],
                    *[row for row in diagnostics.get("actor_rule_matches") or [] if isinstance(row, dict)],
                ]
                diagnostic_rows = [
                    self._enrich_rule_match(row) for row in diagnostic_rows
                ]
                for candidate in space.get("candidates") or []:
                    paths = [str(value) for value in candidate.get("recall_paths") or []]
                    unit = str(candidate.get("unit") or "").strip()
                    if not unit or not self._policy_path_allowed(paths):
                        continue
                    candidate_rule_rows = self._candidate_rule_matches(
                        candidate, unit=unit
                    )
                    key = (item_id, role, unit, tuple(sorted(paths)))
                    if key in seen:
                        continue
                    seen.add(key)
                    by_item[item_id].append({
                        "单位": unit,
                        "建议角色": "主办" if role == "lead" else "协办",
                        "召回路径": sorted(set(paths)),
                        "能力用途": semantic_projection(candidate)["能力用途"],
                        "权限性质": semantic_projection(candidate)["权限性质"],
                        "主体投影": candidate.get("actor_projections") or [],
                        "当前责任声明": candidate.get("current_responsibility_claims") or [],
                        "职责证据": candidate.get("graph_rag_evidence") or [],
                        "规则命中": _dedupe_dicts([
                            row for row in diagnostic_rows
                            if str(row.get("unit") or "") == unit
                        ] + candidate_rule_rows, ("rule_id", "unit")),
                        "规则边界": "策略只生成候选，仍需结合当前事项与职责证据裁决",
                    })
        return by_item

    @staticmethod
    def _add_policy(
        cards: dict[str, dict[str, Any]], candidates: list[dict[str, Any]]
    ) -> None:
        for row in candidates:
            unit = str(row.get("单位") or "").strip()
            if not unit:
                continue
            card = cards.setdefault(unit, OntologyAccessGateway._new_card(unit))
            card["证据层级"].append("结构化权责")
            card["业务规则"].append(row)
            for match in row.get("规则命中") or []:
                if match.get("决策效果级别") != "当前责任强证据":
                    continue
                OntologyAccessGateway._role_signal(
                    card,
                    role=str(row.get("建议角色") or "复核"),
                    source="治理规则强证据",
                    basis=str(match.get("rule_id") or ""),
                )

    def _finalize_cards(self, cards: dict[str, dict[str, Any]]) -> list[dict[str, Any]]:
        rank = {
            "当前原文明示": 0,
            "结构化权责": 1,
            "权威原文补证": 2,
            "检索线索": 3,
        }
        output = []
        for card in cards.values():
            card["证据层级"] = sorted(
                set(card["证据层级"]), key=lambda value: rank.get(value, 99)
            )
            card["明示责任"] = _dedupe_dicts(
                card["明示责任"], ("责任关系", "原文词面")
            )
            card["权责函数"] = _dedupe_dicts(
                card["权责函数"], ("函数ID", "事项ID")
            )
            card["权威职责"] = _dedupe_dicts(
                card["权威职责"], ("权责ID", "来源")
            )
            card["业务规则"] = _dedupe_dicts(
                card["业务规则"], ("单位", "建议角色", "召回路径")
            )
            card["检索补证"] = _dedupe_dicts(
                card["检索补证"], ("通道", "职责ID", "来源原文ID", "来源")
            )
            roles = {str(row.get("角色") or "") for row in card["角色信号"]}
            if "主办" in roles and "协办" in roles:
                card["资格状态"] = "存在冲突"
                card["证据缺口"].append("同一事项同时出现主办与协办角色信号")
            elif any(
                row.get("证明闭合") for row in card["权责函数"]
            ) or any(row.get("来源") == "闭合责任证明" for row in card["角色信号"]):
                card["资格状态"] = "证明已闭合"
            elif (
                card["权责函数"] or card["权威职责"]
                or card["明示责任"] or card["业务规则"]
            ):
                card["资格状态"] = "有结构化权责待裁决"
            else:
                card["资格状态"] = "仅检索补证"
            if card["资格状态"] != "证明已闭合":
                card["证据缺口"].append("尚无闭合责任证明，需比较当前义务与职责边界")
            actor_status = self.collective_status_by_unit.get(card["单位"])
            card["主体类型"] = "集合主体" if actor_status else "具体单位"
            card["主体状态"] = actor_status or "routable_unit"
            output.append(card)
        output.sort(key=lambda row: (
            min((rank.get(value, 99) for value in row["证据层级"]), default=99),
            row["单位"],
        ))
        return output

    @classmethod
    def adjudication_view(
        cls, package: dict[str, Any], support_terms: list[str]
    ) -> dict[str, Any]:
        """Compact model view; the full ledger stays in the context package."""
        cards = []
        for card in package.get("责任证据卡") or []:
            explicit = []
            for row in card.get("明示责任") or []:
                evidence = []
                for source in row.get("证据") or []:
                    if not isinstance(source, dict):
                        continue
                    evidence.append({
                        "定位": source.get("locator"),
                        **cls._exact_excerpt(source.get("quote"), support_terms, 220),
                    })
                explicit.append({
                    "责任关系": row.get("责任关系"),
                    "原文词面": row.get("原文词面"),
                    "责任谓词": row.get("责任谓词") or [],
                    "证据": evidence[:1],
                })
            authority_rows = []
            for row in (card.get("权威职责") or [])[:2]:
                authority_rows.append({
                    "权责ID": row.get("权责ID"),
                    "权责性质": row.get("权责性质"),
                    "对象": row.get("对象") or [],
                    "程序阶段": row.get("程序阶段") or [],
                    "辖域": row.get("辖域") or [],
                    "排除边界": row.get("排除边界") or [],
                    **cls._exact_excerpt(row.get("职责原文"), support_terms, 260),
                    "来源": row.get("来源"),
                    "查询资格": row.get("查询资格"),
                    "对象匹配": row.get("对象匹配"),
                    "阶段闭合": row.get("阶段闭合"),
                    "辖域闭合": row.get("辖域闭合"),
                })
            retrieval_rows = []
            for row in (card.get("检索补证") or [])[:2]:
                retrieval_rows.append({
                    "通道": row.get("通道"),
                    "职责ID": row.get("职责ID"),
                    "来源原文ID": row.get("来源原文ID"),
                    **cls._exact_excerpt(row.get("职责原文"), support_terms, 220),
                    "来源": row.get("来源"),
                    "命中对象": row.get("命中对象") or [],
                    "检索边界": row.get("检索边界"),
                })
            cards.append({
                "单位": card.get("单位"),
                "主体类型": card.get("主体类型"),
                "主体状态": card.get("主体状态"),
                "资格状态": card.get("资格状态"),
                "明示责任": explicit,
                "权责函数": [
                    {
                        "权责性质": row.get("权责性质"),
                        "函数用途": row.get("函数用途"),
                        "对象路径": row.get("对象路径") or [],
                        "程序阶段闭合": bool(row.get("程序阶段闭合")),
                        "责任方向命中": bool(row.get("责任方向命中")),
                        "责任方向依据": row.get("责任方向依据") or [],
                        "证明闭合": bool(row.get("证明闭合")),
                        "职责依据": row.get("职责依据") or [],
                    }
                    for row in (card.get("权责函数") or [])[:3]
                ],
                "权威职责": authority_rows,
                "业务规则": [
                    {
                        "建议角色": row.get("建议角色"),
                        "召回路径": row.get("召回路径") or [],
                        "能力用途": semantic_projection(row)["能力用途"],
                        "权限性质": semantic_projection(row)["权限性质"],
                        "规则命中": [
                            {
                                "规则ID": match.get("rule_id"),
                                "规则名称": match.get("规则名称"),
                                "目标角色": match.get("目标角色"),
                                "决策效果": match.get("决策效果"),
                                "决策效果级别": match.get("决策效果级别"),
                                "命中条件": match.get("matched_term_groups") or {},
                                "原文词面": match.get("surface"),
                                "证据要求": match.get("证据要求") or [],
                                "排除边界": match.get("排除边界") or [],
                                "执行效果": match.get("执行效果") or [],
                                "执行说明": match.get("执行说明") or [],
                                "独立义务": match.get("independent_action"),
                                "适用边界": match.get("applicability_boundary"),
                                "知识依据": match.get("knowledge_evidence"),
                                "原文证据": {
                                    "定位": (match.get("evidence") or {}).get("locator"),
                                    **cls._exact_excerpt(
                                        (match.get("evidence") or {}).get("quote"),
                                        support_terms,
                                        220,
                                    ),
                                } if match.get("evidence") else None,
                            }
                            for match in row.get("规则命中") or []
                        ],
                        "规则边界": row.get("规则边界"),
                    }
                    for row in (card.get("业务规则") or [])[:3]
                ],
                "检索补证": retrieval_rows,
                "角色信号": card.get("角色信号") or [],
                "证据缺口": card.get("证据缺口") or [],
            })
        fact = package.get("事项事实") or {}
        fact_view = {
            "事项ID": fact.get("事项ID"),
            "当前义务": fact.get("当前义务"),
            "核心对象": fact.get("核心对象") or [],
            "核心对象原词": fact.get("核心对象原词") or [],
            "程序阶段": fact.get("程序阶段") or [],
            "要求结果": fact.get("要求结果") or [],
            "动作": fact.get("动作") or [],
            "辖域": fact.get("辖域") or [],
            **cls._exact_excerpt(fact.get("原始义务"), support_terms, 700),
            "原文证据": [
                {"定位": row.get("locator"), "来源": row.get("source_ref")}
                for row in fact.get("原文证据") or [] if isinstance(row, dict)
            ],
        }
        return {
            "事项事实": fact_view,
            "责任证据卡": cards,
            "冲突与缺口": package.get("冲突与缺口") or [],
            "裁决边界": [
                "检索补证不得单独确认主办或协办",
                "只能从责任证据卡中的单位选择",
                "多候选必须比较当前核心结果、法定决定权和独立必要贡献",
            ],
        }

    def compile_context(
        self,
        work_item: dict[str, Any],
        *,
        policy_candidates: list[dict[str, Any]] | None = None,
    ) -> dict[str, Any]:
        fact = self.function_engine.compile_fact(work_item)
        executions = self.function_engine.execute(fact)
        proofs = self.proof_engine.build(fact, executions)
        query = self.space.query_graph_rag(
            work_item, role=None, graph_limit=24
        )
        authority_channel = (
            (query.get("channels") or {}).get("authority_proof_shadow") or {}
        )
        object_normalization = [
            *[dict(row) for row in fact.get("核心对象") or [] if isinstance(row, dict)],
            *[
                {
                    "原词": row.get("source_text"),
                    "对象ID": row.get("concept_id"),
                    "对象名称": row.get("concept_name"),
                    "依据": row.get("method"),
                    "来源字段": row.get("source_field"),
                    "推理用途": row.get("reasoning_use"),
                }
                for row in authority_channel.get("normalized_objects") or []
                if isinstance(row, dict)
            ],
        ]
        object_normalization = _dedupe_dicts(
            object_normalization, ("原词", "对象ID", "来源字段")
        )
        cards: dict[str, dict[str, Any]] = {}
        self._add_explicit(cards, fact)
        self._add_structured(cards, executions, proofs, query)
        self._add_policy(cards, policy_candidates or [])
        support_terms = self._proof_terms(work_item, query)
        retrieval_counts = self._add_retrieval(cards, query, support_terms)
        self._add_direction_enrichment(cards, executions)
        finalized = self._finalize_cards(cards)
        gaps = []
        if not fact.get("当前义务"):
            gaps.append("当前义务未成立")
        if not any(row.get("对象ID") for row in object_normalization):
            gaps.append("核心对象尚未映射到已发布对象")
        if not finalized:
            gaps.append("没有形成责任证据卡")
        if finalized and all(row.get("资格状态") == "仅检索补证" for row in finalized):
            gaps.append("所有候选均只有检索补证")
        package = {
            "schema_version": "responsibility-context-package/1.0",
            "mode": "shadow",
            "事项事实": fact,
            "对象归一": object_normalization,
            "明示责任": fact.get("明示主体") or [],
            "责任证据卡": finalized,
            "冲突与缺口": gaps,
            "查询回执": {
                "graph_rag": query.get("receipt") or {},
                "retrieval_filter": dict(retrieval_counts),
                "support_terms": support_terms,
                "authority_execution_count": len(executions),
                "closed_authority_execution_count": sum(
                    bool(row.get("证明闭合")) for row in executions
                ),
                "proof_count": len(proofs),
                "closed_proof_count": sum(
                    row.get("证明状态") == "闭合" for row in proofs
                ),
            },
            "知识版本": self.version,
            "runtime_output_changed": False,
            "gold_loaded": False,
        }
        package["裁决视图"] = self.adjudication_view(package, support_terms)
        return package

    def compile_case(self, case: dict[str, Any]) -> list[dict[str, Any]]:
        policy_by_item = self.policy_candidates_for_case(case)
        return [
            self.compile_context(
                work_item,
                policy_candidates=policy_by_item.get(
                    str(work_item.get("work_item_id") or ""), []
                ),
            )
            for work_item in case.get("work_items") or []
        ]
