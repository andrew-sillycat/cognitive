from typing import Any

import httpx

from src.connectors.base import BaseConnector, CrawlResult


class WebStaticConnector(BaseConnector):
    async def fetch(self, config: dict[str, Any]) -> CrawlResult:
        base_url = config["base_url"]
        list_path = config.get("list_path", "")
        headers = config.get("headers", {"User-Agent": "DintalHarvest/1.0"})
        rate_limit = config.get("rate_limit", {})
        url = f"{base_url.rstrip('/')}/{list_path.lstrip('/')}" if list_path else base_url

        async with httpx.AsyncClient(timeout=30, follow_redirects=True) as client:
            resp = await client.get(url, headers=headers)
            resp.raise_for_status()

        return CrawlResult(
            content=resp.text,
            content_type=resp.headers.get("content-type", "text/html"),
            url=str(resp.url),
            metadata={"status_code": resp.status_code},
        )
