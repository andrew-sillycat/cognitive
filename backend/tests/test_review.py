import pytest
from httpx import ASGITransport, AsyncClient

from src.api.main import app
from src.api.review import _mutations_store, set_review_store


REVIEW_STORE = [
    {
        "entity_id": "e001",
        "entity_type": "VehicleTrim",
        "identity_fields": {"brand": "比亚迪", "model_series": "汉"},
        "props": {"guide_price": 25.98},
        "quality_state": "unverified",
    },
    {
        "entity_id": "e002",
        "entity_type": "VehicleTrim",
        "identity_fields": {"brand": "特斯拉", "model_series": "Model 3"},
        "props": {"guide_price": 24.59},
        "quality_state": "unverified",
    },
    {
        "entity_id": "e003",
        "entity_type": "VehicleTrim",
        "identity_fields": {"brand": "宝马", "model_series": "3系"},
        "props": {"guide_price": 29.99},
        "quality_state": "verified",
    },
]


@pytest.fixture(autouse=True)
def setup_store():
    import copy
    store = copy.deepcopy(REVIEW_STORE)
    set_review_store(store)
    _mutations_store.clear()
    yield


@pytest.fixture
async def client():
    transport = ASGITransport(app=app)
    async with AsyncClient(transport=transport, base_url="http://test") as ac:
        yield ac


@pytest.mark.asyncio
async def test_review_queue(client):
    resp = await client.get("/review/queue")
    assert resp.status_code == 200
    data = resp.json()
    assert data["total"] == 2
    assert all(e["quality_state"] == "unverified" for e in data["items"])


@pytest.mark.asyncio
async def test_submit_verdict_verified(client):
    resp = await client.post("/review/e001/verdict", json={
        "verdict": "verified",
        "actor": "reviewer_1",
        "reason": "数据准确",
    })
    assert resp.status_code == 200
    assert resp.json()["new_state"] == "verified"
    assert len(_mutations_store) == 1
    assert _mutations_store[0]["mutation_type"] == "manual_review"


@pytest.mark.asyncio
async def test_submit_verdict_rejected(client):
    resp = await client.post("/review/e002/verdict", json={
        "verdict": "rejected",
        "actor": "reviewer_2",
        "reason": "价格不准确",
    })
    assert resp.status_code == 200
    assert resp.json()["new_state"] == "rejected"


@pytest.mark.asyncio
async def test_review_queue_shrinks_after_verdict(client):
    await client.post("/review/e001/verdict", json={
        "verdict": "verified", "actor": "r1",
    })
    resp = await client.get("/review/queue")
    assert resp.json()["total"] == 1
