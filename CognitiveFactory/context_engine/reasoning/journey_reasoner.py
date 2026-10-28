"""Journey-specific reasoning composed from the generic state machine."""

from __future__ import annotations

from ..journey.model import JourneyTemplate
from ..journey.state import JourneyStateMachine, TransitionResult


class JourneyReasoner:
    def __init__(self, template: JourneyTemplate) -> None:
        self.machine = JourneyStateMachine(template)

    def apply_event(
        self,
        journey_id: str,
        event_fact_id: str,
        target_step_id: str,
        *,
        revisit: bool = False,
    ) -> TransitionResult:
        return self.machine.apply(
            journey_id,
            event_fact_id,
            target_step_id,
            revisit=revisit,
        )

    def current_step(self, journey_id: str) -> str:
        return self.machine.current_step(journey_id)


__all__ = ["JourneyReasoner"]
