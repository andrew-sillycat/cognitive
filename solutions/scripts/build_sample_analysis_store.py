#!/usr/bin/env python3
from __future__ import annotations

import csv
import json
import re
import os
import sys
from pathlib import Path
from typing import Any, Iterable

import psycopg
from psycopg.conninfo import conninfo_to_dict


INDUSTRY_SHARE_RE = re.compile(r"[（(]占\s*([^）)]+)[）)]")
BUILDER_VERSION = "0.2.0"
SCHEMA_VERSION = "0.1.0"

EXPORTS = {
    "latest-indicator-candidates.csv": (
        """
        SELECT sequence, industry_name, industry_share_raw, indicator_name_raw,
               quality_state, evidence_ref
        FROM latest_indicator_candidate
        ORDER BY sequence
        """,
        (
            "sequence",
            "industry_name",
            "industry_share_raw",
            "indicator_name_raw",
            "quality_state",
            "evidence_ref",
        ),
    ),
    "latest-indicator-values-long.csv": (
        """
        SELECT c.sequence, c.industry_name, c.indicator_name_raw,
               v.cell_index, v.raw_value, c.evidence_ref
        FROM latest_indicator_candidate c
        JOIN latest_indicator_value_cell v USING (run_id, candidate_id)
        ORDER BY c.sequence, v.cell_index
        """,
        (
            "sequence",
            "industry_name",
            "indicator_name_raw",
            "cell_index",
            "raw_value",
            "evidence_ref",
        ),
    ),
    "latest-industry-candidates.csv": (
        """
        SELECT subject_name, share_raw, table_index, row_index,
               quality_state, evidence_ref
        FROM latest_industry_candidate
        ORDER BY table_index, row_index
        """,
        (
            "subject_name",
            "share_raw",
            "table_index",
            "row_index",
            "quality_state",
            "evidence_ref",
        ),
    ),
}


def read_jsonl(path: Path) -> Iterable[dict[str, Any]]:
    with path.open(encoding="utf-8") as handle:
        for line_number, line in enumerate(handle, start=1):
            if not line.strip():
                continue
            try:
                yield json.loads(line)
            except json.JSONDecodeError as exc:
                raise ValueError(f"{path}:{line_number}: {exc}") from exc


def normalized_industry(raw: str) -> tuple[str, str | None]:
    match = INDUSTRY_SHARE_RE.search(raw)
    share = match.group(1).strip() if match else None
    name = INDUSTRY_SHARE_RE.sub("", raw).replace("\n", "").replace(" ", "").strip()
    return name, share


def create_schema(connection: psycopg.Connection) -> None:
    connection.execute(
        """
        CREATE TABLE metadata (
          key TEXT PRIMARY KEY,
          value TEXT NOT NULL
        );

        CREATE TABLE extraction_run (
          run_id TEXT PRIMARY KEY,
          extractor TEXT NOT NULL,
          extractor_version TEXT NOT NULL,
          previous_run_id TEXT,
          started_at TEXT NOT NULL,
          finished_at TEXT NOT NULL,
          change_reason TEXT NOT NULL,
          run_json TEXT NOT NULL
        );

        CREATE TABLE source (
          run_id TEXT NOT NULL,
          source_id TEXT NOT NULL,
          file_name TEXT NOT NULL,
          media_type TEXT NOT NULL,
          bytes BIGINT NOT NULL,
          sha256 TEXT NOT NULL,
          expected_indicator_count INTEGER,
          observed_indicator_count INTEGER,
          profile_json TEXT NOT NULL,
          data_classification TEXT NOT NULL,
          PRIMARY KEY (run_id, source_id),
          FOREIGN KEY (run_id) REFERENCES extraction_run(run_id)
        );

        CREATE TABLE pdf_page (
          run_id TEXT NOT NULL,
          source_id TEXT NOT NULL,
          page INTEGER NOT NULL,
          width_pt DOUBLE PRECISION NOT NULL,
          height_pt DOUBLE PRECISION NOT NULL,
          rotation INTEGER NOT NULL,
          orientation TEXT NOT NULL,
          text_status TEXT NOT NULL,
          text TEXT NOT NULL,
          evidence_ref TEXT NOT NULL,
          PRIMARY KEY (run_id, source_id, page),
          FOREIGN KEY (run_id, source_id) REFERENCES source(run_id, source_id)
        );

        CREATE TABLE docx_paragraph (
          run_id TEXT NOT NULL,
          source_id TEXT NOT NULL,
          paragraph_index INTEGER NOT NULL,
          style TEXT,
          text TEXT NOT NULL,
          evidence_ref TEXT NOT NULL,
          PRIMARY KEY (run_id, source_id, paragraph_index),
          FOREIGN KEY (run_id, source_id) REFERENCES source(run_id, source_id)
        );

        CREATE TABLE docx_table (
          run_id TEXT NOT NULL,
          source_id TEXT NOT NULL,
          table_index INTEGER NOT NULL,
          role TEXT NOT NULL,
          row_count INTEGER NOT NULL,
          column_count INTEGER NOT NULL,
          rows_json TEXT NOT NULL,
          evidence_ref TEXT NOT NULL,
          PRIMARY KEY (run_id, source_id, table_index),
          FOREIGN KEY (run_id, source_id) REFERENCES source(run_id, source_id)
        );

        CREATE TABLE indicator_candidate (
          run_id TEXT NOT NULL,
          candidate_id TEXT NOT NULL,
          source_id TEXT NOT NULL,
          table_index INTEGER NOT NULL,
          row_index INTEGER NOT NULL,
          sequence INTEGER NOT NULL,
          industry_raw TEXT NOT NULL,
          industry_name TEXT NOT NULL,
          industry_share_raw TEXT,
          indicator_name_raw TEXT NOT NULL,
          quality_state TEXT NOT NULL,
          evidence_ref TEXT NOT NULL,
          PRIMARY KEY (run_id, candidate_id),
          FOREIGN KEY (run_id, source_id) REFERENCES source(run_id, source_id)
        );

        CREATE TABLE indicator_candidate_cell (
          run_id TEXT NOT NULL,
          candidate_id TEXT NOT NULL,
          cell_index INTEGER NOT NULL,
          raw_value TEXT NOT NULL,
          PRIMARY KEY (run_id, candidate_id, cell_index),
          FOREIGN KEY (run_id, candidate_id) REFERENCES indicator_candidate(run_id, candidate_id)
        );

        CREATE TABLE industry_candidate (
          run_id TEXT NOT NULL,
          candidate_id TEXT NOT NULL,
          source_id TEXT NOT NULL,
          table_index INTEGER NOT NULL,
          row_index INTEGER NOT NULL,
          subject_raw TEXT NOT NULL,
          subject_name TEXT NOT NULL,
          share_raw TEXT,
          quality_state TEXT NOT NULL,
          evidence_ref TEXT NOT NULL,
          PRIMARY KEY (run_id, candidate_id),
          FOREIGN KEY (run_id, source_id) REFERENCES source(run_id, source_id)
        );

        CREATE TABLE industry_candidate_cell (
          run_id TEXT NOT NULL,
          candidate_id TEXT NOT NULL,
          cell_index INTEGER NOT NULL,
          raw_value TEXT NOT NULL,
          PRIMARY KEY (run_id, candidate_id, cell_index),
          FOREIGN KEY (run_id, candidate_id) REFERENCES industry_candidate(run_id, candidate_id)
        );

        CREATE INDEX idx_pdf_page_text_status ON pdf_page(run_id, text_status);
        CREATE INDEX idx_indicator_industry ON indicator_candidate(run_id, industry_name, sequence);
        CREATE INDEX idx_indicator_name ON indicator_candidate(run_id, indicator_name_raw);
        CREATE INDEX idx_industry_subject ON industry_candidate(run_id, subject_name);

        CREATE VIEW latest_run AS
        SELECT * FROM extraction_run ORDER BY finished_at DESC LIMIT 1;

        CREATE VIEW latest_indicator_candidate AS
        SELECT c.*
        FROM indicator_candidate c
        JOIN latest_run r ON r.run_id = c.run_id;

        CREATE VIEW latest_indicator_value_cell AS
        SELECT v.*
        FROM indicator_candidate_cell v
        JOIN latest_run r ON r.run_id = v.run_id;

        CREATE VIEW latest_industry_candidate AS
        SELECT c.*
        FROM industry_candidate c
        JOIN latest_run r ON r.run_id = c.run_id;
        """
    )


def load_run(connection: psycopg.Connection, run_dir: Path) -> None:
    run = json.loads((run_dir / "run.json").read_text(encoding="utf-8"))
    run_id = run["run_id"]
    connection.execute(
        "INSERT INTO extraction_run VALUES (%s, %s, %s, %s, %s, %s, %s, %s)",
        (
            run_id,
            run["extractor"],
            run["extractor_version"],
            run.get("previous_run_id"),
            run["started_at"],
            run["finished_at"],
            run.get("change_reason", "initial extraction"),
            json.dumps(run, ensure_ascii=False),
        ),
    )

    for source in read_jsonl(run_dir / "source-manifest.jsonl"):
        connection.execute(
            "INSERT INTO source VALUES (%s, %s, %s, %s, %s, %s, %s, %s, %s, %s)",
            (
                run_id,
                source["source_id"],
                source["file_name"],
                source["media_type"],
                source["bytes"],
                source["sha256"],
                source.get("expected_indicator_count"),
                source.get("observed_indicator_count"),
                json.dumps(source["profile"], ensure_ascii=False),
                source["data_classification"],
            ),
        )

    for page in read_jsonl(run_dir / "pdf-pages.jsonl"):
        connection.execute(
            "INSERT INTO pdf_page VALUES (%s, %s, %s, %s, %s, %s, %s, %s, %s, %s)",
            (
                run_id,
                page["source_id"],
                page["page"],
                page["width_pt"],
                page["height_pt"],
                page["rotation"],
                page["orientation"],
                page["text_status"],
                page["text"],
                page["evidence_ref"],
            ),
        )

    for paragraph in read_jsonl(run_dir / "docx-paragraphs.jsonl"):
        connection.execute(
            "INSERT INTO docx_paragraph VALUES (%s, %s, %s, %s, %s, %s)",
            (
                run_id,
                paragraph["source_id"],
                paragraph["paragraph_index"],
                paragraph["style"],
                paragraph["text"],
                paragraph["evidence_ref"],
            ),
        )

    for table in read_jsonl(run_dir / "docx-tables.jsonl"):
        connection.execute(
            "INSERT INTO docx_table VALUES (%s, %s, %s, %s, %s, %s, %s, %s)",
            (
                run_id,
                table["source_id"],
                table["table_index"],
                table["role"],
                table["row_count"],
                table["column_count"],
                json.dumps(table["rows"], ensure_ascii=False),
                table["evidence_ref"],
            ),
        )

    for candidate in read_jsonl(run_dir / "indicator-candidates.jsonl"):
        industry_name, share = normalized_industry(candidate["industry_raw"])
        connection.execute(
            "INSERT INTO indicator_candidate VALUES (%s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s)",
            (
                run_id,
                candidate["candidate_id"],
                candidate["source_id"],
                candidate["table_index"],
                candidate["row_index"],
                candidate["sequence"],
                candidate["industry_raw"],
                industry_name,
                share,
                candidate["indicator_name_raw"],
                candidate["quality_state"],
                candidate["evidence_ref"],
            ),
        )
        connection.cursor().executemany(
            "INSERT INTO indicator_candidate_cell VALUES (%s, %s, %s, %s)",
            [
                (run_id, candidate["candidate_id"], index, value)
                for index, value in enumerate(candidate["value_cells_raw"], start=1)
            ],
        )

    for candidate in read_jsonl(run_dir / "industry-performance-candidates.jsonl"):
        subject_name, share = normalized_industry(candidate["subject_raw"])
        connection.execute(
            "INSERT INTO industry_candidate VALUES (%s, %s, %s, %s, %s, %s, %s, %s, %s, %s)",
            (
                run_id,
                candidate["candidate_id"],
                candidate["source_id"],
                candidate["table_index"],
                candidate["row_index"],
                candidate["subject_raw"],
                subject_name,
                share,
                candidate["quality_state"],
                candidate["evidence_ref"],
            ),
        )
        connection.cursor().executemany(
            "INSERT INTO industry_candidate_cell VALUES (%s, %s, %s, %s)",
            [
                (run_id, candidate["candidate_id"], index, value)
                for index, value in enumerate(candidate["value_cells_raw"], start=1)
            ],
        )


def export_latest_csv(connection: psycopg.Connection, output_dir: Path) -> dict[str, int]:
    counts = {}
    for file_name, (query, headers) in EXPORTS.items():
        rows = connection.execute(query).fetchall()
        with (output_dir / file_name).open("w", encoding="utf-8", newline="") as handle:
            writer = csv.writer(handle)
            writer.writerow(headers)
            writer.writerows(rows)
        counts[file_name] = len(rows)
    return counts


def isolated_database() -> psycopg.Connection:
    # Restricted inputs may only be processed in the temporary local service.
    dsn = os.environ.get("COGNITIVE_FIXTURE_DB_URL")
    if os.getenv("COGNITIVE_PREVIEW_CHILD") != "1" or not dsn:
        raise SystemExit("start this builder with core/scripts/testdata/withsupabase")
    params = conninfo_to_dict(dsn)
    if (params.get("host") != "127.0.0.1" or not params.get("port", "").isdigit()
            or params.keys() - {"dbname", "host", "port", "user", "password", "sslmode"}):
        raise SystemExit("expected a private loopback Supabase service")
    conn = psycopg.connect(**params, hostaddr="127.0.0.1", connect_timeout=5)
    try:
        if not conn.execute("""
            SELECT current_setting('cognitive.fixture', true) = 'isolated'
               AND EXISTS (SELECT FROM pg_roles WHERE rolname = 'supabase_admin')
               AND to_regnamespace('auth') IS NOT NULL
               AND to_regnamespace('storage') IS NOT NULL
        """).fetchone()[0]:
            raise SystemExit("expected a disposable Supabase service")
        conn.execute("CREATE SCHEMA futian_analysis")
        conn.execute("SET LOCAL search_path = futian_analysis")
        return conn
    except BaseException:
        conn.close()
        raise


def main() -> None:
    if len(sys.argv) != 3:
        raise SystemExit("usage: build_sample_analysis_store.py RUNS_DIR NEW_EXPORT_DIR")
    runs_dir = Path(sys.argv[1]).resolve(strict=True)
    output = Path(sys.argv[2]).absolute()
    with isolated_database() as connection:
        output.mkdir(mode=0o700, exist_ok=False)
        create_schema(connection)
        connection.cursor().executemany(
            "INSERT INTO metadata VALUES (%s, %s)",
            [
                ("builder_version", BUILDER_VERSION),
                ("data_classification", "restricted_local"),
                ("distributable", "false"),
                ("schema_version", SCHEMA_VERSION),
            ],
        )
        for run_dir in sorted(path for path in runs_dir.iterdir() if path.is_dir()):
            load_run(connection, run_dir)
        metadata = dict(connection.execute("SELECT key, value FROM metadata").fetchall())
        verified_keys = connection.execute("""
            SELECT count(*) FROM pg_constraint
            WHERE contype = 'f' AND connamespace = current_schema()::regnamespace AND convalidated
        """).fetchone()[0]

        counts = {}
        for table in (
            "extraction_run",
            "source",
            "pdf_page",
            "docx_paragraph",
            "docx_table",
            "indicator_candidate",
            "indicator_candidate_cell",
            "industry_candidate",
            "industry_candidate_cell",
            "latest_indicator_candidate",
            "latest_indicator_value_cell",
            "latest_industry_candidate",
        ):
            counts[table] = connection.execute(f"SELECT COUNT(*) FROM {table}").fetchone()[0]
        exports = export_latest_csv(connection, output)
    print(json.dumps({
        "backend": "supabase", "verified_keys": verified_keys,
        "metadata": metadata, "counts": counts, "exports": exports,
    }))


if __name__ == "__main__":
    main()
