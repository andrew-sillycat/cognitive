from datetime import datetime
from typing import Any

from fastapi import APIRouter, Query
from pydantic import BaseModel

router = APIRouter(prefix="/review", tags=["review"])

_entities_store: list[dict[str, Any]] = []
_mutations_store: list[dict[str, Any]] = []


def set_review_store(store: list[dict[str, Any]]) -> None:
    global _entities_store
    _entities_store = store


def get_mutations() -> list[dict[str, Any]]:
    return _mutations_store


class ReviewVerdict(BaseModel):
    verdict: str  # "verified" or "rejected"
    actor: str
    reason: str = ""


@router.get("/queue")
async def review_queue(limit: int = Query(default=20, le=100)):
    queue = [
        e for e in _entities_store
        if e.get("quality_state") == "unverified"
    ]
    return {"total": len(queue), "items": queue[:limit]}


@router.post("/{entity_id}/verdict")
async def submit_verdict(entity_id: str, verdict: ReviewVerdict):
    if verdict.verdict not in ("verified", "rejected"):
        return {"error": "invalid_verdict", "message": "Must be 'verified' or 'rejected'"}

    for entity in _entities_store:
        if entity.get("entity_id") == entity_id:
            old_state = entity.get("quality_state")
            entity["quality_state"] = verdict.verdict

            mutation = {
                "entity_id": entity_id,
                "mutation_type": "manual_review",
                "actor": verdict.actor,
                "reason": verdict.reason,
                "before_snapshot": {"quality_state": old_state},
                "after_snapshot": {"quality_state": verdict.verdict},
                "created_at": datetime.utcnow().isoformat(),
            }
            _mutations_store.append(mutation)

            return {"status": "ok", "entity_id": entity_id, "new_state": verdict.verdict}

    return {"error": "not_found", "message": f"Entity {entity_id} not found"}
