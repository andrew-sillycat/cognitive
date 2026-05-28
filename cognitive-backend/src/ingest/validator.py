import uuid
from typing import Any

from src.core.ontology.loader import OntologyLoader
from src.core.ontology.projector import OntologyProjector
from src.core.registry.conflict_registry import conflict_registry
from src.core.types import ExtractionResult, ValidatedEntityDelta
from src.workers.celery_app import celery_app


@celery_app.task(name="harvest.validate", bind=True)
def validate_task(self, extraction: dict[str, Any], domain: str = "auto_retail") -> dict[str, Any]:
    result = validate_entity(extraction, domain)
    return {
        "entity_type": result.entity_type,
        "identity_fields": result.identity_fields,
        "props": result.props,
        "confidence": result.confidence,
        "trace_id": result.trace_id,
        "source_id": result.source_id,
        "raw_oss_path": result.raw_oss_path,
        "validation_passed": result.validation_passed,
        "validation_errors": result.validation_errors,
    }


def validate_entity(extraction: dict[str, Any], domain: str = "auto_retail") -> ValidatedEntityDelta:
    loader = OntologyLoader()
    ontology = loader.load(domain)
    projector = OntologyProjector(ontology)
    view = projector.validator_view(extraction["entity_type"])

    errors: list[str] = []

    for field in view.required_fields:
        if field not in extraction["props"] and field not in extraction["identity_fields"]:
            errors.append(f"Missing required field: {field}")

    for field, rules in view.validation_rules.items():
        value = extraction["props"].get(field) or extraction["identity_fields"].get(field)
        if value is None:
            continue
        if "min" in rules:
            try:
                if float(value) < rules["min"]:
                    errors.append(f"{field}: value {value} below min {rules['min']}")
            except (TypeError, ValueError):
                errors.append(f"{field}: cannot compare value '{value}' with min {rules['min']}")
        if "max" in rules:
            try:
                if float(value) > rules["max"]:
                    errors.append(f"{field}: value {value} above max {rules['max']}")
            except (TypeError, ValueError):
                errors.append(f"{field}: cannot compare value '{value}' with max {rules['max']}")

    return ValidatedEntityDelta(
        entity_type=extraction["entity_type"],
        identity_fields=extraction["identity_fields"],
        props=extraction["props"],
        confidence=extraction["confidence"],
        trace_id=extraction.get("trace_id", str(uuid.uuid4())),
        source_id=extraction.get("source_id", ""),
        raw_oss_path=extraction.get("raw_oss_path", ""),
        validation_passed=len(errors) == 0,
        validation_errors=errors,
    )
