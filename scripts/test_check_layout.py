#!/usr/bin/env python3
"""Regression tests for scripts/check_layout.py.

Tests build throwaway directory trees under a temporary directory so the real
repository is never mutated. Each test asserts on the messages returned by
check_layout(), never on the live checkout. Run standalone with:

    python3 scripts/test_check_layout.py
"""

import sys
import tempfile
import unittest
from pathlib import Path

SCRIPTS = Path(__file__).resolve().parent
sys.path.insert(0, str(SCRIPTS))

from check_layout import check_layout, go_import_paths  # noqa: E402


def _tree(root: Path, files: dict[str, str]) -> None:
    for rel, content in files.items():
        p = root / rel
        p.parent.mkdir(parents=True, exist_ok=True)
        p.write_text(content, encoding="utf-8")


class CheckLayoutRegressionTest(unittest.TestCase):
    def run_check(self, files: dict[str, str]) -> list[str]:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            _tree(root, files)
            return check_layout(root)

    def run_check_bytes(self, files: dict[str, bytes]) -> list[str]:
        """Same as run_check but writes raw bytes, preserving lone CR for the
        end-to-end raw-literal path-decoding test."""
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            for rel, content in files.items():
                p = root / rel
                p.parent.mkdir(parents=True, exist_ok=True)
                p.write_bytes(content)
            return check_layout(root)

    # --- legacy product-boundary rules (regression) ---

    def test_legacy_top_level_backend_dir_rejected(self):
        errors = self.run_check({"backend/main.go": "package main\n"})
        self.assertTrue(any("legacy top-level directory exists: backend/" in e for e in errors), errors)

    def test_legacy_top_level_cognitive_app_dir_rejected(self):
        errors = self.run_check({"cognitive-app/main.go": "package main\n"})
        self.assertTrue(any("legacy top-level directory exists: cognitive-app/" in e for e in errors), errors)

    def test_legacy_frontend_boundary_rejected(self):
        errors = self.run_check({"web/src/features/foo.ts": "export {}\n"})
        self.assertTrue(any("web/src/features/" in e for e in errors), errors)

    def test_forbidden_backend_dir_under_source_rejected(self):
        errors = self.run_check({"platform/backend/x.go": "package x\n"})
        self.assertTrue(any("forbidden Cognitive source directory" in e for e in errors), errors)

    def test_legacy_go_import_backend_rejected(self):
        errors = self.run_check({"platform/transport/h.go": 'package t\nimport "dintal.io/harvest/backend"\n'})
        self.assertTrue(any("legacy Go import" in e for e in errors), errors)

    def test_legacy_go_import_cognitive_app_rejected(self):
        errors = self.run_check({"platform/transport/h.go": 'package t\nimport "dintal.io/harvest/cognitive-app"\n'})
        self.assertTrue(any("legacy Go import" in e for e in errors), errors)

    def test_layer_ontology_imports_harvest_rejected(self):
        errors = self.run_check({"ontology/o/o.go": 'package o\nimport "dintal.io/harvest/foundry"\n'})
        self.assertTrue(any("layer violation" in e and "harvest" in e for e in errors), errors)

    def test_layer_foundry_imports_aip_rejected(self):
        errors = self.run_check({"foundry/b/b.go": 'package b\nimport "dintal.io/harvest/aip/action"\n'})
        self.assertTrue(any("layer violation" in e and "aip" in e for e in errors), errors)

    def test_layer_foundry_imports_fde_rejected(self):
        errors = self.run_check({"foundry/b/b.go": 'package b\nimport "dintal.io/harvest/fde/runtime"\n'})
        self.assertTrue(any("layer violation" in e and "fde" in e for e in errors), errors)

    def test_layer_aip_imports_fde_rejected(self):
        errors = self.run_check({"aip/a/a.go": 'package a\nimport "dintal.io/harvest/fde/runtime"\n'})
        self.assertTrue(any("layer violation" in e and "fde" in e for e in errors), errors)

    def test_domain_imports_cmd_rejected(self):
        errors = self.run_check({"foundry/b/b.go": 'package b\nimport "dintal.io/harvest/cmd/cognitive"\n'})
        self.assertTrue(any("cmd entrypoint" in e for e in errors), errors)

    # --- new retirement rules ---

    def test_root_cognitive_dir_rejected(self):
        errors = self.run_check({"cognitive/compat.go": "package cognitive\n"})
        self.assertTrue(any("cognitive" in e and "directory" in e for e in errors), errors)

    def test_cmd_cognitive_dir_is_legal(self):
        errors = self.run_check({"cmd/cognitive/main.go": 'package main\nimport "dintal.io/harvest/foundry"\n'})
        self.assertFalse(any("cognitive" in e for e in errors), errors)

    def test_platform_transport_imports_cognitive_rejected(self):
        # The transport exemption is retired: every current source root must stop
        # importing the transitional cognitive package.
        errors = self.run_check({"platform/transport/h.go": 'package t\nimport "dintal.io/harvest/cognitive"\n'})
        self.assertTrue(any("cognitive" in e for e in errors), errors)

    def test_ontology_imports_cognitive_subpath_rejected(self):
        errors = self.run_check({"ontology/o/o.go": 'package o\nimport "dintal.io/harvest/cognitive/sub"\n'})
        self.assertTrue(any("cognitive" in e for e in errors), errors)

    def test_cmd_imports_cognitive_rejected(self):
        errors = self.run_check({"cmd/cognitive/main.go": 'package main\nimport "dintal.io/harvest/cognitive"\n'})
        self.assertTrue(any("cognitive" in e for e in errors), errors)

    def test_internal_imports_cognitive_rejected(self):
        errors = self.run_check({"internal/i/i.go": 'package i\nimport "dintal.io/harvest/cognitive"\n'})
        self.assertTrue(any("cognitive" in e for e in errors), errors)

    # --- import-spec matching: single line / alias / raw string / block ---

    def test_alias_import_cognitive_rejected(self):
        errors = self.run_check({"platform/transport/h.go": 'package t\nimport cog "dintal.io/harvest/cognitive"\n'})
        self.assertTrue(any("cognitive" in e for e in errors), errors)

    def test_raw_string_import_cognitive_rejected(self):
        errors = self.run_check({"platform/transport/h.go": 'package t\nimport `dintal.io/harvest/cognitive`\n'})
        self.assertTrue(any("cognitive" in e for e in errors), errors)

    def test_multiline_block_import_cognitive_rejected(self):
        src = 'package t\nimport (\n\t"dintal.io/harvest/foundry"\n\t"dintal.io/harvest/cognitive"\n)\n'
        errors = self.run_check({"platform/transport/h.go": src})
        self.assertTrue(any("cognitive" in e for e in errors), errors)

    def test_dot_alias_import_cognitive_rejected(self):
        errors = self.run_check({"platform/transport/h.go": 'package t\nimport . "dintal.io/harvest/cognitive"\n'})
        self.assertTrue(any("cognitive" in e for e in errors), errors)

    def test_dot_alias_raw_string_subpath_rejected(self):
        errors = self.run_check({"platform/transport/h.go": 'package t\nimport . `dintal.io/harvest/cognitive/sub`\n'})
        self.assertTrue(any("cognitive" in e for e in errors), errors)

    def test_dot_alias_layer_foundry_imports_aip_rejected(self):
        errors = self.run_check({"foundry/b/b.go": 'package b\nimport . "dintal.io/harvest/aip/action"\n'})
        self.assertTrue(any("layer violation" in e and "aip" in e for e in errors), errors)

    def test_dot_alias_multiline_block_rejected(self):
        src = 'package t\nimport (\n\t. "dintal.io/harvest/cognitive"\n)\n'
        errors = self.run_check({"platform/transport/h.go": src})
        self.assertTrue(any("cognitive" in e for e in errors), errors)

    # --- Go interpreted-string escape decoding ---

    def test_escaped_hex_import_cognitive_rejected(self):
        # \143 = 'c', so "\143ognitive" decodes to "cognitive".
        src = 'package t\nimport _ "dintal.io/harvest/\\143ognitive"\n'
        errors = self.run_check({"platform/transport/h.go": src})
        self.assertTrue(any("cognitive" in e for e in errors), errors)

    def test_escaped_octal_layer_foundry_aip_rejected(self):
        # \141 = 'a', so "\141ip/action" decodes to "aip/action".
        src = 'package b\nimport _ "dintal.io/harvest/\\141ip/action"\n'
        errors = self.run_check({"foundry/b/b.go": src})
        self.assertTrue(any("layer violation" in e and "aip" in e for e in errors), errors)

    def test_escaped_hex_layer_foundry_aip_rejected(self):
        src = 'package b\nimport _ "dintal.io/harvest/\\x61ip/action"\n'
        errors = self.run_check({"foundry/b/b.go": src})
        self.assertTrue(any("layer violation" in e and "aip" in e for e in errors), errors)

    def test_escaped_unicode_layer_foundry_aip_rejected(self):
        src = 'package b\nimport _ "dintal.io/harvest/\\u0061ip/action"\n'
        errors = self.run_check({"foundry/b/b.go": src})
        self.assertTrue(any("layer violation" in e and "aip" in e for e in errors), errors)

    def test_escaped_upper_unicode_layer_foundry_aip_rejected(self):
        src = 'package b\nimport _ "dintal.io/harvest/\\U00000061ip/action"\n'
        errors = self.run_check({"foundry/b/b.go": src})
        self.assertTrue(any("layer violation" in e and "aip" in e for e in errors), errors)

    def test_raw_string_cr_import_cognitive_decoded(self):
        # Go raw literals strip carriage returns before comparison.
        src = 'package t\nimport _ `dintal.io/harvest/cognitive\r`\n'
        self.assertIn("dintal.io/harvest/cognitive", go_import_paths(src))

    def test_end_to_end_raw_cr_old_pkg_rejected(self):
        # A raw import path written with a real CR byte must decode (CR is
        # stripped) and still trip the retired-package guard end-to-end.
        errors = self.run_check_bytes({
            "platform/transport/h.go": b'package t\nimport _ `dintal.io/harvest/cognitive\r`\n',
        })
        self.assertTrue(any("cognitive" in e for e in errors), errors)

    def test_end_to_end_raw_cr_foundry_aip_rejected(self):
        errors = self.run_check_bytes({
            "foundry/b/b.go": b'package b\nimport _ `dintal.io/harvest/aip/action\r`\n',
        })
        self.assertTrue(any("layer violation" in e and "aip" in e for e in errors), errors)

    def test_surrogate_escape_not_a_valid_path(self):
        # Go rejects surrogate code points (\uD800 etc.) as invalid literals;
        # they must not surface as an import path.
        self.assertEqual(go_import_paths('package x\nimport _ "\\uD800"\n'), set())
        self.assertEqual(go_import_paths('package x\nimport _ "dintal.io/harvest/\\U0000D800ip"\n'), set())

    # --- rune literals must not leak a following string into import position ---

    def test_rune_with_quote_not_false_positive(self):
        src = 'package b\nvar quote = \'"\'\nvar s = `" import "dintal.io/harvest/cognitive"`\n'
        errors = self.run_check({"foundry/b/b.go": src})
        self.assertFalse(any("cognitive" in e for e in errors), errors)

    def test_rune_escape_not_false_positive(self):
        src = "package b\nvar t = '\\n'\nvar s = `\" import \"dintal.io/harvest/cognitive\"`\n"
        errors = self.run_check({"foundry/b/b.go": src})
        self.assertFalse(any("cognitive" in e for e in errors), errors)

    def test_comment_mention_is_not_false_positive(self):
        # A comment quoting the retired path is not an import.
        src = 'package b\n// import "dintal.io/harvest/cognitive"\nvar _ = 1\n'
        errors = self.run_check({"foundry/b/b.go": src})
        self.assertFalse(any("cognitive" in e for e in errors), errors)

    def test_plain_string_is_not_false_positive(self):
        # A string literal that is not an import spec must not trip the guard.
        src = 'package b\nvar p = "dintal.io/harvest/cognitive"\n'
        errors = self.run_check({"foundry/b/b.go": src})
        self.assertFalse(any("cognitive" in e for e in errors), errors)


if __name__ == "__main__":
    unittest.main(verbosity=2)
