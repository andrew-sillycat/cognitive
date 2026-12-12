#!/usr/bin/env python3
"""Small command-compatible OCR provider for the document pipeline.

The Go adapter calls this process with a JSON list of bounded page images. The
provider uses a locally installed Tesseract binary as a deterministic fallback
when PaddleOCR is not installed; Chinese recognition is only enabled when the
corresponding ``chi_sim`` language data is present. It never guesses a missing
language model or treats an empty result as a successful read.
"""

from __future__ import annotations

import base64
import json
import os
import shutil
import subprocess
import sys
import tempfile
from typing import Any


PROVIDER = "cognitive-local-ocr"
VERSION = "1.0.0"


def _languages(raw: str, binary: str) -> str:
    requested = [item.strip().lower() for item in raw.replace(";", ",").split(",") if item.strip()]
    mapped: list[str] = []
    for item in requested or ["eng"]:
        if item in {"zh", "zh-cn", "chinese", "chi_sim"}:
            mapped.append("chi_sim")
        elif item in {"en", "en-us", "eng", "english"}:
            mapped.append("eng")
        elif item in {"osd", "script"}:
            mapped.append("osd")
        else:
            mapped.append(item)
    result = subprocess.run([binary, "--list-langs"], check=False, capture_output=True, text=True)
    available = {line.strip() for line in result.stdout.splitlines()[1:] if line.strip()}
    missing = [item for item in dict.fromkeys(mapped) if item not in available]
    if missing:
        raise RuntimeError("OCR language data unavailable: " + ", ".join(missing) + "; install the matching tessdata")
    return "+".join(dict.fromkeys(mapped))


def _recognize(payload: dict[str, Any]) -> dict[str, Any]:
    binary = shutil.which("tesseract")
    if not binary:
        raise RuntimeError("OCR provider requires tesseract or a PaddleOCR-compatible replacement")
    language = _languages(str(payload.get("lang", "eng")), binary)
    images = payload.get("images")
    if not isinstance(images, list) or not images:
        return {"provider": PROVIDER, "provider_version": VERSION, "results": []}
    results: list[dict[str, Any]] = []
    with tempfile.TemporaryDirectory(prefix="cognitive-ocr-") as directory:
        for index, item in enumerate(images):
            if not isinstance(item, dict):
                raise RuntimeError(f"OCR image {index} is not an object")
            image_id = str(item.get("id", "")).strip()
            encoded = str(item.get("content_base64", "")).strip()
            if not image_id or not encoded:
                raise RuntimeError(f"OCR image {index} requires id and content_base64")
            try:
                content = base64.b64decode(encoded, validate=True)
            except Exception as exc:
                raise RuntimeError(f"OCR image {image_id} has invalid base64: {exc}") from exc
            if not content or len(content) > 12 * 1024 * 1024:
                raise RuntimeError(f"OCR image {image_id} exceeds the 12 MiB limit")
            image_path = os.path.join(directory, f"image-{index}.png")
            with open(image_path, "wb") as stream:
                stream.write(content)
            command = [binary, image_path, "stdout", "-l", language, "--psm", "6"]
            result = subprocess.run(command, check=False, capture_output=True, text=True)
            if result.returncode != 0:
                raise RuntimeError(result.stderr.strip() or f"tesseract failed for OCR image {image_id}")
            text = result.stdout.strip()
            if not text:
                raise RuntimeError(f"OCR returned no text for image {image_id}")
            lines = [{"text": line, "confidence": 0.0} for line in text.splitlines() if line.strip()]
            results.append({"id": image_id, "text": text, "confidence": 0.0, "lines": lines})
    return {"provider": PROVIDER, "provider_version": VERSION, "results": results}


def main() -> None:
    if len(sys.argv) != 2 or sys.argv[1] != "ocr":
        raise SystemExit("only the ocr command is supported")
    try:
        payload = json.load(sys.stdin)
        print(json.dumps(_recognize(payload), ensure_ascii=False))
    except Exception as exc:
        print(str(exc), file=sys.stderr)
        raise SystemExit(1)


if __name__ == "__main__":
    main()
