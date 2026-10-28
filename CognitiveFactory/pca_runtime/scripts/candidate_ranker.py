#!/usr/bin/env python3
"""Training-free candidate ranking for the PCA responsibility pipeline.

This module is deliberately narrower than the responsibility ledger.  It does
not determine eligibility, assign a role, or close a proof.  It only orders
already-recalled candidates for bounded prompt projection and review priority.

The ranking is reproducible from the candidate row itself:

* channel ranks from GraphRAG receipts are fused with Reciprocal Rank Fusion;
* source-backed and proof-backed signals provide a small deterministic score;
* no Gold, case id, or historical answer is read.
"""

from __future__ import annotations

from copy import deepcopy
from typing import Any, Iterable


SCHEMA_VERSION = "deterministic-candidate-ranking/1.0"
MODE = "rrf_evidence"
DEFAULT_RRF_K = 60

_GRADE_SCORE = {"E1": 1.0, "E2": 0.65, "E3": 0.25}
_CHANNEL_NAMES = {
    "graph_exact",
    "responsibility_fts",
    "source_fts",
    "vector",
    "authority_proof_shadow",
}


def _text_set(values: Iterable[Any]) -> set[str]:
    return {str(value).strip() for value in values if str(value).strip()}


def _channel_observations(row: dict[str, Any]) -> dict[str, tuple[bool, float]]:
    """Return the best raw retrieval metric observed for each channel.

    SQLite FTS ranks and sqlite-vec distances are both lower-is-better.  A
    candidate can have multiple receipts for one channel; the best one wins.
    Missing channel receipts are represented by recall-path presence later.
    """

    # The boolean keeps a missing numeric receipt distinct from a real metric
    # of ``0``.  Both values are valid inputs, but a path-only observation must
    # sort after a measured retrieval and must remain input-order independent.
    observations: dict[str, tuple[bool, float]] = {}
    for evidence in row.get("graph_rag_evidence") or []:
        if not isinstance(evidence, dict):
            continue
        channel = str(evidence.get("channel") or "").strip()
        if channel not in _CHANNEL_NAMES:
            continue
        raw = evidence.get("distance") if channel == "vector" else evidence.get("rank")
        try:
            metric = float(raw)
        except (TypeError, ValueError):
            continue
        if channel not in observations or not observations[channel][0] or metric < observations[channel][1]:
            observations[channel] = (True, metric)
    paths = _text_set(row.get("recall_paths") or [])
    # Some deterministic paths do not carry a GraphRAG numeric receipt.  A
    # present path is still a reproducible retrieval observation, but it is
    # intentionally weaker than a numeric channel rank.
    for path, channel in {
        "graph_exact": "graph_exact",
        "responsibility_fts": "responsibility_fts",
        "source_fts": "source_fts",
        "vector": "vector",
    }.items():
        if path in paths and channel not in observations:
            observations[channel] = (False, 0.0)
    return observations


def _channel_ranks(rows: list[dict[str, Any]]) -> dict[str, dict[str, int]]:
    observations = {
        id(row): _channel_observations(row)
        for row in rows
    }
    ranks: dict[str, dict[str, int]] = {channel: {} for channel in _CHANNEL_NAMES}
    for channel in sorted(_CHANNEL_NAMES):
        present = [
            (
                0 if metrics[channel][0] else 1,
                metrics[channel][1],
                str(row.get("unit") or ""),
                index,
                row,
            )
            for index, row in enumerate(rows)
            for metrics in [observations[id(row)]]
            if channel in metrics
        ]
        present.sort(key=lambda item: (item[0], item[1], item[2], item[3]))
        for position, (_, _, _, _, row) in enumerate(present, start=1):
            ranks[channel][str(id(row))] = position
    return ranks


def _evidence_components(row: dict[str, Any], *, role: str | None) -> dict[str, float]:
    paths = _text_set(row.get("recall_paths") or [])
    scopes = _text_set(row.get("structured_assignment_scopes") or [])
    role_eligible = bool(
        row.get("eligible_for_lead_adjudication")
        if role == "lead"
        else row.get("eligible_for_co_adjudication")
        if role == "co"
        else row.get("eligible_for_lead_adjudication")
        or row.get("eligible_for_co_adjudication")
    )
    proof_closed = bool(
        row.get("authority_function_proofs")
        or row.get("当前对象闭合")
        or row.get("当前交付物闭合")
        or row.get("当前责任主题闭合")
    )
    current_scopes = {
        "current_territory_task",
        "current_territory_collective_matrix",
        "current_territory_dimension",
    }
    # current_source_candidate is a source-backed current-action signal for
    # co adjudication only. It must never elevate a source co mention in the
    # lead ranking branch.
    if role == "co":
        current_scopes.add("current_source_candidate")
    current_scope = bool(scopes & current_scopes)
    return {
        "grade": _GRADE_SCORE.get(str(row.get("evidence_grade") or ""), 0.0),
        "explicit": 1.0 if row.get("当前责任明示") or "e1_explicit" in paths else 0.0,
        "proof_closed": 1.0 if proof_closed else 0.0,
        "object_or_deliverable": 1.0 if row.get("当前对象闭合") or row.get("当前交付物闭合") else 0.0,
        "role_eligible": 1.0 if role_eligible else 0.0,
        "current_scope": 1.0 if current_scope else 0.0,
        "source_evidence": 1.0 if row.get("evidence_refs") else 0.0,
        "retrieval_only_penalty": -1.0 if row.get("retrieval_only") else 0.0,
    }


def rank_candidate_rows(
    rows: list[dict[str, Any]],
    *,
    role: str | None = None,
    rrf_k: int = DEFAULT_RRF_K,
) -> tuple[list[dict[str, Any]], dict[str, Any]]:
    """Annotate and deterministically order candidates without training.

    The returned rows are deep copies.  Existing eligibility and proof fields
    are never changed.  The ranking metadata is explicitly marked as
    ``ranking_only`` so downstream code cannot mistake it for a role decision.
    """

    if role not in {None, "lead", "co"}:
        raise ValueError(f"unsupported candidate ranking role: {role}")
    if int(rrf_k) <= 0:
        raise ValueError("rrf_k must be positive")

    source_rows = [deepcopy(row) for row in rows if isinstance(row, dict)]
    ranks = _channel_ranks(source_rows)
    raw_rrf: list[float] = []
    for row in source_rows:
        channel_ranks = {
            channel: ranks[channel].get(str(id(row)))
            for channel in sorted(_CHANNEL_NAMES)
            if str(id(row)) in ranks[channel]
        }
        rrf_score = sum(
            1.0 / (int(rrf_k) + int(channel_rank))
            for channel_rank in channel_ranks.values()
        )
        components = _evidence_components(row, role=role)
        # Evidence contributes more than retrieval order, but remains a
        # ranking signal only.  Role eligibility is included to keep prompt
        # compression focused; the ledger remains the authority for the gate.
        evidence_score = (
            0.24 * components["grade"]
            + 0.20 * components["explicit"]
            + 0.18 * components["proof_closed"]
            + 0.14 * components["object_or_deliverable"]
            + 0.10 * components["role_eligible"]
            + 0.06 * components["current_scope"]
            + 0.08 * components["source_evidence"]
            + 0.08 * components["retrieval_only_penalty"]
        )
        raw_rrf.append(rrf_score)
        row["candidate_ranking"] = {
            "schema_version": SCHEMA_VERSION,
            "mode": MODE,
            "training_required": False,
            "ranking_only": True,
            "role_branch": role or "audit",
            "rrf_k": int(rrf_k),
            "rrf_score": round(rrf_score, 8),
            "evidence_score": round(evidence_score, 6),
            "channel_ranks": channel_ranks,
            "evidence_components": components,
        }

    max_rrf = max(raw_rrf, default=0.0)
    for row in source_rows:
        ranking = row["candidate_ranking"]
        normalized_rrf = (
            float(ranking["rrf_score"]) / max_rrf if max_rrf > 0 else 0.0
        )
        # Keep a bounded score for stable sorting and future A/B comparisons.
        ranking["normalized_rrf"] = round(normalized_rrf, 6)
        ranking["score"] = round(
            0.55 * normalized_rrf + 0.45 * float(ranking["evidence_score"]),
            6,
        )

    source_rows.sort(
        key=lambda row: (
            -float(row["candidate_ranking"]["score"]),
            -float(row["candidate_ranking"]["evidence_score"]),
            str(row.get("unit") or ""),
        )
    )
    receipt = {
        "schema_version": SCHEMA_VERSION,
        "mode": MODE,
        "training_required": False,
        "ranking_only": True,
        "role_branch": role or "audit",
        "rrf_k": int(rrf_k),
        "input_count": len(rows),
        "ranked_count": len(source_rows),
        "channel_names": sorted(_CHANNEL_NAMES),
        "decision_boundary": (
            "只改变候选展示和复核优先级，不改变资格、证明闭合或主办协办结论"
        ),
    }
    return source_rows, receipt


__all__ = ["rank_candidate_rows", "SCHEMA_VERSION", "MODE"]
