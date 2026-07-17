from typing import Any

from fastapi import APIRouter, Query

router = APIRouter(prefix="/entities", tags=["entities"])

_entities_store: list[dict[str, Any]] = []


def set_entities_store(store: list[dict[str, Any]]) -> None:
    global _entities_store
    _entities_store = store


@router.get("")
async def list_entities(
    entity_type: str | None = None,
    quality_state: str | None = None,
    limit: int = Query(default=20, le=100),
    offset: int = 0,
):
    results = _entities_store
    if entity_type:
        results = [e for e in results if e.get("entity_type") == entity_type]
    if quality_state:
        results = [e for e in results if e.get("quality_state") == quality_state]
    else:
        results = [e for e in results if e.get("quality_state") != "rejected"]

    return {
        "total": len(results),
        "items": results[offset : offset + limit],
    }


@router.get("/{entity_id}")
async def get_entity(entity_id: str):
    for entity in _entities_store:
        if entity.get("entity_id") == entity_id:
            return entity
    return {"error": "not_found", "message": f"Entity {entity_id} not found"}
