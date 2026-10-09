import pytest
from httpx import ASGITransport, AsyncClient

from src.api.main import app
from src.api.sources import set_sources_store
from src.ingest.scheduler import Scheduler, parse_interval


def test_parse_interval():
    assert parse_interval("1d") == 86400
    assert parse_interval("7d") == 604800
    assert parse_interval("12h") == 43200
    assert parse_interval("30m") == 1800


def test_scheduler_generate():
    scheduler = Scheduler("auto_retail")
    tasks = scheduler.generate_schedule()
    assert len(tasks) == 2  # 2 sources in ontology
    assert tasks[0]["entity_type"] == "VehicleTrim"
    assert tasks[0]["interval_seconds"] == 86400  # min of 1d, 7d, 30d
    assert tasks[0]["priority"] == "critical"


@pytest.fixture(autouse=True)
def reset_store():
    set_sources_store([])
    yield


@pytest.fixture
async def client():
    transport = ASGITransport(app=app)
    async with AsyncClient(transport=transport, base_url="http://test") as ac:
        yield ac


@pytest.mark.asyncio
async def test_create_source(client):
    resp = await client.post("/sources", json={
        "name": "autohome_api",
        "source_type": "api",
        "config": {"base_url": "https://api.example.com"},
    })
    assert resp.status_code == 200
    data = resp.json()
    assert data["name"] == "autohome_api"
    assert data["health_state"] == "healthy"
    assert "id" in data


@pytest.mark.asyncio
async def test_list_sources(client):
    await client.post("/sources", json={"name": "s1", "source_type": "api"})
    await client.post("/sources", json={"name": "s2", "source_type": "web"})
    resp = await client.get("/sources")
    assert resp.json()["total"] == 2


@pytest.mark.asyncio
async def test_update_source(client):
    create_resp = await client.post("/sources", json={"name": "s1", "source_type": "api"})
    sid = create_resp.json()["id"]
    resp = await client.put(f"/sources/{sid}", json={"health_state": "degraded"})
    assert resp.json()["health_state"] == "degraded"
