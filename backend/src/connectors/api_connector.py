from typing import Any

import httpx

from src.connectors.base import BaseConnector, CrawlResult


class ApiConnector(BaseConnector):
    async def fetch(self, config: dict[str, Any]) -> CrawlResult:
        base_url = config["base_url"]
        headers = config.get("headers", {})
        params = config.get("params", {})

        async with httpx.AsyncClient(timeout=30) as client:
            resp = await client.get(base_url, headers=headers, params=params)
            resp.raise_for_status()

        return CrawlResult(
            content=resp.text,
            content_type=resp.headers.get("content-type", "application/json"),
            url=str(resp.url),
            metadata={"status_code": resp.status_code},
        )
