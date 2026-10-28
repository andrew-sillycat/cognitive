"""Composable Context Blocks and progressive disclosure helpers.

``ContextBlock`` is the smallest unit that can be selected for a Journey
context: it names a context type, carries content, and optionally declares a
deterministic :class:`~context_engine.context.conditions.Condition`.  The
class is deliberately independent from ``ContextAssembler`` so an assembler
or an Agent runtime can adopt it without changing the existing eight-list
response contract.
"""

from __future__ import annotations

import copy
import json
from dataclasses import dataclass
from typing import Any, Iterable, Mapping, Optional, Sequence, Tuple

from .conditions import Condition, ConditionResult, _json_safe


_UNSET = object()
_INACTIVE_STATUSES = frozenset(
    {"draft", "candidate", "deprecated", "inactive", "disabled", "quarantined"}
)
_TYPE_ALIASES = {
    "rule": "rule_policy",
    "policy": "rule_policy",
    "rule/policy": "rule_policy",
    "response_phrasing": "response",
    "response phrase": "response",
}


def _scope_matches(scope: Mapping[str, Any], context: Any) -> bool:
    """Evaluate the intentionally small exact-match scope vocabulary."""

    if not scope:
        return True
    runtime = context if isinstance(context, Mapping) else {}
    for key, expected in scope.items():
        missing = object()
        actual = runtime.get(key, missing)
        if actual is missing:
            for parent in ("journey", "customer", "state", "observation"):
                nested = runtime.get(parent)
                if isinstance(nested, Mapping) and key in nested:
                    actual = nested[key]
                    break
        # A scope is an optional filter.  If the caller did not provide the
        # dimension (for example a channel), leave the block eligible rather
        # than silently hiding it from legacy/offline callers.
        if actual is missing:
            continue
        if isinstance(expected, (list, tuple, set, frozenset)):
            if actual not in expected:
                return False
        elif actual != expected:
            return False
    return True


def _copy(value: Any) -> Any:
    try:
        return copy.deepcopy(value)
    except Exception:
        return value


def _condition(value: Any) -> Optional[Condition]:
    if value is None:
        return None
    if isinstance(value, Condition):
        return value
    if isinstance(value, Mapping):
        return Condition.from_dict(value)
    raise TypeError("condition must be a Condition or mapping")


@dataclass(frozen=True)
class ProgressiveDisclosure:
    """A small visibility policy for staged context disclosure.

    ``level`` is a monotonically increasing disclosure level.  A caller can
    ask for level 0 (the default, usually stable terminology and response
    guidance) and opt into deeper levels after the relevant signal arrives.
    ``reveal_condition`` adds a second, data-driven gate.  ``max_chars`` is a
    presentation hint and never changes the condition result.
    """

    level: int = 0
    reveal_condition: Optional[Condition] = None
    max_chars: Optional[int] = None
    mode: str = "on_match"

    def __post_init__(self) -> None:
        try:
            level = int(self.level)
        except (TypeError, ValueError) as exc:
            raise TypeError("disclosure level must be an integer") from exc
        if level < 0:
            raise ValueError("disclosure level must be non-negative")
        object.__setattr__(self, "level", level)
        object.__setattr__(self, "reveal_condition", _condition(self.reveal_condition))
        if self.max_chars is not None:
            try:
                max_chars = int(self.max_chars)
            except (TypeError, ValueError) as exc:
                raise TypeError("max_chars must be an integer") from exc
            if max_chars <= 0:
                raise ValueError("max_chars must be positive")
            object.__setattr__(self, "max_chars", max_chars)
        mode = str(self.mode or "on_match").strip().lower()
        if mode not in {"on_match", "always", "manual"}:
            raise ValueError("unsupported disclosure mode: %s" % mode)
        object.__setattr__(self, "mode", mode)

    @classmethod
    def from_dict(cls, payload: Mapping[str, Any]) -> "ProgressiveDisclosure":
        if not isinstance(payload, Mapping):
            raise TypeError("disclosure payload must be a mapping")
        condition = payload.get(
            "reveal_condition",
            payload.get("condition", payload.get("when")),
        )
        return cls(
            level=payload.get("level", payload.get("disclosure_level", 0)),
            reveal_condition=condition,
            max_chars=payload.get("max_chars", payload.get("max_characters")),
            mode=payload.get("mode", "on_match"),
        )

    def to_dict(self) -> dict:
        return {
            "level": self.level,
            "reveal_condition": (
                self.reveal_condition.to_dict() if self.reveal_condition is not None else None
            ),
            "max_chars": self.max_chars,
            "mode": self.mode,
        }

    def allows(self, context: Any, level: Optional[int] = None) -> bool:
        # Omitting a level means the baseline disclosure (level 0).  A block
        # declared at level 1+ therefore stays hidden until the caller
        # explicitly asks for that deeper layer.
        requested = 0 if level is None else int(level)
        if requested < self.level:
            return False
        if self.mode == "manual":
            # Manual blocks are explicitly selected by the caller by asking
            # for at least their level; no hidden expression is evaluated.
            return level is not None and requested >= self.level
        if self.reveal_condition is None:
            return True
        return self.reveal_condition.matches(context)


@dataclass(frozen=True, init=False)
class ContextBlock:
    """A serializable, conditionally disclosed context unit.

    Canonical wire keys are ``id``, ``type``, ``content``, ``condition``,
    ``scope``, ``provenance``, ``version``, ``priority``, ``disclosure``,
    ``metadata`` and ``status``.  Constructor aliases (``block_id``,
    ``context_type``, ``payload`` and ``progressive_disclosure``) make the
    object convenient to use alongside the existing Fact/Relation contracts.
    """

    block_id: str
    context_type: str
    content: Any
    condition: Optional[Condition]
    scope: Mapping[str, Any]
    provenance: Any
    version: str
    priority: int
    disclosure: Optional[ProgressiveDisclosure]
    metadata: Mapping[str, Any]
    status: str

    def __init__(
        self,
        block_id: Optional[str] = None,
        context_type: Optional[str] = None,
        content: Any = _UNSET,
        condition: Any = None,
        scope: Optional[Mapping[str, Any]] = None,
        provenance: Any = None,
        version: Optional[str] = None,
        priority: int = 0,
        disclosure: Any = None,
        metadata: Optional[Mapping[str, Any]] = None,
        status: str = "active",
        **kwargs: Any
    ) -> None:
        # Wire-friendly aliases.
        if block_id is None:
            block_id = kwargs.pop("id", kwargs.pop("block", None))
        if context_type is None:
            context_type = kwargs.pop("type", kwargs.pop("context", None))
        if content is _UNSET:
            content = kwargs.pop("payload", kwargs.pop("body", None))
        if provenance is None and "source" in kwargs:
            provenance = kwargs.pop("source")
        if disclosure is None:
            disclosure = kwargs.pop(
                "progressive_disclosure",
                kwargs.pop("disclosure_policy", None),
            )
        disclosure_level = kwargs.pop("disclosure_level", _UNSET)
        if disclosure is None and disclosure_level is not _UNSET:
            disclosure = ProgressiveDisclosure(level=disclosure_level)
        if kwargs:
            unknown = ", ".join(sorted(kwargs))
            raise TypeError("unknown ContextBlock arguments: %s" % unknown)

        block_id_text = str(block_id or "").strip()
        if not block_id_text:
            raise ValueError("block_id must not be blank")
        type_text = str(context_type or "").strip().lower()
        if not type_text:
            raise ValueError("context_type must not be blank")
        type_text = _TYPE_ALIASES.get(type_text, type_text)
        try:
            priority_int = int(priority)
        except (TypeError, ValueError) as exc:
            raise TypeError("priority must be an integer") from exc
        if not isinstance(scope, Mapping) and scope is not None:
            raise TypeError("scope must be a mapping")
        if not isinstance(metadata, Mapping) and metadata is not None:
            raise TypeError("metadata must be a mapping")
        if disclosure is not None and not isinstance(disclosure, ProgressiveDisclosure):
            if isinstance(disclosure, Mapping):
                disclosure = ProgressiveDisclosure.from_dict(disclosure)
            else:
                disclosure = ProgressiveDisclosure(level=disclosure)

        object.__setattr__(self, "block_id", block_id_text)
        object.__setattr__(self, "context_type", type_text)
        object.__setattr__(self, "content", _copy(None if content is _UNSET else content))
        object.__setattr__(self, "condition", _condition(condition))
        object.__setattr__(self, "scope", _copy(dict(scope or {})))
        object.__setattr__(self, "provenance", _copy(provenance))
        object.__setattr__(self, "version", str(version or "1"))
        object.__setattr__(self, "priority", priority_int)
        object.__setattr__(self, "disclosure", disclosure)
        object.__setattr__(self, "metadata", _copy(dict(metadata or {})))
        status_text = str(status or "active").strip().lower()
        if not status_text:
            raise ValueError("status must not be blank")
        object.__setattr__(self, "status", status_text)

    @property
    def id(self) -> str:
        return self.block_id

    @property
    def type(self) -> str:
        return self.context_type

    @property
    def payload(self) -> Any:
        return self.content

    @property
    def progressive_disclosure(self) -> Optional[ProgressiveDisclosure]:
        return self.disclosure

    @classmethod
    def from_dict(cls, payload: Mapping[str, Any]) -> "ContextBlock":
        if not isinstance(payload, Mapping):
            raise TypeError("ContextBlock payload must be a mapping")
        return cls(
            block_id=payload.get("id", payload.get("block_id")),
            context_type=payload.get("type", payload.get("context_type")),
            content=payload.get("content", payload.get("payload")),
            condition=payload.get("condition"),
            scope=payload.get("scope"),
            provenance=payload.get("provenance", payload.get("source")),
            version=payload.get("version"),
            priority=payload.get("priority", 0),
            disclosure=payload.get("disclosure", payload.get("progressive_disclosure")),
            metadata=payload.get("metadata"),
            status=payload.get("status", "active"),
        )

    @classmethod
    def from_json(cls, payload: str) -> "ContextBlock":
        return cls.from_dict(json.loads(payload))

    @classmethod
    def from_fact(cls, fact: Any) -> "ContextBlock":
        """Project a legacy ``ContextResource``-like fact into a block.

        The method intentionally accepts a duck-typed object so the context
        package does not depend on a particular graph implementation.
        """

        if not hasattr(fact, "fact_id") or not hasattr(fact, "attributes"):
            raise TypeError("fact must expose fact_id and attributes")
        attrs = dict(getattr(fact, "attributes", {}) or {})
        provenance = getattr(fact, "provenance", None)
        return cls(
            block_id=getattr(fact, "fact_id"),
            context_type=attrs.get("context_type", attrs.get("type", "knowledge")),
            content=attrs.get("content", attrs),
            condition=attrs.get("condition", attrs.get("when")),
            scope=attrs.get("scope") or {},
            provenance=provenance,
            version=attrs.get("version") or getattr(provenance, "version", None) or "1",
            priority=attrs.get("priority", 0),
            disclosure=attrs.get("disclosure", attrs.get("progressive_disclosure")),
            metadata={"fact": fact.to_dict() if hasattr(fact, "to_dict") else {}},
            status=attrs.get("status", getattr(fact, "status", "active")),
        )

    def to_dict(self) -> dict:
        provenance = self.provenance
        if hasattr(provenance, "to_dict") and callable(provenance.to_dict):
            provenance = provenance.to_dict()
        return {
            "schema_version": "contextengine-context-block/1.0",
            "kind": "context_block",
            "id": self.block_id,
            "type": self.context_type,
            "content": _json_safe(self.content),
            "condition": self.condition.to_dict() if self.condition is not None else None,
            "scope": _json_safe(self.scope),
            "provenance": _json_safe(provenance),
            "version": self.version,
            "priority": self.priority,
            "disclosure": self.disclosure.to_dict() if self.disclosure is not None else None,
            "metadata": _json_safe(self.metadata),
            "status": self.status,
        }

    def to_json(self, **kwargs: Any) -> str:
        options = {"sort_keys": True}
        options.update(kwargs)
        return json.dumps(self.to_dict(), **options)

    def condition_result(self, context: Any) -> ConditionResult:
        if self.condition is None:
            return ConditionResult(True, operator="always", reason="always")
        return self.condition.evaluate(context)

    def is_active(self, context: Any = None, disclosure_level: Optional[int] = None) -> bool:
        if self.status in _INACTIVE_STATUSES:
            return False
        if not _scope_matches(self.scope, context):
            return False
        if not self.condition_result(context).matched:
            return False
        if self.disclosure is not None and not self.disclosure.allows(
            context, level=disclosure_level
        ):
            return False
        return True

    def visible(self, context: Any, disclosure_level: Optional[int] = None) -> bool:
        return self.is_active(context, disclosure_level=disclosure_level)

    is_visible = visible
    matches = visible

    def render(self, context: Any, disclosure_level: Optional[int] = None) -> Any:
        if not self.visible(context, disclosure_level=disclosure_level):
            return None
        content = _copy(self.content)
        if self.disclosure is not None and self.disclosure.max_chars is not None:
            if isinstance(content, str):
                return content[: self.disclosure.max_chars]
            if isinstance(content, Mapping) and isinstance(content.get("text"), str):
                result = dict(content)
                result["text"] = result["text"][: self.disclosure.max_chars]
                return result
        return content

    def __eq__(self, other: Any) -> bool:
        if not isinstance(other, ContextBlock):
            return NotImplemented
        return self.to_dict() == other.to_dict()


def select_visible_blocks(
    blocks: Iterable[ContextBlock],
    context: Any,
    *,
    disclosure_level: Optional[int] = None,
    max_blocks: Optional[int] = None,
) -> Tuple[ContextBlock, ...]:
    """Select visible blocks in a deterministic priority/id order."""

    candidates = []
    for block in blocks:
        if not isinstance(block, ContextBlock):
            raise TypeError("blocks must contain ContextBlock objects")
        if block.visible(context, disclosure_level=disclosure_level):
            candidates.append(block)
    candidates.sort(key=lambda item: (-item.priority, item.block_id))
    if max_blocks is not None:
        limit = int(max_blocks)
        if limit < 0:
            raise ValueError("max_blocks must be non-negative")
        candidates = candidates[:limit]
    return tuple(candidates)


__all__ = [
    "ContextBlock",
    "ProgressiveDisclosure",
    "select_visible_blocks",
]
