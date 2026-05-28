import hashlib
import json
import uuid
from datetime import datetime
from typing import Any

from src.core.registry.conflict_registry import conflict_registry
from src.core.types import ValidatedEntityDelta
from src.workers.celery_app import celery_app


@celery_app.task(name="harvest.index", bind=True)
def index_task(self, validated: dict[str, Any], conflict_strategy: str = "latest_wins") -> dict[str, Any]:
    delta = ValidatedEntityDelta(**validated)
    return index_entity(delta, conflict_strategy)


def index_entity(delta: ValidatedEntityDelta, conflict_strategy: str = "latest_wins") -> dict[str, Any]:
    if not delta.validation_passed:
        return {"status": "rejected", "errors": delta.validation_errors}

    entity_id = _compute_entity_id(delta.entity_type, delta.identity_fields)
    content_hash = _compute_content_hash(delta.props)

    provenance = {
        "origin": {
            "source_id": delta.source_id,
            "raw_oss_path": delta.raw_oss_path,
            "acquired_at": datetime.utcnow().isoformat(),
        },
        "derivation": {
            "pipeline": "ingest_v1",
            "confidence": delta.confidence,
            "trace_id": delta.trace_id,
        },
    }

    return {
        "status": "indexed",
        "entity_id": entity_id,
        "entity_type": delta.entity_type,
        "content_hash": content_hash,
        "identity_fields": delta.identity_fields,
        "props": delta.props,
        "provenance": provenance,
        "conflict_strategy": conflict_strategy,
    }


def _compute_entity_id(entity_type: str, identity_fields: dict[str, Any]) -> str:
    key = f"{entity_type}:{json.dumps(identity_fields, sort_keys=True)}"
    return hashlib.md5(key.encode()).hexdigest()


def _compute_content_hash(props: dict[str, Any]) -> str:
    return hashlib.sha256(json.dumps(props, sort_keys=True).encode()).hexdigest()
