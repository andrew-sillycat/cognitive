#!/usr/bin/env python3
"""Constrained mapping from source object surfaces to published ontology nodes.

The mapper is deliberately not a responsibility adjudicator.  It may select
only from a caller-provided shortlist of published object nodes and emits a
mapping claim; it never mutates the ontology or promotes a model choice to a
published alias.
"""

from __future__ import annotations

import json
import math
from collections import defaultdict
from typing import Any, Iterable

from authority_objects import normalize_surface


MAPPING_RELATIONS = {"等同词面", "具体实例", "下位类型", "上位近似", "无法映射"}
MAPPING_STATUSES = {"已发布", "候选", "拒绝"}


class ObjectOntologyMappingError(ValueError):
    """Raised when a mapping request or model result violates the contract."""


def _compact(value: Any) -> str:
    return normalize_surface(value).lower()


def _cosine(left: list[float], right: list[float]) -> float:
    if len(left) != len(right) or not left:
        raise ObjectOntologyMappingError("向量维度不一致或为空")
    numerator = sum(a * b for a, b in zip(left, right))
    left_norm = math.sqrt(sum(value * value for value in left))
    right_norm = math.sqrt(sum(value * value for value in right))
    if not left_norm or not right_norm:
        return 0.0
    return numerator / (left_norm * right_norm)


def _batches(values: list[str], size: int) -> Iterable[list[str]]:
    size = max(1, int(size))
    for index in range(0, len(values), size):
        yield values[index:index + size]


class ObjectOntologyMapper:
    """Exact lookup, embedding shortlist and closed-choice model selection."""

    def __init__(
        self,
        concepts: dict[str, Any],
        *,
        embedding_client: Any | None = None,
        llm_client: Any | None = None,
        top_k: int = 5,
        embedding_batch_size: int = 10,
        include_aliases_in_embedding: bool = True,
    ) -> None:
        self.embedding_client = embedding_client
        self.llm_client = llm_client
        self.top_k = max(1, int(top_k))
        self.embedding_batch_size = max(1, int(embedding_batch_size))
        self.include_aliases_in_embedding = bool(include_aliases_in_embedding)
        self.catalog = {
            str(row.get("概念ID") or ""): dict(row)
            for row in concepts.get("对象概念") or []
            if isinstance(row, dict)
            and row.get("状态") == "已发布"
            and str(row.get("概念ID") or "")
        }
        if not self.catalog:
            raise ObjectOntologyMappingError("没有已发布对象概念")
        self.parent_by_child: dict[str, list[str]] = defaultdict(list)
        for relation in concepts.get("概念关系") or []:
            if not isinstance(relation, dict) or relation.get("状态") != "已发布":
                continue
            child = str(relation.get("子概念") or "")
            parent = str(relation.get("父概念") or "")
            if child in self.catalog and parent in self.catalog:
                self.parent_by_child[child].append(parent)
        self.exact_index: dict[str, set[str]] = defaultdict(set)
        for concept_id, row in self.catalog.items():
            for surface in [row.get("名称"), *(row.get("词面") or [])]:
                normalized = _compact(surface)
                if normalized:
                    self.exact_index[normalized].add(concept_id)
        self._catalog_ids = sorted(self.catalog)
        self._catalog_vectors: dict[str, list[float]] = {}

    def _catalog_text(self, concept_id: str) -> str:
        row = self.catalog[concept_id]
        parents = [
            str(self.catalog[parent].get("名称") or "")
            for parent in self.parent_by_child.get(concept_id, [])
        ]
        aliases = (
            row.get("词面") or []
            if self.include_aliases_in_embedding
            else []
        )
        parts = [
            f"标准对象：{row.get('名称') or ''}",
            f"定义：{row.get('定义') or ''}",
            f"上位对象：{'、'.join(value for value in parents if value)}",
        ]
        if aliases:
            parts.append(f"已发布词面：{'、'.join(str(value) for value in aliases)}")
        return "；".join(parts)

    def exact_claim(
        self,
        *,
        request_id: str,
        source_term: str,
        context: str,
    ) -> dict[str, Any] | None:
        matches = sorted(self.exact_index.get(_compact(source_term), set()))
        if len(matches) != 1:
            return None
        concept_id = matches[0]
        return {
            "请求ID": request_id,
            "原词": source_term,
            "语境": context,
            "候选对象ID": [concept_id],
            "选择对象ID": concept_id,
            "选择对象": self.catalog[concept_id].get("名称"),
            "映射关系": "等同词面",
            "处理状态": "已发布",
            "理由": "命中已发布对象名称或词面",
            "证据类型": "governed_exact_surface",
        }

    def _ensure_catalog_vectors(self) -> None:
        if self._catalog_vectors:
            return
        if self.embedding_client is None:
            raise ObjectOntologyMappingError("向量粗筛缺少embedding客户端")
        texts = [self._catalog_text(concept_id) for concept_id in self._catalog_ids]
        vectors: list[list[float]] = []
        for batch in _batches(texts, self.embedding_batch_size):
            vectors.extend(self.embedding_client.embed(batch))
        if len(vectors) != len(self._catalog_ids):
            raise ObjectOntologyMappingError("对象目录向量数量不一致")
        self._catalog_vectors = dict(zip(self._catalog_ids, vectors))

    def shortlist_many(
        self,
        requests: list[dict[str, Any]],
        *,
        top_k: int | None = None,
    ) -> list[dict[str, Any]]:
        if not requests:
            return []
        self._ensure_catalog_vectors()
        query_texts = [
            f"待映射对象：{row.get('原词') or ''}；局部语境：{row.get('语境') or ''}"
            for row in requests
        ]
        query_vectors: list[list[float]] = []
        for batch in _batches(query_texts, self.embedding_batch_size):
            query_vectors.extend(self.embedding_client.embed(batch))
        limit = max(1, int(top_k or self.top_k))
        results: list[dict[str, Any]] = []
        for request, vector in zip(requests, query_vectors):
            ranked = sorted(
                (
                    (_cosine(vector, self._catalog_vectors[concept_id]), concept_id)
                    for concept_id in self._catalog_ids
                ),
                key=lambda item: (-item[0], item[1]),
            )[:limit]
            candidates = []
            for similarity, concept_id in ranked:
                row = self.catalog[concept_id]
                candidates.append({
                    "对象ID": concept_id,
                    "名称": row.get("名称"),
                    "定义": row.get("定义"),
                    "上位对象ID": self.parent_by_child.get(concept_id, []),
                    "向量相似度": round(float(similarity), 8),
                })
            results.append({
                "请求ID": str(request.get("请求ID") or ""),
                "原词": str(request.get("原词") or ""),
                "语境": str(request.get("语境") or ""),
                "候选对象": candidates,
            })
        return results

    @staticmethod
    def _system_prompt() -> str:
        return """你是政务对象本体映射器，只做封闭域选择，不判断部门、主办、协办或职责。

每个请求只能从该请求的候选对象中选择一个对象ID，或者选择null。禁止创造对象ID。
映射关系只能是：等同词面、具体实例、下位类型、上位近似、无法映射。
- 等同词面：简称、俗称或等价表达。
- 具体实例：品牌、具体项目或实例属于候选对象。
- 下位类型：原词是候选对象的更具体类型。
- 上位近似：只能确认到较粗的候选上位对象；理由必须说明信息损失。
- 无法映射：候选均不成立。宁可返回null，不得按部门职责或路由结果猜对象。

只输出严格JSON：
{"映射结果":[{"请求ID":"...","选择对象ID":"object:...或null","映射关系":"...","理由":"基于局部语境的简短理由"}]}"""

    def choose_many(
        self,
        shortlists: list[dict[str, Any]],
        *,
        batch_size: int = 8,
        verbose: bool = False,
    ) -> list[dict[str, Any]]:
        if not shortlists:
            return []
        if self.llm_client is None:
            raise ObjectOntologyMappingError("封闭选择缺少LLM客户端")
        output: list[dict[str, Any]] = []
        for offset in range(0, len(shortlists), max(1, int(batch_size))):
            batch = shortlists[offset:offset + max(1, int(batch_size))]
            payload = {
                "映射请求": [
                    {
                        "请求ID": row["请求ID"],
                        "非标准对象": row["原词"],
                        "局部语境": row["语境"],
                        "候选对象": [
                            {
                                "对象ID": candidate["对象ID"],
                                "名称": candidate["名称"],
                                "定义": candidate["定义"],
                                "上位对象ID": candidate["上位对象ID"],
                            }
                            for candidate in row["候选对象"]
                        ],
                    }
                    for row in batch
                ]
            }
            response = self.llm_client.call_json(
                system=self._system_prompt(),
                user=json.dumps(payload, ensure_ascii=False),
                stage="object_ontology_mapping",
                max_tokens=max(1200, len(batch) * 260),
                verbose=verbose,
            )
            raw_by_id = {
                str(row.get("请求ID") or ""): row
                for row in response.get("映射结果") or []
                if isinstance(row, dict)
            }
            for request in batch:
                request_id = request["请求ID"]
                raw = raw_by_id.get(request_id) or {}
                allowed = {
                    str(candidate.get("对象ID") or "")
                    for candidate in request["候选对象"]
                }
                selected = str(raw.get("选择对象ID") or "").strip()
                relation = str(raw.get("映射关系") or "无法映射").strip()
                if selected in {"None", "null", "NULL"}:
                    selected = ""
                if selected and selected not in allowed:
                    raise ObjectOntologyMappingError(
                        f"模型选择对象不在候选池: {request_id} -> {selected}"
                    )
                if relation not in MAPPING_RELATIONS:
                    raise ObjectOntologyMappingError(
                        f"模型映射关系越界: {request_id} -> {relation}"
                    )
                if not selected:
                    relation = "无法映射"
                elif relation == "无法映射":
                    raise ObjectOntologyMappingError(
                        f"模型同时选择对象并声明无法映射: {request_id}"
                    )
                output.append({
                    "请求ID": request_id,
                    "原词": request["原词"],
                    "语境": request["语境"],
                    "候选对象ID": sorted(allowed),
                    "选择对象ID": selected or None,
                    "选择对象": (
                        self.catalog[selected].get("名称") if selected else None
                    ),
                    "映射关系": relation,
                    "处理状态": "候选" if selected else "拒绝",
                    "理由": str(raw.get("理由") or "").strip(),
                    "证据类型": "embedding_topk_llm_closed_choice",
                })
        return output


def validate_mapping_claim(claim: dict[str, Any], published_ids: set[str]) -> None:
    """Validate a persisted or transported mapping claim without trusting it."""

    status = str(claim.get("处理状态") or "")
    relation = str(claim.get("映射关系") or "")
    selected = str(claim.get("选择对象ID") or "")
    if status not in MAPPING_STATUSES:
        raise ObjectOntologyMappingError(f"映射状态越界: {status}")
    if relation not in MAPPING_RELATIONS:
        raise ObjectOntologyMappingError(f"映射关系越界: {relation}")
    if status == "拒绝":
        if selected or relation != "无法映射":
            raise ObjectOntologyMappingError("拒绝映射不得携带对象ID")
        return
    if selected not in published_ids:
        raise ObjectOntologyMappingError("映射目标不是已发布对象")
    if status == "已发布" and claim.get("证据类型") != "governed_exact_surface":
        raise ObjectOntologyMappingError("模型候选不得伪装成已发布映射")
