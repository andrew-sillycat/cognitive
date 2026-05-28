from typing import Any

from fastapi import APIRouter
from pydantic import BaseModel

from src.reasoning.intent.router import IntentRouter
from src.reasoning.provenance import ProvenanceTracker
from src.reasoning.query_router import QueryRouter

router = APIRouter(prefix="/query", tags=["query"])

_entities_store: list[dict[str, Any]] = []


def set_query_store(store: list[dict[str, Any]]) -> None:
    global _entities_store
    _entities_store = store


class QueryRequest(BaseModel):
    question: str


@router.post("")
async def query(req: QueryRequest):
    intent_router = IntentRouter()
    intent = intent_router.route(req.question)

    query_router = QueryRouter(_entities_store)
    result = query_router.execute(intent)

    if result.get("status") == "ok" and result.get("data"):
        tracker = ProvenanceTracker(_entities_store)
        entity_ids = [
            e.get("entity_id") for e in _entities_store
            if any(
                e.get("identity_fields", {}).get("brand", "") in (intent.params or {}).get("subject", "")
                for _ in [None]
            )
        ]
        result = tracker.enrich_response(result, entity_ids)

    return result
