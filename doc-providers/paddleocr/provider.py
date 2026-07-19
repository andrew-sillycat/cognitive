#!/usr/bin/env python3
"""PaddleOCR -> Cognitive OCR result contract adapter."""

from __future__ import annotations

import argparse
import base64
import contextlib
import importlib.metadata
import io
import json
import statistics
import sys
import tempfile
from pathlib import Path
from typing import Any


def versions() -> dict[str, str]:
    return {
        "paddlepaddle": importlib.metadata.version("paddlepaddle"),
        "paddleocr": importlib.metadata.version("paddleocr"),
        "paddlex": importlib.metadata.version("paddlex"),
        "pillow": importlib.metadata.version("pillow"),
    }


def health() -> int:
    with contextlib.redirect_stdout(sys.stderr):
        import paddle  # noqa: F401
        import paddleocr  # noqa: F401
    print(json.dumps({"provider": "paddleocr", "ready": True, "versions": versions()}, ensure_ascii=False))
    return 0


def _result_payload(result: Any) -> dict[str, Any]:
    payload = getattr(result, "json", result)
    if callable(payload):
        payload = payload()
    if isinstance(payload, dict) and isinstance(payload.get("res"), dict):
        payload = payload["res"]
    return payload if isinstance(payload, dict) else {}


def _lines_from_payload(payload: dict[str, Any]) -> list[dict[str, Any]]:
    texts = payload.get("rec_texts") or []
    scores = payload.get("rec_scores") or []
    boxes = payload.get("rec_boxes") or payload.get("rec_polys") or []
    lines: list[dict[str, Any]] = []
    for line_index, text in enumerate(texts):
        value = str(text).strip()
        if not value:
            continue
        score = float(scores[line_index]) if line_index < len(scores) else 0.0
        box = boxes[line_index] if line_index < len(boxes) else None
        lines.append({"text": value, "confidence": score, "bbox": box})
    return lines


def _normalized_result(image_id: str, payload: dict[str, Any]) -> dict[str, Any]:
    lines = _lines_from_payload(payload)
    confidence = statistics.fmean(line["confidence"] for line in lines) if lines else 0.0
    return {
        "id": image_id,
        "text": "\n".join(line["text"] for line in lines),
        "confidence": confidence,
        "lines": lines,
    }


def recognize() -> int:
    request = json.load(sys.stdin)
    images = request.get("images") or []
    if not isinstance(images, list) or not images:
        raise ValueError("OCR request requires a non-empty images array")
    lang = str(request.get("lang") or "ch")
    with contextlib.redirect_stdout(sys.stderr):
        from paddleocr import PaddleOCR
        engine = PaddleOCR(
            lang=lang,
            device="cpu",
            use_doc_orientation_classify=False,
            use_doc_unwarping=False,
            use_textline_orientation=False,
        )

    results: list[dict[str, Any]] = []
    with tempfile.TemporaryDirectory(prefix="cognitive-paddleocr-") as tmp:
        temp_root = Path(tmp)
        for index, image in enumerate(images):
            image_id = str(image.get("id") or index + 1)
            encoded = str(image.get("content_base64") or "")
            if not encoded:
                raise ValueError(f"OCR image {image_id} has no content_base64")
            image_path = temp_root / f"{index + 1}.png"
            image_path.write_bytes(base64.b64decode(encoded, validate=True))
            with contextlib.redirect_stdout(sys.stderr):
                predictions = engine.predict(str(image_path))
            lines: list[dict[str, Any]] = []
            for prediction in predictions:
                lines.extend(_lines_from_payload(_result_payload(prediction)))
            confidence = statistics.fmean(line["confidence"] for line in lines) if lines else 0.0
            results.append({
                "id": image_id,
                "text": "\n".join(line["text"] for line in lines),
                "confidence": confidence,
                "lines": lines,
            })
    print(json.dumps({"provider": "paddleocr", "provider_version": versions()["paddleocr"], "results": results}, ensure_ascii=False))
    return 0


def normalize_saved_result(input_path: Path) -> int:
    payload = json.loads(input_path.read_text(encoding="utf-8"))
    if isinstance(payload, dict):
        payload = [payload]
    if not isinstance(payload, list):
        raise ValueError("saved PaddleOCR result must be an object or array")
    results = [
        _normalized_result(str(index + 1), _result_payload(item))
        for index, item in enumerate(payload)
    ]
    results = [item for item in results if item["text"]]
    if not results:
        raise ValueError(f"saved PaddleOCR result has no recognized text: {input_path}")
    print(json.dumps({
        "provider": "paddleocr",
        "provider_version": versions()["paddleocr"],
        "results": results,
        "diagnostics": {"contract_source": str(input_path.resolve()), "mode": "normalize-existing"},
    }, ensure_ascii=False))
    return 0


def main() -> int:
    parser = argparse.ArgumentParser(description="Cognitive PaddleOCR provider")
    sub = parser.add_subparsers(dest="command", required=True)
    sub.add_parser("health")
    sub.add_parser("ocr")
    normalize = sub.add_parser("normalize")
    normalize.add_argument("--input", required=True)
    args = parser.parse_args()
    try:
        if args.command == "health":
            return health()
        if args.command == "normalize":
            return normalize_saved_result(Path(args.input))
        return recognize()
    except Exception as exc:
        print(json.dumps({"provider": "paddleocr", "error": str(exc)}, ensure_ascii=False), file=sys.stderr)
        return 1


if __name__ == "__main__":
    raise SystemExit(main())
