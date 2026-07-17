import pytest

from src.reasoning.intent.router import IntentRouter
from src.reasoning.intent.rule_match import rule_match
from src.reasoning.provenance import ProvenanceTracker
from src.reasoning.query_router import QueryRouter

SAMPLE_STORE = [
    {
        "entity_id": "e001",
        "entity_type": "VehicleTrim",
        "identity_fields": {"brand": "比亚迪", "model_series": "汉", "year": 2024, "trim_name": "EV 旗舰型"},
        "props": {"guide_price": 25.98, "engine_type": "纯电", "body_type": "轿车"},
        "quality_state": "verified",
        "provenance": {
            "origin": {"source_id": "src-001", "raw_oss_path": "raw/t1/abc.json", "acquired_at": "2024-01-15T10:00:00"},
            "derivation": {"pipeline": "ingest_v1", "confidence": 0.85, "trace_id": "trace-001"},
        },
    },
    {
        "entity_id": "e002",
        "entity_type": "VehicleTrim",
        "identity_fields": {"brand": "比亚迪", "model_series": "汉", "year": 2024, "trim_name": "DM-i 尊贵型"},
        "props": {"guide_price": 21.58, "engine_type": "插混"},
        "quality_state": "unverified",
        "provenance": {
            "origin": {"source_id": "src-002", "raw_oss_path": "raw/t2/def.json", "acquired_at": "2024-01-16T10:00:00"},
            "derivation": {"pipeline": "ingest_v1", "confidence": 0.9, "trace_id": "trace-002"},
        },
    },
    {
        "entity_id": "e003",
        "entity_type": "VehicleTrim",
        "identity_fields": {"brand": "特斯拉", "model_series": "Model 3", "year": 2024, "trim_name": "长续航"},
        "props": {"guide_price": 24.59},
        "quality_state": "rejected",
        "provenance": None,
    },
]


def test_rule_match_price():
    intent = rule_match("比亚迪汉多少钱")
    assert intent is not None
    assert intent.intent_type == "price_query"
    assert intent.params["subject"] == "比亚迪汉"


def test_rule_match_spec():
    intent = rule_match("比亚迪汉参数")
    assert intent is not None
    assert intent.intent_type == "spec_query"


def test_rule_match_unknown():
    intent = rule_match("今天天气怎么样")
    assert intent is None


def test_intent_router_fallback():
    router = IntentRouter()
    intent = router.route("随便问个问题")
    assert intent.intent_type == "unknown"
    assert intent.confidence == 0.0


def test_query_router_price():
    router = QueryRouter(SAMPLE_STORE)
    intent = rule_match("比亚迪汉多少钱")
    result = router.execute(intent)
    assert result["status"] == "ok"
    assert result["intent"] == "price_query"
    assert len(result["data"]) == 2
    assert result["data"][0]["guide_price"] == 25.98


def test_query_router_filters_rejected():
    router = QueryRouter(SAMPLE_STORE)
    intent = rule_match("特斯拉Model 3多少钱")
    result = router.execute(intent)
    assert result["status"] == "gap"


def test_query_router_gap():
    router = QueryRouter(SAMPLE_STORE)
    intent = rule_match("奔驰S级多少钱")
    result = router.execute(intent)
    assert result["status"] == "gap"
    assert "suggestion" in result


def test_provenance_tracker():
    tracker = ProvenanceTracker(SAMPLE_STORE)
    prov = tracker.get_provenance("e001")
    assert prov is not None
    assert prov["origin"]["source_id"] == "src-001"
    assert tracker.get_provenance("nonexistent") is None
