#!/usr/bin/env python3
"""Build auditable role proofs from current facts and authority executions."""

from __future__ import annotations

import hashlib
import json
from typing import Any


LEAD_PROOFS = {
    "当前明示牵头", "核心结果责任", "法定决定责任", "统筹实施责任", "正式汇总答复责任",
}
CO_PROOFS = {"当前明示配合", "独立必要执行", "法定审核", "必要输入", "属地实施"}


def _proof_id(value: dict[str, Any]) -> str:
    digest = hashlib.sha256(json.dumps(
        value, ensure_ascii=False, sort_keys=True, separators=(",", ":")
    ).encode("utf-8")).hexdigest()[:20]
    return f"proof:{digest}"


class ResponsibilityProofEngine:
    def __init__(self, policy: dict[str, Any]) -> None:
        self.nature_map = {
            str(key): [str(value) for value in values or []]
            for key, values in (policy.get("权责性质解释") or {}).items()
        }
        explicit = policy.get("明示责任谓词") or {}
        self.explicit_lead_predicates = {str(value) for value in explicit.get("主办") or []}
        self.explicit_co_predicates = {str(value) for value in explicit.get("协办") or []}

    @staticmethod
    def _record(
        *, fact: dict[str, Any], unit: str, role: str, proof_type: str,
        status: str, function_id: str | None, object_paths: list[Any],
        exclusions: list[Any], duty_evidence: list[Any], actor_evidence: list[Any] | None = None,
    ) -> dict[str, Any]:
        material = {
            "事项ID": fact.get("事项ID"), "单位": unit, "拟议角色": role,
            "证明类型": proof_type, "权责函数ID": function_id,
        }
        return {
            "证明ID": _proof_id(material),
            **material,
            "证明状态": status,
            "事实条件": ["当前义务"] if fact.get("当前义务") else ["缺少当前义务"],
            "对象路径": object_paths,
            "排除检查": exclusions,
            "事实证据": actor_evidence or fact.get("原文证据") or [],
            "职责依据": duty_evidence,
        }

    def build(self, fact: dict[str, Any], executions: list[dict[str, Any]]) -> list[dict[str, Any]]:
        proofs: list[dict[str, Any]] = []
        for actor in fact.get("明示主体") or []:
            if (
                not actor.get("原文明示")
                or not actor.get("单位")
                or actor.get("仅身份提及")
            ):
                continue
            relation = str(actor.get("责任关系") or "")
            predicates = {str(value) for value in actor.get("责任谓词") or []}
            if (
                relation in {"lead", "joint", "主办", "牵头", "共同主责"}
                and predicates & self.explicit_lead_predicates
            ):
                proofs.append(self._record(
                    fact=fact, unit=actor["单位"], role="主办", proof_type="当前明示牵头",
                    status="闭合" if fact.get("当前义务") else "不闭合", function_id=None,
                    object_paths=[], exclusions=[], duty_evidence=[], actor_evidence=actor.get("证据") or [],
                ))
            elif (
                relation in {"co", "协办", "配合", "会同"}
                and predicates & self.explicit_co_predicates
            ):
                proofs.append(self._record(
                    fact=fact, unit=actor["单位"], role="协办", proof_type="当前明示配合",
                    status="闭合" if fact.get("当前义务") else "不闭合", function_id=None,
                    object_paths=[], exclusions=[], duty_evidence=[], actor_evidence=actor.get("证据") or [],
                ))

        for execution in executions:
            if execution.get("函数用途") == "责任方向证据":
                continue
            proof_types = self.nature_map.get(str(execution.get("权责性质") or ""), [])
            for proof_type in proof_types:
                if proof_type in LEAD_PROOFS:
                    role = "主办"
                elif proof_type in CO_PROOFS:
                    role = "协办"
                else:
                    continue
                # Static independent execution is not enough to prove a co-role;
                # a current independent contribution must be explicit elsewhere.
                if proof_type == "独立必要执行":
                    continue
                if proof_type == "必要输入" and not execution.get("交付成果闭合"):
                    continue
                status = "闭合" if execution.get("证明闭合") else "不闭合"
                proofs.append(self._record(
                    fact=fact,
                    unit=str(execution.get("单位") or ""),
                    role=role,
                    proof_type=proof_type,
                    status=status,
                    function_id=str(execution.get("函数ID") or ""),
                    object_paths=execution.get("对象路径") or [],
                    exclusions=execution.get("未自动判断排除条件") or [],
                    duty_evidence=execution.get("职责依据") or [],
                ))
        return proofs
