"""Load a versioned industry pack from ``runtime/data/industries``."""

from __future__ import annotations

import json
from pathlib import Path
from typing import Any, Mapping

from ..core.errors import ConfigurationError
from ..context.blocks import ContextBlock
from ..journey.model import JourneyTemplate
from ..ontology.loader import load_json, load_tbox
from .contract import Glossary, IndustryPack, SourceMappings


def _default_data_root() -> Path:
    return Path(__file__).resolve().parents[2] / "runtime" / "data"


def _resolve(pack_dir: Path, value: str) -> Path:
    path = (pack_dir / value).resolve()
    if not path.exists():
        raise ConfigurationError(f"industry pack file not found: {path}")
    return path


def _load_templates(path: Path) -> tuple[JourneyTemplate, ...]:
    payload = load_json(path)
    return tuple(JourneyTemplate.from_mapping(row) for row in payload.get("templates", ()))


def _load_knowledge(
    pack_dir: Path,
    manifest: dict[str, Any],
) -> tuple[tuple[dict, ...], Glossary, tuple[dict, ...], tuple[ContextBlock, ...]]:
    rules: list[dict] = []
    glossary = Glossary()
    context_types: list[dict] = []
    context_blocks: list[ContextBlock] = []
    for relative in manifest.get("knowledge_files", ()):
        payload = load_json(_resolve(pack_dir, relative))
        if "rules" in payload:
            rules.extend(payload.get("rules") or ())
        if "terms" in payload:
            glossary = Glossary(tuple(payload.get("terms") or ()))
        if "context_types" in payload:
            context_types.extend(payload.get("context_types") or ())
        if "context_blocks" in payload:
            for row in payload.get("context_blocks") or ():
                try:
                    context_blocks.append(ContextBlock.from_dict(row))
                except (TypeError, ValueError) as exc:
                    raise ConfigurationError(
                        "invalid context block in %s" % _resolve(pack_dir, relative)
                    ) from exc
    return tuple(rules), glossary, tuple(context_types), tuple(context_blocks)


def _load_functions(pack_dir: Path, manifest: dict[str, Any]) -> tuple[dict[str, Any], ...]:
    """Load portable function declarations without importing Python code."""

    functions: list[dict[str, Any]] = []
    for relative in manifest.get("function_manifest_files", ()):
        payload = load_json(_resolve(pack_dir, relative))
        rows = payload.get("functions", payload)
        if isinstance(rows, Mapping):
            rows = (rows,)
        if not isinstance(rows, (list, tuple)):
            raise ConfigurationError(
                "function manifest must contain an array: %s" % _resolve(pack_dir, relative)
            )
        for index, row in enumerate(rows):
            if not isinstance(row, Mapping):
                raise ConfigurationError(
                    "function manifest row %d must be an object: %s"
                    % (index, _resolve(pack_dir, relative))
                )
            functions.append(dict(row))
    return tuple(functions)


def _load_rows(pack_dir: Path, manifest: dict[str, Any], key: str) -> tuple[dict[str, Any], ...]:
    """Load small declarative row files such as routes/resources."""

    rows: list[dict[str, Any]] = []
    configured = manifest.get(key, ())
    if isinstance(configured, (str, bytes)):
        configured = (configured,)
    for relative in configured:
        payload = load_json(_resolve(pack_dir, relative))
        root_key = {
            "route_definition_files": "routes",
            "runtime_resource_files": "resources",
            "case_workflow_files": "case_workflows",
        }.get(key)
        value = payload.get(root_key, payload) if root_key else payload
        if isinstance(value, Mapping):
            value = (value,)
        if not isinstance(value, (list, tuple)):
            raise ConfigurationError("%s must contain an array: %s" % (key, _resolve(pack_dir, relative)))
        for index, row in enumerate(value):
            if not isinstance(row, Mapping):
                raise ConfigurationError("%s row %d must be an object: %s" % (key, index, _resolve(pack_dir, relative)))
            normalized = dict(row)
            if key == "route_definition_files" and not normalized.get("case_type_id") and not normalized.get("journey_id"):
                root_case_type_id = str(payload.get("case_type_id") or "").strip()
                root_journey_id = str(payload.get("journey_id") or "").strip()
                if root_case_type_id:
                    normalized["case_type_id"] = root_case_type_id
                elif root_journey_id:
                    normalized["journey_id"] = root_journey_id
            rows.append(normalized)
    return tuple(rows)


def _load_procedure_qualifier(
    pack_dir: Path,
    manifest: dict[str, Any],
) -> dict[str, Any]:
    """Load the optional minimal WorkItem procedure qualifier catalog."""

    relative = manifest.get("procedure_qualifier_file")
    if not relative:
        return {}
    payload = load_json(_resolve(pack_dir, str(relative)))
    if not isinstance(payload, Mapping):
        raise ConfigurationError("procedure qualifier catalog must be an object")
    return dict(payload)


def load_industry_pack(pack_id: str, data_root: str | Path | None = None) -> IndustryPack:
    root = Path(data_root).resolve() if data_root is not None else _default_data_root()
    # A solution definition may be supplied as the pack directory itself;
    # the historical Factory root/data/industries layout remains supported.
    pack_dir = root if (root / "pack.json").is_file() else root / "industries" / str(pack_id).strip()
    manifest_path = pack_dir / "pack.json"
    if not manifest_path.is_file():
        raise ConfigurationError(f"industry pack not found: {pack_id}")
    manifest = load_json(manifest_path)
    if manifest.get("schema_version") != "contextengine-industry-pack/1.0":
        raise ConfigurationError(f"unsupported industry pack schema: {manifest.get('schema_version')}")
    tbox = load_tbox(_resolve(pack_dir, manifest.get("tbox_dir", "../../ontology")))
    journey_path = manifest.get("journey_templates")
    templates = _load_templates(_resolve(pack_dir, journey_path)) if journey_path else ()
    rules, glossary, context_types, context_blocks = _load_knowledge(pack_dir, manifest)
    function_manifest = _load_functions(pack_dir, manifest)
    route_definitions = _load_rows(pack_dir, manifest, "route_definition_files")
    case_workflows = _load_rows(pack_dir, manifest, "case_workflow_files")
    runtime_resources = _load_rows(pack_dir, manifest, "runtime_resource_files")
    procedure_qualifier = _load_procedure_qualifier(pack_dir, manifest)
    runtime_binding = manifest.get("runtime_binding") or {}
    if not isinstance(runtime_binding, Mapping):
        raise ConfigurationError("runtime_binding must be an object")
    mappings: dict[str, Any] = {}
    for relative in manifest.get("mapping_files", ()):
        payload = load_json(_resolve(pack_dir, relative))
        mappings.update(payload.get("mappings", payload))
    return IndustryPack(
        pack_id=str(manifest.get("pack_id") or pack_id),
        label=str(manifest.get("label") or pack_id),
        tbox=tbox,
        journey_templates=templates,
        case_workflows=case_workflows,
        rules=rules,
        glossary=glossary,
        mappings=SourceMappings(mappings),
        route_definitions=route_definitions,
        context_types=context_types,
        context_blocks=context_blocks,
        function_manifest=function_manifest,
        runtime_binding=dict(runtime_binding),
        runtime_resources=runtime_resources,
        procedure_qualifier=procedure_qualifier,
        data_dir=pack_dir,
        revision=str(manifest.get("revision") or ""),
    )


__all__ = ["load_industry_pack"]
