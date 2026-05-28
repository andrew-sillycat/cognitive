import uuid
from typing import Any

from src.core.ontology.projector import OntologyProjector, ValidatorView
from src.core.types import ExtractionResult
from src.workers.celery_app import celery_app


@celery_app.task(name="harvest.extract", bind=True)
def extract_task(
    self,
    crawl_result: dict[str, Any],
    entity_type: str,
    identity_fields: list[str],
    properties: dict[str, Any],
) -> dict[str, Any]:
    result = extract_structured(crawl_result, entity_type, identity_fields, properties)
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
) -> ExtractionResult:
    """
    Phase 1: rule-based extraction from structured API responses.
    Phase 2 will add LLM schema-guided extraction for HTML content.
    """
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
