#!/usr/bin/env python3
"""MinerU -> Cognitive document block contract adapter."""

from __future__ import annotations

import argparse
import base64
import hashlib
import html
import json
import mimetypes
import re
import subprocess
import sys
from html.parser import HTMLParser
from pathlib import Path
from typing import Any


ROOT = Path(__file__).resolve().parents[1]
MINERU = ROOT / ".venv-mineru" / "bin" / "mineru"
MAX_EMBEDDED_IMAGE_BYTES = 16 * 1024 * 1024


class _TextExtractor(HTMLParser):
    def __init__(self) -> None:
        super().__init__()
        self.parts: list[str] = []

    def handle_data(self, data: str) -> None:
        value = data.strip()
        if value:
            self.parts.append(value)


class _TableExtractor(HTMLParser):
    """Preserve row/cell boundaries instead of flattening a table to prose."""

    def __init__(self) -> None:
        super().__init__()
        self.rows: list[list[str]] = []
        self.row: list[str] = []
        self.cell: list[str] = []
        self.in_cell = False

    def handle_starttag(self, tag: str, attrs: list[tuple[str, str | None]]) -> None:
        if tag.lower() in {"td", "th"}:
            self.in_cell = True
            self.cell = []

    def handle_data(self, data: str) -> None:
        value = data.strip()
        if self.in_cell and value:
            self.cell.append(value)

    def handle_endtag(self, tag: str) -> None:
        tag = tag.lower()
        if tag in {"td", "th"}:
            self.row.append(" ".join(self.cell).strip())
            self.cell = []
            self.in_cell = False
        elif tag == "tr":
            if self.row:
                self.rows.append(self.row)
            self.row = []


def _strip_html(value: str) -> str:
    if "<table" in value.lower():
        table = _TableExtractor()
        table.feed(html.unescape(value))
        if table.rows:
            return "\n".join("\t".join(row) for row in table.rows)
    parser = _TextExtractor()
    parser.feed(html.unescape(value))
    return "\t".join(parser.parts)


def _first(item: dict[str, Any], *keys: str) -> Any:
    for key in keys:
        value = item.get(key)
        if value not in (None, "", [], {}):
            return value
    return None


def _as_text(value: Any) -> str:
    if value is None:
        return ""
    if isinstance(value, str):
        return value.strip()
    if isinstance(value, list):
        return "\n".join(filter(None, (_as_text(item) for item in value)))
    if isinstance(value, dict):
        return _as_text(_first(
            value,
            "text",
            "title_content",
            "paragraph_content",
            "page_header_content",
            "page_footer_content",
            "chart_caption",
            "table_caption",
            "image_caption",
            "html",
            "table_body",
            "content",
            "caption",
            "body",
        ))
    return str(value).strip()


def _content_items(payload: Any) -> list[dict[str, Any]]:
    if isinstance(payload, list):
        # MinerU 3.4 content_list_v2 is `pages -> blocks`; the older contract
        # is a flat block list. Preserve the outer page index only for the
        # paged form so a flat list is not mistaken for one block per page.
        if any(isinstance(item, list) for item in payload):
            result: list[dict[str, Any]] = []
            for page_index, page in enumerate(payload):
                if not isinstance(page, list):
                    continue
                for item in _content_items(page):
                    item.setdefault("page_idx", page_index)
                    result.append(item)
            return result
        return [dict(item) for item in payload if isinstance(item, dict)]
    if isinstance(payload, dict):
        for key in ("content_list", "blocks", "items", "content"):
            value = payload.get(key)
            if isinstance(value, list):
                return [item for item in value if isinstance(item, dict)]
        pages = payload.get("pages")
        if isinstance(pages, list):
            result: list[dict[str, Any]] = []
            for page_index, page in enumerate(pages):
                if not isinstance(page, dict):
                    continue
                for item in _content_items(page):
                    item.setdefault("page_idx", page_index)
                    result.append(item)
            return result
    return []


def _image_evidence(nested: dict[str, Any], content_root: Path | None) -> tuple[str, str, str, str]:
    if content_root is None:
        return "", "", "", ""
    source = nested.get("image_source")
    if not isinstance(source, dict) or not isinstance(source.get("path"), str):
        return "", "", "", ""
    root = content_root.resolve()
    image_path = (root / source["path"]).resolve()
    try:
        image_path.relative_to(root)
    except ValueError:
        return "", "", "", ""
    if not image_path.is_file() or image_path.stat().st_size > MAX_EMBEDDED_IMAGE_BYTES:
        return "", "", "", ""
    content = image_path.read_bytes()
    media_type = mimetypes.guess_type(image_path.name)[0] or "application/octet-stream"
    digest = "sha256:" + hashlib.sha256(content).hexdigest()
    return base64.b64encode(content).decode("ascii"), media_type, digest, image_path.name


def normalize_content_list(
    payload: Any,
    input_path: Path,
    provider_version: str,
    content_root: Path | None = None,
) -> list[dict[str, Any]]:
    blocks: list[dict[str, Any]] = []
    char_offset = 0
    for item in _content_items(payload):
        item_type = str(_first(item, "type", "block_type", "category") or "text").lower()
        nested = item.get("content") if isinstance(item.get("content"), dict) else {}
        raw_html = _first(item, "table_body", "html") or _first(nested, "html", "table_body")
        raw_text = raw_html if item_type in {"table", "table_body"} else _first(
            item, "text", "content", "table_body", "html", "latex", "equation", "code"
        )
        text = _as_text(raw_text)
        if isinstance(raw_html, str) and ("<table" in raw_html.lower() or item_type == "table"):
            text = _strip_html(raw_html)
        elif isinstance(raw_text, str) and "<table" in raw_text.lower():
            text = _strip_html(raw_text)
        caption = _as_text(_first(
            item, "caption", "table_caption", "image_caption", "chart_caption"
        ) or _first(nested, "caption", "table_caption", "image_caption", "chart_caption"))
        if caption and caption not in text:
            text = (caption + "\n" + text).strip()
        if isinstance(raw_html, str) and "<table" in raw_html.lower():
            text = "\n".join(
                "\t".join(re.sub(r" +", " ", cell.strip()) for cell in line.split("\t"))
                for line in text.splitlines()
                if line.strip()
            ).strip()
        else:
            text = re.sub(r"[ \t]+", " ", text).strip()
        image_base64, image_media_type, image_digest, image_name = _image_evidence(nested, content_root)
        substantive_content = _as_text(_first(nested, "content", "html", "table_body"))
        ocr_required = bool(image_base64 and item_type in {"image", "chart"} and not substantive_content)
        if not text and not ocr_required:
            continue

        if item_type in {"title", "heading", "header"}:
            block_kind = "heading"
        elif item_type in {"table", "table_body"}:
            block_kind = "table_row"
        elif item_type in {"equation", "formula", "interline_equation"}:
            block_kind = "equation"
        elif item_type in {"list", "list_item"}:
            block_kind = "list_item"
        else:
            block_kind = "paragraph"

        zero_based_page = _first(item, "page_idx", "page_index")
        one_based_page = _first(item, "page_no", "page")
        try:
            page = int(zero_based_page) + 1 if zero_based_page is not None else max(1, int(one_based_page))
        except (TypeError, ValueError):
            page = 1
        block_number = len(blocks) + 1
        block: dict[str, Any] = {
            "block_kind": block_kind,
            "text": text,
            "_source_path": str(input_path),
            "_source_page": max(1, page),
            "_source_row": block_number,
            "_source_block": block_number,
            "_char_start": char_offset,
            "_char_end": char_offset + len(text),
            "_ocr_required": ocr_required,
            "_ocr_status": "required" if ocr_required else "handled_by_parser",
            "_document_provider": "mineru",
            "_document_provider_version": provider_version,
            "semantic_type": item_type,
        }
        bbox = _first(item, "bbox", "box", "poly")
        if bbox is not None:
            block["bbox"] = bbox
        if image_base64:
            block["_ocr_image_base64"] = image_base64
            block["_ocr_image_media_type"] = image_media_type
            block["_ocr_image_digest"] = image_digest
            block["_ocr_image_name"] = image_name
            block["_ocr_available"] = True
        if ocr_required:
            block["_ocr_reason"] = "missing_image_text"
        level = _first(item, "text_level", "level", "heading_level") or _first(
            nested, "text_level", "level", "heading_level"
        )
        if block_kind == "heading":
            try:
                block["heading_level"] = max(1, int(level or 1))
            except (TypeError, ValueError):
                block["heading_level"] = 1
        blocks.append(block)
        char_offset += len(text) + 1
    return blocks


def _fallback_markdown(markdown_path: Path, input_path: Path, provider_version: str) -> list[dict[str, Any]]:
    blocks: list[dict[str, Any]] = []
    char_offset = 0
    for line_number, line in enumerate(markdown_path.read_text(encoding="utf-8", errors="replace").splitlines(), 1):
        text = line.strip()
        if not text or text.startswith("!["):
            continue
        heading = len(text) - len(text.lstrip("#"))
        if heading:
            text = text[heading:].strip()
        block = {
            "block_kind": "heading" if heading else "paragraph",
            "text": text,
            "heading_level": max(1, heading) if heading else None,
            "_source_path": str(input_path),
            "_source_page": 1,
            "_source_row": line_number,
            "_source_block": len(blocks) + 1,
            "_char_start": char_offset,
            "_char_end": char_offset + len(text),
            "_ocr_required": False,
            "_ocr_status": "handled_by_parser",
            "_document_provider": "mineru",
            "_document_provider_version": provider_version,
        }
        if block["heading_level"] is None:
            block.pop("heading_level")
        blocks.append(block)
        char_offset += len(text) + 1
    return blocks


def mineru_version() -> str:
    result = subprocess.run([str(MINERU), "--version"], check=True, capture_output=True, text=True)
    return result.stdout.strip().rsplit(" ", 1)[-1]


def health() -> int:
    payload = {
        "provider": "mineru",
        "version": mineru_version(),
        "ready": MINERU.is_file(),
        "executable": str(MINERU),
    }
    print(json.dumps(payload, ensure_ascii=False))
    return 0


def parse_document(args: argparse.Namespace) -> int:
    input_path = Path(args.input).resolve()
    output_path = Path(args.output).resolve()
    if not input_path.is_file():
        raise FileNotFoundError(f"input document not found: {input_path}")
    output_path.mkdir(parents=True, exist_ok=True)
    version = mineru_version()
    command = [
        str(MINERU), "--path", str(input_path), "--output", str(output_path),
        "--lang", args.lang, "--backend", args.backend, "--method", args.method,
        "--formula", "true" if args.formula else "false",
        "--table", "true" if args.table else "false",
    ]
    if args.max_pages > 0:
        command.extend(["--start", "0", "--end", str(args.max_pages - 1)])
    completed = subprocess.run(command, capture_output=True, text=True)
    if completed.returncode != 0:
        raise RuntimeError(f"MinerU failed ({completed.returncode}): {completed.stderr[-8000:]}")

    candidates = sorted(output_path.rglob("*_content_list_v2.json"))
    if not candidates:
        candidates = sorted(output_path.rglob("*_content_list.json"))
    blocks: list[dict[str, Any]] = []
    contract_source = ""
    if candidates:
        contract_source = str(candidates[0])
        payload = json.loads(candidates[0].read_text(encoding="utf-8"))
        blocks = normalize_content_list(payload, input_path, version, candidates[0].parent)
    if not blocks:
        markdown = sorted(output_path.rglob("*.md"))
        if markdown:
            contract_source = str(markdown[0])
            blocks = _fallback_markdown(markdown[0], input_path, version)
    if not blocks:
        raise RuntimeError("MinerU completed but produced no readable content list or Markdown blocks")

    print(json.dumps({
        "provider": "mineru",
        "provider_version": version,
        "blocks": blocks,
        "diagnostics": {
            "method": args.method,
            "backend": args.backend,
            "contract_source": contract_source,
            "stdout_tail": completed.stdout[-2000:],
        },
    }, ensure_ascii=False))
    return 0


def normalize_saved_content(args: argparse.Namespace) -> int:
    content_list = Path(args.content_list).resolve()
    input_path = Path(args.input).resolve()
    payload = json.loads(content_list.read_text(encoding="utf-8"))
    blocks = normalize_content_list(payload, input_path, args.provider_version, content_list.parent)
    if not blocks:
        raise RuntimeError(f"no readable blocks in {content_list}")
    print(json.dumps({
        "provider": "mineru",
        "provider_version": args.provider_version,
        "blocks": blocks,
        "diagnostics": {"contract_source": str(content_list), "mode": "normalize-existing"},
    }, ensure_ascii=False))
    return 0


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(description="Cognitive MinerU provider")
    sub = parser.add_subparsers(dest="command", required=True)
    sub.add_parser("health")
    parse = sub.add_parser("parse")
    parse.add_argument("--input", required=True)
    parse.add_argument("--output", required=True)
    parse.add_argument("--media-type", default="pdf")
    parse.add_argument("--document-digest", default="")
    parse.add_argument("--method", choices=("auto", "txt", "ocr"), default="auto")
    parse.add_argument("--backend", default="pipeline")
    parse.add_argument("--lang", default="ch")
    parse.add_argument("--max-pages", type=int, default=0)
    parse.add_argument("--table", action=argparse.BooleanOptionalAction, default=True)
    parse.add_argument("--formula", action=argparse.BooleanOptionalAction, default=True)
    normalize = sub.add_parser("normalize")
    normalize.add_argument("--content-list", required=True)
    normalize.add_argument("--input", required=True)
    normalize.add_argument("--provider-version", default="3.4.4")
    return parser


def main() -> int:
    args = build_parser().parse_args()
    try:
        if args.command == "health":
            return health()
        if args.command == "normalize":
            return normalize_saved_content(args)
        return parse_document(args)
    except Exception as exc:  # provider boundary must return one concise diagnostic
        print(json.dumps({"provider": "mineru", "error": str(exc)}, ensure_ascii=False), file=sys.stderr)
        return 1


if __name__ == "__main__":
    raise SystemExit(main())
