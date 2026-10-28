"""JSON-safe contracts for the context-to-action outcome loop.

These records are intentionally small and domain-neutral.  A model may
propose an action or a decision, but the records retain enough context,
evidence, approval and idempotency metadata for a deterministic gateway (or a
human reviewer) to make the final execution decision.  The module has no
runtime or third-party dependencies and is compatible with Python 3.9.
"""

from __future__ import annotations

from dataclasses import dataclass, field, fields, is_dataclass
from datetime import date, datetime, time
from enum import Enum
import json
from typing import Any, Mapping, Optional, Sequence, Tuple


SCHEMA_VERSION = "contextengine-decision-contracts/1.0"


def _required(value: Any, field_name: str) -> str:
    """Normalize an identifier-like value and reject blank values."""

    normalized = str(value or "").strip()
    if not normalized:
        raise ValueError("%s must not be blank" % field_name)
    return normalized


def _optional_text(value: Any) -> Optional[str]:
    if value is None:
        return None
    normalized = str(value).strip()
    return normalized or None


def _json_safe(value: Any) -> Any:
    """Return a detached value that ``json.dumps`` can serialize.

    Evidence and metadata often arrive as mappings containing tuples,
    datetimes, enums or nested dataclasses.  Normalizing them at the contract
    boundary prevents a caller's later mutation from changing an audit record
    and keeps ``to_dict`` deterministic.  Unknown scalar objects are rendered
    as strings rather than leaking a non-serializable object into a receipt.
    """

    if value is None or isinstance(value, (str, int, float, bool)):
        return value
    if isinstance(value, (datetime, date, time)):
        return value.isoformat()
    if isinstance(value, Enum):
        return _json_safe(value.value)
    if hasattr(value, "to_dict") and callable(value.to_dict):
        return _json_safe(value.to_dict())
    if is_dataclass(value):
        return {
            item.name: _json_safe(getattr(value, item.name))
            for item in fields(value)
        }
    if isinstance(value, Mapping):
        # JSON object keys are strings in the wire contract.  Converting here
        # also makes integer/enum keys deterministic and safe.
        return {str(key): _json_safe(nested) for key, nested in value.items()}
    if isinstance(value, (list, tuple)):
        return [_json_safe(item) for item in value]
    if isinstance(value, (set, frozenset)):
        return [_json_safe(item) for item in sorted(value, key=lambda item: str(item))]
    return str(value)


def _evidence(value: Any) -> Tuple[Any, ...]:
    """Normalize evidence to an immutable tuple of JSON-safe entries."""

    if value is None:
        return ()
    if isinstance(value, (str, bytes)):
        # A single quote/URI is one evidence item, not an iterable of chars.
        return (_json_safe(value.decode("utf-8", "replace") if isinstance(value, bytes) else value),)
    if isinstance(value, Mapping):
        return (_json_safe(value),)
    try:
        return tuple(_json_safe(item) for item in value)
    except TypeError:
        return (_json_safe(value),)


def _mapping(value: Optional[Mapping[str, Any]]) -> Mapping[str, Any]:
    if value is None:
        return {}
    if not isinstance(value, Mapping):
        raise TypeError("mapping fields must be mappings")
    # _json_safe recursively detaches nested structures; expose a plain dict
    # so callers cannot mutate the original mapping through the record.
    normalized = _json_safe(value)
    if not isinstance(normalized, dict):  # defensive; Mapping above implies it
        raise TypeError("mapping fields must be mappings")
    return normalized


@dataclass(frozen=True)
class Approval:
    """Approval metadata carried by an action, decision or guardrail.

    ``status`` is intentionally an open string (for example ``required``,
    ``approved``, ``rejected`` or ``not_required``) so a consuming gateway can
    introduce domain-specific review states without changing this contract.
    """

    required: bool = False
    status: str = "not_required"
    approved_by: Optional[str] = None
    approved_at: Optional[str] = None
    reason: Optional[str] = None
    reference: Optional[str] = None

    def __post_init__(self) -> None:
        object.__setattr__(self, "required", bool(self.required))
        object.__setattr__(self, "status", _required(self.status, "approval.status"))
        object.__setattr__(self, "approved_by", _optional_text(self.approved_by))
        object.__setattr__(self, "approved_at", _optional_text(self.approved_at))
        object.__setattr__(self, "reason", _optional_text(self.reason))
        object.__setattr__(self, "reference", _optional_text(self.reference))

    def to_dict(self) -> dict:
        return {
            "required": self.required,
            "status": self.status,
            "approved_by": self.approved_by,
            "approved_at": self.approved_at,
            "reason": self.reason,
            "reference": self.reference,
        }


def _approval(value: Any) -> Any:
    """Normalize approval while accepting a compact string or mapping.

    Keeping a mapping wire shape makes the contracts compatible with existing
    policy engines.  ``Approval`` is accepted as a convenience for typed
    callers; ``None`` remains ``None`` when a record has no approval decision.
    """

    if value is None:
        return None
    if isinstance(value, Approval):
        return value.to_dict()
    if isinstance(value, Mapping):
        return _mapping(value)
    return {"status": _required(value, "approval")}


@dataclass(frozen=True)
class ActionProposal:
    """A model- or rule-generated request to change an external system."""

    id: str
    journey_id: str
    subject_id: str
    action_type: str
    parameters: Mapping[str, Any] = field(default_factory=dict)
    reason: str = ""
    evidence: Sequence[Any] = field(default_factory=tuple)
    context_revision: str = ""
    idempotency_key: str = ""
    approval: Any = None
    expected_outcome: Any = None
    actor_identity: Optional[str] = None
    status: str = "proposed"
    proposed_at: Optional[str] = None
    guardrail_ids: Sequence[str] = field(default_factory=tuple)
    metadata: Mapping[str, Any] = field(default_factory=dict)
    # The object changed by the proposal is distinct from the Journey
    # subject (for example, subject=customer:001, target=order:7788).  It is
    # optional so existing Journey-level proposals remain valid.
    target_object: Any = None

    def __post_init__(self) -> None:
        for name in ("id", "journey_id", "subject_id", "action_type"):
            object.__setattr__(self, name, _required(getattr(self, name), name))
        object.__setattr__(self, "parameters", _mapping(self.parameters))
        object.__setattr__(self, "reason", str(self.reason or "").strip())
        object.__setattr__(self, "evidence", _evidence(self.evidence))
        object.__setattr__(self, "context_revision", str(self.context_revision or "").strip())
        object.__setattr__(self, "idempotency_key", str(self.idempotency_key or "").strip())
        object.__setattr__(self, "approval", _approval(self.approval))
        object.__setattr__(self, "expected_outcome", _json_safe(self.expected_outcome))
        object.__setattr__(self, "actor_identity", _optional_text(self.actor_identity))
        object.__setattr__(self, "status", _required(self.status, "status"))
        object.__setattr__(self, "proposed_at", _optional_text(self.proposed_at))
        object.__setattr__(self, "guardrail_ids", tuple(_required(item, "guardrail_id") for item in (self.guardrail_ids or ())))
        object.__setattr__(self, "metadata", _mapping(self.metadata))
        object.__setattr__(self, "target_object", _json_safe(self.target_object))

    @property
    def proposal_id(self) -> str:
        """Compatibility alias for integrations that call this a proposal ID."""

        return self.id

    @property
    def action(self) -> str:
        return self.action_type

    @property
    def subject(self) -> str:
        return self.subject_id

    @property
    def target(self) -> Any:
        """Short alias used by action gateways for ``target_object``."""

        return self.target_object

    @classmethod
    def from_mapping(cls, payload: Mapping[str, Any]) -> "ActionProposal":
        """Build a proposal from a wire mapping, accepting common aliases.

        The generated dataclass constructor keeps a stable positional
        signature.  JSON adapters can use this factory to accept
        ``proposal_id``/``subject``/``action`` aliases without changing that
        signature.
        """

        if not isinstance(payload, Mapping):
            raise TypeError("action proposal payload must be a mapping")
        return cls(
            id=payload.get("id", payload.get("proposal_id")),
            journey_id=payload.get("journey_id"),
            subject_id=payload.get("subject_id", payload.get("subject")),
            action_type=payload.get("action_type", payload.get("action")),
            parameters=payload.get("parameters", {}),
            reason=payload.get("reason", ""),
            evidence=payload.get("evidence", ()),
            context_revision=payload.get("context_revision", ""),
            idempotency_key=payload.get("idempotency_key", ""),
            approval=payload.get("approval"),
            expected_outcome=payload.get("expected_outcome"),
            actor_identity=payload.get("actor_identity"),
            status=payload.get("status", "proposed"),
            proposed_at=payload.get("proposed_at"),
            guardrail_ids=payload.get("guardrail_ids", ()),
            metadata=payload.get("metadata", {}),
            target_object=payload.get("target_object", payload.get("target")),
        )

    @classmethod
    def from_json(cls, value: str) -> "ActionProposal":
        payload = json.loads(value)
        return cls.from_mapping(payload)

    def to_dict(self) -> dict:
        return {
            "schema_version": SCHEMA_VERSION,
            "kind": "action_proposal",
            "id": self.id,
            "journey_id": self.journey_id,
            "subject_id": self.subject_id,
            "action_type": self.action_type,
            "parameters": _json_safe(self.parameters),
            "reason": self.reason,
            "evidence": _json_safe(self.evidence),
            "context_revision": self.context_revision,
            "idempotency_key": self.idempotency_key,
            "approval": _json_safe(self.approval),
            "expected_outcome": _json_safe(self.expected_outcome),
            "actor_identity": self.actor_identity,
            "status": self.status,
            "proposed_at": self.proposed_at,
            "guardrail_ids": list(self.guardrail_ids),
            "metadata": _json_safe(self.metadata),
            "target_object": _json_safe(self.target_object),
        }

    def to_json(self, **kwargs: Any) -> str:
        options = {"ensure_ascii": False, "sort_keys": True}
        options.update(kwargs)
        return json.dumps(self.to_dict(), **options)


@dataclass(frozen=True)
class DecisionRecord:
    """An auditable decision made for a journey subject."""

    id: str
    journey_id: str
    subject_id: str
    decision: str
    reason: str = ""
    evidence: Sequence[Any] = field(default_factory=tuple)
    context_revision: str = ""
    approval: Any = None
    status: str = "recorded"
    decision_method: Optional[str] = None
    action_proposal_id: Optional[str] = None
    guardrail_result_ids: Sequence[str] = field(default_factory=tuple)
    decided_by: Optional[str] = None
    decided_at: Optional[str] = None
    metadata: Mapping[str, Any] = field(default_factory=dict)

    def __post_init__(self) -> None:
        for name in ("id", "journey_id", "subject_id", "decision"):
            object.__setattr__(self, name, _required(getattr(self, name), name))
        object.__setattr__(self, "reason", str(self.reason or "").strip())
        object.__setattr__(self, "evidence", _evidence(self.evidence))
        object.__setattr__(self, "context_revision", str(self.context_revision or "").strip())
        object.__setattr__(self, "approval", _approval(self.approval))
        object.__setattr__(self, "status", _required(self.status, "status"))
        object.__setattr__(self, "decision_method", _optional_text(self.decision_method))
        object.__setattr__(self, "action_proposal_id", _optional_text(self.action_proposal_id))
        object.__setattr__(self, "guardrail_result_ids", tuple(_required(item, "guardrail_result_id") for item in (self.guardrail_result_ids or ())))
        object.__setattr__(self, "decided_by", _optional_text(self.decided_by))
        object.__setattr__(self, "decided_at", _optional_text(self.decided_at))
        object.__setattr__(self, "metadata", _mapping(self.metadata))

    @property
    def decision_type(self) -> str:
        return self.decision

    @property
    def subject(self) -> str:
        return self.subject_id

    def to_dict(self) -> dict:
        return {
            "schema_version": SCHEMA_VERSION,
            "kind": "decision_record",
            "id": self.id,
            "journey_id": self.journey_id,
            "subject_id": self.subject_id,
            "decision": self.decision,
            "reason": self.reason,
            "evidence": _json_safe(self.evidence),
            "context_revision": self.context_revision,
            "approval": _json_safe(self.approval),
            "status": self.status,
            "decision_method": self.decision_method,
            "action_proposal_id": self.action_proposal_id,
            "guardrail_result_ids": list(self.guardrail_result_ids),
            "decided_by": self.decided_by,
            "decided_at": self.decided_at,
            "metadata": _json_safe(self.metadata),
        }

    def to_json(self, **kwargs: Any) -> str:
        options = {"ensure_ascii": False, "sort_keys": True}
        options.update(kwargs)
        return json.dumps(self.to_dict(), **options)


@dataclass(frozen=True)
class OutcomeRecord:
    """A verified (or explicitly pending/failed) external outcome."""

    id: str
    journey_id: str
    subject_id: str
    outcome_type: str
    status: str
    reason: str = ""
    evidence: Sequence[Any] = field(default_factory=tuple)
    context_revision: str = ""
    action_proposal_id: Optional[str] = None
    external_reference: Optional[str] = None
    observed_at: Optional[str] = None
    compensation_status: Optional[str] = None
    metadata: Mapping[str, Any] = field(default_factory=dict)

    def __post_init__(self) -> None:
        for name in ("id", "journey_id", "subject_id", "outcome_type", "status"):
            object.__setattr__(self, name, _required(getattr(self, name), name))
        object.__setattr__(self, "reason", str(self.reason or "").strip())
        object.__setattr__(self, "evidence", _evidence(self.evidence))
        object.__setattr__(self, "context_revision", str(self.context_revision or "").strip())
        object.__setattr__(self, "action_proposal_id", _optional_text(self.action_proposal_id))
        object.__setattr__(self, "external_reference", _optional_text(self.external_reference))
        object.__setattr__(self, "observed_at", _optional_text(self.observed_at))
        object.__setattr__(self, "compensation_status", _optional_text(self.compensation_status))
        object.__setattr__(self, "metadata", _mapping(self.metadata))

    @property
    def outcome(self) -> str:
        return self.outcome_type

    @property
    def subject(self) -> str:
        return self.subject_id

    def to_dict(self) -> dict:
        return {
            "schema_version": SCHEMA_VERSION,
            "kind": "outcome_record",
            "id": self.id,
            "journey_id": self.journey_id,
            "subject_id": self.subject_id,
            "outcome_type": self.outcome_type,
            "status": self.status,
            "reason": self.reason,
            "evidence": _json_safe(self.evidence),
            "context_revision": self.context_revision,
            "action_proposal_id": self.action_proposal_id,
            "external_reference": self.external_reference,
            "observed_at": self.observed_at,
            "compensation_status": self.compensation_status,
            "metadata": _json_safe(self.metadata),
        }

    def to_json(self, **kwargs: Any) -> str:
        options = {"ensure_ascii": False, "sort_keys": True}
        options.update(kwargs)
        return json.dumps(self.to_dict(), **options)


@dataclass(frozen=True)
class GuardrailResult:
    """The deterministic result of checking one policy/guardrail."""

    id: str
    journey_id: str
    subject_id: str
    guardrail_id: str
    passed: bool
    reason: str = ""
    evidence: Sequence[Any] = field(default_factory=tuple)
    context_revision: str = ""
    approval: Any = None
    policy_revision: Optional[str] = None
    checked_at: Optional[str] = None
    idempotency_key: Optional[str] = None
    metadata: Mapping[str, Any] = field(default_factory=dict)

    def __post_init__(self) -> None:
        for name in ("id", "journey_id", "subject_id", "guardrail_id"):
            object.__setattr__(self, name, _required(getattr(self, name), name))
        if not isinstance(self.passed, bool):
            raise TypeError("passed must be a bool")
        object.__setattr__(self, "reason", str(self.reason or "").strip())
        object.__setattr__(self, "evidence", _evidence(self.evidence))
        object.__setattr__(self, "context_revision", str(self.context_revision or "").strip())
        object.__setattr__(self, "approval", _approval(self.approval))
        object.__setattr__(self, "policy_revision", _optional_text(self.policy_revision))
        object.__setattr__(self, "checked_at", _optional_text(self.checked_at))
        object.__setattr__(self, "idempotency_key", _optional_text(self.idempotency_key))
        object.__setattr__(self, "metadata", _mapping(self.metadata))

    @property
    def allowed(self) -> bool:
        return self.passed

    @property
    def subject(self) -> str:
        return self.subject_id

    def to_dict(self) -> dict:
        return {
            "schema_version": SCHEMA_VERSION,
            "kind": "guardrail_result",
            "id": self.id,
            "journey_id": self.journey_id,
            "subject_id": self.subject_id,
            "guardrail_id": self.guardrail_id,
            "passed": self.passed,
            "reason": self.reason,
            "evidence": _json_safe(self.evidence),
            "context_revision": self.context_revision,
            "approval": _json_safe(self.approval),
            "policy_revision": self.policy_revision,
            "checked_at": self.checked_at,
            "idempotency_key": self.idempotency_key,
            "metadata": _json_safe(self.metadata),
        }

    def to_json(self, **kwargs: Any) -> str:
        options = {"ensure_ascii": False, "sort_keys": True}
        options.update(kwargs)
        return json.dumps(self.to_dict(), **options)


__all__ = [
    "SCHEMA_VERSION",
    "ActionProposal",
    "Approval",
    "DecisionRecord",
    "OutcomeRecord",
    "GuardrailResult",
]
