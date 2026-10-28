"""Small orchestration wrapper around the ContextEngine service."""

from __future__ import annotations

from collections.abc import Iterable, Mapping
from typing import Any

from .service import ContextEngine


class RuntimePipeline:
    def __init__(self, engine: ContextEngine) -> None:
        self.engine = engine

    def ingest_many(self, records: Iterable[Mapping[str, Any]]) -> list[dict[str, Any]]:
        return [self.engine.ingest(record) for record in records]

    def run(
        self,
        records: Iterable[Mapping[str, Any]],
        journey_id: str,
        **analyze_kwargs: Any,
    ) -> dict[str, Any]:
        ingested = self.ingest_many(records)
        analysis = self.engine.analyze(journey_id, **analyze_kwargs)
        return {"ingested": ingested, "analysis": analysis}


__all__ = ["RuntimePipeline"]
