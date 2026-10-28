from contextlib import asynccontextmanager
from pathlib import Path

from fastapi import FastAPI
from fastapi.staticfiles import StaticFiles

from src.api.entities import router as entities_router, set_entities_store
from src.api.query import router as query_router, set_query_store
from src.api.review import router as review_router, set_review_store
from src.api.sources import router as sources_router
from src.core.config import settings  # noqa: F401

DEMO_DATA = [
    {
        "entity_id": "demo-001",
        "entity_type": "VehicleTrim",
        "identity_fields": {"brand": "比亚迪", "model_series": "汉", "year": 2024, "trim_name": "EV 旗舰型"},
        "props": {"guide_price": 25.98, "engine_type": "纯电", "body_type": "轿车", "wheelbase_mm": 2920},
        "quality_state": "verified",
        "provenance": {"origin": {"source_id": "demo", "acquired_at": "2024-06-01T10:00:00"}, "derivation": {"pipeline": "demo", "confidence": 0.95}},
    },
    {
        "entity_id": "demo-002",
        "entity_type": "VehicleTrim",
        "identity_fields": {"brand": "比亚迪", "model_series": "汉", "year": 2024, "trim_name": "DM-i 尊贵型"},
        "props": {"guide_price": 21.58, "engine_type": "插混", "body_type": "轿车"},
        "quality_state": "verified",
        "provenance": {"origin": {"source_id": "demo", "acquired_at": "2024-06-01T10:00:00"}, "derivation": {"pipeline": "demo", "confidence": 0.9}},
    },
    {
        "entity_id": "demo-003",
        "entity_type": "VehicleTrim",
        "identity_fields": {"brand": "特斯拉", "model_series": "Model 3", "year": 2024, "trim_name": "长续航全轮驱动版"},
        "props": {"guide_price": 24.59, "engine_type": "纯电", "body_type": "轿车"},
        "quality_state": "verified",
        "provenance": {"origin": {"source_id": "demo", "acquired_at": "2024-06-02T10:00:00"}, "derivation": {"pipeline": "demo", "confidence": 0.88}},
    },
]


@asynccontextmanager
async def lifespan(app: FastAPI):
    set_entities_store(DEMO_DATA)
    set_query_store(DEMO_DATA)
    set_review_store(DEMO_DATA)
    yield


app = FastAPI(
    title="Dintal Harvest",
    description="Ontology-driven data acquisition engine",
    version="0.1.0",
    lifespan=lifespan,
)

app.include_router(entities_router)
app.include_router(query_router)
app.include_router(review_router)
app.include_router(sources_router)

@app.get("/health")
async def health():
    return {"status": "ok"}

static_dir = Path(__file__).resolve().parent.parent.parent / "static"
if static_dir.exists():
    app.mount("/", StaticFiles(directory=str(static_dir), html=True), name="static")
