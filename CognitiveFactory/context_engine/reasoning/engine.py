"""Generic reasoning facade used by runtime services."""

from __future__ import annotations

from typing import Any, Iterable, Mapping, Optional

from ..context.assembler import ContextAssembler
from ..context.blocks import ContextBlock
from ..context.policy import ContextPolicy
from ..graph.subgraph import query_subgraph
from ..journey.model import JourneyTemplate
from ..ontology.abox import ABoxGraph
from .journey_reasoner import JourneyReasoner


class ReasoningEngine:
    def __init__(
        self,
        graph: ABoxGraph,
        journey_template: JourneyTemplate,
        *,
        context_blocks: Iterable[ContextBlock | Mapping[str, Any]] = (),
        context_revision: str = "",
        context_policy: Optional[ContextPolicy] = None,
    ) -> None:
        self.graph = graph
        self.journey = JourneyReasoner(journey_template)
        self.context = ContextAssembler(
            graph,
            policy=context_policy,
            blocks=context_blocks,
            context_revision=context_revision,
        )

    def apply_event(self, journey_id: str, event_fact_id: str, target_step_id: str, *, revisit: bool = False):
        return self.journey.apply_event(
            journey_id,
            event_fact_id,
            target_step_id,
            revisit=revisit,
        )

    def analyze(
        self,
        journey_id: str,
        *,
        seed_ids: Iterable[str] | None = None,
        hops: int = 2,
        runtime: Optional[Mapping[str, Any]] = None,
        observation: Optional[Mapping[str, Any]] = None,
        state: Any = None,
        channel: Optional[str] = None,
        signals: Any = None,
        memory: Any = None,
        disclosure_level: Optional[int] = None,
        token_budget: Optional[int] = None,
        progressive_disclosure: Optional[bool] = None,
        include_trace: bool = False,
        explain: bool = False,
    ) -> dict:
        seeds = tuple(seed_ids or (journey_id,))
        context_result = self.context.assemble(
            journey_id,
            runtime=runtime,
            observation=observation,
            state=state,
            channel=channel,
            signals=signals,
            memory=memory,
            disclosure_level=disclosure_level,
            token_budget=token_budget,
            progressive_disclosure=progressive_disclosure,
            include_trace=include_trace or explain,
            explain=explain,
        )
        if include_trace or explain:
            context_bundle = context_result["contexts"]
        else:
            context_bundle = context_result
        result = {
            "current_step": self.journey.current_step(journey_id),
            "subgraph": query_subgraph(self.graph, seeds, hops=hops),
            "context": context_bundle,
        }
        if include_trace or explain:
            result["context_trace"] = context_result["trace"]
            result["context_selection"] = context_result["selection"]
            result["context_runtime"] = context_result["runtime"]
            result["context_revision"] = context_result["context_revision"]
        return result


__all__ = ["ReasoningEngine"]
