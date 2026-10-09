from typing import Any

from bs4 import BeautifulSoup


def css_extract(html: str, selectors: dict[str, str], fields: list[str]) -> list[dict[str, Any]]:
    soup = BeautifulSoup(html, "html.parser")
    list_selector = selectors.get("list_item", "tr")
    rows = soup.select(list_selector)

    results: list[dict[str, Any]] = []
    for row in rows:
        item: dict[str, Any] = {}
        for field in fields:
            sel = selectors.get(field)
            if not sel:
                continue
            el = row.select_one(sel)
            if el:
                item[field] = el.get_text(strip=True)
        if item:
            results.append(item)
    return results
