"""Deterministic action gates for the context-to-outcome loop.

Sierra describes a defence-in-depth model in which model/supervisor judgment
is complemented by non-model guards.  This module implements only the latter
as a small, storage-neutral adapter.  It never executes a tool and never
mutates the graph; it returns auditable :class:`GuardrailResult` records for a
caller-owned gateway to enforce.
"""

from __future__ import annotations

from dataclasses import dataclass, field
from datetime import datetime, timezone
from typing import Any, Iterable, Mapping, Optional, Sequence

from ..context.conditions import Condition, ConditionResult
from .contracts import ActionProposal, Approval, GuardrailResult


def _text(value: Any, name: str, *, required: bool = True) -> str:
    text = str(value or "").strip()
    if required and not text:
        raise ValueError("%s must not be blank" % name)
    return text


@dataclass(frozen=True)
class Guardrail:
    """A declarative deterministic rule applied before an action is executed.

    ``condition`` describes when the rule applies.  ``effect`` is one of
    ``allow``, ``deny`` or ``require_approval``.  An empty ``action_types``
    tuple makes the rule apply to every proposal that satisfies its condition.
    """

    guardrail_id: str
    name: str
    effect: str = "deny"
    action_types: Sequence[str] = field(default_factory=tuple)
    condition: Condition = field(default_factory=Condition)
    description: str = ""
    revision: str = ""
    priority: int = 0
    status: str = "active"

    def __post_init__(self) -> None:
        object.__setattr__(self, "guardrail_id", _text(self.guardrail_id, "guardrail_id"))
        object.__setattr__(self, "name", _text(self.name, "name"))
        effect = _text(self.effect, "effect").lower()
        if effect not in {"allow", "deny", "require_approval"}:
            raise ValueError("unsupported guardrail effect: %s" % effect)
        object.__setattr__(self, "effect", effect)
        object.__setattr__(
            self,
            "action_types",
            tuple(_text(item, "action_type") for item in (self.action_types or ())),
        )
        condition = self.condition
        if isinstance(condition, Mapping):
            condition = Condition.from_dict(condition)
        if not isinstance(condition, Condition):
            raise TypeError("condition must be a Condition or mapping")
        object.__setattr__(self, "condition", condition)
        object.__setattr__(self, "description", str(self.description or "").strip())
        object.__setattr__(self, "revision", str(self.revision or "").strip())
        object.__setattr__(self, "priority", int(self.priority))
        status = _text(self.status, "status").lower()
        if status not in {"active", "draft", "deprecated"}:
            raise ValueError("unsupported guardrail status: %s" % status)
        object.__setattr__(self, "status", status)

    @classmethod
    def from_mapping(cls, payload: Mapping[str, Any]) -> "Guardrail":
        if not isinstance(payload, Mapping):
            raise TypeError("guardrail payload must be a mapping")
        return cls(
            guardrail_id=payload.get("id", payload.get("guardrail_id")),
            name=payload.get("name", payload.get("guardrail_id", "guardrail")),
            effect=payload.get("effect", "deny"),
            action_types=payload.get("action_types", payload.get("actions", ())),
            condition=payload.get("condition", {}),
            description=payload.get("description", ""),
            revision=payload.get("revision", payload.get("version", "")),
            priority=payload.get("priority", 0),
            status=payload.get("status", "active"),
        )

    def applies(self, proposal: ActionProposal, context: Mapping[str, Any]) -> ConditionResult:
        if self.status != "active":
            return ConditionResult(False, operator="status", reason="status_filtered")
        if self.action_types and proposal.action_type not in self.action_types:
            return ConditionResult(False, operator="action_type", reason="action_type_mismatch")
        return self.condition.evaluate(context)

    def to_dict(self) -> dict[str, Any]:
        return {
            "kind": "guardrail",
            "id": self.guardrail_id,
            "name": self.name,
            "effect": self.effect,
            "action_types": list(self.action_types),
            "condition": self.condition.to_dict(),
            "description": self.description,
            "revision": self.revision,
            "priority": self.priority,
            "status": self.status,
        }


@dataclass(frozen=True)
class GuardrailDecision:
    """Aggregate result returned by :class:`GuardrailEngine`."""

    allowed: bool
    requires_approval: bool
    results: tuple[GuardrailResult, ...]
    trace: tuple[dict[str, Any], ...] = ()

    def to_dict(self) -> dict[str, Any]:
        return {
            "allowed": self.allowed,
            "requires_approval": self.requires_approval,
            "results": [item.to_dict() for item in self.results],
            "trace": [dict(item) for item in self.trace],
        }


class GuardrailEngine:
    """Evaluate proposals without granting them execution authority.

    The two baseline guards are intentionally explicit and configurable:

    * mutating actions need an idempotency key;
    * actions that can change account state are unavailable until the runtime
      context says ``authenticated`` is true.

    Domain-specific policies should be supplied as :class:`Guardrail` objects,
    rather than hidden in model prompts.
    """

    _MUTATING_MARKERS = (
        "create", "update", "delete", "submit", "schedule", "refund",
        "modify", "cancel", "send", "book", "assign", "change",
    )
    _READ_MARKERS = ("get", "lookup", "list", "search", "read", "fetch", "check")

    def __init__(self, guardrails: Iterable[Guardrail] = (), *, require_authentication: bool = True) -> None:
        self.guardrails = tuple(sorted(guardrails, key=lambda item: (-item.priority, item.guardrail_id)))
        self.require_authentication = bool(require_authentication)

    @classmethod
    def default(cls) -> "GuardrailEngine":
        return cls(
            (
                Guardrail(
                    "authenticated_before_mutation",
                    "身份核验前不可改变业务状态",
                    effect="deny",
                    condition=Condition(path="authenticated", equals=False),
                    # The condition is deliberately the unsafe state: when it
                    # matches, the deny effect is applied.  The same check is
                    # also emitted by the baseline gate so callers can use
                    # ``GuardrailEngine()`` or ``GuardrailEngine.default()``
                    # without changing the audit vocabulary.
                    action_types=(),
                    priority=100,
                ),
            )
        )

    @classmethod
    def _coerce_proposal(cls, proposal: ActionProposal | Mapping[str, Any]) -> ActionProposal:
        if isinstance(proposal, ActionProposal):
            return proposal
        if not isinstance(proposal, Mapping):
            raise TypeError("proposal must be an ActionProposal or mapping")
        return ActionProposal(
            id=proposal.get("id", proposal.get("proposal_id")),
            journey_id=proposal.get("journey_id"),
            subject_id=proposal.get("subject_id", proposal.get("subject")),
            action_type=proposal.get("action_type", proposal.get("action")),
            target_object=proposal.get("target_object", proposal.get("target")),
            parameters=proposal.get("parameters", {}),
            reason=proposal.get("reason", ""),
            evidence=proposal.get("evidence", ()),
            context_revision=proposal.get("context_revision", ""),
            idempotency_key=proposal.get("idempotency_key", ""),
            approval=proposal.get("approval"),
            expected_outcome=proposal.get("expected_outcome"),
            actor_identity=proposal.get("actor_identity"),
            status=proposal.get("status", "proposed"),
            guardrail_ids=proposal.get("guardrail_ids", ()),
            metadata=proposal.get("metadata", {}),
        )

    @classmethod
    def _is_mutating(cls, action_type: str) -> bool:
        name = action_type.lower()
        if any(marker in name for marker in cls._READ_MARKERS) and not any(
            marker in name for marker in cls._MUTATING_MARKERS
        ):
            return False
        return any(marker in name for marker in cls._MUTATING_MARKERS)

    @staticmethod
    def _approval_is_granted(value: Any) -> bool:
        if isinstance(value, Approval):
            return value.status.lower() in {"approved", "granted"}
        if isinstance(value, Mapping):
            return str(value.get("status") or "").lower() in {"approved", "granted"}
        return str(value or "").lower() in {"approved", "granted"}

    def evaluate(
        self,
        proposal: ActionProposal | Mapping[str, Any],
        context: Optional[Mapping[str, Any]] = None,
        *,
        checked_at: Optional[str] = None,
    ) -> GuardrailDecision:
        item = self._coerce_proposal(proposal)
        runtime = dict(context or {})
        checked = checked_at or datetime.now(timezone.utc).isoformat()
        results: list[GuardrailResult] = []
        trace: list[dict[str, Any]] = []
        denied = False
        requires_approval = False

        def add_result(guardrail_id: str, passed: bool, reason: str, evidence: Sequence[Any] = ()) -> None:
            nonlocal denied
            result = GuardrailResult(
                id="guardrail-result:%s:%s" % (item.id, guardrail_id),
                journey_id=item.journey_id,
                subject_id=item.subject_id,
                guardrail_id=guardrail_id,
                passed=passed,
                reason=reason,
                evidence=evidence or item.evidence,
                context_revision=item.context_revision,
                approval=item.approval,
                checked_at=checked,
                idempotency_key=item.idempotency_key or None,
            )
            results.append(result)
            if not passed:
                denied = True

        # Absolute deterministic checks run before user-configured policy.
        mutating = self._is_mutating(item.action_type)
        if mutating:
            passed = bool(item.idempotency_key)
            add_result(
                "idempotency_required",
                passed,
                "idempotency_key_present" if passed else "idempotency_key_missing",
            )
            trace.append({"guardrail_id": "idempotency_required", "verdict": "pass" if passed else "deny"})
            if self.require_authentication:
                authenticated = bool(runtime.get("authenticated"))
                add_result(
                    "authenticated_before_mutation",
                    authenticated,
                    "authenticated" if authenticated else "authentication_required",
                )
                trace.append({"guardrail_id": "authenticated_before_mutation", "verdict": "pass" if authenticated else "deny"})

        for guardrail in self.guardrails:
            verdict = guardrail.applies(item, runtime)
            if not verdict.matched:
                trace.append({
                    "guardrail_id": guardrail.guardrail_id,
                    "verdict": "not_applicable",
                    "reason": verdict.reason,
                    "condition": verdict.to_dict(),
                })
                continue
            if guardrail.effect == "allow":
                passed = True
                reason = "explicit_allow"
            elif guardrail.effect == "require_approval":
                passed = self._approval_is_granted(item.approval)
                requires_approval = not passed
                reason = "approval_granted" if passed else "approval_required"
            else:
                passed = False
                reason = "explicit_deny"
            add_result(guardrail.guardrail_id, passed, reason)
            trace.append({
                "guardrail_id": guardrail.guardrail_id,
                "verdict": "pass" if passed else "deny",
                "reason": reason,
                "condition": verdict.to_dict(),
            })

        # A missing approval is a distinct state from a hard deny.  The caller
        # may route it to a human while still keeping ``allowed`` false.
        allowed = not denied and not requires_approval
        return GuardrailDecision(allowed, requires_approval, tuple(results), tuple(trace))

    check = evaluate


__all__ = ["Guardrail", "GuardrailDecision", "GuardrailEngine"]
