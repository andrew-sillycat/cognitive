#!/usr/bin/env python3
"""Strict provenance registration + verification for old_argue/ records.

This helper never moves files. The move is done with ``git mv`` first, then this
helper *registers* provenance (reading the authoritative source bytes from git
at an explicit commit) and *verifies* every recorded entry independently.

Provenance contract (register):

  * every record binds a real ``source_commit`` (a full commit SHA). If omitted,
    ``HEAD`` is resolved to its full SHA; an empty commit is never recorded.
  * the authoritative source bytes are always ``git show <commit>:<origpath>``.
    If the file is still present in the worktree, its bytes must match the git
    source exactly, otherwise the uncommitted difference is rejected with a
    clear message (commit first, or pass an explicit source commit).
  * the archive file must already exist at ``archivepath``. For ``full`` scope
    its bytes must equal the source; for ``snippet`` they must equal the ordered
    slice of the source selected by ``sections``.
  * ``source_sha256`` always records the whole source file; ``archive_sha256``
    records the actual archived bytes. These are never conflated.

Verification (``verify``) re-derives every invariant independently of the
registration path, so a tampered archive or edited hash fails even if the two
were changed together.

Security invariants:

  * component-wise symlink / ``..`` / absolute-path rejection on every path;
  * archive paths must live under ``old_argue/``;
  * the manifest is a fixed real (non-symlink) file; writes are atomic and never
    overwrite an unknown file, and validate the object being written.
"""

from __future__ import annotations

import argparse
import hashlib
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[1]
MANIFEST_PATH = ROOT / "old_argue" / "archive-manifest.json"

SCHEMA_VERSION = 1
REASONS = ("retired", "archived", "superseded")
SCOPES = ("full", "snippet")

_HEX = set("0123456789abcdefABCDEF")


class ArchiveConflictError(Exception):
    """A re-registration disagrees with an existing record."""


def sha256_hex(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def is_git_sha(s: str) -> bool:
    return isinstance(s, str) and 7 <= len(s) <= 40 and all(c in _HEX for c in s)


def is_sha256(s: str) -> bool:
    return isinstance(s, str) and len(s) == 64 and all(c in _HEX for c in s)


# --- git backend --------------------------------------------------------------

def _git(root: Path, *args: str) -> subprocess.CompletedProcess:
    return subprocess.run(
        ["git", "-C", str(root), "-c", "core.hooksPath=/dev/null", *args],
        stdout=subprocess.PIPE, stderr=subprocess.DEVNULL,
    )


def git_show(root: Path, commit: str, rel: str) -> bytes | None:
    proc = _git(root, "show", f"{commit}:{rel}")
    if proc.returncode != 0:
        return None
    return proc.stdout


def git_full_sha(root: Path, rev: str) -> str | None:
    proc = _git(root, "rev-parse", f"{rev}^{{commit}}")
    if proc.returncode != 0:
        return None
    return proc.stdout.decode("ascii").strip()


def git_head(root: Path) -> str | None:
    return git_full_sha(root, "HEAD")


# --- path safety --------------------------------------------------------------

def validate_relpath(rel: str) -> str:
    if not rel or rel in (".", "./"):
        raise ValueError(f"empty relative path: {rel!r}")
    if rel.startswith(("/", "\\")) or (len(rel) > 1 and rel[1] == ":"):
        raise ValueError(f"absolute path not allowed: {rel!r}")
    parts = Path(rel).parts
    if ".." in parts or any(p in ("", ".") for p in parts):
        raise ValueError(f"path traversal not allowed: {rel!r}")
    return rel


def safe_resolve(root: Path, rel: str) -> Path:
    """Resolve ``rel`` against ``root`` rejecting symlinks at every component.

    The final component may or may not exist (a source path can be absent after
    a move); a symlink or traversal anywhere in the chain is rejected, and the
    result must stay inside ``root``."""
    validate_relpath(rel)
    root = root.resolve()
    current = root
    parts = Path(rel).parts
    for i, part in enumerate(parts):
        current = current / part
        if current.is_symlink():
            raise ValueError(f"symlink in path component: {part!r}")
        if i < len(parts) - 1:
            if not current.is_dir():
                raise ValueError(f"path component does not exist: {part!r}")
    if current.exists():
        resolved = current.resolve()
    else:
        resolved = current.parent.resolve() / current.name
    if root not in resolved.parents and resolved != root:
        raise ValueError(f"path escapes repo root: {rel!r}")
    return resolved


def _assert_no_symlink(root: Path, rel: str) -> None:
    """Reject a symlink anywhere in ``rel``, tolerating missing components so a
    source path that was moved away still has its (remaining) parents checked."""
    validate_relpath(rel)
    current = root
    for part in Path(rel).parts:
        current = current / part
        if current.is_symlink():
            raise ValueError(f"symlink in path component: {part!r}")
        if not current.exists():
            return  # remaining components are absent; nothing further to check


def _archive_path(root: Path, archivepath: str) -> Path:
    validate_relpath(archivepath)
    if not (archivepath == "old_argue" or archivepath.startswith("old_argue/")):
        raise ValueError(f"archive path must be under old_argue/: {archivepath!r}")
    return safe_resolve(root, archivepath)


# --- manifest ----------------------------------------------------------------

def _assert_manifest_safe(path: Path) -> None:
    anchor = path.parent.parent
    if not anchor.is_dir():
        raise ValueError(f"manifest anchor directory does not exist: {anchor}")
    rel = path.relative_to(anchor)
    current = anchor
    for i, part in enumerate(rel.parts):
        current = current / part
        if current.is_symlink():
            raise ValueError(f"manifest path must not contain symlinks: {rel}")
        if i < len(rel.parts) - 1 and not current.is_dir():
            raise ValueError(f"manifest parent does not exist: {rel}")


def _validate_entry_structure(entry: dict) -> list[str]:
    """Validate the full structure/types of one entry. Returns problem strings."""
    problems: list[str] = []
    required = {
        "origpath": str, "archivepath": str, "reason": str, "scope": str,
        "entry": str, "source_commit": str, "source_sha256": str,
        "archive_sha256": str, "sections": list,
    }
    for key, typ in required.items():
        if key not in entry:
            problems.append(f"missing field: {key}")
        elif not isinstance(entry[key], typ):
            problems.append(f"field {key} has wrong type")
    if "reason" in entry and entry.get("reason") not in REASONS:
        problems.append(f"unknown reason: {entry.get('reason')!r}")
    if "scope" in entry and entry.get("scope") not in SCOPES:
        problems.append(f"unknown scope: {entry.get('scope')!r}")
    if "source_commit" in entry and not is_git_sha(entry.get("source_commit")):
        problems.append(f"invalid source_commit: {entry.get('source_commit')!r}")
    if "source_sha256" in entry and not is_sha256(entry.get("source_sha256")):
        problems.append("invalid source_sha256 (must be 64 hex)")
    if "archive_sha256" in entry and not is_sha256(entry.get("archive_sha256")):
        problems.append("invalid archive_sha256 (must be 64 hex)")
    if "sections" in entry:
        for i, sec in enumerate(entry["sections"]):
            if not isinstance(sec, dict):
                problems.append(f"sections[{i}] not an object")
                continue
            for key in ("start", "end"):
                if key not in sec or not isinstance(sec.get(key), int):
                    problems.append(f"sections[{i}].{key} missing or not int")
            if "symbol" in sec and not isinstance(sec.get("symbol"), str):
                problems.append(f"sections[{i}].symbol not str")
            if isinstance(sec.get("start"), int) and isinstance(sec.get("end"), int):
                if not (1 <= sec["start"] <= sec["end"]):
                    problems.append(f"sections[{i}] has invalid range {sec['start']}..{sec['end']}")
    if entry.get("scope") == "full" and entry.get("sections"):
        problems.append("full scope must have empty sections")
    if entry.get("scope") == "snippet" and not entry.get("sections"):
        problems.append("snippet scope requires sections")
    return problems


def load_manifest(path: Path = MANIFEST_PATH) -> dict:
    _assert_manifest_safe(path)
    if not path.is_file():
        raise ValueError(f"manifest not found: {path}")
    try:
        data = json.loads(path.read_text(encoding="utf-8"))
    except json.JSONDecodeError as e:
        raise ValueError(f"manifest is not valid JSON: {e}")
    if data.get("schema_version") != SCHEMA_VERSION:
        raise ValueError(f"unsupported manifest schema_version: {data.get('schema_version')!r}")
    if not is_git_sha(data.get("origin_head")):
        raise ValueError("manifest missing/invalid origin_head")
    if not isinstance(data.get("entries"), list):
        raise ValueError("manifest entries must be a list")
    return data


def save_manifest(manifest: dict, path: Path = MANIFEST_PATH) -> None:
    """Validate both the on-disk file and the new object, then write atomically.

    The object being written is validated (schema + every entry structure), so
    an invalid schema/entry is refused and the old file bytes are left intact.
    An existing manifest with an unknown schema/invalid JSON is refused and left
    unchanged; only a *missing* manifest may be initialised."""
    _assert_manifest_safe(path)
    if not path.is_file():
        raise ValueError(f"manifest does not exist; refusing to create it: {path}")
    # Validate the on-disk copy too: it must already be a valid manifest before
    # we replace it (never clobber a file that is not a valid manifest).
    load_manifest(path)
    # Validate the object we are about to write, not just the on-disk copy.
    if manifest.get("schema_version") != SCHEMA_VERSION:
        raise ValueError(f"refusing to write unsupported schema_version: {manifest.get('schema_version')!r}")
    if not is_git_sha(manifest.get("origin_head")):
        raise ValueError("refusing to write manifest with invalid origin_head")
    if not isinstance(manifest.get("entries"), list):
        raise ValueError("refusing to write manifest with non-list entries")
    for i, entry in enumerate(manifest["entries"]):
        problems = _validate_entry_structure(entry)
        if problems:
            raise ValueError(f"refusing to write invalid entry [{i}]: {'; '.join(problems)}")

    body = json.dumps(manifest, ensure_ascii=False, indent=2) + "\n"
    fd, tmp = tempfile.mkstemp(dir=str(path.parent), prefix=".manifest-", suffix=".tmp")
    try:
        with os.fdopen(fd, "w", encoding="utf-8") as f:
            f.write(body)
            f.flush()
            os.fsync(f.fileno())
        os.replace(tmp, path)
    except BaseException:
        try:
            os.unlink(tmp)
        except OSError:
            pass
        raise


# --- slicing ------------------------------------------------------------------

def _slice_bytes(source: bytes, sections: list[dict]) -> bytes:
    lines = source.splitlines(keepends=True)
    out = bytearray()
    for sec in sections:
        start = sec["start"]
        end = sec["end"]
        if not (1 <= start <= end <= len(lines)):
            raise ValueError(f"section range out of bounds: {start}..{end}")
        for i in range(start - 1, end):
            out.extend(lines[i])
    return bytes(out)


def _normalize_sections(scope: str, sections: list[dict] | None) -> list[dict]:
    sections = sections or []
    norm = []
    for sec in sections:
        if not isinstance(sec, dict) or "start" not in sec or "end" not in sec:
            raise ValueError(f"invalid section (needs start/end): {sec!r}")
        norm.append({
            "start": int(sec["start"]),
            "end": int(sec["end"]),
            "symbol": str(sec.get("symbol", "")),
        })
    if scope == "full":
        if norm:
            raise ValueError("full scope must not declare sections")
    elif scope == "snippet":
        if not norm:
            raise ValueError("snippet scope requires at least one section")
    return norm


# --- register -----------------------------------------------------------------

def _record_key(rec: dict) -> tuple:
    # Sections are compared in their exact stored order; reversed order is a
    # different record (conflict), even if the sliced text/hash would be equal.
    sections = tuple(
        (s.get("start"), s.get("end"), s.get("symbol", ""))
        for s in rec.get("sections", [])
    )
    return (
        rec.get("origpath", ""),
        rec.get("archivepath", ""),
        rec.get("reason", ""),
        rec.get("scope", ""),
        rec.get("entry", ""),
        rec.get("source_commit", ""),
        rec.get("source_sha256", ""),
        rec.get("archive_sha256", ""),
        sections,
    )


def register_entry(manifest: dict, root: Path, origpath: str, archivepath: str, *,
                   reason: str, scope: str, entry: str = "",
                   source_commit: str | None = None,
                   sections: list[dict] | None = None) -> bool:
    """Register one entry from git-authoritative source bytes.

    Returns True if added, False if an identical record already exists, and
    raises ArchiveConflictError on any conflicting re-registration."""
    if reason not in REASONS:
        raise ValueError(f"unknown reason {reason!r}; use one of {REASONS}")
    if scope not in SCOPES:
        raise ValueError(f"unknown scope {scope!r}; use one of {SCOPES}")

    # Resolve and bind a real commit; never record an empty commit.
    if source_commit is None:
        source_commit = git_head(root)
        if source_commit is None:
            raise ValueError("cannot resolve HEAD; pass --source-commit explicitly")
    full = git_full_sha(root, source_commit)
    if full is None:
        raise ValueError(f"source_commit does not resolve to a commit: {source_commit!r}")
    source_commit = full

    validate_relpath(origpath)
    sections = _normalize_sections(scope, sections)

    # Reject a symlink anywhere in the source path even if the file still
    # exists and would otherwise read identically (e.g. a symlink to an outside
    # file with equal bytes must still be refused).
    _assert_no_symlink(root, origpath)

    # Authoritative source bytes come from git at the bound commit.
    source = git_show(root, source_commit, origpath)
    if source is None:
        raise ValueError(f"path not present in commit {source_commit}: {origpath}")

    # If the file still exists in the worktree, it must match the git source.
    worktree = root / origpath
    if worktree.is_file():
        if worktree.read_bytes() != source:
            raise ValueError(
                f"worktree differs from git source at {source_commit}; "
                f"commit the change or pass an explicit source commit: {origpath}"
            )

    archive_abs = _archive_path(root, archivepath)
    if not archive_abs.is_file():
        raise ValueError(f"archive file does not exist (move it first): {archivepath}")
    archive_bytes = archive_abs.read_bytes()

    source_sha256 = sha256_hex(source)
    expected = source if scope == "full" else _slice_bytes(source, sections)
    archive_sha256 = sha256_hex(archive_bytes)

    if archive_bytes != expected:
        raise ValueError(
            f"archive file content does not match the git source for scope={scope}: {archivepath}"
        )

    record = {
        "origpath": origpath,
        "archivepath": archivepath,
        "reason": reason,
        "scope": scope,
        "entry": entry,
        "source_commit": source_commit,
        "source_sha256": source_sha256,
        "archive_sha256": archive_sha256,
        "sections": sections,
    }

    # Records are keyed by archive destination, not source path. A single
    # source file may be archived as multiple slices from different commits
    # (or to different destinations), each with its own stable record; two
    # records may therefore share ``origpath``. A destination may appear only
    # once: an identical full re-registration is a no-op, and a differing
    # record for the same destination is a conflict (never overwritten).
    key = record["archivepath"]
    for existing in manifest.setdefault("entries", []):
        if existing.get("archivepath") == key:
            if _record_key(existing) == _record_key(record):
                return False
            raise ArchiveConflictError(
                f"existing record for archive path {key!r} conflicts with new registration"
            )
    manifest["entries"].append(record)
    return True


# --- verify -------------------------------------------------------------------

def verify_entry(entry: dict, root: Path) -> list[str]:
    """Independently verify every contract of one entry. Returns problems."""
    problems = _validate_entry_structure(entry)
    if problems:
        return problems

    origpath = entry["origpath"]
    archivepath = entry["archivepath"]
    # The source path must also be symlink-free (tolerating a moved-away file),
    # so a source symlink is caught during verification too.
    try:
        _assert_no_symlink(root, origpath)
    except ValueError as e:
        return [f"origpath: {e}"]
    try:
        archive_abs = _archive_path(root, archivepath)
    except ValueError as e:
        return [f"archivepath: {e}"]
    if not archive_abs.is_file():
        return [f"archive_sha256: archive file missing: {archivepath}"]

    source_commit = entry["source_commit"]
    source = git_show(root, source_commit, origpath)
    if source is None:
        problems.append(f"source_sha256: path not present in commit {source_commit}")
        return problems

    if sha256_hex(source) != entry["source_sha256"]:
        problems.append("source_sha256: does not match git source bytes")

    scope = entry["scope"]
    sections = entry["sections"]
    expected = None
    if scope == "full":
        expected = source
    else:
        # snippet: validate ranges against the real source line count.
        lines = source.splitlines(keepends=True)
        for i, sec in enumerate(sections):
            if sec["end"] > len(lines):
                problems.append(f"sections[{i}] end {sec['end']} beyond {len(lines)} lines")
        if not any(p.startswith("sections") for p in problems):
            try:
                expected = _slice_bytes(source, sections)
            except ValueError as e:
                problems.append(f"sections: {e}")

    archive_bytes = archive_abs.read_bytes()
    if sha256_hex(archive_bytes) != entry["archive_sha256"]:
        problems.append("archive_sha256: does not match actual archive file")
    if expected is not None and archive_bytes != expected:
        problems.append("archive content does not match the git source/slice")

    return problems


def verify_no_duplicate_archivepaths(entries: list[dict]) -> list[str]:
    """Reject two records that share an archive destination.

    A destination may be registered only once; two differing records for the
    same archive path would be ambiguous provenance, so verification refuses
    the manifest. Duplicate identical full records are already deduplicated at
    registration and need not add a manifest item."""
    problems: list[str] = []
    seen: dict[str, tuple] = {}
    for i, entry in enumerate(entries):
        archivepath = entry.get("archivepath")
        if not isinstance(archivepath, str):
            continue  # structural problems are reported by verify_entry
        key = _record_key(entry)
        if archivepath in seen:
            if seen[archivepath] != key:
                problems.append(
                    f"duplicate archivepath {archivepath!r} with differing records"
                )
        else:
            seen[archivepath] = key
    return problems


# --- CLI ----------------------------------------------------------------------

def main(argv: list[str]) -> int:
    parser = argparse.ArgumentParser(prog="archive_helper")
    sub = parser.add_subparsers(dest="command", required=True)

    reg = sub.add_parser("register", help="register one archived record")
    reg.add_argument("--orig", required=True)
    reg.add_argument("--archive", required=True)
    reg.add_argument("--reason", required=True, choices=REASONS)
    reg.add_argument("--scope", required=True, choices=SCOPES)
    reg.add_argument("--entry", default="")
    reg.add_argument("--source-commit", default=None,
                     help="git SHA; defaults to HEAD (resolved to full SHA)")
    reg.add_argument("--section", action="append", default=[],
                     help="snippet section as start:end[:symbol] (repeatable)")

    sub.add_parser("verify", help="verify all manifest entries")

    args = parser.parse_args(argv)

    if args.command == "register":
        sections = []
        for s in args.section:
            parts = s.split(":")
            if len(parts) not in (2, 3):
                parser.error(f"bad --section {s!r}; use start:end[:symbol]")
            sections.append({
                "start": int(parts[0]),
                "end": int(parts[1]),
                "symbol": parts[2] if len(parts) == 3 else "",
            })
        manifest = load_manifest()
        added = register_entry(
            manifest, ROOT, args.orig, args.archive,
            reason=args.reason, scope=args.scope, entry=args.entry,
            source_commit=args.source_commit, sections=sections,
        )
        if added:
            save_manifest(manifest)
            print(f"registered {args.orig} -> {args.archive}")
        else:
            print(f"already registered (identical): {args.orig}")
        return 0

    manifest = load_manifest()
    problems: list[str] = []
    for entry in manifest["entries"]:
        for p in verify_entry(entry, ROOT):
            problems.append(f"{entry.get('origpath')}: {p}")
    for p in verify_no_duplicate_archivepaths(manifest["entries"]):
        problems.append(p)
    if problems:
        print("verification failed:", file=sys.stderr)
        for p in problems:
            print(f"- {p}", file=sys.stderr)
        return 1
    print(f"verified {len(manifest['entries'])} entries")
    return 0


if __name__ == "__main__":
    raise SystemExit(main(sys.argv[1:]))
