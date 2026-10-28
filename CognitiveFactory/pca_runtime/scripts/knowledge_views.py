#!/usr/bin/env python3
"""Build the in-memory query views consumed by the routing runtime.

Ontology and knowledge are the only persisted semantic sources.  The views
in this module are process-local reverse lookups; they are intentionally not
stored as a third business-data directory.
"""

from __future__ import annotations

import hashlib
import json
from pathlib import Path
from collections import defaultdict
from typing import Any, Iterable

from runtime_rule_catalog import compile_runtime_rule_catalog


def file_sha256(path: Path) -> str:
    return hashlib.sha256(path.read_bytes()).hexdigest()


def source_manifest(
    data_root: Path,
    knowledge_files: Iterable[str],
    ontology_files: Iterable[str],
) -> dict[str, str]:
    rows: dict[str, str] = {}
    for name in (*knowledge_files, *ontology_files):
        path = data_root / name
        if not path.is_file():
            raise FileNotFoundError(f"运行知识文件不存在：{path}")
        rows[name] = file_sha256(path)
    return rows


def source_fingerprint(files: dict[str, str]) -> str:
    payload = json.dumps(files, ensure_ascii=False, sort_keys=True, separators=(",", ":"))
    return hashlib.sha256(payload.encode("utf-8")).hexdigest()


def runtime_fingerprint(
    data_root: Path,
    knowledge_files: Iterable[str],
    ontology_files: Iterable[str],
) -> str:
    return source_fingerprint(source_manifest(data_root, knowledge_files, ontology_files))


def compile_runtime_views(
    *,
    organizations: dict[str, Any],
    relations: dict[str, Any],
    concepts: dict[str, Any],
    responsibilities: dict[str, Any],
    rules: dict[str, Any],
    cards: dict[str, Any],
) -> dict[str, dict[str, Any]]:
    """Compile only process-local reverse lookups from authoritative sources."""
    surfaces: dict[str, set[str]] = defaultdict(set)
    # Canonical names and declared aliases belong to the organization entity
    # itself.  The separately governed surface table can add historical or
    # non-obvious forms, but a new organization must not be invisible until a
    # second copy of its basic names is maintained elsewhere.
    for row in organizations.get("组织实体", {}).get("records") or []:
        if row.get("知识状态") != "approved":
            continue
        target = str(row.get("单位简称") or "").strip()
        if not target:
            continue
        for value in (
            row.get("单位简称"),
            row.get("单位全称"),
            *(row.get("别名") or []),
        ):
            surface = str(value or "").strip()
            if surface:
                surfaces[surface].add(target)
    for row in organizations.get("组织词面", {}).get("records") or []:
        surface = str(row.get("词面") or "").strip()
        target = str(row.get("归一单位") or "").strip()
        if surface and target and row.get("知识状态") == "approved":
            surfaces[surface].add(target)
    entity_aliases = {
        "canonical_by_surface": {
            surface: next(iter(targets))
            for surface, targets in sorted(surfaces.items())
            if len(targets) == 1
        },
        "ambiguous_surfaces": {
            surface: sorted(targets)
            for surface, targets in sorted(surfaces.items())
            if len(targets) > 1
        },
        "surface_forms": sorted(surfaces, key=lambda value: (-len(value), value)),
        "collection_mapping": organizations.get("集合映射") or {},
        "external_organizations": organizations.get("区外机构") or {},
    }

    term_rows: set[tuple[str, str, str]] = set()
    for concept in concepts.get("concepts") or []:
        concept_id = str(concept.get("概念ID") or "")
        concept_type = str(concept.get("概念类型") or "")
        for field in ("词面", "交办词面", "集合交办词面"):
            for term in concept.get(field) or []:
                text = str(term or "").strip()
                if text:
                    term_rows.add((text, concept_id, concept_type))
    concept_terms = {
        "records": [
            {"term": term, "concept_id": concept_id, "concept_type": concept_type}
            for term, concept_id, concept_type in sorted(term_rows)
        ]
    }

    by_concept: dict[str, set[str]] = defaultdict(set)
    org_by_responsibility: dict[str, str] = {}
    for row in responsibilities.get("records") or []:
        responsibility_id = str(row.get("职责ID") or "").strip()
        unit = str(row.get("单位简称") or "").strip()
        if not responsibility_id:
            continue
        if unit:
            org_by_responsibility[responsibility_id] = f"org:{unit}"
        for values in (row.get("命中概念") or {}).values():
            for concept_id in values or []:
                by_concept[str(concept_id)].add(responsibility_id)

    relation_by_surface: dict[str, list[str]] = defaultdict(list)
    relation_targets: dict[str, str] = {}
    for row in relations.get("组织关系", {}).get("records") or []:
        relation_id = str(row.get("relation_id") or "").strip()
        if not relation_id or row.get("knowledge_status") != "approved":
            continue
        relation_targets[relation_id] = str(row.get("to_org") or "")
        for surface in row.get("from_aliases") or []:
            text = str(surface or "").strip()
            if text and relation_id not in relation_by_surface[text]:
                relation_by_surface[text].append(relation_id)
    responsibility_relations = {
        "responsibility_ids_by_concept": {
            key: sorted(values) for key, values in sorted(by_concept.items())
        },
        "organization_by_responsibility": dict(sorted(org_by_responsibility.items())),
        "counterpart_relation_ids_by_surface": {
            key: sorted(values) for key, values in sorted(relation_by_surface.items())
        },
        "counterpart_target_by_relation_id": dict(sorted(relation_targets.items())),
    }

    rule_catalog = compile_runtime_rule_catalog(rules, cards)
    rule_by_id: dict[str, dict[str, Any]] = {}
    rule_ids_by_term: dict[str, set[str]] = defaultdict(set)
    for record in rule_catalog["records"]:
        rule_id = str(record["规则ID"])
        rule_by_id[rule_id] = {
            "source_type": record["来源类型"],
            "name": record["名称"],
            "stage": record["执行阶段"],
            "layer": record["规则层级代码"],
            "enabled": bool(record["是否有效"]),
        }
        for term in record["触发词"]:
            rule_ids_by_term[term].add(rule_id)
    rule_activation = {
        "rule_by_id": dict(sorted(rule_by_id.items())),
        "rule_ids_by_term": {
            key: sorted(values) for key, values in sorted(rule_ids_by_term.items())
        },
    }
    return {
        "entity_aliases": entity_aliases,
        "concept_terms": concept_terms,
        "responsibility_relations": responsibility_relations,
        "rule_activation": rule_activation,
        "rule_catalog": rule_catalog,
    }
