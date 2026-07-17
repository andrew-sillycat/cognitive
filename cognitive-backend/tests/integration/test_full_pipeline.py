"""
End-to-end integration test: full pipeline from extraction to query.
Does NOT require external services (MySQL, Redis, MinIO) — uses in-memory stores.
"""
import json

import pytest
from httpx import ASGITransport, AsyncClient

from src.api.entities import set_entities_store
from src.api.main import app
from src.api.query import set_query_store
from src.api.review import set_review_store
from src.ingest.extractor import extract_structured
from src.ingest.indexer import index_entity
from src.ingest.validator import validate_entity


RAW_API_RESPONSE = json.dumps({
    "brand": "比亚迪",
    "model_series": "汉",
    "year": 2024,
    "trim_name": "EV 旗舰型",
    "guide_price": 25.98,
    "engine_type": "纯电",
    "body_type": "轿车",
    "wheelbase_mm": 2920,
    "status": "在售",
})


@pytest.fixture
async def client():
    transport = ASGITransport(app=app)
    async with AsyncClient(transport=transport, base_url="http://test") as ac:
        yield ac


def _run_pipeline(raw_content: str) -> dict:
    crawl_result = {
        "content": raw_content,
        "content_type": "application/json",
        "task_id": "integration-task-001",
        "oss_path": "raw/integration/abc.json",
    }

    extraction = extract_structured(
        crawl_result,
        entity_type="VehicleTrim",
        identity_fields=["brand", "model_series", "year", "trim_name"],
        properties={
            "brand": {}, "model_series": {}, "year": {},
            "trim_name": {}, "guide_price": {}, "engine_type": {},
        },
    )

    validated = validate_entity({
        "entity_type": extraction.entity_type,
        "identity_fields": extraction.identity_fields,
        "props": extraction.props,
        "confidence": extraction.confidence,
        "trace_id": extraction.trace_id,
        "source_id": extraction.source_id,
        "raw_oss_path": extraction.raw_oss_path,
    })

    indexed = index_entity(validated)
    indexed["quality_state"] = "unverified"
    return indexed


@pytest.mark.asyncio
async def test_full_pipeline_extract_validate_index():
    result = _run_pipeline(RAW_API_RESPONSE)
    assert result["status"] == "indexed"
    assert result["entity_type"] == "VehicleTrim"
    assert result["props"]["guide_price"] == 25.98
    assert result["provenance"]["origin"]["source_id"] == "integration-task-001"


@pytest.mark.asyncio
async def test_full_pipeline_query(client):
    indexed = _run_pipeline(RAW_API_RESPONSE)
    store = [indexed]
    set_entities_store(store)
    set_query_store(store)

    resp = await client.post("/query", json={"question": "比亚迪汉多少钱"})
    assert resp.status_code == 200
    data = resp.json()
    assert data["status"] == "ok"
    assert data["data"][0]["guide_price"] == 25.98


@pytest.mark.asyncio
async def test_full_pipeline_review_rejects(client):
    indexed = _run_pipeline(RAW_API_RESPONSE)
    store = [indexed]
    set_entities_store(store)
    set_query_store(store)
    set_review_store(store)

    resp = await client.post(
        f"/review/{indexed['entity_id']}/verdict",
        json={"verdict": "rejected", "actor": "qa", "reason": "测试拒绝"},
    )
    assert resp.status_code == 200

    resp = await client.post("/query", json={"question": "比亚迪汉多少钱"})
    assert resp.json()["status"] == "gap"


@pytest.mark.asyncio
async def test_full_pipeline_gap_detection(client):
    set_entities_store([])
    set_query_store([])

    resp = await client.post("/query", json={"question": "奔驰S级多少钱"})
    data = resp.json()
    assert data["status"] == "gap"
    assert "suggestion" in data
