#!/usr/bin/env python3
from __future__ import annotations

import hashlib
import json
import re
import sys
from collections import Counter
from datetime import datetime, timezone
from pathlib import Path
from typing import Any, Iterable

from docx import Document
from pypdf import PdfReader


EXTRACTOR_VERSION = "0.1.1"
INDICATOR_COUNT_RE = re.compile(r"-(40|41|39)-indicators")
SEQUENCE_RE = re.compile(r"^[0-9]+$")


def clean(text: str) -> str:
    return re.sub(r"\s+", " ", text).strip()


def sha256(path: Path) -> str:
    digest = hashlib.sha256()
    with path.open("rb") as handle:
        for chunk in iter(lambda: handle.read(1024 * 1024), b""):
            digest.update(chunk)
    return digest.hexdigest()


def write_json(path: Path, value: Any) -> None:
    path.write_text(json.dumps(value, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")


def write_jsonl(path: Path, records: Iterable[dict[str, Any]]) -> int:
    count = 0
    with path.open("w", encoding="utf-8") as handle:
        for record in records:
            handle.write(json.dumps(record, ensure_ascii=False, separators=(",", ":")) + "\n")
            count += 1
    return count


def expected_indicator_count(path: Path) -> int | None:
    match = INDICATOR_COUNT_RE.search(path.stem)
    return int(match.group(1)) if match else None


def inspect_pdf(path: Path, source_id: str) -> tuple[dict[str, Any], list[dict[str, Any]]]:
    reader = PdfReader(path)
    page_records = []
    text_statuses: Counter[str] = Counter()

    for page_number, page in enumerate(reader.pages, start=1):
        box = page.mediabox
        width = float(box.width)
        height = float(box.height)
        text = clean(page.extract_text() or "")
        status = "native_text" if len(text) >= 40 else "outlined_or_image"
        text_statuses[status] += 1
        page_records.append(
            {
                "source_id": source_id,
                "page": page_number,
                "width_pt": round(width, 2),
                "height_pt": round(height, 2),
                "rotation": page.rotation,
                "orientation": "landscape" if width > height else "portrait",
                "text_status": status,
                "text": text,
                "evidence_ref": f"sample://{source_id}/page/{page_number}",
                "data_classification": "restricted_local",
            }
        )

    metadata = reader.metadata or {}
    return (
        {
            "page_count": len(reader.pages),
            "text_status_counts": dict(text_statuses),
            "metadata": {
                "title": metadata.get("/Title"),
                "author": metadata.get("/Author"),
                "creator": metadata.get("/Creator"),
                "creation_date": metadata.get("/CreationDate"),
            },
        },
        page_records,
    )


def table_role(rows: list[list[str]]) -> str:
    flattened = "\n".join(cell for row in rows[:4] for cell in row)
    sequences = [row[0] for row in rows if row and SEQUENCE_RE.match(row[0])]
    if "指标名称" in flattened and len(sequences) >= 35:
        return "accounting_indicator_table"
    if rows and rows[0] and rows[0][0] == "行业" and 10 <= len(rows) <= 15:
        return "gdp_industry_summary"
    return "topic_table"


def inspect_docx(
    path: Path, source_id: str
) -> tuple[dict[str, Any], list[dict[str, Any]], list[dict[str, Any]], list[dict[str, Any]], list[dict[str, Any]]]:
    document = Document(path)
    paragraphs = []
    for index, paragraph in enumerate(document.paragraphs):
        text = clean(paragraph.text)
        if not text:
            continue
        paragraphs.append(
            {
                "source_id": source_id,
                "paragraph_index": index,
                "style": paragraph.style.name,
                "text": text,
                "evidence_ref": f"sample://{source_id}/paragraph/{index}",
                "data_classification": "restricted_local",
            }
        )

    tables = []
    indicator_candidates = []
    industry_candidates = []
    role_counts: Counter[str] = Counter()
    for table_index, table in enumerate(document.tables):
        rows = [[clean(cell.text) for cell in row.cells] for row in table.rows]
        role = table_role(rows)
        role_counts[role] += 1
        tables.append(
            {
                "source_id": source_id,
                "table_index": table_index,
                "role": role,
                "row_count": len(rows),
                "column_count": max((len(row) for row in rows), default=0),
                "rows": rows,
                "evidence_ref": f"sample://{source_id}/table/{table_index}",
                "data_classification": "restricted_local",
            }
        )

        if role == "accounting_indicator_table":
            for row_index, row in enumerate(rows):
                if len(row) < 3 or not SEQUENCE_RE.match(row[0]):
                    continue
                indicator_candidates.append(
                    {
                        "candidate_id": f"{source_id}-T{table_index}-R{row_index}",
                        "source_id": source_id,
                        "table_index": table_index,
                        "row_index": row_index,
                        "sequence": int(row[0]),
                        "industry_raw": row[1],
                        "indicator_name_raw": row[2],
                        "value_cells_raw": row[3:],
                        "quality_state": "candidate",
                        "evidence_ref": f"sample://{source_id}/table/{table_index}/row/{row_index}",
                        "data_classification": "restricted_local",
                    }
                )

        if role == "gdp_industry_summary":
            for row_index, row in enumerate(rows[2:], start=2):
                if not row or not row[0]:
                    continue
                industry_candidates.append(
                    {
                        "candidate_id": f"{source_id}-T{table_index}-R{row_index}",
                        "source_id": source_id,
                        "table_index": table_index,
                        "row_index": row_index,
                        "subject_raw": row[0],
                        "value_cells_raw": row[1:],
                        "quality_state": "candidate",
                        "evidence_ref": f"sample://{source_id}/table/{table_index}/row/{row_index}",
                        "data_classification": "restricted_local",
                    }
                )

    props = document.core_properties
    return (
        {
            "paragraph_count": len(paragraphs),
            "table_count": len(tables),
            "table_role_counts": dict(role_counts),
            "metadata": {
                "title": props.title,
                "author": props.author,
                "created": props.created.isoformat() if props.created else None,
                "modified": props.modified.isoformat() if props.modified else None,
            },
        },
        paragraphs,
        tables,
        indicator_candidates,
        industry_candidates,
    )


def main() -> None:
    if len(sys.argv) not in (3, 4):
        raise SystemExit("usage: extract_solution_samples.py ORIGINALS_DIR RUN_DIR [PREVIOUS_RUN_ID]")

    originals_dir = Path(sys.argv[1]).resolve()
    run_dir = Path(sys.argv[2]).resolve()
    previous_run_id = sys.argv[3] if len(sys.argv) == 4 else None
    run_dir.mkdir(parents=True, exist_ok=False)

    source_records = []
    pdf_pages = []
    docx_paragraphs = []
    docx_tables = []
    indicator_candidates = []
    industry_candidates = []

    started_at = datetime.now(timezone.utc)
    for path in sorted(item for item in originals_dir.iterdir() if item.is_file()):
        source_id = path.stem
        record = {
            "source_id": source_id,
            "file_name": path.name,
            "media_type": "application/pdf" if path.suffix.lower() == ".pdf" else "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
            "bytes": path.stat().st_size,
            "sha256": sha256(path),
            "expected_indicator_count": expected_indicator_count(path),
            "data_classification": "restricted_local",
        }

        if path.suffix.lower() == ".pdf":
            profile, pages = inspect_pdf(path, source_id)
            record["profile"] = profile
            pdf_pages.extend(pages)
        elif path.suffix.lower() == ".docx":
            profile, paragraphs, tables, indicators, industries = inspect_docx(path, source_id)
            profile["observed_indicator_count"] = len(indicators)
            record["observed_indicator_count"] = len(indicators)
            record["profile"] = profile
            docx_paragraphs.extend(paragraphs)
            docx_tables.extend(tables)
            indicator_candidates.extend(indicators)
            industry_candidates.extend(industries)
        else:
            continue
        source_records.append(record)

    metrics = {
        "source_count": len(source_records),
        "pdf_page_count": len(pdf_pages),
        "docx_paragraph_count": len(docx_paragraphs),
        "docx_table_count": len(docx_tables),
        "indicator_candidate_count": len(indicator_candidates),
        "industry_candidate_count": len(industry_candidates),
        "native_pdf_page_count": sum(page["text_status"] == "native_text" for page in pdf_pages),
        "outlined_or_image_pdf_page_count": sum(page["text_status"] == "outlined_or_image" for page in pdf_pages),
    }
    finished_at = datetime.now(timezone.utc)
    run = {
        "run_id": run_dir.name,
        "extractor": "extract_solution_samples",
        "extractor_version": EXTRACTOR_VERSION,
        "previous_run_id": previous_run_id,
        "started_at": started_at.isoformat(),
        "finished_at": finished_at.isoformat(),
        "source_manifest_hash": hashlib.sha256(
            "".join(record["sha256"] for record in source_records).encode("ascii")
        ).hexdigest(),
        "decisions": [
            "原始材料和完整输出保持 restricted_local",
            "PDF 先记录页面文本可提取性；轮廓字页面进入后续 OCR/Layout Profile",
            "DOCX 保留完整段落和表格，并只生成 candidate，不直接形成 verified fact",
            "表格角色按语义和行结构识别，不依赖固定 table index",
        ],
        "change_reason": (
            "v0.1.0 only inferred expected indicator counts from file names; "
            "v0.1.1 records the indicator row count observed from DOCX content separately"
            if previous_run_id
            else "initial extraction"
        ),
        "limitations": [
            "本轮未对轮廓字 PDF 执行 OCR",
            "DOCX 多级合并表头保留为原始单元格网格，尚未完全语义展开",
            "贡献公式仍为 draft，候选数据未进入权威事实库",
        ],
    }

    write_jsonl(run_dir / "source-manifest.jsonl", source_records)
    write_jsonl(run_dir / "pdf-pages.jsonl", pdf_pages)
    write_jsonl(run_dir / "docx-paragraphs.jsonl", docx_paragraphs)
    write_jsonl(run_dir / "docx-tables.jsonl", docx_tables)
    write_jsonl(run_dir / "indicator-candidates.jsonl", indicator_candidates)
    write_jsonl(run_dir / "industry-performance-candidates.jsonl", industry_candidates)
    write_json(run_dir / "metrics.json", metrics)
    write_json(run_dir / "run.json", run)
    (run_dir / "decisions.md").write_text(
        "# 处理决策\n\n"
        + "\n".join(f"- {decision}" for decision in run["decisions"])
        + "\n\n# 已知限制\n\n"
        + "\n".join(f"- {limitation}" for limitation in run["limitations"])
        + "\n",
        encoding="utf-8",
    )
    print(json.dumps({"run_dir": str(run_dir), "metrics": metrics}, ensure_ascii=False, indent=2))


if __name__ == "__main__":
    main()
