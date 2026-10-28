"""Unified industry-neutral ContextEngine service.

This service is the local, deterministic boundary between the migrated
EventRouting primitives and the Sierra-inspired context/orchestration model.
It deliberately stops short of executing external tools: it can ingest facts,
select conditional context, evaluate action proposals through deterministic
guards, and record outcomes for a caller-owned adapter to consume.
"""

from __future__ import annotations

from collections.abc import Mapping
from dataclasses import asdict
from datetime import datetime, timezone
import hashlib
import json
from typing import Any, Iterable, Optional

from ..context.policy import ContextPolicy
from ..context.identity import IdentityLink, IdentityResolver
from ..context.signals import MemoryRecord, Signal, SignalStore
from ..core.contracts import SourceKind
from ..core.errors import SourceAdapterError
from ..decision.contracts import ActionProposal, DecisionRecord, OutcomeRecord
from ..decision.guardrails import GuardrailDecision, GuardrailEngine
from ..governance.audit import AuditTrace
from ..graph.projector import GraphProjector
from ..ingestion.base import SourceProjection
from ..ingestion.business_pull import BusinessPullAdapter
from ..ingestion.cdc import CdcAdapter
from ..ingestion.dialogue import DialogueAdapter
from ..ingestion.manual_card import ManualCardAdapter
from ..ontology.abox import ABoxGraph
from ..packs.contract import IndustryPack
from ..packs.loader import load_industry_pack
from ..reasoning.engine import ReasoningEngine


class ContextEngine:
    """Load one industry pack and expose ingest/analyze operations.

    ``ContextEngine`` owns only process-local state in this phase.  The
    ``checkpoint`` method makes the persistence seam explicit for a future
    queue/worker or database adapter.
    """

    def __init__(
        self,
        pack: IndustryPack,
        *,
        context_policy: Optional[ContextPolicy] = None,
        guardrails: Optional[GuardrailEngine] = None,
    ) -> None:
        self.pack = pack
        self.graph = ABoxGraph(pack.tbox)
        self.projector = GraphProjector(self.graph)
        self.context_policy = context_policy or ContextPolicy()
        self.context_revision = "%s@%s" % (pack.pack_id, pack.revision or "unversioned")
        self.reasoning = (
            ReasoningEngine(
                self.graph,
                pack.journey_template(),
                context_blocks=getattr(pack, "context_blocks", ()),
                context_revision=self.context_revision,
                context_policy=self.context_policy,
            )
            if pack.journey_templates
            else None
        )
        self.guardrails = guardrails or GuardrailEngine.default()
        self.signals = SignalStore()
        self.identities = IdentityResolver()
        self.memories: dict[str, MemoryRecord] = {}
        self.decisions: dict[str, DecisionRecord] = {}
        self.proposals: dict[str, ActionProposal] = {}
        self.outcomes: dict[str, OutcomeRecord] = {}
        self.audit_traces: dict[str, AuditTrace] = {}
        self._ingest_keys: set[str] = set()
        self.adapters = {
            SourceKind.CDC: CdcAdapter(),
            SourceKind.BUSINESS_PULL: BusinessPullAdapter(),
            SourceKind.DIALOGUE: DialogueAdapter(),
            SourceKind.MANUAL_CARD: ManualCardAdapter(),
        }

    @classmethod
    def from_pack(cls, pack_id: str, data_root: str | None = None, **kwargs: Any) -> "ContextEngine":
        return cls(load_industry_pack(pack_id, data_root=data_root), **kwargs)

    @staticmethod
    def _projection_key(projection: SourceProjection) -> str:
        payload = {
            "facts": [fact.to_dict() for fact in projection.facts],
            "relations": [relation.to_dict() for relation in projection.relations],
        }
        encoded = json.dumps(payload, ensure_ascii=False, sort_keys=True, separators=(",", ":"))
        return hashlib.sha256(encoded.encode("utf-8")).hexdigest()

    @staticmethod
    def _mapping_key(record: Mapping[str, Any]) -> str:
        encoded = json.dumps(dict(record), ensure_ascii=False, sort_keys=True, default=str, separators=(",", ":"))
        return hashlib.sha256(encoded.encode("utf-8")).hexdigest()

    def ingest(self, source_record: Mapping[str, Any] | SourceProjection) -> dict[str, Any]:
        if isinstance(source_record, SourceProjection):
            projection = source_record
            record_key = self._projection_key(projection)
        else:
            if not isinstance(source_record, Mapping):
                raise SourceAdapterError("source record must be an object")
            raw_kind = str(source_record.get("source_kind") or "").strip()
            try:
                source_kind = SourceKind(raw_kind)
            except ValueError as exc:
                raise SourceAdapterError("unsupported source_kind: %s" % raw_kind) from exc
            projection = self.adapters[source_kind].adapt(source_record)
            record_key = self._mapping_key(source_record)

        if record_key in self._ingest_keys:
            return {
                "ingest_status": "duplicate",
                "facts": [fact.to_dict() for fact in projection.facts],
                "relations": [relation.to_dict() for relation in projection.relations],
            }

        added_facts: list[dict[str, Any]] = []
        added_relations: list[dict[str, Any]] = []
        for fact in projection.facts:
            existing = self.graph.get_fact(fact.fact_id)
            if existing is not None:
                if existing.to_dict() != fact.to_dict():
                    raise ValueError("conflicting fact id: %s" % fact.fact_id)
                continue
            self.projector.project_fact(fact)
            added_facts.append(fact.to_dict())
        for relation in projection.relations:
            existing = self.graph.get_relation(relation.relation_id)
            if existing is not None:
                if existing.to_dict() != relation.to_dict():
                    raise ValueError("conflicting relation id: %s" % relation.relation_id)
                continue
            self.projector.project_relation(relation)
            added_relations.append(relation.to_dict())
        self._ingest_keys.add(record_key)
        return {
            "ingest_status": "applied",
            "facts": added_facts,
            "relations": added_relations,
        }

    # ------------------------------------------------------------------
    # Memory and signals
    # ------------------------------------------------------------------
    def record_signal(self, signal: Signal) -> dict[str, Any]:
        self.signals.add(signal)
        return signal.to_dict()

    add_signal = record_signal

    def record_memory(self, memory: MemoryRecord) -> dict[str, Any]:
        if not isinstance(memory, MemoryRecord):
            raise TypeError("memory must be a MemoryRecord")
        if memory.memory_id in self.memories:
            if self.memories[memory.memory_id] != memory:
                raise ValueError("conflicting memory id: %s" % memory.memory_id)
        else:
            self.memories[memory.memory_id] = memory
        return memory.to_dict()

    add_memory = record_memory

    def record_identity(self, link: IdentityLink) -> dict[str, Any]:
        self.identities.link(link)
        return link.to_dict()

    add_identity = record_identity

    def resolve_identity(self, external_id: str, source_system: str) -> str | None:
        return self.identities.resolve(external_id, source_system)

    def _journey_subject_ids(self, journey_id: str) -> tuple[str, ...]:
        ids = [journey_id]
        for relation, other_id in self.graph.neighbors(journey_id, relation_types={"HAS_JOURNEY"}):
            if relation.target_id == journey_id:
                ids.append(other_id)
                ids.extend(
                    link.external_id
                    for link in self.identities.for_canonical(other_id)
                )
        return tuple(dict.fromkeys(ids))

    def _signals_for_journey(self, journey_id: str) -> list[dict[str, Any]]:
        rows: list[dict[str, Any]] = []
        for subject_id in self._journey_subject_ids(journey_id):
            rows.extend(signal.to_dict() for signal in self.signals.for_subject(subject_id))
        return rows

    def _memories_for_journey(self, journey_id: str) -> list[dict[str, Any]]:
        subject_ids = set(self._journey_subject_ids(journey_id))
        return [
            memory.to_dict()
            for memory_id, memory in sorted(self.memories.items())
            if memory.subject_id in subject_ids and memory.status != "quarantined"
        ]

    # ------------------------------------------------------------------
    # Context analysis and trace
    # ------------------------------------------------------------------
    def analyze(
        self,
        journey_id: str,
        *,
        event_fact_id: str | None = None,
        target_step_id: str | None = None,
        revisit: bool = False,
        seed_ids: tuple[str, ...] | None = None,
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
        audit: bool = False,
    ) -> dict[str, Any]:
        if self.reasoning is None:
            raise ValueError(
                "this package uses RoutingCase; call its bound domain runtime instead of Journey analyze"
            )
        transition = None
        if event_fact_id is not None or target_step_id is not None:
            if not event_fact_id or not target_step_id:
                raise ValueError("event_fact_id and target_step_id must be provided together")
            transition = self.reasoning.apply_event(
                journey_id,
                event_fact_id,
                target_step_id,
                revisit=revisit,
            )

        if signals is None:
            signals = self._signals_for_journey(journey_id)
        if memory is None:
            memory = self._memories_for_journey(journey_id)
        runtime_map = dict(runtime or {})
        if "authenticated" not in runtime_map:
            journey_fact = self.graph.get_fact(journey_id)
            journey_attrs = dict(journey_fact.attributes or {}) if journey_fact is not None else {}
            supplied_journey = runtime_map.get("journey")
            if isinstance(supplied_journey, Mapping):
                journey_attrs.update(dict(supplied_journey))
            runtime_map["authenticated"] = bool(journey_attrs.get("authenticated", False))
        result = self.reasoning.analyze(
            journey_id,
            seed_ids=seed_ids,
            hops=hops,
            runtime=runtime_map,
            observation=observation,
            state=state or {"current_step": self.reasoning.journey.current_step(journey_id)},
            channel=channel,
            signals=signals,
            memory=memory,
            disclosure_level=disclosure_level,
            token_budget=token_budget,
            progressive_disclosure=progressive_disclosure,
            include_trace=include_trace or explain,
            explain=explain,
        )
        result["transition"] = asdict(transition) if transition is not None else None
        result["pack_id"] = self.pack.pack_id
        result["pack_revision"] = self.pack.revision
        result["context_revision"] = self.context_revision

        if audit or include_trace or explain:
            trace_id = "trace:%s:%d" % (journey_id, len(self.audit_traces) + 1)
            trace = AuditTrace(trace_id, journey_id, self.context_revision)
            trace.record(
                "context_selection",
                {
                    "included_block_ids": result.get("context_selection", {}).get("included_block_ids", []),
                    "omitted": result.get("context_trace", []),
                },
            )
            if transition is not None:
                trace.record("journey_transition", asdict(transition))
            self.audit_traces[trace_id] = trace
            result["audit_trace"] = trace.to_dict()
        return result

    # ------------------------------------------------------------------
    # Decision / action / outcome boundary
    # ------------------------------------------------------------------
    def propose_action(self, proposal: ActionProposal | Mapping[str, Any]) -> ActionProposal:
        item = self.guardrails._coerce_proposal(proposal)
        existing = self.proposals.get(item.id)
        if existing is not None and existing != item:
            raise ValueError("conflicting action proposal id: %s" % item.id)
        self.proposals[item.id] = item
        return item

    def evaluate_action(
        self,
        proposal: ActionProposal | Mapping[str, Any],
        *,
        runtime: Optional[Mapping[str, Any]] = None,
        checked_at: Optional[str] = None,
    ) -> GuardrailDecision:
        item = self.propose_action(proposal)
        decision = self.guardrails.evaluate(item, runtime or {}, checked_at=checked_at)
        return decision

    check_action = evaluate_action

    def record_decision(self, decision: DecisionRecord) -> dict[str, Any]:
        if not isinstance(decision, DecisionRecord):
            raise TypeError("decision must be a DecisionRecord")
        existing = self.decisions.get(decision.id)
        if existing is not None and existing != decision:
            raise ValueError("conflicting decision id: %s" % decision.id)
        self.decisions[decision.id] = decision
        return decision.to_dict()

    def record_outcome(self, outcome: OutcomeRecord) -> dict[str, Any]:
        if not isinstance(outcome, OutcomeRecord):
            raise TypeError("outcome must be an OutcomeRecord")
        if outcome.action_proposal_id and outcome.action_proposal_id not in self.proposals:
            raise ValueError("outcome references unknown action proposal: %s" % outcome.action_proposal_id)
        existing = self.outcomes.get(outcome.id)
        if existing is not None and existing != outcome:
            raise ValueError("conflicting outcome id: %s" % outcome.id)
        self.outcomes[outcome.id] = outcome
        return outcome.to_dict()

    def outcomes_for_journey(self, journey_id: str) -> tuple[dict[str, Any], ...]:
        return tuple(
            self.outcomes[key].to_dict()
            for key in sorted(self.outcomes)
            if self.outcomes[key].journey_id == journey_id
        )

    # ------------------------------------------------------------------
    # Persistence seams
    # ------------------------------------------------------------------
    def checkpoint(self) -> dict[str, Any]:
        return {
            "schema_version": "contextengine-runtime-checkpoint/1.0",
            "pack_id": self.pack.pack_id,
            "pack_revision": self.pack.revision,
            "journey_state": self.reasoning.journey.machine.checkpoint() if self.reasoning is not None else {},
            "signals": self.signals.snapshot(),
            "identities": self.identities.snapshot(),
            "memories": [self.memories[key].to_dict() for key in sorted(self.memories)],
            "decisions": [self.decisions[key].to_dict() for key in sorted(self.decisions)],
            "proposals": [self.proposals[key].to_dict() for key in sorted(self.proposals)],
            "outcomes": [self.outcomes[key].to_dict() for key in sorted(self.outcomes)],
        }

    export_state = checkpoint

    def restore(self, checkpoint: Mapping[str, Any]) -> None:
        """Restore the portable portions of a runtime checkpoint.

        External tool handles and in-flight network calls are intentionally not
        restored; a real execution adapter must reconcile those separately.
        """

        if not isinstance(checkpoint, Mapping):
            raise TypeError("checkpoint must be a mapping")
        if checkpoint.get("pack_id") not in {None, self.pack.pack_id}:
            raise ValueError("checkpoint pack_id does not match this engine")
        journey_state = checkpoint.get("journey_state")
        if journey_state is not None and self.reasoning is not None:
            self.reasoning.journey.machine.restore(dict(journey_state))
        self.signals = SignalStore(
            Signal(
                signal_id=row["id"],
                subject_id=row["subject_id"],
                signal_type=row["signal_type"],
                value=row.get("value"),
                observed_at=row["observed_at"],
                derived_from=tuple(row.get("derived_from") or ()),
                confidence=row.get("confidence", 1.0),
                provenance=row.get("provenance"),
                status=row.get("status", "candidate"),
                metadata=row.get("metadata", {}),
            )
            for row in (checkpoint.get("signals") or ())
        )
        self.memories = {}
        for row in checkpoint.get("memories") or ():
            memory = MemoryRecord(
                memory_id=row["id"],
                subject_id=row["subject_id"],
                content=row.get("content"),
                observed_at=row["observed_at"],
                channel=row.get("channel"),
                confidence=row.get("confidence", 1.0),
                provenance=row.get("provenance"),
                status=row.get("status", "asserted"),
                metadata=row.get("metadata", {}),
            )
            self.memories[memory.memory_id] = memory
        self.identities = IdentityResolver()
        for row in checkpoint.get("identities") or ():
            self.identities.link(
                IdentityLink(
                    canonical_id=row["canonical_id"],
                    external_id=row["external_id"],
                    source_system=row["source_system"],
                    provenance=row.get("provenance", {}),
                    confidence=row.get("confidence", 1.0),
                    status=row.get("status", "asserted"),
                )
            )

    import_state = restore


# ``ContextEngine`` is kept as the compatibility name used by the migrated
# MVP.  New integrations should use ``CognitiveRuntime`` to make the boundary
# explicit: the runtime executes an already-built artifact; the factory owns
# build/test/verify/release.
CognitiveRuntime = ContextEngine

__all__ = ["ContextEngine", "CognitiveRuntime"]
