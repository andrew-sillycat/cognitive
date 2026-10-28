#!/usr/bin/env python3
"""Attach current-document form candidates to source cases.

This creates an explicit evaluation input profile for OA handling forms.  The
form is a source channel, not a reference label: only phrases parsed by
``official_form_adapter`` are attached, each with a content-addressed source
reference.  The utility never opens a ``hidden_gold`` directory and never
assigns a WorkItem id.  The default library binder requires a single WorkItem
with an exact evidence anchor; the runtime may additionally bind an explicitly
marked ``current_document`` form scope to each real WorkItem, without guessing
or copying ordinary document candidates across the case.
"""

from __future__ import annotations

import argparse
import hashlib
import json
import re
from pathlib import Path
from typing import Any, Mapping
import zipfile
import xml.etree.ElementTree as ET

from pca_runtime.scripts.official_form_adapter import extract_form_assignment_candidates


def _explicit_routing_directives(text: str) -> list[str]:
    """Find current-form routing instructions without assigning lead/co roles.

    Some OA forms give a disposition such as ``并转某室阅`` or ``建议请 A、B
    阅处``.  These are authoritative current-routing signals, but the wording
    does not prove a lead/co responsibility role.  Keep them as observability
    metadata only; role extraction remains the responsibility of the governed
    adapter above.
    """
    labels = list(re.finditer(r"(?:拟办意见|领导批示)\s*[：:]?", text or ""))
    if not labels:
        return []
    body = "\n".join(
        (text[m.end(): next_m.start() if next_m else len(text)])
        for m, next_m in zip(labels, labels[1:] + [None])
    )
    return [
        match.group(0).strip()
        for match in re.finditer(
            r"(?:并转|建议请|转请)\s*[^。；\n]{1,240}"
            r"(?:阅(?:处|办|示|悉)?|办理|处置|转办)",
            body,
        )
    ]


def _read(path: Path) -> dict[str, Any]:
    value = json.loads(path.read_text(encoding="utf-8"))
    if not isinstance(value, dict):
        raise ValueError(f"source case must be an object: {path}")
    return value


def case_id_for(path: Path, payload: Mapping[str, Any] | None = None) -> str:
    value = str((payload or {}).get("case_id") or "").strip()
    if value:
        return value
    suffix = ".source.json"
    return path.name[: -len(suffix)] if path.name.endswith(suffix) else path.stem


def _folder_for_case(document_root: Path, case_id: str) -> Path | None:
    matches = sorted(
        path for path in document_root.iterdir()
        if path.is_dir() and path.name.split("_", 1)[0] == case_id
    )
    return matches[0] if matches else None


def _find_form(folder: Path) -> Path | None:
    matches = sorted(
        path for path in folder.rglob("*")
        if path.is_file()
        and path.suffix.lower() in {".md", ".ofd"}
        if "公文表单" in path.name
        or "转办处理表" in path.name
        or "转办办理" in path.name
    )
    return matches[0] if matches else None


def _read_form_text(path: Path) -> str:
    """Read UTF-8 OCR/Markdown or the text layer of an OFD form.

    OFD is a ZIP container; its page ``Content.xml`` files carry the visible
    ``TextCode`` nodes.  Reading only that text layer keeps this adapter
    source-only and avoids introducing a heavyweight document-conversion
    dependency into the Factory.
    """
    if path.suffix.lower() != ".ofd":
        return path.read_text(encoding="utf-8")
    chunks: list[str] = []
    with zipfile.ZipFile(path) as archive:
        names = sorted(
            name for name in archive.namelist()
            if "/Pages/" in name and name.endswith("/Content.xml")
        )
        for name in names:
            root = ET.fromstring(archive.read(name))
            chunks.extend(
                text.strip()
                for node in root.iter()
                if node.tag.rsplit("}", 1)[-1] == "TextCode"
                for text in [node.text or ""]
                if text.strip()
            )
    if not chunks:
        raise ValueError(f"OFD form has no visible text layer: {path}")
    return "\n".join(chunks)


def attach_case(
    source_path: str | Path,
    *,
    document_root: str | Path,
) -> dict[str, Any]:
    """Return one source case with parsed current-form candidates attached."""
    source = Path(source_path).expanduser().resolve()
    root = Path(document_root).expanduser().resolve()
    payload = _read(source)
    case_id = case_id_for(source, payload)
    folder = _folder_for_case(root, case_id)
    diagnostics: list[dict[str, Any]] = []
    candidates: list[dict[str, Any]] = []
    directives: list[str] = []
    form_path: Path | None = None
    if folder is None:
        diagnostics.append({"code": "case_folder_not_found", "case_id": case_id})
    else:
        form_path = _find_form(folder)
        if form_path is None:
            diagnostics.append({"code": "official_form_not_found", "case_id": case_id})
        else:
            form_text = _read_form_text(form_path)
            directives = _explicit_routing_directives(form_text)
            parsed = extract_form_assignment_candidates(
                form_text,
                case_id=case_id,
                source_ref="form:sha256:" + hashlib.sha256(form_path.read_bytes()).hexdigest(),
            )
            candidates = [
                dict(row) for row in parsed.get("candidates") or []
                if isinstance(row, Mapping)
            ]
            diagnostics.extend(parsed.get("diagnostics") or [])

    result = dict(payload)
    result["official_form_candidates"] = candidates
    source_content = dict(payload.get("source_content") or {})
    source_content["official_form_assignment_source"] = {
        "schema_version": "current-document-form-input/1.0",
        "candidate_count": len(candidates),
        "explicit_routing_directive_count": len(directives),
        "explicit_routing_directives": directives,
        "source_ref": candidates[0].get("source_ref") if candidates else None,
        "form_filename": form_path.name if form_path else None,
        "hidden_reference_read": False,
        "work_item_binding": "runtime_exact_scope_anchor_required",
    }
    result["source_content"] = source_content
    files = [
        dict(row) for row in payload.get("files") or []
        if isinstance(row, Mapping)
    ]
    if form_path is not None:
        form_id = hashlib.sha256(form_path.read_bytes()).hexdigest()
        if not any(str(row.get("file_id") or "") == form_id for row in files):
            files.append({
                "file_id": form_id,
                "path": form_path.name,
                "name": form_path.name,
                "format": "ofd",
                "size_bytes": form_path.stat().st_size,
                "source_role": "current_document_assignment_form",
                "selected_as_primary": False,
                "agent_input_allowed": True,
                "disposition": "READ_FOR_ASSIGNMENT",
            })
    result["files"] = files
    result["governance"] = {
        **dict(payload.get("governance") or {}),
        "derived_input_view": "current_document_assignment_candidates",
        "official_form_source_included": True,
        "hidden_reference_read": False,
        "form_attachment_diagnostics": diagnostics,
    }
    return result


def attach_directory(
    source_root: str | Path,
    *,
    document_root: str | Path,
    output_root: str | Path,
    limit: int | None = None,
) -> dict[str, Any]:
    source = Path(source_root).expanduser().resolve()
    output = Path(output_root).expanduser().resolve()
    output.mkdir(parents=True, exist_ok=True)
    paths = sorted(source.glob("*.source.json"), key=lambda path: path.name)
    if limit is not None:
        paths = paths[: max(0, int(limit))]
    rows: list[dict[str, Any]] = []
    for path in paths:
        payload = attach_case(path, document_root=document_root)
        target = output / path.name
        target.write_text(json.dumps(payload, ensure_ascii=False, indent=2), encoding="utf-8")
        rows.append({
            "case_id": case_id_for(path, payload),
            "source_path": str(path),
            "output_path": str(target),
            "candidate_count": len(payload.get("official_form_candidates") or []),
            "hidden_reference_read": False,
            "derived_input_view": "current_document_assignment_candidates",
        })
    manifest = {
        "schema_version": "current-document-form-input-manifest/1.0",
        "source_root": str(source),
        "document_root": str(Path(document_root).expanduser().resolve()),
        "output_root": str(output),
        "hidden_reference_read": False,
        "rows": rows,
    }
    (output / "manifest.json").write_text(
        json.dumps(manifest, ensure_ascii=False, indent=2),
        encoding="utf-8",
    )
    return manifest


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source-root", type=Path, required=True)
    parser.add_argument("--document-root", type=Path, required=True)
    parser.add_argument("--output-root", type=Path, required=True)
    parser.add_argument("--limit", type=int)
    args = parser.parse_args(argv)
    manifest = attach_directory(
        args.source_root,
        document_root=args.document_root,
        output_root=args.output_root,
        limit=args.limit,
    )
    print(json.dumps({
        "output_root": manifest["output_root"],
        "case_count": len(manifest["rows"]),
        "candidate_case_count": sum(row["candidate_count"] > 0 for row in manifest["rows"]),
    }, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
