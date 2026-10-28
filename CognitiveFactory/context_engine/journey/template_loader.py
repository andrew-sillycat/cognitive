"""Generic Journey template loader facade."""

from __future__ import annotations

from pathlib import Path

from .model import JourneyTemplate


class JourneyTemplateLoader:
    def __init__(self, data_dir: str | Path | None = None) -> None:
        self.data_dir = data_dir

    def load(self, journey_type: str = "retail_vehicle_purchase") -> JourneyTemplate:
        template = JourneyTemplate.default_retail_purchase(self.data_dir)
        if template.journey_type != journey_type:
            raise KeyError(f"journey template not found: {journey_type}")
        return template


__all__ = ["JourneyTemplateLoader"]
