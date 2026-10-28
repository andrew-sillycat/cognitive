"""A small, deterministic condition language for Context Blocks.

The public Sierra material describes a Context Block as being activated by a
condition, but does not prescribe an expression grammar.  This module keeps
the grammar deliberately small and data-only so that a condition can be
stored, reviewed and replayed without evaluating arbitrary Python code.

Canonical leaf expressions look like::

    {"path": "journey.stage", "equals": "need_discovery"}
    {"path": "customer.tags", "contains": "vip"}

Logical expressions use ``all``, ``any`` and ``not``.  ``Condition`` accepts
the corresponding Python-friendly ``in_`` and ``not_`` constructor names;
``from_dict`` also accepts the JSON spelling ``in``.
"""

from __future__ import annotations

import copy
import json
import re
from dataclasses import dataclass, field
from datetime import date, datetime, time
from enum import Enum
from typing import Any, Iterable, Mapping, Optional, Sequence, Tuple


_UNSET = object()
_MISSING = object()
_LEAF_OPERATORS = ("equals", "in", "contains", "exists", "gte", "lte")
_COMPOSITE_OPERATORS = ("all", "any", "not")


def _json_safe(value: Any) -> Any:
    """Return a JSON-safe, deterministic copy of ``value``.

    Context data normally consists of dictionaries, lists and scalar values,
    but provenance and test fixtures often contain enums or timestamps.  The
    conversion here is intentionally conservative and has no executable
    escape hatch.  Unknown scalar-like values are represented by ``str`` so
    that diagnostic results remain serializable rather than leaking an object
    repr into the wire contract.
    """

    if value is _MISSING or value is _UNSET:
        return None
    if value is None or isinstance(value, (str, int, float, bool)):
        return value
    if isinstance(value, Enum):
        return _json_safe(value.value)
    if isinstance(value, (datetime, date, time)):
        return value.isoformat()
    if hasattr(value, "to_dict") and callable(value.to_dict):
        return _json_safe(value.to_dict())
    if isinstance(value, Mapping):
        # Sorting by the textual key gives stable output even when a caller
        # passes a regular dict assembled in a different order.
        return {
            str(key): _json_safe(value[key])
            for key in sorted(value.keys(), key=lambda item: str(item))
        }
    if isinstance(value, (set, frozenset)):
        return sorted((_json_safe(item) for item in value), key=lambda item: repr(item))
    if isinstance(value, (list, tuple)):
        return [_json_safe(item) for item in value]
    return str(value)


def _copy_value(value: Any) -> Any:
    """Copy caller-owned condition values without sharing mutable children."""

    try:
        return copy.deepcopy(value)
    except Exception:
        # A non-copyable value will still be rendered safely by ``to_dict``;
        # retaining it here lets the evaluator compare it in the usual way.
        return value


def _normalise_children(value: Any, field_name: str) -> Tuple["Condition", ...]:
    if isinstance(value, Condition):
        return (value,)
    if isinstance(value, Mapping):
        return (Condition.from_dict(value),)
    if isinstance(value, (str, bytes)) or not isinstance(value, Iterable):
        raise TypeError("%s must be an iterable of Condition objects" % field_name)
    children = []
    for item in value:
        if isinstance(item, Condition):
            children.append(item)
        elif isinstance(item, Mapping):
            children.append(Condition.from_dict(item))
        else:
            raise TypeError("%s contains a non-condition value" % field_name)
    return tuple(children)


# Dotted paths are the common form.  Bracket notation is supported for list
# indices and quoted mapping keys without allowing expression evaluation.
_PATH_TOKEN = re.compile(r"(?:^|\.)([^.\[\]]+)|\[(?:([0-9]+)|'([^']*)'|\"([^\"]*)\")\]")


def _path_tokens(path: str) -> Tuple[str, ...]:
    raw = str(path or "").strip()
    if raw in ("", ".", "$"):
        return ()
    if raw.startswith("$"):
        raw = raw[1:]
        if raw.startswith("."):
            raw = raw[1:]
    if raw.startswith("/"):
        parts = tuple(part for part in raw.split("/") if part)
        return parts
    tokens = []
    position = 0
    for match in _PATH_TOKEN.finditer(raw):
        # Any unmatched non-separator text is rejected instead of silently
        # changing the meaning of a condition.
        if match.start() != position and raw[position : match.start()] not in (".",):
            raise ValueError("invalid condition path: %s" % path)
        token = match.group(1) or match.group(2) or match.group(3) or match.group(4)
        if token is None or token == "":
            raise ValueError("invalid condition path: %s" % path)
        tokens.append(token)
        position = match.end()
    if position != len(raw):
        raise ValueError("invalid condition path: %s" % path)
    return tuple(tokens)


def resolve_path(context: Any, path: str) -> Tuple[bool, Any]:
    """Resolve a safe dotted/bracket path, returning ``(present, value)``.

    Mapping keys take precedence over attributes.  Private attributes and
    callables are never traversed; this keeps the DSL a data lookup rather
    than an object-execution mechanism.
    """

    current = context
    tokens = _path_tokens(path)
    for token in tokens:
        if isinstance(current, Mapping):
            if token in current:
                current = current[token]
                continue
            # JSON often uses integer-looking keys in hand-built fixtures.
            try:
                integer_key = int(token)
            except (TypeError, ValueError):
                integer_key = _MISSING
            if integer_key is not _MISSING and integer_key in current:
                current = current[integer_key]
                continue
            return False, None
        if isinstance(current, (list, tuple)):
            try:
                index = int(token)
            except (TypeError, ValueError):
                return False, None
            if index < 0 or index >= len(current):
                return False, None
            current = current[index]
            continue
        if token.startswith("_"):
            return False, None
        try:
            candidate = getattr(current, token)
        except AttributeError:
            return False, None
        if callable(candidate):
            return False, None
        current = candidate
    return True, current


@dataclass(frozen=True)
class ConditionResult:
    """The explainable result of evaluating one condition node.

    ``children`` preserves the evaluation tree for ``all``/``any``/``not``.
    ``present`` distinguishes an absent path from a path whose value is
    ``None``.  The aliases ``ok`` and ``passed`` are provided for callers that
    use a gate-style vocabulary.
    """

    matched: bool
    operator: str = "always"
    path: Optional[str] = None
    actual: Any = None
    expected: Any = None
    present: Optional[bool] = None
    reason: str = ""
    children: Tuple["ConditionResult", ...] = field(default_factory=tuple)

    def __post_init__(self) -> None:
        object.__setattr__(self, "matched", bool(self.matched))
        object.__setattr__(self, "operator", str(self.operator or "always"))
        if self.path is not None:
            object.__setattr__(self, "path", str(self.path))
        object.__setattr__(self, "children", tuple(self.children or ()))

    @property
    def ok(self) -> bool:
        return self.matched

    @property
    def passed(self) -> bool:
        return self.matched

    @property
    def value(self) -> bool:
        return self.matched

    def __bool__(self) -> bool:
        return self.matched

    def to_dict(self) -> dict:
        payload = {
            "matched": self.matched,
            "operator": self.operator,
            "path": self.path,
            "actual": _json_safe(self.actual),
            "expected": _json_safe(self.expected),
            "present": self.present,
            "reason": self.reason,
            "children": [child.to_dict() for child in self.children],
        }
        return payload

    @classmethod
    def from_dict(cls, payload: Mapping[str, Any]) -> "ConditionResult":
        if not isinstance(payload, Mapping):
            raise TypeError("ConditionResult payload must be a mapping")
        children = tuple(
            cls.from_dict(item) for item in (payload.get("children") or ())
        )
        return cls(
            matched=bool(payload.get("matched", payload.get("ok", False))),
            operator=str(payload.get("operator") or "always"),
            path=payload.get("path"),
            actual=payload.get("actual"),
            expected=payload.get("expected"),
            present=payload.get("present"),
            reason=str(payload.get("reason") or ""),
            children=children,
        )

    def to_json(self, **kwargs: Any) -> str:
        options = {"sort_keys": True}
        options.update(kwargs)
        return json.dumps(self.to_dict(), **options)


@dataclass(frozen=True, init=False)
class Condition:
    """A leaf or logical expression in the ContextEngine condition DSL.

    Leaf constructor examples::

        Condition(path="journey.stage", equals="need_discovery")
        Condition(path="customer.tags", contains="vip")
        Condition(path="order.total", gte=1000)
        Condition(path="account.id", exists=True)
        Condition(path="customer.segment", in_=["vip", "pro"])

    Logical constructors are class methods::

        Condition.all(first, second)
        Condition.any([first, second])
        Condition.not_(first)

    ``operator=...``/``value=...`` and mapping aliases are accepted to make
    loading a versioned JSON registry straightforward.
    """

    path: Optional[str]
    operator: str
    expected: Any
    children: Tuple["Condition", ...]

    def __init__(
        self,
        path: Any = None,
        equals: Any = _UNSET,
        in_: Any = _UNSET,
        contains: Any = _UNSET,
        exists: Any = _UNSET,
        gte: Any = _UNSET,
        lte: Any = _UNSET,
        all_: Any = _UNSET,
        any_: Any = _UNSET,
        not_: Any = _UNSET,
        **kwargs: Any
    ) -> None:
        # ``Condition({...})`` is a convenient shorthand for JSON-backed
        # registries and keeps callers from having to branch on payload type.
        if isinstance(path, Mapping):
            if any(value is not _UNSET for value in (equals, in_, contains, exists, gte, lte, all_, any_, not_)) or kwargs:
                raise TypeError("mapping condition cannot be combined with keyword operators")
            parsed = self.from_dict(path)
            object.__setattr__(self, "path", parsed.path)
            object.__setattr__(self, "operator", parsed.operator)
            object.__setattr__(self, "expected", _copy_value(parsed.expected))
            object.__setattr__(self, "children", parsed.children)
            return

        # JSON spellings and common DSL aliases.
        operator_alias = kwargs.pop("operator", kwargs.pop("op", None))
        value_alias = kwargs.pop("value", _UNSET)
        if "in" in kwargs:
            if in_ is not _UNSET:
                raise TypeError("both in and in_ were supplied")
            in_ = kwargs.pop("in")
        if "in_values" in kwargs:
            if in_ is not _UNSET:
                raise TypeError("both in_values and in_ were supplied")
            in_ = kwargs.pop("in_values")
        if "all" in kwargs:
            if all_ is not _UNSET:
                raise TypeError("both all and all_ were supplied")
            all_ = kwargs.pop("all")
        if "any" in kwargs:
            if any_ is not _UNSET:
                raise TypeError("both any and any_ were supplied")
            any_ = kwargs.pop("any")
        if "not" in kwargs:
            if not_ is not _UNSET:
                raise TypeError("both not and not_ were supplied")
            not_ = kwargs.pop("not")
        if kwargs:
            unknown = ", ".join(sorted(kwargs))
            raise TypeError("unknown condition arguments: %s" % unknown)

        composite_values = (("all", all_), ("any", any_), ("not", not_))
        composites = [(name, value) for name, value in composite_values if value is not _UNSET]
        leaf_values = (
            ("equals", equals),
            ("in", in_),
            ("contains", contains),
            ("exists", exists),
            ("gte", gte),
            ("lte", lte),
        )
        leaves = [(name, value) for name, value in leaf_values if value is not _UNSET]

        if operator_alias is not None:
            operator = str(operator_alias).strip().lower()
            if operator in _LEAF_OPERATORS:
                if leaves or composites:
                    raise TypeError("operator/value cannot be combined with DSL operators")
                if operator == "in":
                    leaves = [(operator, True if value_alias is _UNSET else value_alias)]
                elif operator == "exists":
                    leaves = [(operator, True if value_alias is _UNSET else value_alias)]
                else:
                    if value_alias is _UNSET:
                        raise TypeError("value is required for operator %s" % operator)
                    leaves = [(operator, value_alias)]
            elif operator in _COMPOSITE_OPERATORS:
                if leaves or composites or value_alias is _UNSET:
                    raise TypeError("operator %s requires a children value" % operator)
                composites = [(operator, value_alias)]
            else:
                raise ValueError("unsupported condition operator: %s" % operator)
        elif value_alias is not _UNSET:
            raise TypeError("value requires operator/op")

        if composites and leaves:
            raise TypeError("a condition cannot combine logical and leaf operators")
        if len(composites) > 1:
            raise TypeError("a condition can contain only one logical operator")
        if len(leaves) > 1:
            raise TypeError("a condition can contain only one leaf operator")

        if composites:
            name, value = composites[0]
            if path not in (None, ""):
                raise TypeError("logical conditions do not accept path")
            if name == "not":
                children = _normalise_children(value, "not")
                if len(children) != 1:
                    raise ValueError("not requires exactly one child condition")
            else:
                children = _normalise_children(value, name)
            object.__setattr__(self, "path", None)
            object.__setattr__(self, "operator", name)
            object.__setattr__(self, "expected", None)
            object.__setattr__(self, "children", children)
            return

        if not leaves:
            # A no-op condition is useful for a block that is always visible.
            # It is represented explicitly and evaluates to true.
            if path not in (None, ""):
                raise TypeError("path requires one of equals/in/contains/exists/gte/lte")
            object.__setattr__(self, "path", None)
            object.__setattr__(self, "operator", "always")
            object.__setattr__(self, "expected", None)
            object.__setattr__(self, "children", ())
            return

        if path in (None, ""):
            raise ValueError("leaf condition requires a non-blank path")
        path_text = str(path).strip()
        # Validate now so malformed paths fail at configuration load time.
        _path_tokens(path_text)
        name, value = leaves[0]
        if name == "exists" and not isinstance(value, bool):
            # ``exists`` defaults to true when loaded from a mapping without a
            # value, but an explicit value must be unambiguous.
            if value in (0, 1):
                value = bool(value)
            else:
                raise TypeError("exists expects a boolean")
        object.__setattr__(self, "path", path_text)
        object.__setattr__(self, "operator", name)
        object.__setattr__(self, "expected", _copy_value(value))
        object.__setattr__(self, "children", ())

    @classmethod
    def all(cls, *conditions: Any) -> "Condition":
        if len(conditions) == 1 and not isinstance(conditions[0], (Condition, Mapping, str, bytes)):
            conditions = tuple(conditions[0])
        return cls(all_=conditions)

    @classmethod
    def any(cls, *conditions: Any) -> "Condition":
        if len(conditions) == 1 and not isinstance(conditions[0], (Condition, Mapping, str, bytes)):
            conditions = tuple(conditions[0])
        return cls(any_=conditions)

    @classmethod
    def not_(cls, condition: Any) -> "Condition":
        return cls(not_=condition)

    # Explicit aliases avoid requiring callers to remember the trailing
    # underscore while keeping ``not`` available in JSON.
    all_of = all
    any_of = any
    negate = not_

    @classmethod
    def from_dict(cls, payload: Mapping[str, Any]) -> "Condition":
        if not isinstance(payload, Mapping):
            raise TypeError("condition payload must be a mapping")
        if not payload:
            return cls()
        if "condition" in payload and len(payload) == 1:
            return cls.from_dict(payload["condition"])
        for key in _COMPOSITE_OPERATORS:
            if key in payload:
                if len(payload) != 1:
                    raise ValueError("logical condition cannot contain extra keys")
                if key == "all":
                    return cls(all_=payload[key])
                if key == "any":
                    return cls(any_=payload[key])
                return cls(not_=payload[key])
        path = payload.get("path")
        operator = payload.get("operator", payload.get("op"))
        if operator is not None:
            operator = str(operator).strip().lower()
            value = payload.get("value", payload.get(operator, _UNSET))
            if value is _UNSET and operator == "exists":
                value = True
            if value is _UNSET:
                raise ValueError("condition operator %s has no value" % operator)
            return cls(path=path, operator=operator, value=value)
        present = [key for key in _LEAF_OPERATORS if key in payload or (key == "in" and "in_" in payload)]
        if len(present) != 1:
            raise ValueError("condition must contain exactly one leaf operator")
        key = present[0]
        value = payload.get(key, payload.get("in_"))
        return cls(path=path, **({"in_": value} if key == "in" else {key: value}))

    def to_dict(self) -> dict:
        if self.operator in _COMPOSITE_OPERATORS:
            if self.operator == "not":
                return {"not": self.children[0].to_dict()}
            return {self.operator: [child.to_dict() for child in self.children]}
        if self.operator == "always":
            return {}
        return {"path": self.path, self.operator: _json_safe(self.expected)}

    def to_json(self, **kwargs: Any) -> str:
        options = {"sort_keys": True}
        options.update(kwargs)
        return json.dumps(self.to_dict(), **options)

    @classmethod
    def from_json(cls, payload: str) -> "Condition":
        return cls.from_dict(json.loads(payload))

    def evaluate(self, context: Any) -> ConditionResult:
        if self.operator == "always":
            return ConditionResult(True, operator="always", reason="always")
        if self.operator == "all":
            children = tuple(child.evaluate(context) for child in self.children)
            matched = all(child.matched for child in children)
            return ConditionResult(
                matched,
                operator="all",
                reason="all:matched" if matched else "all:mismatch",
                children=children,
            )
        if self.operator == "any":
            children = tuple(child.evaluate(context) for child in self.children)
            matched = any(child.matched for child in children)
            return ConditionResult(
                matched,
                operator="any",
                reason="any:matched" if matched else "any:mismatch",
                children=children,
            )
        if self.operator == "not":
            child = self.children[0].evaluate(context)
            matched = not child.matched
            return ConditionResult(
                matched,
                operator="not",
                reason="not:matched" if matched else "not:mismatch",
                children=(child,),
            )

        present, actual = resolve_path(context, self.path or "")
        expected = self.expected
        matched = False
        reason = "%s:mismatch" % self.operator
        if self.operator == "exists":
            matched = present if bool(expected) else not present
            reason = "exists:matched" if matched else "exists:mismatch"
        elif not present:
            reason = "path_missing"
        elif self.operator == "equals":
            matched = actual == expected
            reason = "equals:matched" if matched else "equals:mismatch"
        elif self.operator == "in":
            try:
                matched = actual in expected
            except (TypeError, ValueError):
                matched = False
                reason = "in:type_mismatch"
            else:
                reason = "in:matched" if matched else "in:mismatch"
        elif self.operator == "contains":
            try:
                if isinstance(expected, (list, tuple, set, frozenset)) and not isinstance(actual, str):
                    matched = all(item in actual for item in expected)
                else:
                    matched = expected in actual
            except (TypeError, ValueError):
                matched = False
                reason = "contains:type_mismatch"
            else:
                reason = "contains:matched" if matched else "contains:mismatch"
        elif self.operator == "gte":
            try:
                matched = actual >= expected
            except TypeError:
                reason = "gte:type_mismatch"
            else:
                reason = "gte:matched" if matched else "gte:mismatch"
        elif self.operator == "lte":
            try:
                matched = actual <= expected
            except TypeError:
                reason = "lte:type_mismatch"
            else:
                reason = "lte:matched" if matched else "lte:mismatch"
        return ConditionResult(
            matched,
            operator=self.operator,
            path=self.path,
            actual=actual if present else None,
            expected=expected,
            present=present,
            reason=reason,
        )

    def matches(self, context: Any) -> bool:
        return self.evaluate(context).matched

    def check(self, context: Any) -> ConditionResult:
        return self.evaluate(context)

    def __call__(self, context: Any) -> bool:
        return self.matches(context)

    @property
    def value(self) -> Any:
        return self.expected

    def __eq__(self, other: Any) -> bool:
        if not isinstance(other, Condition):
            return NotImplemented
        return self.to_dict() == other.to_dict()


__all__ = ["Condition", "ConditionResult", "resolve_path"]
