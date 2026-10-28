"""Industry-pack contract: configuration varies, engine code does not."""

from __future__ import annotations

from dataclasses import dataclass, field
from collections.abc import Iterator, Mapping
from pathlib import Path
from typing import Any

from ..journey.model import JourneyTemplate
from ..ontology.tbox import TBox
from ..context.blocks import ContextBlock


@dataclass(frozen=True)
class Glossary:
    terms: tuple[dict[str, Any], ...] = ()


@dataclass(frozen=True)
class SourceMappings(Mapping[str, Any]):
    by_source: dict[str, Any] = field(default_factory=dict)

    def __getitem__(self, key: str) -> Any:
        return self.by_source[key]

    def __iter__(self) -> Iterator[str]:
        return iter(self.by_source)

    def __len__(self) -> int:
        return len(self.by_source)


@dataclass(frozen=True)
class IndustryPack:
    pack_id: str
    label: str
    tbox: TBox
    rules: tuple[dict[str, Any], ...]
    glossary: Glossary
    mappings: SourceMappings
    journey_templates: tuple[JourneyTemplate, ...] = ()
    case_workflows: tuple[dict[str, Any], ...] = ()
    route_definitions: tuple[dict[str, Any], ...] = ()
    context_types: tuple[dict[str, Any], ...] = ()
    # Pack-level blocks are immutable, versioned business context.  They are
    # optional so existing packs that only provide ContextResource facts keep
    # loading unchanged.
    context_blocks: tuple[ContextBlock, ...] = ()
    # Portable declarations for domain functions.  The Factory carries these
    # declarations into the artifact; it does not import or execute the
    # implementation.  A Harness/runtime adapter may bind the declared
    # entrypoints at deployment time.
    function_manifest: tuple[dict[str, Any], ...] = ()
    # Runtime binding metadata identifies the executable domain package that
    # implements the declarations above.  It is a release manifest, not a
    # live module handle or a credential-bearing configuration.
    runtime_binding: Mapping[str, Any] = field(default_factory=dict)
    # Runtime resource declarations describe the persistence, model and MCP
    # adapters required at execution time.  They are metadata only; secrets
    # and live handles never enter a build artifact.
    runtime_resources: tuple[dict[str, Any], ...] = ()
    # Minimal, declarative WorkItem qualifier catalog. It is part of the
    # immutable ontology slice and is never expanded wholesale into a prompt.
    procedure_qualifier: Mapping[str, Any] = field(default_factory=dict)
    data_dir: Path | None = None
    revision: str = ""

    def journey_template(self, journey_type: str | None = None) -> JourneyTemplate:
        wanted = journey_type or (self.journey_templates[0].journey_type if self.journey_templates else "")
        for template in self.journey_templates:
            if template.journey_type == wanted:
                return template
        raise KeyError(f"journey template not found: {wanted}")

    def case_workflow(self, case_type_id: str | None = None) -> dict[str, Any]:
        wanted = case_type_id or str((self.case_workflows[0] if self.case_workflows else {}).get("case_type_id") or "")
        for workflow in self.case_workflows:
            if str(workflow.get("case_type_id") or "") == wanted:
                return dict(workflow)
        raise KeyError(f"case workflow not found: {wanted}")
