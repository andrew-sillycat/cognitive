#!/usr/bin/env python3
"""Build an attachment-aware source-case view without reading Gold.

The sealed EventRouting benchmark intentionally exposes only the primary
document.  Production routing, however, may receive governed supporting
attachments.  This utility creates a *derived input view* that adds only
locatable responsibility-bearing excerpts from those attachments.  It never
opens ``hidden_gold`` and never promotes handling forms, transfer sheets, or
approval history into the source channel.

The output is still a source package: every added quote carries a content
addressed ``file_id`` and character locator.  The runtime decides whether a
quote is useful; this script does not assign lead/co roles.
"""

from __future__ import annotations

import argparse
import hashlib
import json
from pathlib import Path
import re
from typing import Any, Iterable, Mapping


ANSWER_SIDE_RE = re.compile(
    r"(?:公文表单|转办处理表|转办办理|处理表|拟办意见|领导批示|批示|"
    r"历程信息|抄送历程|收发文|审批表|处置表|流转表)",
    re.IGNORECASE,
)
ROUTE_SIGNAL_RE = re.compile(
    r"(?:责任单位|责任部门|牵头单位|配合单位|承办单位|主办单位|"
    r"牵头|主办|承办|负责|协办|配合|会同|办理|报送|整改|核查|复核)"
)
SENTENCE_RE = re.compile(r"[^。！？；;\n]{4,1200}[。！？；;\n]?")


def _read_json(path: Path) -> dict[str, Any]:
    value = json.loads(path.read_text(encoding="utf-8"))
    if not isinstance(value, dict):
        raise ValueError(f"source case must be an object: {path}")
    return value


def _case_id(path: Path, payload: Mapping[str, Any]) -> str:
    value = str(payload.get("case_id") or "").strip()
    if value:
        return value
    suffix = ".source.json"
    return path.name[: -len(suffix)] if path.name.endswith(suffix) else path.stem


def _file_id(path: Path) -> str:
    return hashlib.sha256(path.read_bytes()).hexdigest()


def _format_for(path: Path) -> str:
    name = path.name.lower()
    for suffix, fmt in ((".docx.md", "docx"), (".ofd.md", "ofd"), (".xlsx.md", "xlsx"), (".pdf.md", "pdf")):
        if name.endswith(suffix):
            return fmt
    return path.suffix.lstrip(".") or "text"


def _is_answer_side(path: Path) -> bool:
    return bool(ANSWER_SIDE_RE.search(path.name))


def _route_bearing_sections(text: str) -> list[dict[str, Any]]:
    """Extract source excerpts only; no unit or role normalization happens here."""
    sections: list[dict[str, Any]] = []
    for match in SENTENCE_RE.finditer(text):
        quote = match.group(0).strip()
        if not quote or not ROUTE_SIGNAL_RE.search(quote):
            continue
        # A heading consisting only of a signal word is not evidence.
        if len(re.sub(r"[^\u3400-\u9fffA-Za-z0-9]", "", quote)) < 8:
            continue
        sections.append({
            "source_locator": f"chars:{match.start()}-{match.end()}",
            "source_quote": quote,
            "evidence_kind": "supporting_attachment_route_section",
        })
    return sections


def _folder_for_case(document_root: Path, case_id: str) -> Path | None:
    matches = sorted(
        path for path in document_root.iterdir()
        if path.is_dir() and path.name.split("_", 1)[0] == case_id
    )
    return matches[0] if matches else None


def expand_case(
    source_path: str | Path,
    *,
    document_root: str | Path,
    max_quote_chars: int = 1200,
    max_sections_per_file: int = 24,
) -> dict[str, Any]:
    """Return one attachment-aware source case.

    The caller explicitly opts into this derived view.  Answer-side files are
    excluded by filename and are recorded in diagnostics rather than copied
    into model input.
    """
    source = Path(source_path).expanduser().resolve()
    root = Path(document_root).expanduser().resolve()
    payload = _read_json(source)
    case_id = _case_id(source, payload)
    folder = _folder_for_case(root, case_id)
    if folder is None:
        raise FileNotFoundError(f"case folder not found for {case_id}: {root}")

    source_content = dict(payload.get("source_content") or {})
    routing_facts = dict(payload.get("routing_facts") or {})
    files = []
    for row in payload.get("files") or []:
        if not isinstance(row, Mapping):
            continue
        # Some upstream manifests retain answer-side metadata even when its
        # content was omitted.  Remove those entries from the derived input
        # view as well; otherwise ``agent_input_allowed=true`` on a duplicate
        # form could silently re-open the leakage boundary.
        name = str(row.get("name") or row.get("path") or "").strip()
        if _is_answer_side(Path(name)) and not bool(row.get("selected_as_primary")):
            continue
        files.append(dict(row))
    existing_by_name = {
        str(row.get("name") or "").strip(): row
        for row in files
        if str(row.get("name") or "").strip()
    }
    packets: list[dict[str, Any]] = []
    diagnostics: list[dict[str, Any]] = []
    for path in sorted(folder.glob("*.md")):
        if _is_answer_side(path):
            diagnostics.append({"path": path.name, "status": "excluded_answer_side"})
            continue
        try:
            text = path.read_text(encoding="utf-8")
        except UnicodeDecodeError:
            diagnostics.append({"path": path.name, "status": "excluded_non_utf8"})
            continue
        sections = _route_bearing_sections(text)
        if not sections:
            diagnostics.append({"path": path.name, "status": "excluded_no_route_signal"})
            continue
        sections = [
            {
                **section,
                "source_quote": str(section["source_quote"])[: max(1, int(max_quote_chars))],
            }
            for section in sections[: max(1, int(max_sections_per_file))]
        ]
        existing = existing_by_name.get(path.name)
        if existing is not None and bool(existing.get("selected_as_primary")):
            diagnostics.append({"path": path.name, "status": "excluded_primary_duplicate"})
            continue
        file_id = str(existing.get("file_id") or "").strip() if existing else ""
        file_id = file_id or _file_id(path)
        relative_path = path.relative_to(root.parent).as_posix()
        if existing is None:
            existing = {
                "file_id": file_id,
                "path": relative_path,
                "name": path.name,
                "format": _format_for(path),
                "size_bytes": path.stat().st_size,
                "source_role": "supporting_attachment",
                "selected_as_primary": False,
                "agent_input_allowed": True,
                "duplicate_relation_present": False,
                "disposition": "READ_FOR_ROUTING",
            }
            files.append(existing)
            existing_by_name[path.name] = existing
        else:
            # Explicit expansion upgrades a governed supporting attachment
            # from metadata-only to model-input.  This is not a role decision;
            # it only opens a source channel the caller selected.
            existing.update({
                "source_role": "supporting_attachment",
                "agent_input_allowed": True,
                "disposition": "READ_FOR_ROUTING",
            })
        packets.append({
            "file_id": file_id,
            "path": relative_path,
            "source_role": "supporting_attachment",
            "route_bearing_sections": sections,
        })

    source_content["attachment_evidence_packets"] = packets
    source_content["attachment_expansion"] = {
        "schema_version": "attachment-source-expansion/1.0",
        "profile": "governed_supporting_attachments",
        "answer_side_files_included": False,
        "file_count": len(packets),
        "section_count": sum(len(row["route_bearing_sections"]) for row in packets),
        "document_root": str(root),
    }
    routing_facts["attachment_evidence_packets"] = packets
    result = dict(payload)
    result["files"] = files
    result["source_content"] = source_content
    result["routing_facts"] = routing_facts
    result["governance"] = {
        **dict(payload.get("governance") or {}),
        "derived_input_view": "governed_supporting_attachments",
        "answer_side_excluded": True,
        "hidden_reference_read": False,
        "expansion_diagnostics": diagnostics,
    }
    return result


def expand_directory(
    source_root: str | Path,
    *,
    document_root: str | Path,
    output_root: str | Path,
) -> dict[str, Any]:
    source_dir = Path(source_root).expanduser().resolve()
    output_dir = Path(output_root).expanduser().resolve()
    output_dir.mkdir(parents=True, exist_ok=True)
    rows: list[dict[str, Any]] = []
    for path in sorted(source_dir.glob("*.source.json")):
        expanded = expand_case(path, document_root=document_root)
        out = output_dir / path.name
        out.write_text(json.dumps(expanded, ensure_ascii=False, indent=2), encoding="utf-8")
        rows.append({
            "case_id": _case_id(path, expanded),
            "source_path": str(path),
            "output_path": str(out),
            "attachment_file_count": len((expanded.get("source_content") or {}).get("attachment_evidence_packets") or []),
        })
    manifest = {
        "schema_version": "attachment-source-expansion-manifest/1.0",
        "profile": "governed_supporting_attachments",
        "source_root": str(source_dir),
        "document_root": str(Path(document_root).expanduser().resolve()),
        "hidden_reference_read": False,
        "rows": rows,
    }
    (output_dir / "manifest.json").write_text(
        json.dumps(manifest, ensure_ascii=False, indent=2), encoding="utf-8"
    )
    return manifest


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source-root", type=Path, required=True)
    parser.add_argument("--document-root", type=Path, required=True)
    parser.add_argument("--out-root", type=Path, required=True)
    args = parser.parse_args(argv)
    manifest = expand_directory(
        args.source_root,
        document_root=args.document_root,
        output_root=args.out_root,
    )
    print(json.dumps({
        "cases": len(manifest["rows"]),
        "attachment_files": sum(row["attachment_file_count"] for row in manifest["rows"]),
        "output_root": str(args.out_root.resolve()),
        "hidden_reference_read": False,
    }, ensure_ascii=False, indent=2))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())


__all__ = ["expand_case", "expand_directory"]
