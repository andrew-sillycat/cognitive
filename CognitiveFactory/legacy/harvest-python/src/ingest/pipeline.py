import asyncio
import hashlib
import json
import uuid
from datetime import datetime, timezone
from typing import Any

from src.connectors.api_connector import ApiConnector
from src.connectors.base import BaseConnector, ConnectorRegistry, connector_registry
from src.connectors.playwright_connector import PlaywrightConnector
from src.connectors.web_static_connector import WebStaticConnector
from src.core.ontology.loader import OntologyLoader
from src.core.ontology.schema import ConnectorProfileDef, SiteDef
from src.ingest.css_extractor import css_extract
from src.ingest.extractor import extract_structured
from src.ingest.indexer import index_entity
from src.ingest.validator import validate_entity

connector_registry.register("web-static", WebStaticConnector)
connector_registry.register("api", ApiConnector)
connector_registry.register("dynamic", PlaywrightConnector)


def run_pipeline(profile_id: str, domain: str = "auto_retail") -> list[dict[str, Any]]:
    loader = OntologyLoader()
    profiles = loader.load_connector_profiles(domain)
    ontology = loader.load(domain)

    profile = next((p for p in profiles if p.id == profile_id), None)
    if not profile:
        raise ValueError(f"ConnectorProfile '{profile_id}' not found")

    entity_type_name = profile.output_schema.entity_type
    if entity_type_name not in ontology.entity_types:
        raise ValueError(f"EntityType '{entity_type_name}' not in ontology")

    entity_def = ontology.entity_types[entity_type_name]
    results: list[dict[str, Any]] = []

    for site in profile.sites:
        site_results = _run_site(profile, site, entity_def, entity_type_name, domain)
        results.extend(site_results)

    return results


def _run_site(
    profile: ConnectorProfileDef,
    site: SiteDef,
    entity_def: Any,
    entity_type_name: str,
    domain: str,
) -> list[dict[str, Any]]:
    # ① Select + ② Fetch
    crawl_result = asyncio.run(_fetch(profile.connector_type, site))

    # ③ Extract
    fields = profile.output_schema.fields
    properties = {f: {} for f in fields}
    identity_fields = entity_def.identity_fields

    extraction_method = profile.extraction.method
    selectors = site.selectors if extraction_method == "css_extract" else None

    extraction = extract_structured(
        {
            "content": crawl_result.content,
            "content_type": crawl_result.content_type,
            "task_id": f"{profile.id}/{site.id}/{uuid.uuid4().hex[:8]}",
            "oss_path": f"raw/{profile.id}/{site.id}/{datetime.now(timezone.utc).strftime('%Y-%m-%d')}.html",
        },
        entity_type=entity_type_name,
        identity_fields=identity_fields,
        properties=properties,
        extraction_method=extraction_method,
        selectors=selectors,
    )

    # ④ Validate
    validated = validate_entity(
        {
            "entity_type": extraction.entity_type,
            "identity_fields": extraction.identity_fields,
            "props": extraction.props,
            "confidence": extraction.confidence,
            "trace_id": extraction.trace_id,
            "source_id": extraction.source_id,
            "raw_oss_path": extraction.raw_oss_path,
        },
        domain=domain,
    )

    # ⑤ Vectorize — 判断是否需要向量化（当前阶段：仅标记，不实际调用）
    # PropertyDef.storage = ragflow 的字段才需要向量化
    # VehicleRecall 全部是结构化字段，不需要向量化

    # ⑥ Index + ⑦ Provenance
    indexed = index_entity(validated, conflict_strategy=entity_def.conflict_strategy)
    indexed["profile_id"] = profile.id
    indexed["site_id"] = site.id
    indexed["quality_state"] = _determine_quality(profile, extraction.confidence, indexed)

    return [indexed]


async def _fetch(connector_type: str, site: SiteDef) -> Any:
    connector_cls = connector_registry.get(connector_type)
    connector = connector_cls()
    config = {
        "base_url": site.base_url,
        "list_path": site.list_path,
        "start_url": f"{site.base_url.rstrip('/')}/{site.list_path.lstrip('/')}",
    }
    return await connector.fetch(config)


def _determine_quality(profile: ConnectorProfileDef, confidence: float, indexed: dict) -> str:
    if indexed.get("status") == "rejected":
        return "rejected"
    trust = profile.quality.trust_level
    min_conf = profile.quality.min_confidence
    if trust == "official" and confidence >= min_conf:
        return "verified"
    if trust == "official" and confidence >= 0.7:
        return "verified"
    return "unverified"
