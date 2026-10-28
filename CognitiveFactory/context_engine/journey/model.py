"""Pre-designed retail Journey templates."""

from __future__ import annotations

from dataclasses import dataclass
import json
from pathlib import Path
from typing import Mapping


@dataclass(frozen=True)
class StepDefinition:
    step_id: str
    name: str
    stage_code: str
    sequence: int
    required: bool = True
    next_steps: tuple[str, ...] = ()


@dataclass(frozen=True)
class StageDefinition:
    stage_code: str
    name: str
    sequence: int
    steps: tuple[StepDefinition, ...]


@dataclass(frozen=True)
class JourneyTemplate:
    journey_type: str
    stages: tuple[StageDefinition, ...]

    @property
    def steps(self) -> tuple[StepDefinition, ...]:
        return tuple(step for stage in self.stages for step in stage.steps)

    def step_map(self) -> dict[str, StepDefinition]:
        return {step.step_id: step for step in self.steps}

    def initial_step(self) -> StepDefinition:
        if not self.steps:
            raise ValueError("JourneyTemplate must contain at least one step")
        return min(self.steps, key=lambda step: (step.sequence, step.step_id))

    @classmethod
    def from_mapping(cls, payload: Mapping) -> "JourneyTemplate":
        stages = []
        for stage in payload.get("stages", ()):
            steps = tuple(
                StepDefinition(
                    step_id=str(step["step_id"]),
                    name=str(step["name"]),
                    stage_code=str(stage["stage_code"]),
                    sequence=int(step["sequence"]),
                    required=bool(step.get("required", True)),
                    next_steps=tuple(str(item) for item in step.get("next_steps", ())),
                )
                for step in stage.get("steps", ())
            )
            stages.append(
                StageDefinition(
                    stage_code=str(stage["stage_code"]),
                    name=str(stage["name"]),
                    sequence=int(stage["sequence"]),
                    steps=steps,
                )
            )
        if not stages:
            raise ValueError("Journey template must contain at least one stage")
        return cls(str(payload["journey_type"]), tuple(stages))

    @classmethod
    def default_retail_purchase(cls, data_dir: str | Path | None = None) -> "JourneyTemplate":
        """Load the governed template from ``runtime/data/ontology``."""

        root = (
            Path(data_dir).resolve()
            if data_dir is not None
            else Path(__file__).resolve().parents[2] / "runtime" / "data"
        )
        industry_path = root / "industries" / "auto_retail" / "ontology" / "journey_templates.json"
        path = industry_path if industry_path.is_file() else root / "ontology" / "journey_templates.json"
        if path.is_file():
            payload = json.loads(path.read_text(encoding="utf-8"))
            for template in payload.get("templates", ()):
                if template.get("journey_type") == "retail_vehicle_purchase":
                    return cls.from_mapping(template)
            raise ValueError("retail_vehicle_purchase template is missing")
        raise FileNotFoundError(f"retail Journey template not found under {root}")


__all__ = ["JourneyTemplate", "StageDefinition", "StepDefinition"]
