import hashlib
import uuid
from typing import Any

from src.connectors.api_connector import ApiConnector
from src.connectors.base import BaseConnector, CrawlResult
from src.connectors.playwright_connector import PlaywrightConnector
from src.core.types import TaskStatus
from src.workers.celery_app import celery_app

CONNECTOR_MAP: dict[str, type[BaseConnector]] = {
    "api": ApiConnector,
    "web": PlaywrightConnector,
}


def _content_hash(content: str) -> str:
    return hashlib.sha256(content.encode()).hexdigest()


@celery_app.task(name="harvest.crawl", bind=True)
def crawl_task(self, task_id: str, source_config: dict[str, Any]) -> dict[str, Any]:
    import asyncio

    return asyncio.run(_crawl(task_id, source_config))


async def _crawl(task_id: str, source_config: dict[str, Any]) -> dict[str, Any]:
    source_type = source_config["type"]
    connector_cls = CONNECTOR_MAP.get(source_type)
    if not connector_cls:
        raise ValueError(f"Unknown source type: {source_type}")

    connector = connector_cls()
    result: CrawlResult = await connector.fetch(source_config.get("config", {}))

    content_hash = _content_hash(result.content)
    oss_path = f"raw/{task_id}/{content_hash[:8]}.{_ext(result.content_type)}"

    return {
        "task_id": task_id,
        "content": result.content,
        "content_type": result.content_type,
        "content_hash": content_hash,
        "oss_path": oss_path,
        "url": result.url,
        "metadata": result.metadata,
    }


def _ext(content_type: str) -> str:
    if "html" in content_type:
        return "html"
    if "json" in content_type:
        return "json"
    return "raw"
