from typing import Any

from fastapi import APIRouter
from pydantic import BaseModel

router = APIRouter(prefix="/sources", tags=["sources"])

_sources_store: list[dict[str, Any]] = []


def set_sources_store(store: list[dict[str, Any]]) -> None:
    global _sources_store
    _sources_store = store


class SourceCreate(BaseModel):
    name: str
    source_type: str
    config: dict[str, Any] = {}


class SourceUpdate(BaseModel):
    name: str | None = None
    config: dict[str, Any] | None = None
    health_state: str | None = None


@router.get("")
async def list_sources():
    return {"total": len(_sources_store), "items": _sources_store}


@router.post("")
async def create_source(source: SourceCreate):
    import uuid
    new_source = {
        "id": str(uuid.uuid4()),
        "name": source.name,
        "source_type": source.source_type,
        "config": source.config,
        "health_state": "healthy",
        "fail_count": 0,
    }
    _sources_store.append(new_source)
    return new_source


@router.get("/{source_id}")
async def get_source(source_id: str):
    for s in _sources_store:
        if s["id"] == source_id:
            return s
    return {"error": "not_found"}


@router.put("/{source_id}")
async def update_source(source_id: str, update: SourceUpdate):
    for s in _sources_store:
        if s["id"] == source_id:
            if update.name is not None:
                s["name"] = update.name
            if update.config is not None:
                s["config"] = update.config
            if update.health_state is not None:
                s["health_state"] = update.health_state
            return s
    return {"error": "not_found"}
