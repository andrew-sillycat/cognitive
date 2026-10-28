from typing import Any

from src.connectors.base import BaseConnector, CrawlResult


class PlaywrightConnector(BaseConnector):
    async def fetch(self, config: dict[str, Any]) -> CrawlResult:
        from playwright.async_api import async_playwright

        start_url = config["start_url"]
        wait_selector = config.get("wait_selector", "body")

        async with async_playwright() as p:
            browser = await p.chromium.launch(headless=True)
            page = await browser.new_page()
            await page.goto(start_url, wait_until="networkidle")
            await page.wait_for_selector(wait_selector, timeout=10000)
            content = await page.content()
            await browser.close()

        return CrawlResult(
            content=content,
            content_type="text/html",
            url=start_url,
            metadata={"renderer": "playwright"},
        )
