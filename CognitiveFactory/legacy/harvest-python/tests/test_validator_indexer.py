import json

from src.ingest.extractor import extract_structured
from src.ingest.indexer import index_entity
from src.ingest.validator import validate_entity


def test_validate_valid_entity():
    extraction = {
        "entity_type": "VehicleTrim",
        "identity_fields": {"brand": "比亚迪", "model_series": "汉", "year": 2024, "trim_name": "EV 旗舰型"},
        "props": {"brand": "比亚迪", "model_series": "汉", "year": 2024, "trim_name": "EV 旗舰型", "guide_price": 25.98},
        "confidence": 0.85,
        "trace_id": "trace-001",
        "source_id": "src-001",
        "raw_oss_path": "raw/task1/abc.json",
    }
    result = validate_entity(extraction)
    assert result.validation_passed is True
    assert result.validation_errors == []


def test_validate_missing_required():
    extraction = {
        "entity_type": "VehicleTrim",
        "identity_fields": {"brand": "比亚迪"},
        "props": {"brand": "比亚迪"},
        "confidence": 0.5,
        "trace_id": "trace-002",
        "source_id": "src-001",
        "raw_oss_path": "raw/task2/abc.json",
    }
    result = validate_entity(extraction)
    assert result.validation_passed is False
    assert any("model_series" in e for e in result.validation_errors)


def test_validate_out_of_range():
    extraction = {
        "entity_type": "VehicleTrim",
        "identity_fields": {"brand": "比亚迪", "model_series": "汉", "year": 1990, "trim_name": "EV"},
        "props": {"brand": "比亚迪", "model_series": "汉", "year": 1990, "trim_name": "EV", "guide_price": 25.0},
        "confidence": 0.8,
        "trace_id": "trace-003",
        "source_id": "src-001",
        "raw_oss_path": "raw/task3/abc.json",
    }
    result = validate_entity(extraction)
    assert result.validation_passed is False
    assert any("year" in e for e in result.validation_errors)


def test_index_valid_entity():
    from src.core.types import ValidatedEntityDelta

    delta = ValidatedEntityDelta(
        entity_type="VehicleTrim",
        identity_fields={"brand": "比亚迪", "model_series": "汉", "year": 2024, "trim_name": "EV 旗舰型"},
        props={"guide_price": 25.98, "engine_type": "纯电"},
        confidence=0.85,
        trace_id="trace-004",
        source_id="src-001",
        raw_oss_path="raw/task4/abc.json",
        validation_passed=True,
    )
    result = index_entity(delta)
    assert result["status"] == "indexed"
    assert result["entity_id"]
    assert result["provenance"]["origin"]["source_id"] == "src-001"
    assert result["provenance"]["derivation"]["confidence"] == 0.85
