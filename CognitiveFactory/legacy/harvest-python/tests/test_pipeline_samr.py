"""端到端测试：samr-recall pipeline（mock HTML → CSS 提取 → validate → index）"""
from unittest.mock import AsyncMock, patch

from src.core.ontology.loader import OntologyLoader
from src.ingest.css_extractor import css_extract
from src.ingest.extractor import extract_structured
from src.ingest.indexer import index_entity
from src.ingest.validator import validate_entity

MOCK_SAMR_HTML = """
<html><body>
<table class="recall-table"><tbody>
<tr>
  <td>2025-RC-001</td>
  <td>比亚迪汽车</td>
  <td>汉EV</td>
  <td>12580</td>
  <td>动力电池管理系统软件</td>
  <td>2025-02-28</td>
</tr>
<tr>
  <td>2025-RC-002</td>
  <td>特斯拉</td>
  <td>Model 3</td>
  <td>8900</td>
  <td>转向助力系统</td>
  <td>2025-03-15</td>
</tr>
</tbody></table>
</body></html>
"""

SELECTORS = {
    "list_item": "table.recall-table tbody tr",
    "recall_id": "td:nth-child(1)",
    "brand": "td:nth-child(2)",
    "model": "td:nth-child(3)",
    "affected_count": "td:nth-child(4)",
    "reason": "td:nth-child(5)",
    "recall_date": "td:nth-child(6)",
}

FIELDS = ["recall_id", "brand", "model", "affected_count", "reason", "recall_date"]


def test_css_extract_samr():
    items = css_extract(MOCK_SAMR_HTML, SELECTORS, FIELDS)
    assert len(items) == 2
    assert items[0]["recall_id"] == "2025-RC-001"
    assert items[0]["brand"] == "比亚迪汽车"
    assert items[0]["affected_count"] == "12580"
    assert items[1]["recall_id"] == "2025-RC-002"
    assert items[1]["model"] == "Model 3"


def test_extract_css_method():
    crawl_result = {
        "content": MOCK_SAMR_HTML,
        "content_type": "text/html",
        "task_id": "test-samr-001",
        "oss_path": "raw/samr/2025-02-28/recall.html",
    }
    result = extract_structured(
        crawl_result,
        entity_type="VehicleRecall",
        identity_fields=["recall_id"],
        properties={f: {} for f in FIELDS},
        extraction_method="css_extract",
        selectors=SELECTORS,
    )
    assert result.entity_type == "VehicleRecall"
    assert result.identity_fields["recall_id"] == "2025-RC-001"
    assert result.props["brand"] == "比亚迪汽车"
    assert result.confidence > 0


def test_validate_recall_entity():
    extraction = {
        "entity_type": "VehicleRecall",
        "identity_fields": {"recall_id": "2025-RC-001"},
        "props": {
            "recall_id": "2025-RC-001",
            "brand": "比亚迪汽车",
            "model": "汉EV",
            "affected_count": 12580,
            "reason": "动力电池管理系统软件",
            "recall_date": "2025-02-28",
        },
        "confidence": 0.9,
        "trace_id": "trace-samr-001",
        "source_id": "samr-recall-main",
        "raw_oss_path": "raw/samr/2025-02-28/recall.html",
    }
    result = validate_entity(extraction)
    assert result.validation_passed is True


def test_index_recall_entity():
    from src.core.types import ValidatedEntityDelta

    delta = ValidatedEntityDelta(
        entity_type="VehicleRecall",
        identity_fields={"recall_id": "2025-RC-001"},
        props={
            "recall_id": "2025-RC-001",
            "brand": "比亚迪汽车",
            "model": "汉EV",
            "affected_count": 12580,
            "reason": "动力电池管理系统软件",
            "recall_date": "2025-02-28",
        },
        confidence=0.9,
        trace_id="trace-samr-001",
        source_id="samr-recall-main",
        raw_oss_path="raw/samr/2025-02-28/recall.html",
        validation_passed=True,
    )
    result = index_entity(delta)
    assert result["status"] == "indexed"
    assert result["entity_type"] == "VehicleRecall"
    assert result["provenance"]["origin"]["source_id"] == "samr-recall-main"


def test_connector_profile_loading():
    loader = OntologyLoader()
    profiles = loader.load_connector_profiles("auto_retail")
    assert len(profiles) >= 1
    samr = next(p for p in profiles if p.id == "samr-recall")
    assert samr.connector_type == "web-static"
    assert samr.output_schema.entity_type == "VehicleRecall"
    assert "recall_id" in samr.output_schema.fields
    assert samr.quality.trust_level == "official"


def test_full_pipeline_mock():
    """完整 pipeline 测试（mock fetch 阶段）"""
    from src.connectors.base import CrawlResult
    from src.ingest.pipeline import run_pipeline

    mock_result = CrawlResult(
        content=MOCK_SAMR_HTML,
        content_type="text/html",
        url="https://www.samr.gov.cn/xw/zj/",
        metadata={"status_code": 200},
    )

    with patch("src.ingest.pipeline._fetch", new_callable=AsyncMock, return_value=mock_result):
        results = run_pipeline("samr-recall", domain="auto_retail")

    assert len(results) == 1
    assert results[0]["status"] == "indexed"
    assert results[0]["entity_type"] == "VehicleRecall"
    assert results[0]["quality_state"] == "verified"
    assert results[0]["profile_id"] == "samr-recall"
