import json

from src.connectors.base import CrawlResult
from src.ingest.crawler import _content_hash, _ext
from src.ingest.extractor import extract_structured


def test_content_hash():
    h = _content_hash("hello world")
    assert len(h) == 64
    assert h == _content_hash("hello world")
    assert h != _content_hash("hello world!")


def test_ext_mapping():
    assert _ext("text/html") == "html"
    assert _ext("application/json") == "json"
    assert _ext("text/plain") == "raw"


def test_extract_from_json():
    data = {
        "brand": "比亚迪",
        "model_series": "汉",
        "year": 2024,
        "trim_name": "EV 旗舰型",
        "guide_price": 25.98,
    }
    crawl_result = {
        "content": json.dumps(data),
        "content_type": "application/json",
        "task_id": "test-task-1",
        "oss_path": "raw/test/abc.json",
    }
    result = extract_structured(
        crawl_result,
        entity_type="VehicleTrim",
        identity_fields=["brand", "model_series", "year", "trim_name"],
        properties={"brand": {}, "model_series": {}, "year": {}, "trim_name": {}, "guide_price": {}},
    )
    assert result.entity_type == "VehicleTrim"
    assert result.identity_fields["brand"] == "比亚迪"
    assert result.props["guide_price"] == 25.98
    assert result.confidence == 0.8


def test_extract_from_invalid_json():
    crawl_result = {
        "content": "<html>not json</html>",
        "content_type": "text/html",
        "task_id": "test-task-2",
        "oss_path": "raw/test/abc.html",
    }
    result = extract_structured(
        crawl_result,
        entity_type="VehicleTrim",
        identity_fields=["brand"],
        properties={"brand": {}},
    )
    assert result.confidence == 0.0
    assert result.props == {}
