"""Batch 0: local, read-only inventory + SQLite online backup and restore drill.

The output is a PRIVATE backup, never a deployment package. No service calls.
"""
import argparse
from contextlib import closing
from hashlib import sha256
import json
import os
from pathlib import Path
import re
import sqlite3

import yaml


def digest(data):
    return sha256(data).hexdigest()


def hash_record(row):
    return digest(json.dumps(row, ensure_ascii=False, sort_keys=True,
                             default=str, separators=(",", ":")).encode())


def read_db(path):
    return closing(sqlite3.connect(path.resolve().as_uri() + "?mode=ro", uri=True))


def backup(src, dest):
    with read_db(src) as source, closing(sqlite3.connect(dest)) as output:
        source.backup(output)
        if output.execute("PRAGMA integrity_check").fetchall() != [("ok",)]:
            raise ValueError(f"SQLite integrity check failed: {dest.name}")


def inspect_db(path):
    tables, records = {}, []
    with read_db(path) as db:
        names = db.execute("SELECT name FROM sqlite_master WHERE type='table' ORDER BY name").fetchall()
        for name, in names:
            quoted = '"' + name.replace('"', '""') + '"'
            tables[name] = db.execute(f"SELECT count(*) FROM {quoted}").fetchone()[0]
            if not re.search(r"journey|schedule|outbox|subscription|timer|draft|^op_|^scene_view$|"
                             r"^scene_view_action_request$|^logic_def$|ontology_(function|logic|publish)|"
                             r"model_pack|snapshot|^action_def$|^operational_spec_def$", name):
                continue
            info = db.execute(f"PRAGMA table_info({quoted})").fetchall()
            keys = [r[1] for r in sorted(info, key=lambda r: r[5]) if r[5]]
            if not keys:
                keys = [r[1] for r in info]
            for row in db.execute(f"SELECT * FROM {quoted}"):
                item = dict(zip([r[1] for r in info], row))
                # Composite primary key and content fingerprint. No raw cases in the manifest.
                record = dict(table=name, source=hash_record([name, [item[k] for k in keys]]),
                              sha256=hash_record(row))
                for k in ("revision", "version", "base_digest", "status"):
                    if k in item:
                        record[k] = item[k]
                if name == "ontology_design_draft":
                    data = json.loads(item["definitions"])
                    definitions = data.get("Journeys") or data.get("journeys") or []
                    record["journeys"] = [dict(id=j.get("ID", j.get("id")), sha256=hash_record(j))
                                          for j in definitions]
                records.append(record)
        checksum = sha256()
        for line in db.iterdump():
            checksum.update(line.encode())
            checksum.update(b"\n")
    records.sort(key=lambda r: (r["table"], r["source"]))
    return dict(tables=tables, records=records, sql_sha256=checksum.hexdigest())


def describe_model(doc, folder, source):
    if not isinstance(doc, dict):
        return {}
    info = {}
    for key in ("version", "domain", "journeys_file"):
        if key in doc:
            info[key] = doc[key]
    if doc.get("journeys_file"):
        target = (source.parent / doc["journeys_file"]).resolve()
        if not target.is_relative_to(folder) or not target.is_file():
            raise ValueError(f"Missing or external journeys_file in {source.name}")
    if doc.get("kind") == "JourneyCatalog":
        doc = doc["spec"]
        info["candidates"] = [v["id"] for v in doc.get("candidates", [])]
    for key in ("journeys", "logic", "actions"):
        items = doc.get(key)
        if not isinstance(items, list):
            continue
        entries = []
        for entry in items:
            if not isinstance(entry, dict):
                continue
            row = dict(id=entry.get("id"), sha256=hash_record(entry))
            if key == "journeys":
                row["tracked"] = entry.get("tracked_object_type") or entry.get("bound_object_type")
                row["stages"] = {s["id"]: s.get("action_refs", []) for s in entry.get("stages", [])}
                row["allowed"] = (entry.get("action_contract") or {}).get("allowed_action_refs", [])
                row["waiting"] = [s["id"] for s in entry.get("stages", []) if s.get("wait_for")]
            elif key == "logic":
                row["governs"] = entry.get("governs", [])
            else:
                row["rules"] = [r["logic_id"] for r in entry.get("applied_logics", [])]
                row["skill"] = (entry.get("skill_ref") or {}).get("skill_id")
            entries.append(row)
        info[key] = entries
    return info


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--db", type=Path, required=True)
    parser.add_argument("--out", type=Path, required=True)
    parser.add_argument("--model", type=Path, required=True, action="append")
    args = parser.parse_args()
    os.umask(0o077)
    root = args.out.resolve()
    root.mkdir(mode=0o700, exist_ok=False)
    snap, drill = root / "backup", root / "restore"
    snap.mkdir()
    drill.mkdir()
    backup(args.db, snap / "ledger.sqlite")
    backup(snap / "ledger.sqlite", drill / "ledger.sqlite")
    original = inspect_db(snap / "ledger.sqlite")
    if original != inspect_db(drill / "ledger.sqlite"):
        raise ValueError("SQLite restoration mismatch")
    assets, links = [], []
    for index, loc in enumerate(args.model):
        loc = loc.resolve(strict=True)
        folder = loc if loc.is_dir() else loc.parent
        if root.is_relative_to(loc):
            raise ValueError("Output directory must be outside model roots")
        paths = sorted(loc.rglob("*")) if loc.is_dir() else [loc]
        for path in paths:
            if path.is_symlink():
                links.append(str(Path(str(index)) / path.relative_to(folder)))
                continue
            if not path.is_file() or path.suffix.lower() not in (".yaml", ".yml", ".json"):
                continue
            relative = Path(str(index)) / path.relative_to(folder)
            data = path.read_bytes()
            dest = snap / relative
            dest.parent.mkdir(parents=True, exist_ok=True)
            dest.write_bytes(data)
            copy = drill / relative
            copy.parent.mkdir(parents=True, exist_ok=True)
            copy.write_bytes(dest.read_bytes())
            if data != copy.read_bytes():
                raise ValueError(f"Model restoration mismatch: {relative}")
            entry = dict(path=str(relative), sha256=digest(data))
            try:
                docs = list(yaml.safe_load_all(data)) if path.suffix != ".json" else [json.loads(data)]
                entry["definitions"] = [describe_model(doc, folder, path) for doc in docs]
            except (yaml.YAMLError, ValueError, KeyError, AttributeError, TypeError) as exc:
                entry["blocked"] = type(exc).__name__
            assets.append(entry)
    if not assets:
        raise ValueError("No model declarations")
    routes = {}
    directory = Path(__file__).resolve().parents[1] / "platform" / "transport"
    for file in sorted(directory.glob("*.go")):
        if file.name.endswith("_test.go"):
            continue
        refs = [n for n, line in enumerate(file.read_text().splitlines(), 1)
                if re.search(r'(?i)journey|/api/operational/|/api/cognitive/(graph-reasoning|scene-views|ontology-design)', line)]
        if refs:
            routes[file.name] = dict(lines=refs, sha256=digest(file.read_bytes()))
    blocked = [a["path"] for a in assets if "blocked" in a]
    report = dict(format=1, database=original, roots=[p.name for p in args.model], assets=assets,
                  transport=routes, excluded_links=links, blocked=blocked, restored=True)
    (root / "inventory.json").write_text(json.dumps(report, ensure_ascii=False, sort_keys=True, indent=2))
    print(f"restored and compared {len(original['tables'])} tables, {len(original['records'])} indexed rows, "
          f"{len(assets)} files, {len(links)} links excluded, {len(blocked)} blocked, digest {hash_record(report)}")
    if blocked:
        raise SystemExit("Blocked sources: " + ", ".join(blocked))


if __name__ == "__main__":
    main()
