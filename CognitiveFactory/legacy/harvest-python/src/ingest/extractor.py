import uuid
from typing import Any

from src.core.ontology.projector import OntologyProjector, ValidatorView
from src.core.types import ExtractionResult
from src.ingest.css_extractor import css_extract
from src.workers.celery_app import celery_app


@celery_app.task(name="harvest.extract", bind=True)
def extract_task(
    self,
    crawl_result: dict[str, Any],
    entity_type: str,
    identity_fields: list[str],
    properties: dict[str, Any],
    extraction_method: str = "json",
    selectors: dict[str, str] | None = None,
) -> dict[str, Any]:
    result = extract_structured(
        crawl_result, entity_type, identity_fields, properties, extraction_method, selectors
    )
    return {
        "entity_type": result.entity_type,
        "identity_fields": result.identity_fields,
        "props": result.props,
        "confidence": result.confidence,
        "trace_id": result.trace_id,
        "source_id": result.source_id,
        "raw_oss_path": result.raw_oss_path,
    }


def extract_structured(
    crawl_result: dict[str, Any],
    entity_type: str,
    identity_fields: list[str],
    properties: dict[str, Any],
    extraction_method: str = "json",
    selectors: dict[str, str] | None = None,
) -> ExtractionResult:
    if extraction_method == "css_extract" and selectors:
        return _extract_css(crawl_result, entity_type, identity_fields, properties, selectors)
    return _extract_json(crawl_result, entity_type, identity_fields, properties)


def _extract_css(
    crawl_result: dict[str, Any],
    entity_type: str,
    identity_fields: list[str],
    properties: dict[str, Any],
    selectors: dict[str, str],
) -> ExtractionResult:
    html = crawl_result.get("content", "")
    fields = list(properties.keys())
    items = css_extract(html, selectors, fields)

    if not items:
        return ExtractionResult(
            entity_type=entity_type,
            identity_fields={},
            props={},
            confidence=0.0,
            trace_id=str(uuid.uuid4()),
            source_id=crawl_result.get("task_id", ""),
            raw_oss_path=crawl_result.get("oss_path", ""),
        )

    first = items[0]
    props = {k: v for k, v in first.items() if k in properties}
    identity = {k: first[k] for k in identity_fields if k in first}

    return ExtractionResult(
        entity_type=entity_type,
        identity_fields=identity,
        props=props,
        confidence=0.85 if len(props) >= len(identity_fields) else 0.5,
        trace_id=str(uuid.uuid4()),
        source_id=crawl_result.get("task_id", ""),
        raw_oss_path=crawl_result.get("oss_path", ""),
    )


def _extract_json(
    crawl_result: dict[str, Any],
    entity_type: str,
    identity_fields: list[str],
    properties: dict[str, Any],
) -> ExtractionResult:
    content = crawl_result.get("content", "")
    content_type = crawl_result.get("content_type", "")

    props: dict[str, Any] = {}
    identity: dict[str, Any] = {}

    if "json" in content_type:
        import json
        try:
            data = json.loads(content)
            if isinstance(data, dict):
                for key in properties:
                    if key in data:
                        props[key] = data[key]
                for key in identity_fields:
                    if key in data:
                        identity[key] = data[key]
        except json.JSONDecodeError:
            pass

    return ExtractionResult(
        entity_type=entity_type,
        identity_fields=identity,
        props=props,
        confidence=0.8 if props else 0.0,
        trace_id=str(uuid.uuid4()),
        source_id=crawl_result.get("task_id", ""),
        raw_oss_path=crawl_result.get("oss_path", ""),
    )
