#!/usr/bin/env python3
"""Regression tests for scripts/archive_helper.py (strict provenance contract).

Every test builds a throwaway directory with a real git repository so that
`git show` provenance, worktree-vs-source mismatch detection, and section
slicing are all exercised end-to-end. The real repository is never mutated.
"""

import hashlib
import json
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

SCRIPTS = Path(__file__).resolve().parent
sys.path.insert(0, str(SCRIPTS))

from archive_helper import (  # noqa: E402
    ArchiveConflictError,
    load_manifest,
    register_entry,
    save_manifest,
    sha256_hex,
    verify_entry,
    verify_no_duplicate_archivepaths,
)

SRC = b"package action\nfunc A(){}\nfunc B(){}\n"


def _git(root: Path, *args: str) -> subprocess.CompletedProcess:
    return subprocess.run(
        ["git", "-C", str(root), "-c", "core.hooksPath=/dev/null", *args],
        stdout=subprocess.PIPE, stderr=subprocess.DEVNULL,
    )


class GitRepoTestCase(unittest.TestCase):
    def setUp(self):
        self._tmp = tempfile.TemporaryDirectory()
        self.root = Path(self._tmp.name)
        _git(self.root, "init", "-q")
        _git(self.root, "config", "user.email", "t@example.com")
        _git(self.root, "config", "user.name", "t")
        self.manifest = self.root / "old_argue" / "archive-manifest.json"
        self.manifest.parent.mkdir(parents=True, exist_ok=True)
        self.manifest.write_text(
            json.dumps({"schema_version": 1, "origin_head": "x" * 40, "entries": []})
        )
        # A committed source file under platform/.
        self.orig_rel = "platform/action.go"
        self.orig = self.root / self.orig_rel
        self.orig.parent.mkdir(parents=True, exist_ok=True)
        self.orig.write_bytes(SRC)
        _git(self.root, "add", self.orig_rel)
        _git(self.root, "commit", "-qm", "add action")
        self.head = _git(self.root, "rev-parse", "HEAD").stdout.decode().strip()
        # Fix the manifest origin_head to the real head.
        self.manifest.write_text(
            json.dumps({"schema_version": 1, "origin_head": self.head, "entries": []})
        )

    def tearDown(self):
        self._tmp.cleanup()

    def _commit(self, rel: str, data: bytes, msg: str = "c") -> str:
        p = self.root / rel
        p.parent.mkdir(parents=True, exist_ok=True)
        p.write_bytes(data)
        _git(self.root, "add", rel)
        _git(self.root, "commit", "-qm", msg)
        return _git(self.root, "rev-parse", "HEAD").stdout.decode().strip()


class ProvenanceContractTest(GitRepoTestCase):
    def test_full_registers_and_binds_full_sha(self):
        dest = self.root / "old_argue" / "action.go"
        dest.write_bytes(SRC)
        m = load_manifest(self.manifest)
        added = register_entry(m, self.root, self.orig_rel, "old_argue/action.go",
                               reason="retired", scope="full", entry="e")
        self.assertTrue(added)
        rec = m["entries"][0]
        self.assertEqual(rec["source_commit"], self.head)
        self.assertEqual(rec["source_sha256"], sha256_hex(SRC))
        self.assertEqual(rec["archive_sha256"], sha256_hex(SRC))

    def test_register_binds_head_when_commit_omitted(self):
        dest = self.root / "old_argue" / "action.go"
        dest.write_bytes(SRC)
        m = load_manifest(self.manifest)
        register_entry(m, self.root, self.orig_rel, "old_argue/action.go",
                       reason="retired", scope="full", entry="e")
        self.assertEqual(m["entries"][0]["source_commit"], self.head)

    def test_register_rejects_empty_or_unknown_commit(self):
        dest = self.root / "old_argue" / "action.go"
        dest.write_bytes(SRC)
        m = load_manifest(self.manifest)
        with self.assertRaises(ValueError):
            register_entry(m, self.root, self.orig_rel, "old_argue/action.go",
                           reason="retired", scope="full", entry="e",
                           source_commit="doesnotexist")

    def test_register_rejects_worktree_diff_from_source(self):
        dest = self.root / "old_argue" / "action.go"
        dest.write_bytes(SRC)
        # Uncommitted change in the worktree.
        self.orig.write_bytes(SRC + b"// dirty\n")
        m = load_manifest(self.manifest)
        with self.assertRaises(ValueError) as ctx:
            register_entry(m, self.root, self.orig_rel, "old_argue/action.go",
                           reason="retired", scope="full", entry="e")
        self.assertIn("worktree differs", str(ctx.exception))

    def test_register_uses_git_source_when_file_moved(self):
        # Simulate the post-move state: source no longer in worktree.
        self.orig.unlink()
        dest = self.root / "old_argue" / "action.go"
        dest.write_bytes(SRC)
        m = load_manifest(self.manifest)
        register_entry(m, self.root, self.orig_rel, "old_argue/action.go",
                       reason="retired", scope="full", entry="e",
                       source_commit=self.head)
        self.assertEqual(m["entries"][0]["source_sha256"], sha256_hex(SRC))

    def test_register_requires_archive_file(self):
        m = load_manifest(self.manifest)
        with self.assertRaises(ValueError) as ctx:
            register_entry(m, self.root, self.orig_rel, "old_argue/action.go",
                           reason="retired", scope="full", entry="e")
        self.assertIn("archive file does not exist", str(ctx.exception))

    def test_full_archive_must_equal_source(self):
        dest = self.root / "old_argue" / "action.go"
        dest.write_bytes(b"tampered")
        m = load_manifest(self.manifest)
        with self.assertRaises(ValueError):
            register_entry(m, self.root, self.orig_rel, "old_argue/action.go",
                           reason="retired", scope="full", entry="e")

    def test_snippet_hashes_slice(self):
        lines = SRC.splitlines(keepends=True)
        slice_bytes = b"".join(lines[1:3])
        dest = self.root / "old_argue" / "snip.go"
        dest.write_bytes(slice_bytes)
        m = load_manifest(self.manifest)
        register_entry(m, self.root, self.orig_rel, "old_argue/snip.go",
                       reason="archived", scope="snippet", entry="e",
                       sections=[{"start": 2, "end": 3, "symbol": "A"}])
        rec = m["entries"][0]
        self.assertEqual(rec["source_sha256"], sha256_hex(SRC))
        self.assertEqual(rec["archive_sha256"], sha256_hex(slice_bytes))
        self.assertNotEqual(rec["archive_sha256"], rec["source_sha256"])

    def test_snippet_archive_must_equal_slice(self):
        dest = self.root / "old_argue" / "snip.go"
        dest.write_bytes(SRC)  # whole file, not the slice
        m = load_manifest(self.manifest)
        with self.assertRaises(ValueError):
            register_entry(m, self.root, self.orig_rel, "old_argue/snip.go",
                           reason="archived", scope="snippet", entry="e",
                           sections=[{"start": 2, "end": 3, "symbol": "A"}])

    def test_register_rejects_source_symlink_even_same_bytes(self):
        # A source symlink (to an outside file with identical bytes) must be
        # refused regardless of content equality.
        outside = self.root / "outside.go"
        outside.write_bytes(SRC)
        self.orig.unlink()
        self.orig.symlink_to(outside)
        dest = self.root / "old_argue" / "action.go"
        dest.write_bytes(SRC)
        m = load_manifest(self.manifest)
        with self.assertRaises(ValueError) as ctx:
            register_entry(m, self.root, self.orig_rel, "old_argue/action.go",
                           reason="retired", scope="full", entry="e")
        self.assertIn("symlink", str(ctx.exception))

    def test_register_rejects_source_parent_symlink(self):
        outside = self.root / "outside_dir"
        outside.mkdir()
        (outside / "action.go").write_bytes(SRC)
        # Replace platform/ with a symlink to outside_dir.
        self.orig.unlink()
        self.orig.parent.rmdir()
        self.orig.parent.symlink_to(outside)
        dest = self.root / "old_argue" / "action.go"
        dest.write_bytes(SRC)
        m = load_manifest(self.manifest)
        with self.assertRaises(ValueError):
            register_entry(m, self.root, self.orig_rel, "old_argue/action.go",
                           reason="retired", scope="full", entry="e")

    def test_conflict_on_reversed_section_order(self):
        lines = SRC.splitlines(keepends=True)
        # Use two identical lines (lines 2 and 3 are "func A(){}\n" / "func B(){}\n",
        # which differ). Instead craft a two-line source for order-independence.
        p = self.root / "platform" / "dup.go"
        dup = b"same\nsame\n"
        p.write_bytes(dup)
        _git(self.root, "add", "platform/dup.go")
        _git(self.root, "commit", "-qm", "dup")
        head = _git(self.root, "rev-parse", "HEAD").stdout.decode().strip()
        d1 = self.root / "old_argue" / "d1.go"
        d1.write_bytes(b"same\nsame\n")
        m = load_manifest(self.manifest)
        register_entry(m, self.root, "platform/dup.go", "old_argue/d1.go",
                       reason="archived", scope="snippet", entry="e",
                       source_commit=head,
                       sections=[{"start": 1, "end": 1, "symbol": "A"},
                                 {"start": 2, "end": 2, "symbol": "B"}])
        with self.assertRaises(ArchiveConflictError):
            register_entry(m, self.root, "platform/dup.go", "old_argue/d1.go",
                           reason="archived", scope="snippet", entry="e",
                           source_commit=head,
                           sections=[{"start": 2, "end": 2, "symbol": "B"},
                                     {"start": 1, "end": 1, "symbol": "A"}])

    def test_same_origpath_different_commits_different_dest_register(self):
        # A single source file archived from two different commits to two
        # different destinations must register two records (no conflict).
        lines = SRC.splitlines(keepends=True)
        slice1 = b"".join(lines[1:2])  # "func A(){}\n"
        d1 = self.root / "old_argue" / "a1.go"
        d1.write_bytes(slice1)
        m = load_manifest(self.manifest)
        # Register the first slice from HEAD while the worktree still matches.
        self.assertTrue(register_entry(
            m, self.root, self.orig_rel, "old_argue/a1.go",
            reason="archived", scope="snippet", entry="e",
            source_commit=self.head, sections=[{"start": 2, "end": 2, "symbol": "A"}]))

        # Rewrite the source and commit a second version.
        v2 = b"package action\nfunc A(){}\nfunc B(){}\nfunc C(){}\n"
        head2 = self._commit(self.orig_rel, v2, "add C")
        lines2 = v2.splitlines(keepends=True)
        slice2 = b"".join(lines2[1:2])  # same first func line
        d2 = self.root / "old_argue" / "a2.go"
        d2.write_bytes(slice2)
        self.assertTrue(register_entry(
            m, self.root, self.orig_rel, "old_argue/a2.go",
            reason="archived", scope="snippet", entry="e",
            source_commit=head2, sections=[{"start": 2, "end": 2, "symbol": "A"}]))
        self.assertEqual(len(m["entries"]), 2)
        # Independent verification of both records re-derives against their own commit.
        for entry in m["entries"]:
            self.assertEqual(verify_entry(entry, self.root), [], entry)
        self.assertEqual(verify_no_duplicate_archivepaths(m["entries"]), [])

    def test_same_destination_different_source_conflicts(self):
        # The same archive destination with a different source/hash/sections
        # must conflict, never overwrite.
        d = self.root / "old_argue" / "action.go"
        d.write_bytes(SRC)
        m = load_manifest(self.manifest)
        register_entry(m, self.root, self.orig_rel, "old_argue/action.go",
                       reason="retired", scope="full", entry="e")
        # Now register a different source path to the same destination.
        other = self.root / "platform" / "other.go"
        other.write_bytes(b"package action\nfunc X(){}\n")
        _git(self.root, "add", "platform/other.go")
        _git(self.root, "commit", "-qm", "other")
        d2 = self.root / "old_argue" / "action.go"
        d2.write_bytes(b"package action\nfunc X(){}\n")
        with self.assertRaises(ArchiveConflictError):
            register_entry(m, self.root, "platform/other.go", "old_argue/action.go",
                           reason="retired", scope="full", entry="e")

    def test_existing_manifest_with_duplicate_archivepaths_rejected(self):
        # verify_no_duplicate_archivepaths rejects two differing records for the
        # same destination, while identical records do not need a second item.
        base = {
            "reason": "retired", "scope": "full", "entry": "e",
            "source_commit": self.head, "source_sha256": sha256_hex(SRC),
            "archive_sha256": sha256_hex(SRC), "sections": [],
        }
        a = dict(base, origpath=self.orig_rel, archivepath="old_argue/action.go")
        b = dict(base, origpath="platform/other.go", archivepath="old_argue/action.go")
        self.assertEqual(verify_no_duplicate_archivepaths([a, b]),
                         ["duplicate archivepath 'old_argue/action.go' with differing records"])
        self.assertEqual(verify_no_duplicate_archivepaths([a]), [])


class VerifyContractTest(GitRepoTestCase):
    def _entry(self, scope="full", **kw):
        base = {
            "origpath": self.orig_rel,
            "archivepath": "old_argue/action.go",
            "reason": "retired", "scope": scope, "entry": "e",
            "source_commit": self.head,
            "source_sha256": sha256_hex(SRC),
            "archive_sha256": sha256_hex(SRC),
            "sections": [],
        }
        base.update(kw)
        return base

    def test_verify_ok(self):
        dest = self.root / "old_argue" / "action.go"
        dest.write_bytes(SRC)
        self.assertEqual(verify_entry(self._entry(), self.root), [])

    def test_verify_detects_tampered_archive(self):
        dest = self.root / "old_argue" / "action.go"
        dest.write_bytes(b"tampered")
        problems = verify_entry(self._entry(), self.root)
        self.assertTrue(any("archive" in p for p in problems), problems)

    def test_verify_fails_if_archive_and_sha_both_changed(self):
        # Editing both archive content and archive_sha256 must still fail.
        dest = self.root / "old_argue" / "action.go"
        dest.write_bytes(b"new content")
        entry = self._entry(archive_sha256=sha256_hex(b"new content"))
        problems = verify_entry(entry, self.root)
        self.assertTrue(any("source" in p or "content" in p for p in problems), problems)

    def test_verify_snippet_requires_sections(self):
        entry = self._entry(scope="snippet", sections=[])
        problems = verify_entry(entry, self.root)
        self.assertTrue(any("snippet" in p for p in problems), problems)

    def test_verify_requires_source_commit(self):
        entry = self._entry(source_commit="")
        problems = verify_entry(entry, self.root)
        self.assertTrue(any("source_commit" in p for p in problems), problems)

    def test_verify_snippet_slice_checks_content(self):
        lines = SRC.splitlines(keepends=True)
        slice_bytes = b"".join(lines[1:3])
        dest = self.root / "old_argue" / "snip.go"
        dest.write_bytes(slice_bytes)
        entry = self._entry(
            scope="snippet",
            archivepath="old_argue/snip.go",
            archive_sha256=sha256_hex(slice_bytes),
            sections=[{"start": 2, "end": 3, "symbol": "A"}],
        )
        self.assertEqual(verify_entry(entry, self.root), [])

    def test_verify_snippet_out_of_range_fails(self):
        dest = self.root / "old_argue" / "snip.go"
        dest.write_bytes(SRC)
        entry = self._entry(
            scope="snippet", archivepath="old_argue/snip.go",
            sections=[{"start": 2, "end": 99, "symbol": "A"}],
        )
        problems = verify_entry(entry, self.root)
        self.assertTrue(any("sections" in p for p in problems), problems)

    def test_verify_rejects_source_symlink(self):
        outside = self.root / "outside.go"
        outside.write_bytes(SRC)
        self.orig.unlink()
        self.orig.symlink_to(outside)
        dest = self.root / "old_argue" / "action.go"
        dest.write_bytes(SRC)
        entry = self._entry()
        problems = verify_entry(entry, self.root)
        self.assertTrue(any("origpath" in p and "symlink" in p for p in problems), problems)


class ManifestIOContractTest(GitRepoTestCase):
    def test_save_validates_new_object_schema(self):
        m = load_manifest(self.manifest)
        m["schema_version"] = 2
        before = self.manifest.read_bytes()
        with self.assertRaises(ValueError):
            save_manifest(m, self.manifest)
        self.assertEqual(self.manifest.read_bytes(), before)

    def test_save_validates_new_entry_structure(self):
        m = load_manifest(self.manifest)
        m["entries"].append({"origpath": "x"})  # missing required fields
        before = self.manifest.read_bytes()
        with self.assertRaises(ValueError):
            save_manifest(m, self.manifest)
        self.assertEqual(self.manifest.read_bytes(), before)

    def test_save_refuses_to_clobber_non_manifest_existing_file(self):
        # An existing file with unknown/invalid content must not be overwritten.
        self.manifest.write_text("user owned text, not a manifest\n")
        m = {"schema_version": 1, "origin_head": self.head, "entries": []}
        before = self.manifest.read_bytes()
        with self.assertRaises(ValueError):
            save_manifest(m, self.manifest)
        self.assertEqual(self.manifest.read_bytes(), before)

    def test_save_refuses_unknown_schema_existing_file(self):
        self.manifest.write_text('{"schema_version": 9, "entries": []}')
        m = {"schema_version": 1, "origin_head": self.head, "entries": []}
        before = self.manifest.read_bytes()
        with self.assertRaises(ValueError):
            save_manifest(m, self.manifest)
        self.assertEqual(self.manifest.read_bytes(), before)

    def test_load_rejects_symlinked_manifest(self):
        real = self.root / "real.json"
        real.write_text('{"schema_version":1,"origin_head":"'+self.head+'","entries":[]}')
        self.manifest.unlink()
        self.manifest.symlink_to(real)
        with self.assertRaises(ValueError):
            load_manifest(self.manifest)

    def test_empty_entries_is_valid(self):
        m = load_manifest(self.manifest)
        self.assertEqual(m["entries"], [])
        self.assertEqual(m["origin_head"], self.head)


if __name__ == "__main__":
    unittest.main(verbosity=2)
