"""Build, verify and release orchestration for Cognitive reasoning packages.

The live :class:`~context_engine.runtime.service.ContextEngine` is deliberately
kept small and stateful: it owns a graph, Journey state and process-local
signals while a request is being evaluated.  This module is the *control
surface above that runtime*.  ``CognitiveFactory`` turns a versioned
industry pack into a deterministic, portable artifact, runs the available
contract/simulation checks, and only then registers a release.

The distinction matters for deployment.  A Harness (or another Agent host)
loads the artifact and calls a runtime/protocol; it must not receive a live
ABOX, mutable registry, or a Python object graph as part of the artifact.
"""

from __future__ import annotations

from collections.abc import Iterable, Mapping, Sequence
from dataclasses import asdict, dataclass, field, is_dataclass, replace
from datetime import date, datetime, time, timezone
from enum import Enum
import hashlib
import json
from pathlib import Path
from typing import Any, Optional, Union

from .context.blocks import ContextBlock
from .context.policy import ContextPolicy
from .authoring import (
    PrimitiveDraft,
    PrimitiveDraftReport,
    PrimitiveGenerator,
    PrimitiveWorkspace,
    validate_draft,
)
from .core.errors import ConfigurationError, ContextEngineError
from .decision.guardrails import Guardrail, GuardrailEngine
from .governance.release import ReleaseRegistry, ReleaseSnapshot
from .journey.model import JourneyTemplate
from .journey.validator import validate_template
from .ontology.validator import validate_graph
from .packs.contract import Glossary, IndustryPack, SourceMappings
from .packs.loader import load_industry_pack
from .reasoning.relation_rules import RelationRule, RelationRuleEngine
from .runtime.service import ContextEngine
from .ontology.tbox import ClassSpec, RelationSpec, TBox
from eval.dataset_registry import DatasetManifest, DatasetRegistry


FACTORY_SCHEMA = "cognitive-engine-factory/1.0"
ARTIFACT_SCHEMA = "cognitive-factory-artifact/2.0"
PROTOCOL_VERSION = "cognitive-reasoning/2.0"
FACTORY_VERSION = "0.1.0"

# Evaluation labels are an input boundary, not a knowledge type.  A pack that
# carries one of these fields would let a control-plane artifact smuggle the
# answer into the runtime, so reject it before build rather than relying on
# callers to remember the boundary.
FORBIDDEN_ARTIFACT_KEYS = frozenset({
    "gold",
    "reference",
    "resolved_roles",
    "expected_roles",
    "expected_document_lead",
    "required_units",
})


class FactoryError(ContextEngineError):
    """Base error raised by the build and release control surface."""


class ReleaseBlockedError(FactoryError):
    """Raised when a release gate has not produced an eligible result."""


def _canonical(value: Any) -> Any:
    """Convert supported objects to a stable JSON-compatible structure."""

    if hasattr(value, "to_dict") and callable(value.to_dict):
        return _canonical(value.to_dict())
    if is_dataclass(value):
        return _canonical(asdict(value))
    if isinstance(value, Enum):
        return _canonical(value.value)
    if isinstance(value, (datetime, date, time)):
        return value.isoformat()
    if isinstance(value, Path):
        return str(value)
    if isinstance(value, Mapping):
        rows = ((str(key), _canonical(item)) for key, item in value.items())
        return {key: item for key, item in sorted(rows, key=lambda row: row[0])}
    if isinstance(value, (list, tuple)):
        return [_canonical(item) for item in value]
    if isinstance(value, (set, frozenset)):
        return sorted((_canonical(item) for item in value), key=lambda item: repr(item))
    return value


def _digest(value: Any) -> str:
    encoded = json.dumps(
        _canonical(value),
        ensure_ascii=False,
        sort_keys=True,
        separators=(",", ":"),
        default=str,
    ).encode("utf-8")
    return hashlib.sha256(encoded).hexdigest()


def _forbidden_artifact_paths(value: Any, *, path: str = "") -> tuple[str, ...]:
    """Return answer-side field paths found in a pack definition."""

    found: list[str] = []
    if isinstance(value, Mapping):
        for key, nested in value.items():
            key_text = str(key)
            child_path = f"{path}.{key_text}" if path else key_text
            if key_text.lower() in FORBIDDEN_ARTIFACT_KEYS:
                found.append(child_path)
            found.extend(_forbidden_artifact_paths(nested, path=child_path))
    elif isinstance(value, (list, tuple)):
        for index, nested in enumerate(value):
            found.extend(_forbidden_artifact_paths(nested, path=f"{path}[{index}]"))
    return tuple(found)


def _text(value: Any, name: str, *, required: bool = True) -> str:
    result = str(value or "").strip()
    if required and not result:
        raise ValueError("%s must not be blank" % name)
    return result


def _tuple_text(values: Iterable[Any]) -> tuple[str, ...]:
    return tuple(_text(value, "value") for value in (values or ()))


@dataclass(frozen=True)
class ValidationIssue:
    """One machine-readable validation finding."""

    code: str
    message: str
    severity: str = "error"
    path: str = ""

    def __post_init__(self) -> None:
        object.__setattr__(self, "code", _text(self.code, "code"))
        object.__setattr__(self, "message", _text(self.message, "message"))
        severity = _text(self.severity, "severity").lower()
        if severity not in {"error", "warning", "info"}:
            raise ValueError("unsupported validation severity: %s" % severity)
        object.__setattr__(self, "severity", severity)
        object.__setattr__(self, "path", str(self.path or "").strip())

    def to_dict(self) -> dict[str, Any]:
        return {
            "code": self.code,
            "message": self.message,
            "severity": self.severity,
            "path": self.path,
        }


@dataclass(frozen=True)
class ValidationReport:
    """Aggregated static/contract validation output."""

    target_id: str
    valid: bool
    issues: tuple[ValidationIssue, ...] = ()
    checks: Mapping[str, Any] = field(default_factory=dict)
    report_digest: str = ""

    def __post_init__(self) -> None:
        object.__setattr__(self, "target_id", _text(self.target_id, "target_id"))
        normalized = []
        for issue in self.issues or ():
            if isinstance(issue, ValidationIssue):
                normalized.append(issue)
            elif isinstance(issue, Mapping):
                normalized.append(ValidationIssue(**dict(issue)))
            else:
                raise TypeError("issues must contain ValidationIssue objects")
        object.__setattr__(self, "issues", tuple(normalized))
        object.__setattr__(self, "checks", dict(self.checks or {}))
        errors = any(item.severity == "error" for item in normalized)
        object.__setattr__(self, "valid", bool(self.valid) and not errors)
        if not self.report_digest:
            object.__setattr__(self, "report_digest", self.computed_digest)

    def digest_payload(self) -> dict[str, Any]:
        return {
            "target_id": self.target_id,
            "valid": self.valid,
            "issues": [item.to_dict() for item in self.issues],
            "checks": self.checks,
        }

    @property
    def computed_digest(self) -> str:
        return _digest(self.digest_payload())

    @property
    def errors(self) -> tuple[ValidationIssue, ...]:
        return tuple(item for item in self.issues if item.severity == "error")

    @property
    def warnings(self) -> tuple[ValidationIssue, ...]:
        return tuple(item for item in self.issues if item.severity == "warning")

    def to_dict(self) -> dict[str, Any]:
        return {
            "schema_version": "cognitive-engine-validation/1.0",
            "target_id": self.target_id,
            "valid": self.valid,
            "issues": [item.to_dict() for item in self.issues],
            "checks": _canonical(self.checks),
            "report_digest": self.report_digest,
        }

    def __bool__(self) -> bool:
        return self.valid


@dataclass(frozen=True)
class InferenceMachineArtifact:
    """Portable, immutable description of a generated reasoning machine.

    The artifact contains the versioned package definitions and content
    digests.  It explicitly does not contain ABOX facts, Journey session state,
    credentials, or live tool handles.
    """

    artifact_id: str
    pack_id: str
    pack_revision: str
    ontology_revision: str
    knowledge_release: str
    logic_revision: str
    context_revision: str
    ontology_digest: str
    execution_model_digest: str
    rule_digest: str
    context_digest: str
    mapping_digest: str
    source_manifest_digest: str
    build_digest: str
    context_block_ids: tuple[str, ...] = ()
    guardrail_ids: tuple[str, ...] = ()
    protocol_version: str = PROTOCOL_VERSION
    compiler_version: str = "cognitive-engine-factory/%s" % FACTORY_VERSION
    status: str = "built"
    created_at: str = ""
    metadata: Mapping[str, Any] = field(default_factory=dict)
    # Portable package definitions.  Keeping these in the artifact means a
    # Harness can load a pinned build without reaching back to a mutable source
    # checkout.  Runtime facts/state are intentionally never placed here.
    package: Mapping[str, Any] = field(default_factory=dict)
    policy_digest: str = ""
    guardrail_digest: str = ""

    def __post_init__(self) -> None:
        for name in (
            "artifact_id",
            "pack_id",
            "pack_revision",
            "ontology_revision",
            "knowledge_release",
            "logic_revision",
            "context_revision",
            "ontology_digest",
            "execution_model_digest",
            "rule_digest",
            "context_digest",
            "mapping_digest",
            "source_manifest_digest",
            "build_digest",
            "protocol_version",
            "compiler_version",
        ):
            object.__setattr__(self, name, _text(getattr(self, name), name))
        for name in ("policy_digest", "guardrail_digest"):
            object.__setattr__(self, name, str(getattr(self, name) or "").strip())
        object.__setattr__(self, "context_block_ids", _tuple_text(self.context_block_ids))
        object.__setattr__(self, "guardrail_ids", _tuple_text(self.guardrail_ids))
        status = _text(self.status, "status").lower()
        if status not in {"draft", "built", "verified", "released", "rolled_back"}:
            raise ValueError("unsupported artifact status: %s" % status)
        object.__setattr__(self, "status", status)
        object.__setattr__(
            self,
            "created_at",
            str(self.created_at or datetime.now(timezone.utc).isoformat()),
        )
        object.__setattr__(self, "metadata", dict(self.metadata or {}))
        object.__setattr__(self, "package", dict(self.package or {}))

    def digest_payload(self) -> dict[str, Any]:
        """Return the deterministic content covered by ``build_digest``.

        ``artifact_id`` is derived from this payload and is therefore not
        included (otherwise generating the id would be circular).  Status and
        creation time are mutable release metadata and are also excluded.
        """

        return {
            "schema_version": ARTIFACT_SCHEMA,
            "pack_id": self.pack_id,
            "pack_revision": self.pack_revision,
            "ontology_revision": self.ontology_revision,
            "knowledge_release": self.knowledge_release,
            "logic_revision": self.logic_revision,
            "context_revision": self.context_revision,
            "ontology_digest": self.ontology_digest,
            "execution_model_digest": self.execution_model_digest,
            "rule_digest": self.rule_digest,
            "context_digest": self.context_digest,
            "mapping_digest": self.mapping_digest,
            "source_manifest_digest": self.source_manifest_digest,
            "context_block_ids": list(self.context_block_ids),
            "guardrail_ids": list(self.guardrail_ids),
            "protocol_version": self.protocol_version,
            "compiler_version": self.compiler_version,
            "metadata": _canonical(self.metadata),
            "package": _canonical(self.package),
            "policy_digest": self.policy_digest,
            "guardrail_digest": self.guardrail_digest,
        }

    def payload(self) -> dict[str, Any]:
        """Return the stable artifact fields used by the wire manifest."""

        payload = dict(self.digest_payload())
        payload["artifact_id"] = self.artifact_id
        return payload

    @property
    def computed_digest(self) -> str:
        """Recompute the content digest from the artifact manifest."""

        return _digest(self.digest_payload())

    @property
    def digest(self) -> str:
        return self.build_digest

    @property
    def artifact_digest(self) -> str:
        return self.build_digest

    @property
    def expected_artifact_id(self) -> str:
        return "artifact:%s:%s:%s" % (
            self.pack_id,
            self.pack_revision,
            self.digest[:16],
        )

    def to_dict(self) -> dict[str, Any]:
        payload = dict(self.payload())
        payload.update(
            {
                "kind": "inference_machine_artifact",
                "build_digest": self.build_digest,
                "status": self.status,
                "created_at": self.created_at,
                "artifact_digest": self.build_digest,
            }
        )
        return payload

    def to_json(self, **kwargs: Any) -> str:
        options = {"ensure_ascii": False, "sort_keys": True, "indent": 2}
        options.update(kwargs)
        return json.dumps(self.to_dict(), **options)

    @classmethod
    def from_dict(cls, payload: Mapping[str, Any]) -> "InferenceMachineArtifact":
        if not isinstance(payload, Mapping):
            raise TypeError("artifact payload must be a mapping")
        data = dict(payload)
        schema_version = data.pop("schema_version", ARTIFACT_SCHEMA)
        if schema_version != ARTIFACT_SCHEMA:
            raise ValueError("unsupported artifact schema: %s" % schema_version)
        kind = data.pop("kind", "inference_machine_artifact")
        if kind not in {"inference_machine_artifact", "reasoning_package"}:
            raise ValueError("unsupported artifact kind: %s" % kind)
        alias_digest = data.pop("artifact_digest", None)
        if alias_digest and data.get("build_digest") and str(alias_digest) != str(data["build_digest"]):
            raise ValueError("artifact_digest does not match build_digest")
        return cls(**data)

    @classmethod
    def from_json(cls, payload: str) -> "InferenceMachineArtifact":
        return cls.from_dict(json.loads(payload))


# A descriptive alias for callers that prefer the product name.
CognitiveEngineArtifact = InferenceMachineArtifact
# The architecture documents call the generated, loadable unit a
# ``Reasoning Package``.  Keep that vocabulary available without introducing
# a second implementation or serialization format.
ReasoningPackage = InferenceMachineArtifact


@dataclass(frozen=True)
class BuildResult:
    artifact: InferenceMachineArtifact
    validation: ValidationReport
    pack: IndustryPack = field(repr=False, compare=False)

    @property
    def artifact_id(self) -> str:
        return self.artifact.artifact_id

    @property
    def digest(self) -> str:
        return self.artifact.digest

    def to_dict(self) -> dict[str, Any]:
        return {
            "schema_version": "cognitive-engine-build/1.0",
            "artifact": self.artifact.to_dict(),
            "validation": self.validation.to_dict(),
        }


@dataclass(frozen=True)
class TestReport:
    suite_id: str
    artifact_id: str
    passed: bool
    case_count: int
    cases: tuple[Mapping[str, Any], ...] = ()
    mode: str = "contract"
    dataset_id: str = ""
    dataset_revision: str = ""
    dataset_digest: str = ""
    report_digest: str = ""

    def __post_init__(self) -> None:
        object.__setattr__(self, "suite_id", _text(self.suite_id, "suite_id"))
        object.__setattr__(self, "artifact_id", _text(self.artifact_id, "artifact_id"))
        case_count = int(self.case_count)
        if case_count < 0:
            raise ValueError("case_count must be non-negative")
        object.__setattr__(self, "case_count", case_count)
        normalized_cases = []
        for item in (self.cases or ()):
            if not isinstance(item, Mapping):
                raise TypeError("test cases must be mappings")
            normalized_cases.append(dict(item))
        object.__setattr__(self, "cases", tuple(normalized_cases))
        object.__setattr__(self, "mode", _text(self.mode, "mode"))
        for name in ("dataset_id", "dataset_revision", "dataset_digest"):
            object.__setattr__(self, name, str(getattr(self, name) or "").strip())
        if not self.report_digest:
            object.__setattr__(self, "report_digest", self.computed_digest)

    def digest_payload(self) -> dict[str, Any]:
        return {
            "suite_id": self.suite_id,
            "artifact_id": self.artifact_id,
            "passed": self.passed,
            "case_count": self.case_count,
            "cases": self.cases,
            "mode": self.mode,
            "dataset_id": self.dataset_id,
            "dataset_revision": self.dataset_revision,
            "dataset_digest": self.dataset_digest,
        }

    @property
    def computed_digest(self) -> str:
        return _digest(self.digest_payload())

    @property
    def digest(self) -> str:
        return self.report_digest

    def to_dict(self) -> dict[str, Any]:
        return {
            "schema_version": "cognitive-engine-test/1.0",
            "suite_id": self.suite_id,
            "artifact_id": self.artifact_id,
            "passed": self.passed,
            "case_count": self.case_count,
            "cases": [_canonical(item) for item in self.cases],
            "mode": self.mode,
            "dataset_id": self.dataset_id,
            "dataset_revision": self.dataset_revision,
            "dataset_digest": self.dataset_digest,
            "report_digest": self.report_digest,
        }


@dataclass(frozen=True)
class VerificationReport:
    artifact_id: str
    eligible: bool
    checks: Mapping[str, Any] = field(default_factory=dict)
    failures: tuple[str, ...] = ()
    validation_digest: str = ""
    test_digest: str = ""
    simulation_digest: str = ""
    report_digest: str = ""

    def __post_init__(self) -> None:
        object.__setattr__(self, "artifact_id", _text(self.artifact_id, "artifact_id"))
        object.__setattr__(self, "checks", dict(self.checks or {}))
        object.__setattr__(self, "failures", _tuple_text(self.failures))
        for name in ("validation_digest", "test_digest", "simulation_digest"):
            object.__setattr__(self, name, str(getattr(self, name) or ""))
        object.__setattr__(self, "eligible", bool(self.eligible) and not self.failures)
        if not self.report_digest:
            object.__setattr__(self, "report_digest", self.computed_digest)

    def digest_payload(self) -> dict[str, Any]:
        return {
            "artifact_id": self.artifact_id,
            "eligible": self.eligible,
            "checks": self.checks,
            "failures": self.failures,
            "validation_digest": self.validation_digest,
            "test_digest": self.test_digest,
            "simulation_digest": self.simulation_digest,
        }

    @property
    def computed_digest(self) -> str:
        return _digest(self.digest_payload())

    @property
    def digest(self) -> str:
        return self.report_digest

    def to_dict(self) -> dict[str, Any]:
        return {
            "schema_version": "cognitive-engine-verification/1.0",
            "artifact_id": self.artifact_id,
            "eligible": self.eligible,
            "checks": _canonical(self.checks),
            "failures": list(self.failures),
            "validation_digest": self.validation_digest,
            "test_digest": self.test_digest,
            "simulation_digest": self.simulation_digest,
            "report_digest": self.report_digest,
        }


class CognitiveFactory:
    """Compile and govern portable reasoning-machine artifacts.

    ``build -> validate/test/simulate -> verify -> release`` is intentionally
    explicit.  A failed gate never changes the active release and this class
    never starts an Agent Harness or executes an external action.
    """

    factory_version = FACTORY_VERSION

    def __init__(
        self,
        data_root: Optional[Union[str, Path]] = None,
        *,
        release_registry: Optional[ReleaseRegistry] = None,
        dataset_registry: Optional[DatasetRegistry] = None,
        context_policy: Optional[ContextPolicy] = None,
        guardrails: Optional[GuardrailEngine] = None,
    ) -> None:
        self.data_root = Path(data_root).resolve() if data_root is not None else None
        self.release_registry = release_registry or ReleaseRegistry()
        self.dataset_registry = dataset_registry or DatasetRegistry()
        self.context_policy = context_policy or ContextPolicy()
        self.guardrails = guardrails or GuardrailEngine.default()
        self._packs: dict[str, IndustryPack] = {}
        self._builds: dict[str, BuildResult] = {}
        self._validations: dict[str, ValidationReport] = {}
        self._tests: dict[str, TestReport] = {}
        self._simulations: dict[str, dict[str, Any]] = {}
        self._verifications: dict[str, VerificationReport] = {}

    # ------------------------------------------------------------------
    # AI authoring: generate a reviewable primitive draft
    # ------------------------------------------------------------------
    def generate_primitives(
        self,
        request: str,
        *,
        materials: Sequence[Mapping[str, Any]] = (),
        model: Any = None,
        base_revision: str = "",
        draft_id: str | None = None,
    ) -> PrimitiveDraft:
        """Generate candidate primitive changes without mutating a pack.

        The model boundary is deliberately a callable supplied by the host.
        This keeps provider credentials and network policy outside the Factory
        while making the generated result a normal, reviewable artifact.
        """

        return PrimitiveGenerator().generate(
            request,
            materials=materials,
            model=model,
            base_revision=base_revision,
            draft_id=draft_id,
        )

    @staticmethod
    def validate_primitive_draft(draft: PrimitiveDraft) -> PrimitiveDraftReport:
        return validate_draft(draft)

    @staticmethod
    def save_primitive_draft(draft: PrimitiveDraft, path: str | Path) -> Path:
        target = Path(path)
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_text(draft.to_json() + "\n", encoding="utf-8")
        return target

    @staticmethod
    def load_primitive_draft(path: str | Path) -> PrimitiveDraft:
        from .authoring import PrimitiveDraft

        return PrimitiveDraft.from_mapping(json.loads(Path(path).read_text(encoding="utf-8")))

    @staticmethod
    def apply_primitive_draft(
        workspace: PrimitiveWorkspace,
        draft: PrimitiveDraft,
        *,
        require_approved: bool = True,
    ) -> PrimitiveWorkspace:
        return workspace.apply(draft, require_approved=require_approved)

    @staticmethod
    def save_primitive_workspace(workspace: PrimitiveWorkspace, path: str | Path) -> Path:
        target = Path(path)
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_text(workspace.to_json() + "\n", encoding="utf-8")
        return target

    @staticmethod
    def load_primitive_workspace(path: str | Path) -> PrimitiveWorkspace:
        return PrimitiveWorkspace.from_mapping(json.loads(Path(path).read_text(encoding="utf-8")))

    @staticmethod
    def review_primitive_draft(
        draft: PrimitiveDraft,
        *,
        approved: bool,
        reviewer: str,
        note: str = "",
    ) -> PrimitiveDraft:
        """Record the human review decision; compilation remains explicit."""

        reviewer = _text(reviewer, "reviewer")
        if approved:
            report = validate_draft(draft)
            if not report.valid:
                raise FactoryError(
                    "cannot approve invalid primitive draft: %s"
                    % ", ".join(issue.code for issue in report.errors)
                )
        return draft.with_status("approved" if approved else "rejected", reviewer=reviewer, note=note)

    # ------------------------------------------------------------------
    # Pack loading and static validation
    # ------------------------------------------------------------------
    def load_pack(
        self,
        pack_id: str,
        *,
        data_root: Optional[Union[str, Path]] = None,
    ) -> IndustryPack:
        """Load a pack from this Factory root or an explicit solution root."""

        root = data_root if data_root is not None else self.data_root
        pack = load_industry_pack(pack_id, data_root=root)
        self._packs[pack.pack_id] = pack
        return pack

    # ------------------------------------------------------------------
    # Dataset management
    # ------------------------------------------------------------------
    def register_dataset(
        self,
        manifest: Union[DatasetManifest, Mapping[str, Any], str, Path],
        *,
        content: Any = None,
    ) -> DatasetManifest:
        """Register an immutable dataset revision for later test runs."""

        if isinstance(manifest, (str, Path)):
            if content is not None:
                raise ValueError("content cannot be supplied when registering a dataset file")
            return self.dataset_registry.register_file(manifest)
        return self.dataset_registry.register(manifest, content=content)

    def get_dataset(self, dataset_id: str, revision: str) -> DatasetManifest | None:
        return self.dataset_registry.get(dataset_id, revision)

    def list_datasets(self, dataset_id: str | None = None) -> tuple[DatasetManifest, ...]:
        return self.dataset_registry.list(dataset_id)

    def transition_dataset(self, dataset_id: str, revision: str, status: str) -> DatasetManifest:
        return self.dataset_registry.transition(dataset_id, revision, status)

    def _coerce_dataset(self, value: DatasetManifest | Mapping[str, Any]) -> DatasetManifest:
        if isinstance(value, DatasetManifest):
            item = value
        elif isinstance(value, Mapping):
            raw = dict(value.get("dataset", value))
            dataset_id = str(raw.get("dataset_id", raw.get("id", "")) or "").strip()
            revision = str(raw.get("revision", "") or "").strip()
            registered = self.get_dataset(dataset_id, revision) if dataset_id and revision else None
            if registered is not None and not raw.get("content_digest"):
                return registered
            item = DatasetManifest.from_mapping(raw)
        else:
            raise TypeError("dataset must be a DatasetManifest or mapping")
        registered = self.get_dataset(item.dataset_id, item.revision)
        if registered is None:
            raise FactoryError(
                "dataset revision is not registered: %s@%s" % (item.dataset_id, item.revision)
            )
        if registered.content_digest != item.content_digest:
            raise FactoryError("dataset digest does not match the registered revision")
        return registered

    def _coerce_pack(self, value: Union[str, IndustryPack]) -> IndustryPack:
        if isinstance(value, IndustryPack):
            item = value
            updates: dict[str, Any] = {}
            for name in ("journey_templates", "case_workflows", "route_definitions", "rules", "context_types", "context_blocks", "function_manifest", "runtime_resources"):
                current = getattr(item, name, None)
                if current is not None and not isinstance(current, tuple) and not isinstance(current, (str, bytes)):
                    try:
                        updates[name] = tuple(current)
                    except TypeError:
                        pass
            glossary = getattr(item, "glossary", None)
            terms = getattr(glossary, "terms", None)
            if glossary is not None and terms is not None and not isinstance(terms, tuple):
                try:
                    updates["glossary"] = Glossary(tuple(terms))
                except TypeError:
                    pass
            if updates:
                item = replace(item, **updates)
            binding = getattr(item, "runtime_binding", None)
            if binding is not None and not isinstance(binding, Mapping):
                raise TypeError("runtime_binding must be a mapping")
            procedure_qualifier = getattr(item, "procedure_qualifier", None)
            if procedure_qualifier is not None and not isinstance(procedure_qualifier, Mapping):
                raise TypeError("procedure_qualifier must be a mapping")
            self._packs[item.pack_id] = item
            return item
        if isinstance(value, str):
            return self.load_pack(value)
        raise TypeError("pack must be an IndustryPack or pack id")

    @staticmethod
    def _rule_issues(pack: IndustryPack, rules: Optional[Iterable[Any]] = None) -> list[ValidationIssue]:
        issues: list[ValidationIssue] = []
        seen: set[str] = set()
        structured_rules: list[RelationRule] = []
        rules = getattr(pack, "rules", ()) if rules is None else rules
        rules = rules or ()
        if isinstance(rules, (str, bytes)) or not isinstance(rules, Iterable):
            return [ValidationIssue("rules_invalid", "rules must be a sequence", path="rules")]
        for index, row in enumerate(rules):
            path = "rules[%d]" % index
            if not isinstance(row, Mapping):
                issues.append(ValidationIssue("rule_not_mapping", "rule must be an object", path=path))
                continue
            rule_id = str(row.get("id", row.get("rule_id", "")) or "").strip()
            if not rule_id:
                issues.append(ValidationIssue("rule_id_missing", "rule id is required", path=path))
            elif rule_id in seen:
                issues.append(ValidationIssue("duplicate_rule_id", "duplicate rule id: %s" % rule_id, path=path))
            else:
                seen.add(rule_id)
            relation_keys = {"relation_type", "source_class", "target_class"}
            present = relation_keys & set(row)
            if present and present != relation_keys:
                issues.append(
                    ValidationIssue(
                        "relation_rule_incomplete",
                        "structured relation rules require relation_type/source_class/target_class",
                        path=path,
                    )
                )
            elif present == relation_keys:
                try:
                    structured_rules.append(
                        RelationRule(
                            rule_id=rule_id or "rule:%d" % index,
                            name=str(row.get("name") or rule_id or "rule"),
                            relation_type=str(row["relation_type"]),
                            source_class=str(row["source_class"]),
                            target_class=str(row["target_class"]),
                            source_attributes=dict(row.get("source_attributes") or {}),
                        )
                    )
                except (TypeError, ValueError) as exc:
                    issues.append(ValidationIssue("relation_rule_invalid", str(exc), path=path))
        if structured_rules:
            try:
                relation_issues = RelationRuleEngine(pack.tbox, structured_rules).validate()
            except Exception as exc:
                relation_issues = [str(exc)]
            for issue in relation_issues:
                issues.append(ValidationIssue("relation_rule_invalid", issue))
        return issues

    @staticmethod
    def _context_block_issues(pack: IndustryPack, blocks: Optional[Iterable[Any]] = None) -> list[ValidationIssue]:
        issues: list[ValidationIssue] = []
        seen: set[str] = set()
        allowed_types = {
            "case",
            "journey",
            "tool",
            "rule_policy",
            "workflow",
            "knowledge",
            "memory",
            "glossary",
            "response",
        }
        blocks = getattr(pack, "context_blocks", ()) if blocks is None else blocks
        blocks = blocks or ()
        if isinstance(blocks, (str, bytes)) or not isinstance(blocks, Iterable):
            return [ValidationIssue("context_blocks_invalid", "context_blocks must be a sequence", path="context_blocks")]
        for index, block in enumerate(blocks):
            path = "context_blocks[%d]" % index
            if not isinstance(block, ContextBlock):
                issues.append(
                    ValidationIssue(
                        "context_block_invalid",
                        "context block must be a ContextBlock",
                        path=path,
                    )
                )
                continue
            block_id = str(block.block_id or "").strip()
            if block_id in seen:
                issues.append(ValidationIssue("duplicate_context_block_id", "duplicate block id: %s" % block_id, path=path))
            seen.add(block_id)
            if block.context_type not in allowed_types:
                issues.append(ValidationIssue("unknown_context_type", "unsupported context type: %s" % block.context_type, path=path))
            if not block.provenance:
                severity = "warning" if block.status not in {"active", "approved"} else "error"
                issues.append(ValidationIssue("context_provenance_missing", "active context block needs provenance", severity=severity, path=path))
        return issues

    @staticmethod
    def _function_manifest_issues(
        pack: IndustryPack,
        functions: Optional[Iterable[Any]] = None,
    ) -> list[ValidationIssue]:
        """Validate declarations while keeping implementation binding external."""

        issues: list[ValidationIssue] = []
        seen: set[str] = set()
        functions = getattr(pack, "function_manifest", ()) if functions is None else functions
        functions = functions or ()
        if isinstance(functions, (str, bytes)) or not isinstance(functions, Iterable):
            return [ValidationIssue("function_manifest_invalid", "function_manifest must be a sequence", path="function_manifest")]
        for index, row in enumerate(functions):
            path = "function_manifest[%d]" % index
            if not isinstance(row, Mapping):
                issues.append(ValidationIssue("function_not_mapping", "function declaration must be an object", path=path))
                continue
            function_id = str(row.get("id", row.get("function_id", "")) or "").strip()
            if not function_id:
                issues.append(ValidationIssue("function_id_missing", "function id is required", path=path))
            elif function_id in seen:
                issues.append(ValidationIssue("duplicate_function_id", "duplicate function id: %s" % function_id, path=path))
            else:
                seen.add(function_id)
            entrypoint = row.get("entrypoint")
            if entrypoint is not None and not isinstance(entrypoint, str):
                issues.append(ValidationIssue("function_entrypoint_invalid", "entrypoint must be a string", path=path))
        return issues

    @staticmethod
    def _case_workflow_issues(workflows: Iterable[Any]) -> list[ValidationIssue]:
        issues: list[ValidationIssue] = []
        seen_types: set[str] = set()
        for index, workflow in enumerate(workflows):
            path = "case_workflows[%d]" % index
            if not isinstance(workflow, Mapping):
                issues.append(ValidationIssue("case_workflow_invalid", "case workflow must be an object", path=path))
                continue
            case_type_id = str(workflow.get("case_type_id") or "").strip()
            initial_state = str(workflow.get("initial_state") or "").strip()
            states = workflow.get("states") or []
            transitions = workflow.get("transitions") or []
            if not case_type_id:
                issues.append(ValidationIssue("case_type_id_missing", "case_type_id is required", path=path))
            elif case_type_id in seen_types:
                issues.append(ValidationIssue("duplicate_case_type_id", "duplicate case_type_id: %s" % case_type_id, path=path))
            seen_types.add(case_type_id)
            if not isinstance(states, (list, tuple)) or not states:
                issues.append(ValidationIssue("case_states_empty", "case workflow needs states", path=path))
                state_ids: set[str] = set()
            else:
                state_ids = {
                    str(row.get("state") or row.get("id") or "").strip()
                    for row in states if isinstance(row, Mapping)
                }
                if "" in state_ids:
                    issues.append(ValidationIssue("case_state_id_missing", "every case state needs an id", path=path))
                    state_ids.discard("")
                if len(state_ids) != len(states):
                    issues.append(ValidationIssue("duplicate_case_state", "case state ids must be unique", path=path))
            if initial_state not in state_ids:
                issues.append(ValidationIssue("case_initial_state_invalid", "initial_state must reference a declared state", path=path))
            if not isinstance(transitions, (list, tuple)):
                issues.append(ValidationIssue("case_transitions_invalid", "transitions must be an array", path=path))
            else:
                for transition_index, transition in enumerate(transitions):
                    transition_path = "%s.transitions[%d]" % (path, transition_index)
                    if not isinstance(transition, Mapping):
                        issues.append(ValidationIssue("case_transition_invalid", "transition must be an object", path=transition_path))
                        continue
                    source = str(transition.get("from") or "").strip()
                    target = str(transition.get("to") or "").strip()
                    if source not in state_ids or target not in state_ids:
                        issues.append(ValidationIssue("case_transition_state_unknown", "transition states must be declared", path=transition_path))
            # A case workflow may also carry the lifecycle semantics for a
            # Journey-backed decision engine.  Keep this validation at the
            # Factory boundary so a malformed subject/object mapping cannot
            # be published as a runnable package.
            journey = workflow.get("journey_definition")
            if journey is not None:
                journey_path = "%s.journey_definition" % path
                if not isinstance(journey, Mapping):
                    issues.append(ValidationIssue("journey_definition_invalid", "journey_definition must be an object", path=journey_path))
                    continue
                for field_name in ("journey_id", "journey_type", "subject_type", "tracked_object_type", "identity_rule"):
                    if not str(journey.get(field_name) or "").strip():
                        issues.append(ValidationIssue(
                            "journey_definition_field_missing",
                            "%s is required" % field_name,
                            path="%s.%s" % (journey_path, field_name),
                        ))
                lifecycle_states = journey.get("states") or []
                if not isinstance(lifecycle_states, (list, tuple)) or not lifecycle_states:
                    issues.append(ValidationIssue(
                        "journey_states_empty",
                        "journey_definition.states must contain at least one state",
                        path="%s.states" % journey_path,
                    ))
                else:
                    journey_state_ids = {
                        str(row.get("state") or row.get("id") or "").strip()
                        for row in lifecycle_states if isinstance(row, Mapping)
                    }
                    if "" in journey_state_ids or len(journey_state_ids) != len(lifecycle_states):
                        issues.append(ValidationIssue(
                            "journey_state_invalid",
                            "journey definition state ids must be present and unique",
                            path="%s.states" % journey_path,
                        ))
                    journey_transitions = journey.get("transitions") or []
                    if not isinstance(journey_transitions, (list, tuple)):
                        issues.append(ValidationIssue(
                            "journey_transitions_invalid",
                            "journey_definition.transitions must be an array",
                            path="%s.transitions" % journey_path,
                        ))
                    else:
                        for transition_index, transition in enumerate(journey_transitions):
                            transition_path = "%s.transitions[%d]" % (journey_path, transition_index)
                            if not isinstance(transition, Mapping):
                                issues.append(ValidationIssue(
                                    "journey_transition_invalid",
                                    "journey transition must be an object",
                                    path=transition_path,
                                ))
                                continue
                            source = str(transition.get("from") or "").strip()
                            target = str(transition.get("to") or "").strip()
                            if source not in journey_state_ids or target not in journey_state_ids:
                                issues.append(ValidationIssue(
                                    "journey_transition_state_unknown",
                                    "journey transition states must be declared",
                                    path=transition_path,
                                ))
                outcome = journey.get("outcome_def")
                if not isinstance(outcome, Mapping) or not str(outcome.get("terminal_object_type") or "").strip():
                    issues.append(ValidationIssue(
                        "journey_outcome_invalid",
                        "journey_definition.outcome_def must declare terminal_object_type",
                        path="%s.outcome_def" % journey_path,
                    ))
        return issues

    @staticmethod
    def _procedure_qualifier_issues(catalog: Any) -> list[ValidationIssue]:
        """Validate the bounded procedure qualifier ontology.

        A procedure may narrow a WorkItem, but cannot name departments,
        assign roles, or embed an executable Workflow.
        """

        if not catalog:
            return []
        if not isinstance(catalog, Mapping):
            return [ValidationIssue(
                "procedure_qualifier_invalid",
                "procedure_qualifier must be an object",
                path="procedure_qualifier",
            )]
        issues: list[ValidationIssue] = []
        if str(catalog.get("default_mode") or "").strip() not in {"off", "shadow", "active"}:
            issues.append(ValidationIssue(
                "procedure_qualifier_mode_invalid",
                "default_mode must be off, shadow or active",
                path="procedure_qualifier.default_mode",
            ))
        groups = catalog.get("groups") or []
        procedures = catalog.get("procedures") or []
        if not isinstance(groups, (list, tuple)):
            issues.append(ValidationIssue(
                "procedure_groups_invalid", "groups must be an array",
                path="procedure_qualifier.groups",
            ))
            groups = []
        if not isinstance(procedures, (list, tuple)):
            issues.append(ValidationIssue(
                "procedure_definitions_invalid", "procedures must be an array",
                path="procedure_qualifier.procedures",
            ))
            procedures = []
        group_ids: set[str] = set()
        for index, row in enumerate(groups):
            path = "procedure_qualifier.groups[%d]" % index
            if not isinstance(row, Mapping):
                issues.append(ValidationIssue("procedure_group_invalid", "group must be an object", path=path))
                continue
            group_id = str(row.get("group_id") or "").strip()
            if not group_id:
                issues.append(ValidationIssue("procedure_group_id_missing", "group_id is required", path=path))
            elif group_id in group_ids:
                issues.append(ValidationIssue("duplicate_procedure_group", "duplicate group_id: %s" % group_id, path=path))
            group_ids.add(group_id)
        procedure_ids: set[str] = set()
        forbidden = {"unit", "units", "department", "departments", "lead", "co", "workflow", "steps"}
        for index, row in enumerate(procedures):
            path = "procedure_qualifier.procedures[%d]" % index
            if not isinstance(row, Mapping):
                issues.append(ValidationIssue("procedure_definition_invalid", "procedure must be an object", path=path))
                continue
            procedure_id = str(row.get("procedure_id") or "").strip()
            group_id = str(row.get("group_id") or "").strip()
            triggers = row.get("triggers") or []
            if not procedure_id:
                issues.append(ValidationIssue("procedure_id_missing", "procedure_id is required", path=path))
            elif procedure_id in procedure_ids:
                issues.append(ValidationIssue("duplicate_procedure", "duplicate procedure_id: %s" % procedure_id, path=path))
            procedure_ids.add(procedure_id)
            if group_id not in group_ids:
                issues.append(ValidationIssue("procedure_group_unknown", "group_id must reference a declared group", path=path))
            if not str(row.get("process_stage") or "").strip():
                issues.append(ValidationIssue("procedure_stage_missing", "process_stage is required", path=path))
            if not str(row.get("authority_stage") or "").strip():
                issues.append(ValidationIssue("procedure_authority_stage_missing", "authority_stage is required", path=path))
            if not isinstance(triggers, (list, tuple)) or not any(str(value or "").strip() for value in triggers):
                issues.append(ValidationIssue("procedure_triggers_empty", "triggers must contain source surfaces", path=path))
            leaked = sorted(forbidden & {str(key).lower() for key in row})
            if leaked:
                issues.append(ValidationIssue(
                    "procedure_role_mapping_forbidden",
                    "procedure cannot contain organization, role or workflow fields: %s" % ", ".join(leaked),
                    path=path,
                ))
        return issues

    def validate(
        self,
        pack: Union[str, IndustryPack],
        *,
        strict: bool = False,
    ) -> ValidationReport:
        """Validate a pack without constructing a live ABOX runtime.

        ``strict=True`` keeps the convenient report return value but raises a
        ``ConfigurationError`` after the report has been recorded when errors
        exist.  The default is report-only, which is useful for control-plane
        UIs and CI annotations.
        """

        target_id = str(pack if isinstance(pack, str) else getattr(pack, "pack_id", "pack"))
        try:
            item = self._coerce_pack(pack)
        except Exception as exc:
            report = ValidationReport(
                target_id=target_id,
                valid=False,
                issues=(ValidationIssue("pack_load_error", str(exc)),),
                checks={"pack_loaded": False},
            )
            self._validations[target_id] = report
            if strict:
                raise ConfigurationError(str(exc)) from exc
            return report

        issues: list[ValidationIssue] = []
        tbox = getattr(item, "tbox", None)
        classes = getattr(tbox, "classes", None)
        relations = getattr(tbox, "relations", None)
        templates = getattr(item, "journey_templates", ())
        case_workflows = getattr(item, "case_workflows", ())
        rules = getattr(item, "rules", ())
        blocks = getattr(item, "context_blocks", ())
        functions = getattr(item, "function_manifest", ())
        routes = getattr(item, "route_definitions", ())
        resources = getattr(item, "runtime_resources", ())
        runtime_binding = getattr(item, "runtime_binding", {})
        procedure_qualifier = getattr(item, "procedure_qualifier", {})
        mappings = getattr(item, "mappings", None)
        if not isinstance(classes, Mapping):
            issues.append(ValidationIssue("tbox_invalid", "pack.tbox.classes must be a mapping", path="tbox"))
            classes = {}
        if not isinstance(relations, Mapping):
            issues.append(ValidationIssue("tbox_invalid", "pack.tbox.relations must be a mapping", path="tbox"))
            relations = {}
        for key, spec in list(classes.items()):
            if not isinstance(spec, ClassSpec) or str(spec.class_id) != str(key):
                issues.append(ValidationIssue("tbox_class_invalid", "TBox class entry is invalid", path="tbox.classes.%s" % key))
        for key, spec in list(relations.items()):
            if not isinstance(spec, RelationSpec) or str(spec.relation_type) != str(key):
                issues.append(ValidationIssue("tbox_relation_invalid", "TBox relation entry is invalid", path="tbox.relations.%s" % key))
        if templates is None or isinstance(templates, (str, bytes)) or not isinstance(templates, Iterable):
            issues.append(ValidationIssue("journey_templates_invalid", "journey_templates must be a sequence", path="journey_templates"))
            templates = ()
        else:
            templates = tuple(templates)
        if case_workflows is None or isinstance(case_workflows, (str, bytes)) or not isinstance(case_workflows, Iterable):
            issues.append(ValidationIssue("case_workflows_invalid", "case_workflows must be a sequence", path="case_workflows"))
            case_workflows = ()
        else:
            case_workflows = tuple(case_workflows)
        if rules is None or isinstance(rules, (str, bytes)) or not isinstance(rules, Iterable):
            issues.append(ValidationIssue("rules_invalid", "rules must be a sequence", path="rules"))
            rules = ()
        else:
            rules = tuple(rules)
        if blocks is None or isinstance(blocks, (str, bytes)) or not isinstance(blocks, Iterable):
            issues.append(ValidationIssue("context_blocks_invalid", "context_blocks must be a sequence", path="context_blocks"))
            blocks = ()
        else:
            blocks = tuple(blocks)
        checks: dict[str, Any] = {
            "pack_loaded": True,
            "pack_id_present": bool(str(getattr(item, "pack_id", "")).strip()),
            "revision_present": bool(str(getattr(item, "revision", "")).strip()),
            "tbox_classes": len(classes),
            "tbox_relations": len(relations),
            "journey_template_count": len(templates),
            "case_workflow_count": len(case_workflows),
            "rule_count": len(rules),
            "context_block_count": len(blocks),
            "function_count": len(functions) if isinstance(functions, Iterable) and not isinstance(functions, (str, bytes)) else 0,
            "route_count": len(routes) if isinstance(routes, Iterable) and not isinstance(routes, (str, bytes)) else 0,
            "runtime_resource_count": len(resources) if isinstance(resources, Iterable) and not isinstance(resources, (str, bytes)) else 0,
            "mapping_count": len(mappings) if isinstance(mappings, Mapping) else 0,
            "runtime_binding_present": bool(runtime_binding),
            "procedure_group_count": len((procedure_qualifier or {}).get("groups") or []) if isinstance(procedure_qualifier, Mapping) else 0,
            "procedure_definition_count": len((procedure_qualifier or {}).get("procedures") or []) if isinstance(procedure_qualifier, Mapping) else 0,
            "abox_excluded": True,
        }
        artifact_definition_fields = {
            "rules": rules,
            "glossary": getattr(getattr(item, "glossary", None), "terms", ()),
            "mappings": mappings,
            "journey_templates": templates,
            "case_workflows": case_workflows,
            "route_definitions": routes,
            "context_types": getattr(item, "context_types", ()),
            "context_blocks": blocks,
            "function_manifest": functions,
            "runtime_binding": runtime_binding,
            "runtime_resources": resources,
            "procedure_qualifier": procedure_qualifier,
        }
        forbidden_paths = [
            path
            for field_name, value in artifact_definition_fields.items()
            for path in _forbidden_artifact_paths(
                _canonical(value), path=field_name
            )
        ]
        checks["answer_side_fields_absent"] = not forbidden_paths
        if forbidden_paths:
            issues.extend(
                ValidationIssue(
                    "answer_side_field_forbidden",
                    "pack definitions cannot contain evaluation answer fields: %s"
                    % path,
                    path=path,
                )
                for path in forbidden_paths
            )
        if not checks["pack_id_present"]:
            issues.append(ValidationIssue("pack_id_missing", "pack id is required", path="pack_id"))
        if not checks["revision_present"]:
            issues.append(ValidationIssue("pack_revision_missing", "pack revision is required", path="revision"))
        if not classes:
            issues.append(ValidationIssue("tbox_empty", "TBox must define at least one class", path="tbox"))
        if not relations:
            issues.append(ValidationIssue("tbox_relations_empty", "TBox must define at least one relation", path="tbox", severity="warning"))
        if not templates and not case_workflows:
            issues.append(ValidationIssue("execution_model_empty", "at least one Journey template or case workflow is required", path="execution_model"))
        for index, template in enumerate(templates):
            try:
                template_issues = validate_template(template)
            except Exception as exc:
                template_issues = [str(exc)]
            for code in template_issues:
                issues.append(ValidationIssue("journey_template_invalid", code, path="journey_templates[%d]" % index))
        issues.extend(self._case_workflow_issues(case_workflows))
        issues.extend(self._rule_issues(item, rules=rules))
        issues.extend(self._context_block_issues(item, blocks=blocks))
        issues.extend(self._function_manifest_issues(item, functions=functions))
        issues.extend(self._procedure_qualifier_issues(procedure_qualifier))
        if isinstance(routes, (str, bytes)) or not isinstance(routes, Iterable):
            issues.append(ValidationIssue("route_definitions_invalid", "route_definitions must be a sequence", path="route_definitions"))
        else:
            seen_routes: set[str] = set()
            for index, route in enumerate(routes):
                if not isinstance(route, Mapping):
                    issues.append(ValidationIssue("route_definition_invalid", "route definition must be an object", path="route_definitions[%d]" % index))
                    continue
                route_id = str(route.get("route_id", route.get("id", "")) or "").strip()
                journey_id = str(route.get("journey_id", "") or "").strip()
                case_type_id = str(route.get("case_type_id", "") or "").strip()
                if not route_id:
                    issues.append(ValidationIssue("route_id_missing", "route id is required", path="route_definitions[%d]" % index))
                elif route_id in seen_routes:
                    issues.append(ValidationIssue("duplicate_route_id", "duplicate route id: %s" % route_id, path="route_definitions[%d]" % index))
                seen_routes.add(route_id)
                if bool(journey_id) == bool(case_type_id):
                    issues.append(ValidationIssue("route_owner_invalid", "route requires exactly one of journey_id or case_type_id", path="route_definitions[%d]" % index))
        if isinstance(resources, (str, bytes)) or not isinstance(resources, Iterable):
            issues.append(ValidationIssue("runtime_resources_invalid", "runtime_resources must be a sequence", path="runtime_resources"))
        else:
            seen_resources: set[str] = set()
            for index, resource in enumerate(resources):
                if not isinstance(resource, Mapping):
                    issues.append(ValidationIssue("runtime_resource_invalid", "runtime resource must be an object", path="runtime_resources[%d]" % index))
                    continue
                resource_id = str(resource.get("resource_id", resource.get("id", "")) or "").strip()
                if not resource_id:
                    issues.append(ValidationIssue("runtime_resource_id_missing", "runtime resource id is required", path="runtime_resources[%d]" % index))
                elif resource_id in seen_resources:
                    issues.append(ValidationIssue("duplicate_runtime_resource_id", "duplicate runtime resource id: %s" % resource_id, path="runtime_resources[%d]" % index))
                seen_resources.add(resource_id)
        if runtime_binding and not isinstance(runtime_binding, Mapping):
            issues.append(ValidationIssue("runtime_binding_invalid", "runtime_binding must be a mapping", path="runtime_binding"))
        if not isinstance(mappings, Mapping):
            issues.append(ValidationIssue("mappings_invalid", "source mappings must be a mapping", path="mappings"))

        report = ValidationReport(
            target_id=item.pack_id,
            valid=not any(issue.severity == "error" for issue in issues),
            issues=tuple(issues),
            checks=checks,
        )
        self._validations[item.pack_id] = report
        if strict and not report.valid:
            codes = ", ".join(issue.code for issue in report.errors)
            raise ConfigurationError("pack validation failed: %s" % codes)
        return report

    # ------------------------------------------------------------------
    # Deterministic build / artifact generation
    # ------------------------------------------------------------------
    @staticmethod
    def _tbox_payload(pack: IndustryPack) -> dict[str, Any]:
        payload = {
            "classes": [
                {
                    "id": spec.class_id,
                    "parent": spec.parent_id,
                    "attributes": list(spec.attributes),
                }
                for spec in pack.tbox.classes.values()
            ],
            "relations": [
                {
                    "id": spec.relation_type,
                    "domain": spec.domain,
                    "range": spec.range,
                    "transitive": spec.transitive,
                }
                for spec in pack.tbox.relations.values()
            ],
        }
        if getattr(pack, "procedure_qualifier", None):
            payload["procedure_qualifier"] = _canonical(pack.procedure_qualifier)
        return payload

    @staticmethod
    def _journey_payload(pack: IndustryPack) -> list[dict[str, Any]]:
        return [
            {
                "journey_type": template.journey_type,
                "stages": [
                    {
                        "stage_code": stage.stage_code,
                        "name": stage.name,
                        "sequence": stage.sequence,
                        "steps": [
                            {
                                "step_id": step.step_id,
                                "name": step.name,
                                "stage_code": step.stage_code,
                                "sequence": step.sequence,
                                "required": step.required,
                                "next_steps": list(step.next_steps),
                            }
                            for step in stage.steps
                        ],
                    }
                    for stage in template.stages
                ],
            }
            for template in pack.journey_templates
        ]

    @staticmethod
    def _source_manifest(pack: IndustryPack) -> dict[str, Any]:
        """Return a safe, content-addressed source manifest.

        Only pack routing metadata and hashes of declared files are retained;
        credentials or arbitrary source-file contents never cross into the
        artifact.  The loaded ontology/knowledge definitions are carried in
        the separate ``package`` field below.
        """

        fallback = {"pack_id": pack.pack_id, "revision": pack.revision}
        if pack.data_dir is None:
            return {"manifest": fallback, "files": []}
        root = Path(pack.data_dir).resolve()
        manifest_path = root / "pack.json"
        if not manifest_path.is_file():
            return {"manifest": fallback, "files": []}
        try:
            raw = json.loads(manifest_path.read_text(encoding="utf-8"))
        except (OSError, ValueError):
            raw = fallback
        if not isinstance(raw, Mapping):
            raw = fallback
        # Keep the fields that determine how the pack is assembled.  Unknown
        # manifest keys are intentionally ignored to avoid leaking secrets.
        manifest = {
            key: _canonical(raw.get(key))
            for key in (
                "schema_version",
                "pack_id",
                "label",
                "revision",
                "tbox_dir",
                "journey_templates",
                "case_workflow_files",
                "route_definition_files",
                "knowledge_files",
                "mapping_files",
                "function_manifest_files",
                "runtime_resource_files",
                "procedure_qualifier_file",
                "runtime_binding",
            )
            if key in raw
        }
        manifest.setdefault("pack_id", pack.pack_id)
        manifest.setdefault("revision", pack.revision)
        declared = []
        for key in ("tbox_dir", "journey_templates", "case_workflow_files", "route_definition_files", "knowledge_files", "mapping_files", "function_manifest_files", "runtime_resource_files", "procedure_qualifier_file"):
            value = raw.get(key)
            values = value if isinstance(value, (list, tuple)) else ([value] if value else [])
            declared.extend(str(item) for item in values)
        files: list[dict[str, str]] = []
        for relative in sorted(set(declared)):
            candidate = (root / relative).resolve()
            try:
                candidate.relative_to(root)
            except ValueError:
                continue
            if candidate.is_file():
                files.append({"path": str(candidate.relative_to(root)), "sha256": hashlib.sha256(candidate.read_bytes()).hexdigest()})
            elif candidate.is_dir():
                for child in sorted(path for path in candidate.rglob("*") if path.is_file()):
                    files.append({"path": str(child.relative_to(root)), "sha256": hashlib.sha256(child.read_bytes()).hexdigest()})
        return {"manifest": manifest, "files": files}

    @classmethod
    def _source_manifest_digest(cls, pack: IndustryPack) -> str:
        return _digest(cls._source_manifest(pack))

    @staticmethod
    def _policy_payload(
        policy: ContextPolicy,
        guardrails: GuardrailEngine,
    ) -> dict[str, Any]:
        guardrail_ids = {"idempotency_required"}
        if guardrails.require_authentication:
            guardrail_ids.add("authenticated_before_mutation")
        guardrail_ids.update(item.guardrail_id for item in guardrails.guardrails)
        return {
            "context_policy": _canonical(asdict(policy)),
            "require_authentication": guardrails.require_authentication,
            "guardrails": [_canonical(item.to_dict()) for item in guardrails.guardrails],
            "guardrail_ids": sorted(guardrail_ids),
        }

    @classmethod
    def _package_payload(
        cls,
        pack: IndustryPack,
        *,
        tbox_payload: Mapping[str, Any],
        journey_payload: Sequence[Mapping[str, Any]],
        case_workflow_payload: Sequence[Mapping[str, Any]],
        route_payload: Sequence[Mapping[str, Any]],
        rules_payload: Sequence[Mapping[str, Any]],
        context_payload: Sequence[Mapping[str, Any]],
        mapping_payload: Mapping[str, Any],
        function_payload: Sequence[Mapping[str, Any]],
        runtime_resources: Sequence[Mapping[str, Any]],
        source_manifest: Mapping[str, Any],
        policy_payload: Mapping[str, Any],
    ) -> dict[str, Any]:
        """Build the portable Reasoning Package definition payload."""

        return {
            "schema_version": "cognitive-reasoning-package/2.0",
            "manifest": {
                "pack_id": pack.pack_id,
                "label": pack.label,
                "revision": pack.revision,
                "protocol_version": PROTOCOL_VERSION,
                "artifact_kind": "reasoning_package",
            },
            "ontology": _canonical(tbox_payload),
            "journey_templates": _canonical(journey_payload),
            "case_workflows": _canonical(case_workflow_payload),
            "route_definitions": _canonical(route_payload),
            "knowledge": {
                "rules": _canonical(rules_payload),
                "glossary_terms": _canonical(getattr(pack.glossary, "terms", ())),
                "context_types": _canonical(getattr(pack, "context_types", ())),
                "context_blocks": _canonical(context_payload),
            },
            "logic": {
                "execution_mode": "deterministic_declarative",
                "relation_rules": _canonical(rules_payload),
            },
            "sources": {
                "mappings": _canonical(mapping_payload),
                "manifest": _canonical(source_manifest),
            },
            "functions": _canonical(function_payload),
            "runtime_binding": _canonical(getattr(pack, "runtime_binding", {}) or {}),
            "runtime_resources": _canonical(runtime_resources),
            "policy": _canonical(policy_payload),
            "schemas": {
                "request": {
                    "required": ["protocol_version", "request_id", "artifact_id", "subject"],
                    "properties": {
                        "protocol_version": "string",
                        "request_id": "string",
                        "artifact_id": "string",
                        "subject": {"kind": "journey|routing_case", "id": "string"},
                        "journey_id": "string|null",
                        "case_id": "string|null",
                    },
                },
                "result": {
                    "required": ["protocol_version", "request_id", "status", "artifact_id"],
                    "properties": {
                        "status": "string",
                        "proof": "array",
                        "evidence_refs": "array",
                        "action_proposals": "array",
                        "trace_ref": "string|null",
                    },
                },
            },
            # The factory can run supplied sealed cases, but never embeds
            # evaluation Gold or live ABox state in a production artifact.
            "tests": {
                "supported_suites": ["contract", "unit", "simulation", "context", "smoke"],
                "sealed_cases_included": False,
            },
        }

    def build(
        self,
        pack: Union[str, IndustryPack],
        *,
        revision: Optional[str] = None,
    ) -> BuildResult:
        """Compile a validated pack into an immutable artifact description."""

        item = self._coerce_pack(pack)
        requested_revision = str(revision).strip() if revision is not None else ""
        if revision is not None and not requested_revision:
            raise ValueError("revision must not be blank")
        # A caller may produce a deliberate revision override (for example a
        # CI build number), but the BuildResult must carry that same revision;
        # otherwise runtime metadata and the artifact would disagree.
        if requested_revision and requested_revision != str(item.revision or ""):
            item = replace(item, revision=requested_revision)
        validation = self.validate(item)
        if not validation.valid:
            codes = ", ".join(issue.code for issue in validation.errors)
            raise ConfigurationError("cannot build invalid pack %s: %s" % (item.pack_id, codes))

        pack_revision = _text(item.revision or "unversioned", "pack_revision")
        tbox_payload = self._tbox_payload(item)
        journey_payload = self._journey_payload(item)
        case_workflow_payload = list(getattr(item, "case_workflows", ()) or ())
        route_payload = list(getattr(item, "route_definitions", ()) or ())
        rules_payload = list(item.rules)
        context_payload = [block.to_dict() for block in item.context_blocks]
        mapping_payload = dict(item.mappings)
        function_payload = list(item.function_manifest)
        runtime_resources = list(getattr(item, "runtime_resources", ()) or ())
        ontology_digest = _digest(tbox_payload)
        execution_model_digest = _digest({
            "journey_templates": journey_payload,
            "case_workflows": case_workflow_payload,
        })
        rule_digest = _digest(rules_payload)
        context_digest = _digest(context_payload)
        mapping_digest = _digest(mapping_payload)
        source_manifest_payload = self._source_manifest(item)
        source_manifest_digest = _digest(source_manifest_payload)
        ontology_revision = "ontology:%s:%s" % (item.pack_id, pack_revision)
        knowledge_release = "knowledge:%s:%s" % (item.pack_id, pack_revision)
        logic_revision = "logic:%s:%s" % (item.pack_id, rule_digest[:16])
        context_revision = "%s@%s" % (item.pack_id, pack_revision)
        guardrail_ids = {"idempotency_required"}
        if self.guardrails.require_authentication:
            guardrail_ids.add("authenticated_before_mutation")
        guardrail_ids.update(guardrail.guardrail_id for guardrail in self.guardrails.guardrails)
        compiler_version = "cognitive-engine-factory/%s" % self.factory_version
        policy_payload = self._policy_payload(self.context_policy, self.guardrails)
        policy_digest = _digest(policy_payload["context_policy"])
        guardrail_digest = _digest(
            {
                "require_authentication": policy_payload["require_authentication"],
                "guardrails": policy_payload["guardrails"],
            }
        )
        package_payload = self._package_payload(
            item,
            tbox_payload=tbox_payload,
            journey_payload=journey_payload,
            case_workflow_payload=case_workflow_payload,
            route_payload=route_payload,
            rules_payload=rules_payload,
            context_payload=context_payload,
            mapping_payload=mapping_payload,
            function_payload=function_payload,
            runtime_resources=runtime_resources,
            source_manifest=source_manifest_payload,
            policy_payload=policy_payload,
        )
        metadata = {
            "label": item.label,
            "journey_types": [template.journey_type for template in item.journey_templates],
            "case_types": [str(row.get("case_type_id") or "") for row in case_workflow_payload],
            "execution_model": (
                "hybrid" if journey_payload and case_workflow_payload
                else "journey" if journey_payload else "routing_case"
            ),
            "route_count": len(route_payload),
            "runtime_resource_count": len(runtime_resources),
            "rule_count": len(item.rules),
            "context_block_count": len(item.context_blocks),
            "function_count": len(function_payload),
            "procedure_group_count": len((getattr(item, "procedure_qualifier", {}) or {}).get("groups") or []),
            "procedure_definition_count": len((getattr(item, "procedure_qualifier", {}) or {}).get("procedures") or []),
            "procedure_qualifier_mode": str((getattr(item, "procedure_qualifier", {}) or {}).get("default_mode") or "off"),
            "runtime_state_included": False,
            "abox_included": False,
        }
        digest_payload = {
            "schema_version": ARTIFACT_SCHEMA,
            "pack_id": item.pack_id,
            "pack_revision": pack_revision,
            "ontology_revision": ontology_revision,
            "knowledge_release": knowledge_release,
            "logic_revision": logic_revision,
            "context_revision": context_revision,
            "ontology_digest": ontology_digest,
            "execution_model_digest": execution_model_digest,
            "rule_digest": rule_digest,
            "context_digest": context_digest,
            "mapping_digest": mapping_digest,
            "source_manifest_digest": source_manifest_digest,
            "context_block_ids": sorted(block.block_id for block in item.context_blocks),
            "guardrail_ids": sorted(guardrail_ids),
            "protocol_version": PROTOCOL_VERSION,
            "compiler_version": compiler_version,
            "metadata": metadata,
            "package": package_payload,
            "policy_digest": policy_digest,
            "guardrail_digest": guardrail_digest,
        }
        build_digest = _digest(digest_payload)
        artifact = InferenceMachineArtifact(
            artifact_id="artifact:%s:%s:%s" % (item.pack_id, pack_revision, build_digest[:16]),
            pack_id=item.pack_id,
            pack_revision=pack_revision,
            ontology_revision=ontology_revision,
            knowledge_release=knowledge_release,
            logic_revision=logic_revision,
            context_revision=context_revision,
            ontology_digest=ontology_digest,
            execution_model_digest=execution_model_digest,
            rule_digest=rule_digest,
            context_digest=context_digest,
            mapping_digest=mapping_digest,
            source_manifest_digest=source_manifest_digest,
            build_digest=build_digest,
            context_block_ids=tuple(sorted(block.block_id for block in item.context_blocks)),
            guardrail_ids=tuple(sorted(guardrail_ids)),
            protocol_version=PROTOCOL_VERSION,
            compiler_version=compiler_version,
            metadata=metadata,
            package=package_payload,
            policy_digest=policy_digest,
            guardrail_digest=guardrail_digest,
        )
        result = BuildResult(artifact=artifact, validation=validation, pack=item)
        self._builds[artifact.artifact_id] = result
        return result

    def write_artifact(
        self,
        build: Union[BuildResult, InferenceMachineArtifact, Mapping[str, Any]],
        path: Union[str, Path],
    ) -> Path:
        """Write only the portable artifact manifest; never write live state."""

        artifact = self._coerce_artifact(build)
        target = Path(path)
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_text(artifact.to_json() + "\n", encoding="utf-8")
        return target

    # ------------------------------------------------------------------
    # Test and simulation stages
    # ------------------------------------------------------------------
    def _coerce_artifact(
        self,
        value: Union[BuildResult, InferenceMachineArtifact, Mapping[str, Any]],
    ) -> InferenceMachineArtifact:
        if isinstance(value, BuildResult):
            return value.artifact
        if isinstance(value, InferenceMachineArtifact):
            return value
        if isinstance(value, Mapping):
            nested = value.get("artifact")
            return InferenceMachineArtifact.from_dict(nested if isinstance(nested, Mapping) else value)
        raise TypeError("expected BuildResult, artifact, or artifact mapping")

    def _build_for_artifact(self, artifact: InferenceMachineArtifact) -> Optional[BuildResult]:
        build = self._builds.get(artifact.artifact_id)
        if build is None or build.artifact.digest != artifact.digest:
            return None
        return build

    @staticmethod
    def _smoke_passed(report: Mapping[str, Any]) -> bool:
        cases = list(report.get("cases") or ())
        if not cases:
            return False
        for case in cases:
            metrics = case.get("metrics") or {}
            if metrics.get("stage_accuracy") != 1.0 or metrics.get("step_accuracy") != 1.0:
                return False
            if (metrics.get("intent") or {}).get("recall") != 1.0:
                return False
            if metrics.get("context_key_coverage") != 1.0:
                return False
        return True

    def test(
        self,
        build: Union[BuildResult, InferenceMachineArtifact, Mapping[str, Any]],
        *,
        suite: str = "contract",
        cases: Optional[Sequence[Any]] = None,
        dataset: Optional[Union[DatasetManifest, Mapping[str, Any]]] = None,
    ) -> TestReport:
        """Run deterministic checks, optionally bound to a registered dataset."""

        artifact = self._coerce_artifact(build)
        suite_id = _text(suite, "suite").lower()
        if suite_id not in {"contract", "unit", "simulation", "context", "smoke"}:
            raise ValueError("unsupported test suite: %s" % suite)
        dataset_item = self._coerce_dataset(dataset) if dataset is not None else None
        pack = self._pack_from_artifact(artifact)
        validation = self.validate(pack)
        rows: list[dict[str, Any]] = []
        mode = suite_id
        if suite_id in {"contract", "unit"}:
            rows.append({
                "case_id": "%s:contract" % artifact.pack_id,
                "passed": validation.valid,
                "issue_count": len(validation.issues),
                "validation_digest": validation.report_digest,
            })
            passed = validation.valid
        elif suite_id in {"simulation", "context"}:
            if not cases:
                rows.append({"case_id": "%s:simulation" % artifact.pack_id, "passed": False, "reason": "cases_required"})
                passed = False
            else:
                simulation = self.simulate(artifact, cases)
                rows.extend(simulation.get("cases", ()))
                passed = bool(simulation.get("eligible"))
                mode = "deterministic_shadow"
        elif suite_id == "smoke":
            if cases:
                simulation = self.simulate(artifact, cases)
                rows.extend(simulation.get("cases", ()))
                passed = bool(simulation.get("eligible"))
                mode = "deterministic_shadow"
            else:
                # Do not call the repository-global demo suite here: it is
                # built from a hard-coded auto_retail fixture and could give a
                # mutated/custom pack a false green result.  Supply sealed
                # cases explicitly through ``simulate`` instead.
                rows.append({"case_id": "%s:smoke" % artifact.pack_id, "passed": False, "reason": "cases_required"})
                passed = False
        report = TestReport(
            suite_id=suite_id,
            artifact_id=artifact.artifact_id,
            passed=passed,
            case_count=len(rows),
            cases=tuple(rows),
            mode=mode,
            dataset_id=dataset_item.dataset_id if dataset_item is not None else "",
            dataset_revision=dataset_item.revision if dataset_item is not None else "",
            dataset_digest=dataset_item.content_digest if dataset_item is not None else "",
        )
        self._tests["%s:%s" % (artifact.artifact_id, suite_id)] = report
        return report

    @staticmethod
    def _simulation_cases(cases: Sequence[Any]) -> tuple[Any, ...]:
        from eval.simulation import SimulationCase

        normalized = []
        for row in cases:
            if isinstance(row, SimulationCase):
                normalized.append(row)
            elif isinstance(row, Mapping):
                data = dict(row)
                source_records = data.get(
                    "source_records",
                    data.get("setup", data.get("fixtures", ())),
                )
                if isinstance(source_records, Mapping):
                    source_records = (source_records,)
                normalized.append(
                    SimulationCase(
                        case_id=data.get("case_id"),
                        journey_id=data.get("journey_id", data.get("case_id")),
                        runtime=data.get("runtime", {}),
                        observation=data.get("observation", {}),
                        disclosure_level=data.get("disclosure_level"),
                        expected_included_blocks=data.get("expected_included_blocks", ()),
                        expected_omitted_reasons=data.get("expected_omitted_reasons", ()),
                        source_records=source_records or (),
                        state=data.get("state", {}),
                    )
                )
            else:
                raise TypeError("simulation cases must be mappings or SimulationCase")
        return tuple(normalized)

    @staticmethod
    def _pack_from_artifact(artifact: InferenceMachineArtifact) -> IndustryPack:
        """Rehydrate an ``IndustryPack`` from a portable artifact payload."""

        package = artifact.package
        if not isinstance(package, Mapping) or not package:
            raise FactoryError(
                "artifact %s has no embedded reasoning package definitions" % artifact.artifact_id
            )
        if package.get("schema_version") != "cognitive-reasoning-package/2.0":
            raise FactoryError("unsupported reasoning package schema")
        ontology = package.get("ontology") or {}
        if not isinstance(ontology, Mapping):
            raise FactoryError("artifact ontology payload must be an object")

        def mapping_rows(value: Any, name: str) -> list[dict[str, Any]]:
            if value is None:
                return []
            if not isinstance(value, (list, tuple)):
                raise FactoryError("artifact %s must be an array" % name)
            rows: list[dict[str, Any]] = []
            for index, row in enumerate(value):
                if not isinstance(row, Mapping):
                    raise FactoryError("artifact %s[%d] must be an object" % (name, index))
                rows.append(dict(row))
            return rows

        tbox = TBox()
        pending = mapping_rows(ontology.get("classes"), "ontology.classes")
        # TBox requires parent classes to be registered first.  The normal
        # loader already emits that order; this loop also accepts a reordered
        # artifact produced by another serializer.
        while pending:
            progressed = False
            for row in list(pending):
                parent = row.get("parent")
                if parent and parent not in tbox.classes:
                    continue
                tbox.register_class(
                    row.get("id"),
                    parent_id=parent,
                    attributes=row.get("attributes", ()),
                )
                pending.remove(row)
                progressed = True
            if not progressed:
                raise FactoryError("artifact ontology contains an unresolved class parent")
        for row in mapping_rows(ontology.get("relations"), "ontology.relations"):
            tbox.register_relation(
                row.get("id"),
                row.get("domain"),
                row.get("range"),
                transitive=row.get("transitive", False),
            )

        templates = tuple(JourneyTemplate.from_mapping(row) for row in mapping_rows(package.get("journey_templates"), "journey_templates"))
        case_workflows = tuple(mapping_rows(package.get("case_workflows"), "case_workflows"))
        route_definitions = tuple(mapping_rows(package.get("route_definitions"), "route_definitions"))
        knowledge = package.get("knowledge") or {}
        if not isinstance(knowledge, Mapping):
            raise FactoryError("artifact knowledge payload must be an object")
        blocks = tuple(ContextBlock.from_dict(row) for row in mapping_rows(knowledge.get("context_blocks"), "knowledge.context_blocks"))
        sources = package.get("sources") or {}
        if not isinstance(sources, Mapping):
            raise FactoryError("artifact sources payload must be an object")
        mappings = sources.get("mappings") or {}
        if not isinstance(mappings, Mapping):
            raise FactoryError("artifact source mappings must be an object")
        rules = mapping_rows(knowledge.get("rules"), "knowledge.rules")
        glossary_terms = mapping_rows(knowledge.get("glossary_terms"), "knowledge.glossary_terms")
        context_types = mapping_rows(knowledge.get("context_types"), "knowledge.context_types")
        function_manifest = mapping_rows(package.get("functions"), "functions")
        runtime_binding = package.get("runtime_binding") or {}
        if not isinstance(runtime_binding, Mapping):
            raise FactoryError("artifact runtime_binding payload must be an object")
        return IndustryPack(
            pack_id=artifact.pack_id,
            label=str(artifact.metadata.get("label") or artifact.pack_id),
            tbox=tbox,
            journey_templates=templates,
            case_workflows=case_workflows,
            route_definitions=route_definitions,
            rules=tuple(rules),
            glossary=Glossary(tuple(glossary_terms)),
            mappings=SourceMappings(dict(mappings)),
            context_types=tuple(context_types),
            context_blocks=blocks,
            function_manifest=tuple(function_manifest),
            runtime_binding=dict(runtime_binding),
            runtime_resources=tuple(mapping_rows(package.get("runtime_resources"), "runtime_resources")),
            procedure_qualifier=dict(ontology.get("procedure_qualifier") or {}),
            data_dir=None,
            revision=artifact.pack_revision,
        )

    @staticmethod
    def _policy_from_artifact(artifact: InferenceMachineArtifact) -> Optional[ContextPolicy]:
        if not artifact.package:
            return None
        policy = artifact.package.get("policy") if isinstance(artifact.package, Mapping) else None
        if not isinstance(policy, Mapping):
            raise FactoryError("artifact policy payload is missing or invalid")
        payload = policy.get("context_policy") if isinstance(policy, Mapping) else None
        if not isinstance(payload, Mapping):
            raise FactoryError("artifact context policy payload is invalid")
        try:
            return ContextPolicy(**dict(payload))
        except (TypeError, ValueError) as exc:
            raise FactoryError("artifact context policy payload is invalid") from exc

    @staticmethod
    def _guardrails_from_artifact(artifact: InferenceMachineArtifact) -> Optional[GuardrailEngine]:
        if not artifact.package:
            return None
        policy = artifact.package.get("policy") if isinstance(artifact.package, Mapping) else None
        if not isinstance(policy, Mapping):
            raise FactoryError("artifact policy payload is missing or invalid")
        rows = policy.get("guardrails") or ()
        if not isinstance(rows, (list, tuple)):
            raise FactoryError("artifact guardrails payload must be an array")
        try:
            guards = tuple(Guardrail.from_mapping(row) for row in rows)
            return GuardrailEngine(
                guards,
                require_authentication=bool(policy.get("require_authentication", True)),
            )
        except (TypeError, ValueError) as exc:
            raise FactoryError("artifact guardrails payload is invalid") from exc

    def load_runtime(
        self,
        build: Union[BuildResult, InferenceMachineArtifact, Mapping[str, Any]],
        *,
        context_policy: Optional[ContextPolicy] = None,
        guardrails: Optional[GuardrailEngine] = None,
        require_verified: bool = False,
        verification: Optional[Union[VerificationReport, Mapping[str, Any]]] = None,
    ) -> ContextEngine:
        """Instantiate a fresh runtime from an artifact definition.

        ``require_verified=True`` is intended for a production adapter.  A
        local replay may load a freshly built artifact before promotion, but a
        Harness should require an eligible verification report first.
        """

        artifact = self._coerce_artifact(build)
        if artifact.computed_digest != artifact.digest:
            raise FactoryError("artifact digest mismatch: %s" % artifact.artifact_id)
        if artifact.artifact_id != artifact.expected_artifact_id:
            raise FactoryError("artifact id does not match its content digest")
        if require_verified:
            candidate = verification or self._verifications.get(artifact.artifact_id)
            parsed, error = self._coerce_verification_report(candidate, artifact.artifact_id)
            if error or parsed is None or not parsed.eligible:
                raise FactoryError("artifact has not passed the verification gate")
        # Always rehydrate from the artifact, including BuildResult inputs;
        # cached IndustryPack objects are mutable and may have drifted since
        # the build was produced.  Manifest-only legacy artifacts are not
        # accepted by this production-facing loader.
        if not artifact.package:
            raise FactoryError("artifact has no embedded reasoning package")
        runtime_pack = self._pack_from_artifact(artifact)
        runtime_policy = context_policy or self._policy_from_artifact(artifact) or self.context_policy
        runtime_guardrails = guardrails or self._guardrails_from_artifact(artifact) or self.guardrails
        runtime = ContextEngine(
            runtime_pack,
            context_policy=runtime_policy,
            guardrails=runtime_guardrails,
        )
        # These fields are read-only metadata for adapters; the runtime graph
        # and state remain fresh and are not shared with the factory.
        runtime.artifact_id = artifact.artifact_id
        runtime.artifact_digest = artifact.digest
        runtime.ontology_revision = artifact.ontology_revision
        runtime.knowledge_release = artifact.knowledge_release
        runtime.logic_revision = artifact.logic_revision
        return runtime

    def simulate(
        self,
        build: Union[BuildResult, InferenceMachineArtifact, Mapping[str, Any]],
        cases: Sequence[Any],
    ) -> dict[str, Any]:
        """Replay context selection cases in a fresh runtime."""

        artifact = self._coerce_artifact(build)
        normalized = self._simulation_cases(cases)
        from eval.simulation import run_context_simulation

        report = dict(run_context_simulation(self.load_runtime(artifact), normalized))
        report.update({
            "artifact_id": artifact.artifact_id,
            "artifact_digest": artifact.digest,
            "mode": "deterministic_shadow",
        })
        report["report_digest"] = _digest(report)
        self._simulations[artifact.artifact_id] = report
        return report

    def ab_test(
        self,
        control: Union[BuildResult, InferenceMachineArtifact, Mapping[str, Any]],
        variant: Union[BuildResult, InferenceMachineArtifact, Mapping[str, Any]],
        cases: Sequence[Any],
    ) -> dict[str, Any]:
        """Run paired, deterministic shadow evaluation for two artifact revisions.

        A/B is deliberately an artifact-level operation.  Both sides receive
        the same sealed cases, each runs in a fresh runtime, and the report is
        bound to both artifact digests.  It measures package behavior only; it
        does not claim model, channel, or production business accuracy.
        """

        control_artifact = self._coerce_artifact(control)
        variant_artifact = self._coerce_artifact(variant)
        if control_artifact.pack_id != variant_artifact.pack_id:
            raise FactoryError("A/B artifacts must belong to the same pack")
        control_report = self.simulate(control_artifact, cases)
        variant_report = self.simulate(variant_artifact, cases)
        control_rows = {str(row.get("case_id")): row for row in control_report.get("cases", ())}
        variant_rows = {str(row.get("case_id")): row for row in variant_report.get("cases", ())}
        case_ids = sorted(set(control_rows) | set(variant_rows))
        paired: list[dict[str, Any]] = []
        for case_id in case_ids:
            control_row = control_rows.get(case_id, {"passed": False, "missing": True})
            variant_row = variant_rows.get(case_id, {"passed": False, "missing": True})
            control_passed = bool(control_row.get("passed"))
            variant_passed = bool(variant_row.get("passed"))
            paired.append(
                {
                    "case_id": case_id,
                    "control_passed": control_passed,
                    "variant_passed": variant_passed,
                    "delta": int(variant_passed) - int(control_passed),
                    "control_included_block_ids": sorted(control_row.get("included_block_ids", ())),
                    "variant_included_block_ids": sorted(variant_row.get("included_block_ids", ())),
                }
            )
        control_passed = sum(1 for row in paired if row["control_passed"])
        variant_passed = sum(1 for row in paired if row["variant_passed"])
        control_rate = control_passed / len(paired) if paired else 0.0
        variant_rate = variant_passed / len(paired) if paired else 0.0
        winner = "variant" if variant_rate > control_rate else "control" if control_rate > variant_rate else "tie"
        report = {
            "schema_version": "contextengine-ab-test/1.0",
            "mode": "deterministic_shadow",
            "pack_id": control_artifact.pack_id,
            "control": {"artifact_id": control_artifact.artifact_id, "artifact_digest": control_artifact.digest},
            "variant": {"artifact_id": variant_artifact.artifact_id, "artifact_digest": variant_artifact.digest},
            "case_count": len(paired),
            "control_passed": control_passed,
            "variant_passed": variant_passed,
            "control_pass_rate": control_rate,
            "variant_pass_rate": variant_rate,
            "winner": winner,
            "cases": paired,
        }
        report["report_digest"] = _digest(report)
        return report

    # ------------------------------------------------------------------
    # Verification and release
    # ------------------------------------------------------------------
    @staticmethod
    def _wire_bool(value: Any) -> Optional[bool]:
        if isinstance(value, bool):
            return value
        if isinstance(value, int) and value in {0, 1}:
            return bool(value)
        if isinstance(value, str):
            normalized = value.strip().lower()
            if normalized in {"true", "1"}:
                return True
            if normalized in {"false", "0"}:
                return False
        return None

    @staticmethod
    def _coerce_test_report(
        value: Any,
        artifact_id: str,
    ) -> tuple[Optional[TestReport], Optional[str]]:
        """Parse and cryptographically bind a test report to an artifact."""

        if isinstance(value, TestReport):
            if value.artifact_id != artifact_id:
                return None, "test_artifact_mismatch"
            if value.report_digest != value.computed_digest:
                return None, "test_report_digest_mismatch"
            if value.case_count != len(value.cases):
                return None, "test_case_count_mismatch"
            return value, None
        if not isinstance(value, Mapping):
            return None, "test_report_invalid"
        data = dict(value)
        schema = data.get("schema_version")
        if schema is not None and schema != "cognitive-engine-test/1.0":
            return None, "test_schema_unsupported"
        supplied_digest = str(data.get("report_digest") or "")
        passed = CognitiveFactory._wire_bool(data.get("passed"))
        if passed is None:
            return None, "test_passed_invalid"
        try:
            report = TestReport(
                suite_id=data.get("suite_id"),
                artifact_id=data.get("artifact_id"),
                passed=passed,
                case_count=data.get("case_count"),
                cases=data.get("cases") or (),
                mode=data.get("mode", "contract"),
                dataset_id=data.get("dataset_id", ""),
                dataset_revision=data.get("dataset_revision", ""),
                dataset_digest=data.get("dataset_digest", ""),
            )
        except (TypeError, ValueError) as exc:
            return None, "test_report_invalid:%s" % exc
        if report.artifact_id != artifact_id:
            return None, "test_artifact_mismatch"
        if report.case_count != len(report.cases):
            return None, "test_case_count_mismatch"
        if not supplied_digest or supplied_digest != report.computed_digest:
            return None, "test_report_digest_mismatch"
        return report, None

    @staticmethod
    def _coerce_simulation_report(
        value: Any,
        artifact: InferenceMachineArtifact,
    ) -> tuple[Optional[Mapping[str, Any]], Optional[str]]:
        """Validate a simulation report and bind it to the artifact digest."""

        if not isinstance(value, Mapping):
            return None, "simulation_report_invalid"
        data = dict(value)
        schema = data.get("schema_version")
        if schema is not None and schema != "contextengine-context-simulation/1.0":
            return None, "simulation_schema_unsupported"
        if str(data.get("artifact_id") or "") != artifact.artifact_id:
            return None, "simulation_artifact_mismatch"
        if str(data.get("artifact_digest") or "") != artifact.digest:
            return None, "simulation_artifact_digest_mismatch"
        cases = data.get("cases")
        if not isinstance(cases, (list, tuple)):
            return None, "simulation_cases_invalid"
        try:
            case_count = int(data.get("case_count", -1))
            passed_count = int(data.get("passed", -1))
        except (TypeError, ValueError, OverflowError):
            return None, "simulation_counts_invalid"
        if case_count != len(cases):
            return None, "simulation_case_count_mismatch"
        if passed_count != sum(1 for row in cases if isinstance(row, Mapping) and CognitiveFactory._wire_bool(row.get("passed")) is True):
            return None, "simulation_passed_count_mismatch"
        eligible = CognitiveFactory._wire_bool(data.get("eligible"))
        expected_eligible = bool(cases) and all(isinstance(row, Mapping) and CognitiveFactory._wire_bool(row.get("passed")) is True for row in cases)
        if eligible is None or eligible != expected_eligible:
            return None, "simulation_eligibility_mismatch"
        supplied_digest = str(data.get("report_digest") or "")
        digest_payload = dict(data)
        digest_payload.pop("report_digest", None)
        if not supplied_digest or supplied_digest != _digest(digest_payload):
            return None, "simulation_report_digest_mismatch"
        return data, None

    @staticmethod
    def _verification_digest_matches(report: VerificationReport) -> bool:
        return report.report_digest == report.computed_digest

    @staticmethod
    def _coerce_verification_report(
        value: Any,
        artifact_id: str,
    ) -> tuple[Optional[VerificationReport], Optional[str]]:
        """Parse and bind a serialized verification attestation."""

        if isinstance(value, VerificationReport):
            if value.artifact_id != artifact_id:
                return None, "verification_artifact_mismatch"
            if not CognitiveFactory._verification_digest_matches(value):
                return None, "verification_report_digest_mismatch"
            return value, None
        if not isinstance(value, Mapping):
            return None, "verification_report_invalid"
        data = dict(value)
        supplied_digest = str(data.get("report_digest") or "")
        eligible = CognitiveFactory._wire_bool(data.get("eligible"))
        if eligible is None:
            return None, "verification_eligible_invalid"
        try:
            report = VerificationReport(
                artifact_id=data.get("artifact_id"),
                eligible=eligible,
                checks=data.get("checks") or {},
                failures=data.get("failures") or (),
                validation_digest=data.get("validation_digest", ""),
                test_digest=data.get("test_digest", ""),
                simulation_digest=data.get("simulation_digest", ""),
            )
        except (TypeError, ValueError) as exc:
            return None, "verification_report_invalid:%s" % exc
        if report.artifact_id != artifact_id:
            return None, "verification_artifact_mismatch"
        if not supplied_digest or supplied_digest != report.computed_digest:
            return None, "verification_report_digest_mismatch"
        return report, None

    def verify(
        self,
        build: Union[BuildResult, InferenceMachineArtifact, Mapping[str, Any]],
        reports: Optional[Mapping[str, Any]] = None,
        *,
        require_test: bool = True,
        require_simulation: bool = False,
    ) -> VerificationReport:
        """Aggregate static, contract and optional simulation gates."""

        artifact = self._coerce_artifact(build)
        try:
            validation = self.validate(self._pack_from_artifact(artifact))
        except Exception as exc:
            validation = ValidationReport(
                target_id=artifact.pack_id,
                valid=False,
                issues=(ValidationIssue("artifact_pack_invalid", str(exc)),),
                checks={"pack_loaded": False},
            )
        supplied = dict(reports or {})
        test_report = supplied.get("test")
        if test_report is None and require_test:
            test_report = self.test(build, suite="contract")
        simulation_report = supplied.get("simulation")
        if simulation_report is None:
            simulation_report = self._simulations.get(artifact.artifact_id)

        failures: list[str] = []
        checks: dict[str, Any] = {
            "artifact_id_present": bool(artifact.artifact_id),
            "artifact_digest_present": bool(artifact.digest),
            "abox_excluded": artifact.metadata.get("abox_included") is False,
            "runtime_state_excluded": artifact.metadata.get("runtime_state_included") is False,
            "artifact_digest_matches": artifact.computed_digest == artifact.digest,
            "artifact_id_matches_digest": artifact.artifact_id == artifact.expected_artifact_id,
            "package_present": bool(artifact.package),
            "validation": bool(validation.valid),
        }
        if not checks["artifact_id_present"]:
            failures.append("artifact_id_missing")
        if not checks["artifact_digest_present"]:
            failures.append("artifact_digest_missing")
        if not checks["abox_excluded"]:
            failures.append("abox_must_not_be_in_artifact")
        if not checks["runtime_state_excluded"]:
            failures.append("runtime_state_must_not_be_in_artifact")
        if not checks["artifact_digest_matches"]:
            failures.append("artifact_digest_mismatch")
        if not checks["artifact_id_matches_digest"]:
            failures.append("artifact_id_mismatch")
        if not checks["package_present"]:
            failures.append("package_definitions_missing")
        if not validation.valid:
            failures.append("validation_failed")

        test_digest = ""
        if test_report is None:
            checks["test"] = not require_test
            if require_test:
                failures.append("test_report_missing")
        else:
            parsed_test, test_error = self._coerce_test_report(test_report, artifact.artifact_id)
            test_passed = bool(parsed_test and parsed_test.passed)
            test_digest = parsed_test.report_digest if parsed_test is not None else ""
            if test_error:
                failures.append(test_error)
            if parsed_test is not None and parsed_test.dataset_id:
                registered_dataset = self.get_dataset(parsed_test.dataset_id, parsed_test.dataset_revision)
                if registered_dataset is None:
                    failures.append("test_dataset_not_registered")
                elif registered_dataset.content_digest != parsed_test.dataset_digest:
                    failures.append("test_dataset_digest_mismatch")
            checks["test"] = test_passed
            if not test_passed:
                failures.append("test_failed")

        simulation_digest = ""
        if simulation_report is None:
            checks["simulation"] = not require_simulation
            if require_simulation:
                failures.append("simulation_report_missing")
        else:
            parsed_simulation, simulation_error = self._coerce_simulation_report(
                simulation_report,
                artifact,
            )
            simulation_passed = bool(parsed_simulation and parsed_simulation.get("eligible"))
            simulation_digest = str(parsed_simulation.get("report_digest") or "") if parsed_simulation else ""
            if simulation_error:
                failures.append(simulation_error)
            checks["simulation"] = simulation_passed
            if not simulation_passed:
                failures.append("simulation_failed")

        report = VerificationReport(
            artifact_id=artifact.artifact_id,
            eligible=not failures,
            checks=checks,
            failures=tuple(failures),
            validation_digest=validation.report_digest,
            test_digest=test_digest,
            simulation_digest=simulation_digest,
        )
        self._verifications[artifact.artifact_id] = report
        return report

    def release(
        self,
        build: Union[BuildResult, InferenceMachineArtifact, Mapping[str, Any]],
        *,
        environment: str = "staging",
        verification: Optional[VerificationReport] = None,
        reports: Optional[Mapping[str, Any]] = None,
        actor: str = "cognitive-engine-factory",
        require_simulation: bool = False,
    ) -> ReleaseSnapshot:
        """Register and promote an artifact only after a passing gate."""

        artifact = self._coerce_artifact(build)
        if verification is not None:
            if not isinstance(verification, VerificationReport):
                raise ReleaseBlockedError("verification must be a VerificationReport")
            if verification.artifact_id != artifact.artifact_id:
                raise ReleaseBlockedError("verification artifact does not match release artifact")
            if not self._verification_digest_matches(verification):
                raise ReleaseBlockedError("verification report digest mismatch")
            known = self._verifications.get(artifact.artifact_id)
            if known is not None:
                if verification.report_digest != known.report_digest:
                    raise ReleaseBlockedError("verification report is stale or foreign")
                gate = known
            else:
                # A serialized attestation from another process is accepted
                # only when the deterministic gates recompute to the exact
                # same digest in this Factory instance.
                recalculated = self.verify(
                    build,
                    reports,
                    require_simulation=require_simulation,
                )
                if verification.report_digest != recalculated.report_digest:
                    raise ReleaseBlockedError("verification attestation does not match local gates")
                gate = recalculated
        else:
            gate = self.verify(
                build,
                reports,
                require_simulation=require_simulation,
            )
        if not gate.eligible:
            raise ReleaseBlockedError(
                "release blocked for %s: %s" % (artifact.artifact_id, ", ".join(gate.failures))
            )
        env = _text(environment, "environment").lower()
        snapshot_id = "release:%s:%s" % (artifact.artifact_id, env)
        existing = self.release_registry.get(snapshot_id)
        if existing is not None:
            if existing.status == env:
                return existing
            # A rolled-back deterministic release id can be promoted again
            # after a fresh verification; the registry keeps its history.
            return self.release_registry.promote(snapshot_id, env)
        parent = self.release_registry.active(env)
        snapshot = ReleaseSnapshot(
            snapshot_id=snapshot_id,
            pack_id=artifact.pack_id,
            revision=artifact.pack_revision,
            context_block_ids=artifact.context_block_ids,
            policy_revision=("policy:%s" % artifact.policy_digest[:16]) if artifact.policy_digest else self.context_policy.__class__.__name__,
            knowledge_revision=artifact.knowledge_release,
            simulation_suite_id=("simulation:%s" % gate.simulation_digest[:16]) if gate.simulation_digest else "",
            artifact_digest=artifact.digest,
            validation_report_digest=gate.validation_digest,
            test_report_digest=gate.test_digest,
            simulation_report_digest=gate.simulation_digest,
            compiler_version=artifact.compiler_version,
            parent_id=parent.snapshot_id if parent is not None else None,
            metadata={
                "artifact_id": artifact.artifact_id,
                "artifact_digest": artifact.digest,
                "verification_digest": gate.report_digest,
                "actor": actor,
                "protocol_version": artifact.protocol_version,
            },
        )
        self.release_registry.register(snapshot)
        return self.release_registry.promote(snapshot.snapshot_id, env)

    publish = release

    def rollback(self, environment: str, snapshot_id: str) -> ReleaseSnapshot:
        return self.release_registry.rollback(environment, snapshot_id)

    def build_and_release(
        self,
        pack: Union[str, IndustryPack],
        *,
        environment: str = "staging",
        suite: str = "contract",
        cases: Optional[Sequence[Any]] = None,
        dataset: Optional[Union[DatasetManifest, Mapping[str, Any]]] = None,
        require_simulation: bool = False,
        actor: str = "cognitive-engine-factory",
    ) -> dict[str, Any]:
        """Run the explicit control-plane pipeline and return all reports."""

        build = self.build(pack)
        test_report = self.test(build, suite=suite, cases=cases, dataset=dataset)
        simulation = self.simulate(build, cases) if cases else None
        reports: dict[str, Any] = {"test": test_report}
        if simulation is not None:
            reports["simulation"] = simulation
        verification = self.verify(
            build,
            reports,
            require_simulation=require_simulation,
        )
        snapshot = self.release(
            build,
            environment=environment,
            verification=verification,
            actor=actor,
            require_simulation=require_simulation,
        )
        return {
            "build": build.to_dict(),
            "test": test_report.to_dict(),
            "simulation": simulation,
            "verification": verification.to_dict(),
            "release": snapshot.to_dict(),
        }


__all__ = [
    "ARTIFACT_SCHEMA",
    "BuildResult",
    "CognitiveEngineArtifact",
    "CognitiveFactory",
    "FactoryError",
    "FACTORY_SCHEMA",
    "FACTORY_VERSION",
    "InferenceMachineArtifact",
    "PROTOCOL_VERSION",
    "ReasoningPackage",
    "ReleaseBlockedError",
    "TestReport",
    "ValidationIssue",
    "ValidationReport",
    "VerificationReport",
]
