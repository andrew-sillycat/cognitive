#!/usr/bin/env python3
"""Small deterministic document parser for the Cognitive pipeline.

The provider deliberately emits document blocks only. It does not infer
ontology facts and it never writes platform state. PDF uses the installed
pdftotext binary; PPTX and XLSX are read from their Open XML packages so the
provider has no Python office-library dependency.
"""

from __future__ import annotations

import argparse
import base64
import json
import os
import re
import shutil
import subprocess
import sys
import tempfile
import zipfile
from typing import Any
from xml.etree import ElementTree as ET


PROVIDER = "cognitive-local-document-parser"
VERSION = "1.0.0"
NS_A = "http://schemas.openxmlformats.org/drawingml/2006/main"
NS_S = "http://schemas.openxmlformats.org/spreadsheetml/2006/main"


def _block(kind: str, text: str, page: int, number: int, **extra: Any) -> dict[str, Any]:
    value: dict[str, Any] = {
        "block_kind": kind,
        "text": text.strip(),
        "_source_page": page,
        "_source_block": number,
        "_source_row": number,
        "_ocr_required": False,
    }
    value.update(extra)
    return value


def _pdf(path: str) -> list[dict[str, Any]]:
    binary = shutil.which("pdftotext")
    if not binary:
        raise RuntimeError("PDF parser requires pdftotext; install Poppler or configure a MinerU provider")
    result = subprocess.run([binary, "-layout", path, "-"], check=False, capture_output=True)
    if result.returncode != 0:
        raise RuntimeError(result.stderr.decode("utf-8", "replace").strip() or "pdftotext failed")
    pages = result.stdout.decode("utf-8", "replace").replace("\r\n", "\n").split("\f")
    blocks: list[dict[str, Any]] = []
    number = 0
    for page_no, page in enumerate(pages, 1):
        for raw in page.splitlines():
            text = raw.strip()
            if not text:
                continue
            number += 1
            # Keep short standalone lines as headings; the downstream layout
            # stage can still treat all blocks as paragraphs when uncertain.
            kind = "heading" if len(text) <= 80 and (text.endswith("：") or re.match(r"^(第[一二三四五六七八九十百]+[章节条]|[一二三四五六七八九十百]+、)", text)) else "paragraph"
            blocks.append(_block(kind, text, page_no, number))
    if not blocks:
        return _pdf_ocr_pages(path)
    return blocks


def _pdf_ocr_pages(path: str) -> list[dict[str, Any]]:
    """Render scanned PDF pages as explicit OCR evidence blocks.

    Recognition remains a separate provider. Keeping the rendered image and
    page coordinate here lets the Go OCR adapter attach text without losing
    the original document digest or pretending that a parser understood the
    page itself.
    """
    renderer = shutil.which("pdftoppm")
    if not renderer:
        raise RuntimeError("PDF contains no extractable text; install pdftoppm or configure an OCR parser")
    with tempfile.TemporaryDirectory(prefix="cognitive-pdf-ocr-") as directory:
        prefix = os.path.join(directory, "page")
        result = subprocess.run(
            [renderer, "-png", "-r", "150", "-f", "1", "-l", "100", path, prefix],
            check=False,
            capture_output=True,
        )
        if result.returncode != 0:
            detail = result.stderr.decode("utf-8", "replace").strip()
            raise RuntimeError(detail or "pdftoppm failed while preparing OCR pages")
        image_paths = sorted(
            (os.path.join(directory, name) for name in os.listdir(directory) if name.endswith(".png")),
            key=lambda item: int(re.search(r"-(\d+)\.png$", item).group(1)) if re.search(r"-(\d+)\.png$", item) else 0,
        )
        if not image_paths:
            raise RuntimeError("PDF contains no extractable text and could not be rendered for OCR")
        blocks: list[dict[str, Any]] = []
        for number, image_path in enumerate(image_paths, 1):
            with open(image_path, "rb") as stream:
                encoded = base64.b64encode(stream.read()).decode("ascii")
            block = _block("ocr_page", "", number, number)
            block["_ocr_required"] = True
            block["_ocr_reason"] = "scanned_page"
            block["_ocr_image_base64"] = encoded
            blocks.append(block)
        return blocks


def _pptx(path: str) -> list[dict[str, Any]]:
    blocks: list[dict[str, Any]] = []
    number = 0
    with zipfile.ZipFile(path) as package:
        slide_names = sorted(
            (name for name in package.namelist() if re.fullmatch(r"ppt/slides/slide\d+\.xml", name)),
            key=lambda name: int(re.search(r"(\d+)", name).group(1)),
        )
        for page_no, name in enumerate(slide_names, 1):
            root = ET.fromstring(package.read(name))
            paragraphs = root.findall(".//{%s}p" % NS_A)
            slide_blocks = []
            for paragraph in paragraphs:
                text = "".join((node.text or "") for node in paragraph.findall(".//{%s}t" % NS_A)).strip()
                if text:
                    slide_blocks.append(text)
            for index, text in enumerate(slide_blocks):
                number += 1
                blocks.append(_block("heading" if index == 0 else "paragraph", text, page_no, number, _source_slide=page_no))
    if not blocks:
        raise RuntimeError("PPTX contains no readable text")
    return blocks


def _column_number(reference: str) -> int:
    letters = re.match(r"([A-Z]+)", reference.upper())
    if not letters:
        return 0
    value = 0
    for char in letters.group(1):
        value = value * 26 + ord(char) - ord("A") + 1
    return value


def _xlsx(path: str) -> list[dict[str, Any]]:
    blocks: list[dict[str, Any]] = []
    number = 0
    with zipfile.ZipFile(path) as package:
        shared: list[str] = []
        if "xl/sharedStrings.xml" in package.namelist():
            root = ET.fromstring(package.read("xl/sharedStrings.xml"))
            for item in root.findall("{%s}si" % NS_S):
                shared.append("".join((node.text or "") for node in item.findall(".//{%s}t" % NS_S)))
        sheets = sorted(
            (name for name in package.namelist() if re.fullmatch(r"xl/worksheets/sheet\d+\.xml", name)),
            key=lambda name: int(re.search(r"(\d+)", name).group(1)),
        )
        for sheet_no, name in enumerate(sheets, 1):
            number += 1
            blocks.append(_block("heading", f"Sheet {sheet_no}", sheet_no, number, _source_sheet=sheet_no))
            root = ET.fromstring(package.read(name))
            for row in root.findall(".//{%s}row" % NS_S):
                cells: dict[int, str] = {}
                for cell in row.findall("{%s}c" % NS_S):
                    reference = cell.attrib.get("r", "")
                    value_node = cell.find("{%s}v" % NS_S)
                    inline = cell.find("{%s}is" % NS_S)
                    value = ""
                    if inline is not None:
                        value = "".join((node.text or "") for node in inline.findall(".//{%s}t" % NS_S))
                    elif value_node is not None and value_node.text is not None:
                        value = value_node.text
                        if cell.attrib.get("t") == "s":
                            try:
                                value = shared[int(value)]
                            except (ValueError, IndexError):
                                pass
                    if value != "":
                        cells[_column_number(reference)] = value
                if not cells:
                    continue
                number += 1
                text = "\t".join(cells[index] for index in sorted(cells))
                row_number = row.attrib.get("r", str(number))
                blocks.append(_block("table_row", text, sheet_no, number, _source_sheet=sheet_no, _source_row=int(row_number)))
    if not blocks:
        raise RuntimeError("XLSX contains no readable worksheets")
    return blocks


def parse_document(path: str, media_type: str) -> list[dict[str, Any]]:
    media = media_type.lower().strip()
    extension = os.path.splitext(path)[1].lower()
    if media in {"pdf", "application/pdf"} or extension == ".pdf":
        return _pdf(path)
    if media in {"pptx", "application/vnd.openxmlformats-officedocument.presentationml.presentation"} or extension == ".pptx":
        return _pptx(path)
    if media in {"xlsx", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"} or extension == ".xlsx":
        return _xlsx(path)
    raise RuntimeError(f"unsupported media type: {media_type or extension}")


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("command")
    parser.add_argument("--input", required=True)
    parser.add_argument("--output", required=True)
    parser.add_argument("--media-type", default="")
    parser.add_argument("--document-digest", default="")
    parser.add_argument("--method", default="auto")
    parser.add_argument("--backend", default="pipeline")
    parser.add_argument("--lang", default="ch")
    parser.add_argument("--no-table", action="store_true")
    args = parser.parse_args()
    if args.command != "parse":
        raise SystemExit("only the parse command is supported")
    blocks = parse_document(args.input, args.media_type)
    if args.no_table:
        blocks = [item for item in blocks if item.get("block_kind") != "table_row"]
    payload = {"provider": PROVIDER, "provider_version": VERSION, "blocks": blocks}
    with open(args.output, "w", encoding="utf-8") as stream:
        json.dump(payload, stream, ensure_ascii=False)
    # The adapter consumes stdout as the canonical response. The output file
    # is kept as a provider-side artifact for parity with heavier parsers.
    print(json.dumps(payload, ensure_ascii=False))
    # Keep the human-readable diagnostic on stderr so the Go adapter can
    # decode stdout without having to guess where the payload starts.
    print(json.dumps({"provider": PROVIDER, "provider_version": VERSION, "blocks": len(blocks)}, ensure_ascii=False), file=sys.stderr)


if __name__ == "__main__":
    main()
