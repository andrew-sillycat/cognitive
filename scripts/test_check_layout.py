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

    # --- old_argue archive isolation regressions ---

    def test_current_root_imports_legacy_old_argue_rejected(self):
        errors = self.run_check({"platform/transport/h.go": 'package t\nimport "dintal.io/harvest/old_argue/action"\n'})
        self.assertTrue(any("archived old_argue" in e for e in errors), errors)

    def test_current_root_imports_archive_module_rejected(self):
        errors = self.run_check({"foundry/b/b.go": 'package b\nimport "dintal.io/archive/old_argue/action"\n'})
        self.assertTrue(any("archived old_argue" in e for e in errors), errors)

    def test_old_argue_exact_boundary_rejected(self):
        errors = self.run_check({"platform/transport/h.go": 'package t\nimport "dintal.io/harvest/old_argue"\n'})
        self.assertTrue(any("archived old_argue" in e for e in errors), errors)

    def test_old_argue_prefix_neighbor_not_false_positive(self):
        # Segment boundary: old_argue_extra is a different package.
        errors = self.run_check({"platform/transport/h.go": 'package t\nimport "dintal.io/harvest/old_argue_extra"\n'})
        self.assertFalse(any("archived old_argue" in e for e in errors), errors)

    def test_archive_history_imports_are_not_scanned(self):
        # Files inside old_argue/ are historical and intentionally not scanned.
        files = {
            "old_argue/hist/a.go": 'package a\nimport "dintal.io/harvest/old_argue/runtime"\nimport "dintal.io/archive/old_argue/x"\n',
            "platform/transport/h.go": 'package t\nimport "dintal.io/harvest/foundry"\n',
        }
        self.assertEqual(self.run_check(files), [])

    def test_fde_runtime_import_rejected(self):
        errors = self.run_check({"fde/factory/f.go": 'package f\nimport "dintal.io/harvest/fde/runtime"\n'})
        self.assertTrue(any("fde/runtime" in e for e in errors), errors)

    def test_fde_runtime_import_old_argue_archive_not_scanned(self):
        # The archived fde/runtime files live under old_argue and are not scanned.
        files = {
            "old_argue/fde/runtime/run.go": 'package runtime\nimport "dintal.io/harvest/fde/runtime"\n',
            "platform/transport/h.go": 'package t\n',
        }
        self.assertEqual(self.run_check(files), [])

    def test_action_pkg_import_rejected(self):
        errors = self.run_check({"platform/transport/h.go": 'package t\nimport "dintal.io/harvest/aip/action"\n'})
        self.assertTrue(any("aip/action" in e for e in errors), errors)

    def test_action_pkg_import_old_argue_archive_not_scanned(self):
        files = {
            "old_argue/closures/legacy-action/aip/action/block_executor.go": 'package action\nimport "dintal.io/harvest/aip/action"\n',
            "platform/transport/h.go": 'package t\n',
        }
        self.assertEqual(self.run_check(files), [])

    def test_action_retired_frontend_identifier_rejected(self):
        errors = self.run_check({"web/src/fde/api/a.ts": "export function runOrchestration() {}\n"})
        self.assertTrue(any("retired orchestration" in e and "runOrchestration" in e for e in errors), errors)

    def test_action_retired_frontend_view_identifier_rejected(self):
        errors = self.run_check({"web/src/fde/views/v.vue": "<script>CapabilityOrchestrationView</script>\n"})
        self.assertTrue(any("retired orchestration" in e and "CapabilityOrchestrationView" in e for e in errors), errors)

    def test_active_capability_word_not_false_positive(self):
        # The active platform/capability OAG availability list and capability
        # runtime are not retired orchestration symbols; a bare "capability"
        # word must not trip the orchestration guard.
        files = {
            "platform/capability/service.go": "package capability\nfunc List() {}\n",
            "web/src/fde/api/a.ts": "export function getCapabilityProviders() {}\n",
        }
        self.assertEqual(self.run_check(files), [])

    def test_fde_retired_frontend_identifier_rejected(self):
        errors = self.run_check({"web/src/fde/api/a.ts": "export function runFactoryWorkspaceRelease() {}\n"})
        self.assertTrue(any("retired fde runtime" in e and "runFactoryWorkspaceRelease" in e for e in errors), errors)

    def test_fde_retired_frontend_dto_rejected(self):
        errors = self.run_check({"web/src/fde/api/a.ts": "export interface FactoryShadowRunRecord {}\n"})
        self.assertTrue(any("retired fde runtime" in e and "FactoryShadowRunRecord" in e for e in errors), errors)

    def test_fde_retired_route_identifier_rejected(self):
        errors = self.run_check({"web/src/router/index.ts": "name: 'CognitiveRuntimeCenter'\n"})
        self.assertTrue(any("retired fde runtime" in e and "CognitiveRuntimeCenter" in e for e in errors), errors)

    def test_fde_retired_frontend_bare_runtime_word_not_false_positive(self):
        # The word "runtime" alone (or a comment about it) is not a retired
        # entry point; only the exact identifiers are banned.
        files = {
            "web/src/fde/api/a.ts": "// runtime is a generic concept\nexport const runtimeCheck = 1\n",
            "platform/transport/h.go": "package t\n",
        }
        self.assertEqual(self.run_check(files), [])

    def test_fde_retired_frontend_identifier_substring_not_false_positive(self):
        # A longer identifier that merely contains the banned token is allowed.
        files = {
            "web/src/fde/api/a.ts": "export const runFactoryWorkspaceReleaseV2 = 1\n",
            "platform/transport/h.go": "package t\n",
        }
        self.assertEqual(self.run_check(files), [])

    def test_go_work_referencing_archive_rejected(self):
        files = {
            "go.work": "go 1.25.0\nuse (\n\t./ontology\n\t./old_argue\n)\n",
            "platform/transport/h.go": "package t\n",
        }
        errors = self.run_check(files)
        self.assertTrue(any("go.work" in e and "old_argue" in e for e in errors), errors)

    def test_go_work_replace_archive_rejected(self):
        files = {
            "go.work": "go 1.25.0\nuse ./ontology\nreplace dintal.io/archive/old_argue => ./old_argue\n",
            "platform/transport/h.go": "package t\n",
        }
        errors = self.run_check(files)
        self.assertTrue(any("go.work" in e and "old_argue" in e for e in errors), errors)

    def test_go_work_comment_mention_not_rejected(self):
        # A comment naming the archive is not a use/replace directive.
        files = {
            "go.work": "go 1.25.0\n// old_argue is archived elsewhere\nuse (\n\t./ontology\n)\n",
            "platform/transport/h.go": "package t\n",
        }
        self.assertEqual(self.run_check(files), [])

    def test_pnpm_workspace_including_archive_rejected(self):
        files = {
            "pnpm-workspace.yaml": "packages:\n  - 'old_argue'\n  - 'packages/*'\n",
            "platform/transport/h.go": "package t\n",
        }
        errors = self.run_check(files)
        self.assertTrue(any("pnpm-workspace" in e and "old_argue" in e for e in errors), errors)

    def test_pnpm_workspace_star_glob_covering_archive_rejected(self):
        # A glob like '*' also covers the archive even though it names no path.
        files = {
            "pnpm-workspace.yaml": "packages:\n  - '*'\n",
            "platform/transport/h.go": "package t\n",
        }
        errors = self.run_check(files)
        self.assertTrue(any("pnpm-workspace" in e and "old_argue" in e for e in errors), errors)

    def test_pnpm_workspace_comment_mention_not_rejected(self):
        files = {
            "pnpm-workspace.yaml": "packages:\n  # old_argue is excluded\n  - 'web'\n  - 'packages/*'\n",
            "platform/transport/h.go": "package t\n",
        }
        self.assertEqual(self.run_check(files), [])

    def test_dockerignore_reinclude_archive_rejected(self):
        # '*' re-included after being excluded via a broad negation.
        files = {
            ".dockerignore": "**\nold_argue/**\n!**\n",
            "platform/transport/h.go": "package t\n",
        }
        errors = self.run_check(files)
        self.assertTrue(any(".dockerignore" in e and "old_argue" in e for e in errors), errors)

    def test_dockerignore_archive_excluded_ok(self):
        files = {
            ".dockerignore": "**\nold_argue\nold_argue/**\n",
            "platform/transport/h.go": "package t\n",
        }
        self.assertEqual(self.run_check(files), [])

    def test_dockerfile_copy_archive_rejected(self):
        files = {
            "deploy/Dockerfile": "FROM x\nCOPY old_argue/ ./old_argue/\n",
            "platform/transport/h.go": "package t\n",
        }
        errors = self.run_check(files)
        self.assertTrue(any("Dockerfile" in e and "old_argue" in e for e in errors), errors)

    def test_dockerfile_copy_continuation_archive_rejected(self):
        files = {
            "deploy/Dockerfile": "FROM x\nCOPY old_argue \\\n  ./old_argue/\n",
            "platform/transport/h.go": "package t\n",
        }
        errors = self.run_check(files)
        self.assertTrue(any("Dockerfile" in e and "old_argue" in e for e in errors), errors)

    def test_dockerfile_copy_legal_path_trailing_comment_not_rejected(self):
        files = {
            "deploy/Dockerfile": "FROM x\nCOPY platform/ ./app/ # old_argue stays out\n",
            "platform/transport/h.go": "package t\n",
        }
        self.assertEqual(self.run_check(files), [])

    def test_clean_workspace_configs_pass(self):
        files = {
            "go.work": "go 1.25.0\nuse (\n\t./ontology\n\t.\n)\n",
            "pnpm-workspace.yaml": "packages:\n  - 'web'\n  - 'packages/*'\n",
            ".dockerignore": "**\nold_argue\nold_argue/**\n",
            "deploy/Dockerfile": "FROM x\nCOPY . ./\n",
            "platform/transport/h.go": "package t\n",
        }
        self.assertEqual(self.run_check(files), [])

    # --- config parsing: E1..E7 (strict contract) ---

    def test_go_work_replace_block_archive_rejected(self):
        files = {
            "go.work": "go 1.25.0\nreplace (\n\tdintal.io/archive/old_argue => ./old_argue\n)\n",
            "platform/transport/h.go": "package t\n",
        }
        errors = self.run_check(files)
        self.assertTrue(any("go.work" in e and "old_argue" in e for e in errors), errors)

    def test_go_work_use_dotdot_normalized_rejected(self):
        files = {
            "go.work": "go 1.25.0\nuse ./platform/../old_argue\n",
            "platform/transport/h.go": "package t\n",
        }
        errors = self.run_check(files)
        self.assertTrue(any("go.work" in e and "old_argue" in e for e in errors), errors)

    def test_pnpm_ordered_negation_allows_archive(self):
        # '*' then '!old_argue/**' then '!old_argue' finally excludes the archive.
        files = {
            "pnpm-workspace.yaml": "packages:\n  - '*'\n  - '!old_argue/**'\n  - '!old_argue'\n",
            "platform/transport/h.go": "package t\n",
        }
        self.assertEqual(self.run_check(files), [])

    def test_pnpm_inline_list_archive_rejected(self):
        files = {
            "pnpm-workspace.yaml": "packages: ['web', 'old_argue']\n",
            "platform/transport/h.go": "package t\n",
        }
        errors = self.run_check(files)
        self.assertTrue(any("pnpm-workspace" in e and "old_argue" in e for e in errors), errors)

    def test_pnpm_scalar_packages_fails_closed(self):
        files = {
            "pnpm-workspace.yaml": "packages: 123\n",
            "platform/transport/h.go": "package t\n",
        }
        errors = self.run_check(files)
        self.assertTrue(any("pnpm-workspace" in e and "parse error" in e for e in errors), errors)

    def test_pnpm_subdir_old_argue_glob_rejected(self):
        files = {
            "pnpm-workspace.yaml": "packages:\n  - 'old_argue/packages/*'\n",
            "platform/transport/h.go": "package t\n",
        }
        errors = self.run_check(files)
        self.assertTrue(any("pnpm-workspace" in e and "old_argue" in e for e in errors), errors)

    def test_pnpm_brace_glob_fails_closed(self):
        files = {
            "pnpm-workspace.yaml": "packages:\n  - '{web,old_argue}'\n",
            "platform/transport/h.go": "package t\n",
        }
        errors = self.run_check(files)
        self.assertTrue(any("pnpm-workspace" in e and "parse error" in e for e in errors), errors)

    def test_pnpm_wide_glob_requires_canonical_exclusions(self):
        # A wide glob '*' is only safe if the config ends with the canonical
        # full-archive exclusions in the last two positions.
        files = {
            "pnpm-workspace.yaml": "packages:\n  - '*'\n  - '!old_argue'\n  - '!old_argue/**'\n",
            "platform/transport/h.go": "package t\n",
        }
        self.assertEqual(self.run_check(files), [])

    # --- pnpm double-quoted escapes must not be silently treated as safe ---

    def test_pnpm_block_double_quote_unicode_escape_rejected(self):
        # YAML "old\u005fargue" decodes to "old_argue" (\u005f == '_'); without a
        # YAML decoder we must reject it, not treat it as a safe literal.
        files = {
            "pnpm-workspace.yaml": 'packages:\n  - "old\\u005fargue"\n',
            "platform/transport/h.go": "package t\n",
        }
        errors = self.run_check(files)
        self.assertTrue(any("pnpm-workspace" in e and "parse error" in e for e in errors), errors)

    def test_pnpm_block_double_quote_hex_escape_rejected(self):
        files = {
            "pnpm-workspace.yaml": 'packages:\n  - "old_argue\\x2fpackages"\n',
            "platform/transport/h.go": "package t\n",
        }
        errors = self.run_check(files)
        self.assertTrue(any("pnpm-workspace" in e and "parse error" in e for e in errors), errors)

    def test_pnpm_block_double_quote_escaped_negation_rejected(self):
        files = {
            "pnpm-workspace.yaml": 'packages:\n  - "\\u0021old_argue"\n',
            "platform/transport/h.go": "package t\n",
        }
        errors = self.run_check(files)
        self.assertTrue(any("pnpm-workspace" in e and "parse error" in e for e in errors), errors)

    def test_pnpm_inline_double_quote_unicode_escape_rejected(self):
        files = {
            "pnpm-workspace.yaml": 'packages: ["old\\u005fargue"]\n',
            "platform/transport/h.go": "package t\n",
        }
        errors = self.run_check(files)
        self.assertTrue(any("pnpm-workspace" in e and "parse error" in e for e in errors), errors)

    def test_pnpm_block_double_quote_plain_old_argue_rejected(self):
        # A double-quoted scalar WITHOUT an escape still decodes to the archive
        # path and must be caught.
        files = {
            "pnpm-workspace.yaml": 'packages:\n  - "old_argue"\n',
            "platform/transport/h.go": "package t\n",
        }
        errors = self.run_check(files)
        self.assertTrue(any("pnpm-workspace" in e and "old_argue" in e for e in errors), errors)

    def test_pnpm_inline_plain_old_argue_rejected(self):
        # A bare (unquoted) inline scalar is unsupported and fails closed.
        files = {
            "pnpm-workspace.yaml": "packages: [old_argue]\n",
            "platform/transport/h.go": "package t\n",
        }
        errors = self.run_check(files)
        self.assertTrue(any("pnpm-workspace" in e and "parse error" in e for e in errors), errors)

    def test_pnpm_inline_single_quote_literal_backslash_not_false_positive(self):
        # A single-quoted scalar with a literal backslash is raw bytes: it does
        # NOT decode to old_argue and must not be reported.
        files = {
            "pnpm-workspace.yaml": "packages: ['old\\u005fargue']\n",
            "platform/transport/h.go": "package t\n",
        }
        self.assertEqual(self.run_check(files), [])

    def test_pnpm_block_single_quote_literal_backslash_not_false_positive(self):
        files = {
            "pnpm-workspace.yaml": "packages:\n  - 'old\\u005fargue'\n",
            "platform/transport/h.go": "package t\n",
        }
        self.assertEqual(self.run_check(files), [])

    def test_pnpm_inline_single_quote_literal_hex_not_false_positive(self):
        files = {
            "pnpm-workspace.yaml": "packages: ['old_argue\\x2fpackages']\n",
            "platform/transport/h.go": "package t\n",
        }
        self.assertEqual(self.run_check(files), [])

    def test_pnpm_inline_normal_with_literal_old_argue_rejected(self):
        files = {
            "pnpm-workspace.yaml": "packages: ['web', 'packages/*', 'old_argue']\n",
            "platform/transport/h.go": "package t\n",
        }
        errors = self.run_check(files)
        self.assertTrue(any("pnpm-workspace" in e and "old_argue" in e for e in errors), errors)

    def test_pnpm_inline_comma_inside_quotes_not_split(self):
        # A comma inside a quoted scalar must not be treated as a separator.
        files = {
            "pnpm-workspace.yaml": "packages: ['web,old_argue', 'packages/*']\n",
            "platform/transport/h.go": "package t\n",
        }
        self.assertEqual(self.run_check(files), [])

    def test_dockerignore_reinclude_readme_rejected(self):
        files = {
            ".dockerignore": "**\nold_argue/**\n!old_argue/README.md\n",
            "platform/transport/h.go": "package t\n",
        }
        errors = self.run_check(files)
        self.assertTrue(any(".dockerignore" in e and "old_argue" in e for e in errors), errors)

    def test_dockerignore_reinclude_arbitrary_descendant_rejected(self):
        # Any descendant re-inclusion after the archive rules (even a made-up
        # path like history/private/custom.bin) must be caught because the two
        # canonical exclusions are no longer the final rules.
        files = {
            ".dockerignore": "**\nold_argue\nold_argue/**\n!old_argue/history/private/custom.bin\n",
            "platform/transport/h.go": "package t\n",
        }
        errors = self.run_check(files)
        self.assertTrue(any(".dockerignore" in e and "old_argue" in e for e in errors), errors)

    def test_dockerfile_json_copy_archive_rejected(self):
        files = {
            "deploy/Dockerfile": 'FROM x\nCOPY ["old_argue/", "/archive/"]\n',
            "platform/transport/h.go": "package t\n",
        }
        errors = self.run_check(files)
        self.assertTrue(any("Dockerfile" in e and "old_argue" in e for e in errors), errors)

    def test_dockerignore_web_negation_before_archive_rules_not_false_positive(self):
        # A negation restricted to web/** placed *before* the archive exclusions
        # cannot re-include the archive (the archive rules come last).
        files = {
            ".dockerignore": "**\n!web/**\nold_argue\nold_argue/**\n",
            "platform/transport/h.go": "package t\n",
        }
        self.assertEqual(self.run_check(files), [])


if __name__ == "__main__":
    unittest.main(verbosity=2)
