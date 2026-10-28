"""Stable identifier helpers shared by source adapters and graph projections."""

from __future__ import annotations

import hashlib


def stable_id(namespace: str, value: str) -> str:
    namespace = str(namespace or "").strip()
    value = str(value or "").strip()
    if not namespace or not value:
        raise ValueError("namespace and value are required")
    digest = hashlib.sha256(value.encode("utf-8")).hexdigest()[:16]
    return f"{namespace}:{digest}"


def business_id(kind: str, raw_id: str) -> str:
    kind = str(kind or "").strip()
    raw_id = str(raw_id or "").strip()
    if not kind or not raw_id:
        raise ValueError("kind and raw_id are required")
    return raw_id if ":" in raw_id else f"{kind}:{raw_id}"


__all__ = ["business_id", "stable_id"]
