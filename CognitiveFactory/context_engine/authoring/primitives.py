"""Reviewable, source-backed changes to the semantic primitives.

This module is intentionally independent from a particular LLM provider and
from the runtime graph.  A model produces a mapping, the Factory normalizes it
into a draft, and a human can approve or edit that draft before compilation.
"""

from __future__ import annotations

from dataclasses import dataclass, field, replace
from datetime import datetime, timezone
import hashlib
import json
import re
from typing import Any, Callable, Mapping, Sequence


PRIMITIVE_KINDS = frozenset(
    {
        "object",
        "property",
        "relation",
        "event",
        "function",
        "logic",
        "policy",
        "action",
        "evidence",
        "journey",
    }
)
_OPERATIONS = frozenset({"upsert", "delete"})
_ORIGINS = frozenset({"ai", "human", "import"})
_STATUSES = frozenset({"draft", "in_review", "approved", "rejected", "applied"})


def _text(value: Any, name: str, *, required: bool = True) -> str:
    result = str(value or "").strip()
    if required and not result:
        raise ValueError(f"{name} must not be blank")
    return result


def _canonical(value: Any) -> Any:
    if isinstance(value, Mapping):
        return {str(k): _canonical(v) for k, v in sorted(value.items(), key=lambda item: str(item[0]))}
    if isinstance(value, (list, tuple)):
        return [_canonical(item) for item in value]
    return value


def _digest(value: Any) -> str:
    payload = json.dumps(_canonical(value), ensure_ascii=False, sort_keys=True, separators=(",", ":"))
    return hashlib.sha256(payload.encode("utf-8")).hexdigest()


def _tuple_text(value: Any, name: str) -> tuple[str, ...]:
    if value is None:
        return ()
    if isinstance(value, str):
        value = (value,)
    if not isinstance(value, (list, tuple)):
        raise ValueError(f"{name} must be a list of strings")
    return tuple(_text(item, name) for item in value)


@dataclass(frozen=True)
class PrimitiveChange:
    """One AI or human change to one primitive.

    ``payload`` is deliberately open: different primitive kinds have
    different fields, while ``kind`` and ``id`` provide the stable envelope
    used by review, diff and validation tooling.
    """

    kind: str
    id: str
    operation: str = "upsert"
    payload: Mapping[str, Any] = field(default_factory=dict)
    source_refs: tuple[str, ...] = ()
    rationale: str = ""
    confidence: float | None = None
    origin: str = "ai"

    def __post_init__(self) -> None:
        object.__setattr__(self, "kind", _text(self.kind, "kind").lower())
        object.__setattr__(self, "id", _text(self.id, "id"))
        operation = _text(self.operation, "operation").lower()
        origin = _text(self.origin, "origin").lower()
        if operation not in _OPERATIONS:
            raise ValueError(f"unsupported primitive operation: {operation}")
        if origin not in _ORIGINS:
            raise ValueError(f"unsupported primitive origin: {origin}")
        object.__setattr__(self, "operation", operation)
        object.__setattr__(self, "origin", origin)
        if self.kind not in PRIMITIVE_KINDS:
            raise ValueError(f"unsupported primitive kind: {self.kind}")
        if not isinstance(self.payload, Mapping):
            raise TypeError("payload must be a mapping")
        object.__setattr__(self, "payload", _canonical(dict(self.payload)))
        object.__setattr__(self, "source_refs", _tuple_text(self.source_refs, "source_refs"))
        object.__setattr__(self, "rationale", str(self.rationale or "").strip())
        if self.confidence is not None:
            confidence = float(self.confidence)
            if confidence < 0 or confidence > 1:
                raise ValueError("confidence must be between 0 and 1")
            object.__setattr__(self, "confidence", confidence)

    @classmethod
    def from_mapping(cls, value: Mapping[str, Any]) -> "PrimitiveChange":
        if not isinstance(value, Mapping):
            raise TypeError("primitive change must be an object")
        payload = value.get("payload")
        if payload is None:
            payload = {
                key: item
                for key, item in value.items()
                if key not in {"kind", "id", "operation", "source_refs", "rationale", "confidence", "origin"}
            }
        return cls(
            kind=value.get("kind"),
            id=value.get("id", value.get("primitive_id")),
            operation=value.get("operation", "upsert"),
            payload=payload or {},
            source_refs=value.get("source_refs", ()),
            rationale=value.get("rationale", ""),
            confidence=value.get("confidence"),
            origin=value.get("origin", "ai"),
        )

    def to_dict(self) -> dict[str, Any]:
        return {
            "kind": self.kind,
            "id": self.id,
            "operation": self.operation,
            "payload": _canonical(self.payload),
            "source_refs": list(self.source_refs),
            "rationale": self.rationale,
            "confidence": self.confidence,
            "origin": self.origin,
        }


@dataclass(frozen=True)
class DraftIssue:
    code: str
    message: str
    path: str = ""
    severity: str = "error"

    def to_dict(self) -> dict[str, str]:
        return {"code": self.code, "message": self.message, "path": self.path, "severity": self.severity}


@dataclass(frozen=True)
class PrimitiveDraftReport:
    draft_id: str
    valid: bool
    issues: tuple[DraftIssue, ...] = ()

    @property
    def errors(self) -> tuple[DraftIssue, ...]:
        return tuple(issue for issue in self.issues if issue.severity == "error")

    def to_dict(self) -> dict[str, Any]:
        return {
            "draft_id": self.draft_id,
            "valid": self.valid,
            "issues": [issue.to_dict() for issue in self.issues],
        }


@dataclass(frozen=True)
class PrimitiveDraft:
    """A versioned, reviewable set of primitive changes."""

    draft_id: str
    request: str
    changes: tuple[PrimitiveChange, ...] = ()
    base_revision: str = ""
    material_refs: tuple[str, ...] = ()
    status: str = "draft"
    created_at: str = ""
    reviewer: str = ""
    review_note: str = ""

    def __post_init__(self) -> None:
        object.__setattr__(self, "draft_id", _text(self.draft_id, "draft_id"))
        object.__setattr__(self, "request", _text(self.request, "request"))
        object.__setattr__(self, "changes", tuple(self.changes or ()))
        object.__setattr__(self, "base_revision", str(self.base_revision or "").strip())
        object.__setattr__(self, "material_refs", _tuple_text(self.material_refs, "material_refs"))
        status = _text(self.status, "status").lower()
        if status not in _STATUSES:
            raise ValueError(f"unsupported draft status: {status}")
        object.__setattr__(self, "status", status)
        object.__setattr__(self, "created_at", str(self.created_at or datetime.now(timezone.utc).isoformat()))
        object.__setattr__(self, "reviewer", str(self.reviewer or "").strip())
        object.__setattr__(self, "review_note", str(self.review_note or "").strip())

    @property
    def revision(self) -> str:
        return _digest(self.content_payload())

    def content_payload(self) -> dict[str, Any]:
        return {
            "draft_id": self.draft_id,
            "request": self.request,
            "base_revision": self.base_revision,
            "material_refs": list(self.material_refs),
            "changes": [change.to_dict() for change in self.changes],
        }

    def with_status(self, status: str, *, reviewer: str = "", note: str = "") -> "PrimitiveDraft":
        return replace(self, status=status, reviewer=reviewer, review_note=note)

    def to_dict(self) -> dict[str, Any]:
        payload = self.content_payload()
        payload.update(
            {
                "schema_version": "cognitive-primitive-draft/1.0",
                "status": self.status,
                "created_at": self.created_at,
                "reviewer": self.reviewer,
                "review_note": self.review_note,
                "revision": self.revision,
            }
        )
        return payload

    @classmethod
    def from_mapping(cls, value: Mapping[str, Any]) -> "PrimitiveDraft":
        if not isinstance(value, Mapping):
            raise TypeError("primitive draft must be an object")
        if value.get("schema_version", "cognitive-primitive-draft/1.0") != "cognitive-primitive-draft/1.0":
            raise ValueError("unsupported primitive draft schema")
        changes = tuple(PrimitiveChange.from_mapping(item) for item in (value.get("changes") or ()))
        return cls(
            draft_id=value.get("draft_id"),
            request=value.get("request"),
            changes=changes,
            base_revision=value.get("base_revision", ""),
            material_refs=value.get("material_refs", ()),
            status=value.get("status", "draft"),
            created_at=value.get("created_at", ""),
            reviewer=value.get("reviewer", ""),
            review_note=value.get("review_note", ""),
        )

    def to_json(self, **kwargs: Any) -> str:
        options = {"ensure_ascii": False, "sort_keys": True, "indent": 2}
        options.update(kwargs)
        return json.dumps(self.to_dict(), **options)


@dataclass(frozen=True)
class PrimitiveWorkspace:
    """A small editable source snapshot built from primitive definitions."""

    workspace_id: str
    primitives: Mapping[str, Mapping[str, Mapping[str, Any]]] = field(default_factory=dict)
    revision: str = ""

    def __post_init__(self) -> None:
        object.__setattr__(self, "workspace_id", _text(self.workspace_id, "workspace_id"))
        normalized: dict[str, dict[str, dict[str, Any]]] = {}
        for kind, rows in (self.primitives or {}).items():
            kind_text = _text(kind, "primitive kind").lower()
            if kind_text not in PRIMITIVE_KINDS:
                raise ValueError(f"unsupported primitive kind: {kind_text}")
            if not isinstance(rows, Mapping):
                raise TypeError(f"workspace primitives.{kind_text} must be a mapping")
            normalized[kind_text] = {
                _text(identifier, "primitive id"): _canonical(dict(payload))
                for identifier, payload in rows.items()
            }
        object.__setattr__(self, "primitives", normalized)
        computed = _digest(self.content_payload())
        if self.revision and self.revision != computed:
            raise ValueError("workspace revision does not match content")
        object.__setattr__(self, "revision", computed)

    def content_payload(self) -> dict[str, Any]:
        return {"workspace_id": self.workspace_id, "primitives": _canonical(self.primitives)}

    def apply(self, draft: PrimitiveDraft, *, require_approved: bool = True) -> "PrimitiveWorkspace":
        if require_approved and draft.status != "approved":
            raise ValueError("only an approved primitive draft can be applied")
        report = validate_draft(draft)
        if not report.valid:
            raise ValueError("cannot apply invalid primitive draft: %s" % ", ".join(issue.code for issue in report.errors))
        next_rows = {
            kind: {identifier: dict(payload) for identifier, payload in rows.items()}
            for kind, rows in self.primitives.items()
        }
        for change in draft.changes:
            rows = next_rows.setdefault(change.kind, {})
            if change.operation == "delete":
                rows.pop(change.id, None)
                continue
            entry = dict(change.payload)
            entry.setdefault("id", change.id)
            entry["_authoring"] = {
                "origin": change.origin,
                "source_refs": list(change.source_refs),
                "rationale": change.rationale,
                "confidence": change.confidence,
            }
            rows[change.id] = _canonical(entry)
        return PrimitiveWorkspace(self.workspace_id, next_rows)

    def to_dict(self) -> dict[str, Any]:
        return {
            "schema_version": "cognitive-primitive-workspace/1.0",
            "workspace_id": self.workspace_id,
            "revision": self.revision,
            "primitives": _canonical(self.primitives),
        }

    @classmethod
    def from_mapping(cls, value: Mapping[str, Any]) -> "PrimitiveWorkspace":
        if value.get("schema_version", "cognitive-primitive-workspace/1.0") != "cognitive-primitive-workspace/1.0":
            raise ValueError("unsupported primitive workspace schema")
        return cls(
            workspace_id=value.get("workspace_id"),
            primitives=value.get("primitives") or {},
            revision=value.get("revision", ""),
        )

    def to_json(self, **kwargs: Any) -> str:
        options = {"ensure_ascii": False, "sort_keys": True, "indent": 2}
        options.update(kwargs)
        return json.dumps(self.to_dict(), **options)


class PrimitiveGenerator:
    """Normalize model output into a reviewable primitive draft.

    ``model`` is a small callable boundary rather than a provider dependency:
    it receives a JSON-safe prompt mapping and returns a mapping or JSON text
    containing ``changes``.  This keeps generation swappable and makes every
    generated result inspectable before it reaches a pack.
    """

    def generate(
        self,
        request: str,
        *,
        materials: Sequence[Mapping[str, Any]] = (),
        model: Callable[[Mapping[str, Any]], Mapping[str, Any] | str] | None = None,
        base_revision: str = "",
        draft_id: str | None = None,
    ) -> PrimitiveDraft:
        request_text = _text(request, "request")
        material_rows = tuple(dict(item) for item in (materials or ()))
        material_refs = tuple(
            _text(row.get("id", row.get("ref", "")), "material.id")
            for row in material_rows
            if row.get("id", row.get("ref", ""))
        )
        request_ref = "request:" + _slug(request_text)
        provenance_refs = material_refs or (request_ref,)
        prompt = {
            "instruction": "Generate candidate ontology primitive changes for review; do not invent unsupported facts.",
            "request": request_text,
            "allowed_kinds": sorted(PRIMITIVE_KINDS),
            "materials": [_canonical(row) for row in material_rows],
            "required_change_fields": ["kind", "id", "operation", "payload", "source_refs", "rationale", "confidence"],
        }
        if model is None:
            output: Mapping[str, Any] | str = self._fallback_output(request_text, material_refs)
        else:
            output = model(prompt)
        if isinstance(output, str):
            output = json.loads(output)
        if not isinstance(output, Mapping):
            raise TypeError("model output must be an object")
        changes = tuple(PrimitiveChange.from_mapping(item) for item in (output.get("changes") or ()))
        # A request is itself a traceable authoring input.  This lets a team
        # start from a blank workspace while still keeping AI provenance
        # explicit; material references remain preferred when supplied.
        changes = tuple(
            replace(change, source_refs=provenance_refs)
            if change.origin == "ai" and not change.source_refs
            else change
            for change in changes
        )
        identifier = draft_id or "draft:" + _slug(request_text)
        return PrimitiveDraft(
            draft_id=identifier,
            request=request_text,
            changes=changes,
            base_revision=base_revision,
            material_refs=material_refs,
        )

    @staticmethod
    def _fallback_output(request: str, material_refs: tuple[str, ...]) -> dict[str, Any]:
        """Produce a transparent candidate when no model adapter is configured."""

        slug = _slug(request)
        provenance_refs = material_refs or ("request:" + slug,)
        return {
            "changes": [
                {
                    "kind": "object",
                    "id": f"object:{slug}",
                    "operation": "upsert",
                    "payload": {"label": request, "description": request},
                    "source_refs": list(provenance_refs),
                    "rationale": "候选对象由请求标题生成，需人工确认；未接入模型适配器。",
                    "confidence": 0.25,
                    "origin": "ai",
                }
            ]
        }


def _slug(value: str) -> str:
    ascii_slug = re.sub(r"[^a-z0-9]+", "-", value.lower()).strip("-")
    if ascii_slug:
        return ascii_slug[:48]
    digest = hashlib.sha1(value.encode("utf-8")).hexdigest()[:12]
    return f"candidate-{digest}"


def validate_draft(draft: PrimitiveDraft) -> PrimitiveDraftReport:
    """Check the stable envelope before a draft enters human review."""

    issues: list[DraftIssue] = []
    seen: set[tuple[str, str]] = set()
    for index, change in enumerate(draft.changes):
        path = f"changes[{index}]"
        key = (change.kind, change.id)
        if key in seen:
            issues.append(DraftIssue("duplicate_change", "the same primitive is changed more than once", path))
        seen.add(key)
        if change.operation == "upsert" and not change.payload:
            issues.append(DraftIssue("payload_empty", "upsert changes need a payload", path + ".payload"))
        if change.origin == "ai" and not change.source_refs:
            issues.append(DraftIssue("source_refs_missing", "AI changes need at least one source reference", path + ".source_refs"))
        if not change.rationale:
            issues.append(DraftIssue("rationale_missing", "every change needs a rationale", path + ".rationale", "warning"))
    return PrimitiveDraftReport(draft.draft_id, not any(issue.severity == "error" for issue in issues), tuple(issues))


__all__ = [
    "PRIMITIVE_KINDS",
    "DraftIssue",
    "PrimitiveChange",
    "PrimitiveDraft",
    "PrimitiveDraftReport",
    "PrimitiveGenerator",
    "PrimitiveWorkspace",
    "validate_draft",
]
