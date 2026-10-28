"""Small stdlib-only HTTP client for the CognitiveFactory authoring API."""

from __future__ import annotations

import json
import os
from typing import Any, Mapping
from urllib.error import HTTPError, URLError
from urllib.parse import quote
from urllib.request import Request, urlopen


class FactoryAPIError(RuntimeError):
    """Raised when the authoring API returns an error or cannot be reached."""


class FactoryAuthoringClient:
    def __init__(self, base_url: str | None = None, *, token: str | None = None, timeout: float = 30.0) -> None:
        self.base_url = (base_url or os.getenv("COGNITIVE_FACTORY_URL") or "http://127.0.0.1:9902").rstrip("/")
        self.token = token or os.getenv("COGNITIVE_FACTORY_TOKEN", "")
        self.timeout = timeout

    def request(self, path: str, *, method: str = "GET", body: Mapping[str, Any] | None = None) -> Any:
        payload = None if body is None else json.dumps(dict(body), ensure_ascii=False).encode("utf-8")
        headers = {"Accept": "application/json"}
        if payload is not None:
            headers["Content-Type"] = "application/json"
        if self.token:
            headers["Authorization"] = "Bearer " + self.token
        request = Request(self.base_url + path, data=payload, method=method, headers=headers)
        try:
            with urlopen(request, timeout=self.timeout) as response:  # noqa: S310 - configured local Factory endpoint
                raw = response.read()
        except HTTPError as exc:
            detail = exc.read().decode("utf-8", errors="replace")[:2000]
            raise FactoryAPIError(f"CognitiveFactory API {exc.code}: {detail}") from exc
        except URLError as exc:
            raise FactoryAPIError(f"CognitiveFactory API unavailable: {exc.reason}") from exc
        if not raw:
            return None
        try:
            return json.loads(raw.decode("utf-8"))
        except json.JSONDecodeError as exc:
            raise FactoryAPIError("CognitiveFactory API returned invalid JSON") from exc

    def workspace_context(self, workspace_id: str) -> dict[str, Any]:
        wid = quote(workspace_id, safe="")
        draft = self.request(f"/api/workspace/{wid}/cognition?target_kind=solution&target_id=draft")
        sources = self.request(f"/api/workspace/{wid}/sources")
        evidence = self.request(f"/api/workspace/{wid}/evidence")
        turns = self.request(f"/api/workspace/{wid}/copilot")
        return {"workspace_id": workspace_id, "draft": draft, "sources": sources, "evidence": evidence, "copilot_turns": turns}

    def copilot(self, workspace_id: str, payload: Mapping[str, Any]) -> Any:
        return self.request(f"/api/workspace/{quote(workspace_id, safe='')}/copilot", method="POST", body=payload)

    def candidates(self, workspace_id: str, payload: Mapping[str, Any]) -> Any:
        return self.request(f"/api/workspace/{quote(workspace_id, safe='')}/candidates", method="POST", body=payload)

    def save_draft(self, workspace_id: str, draft: Mapping[str, Any]) -> Any:
        return self.request(
            f"/api/workspace/{quote(workspace_id, safe='')}/cognition",
            method="PUT",
            body={"target_kind": "solution", "target_id": "draft", "key": "primitive_draft", "value": json.dumps(dict(draft), ensure_ascii=False)},
        )

    def validate(self, workspace_id: str, payload: Mapping[str, Any]) -> Any:
        return self.request(f"/api/workspace/{quote(workspace_id, safe='')}/validate", method="POST", body=payload)

    def commit_checkpoint(self, workspace_id: str, payload: Mapping[str, Any]) -> Any:
        return self.request(f"/api/workspace/{quote(workspace_id, safe='')}/commits", method="POST", body=payload)


__all__ = ["FactoryAPIError", "FactoryAuthoringClient"]
