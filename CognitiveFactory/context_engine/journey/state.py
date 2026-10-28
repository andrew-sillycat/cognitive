"""Deterministic Journey step transition checks."""

from __future__ import annotations

from dataclasses import dataclass

from .model import JourneyTemplate


@dataclass(frozen=True)
class TransitionResult:
    accepted: bool
    journey_id: str
    event_fact_id: str
    from_step: str | None
    to_step: str
    reason: str


class JourneyStateMachine:
    def __init__(self, template: JourneyTemplate) -> None:
        self.template = template
        self._current_steps: dict[str, str] = {}
        self._history: dict[str, list[dict[str, str]]] = {}

    def current_step(self, journey_id: str) -> str:
        journey_id = str(journey_id or "").strip()
        if not journey_id:
            raise ValueError("journey_id must not be blank")
        return self._current_steps.get(journey_id, self.template.initial_step().step_id)

    def apply(
        self,
        journey_id: str,
        event_fact_id: str,
        target_step_id: str,
        *,
        revisit: bool = False,
    ) -> TransitionResult:
        journey_id = str(journey_id or "").strip()
        event_fact_id = str(event_fact_id or "").strip()
        target_step_id = str(target_step_id or "").strip()
        if not journey_id or not event_fact_id or not target_step_id:
            raise ValueError("journey_id, event_fact_id and target_step_id are required")
        step_map = self.template.step_map()
        current = self.current_step(journey_id)
        if target_step_id not in step_map:
            return TransitionResult(
                False, journey_id, event_fact_id, current, target_step_id, "not_allowed:unknown_step"
            )
        if target_step_id == current:
            reason = "repeat"
            accepted = True
        elif revisit or target_step_id in step_map[current].next_steps:
            reason = "revisit" if revisit else "advanced"
            accepted = True
        else:
            return TransitionResult(
                False, journey_id, event_fact_id, current, target_step_id, "not_allowed:transition"
            )
        self._current_steps[journey_id] = target_step_id
        self._history.setdefault(journey_id, []).append(
            {"event_fact_id": event_fact_id, "from_step": current, "to_step": target_step_id, "reason": reason}
        )
        return TransitionResult(True, journey_id, event_fact_id, current, target_step_id, reason)

    def history(self, journey_id: str) -> tuple[dict[str, str], ...]:
        return tuple(self._history.get(str(journey_id or "").strip(), ()))

    def checkpoint(self) -> dict[str, object]:
        """Export deterministic state for a long-running Journey instance.

        The migration MVP keeps state in process memory.  A checkpoint makes
        that boundary explicit and lets a queue/worker adapter persist and
        restore it later; it does not claim to provide a durable store by
        itself.
        """

        return {
            "schema_version": "contextengine-journey-checkpoint/1.0",
            "current_steps": dict(self._current_steps),
            "history": {
                journey_id: [dict(row) for row in rows]
                for journey_id, rows in self._history.items()
            },
        }

    export_state = checkpoint

    def restore(self, checkpoint: dict[str, object]) -> None:
        if not isinstance(checkpoint, dict):
            raise TypeError("checkpoint must be a mapping")
        current_steps = checkpoint.get("current_steps", {})
        history = checkpoint.get("history", {})
        if not isinstance(current_steps, dict) or not isinstance(history, dict):
            raise ValueError("checkpoint current_steps/history must be mappings")
        step_map = self.template.step_map()
        normalized_steps: dict[str, str] = {}
        for journey_id, step_id in current_steps.items():
            jid = str(journey_id or "").strip()
            sid = str(step_id or "").strip()
            if not jid or sid not in step_map:
                raise ValueError("checkpoint contains an unknown journey or step")
            normalized_steps[jid] = sid
        normalized_history: dict[str, list[dict[str, str]]] = {}
        for journey_id, rows in history.items():
            jid = str(journey_id or "").strip()
            if not jid or not isinstance(rows, list):
                raise ValueError("checkpoint history is invalid")
            copied: list[dict[str, str]] = []
            for row in rows:
                if not isinstance(row, dict):
                    raise ValueError("checkpoint history row is invalid")
                copied.append({str(key): str(value) for key, value in row.items()})
            normalized_history[jid] = copied
        self._current_steps = normalized_steps
        self._history = normalized_history

    import_state = restore


__all__ = ["JourneyStateMachine", "TransitionResult"]
