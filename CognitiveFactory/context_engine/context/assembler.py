"""Condition-aware assembly of the eight semantic context roles.

The initial EventRouting migration exposed an eight-key dictionary, but it
treated every connected resource as equally relevant.  Sierra's public model
adds a more useful runtime boundary: each context unit is a composable block
with a condition, and only the blocks relevant *now* are disclosed.  This
module keeps the original ``assemble(journey_id) -> dict`` contract while
offering ``include_trace=True``/``assemble_with_trace`` for the richer,
auditable result.
"""

from __future__ import annotations

from collections.abc import Iterable, Mapping
from typing import Any, Optional

from ..ontology.abox import ABoxGraph
from .blocks import ContextBlock, ProgressiveDisclosure
from .conditions import ConditionResult
from .policy import ContextPolicy


CONTEXT_KEYS = (
    "journey",
    "tool",
    "rule_policy",
    "workflow",
    "knowledge",
    "memory",
    "glossary",
    "response",
)

_CONTEXT_ALIASES = {
    "journey": "journey",
    "tool": "tool",
    "rule": "rule_policy",
    "policy": "rule_policy",
    "rule_policy": "rule_policy",
    "rule/policy": "rule_policy",
    "workflow": "workflow",
    "knowledge": "knowledge",
    "memory": "memory",
    "glossary": "glossary",
    "response": "response",
    "response_phrasing": "response",
    "response phrase": "response",
}

_INACTIVE_STATUSES = frozenset(
    {"draft", "candidate", "deprecated", "inactive", "disabled", "quarantined"}
)


def _as_dict(value: Any) -> dict[str, Any]:
    if isinstance(value, Mapping):
        return dict(value)
    if hasattr(value, "to_dict") and callable(value.to_dict):
        rendered = value.to_dict()
        return dict(rendered) if isinstance(rendered, Mapping) else {}
    return {}


def _resource_block(resource: Any) -> ContextBlock:
    """Convert a legacy ``ContextResource`` fact into a ContextBlock."""

    attrs = dict(resource.attributes or {})
    context_type = attrs.get("context_type", attrs.get("type", "knowledge"))
    condition = attrs.get("condition", attrs.get("when"))
    scope = attrs.get("scope") or {}
    disclosure = attrs.get("disclosure", attrs.get("progressive_disclosure"))
    if disclosure is None and attrs.get("disclosure_level") is not None:
        disclosure = ProgressiveDisclosure(level=attrs.get("disclosure_level"))
    version = attrs.get("version") or getattr(resource.provenance, "version", None) or "1"
    return ContextBlock(
        block_id=resource.fact_id,
        context_type=str(context_type),
        content=attrs.get("content", attrs),
        condition=condition,
        scope=scope,
        provenance=resource.provenance,
        version=version,
        priority=attrs.get("priority", 0),
        disclosure=disclosure,
        metadata={
            "fact": resource.to_dict(),
            "source_class": resource.class_id,
        },
        # ``approved`` is a valid published status for legacy resources; the
        # block implementation only filters explicitly inactive values.
        status=str(attrs.get("status") or resource.status or "active"),
    )


def _scope_matches(scope: Mapping[str, Any], runtime: Mapping[str, Any]) -> bool:
    """Evaluate simple exact-match scopes without executable expressions."""

    if not scope:
        return True
    missing = object()
    for key, expected in scope.items():
        actual: Any = runtime.get(key, missing)
        if actual is missing and isinstance(runtime.get("journey"), Mapping):
            actual = runtime["journey"].get(key, missing)
        if actual is missing and isinstance(runtime.get("customer"), Mapping):
            actual = runtime["customer"].get(key, missing)
        if actual is missing:
            continue
        if isinstance(expected, (list, tuple, set, frozenset)):
            if actual not in expected:
                return False
        elif actual != expected:
            return False
    return True


class ContextAssembler:
    """Assemble only relevant blocks around one Journey.

    ``blocks`` is an optional pack-level registry.  Graph-attached
    ``ContextResource`` facts remain supported for backwards compatibility and
    are converted to blocks at assembly time.  The registry is intentionally
    immutable from the assembler's perspective so a release can be replayed
    with the same inputs.
    """

    def __init__(
        self,
        graph: ABoxGraph,
        policy: ContextPolicy | None = None,
        blocks: Iterable[ContextBlock | Mapping[str, Any]] = (),
        *,
        context_revision: str = "",
    ) -> None:
        self.graph = graph
        self.policy = policy or ContextPolicy()
        normalized: list[ContextBlock] = []
        for block in blocks:
            if isinstance(block, ContextBlock):
                normalized.append(block)
            elif isinstance(block, Mapping):
                normalized.append(ContextBlock.from_dict(block))
            else:
                raise TypeError("blocks must contain ContextBlock objects or mappings")
        self.blocks = tuple(normalized)
        self.context_revision = str(context_revision or "")

    def _runtime_context(
        self,
        journey: Any,
        *,
        runtime: Optional[Mapping[str, Any]],
        observation: Optional[Mapping[str, Any]],
        state: Any,
        channel: Optional[str],
        signals: Any,
        memory: Any,
    ) -> dict[str, Any]:
        context = dict(runtime or {})
        journey_attrs = dict(journey.attributes or {})
        supplied_journey = context.get("journey")
        if isinstance(supplied_journey, Mapping):
            merged_journey = dict(journey_attrs)
            merged_journey.update(dict(supplied_journey))
        else:
            merged_journey = journey_attrs
        merged_journey.setdefault("id", journey.fact_id)
        merged_journey.setdefault("fact_id", journey.fact_id)
        merged_journey.setdefault("class_id", journey.class_id)
        context["journey"] = merged_journey

        if state is not None:
            if isinstance(state, Mapping):
                existing = dict(context.get("state") or {})
                existing.update(dict(state))
                context["state"] = existing
            else:
                context["state"] = {"current_step": str(state)}
        else:
            context.setdefault("state", {})
        if isinstance(context.get("state"), Mapping):
            state_map = dict(context["state"])
            if "current_step" not in state_map and merged_journey.get("current_step"):
                state_map["current_step"] = merged_journey["current_step"]
            context["state"] = state_map

        if observation is not None:
            existing_observation = dict(context.get("observation") or {})
            existing_observation.update(dict(observation))
            context["observation"] = existing_observation
        else:
            context.setdefault("observation", {})
        if channel is not None:
            context["channel"] = channel
        if signals is not None:
            context["signals"] = _as_context_values(signals)
        if memory is not None:
            context["memory"] = _as_context_values(memory)

        # Convenient aliases keep simple JSON conditions readable while the
        # canonical nested paths remain available.
        if "current_step" not in context and isinstance(context.get("state"), Mapping):
            if context["state"].get("current_step") is not None:
                context["current_step"] = context["state"]["current_step"]
        for key in ("authenticated", "customer_id", "status", "journey_type"):
            if key not in context and key in merged_journey:
                context[key] = merged_journey[key]

        # Conditions may intentionally refer to a customer or a small set of
        # related facts.  Populate those views without exposing the full graph
        # to the model/context payload.
        customer = self._related_customer(journey.fact_id)
        if customer is not None and "customer" not in context:
            customer_attrs = dict(customer.attributes or {})
            customer_attrs.setdefault("id", customer.fact_id)
            context["customer"] = customer_attrs
        return context

    def _related_customer(self, journey_id: str) -> Any:
        for relation, other_id in self.graph.neighbors(journey_id, relation_types={"HAS_JOURNEY"}):
            if relation.target_id == journey_id:
                candidate = self.graph.get_fact(other_id)
                if candidate is not None and candidate.class_id == "Customer":
                    return candidate
        return None

    def _connected_resources(self, journey_id: str) -> tuple[Any, ...]:
        resources: dict[str, Any] = {}
        for relation, other_id in self.graph.neighbors(journey_id):
            resource_id: str | None = None
            if relation.relation_type == "SUPPLIES_CONTEXT" and relation.source_id == journey_id:
                resource_id = relation.target_id
            elif relation.relation_type == "ABOUT_JOURNEY" and relation.target_id == journey_id:
                resource_id = relation.source_id
            if resource_id is None:
                continue
            resource = self.graph.get_fact(resource_id)
            if resource is not None and resource.class_id == "ContextResource":
                resources[resource.fact_id] = resource
        return tuple(resources[key] for key in sorted(resources))

    @staticmethod
    def _legacy_item(block: ContextBlock) -> dict[str, Any]:
        """Render a selected block while retaining the old Fact shape."""

        fact = block.metadata.get("fact") if isinstance(block.metadata, Mapping) else None
        if isinstance(fact, Mapping):
            item = dict(fact)
            # Keep the original attributes exactly as callers of the MVP
            # expect, while exposing the new runtime selection metadata.
            item["context_block"] = block.to_dict()
            return item
        return block.to_dict()

    def _base_bundle(self, journey: Any) -> dict[str, list[dict[str, Any]]]:
        bundle = {key: [] for key in CONTEXT_KEYS}
        bundle["journey"].append(journey.to_dict())
        return bundle

    def assemble_with_trace(
        self,
        journey_id: str,
        *,
        runtime: Optional[Mapping[str, Any]] = None,
        observation: Optional[Mapping[str, Any]] = None,
        state: Any = None,
        channel: Optional[str] = None,
        signals: Any = None,
        memory: Any = None,
        disclosure_level: Optional[int] = None,
        token_budget: Optional[int] = None,
        progressive_disclosure: Optional[bool] = None,
    ) -> dict[str, Any]:
        journey = self.graph.get_fact(journey_id)
        if journey is None or journey.class_id != "Journey":
            raise ValueError("Journey fact not found: %s" % journey_id)

        runtime_context = self._runtime_context(
            journey,
            runtime=runtime,
            observation=observation,
            state=state,
            channel=channel,
            signals=signals,
            memory=memory,
        )
        level = disclosure_level
        if level is None:
            level = self.policy.disclosure_level
        progressive = self.policy.progressive_disclosure if progressive_disclosure is None else bool(progressive_disclosure)
        budget = token_budget if token_budget is not None else self.policy.token_budget
        if budget is not None:
            budget = int(budget)
            if budget <= 0:
                raise ValueError("token_budget must be positive when provided")

        # Journey itself is a stable base context.  Pack blocks and graph
        # resources are deduplicated by ID; graph resources win because they
        # carry source evidence for this specific Journey.
        block_by_id: dict[str, ContextBlock] = {}
        for block in self.blocks:
            block_by_id[block.block_id] = block
        for resource in self._connected_resources(journey_id):
            block_by_id[resource.fact_id] = _resource_block(resource)

        candidates: list[tuple[ContextBlock, ConditionResult, int]] = []
        trace: list[dict[str, Any]] = []
        for block_id in sorted(block_by_id):
            block = block_by_id[block_id]
            condition_result = block.condition_result(runtime_context)
            base_trace: dict[str, Any] = {
                "block_id": block.block_id,
                "context_type": _CONTEXT_ALIASES.get(block.context_type, block.context_type),
                "priority": block.priority,
                "version": block.version,
                "condition": condition_result.to_dict(),
            }
            if block.status in _INACTIVE_STATUSES and not (
                block.status == "candidate" and self.policy.include_candidates
            ):
                base_trace.update({"status": "omitted", "reason": "status_filtered"})
                trace.append(base_trace)
                continue
            if not _scope_matches(block.scope, runtime_context):
                base_trace.update({"status": "omitted", "reason": "scope_filtered"})
                trace.append(base_trace)
                continue
            if not condition_result.matched:
                base_trace.update({"status": "omitted", "reason": "condition_not_met"})
                trace.append(base_trace)
                continue
            if progressive and block.disclosure is not None and not block.disclosure.allows(
                runtime_context, level=level
            ):
                base_trace.update({"status": "omitted", "reason": "progressive_disclosure"})
                trace.append(base_trace)
                continue
            render_level = level
            if not progressive and block.disclosure is not None:
                render_level = max(level or 0, block.disclosure.level)
            rendered = block.render(runtime_context, disclosure_level=render_level)
            estimated = self.policy.estimate_tokens(rendered)
            base_trace["estimated_tokens"] = estimated
            candidates.append((block, condition_result, estimated))

        # Stable ordering is the release/replay contract: high-priority blocks
        # first, then lexical ID.  ``journey`` is already in the base bundle;
        # a duplicate Journey block is retained only in the trace.
        candidates.sort(key=lambda row: (-row[0].priority, row[0].block_id))
        bundle = self._base_bundle(journey)
        counts = {key: 0 for key in CONTEXT_KEYS}
        used_tokens = self.policy.estimate_tokens(journey.to_dict())
        included_ids: list[str] = []
        for block, condition_result, estimated in candidates:
            key = _CONTEXT_ALIASES.get(block.context_type, block.context_type)
            if key not in bundle:
                trace.append({
                    "block_id": block.block_id,
                    "context_type": key,
                    "status": "omitted",
                    "reason": "unknown_context_type",
                    "condition": condition_result.to_dict(),
                })
                continue
            # A Journey block is represented by the canonical Fact above.  It
            # still receives an inclusion trace so consumers can account for
            # all eight business roles uniformly.
            if key == "journey":
                trace.append({
                    "block_id": block.block_id,
                    "context_type": key,
                    "status": "omitted",
                    "reason": "canonical_journey_fact",
                    "condition": condition_result.to_dict(),
                })
                continue
            if counts[key] >= int(self.policy.max_items_per_type):
                trace.append({
                    "block_id": block.block_id,
                    "context_type": key,
                    "status": "omitted",
                    "reason": "item_limit",
                    "condition": condition_result.to_dict(),
                    "estimated_tokens": estimated,
                })
                continue
            if budget is not None and used_tokens + estimated > budget:
                trace.append({
                    "block_id": block.block_id,
                    "context_type": key,
                    "status": "omitted",
                    "reason": "budget_exceeded",
                    "condition": condition_result.to_dict(),
                    "estimated_tokens": estimated,
                })
                continue
            bundle[key].append(self._legacy_item(block))
            counts[key] += 1
            used_tokens += estimated
            included_ids.append(block.block_id)
            trace.append({
                "block_id": block.block_id,
                "context_type": key,
                "status": "included",
                "reason": "condition_matched",
                "condition": condition_result.to_dict(),
                "estimated_tokens": estimated,
            })

        # Preserve the original policy's quarantine filtering and per-type
        # limit for callers that pass custom policy subclasses.
        bundle = self.policy.apply(bundle)
        trace.sort(key=lambda row: (str(row.get("block_id", "")), str(row.get("status", "")), str(row.get("reason", ""))))
        return {
            "contexts": bundle,
            "trace": trace,
            "selection": {
                "included_block_ids": included_ids,
                "used_tokens": used_tokens,
                "token_budget": budget,
                "progressive_disclosure": progressive,
                "disclosure_level": level,
            },
            "runtime": runtime_context,
            "context_revision": self.context_revision,
        }

    def assemble(
        self,
        journey_id: str,
        *,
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
    ) -> dict[str, Any]:
        result = self.assemble_with_trace(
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
        )
        if include_trace or explain:
            return result
        return result["contexts"]


def _as_context_values(value: Any) -> Any:
    if isinstance(value, Mapping):
        return {str(key): _as_context_values(item) for key, item in value.items()}
    if isinstance(value, (list, tuple, set, frozenset)):
        return [_as_context_values(item) for item in value]
    if hasattr(value, "to_dict") and callable(value.to_dict):
        return _as_context_values(value.to_dict())
    return value


__all__ = ["CONTEXT_KEYS", "ContextAssembler"]
