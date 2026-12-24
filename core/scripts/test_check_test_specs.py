#!/usr/bin/env python3
"""Unit tests for scripts/check_test_specs.py."""

from __future__ import annotations

from pathlib import Path
import tempfile
import textwrap
import unittest

import check_test_specs as gate


class CheckTestSpecsTests(unittest.TestCase):
    def test_real_repository_specs_pass(self) -> None:
        errors, summary = gate.check_test_specs(gate.ROOT)
        self.assertEqual(errors, [], f"unexpected real repo errors: {errors}")
        self.assertEqual(summary["principles_registered"], 12)
        self.assertEqual(summary["invariants_registered"], 11)
        self.assertGreaterEqual(summary["specs_enforced"], 9)
        self.assertGreaterEqual(summary["anchors_verified"], 30)

    def _make_minimal_workspace(self, tmp: Path, extra_spec_yaml: str = "") -> Path:
        core = tmp / "core"
        (core / "testing" / "specs").mkdir(parents=True)
        (core / "testing" / "evals").mkdir(parents=True)
        (core / "scripts").mkdir(parents=True)
        (core / "pkg" / "alpha").mkdir(parents=True)

        (core / "pkg" / "alpha" / "alpha_test.go").write_text(
            textwrap.dedent(
                """\
                package alpha

                import "testing"

                func TestAlphaPositive(t *testing.T) {}
                func TestAlphaNegativeReject(t *testing.T) {}
                // func TestCommentedOutGhost(t *testing.T) {}
                const fakeLiteral = "func TestLiteralGhost(t *testing.T) {}"
                """
            ),
            encoding="utf-8",
        )
        (core / "scripts" / "verify-demo.mjs").write_text("// playwright suite\n", encoding="utf-8")
        (core / "web" / "src" / "__tests__").mkdir(parents=True)
        (core / "web" / "src" / "__tests__" / "demo.test.ts").write_text(
            "import { it } from 'node:test'\nit('works', () => {})\n",
            encoding="utf-8",
        )
        (core / "web" / "src" / "__tests__" / "commented.test.ts").write_text(
            "// it('commented out', () => {})\n",
            encoding="utf-8",
        )
        (core / "testing" / "evals" / "demo.yaml").write_text(
            "eval_cases:\n  - id: EV-DEMO-01\n",
            encoding="utf-8",
        )

        principles_block = "\n".join(
            f"  - id: T{i:02d}\n    name: 原则{i:02d}" for i in range(1, 13)
        )
        invariants_block = "\n".join(
            f"  - id: INV-{i:02d}\n    name: 不变量{i:02d}" for i in range(1, 12)
        )
        all_prins = "[" + ", ".join(f"T{i:02d}" for i in range(1, 13)) + "]"
        all_invs = "[" + ", ".join(f"INV-{i:02d}" for i in range(1, 12)) + "]"

        base_yaml = (
            'schema_version: "1.0"\n'
            "principles:\n"
            f"{principles_block}\n"
            "invariants:\n"
            f"{invariants_block}\n"
            "specs:\n"
            "  - id: AC-TEST-BASE\n"
            "    requirement: REQ-001\n"
            "    acceptance_criteria: 正反路径均精确可判定\n"
            "    category: unit\n"
            "    status: enforced\n"
            f"    principles: {all_prins}\n"
            f"    invariants: {all_invs}\n"
            "    positive_tests:\n"
            "      - go:pkg/alpha:TestAlphaPositive\n"
            "      - playwright:scripts/verify-demo.mjs\n"
            "      - web:web/src/__tests__/demo.test.ts\n"
            "      - eval:testing/evals/demo.yaml:EV-DEMO-01\n"
            "    negative_tests:\n"
            "      - go:pkg/alpha:TestAlphaNegativeReject\n"
        )
        if extra_spec_yaml:
            extra_spec_yaml = textwrap.indent(textwrap.dedent(extra_spec_yaml), "  ")
        (core / "testing" / "specs" / "invariants.yaml").write_text(
            base_yaml + extra_spec_yaml,
            encoding="utf-8",
        )
        return core

    def test_minimal_workspace_passes(self) -> None:
        with tempfile.TemporaryDirectory() as td:
            core = self._make_minimal_workspace(Path(td))
            errors, summary = gate.check_test_specs(core)
            self.assertEqual(errors, [])
            self.assertEqual(summary["anchors_verified"], 5)

    def test_enforced_spec_requires_negative_tests_t02(self) -> None:
        extra = textwrap.dedent(
            """\
              - id: AC-MISSING-NEG
                requirement: REQ-002
                acceptance_criteria: 缺少反向用例必须报错
                category: unit
                status: enforced
                principles: [T01, T02]
                invariants: [INV-01]
                positive_tests:
                  - go:pkg/alpha:TestAlphaPositive
                negative_tests: []
            """
        )
        with tempfile.TemporaryDirectory() as td:
            core = self._make_minimal_workspace(Path(td), extra)
            errors, _ = gate.check_test_specs(core)
            self.assertTrue(any("AC-MISSING-NEG" in e and "negative_tests" in e for e in errors), errors)

    def test_commented_out_or_string_literal_go_test_is_rejected(self) -> None:
        extra = textwrap.dedent(
            """\
              - id: AC-GHOST-FUNC
                requirement: REQ-003
                acceptance_criteria: 注释或字符串中的伪测试函数不能通过门禁
                category: unit
                status: enforced
                principles: [T01, T02]
                invariants: [INV-01]
                positive_tests:
                  - go:pkg/alpha:TestCommentedOutGhost
                negative_tests:
                  - go:pkg/alpha:TestLiteralGhost
            """
        )
        with tempfile.TemporaryDirectory() as td:
            core = self._make_minimal_workspace(Path(td), extra)
            errors, _ = gate.check_test_specs(core)
            self.assertTrue(any("TestCommentedOutGhost" in e for e in errors), errors)
            self.assertTrue(any("TestLiteralGhost" in e for e in errors), errors)

    def test_missing_eval_case_and_playwright_script_rejected(self) -> None:
        extra = textwrap.dedent(
            """\
              - id: AC-BROKEN-REFS
                requirement: REQ-004
                acceptance_criteria: 缺失评测用例或脚本必须阻断
                category: e2e
                status: enforced
                principles: [T01, T02]
                invariants: [INV-08]
                positive_tests:
                  - eval:testing/evals/demo.yaml:EV-NON-EXISTENT
                negative_tests:
                  - playwright:scripts/verify-missing.mjs
                  - web:web/src/__tests__/commented.test.ts
            """
        )
        with tempfile.TemporaryDirectory() as td:
            core = self._make_minimal_workspace(Path(td), extra)
            errors, _ = gate.check_test_specs(core)
            self.assertTrue(any("EV-NON-EXISTENT" in e for e in errors), errors)
            self.assertTrue(any("verify-missing.mjs" in e for e in errors), errors)
            self.assertTrue(any("commented.test.ts" in e and "no executable" in e for e in errors), errors)

    def test_gap_tracked_requires_reason_and_remediation(self) -> None:
        extra = textwrap.dedent(
            """\
              - id: AC-SILENT-GAP
                requirement: REQ-005
                acceptance_criteria: 未说明原因的缺口条目不可静默放行
                category: integration
                status: gap_tracked
                principles: [T01]
                invariants: [INV-10]
                positive_tests: []
                negative_tests: []
            """
        )
        with tempfile.TemporaryDirectory() as td:
            core = self._make_minimal_workspace(Path(td), extra)
            errors, _ = gate.check_test_specs(core)
            self.assertTrue(any("AC-SILENT-GAP" in e and "gap_reason" in e for e in errors), errors)
            self.assertTrue(any("AC-SILENT-GAP" in e and "remediation_target" in e for e in errors), errors)

    def test_unmapped_invariant_is_rejected(self) -> None:
        with tempfile.TemporaryDirectory() as td:
            core = self._make_minimal_workspace(Path(td))
            spec_file = core / "testing" / "specs" / "invariants.yaml"
            content = spec_file.read_text(encoding="utf-8").replace(", INV-11]", "]")
            spec_file.write_text(content, encoding="utf-8")
            errors, _ = gate.check_test_specs(core)
            self.assertTrue(any("INV-11" in e and "0 mapped AC specs" in e for e in errors), errors)


if __name__ == "__main__":
    unittest.main()
