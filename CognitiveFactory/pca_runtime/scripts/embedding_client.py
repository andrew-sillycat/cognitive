#!/usr/bin/env python3
"""OpenAI-compatible embedding client used by the disposable runtime index."""

from __future__ import annotations

import json
import os
import time
import urllib.error
import urllib.request
from pathlib import Path
from typing import Any

from model_client import DEFAULT_ENV_PATH, load_env, resolve_secret


class EmbeddingError(RuntimeError):
    """Embedding configuration or request failure without secret disclosure."""


def resolve_embedding_settings(
    config: dict[str, Any],
    *,
    env_path: Path | None = None,
) -> dict[str, Any]:
    """Resolve a provider-neutral OpenAI-compatible embedding endpoint."""
    load_env(env_path or DEFAULT_ENV_PATH)
    base_url_env = str(config.get("base_url_env") or "EMBEDDING_BASE_URL")
    api_key_env = str(config.get("api_key_env") or "EMBEDDING_API_KEY")
    model_env = str(config.get("model_env") or "EMBEDDING_MODEL")
    base_url = str(os.getenv(base_url_env) or config.get("base_url") or "").rstrip("/")
    api_key = resolve_secret(str(os.getenv(api_key_env) or ""))
    model = str(os.getenv(model_env) or config.get("model") or "").strip()
    if not base_url:
        raise EmbeddingError(f"缺少 {base_url_env}")
    if not api_key:
        raise EmbeddingError(f"缺少 {api_key_env}")
    if not model:
        raise EmbeddingError(f"缺少 {model_env} 或 vector.model")
    return {
        "base_url": base_url,
        "api_key": api_key,
        "model": model,
        "dimensions": int(config.get("dimensions") or 0),
        "request_dimensions": bool(config.get("request_dimensions")),
    }


class OpenAIEmbeddingClient:
    """Small `/embeddings` client with deterministic ordering and retries."""

    def __init__(
        self,
        config: dict[str, Any],
        *,
        env_path: Path | None = None,
        timeout: float = 120.0,
    ) -> None:
        self.settings = resolve_embedding_settings(config, env_path=env_path)
        self.timeout = timeout
        self.usage = {"calls": 0, "input_tokens": 0}

    @property
    def model(self) -> str:
        return str(self.settings["model"])

    def embed(self, texts: list[str]) -> list[list[float]]:
        if not texts:
            return []
        body: dict[str, Any] = {
            "model": self.model,
            "input": texts,
            "encoding_format": "float",
        }
        if self.settings["request_dimensions"] and self.settings["dimensions"]:
            body["dimensions"] = self.settings["dimensions"]
        request = urllib.request.Request(
            f"{self.settings['base_url']}/embeddings",
            data=json.dumps(body, ensure_ascii=False).encode("utf-8"),
            method="POST",
            headers={
                "Authorization": f"Bearer {self.settings['api_key']}",
                "Content-Type": "application/json",
                "Accept": "application/json",
            },
        )
        error: Exception | None = None
        for attempt in range(2):
            try:
                with urllib.request.urlopen(request, timeout=self.timeout) as response:
                    payload = json.loads(
                        response.read().decode("utf-8", errors="replace")
                    )
                rows = sorted(payload.get("data") or [], key=lambda row: int(row.get("index") or 0))
                vectors = [row.get("embedding") or [] for row in rows]
                if len(vectors) != len(texts) or any(not vector for vector in vectors):
                    raise EmbeddingError("embedding 响应数量或向量内容不完整")
                dimensions = {len(vector) for vector in vectors}
                if len(dimensions) != 1:
                    raise EmbeddingError("embedding 响应维度不一致")
                expected = int(self.settings["dimensions"] or 0)
                actual = dimensions.pop()
                if expected and actual != expected:
                    raise EmbeddingError(
                        f"embedding 维度不匹配: expected={expected}, actual={actual}"
                    )
                usage = payload.get("usage") or {}
                self.usage["calls"] += 1
                self.usage["input_tokens"] += int(
                    usage.get("prompt_tokens") or usage.get("total_tokens") or 0
                )
                return [[float(value) for value in vector] for vector in vectors]
            except urllib.error.HTTPError as exc:
                detail = exc.read().decode("utf-8", errors="replace")[:300]
                error = EmbeddingError(f"embedding HTTP {exc.code}: {detail}")
                if exc.code not in {408, 429, 500, 502, 503, 504}:
                    break
            except (OSError, ValueError, json.JSONDecodeError, EmbeddingError) as exc:
                error = exc
            if attempt == 0:
                time.sleep(1.0)
        if isinstance(error, EmbeddingError):
            raise error
        raise EmbeddingError(f"embedding 调用失败: {type(error).__name__}: {error}")
