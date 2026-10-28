"""Static validation for industry Journey templates."""

from __future__ import annotations

from .model import JourneyTemplate


def validate_template(template: JourneyTemplate) -> list[str]:
    issues: list[str] = []
    steps = template.step_map()
    if not template.stages:
        issues.append("template_has_no_stages")
    for step in template.steps:
        for target in step.next_steps:
            if target not in steps:
                issues.append(f"unknown_next_step:{step.step_id}:{target}")
    if len(steps) != len(template.steps):
        issues.append("duplicate_step_id")
    return issues


__all__ = ["validate_template"]
