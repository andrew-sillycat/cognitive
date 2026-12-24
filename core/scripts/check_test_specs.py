#!/usr/bin/env python3
"""Verify Cognitive test specification assets, T01-T12 principles, INV-01-INV-11
domain invariants, T02 positive/negative test pairing, and live code anchors.

Uses Python 3 stdlib only so it runs identically in local dev, Docker builds,
and minimal CI runners without third-party packages.
"""

from __future__ import annotations

import argparse
import json
from pathlib import Path
import re
import subprocess
import sys
from typing import Any


ROOT = Path(__file__).resolve().parents[1]

REQUIRED_PRINCIPLES = tuple(f"T{i:02d}" for i in range(1, 13))
REQUIRED_INVARIANTS = tuple(f"INV-{i:02d}" for i in range(1, 12))
VALID_CATEGORIES = ("unit", "integration", "contract", "e2e", "security", "performance")
CATEGORY_TARGETS = {
    "unit": ("单元测试", 50.0),
    "integration": ("集成测试", 20.0),
    "contract": ("接口契约测试", 10.0),
    "e2e": ("E2E 端到端测试", 10.0),
    "security": ("安全与权限测试", 5.0),
    "performance": ("性能测试", 5.0),
}
VALID_STATUSES = ("enforced", "gap_tracked")
AC_ID_RE = re.compile(r"^AC-[A-Z0-9][A-Z0-9-]*$")
GO_FUNC_NAME_RE = re.compile(r"^(?:Test|Benchmark|Fuzz)[A-Za-z0-9_]+$")


def _strip_yaml_comment(line: str) -> str:
    out: list[str] = []
    quote: str | None = None
    i = 0
    n = len(line)
    while i < n:
        ch = line[i]
        if quote:
            out.append(ch)
            if ch == quote:
                quote = None
            elif ch == "\\" and quote == '"' and i + 1 < n:
                out.append(line[i + 1])
                i += 1
        elif ch in ("'", '"'):
            quote = ch
            out.append(ch)
        elif ch == "#" and (i == 0 or line[i - 1].isspace()):
            break
        else:
            out.append(ch)
        i += 1
    return "".join(out).rstrip()


def _parse_scalar(raw: str, lineno: int) -> Any:
    s = raw.strip()
    if not s:
        return ""
    if s.startswith("[") and s.endswith("]"):
        inner = s[1:-1].strip()
        if not inner:
            return []
        parts: list[str] = []
        buf: list[str] = []
        quote: str | None = None
        for ch in inner:
            if quote:
                buf.append(ch)
                if ch == quote:
                    quote = None
            elif ch in ("'", '"'):
                quote = ch
                buf.append(ch)
            elif ch == ",":
                parts.append("".join(buf).strip())
                buf = []
            else:
                buf.append(ch)
        if quote is not None:
            raise ValueError(f"line {lineno}: unterminated quote in list {raw!r}")
        if buf:
            parts.append("".join(buf).strip())
        return [_parse_scalar(p, lineno) for p in parts if p]
    if (s.startswith('"') and s.endswith('"')) or (s.startswith("'") and s.endswith("'")):
        if len(s) < 2:
            raise ValueError(f"line {lineno}: malformed quoted scalar {raw!r}")
        return s[1:-1]
    if any(ch in s for ch in ('"', "'", "[", "]")):
        raise ValueError(f"line {lineno}: unbalanced quotes or brackets in {raw!r}")
    return s


def parse_spec_yaml(text: str, source: str = "<yaml>") -> dict[str, Any]:
    """Parse the strict YAML subset used by core/testing/specs/*.yaml.

    Supports top-level key/value scalars and top-level lists of mapping objects
    whose values are scalars, inline lists `[a, b]`, or indented `- item` string
    lists. Fails closed with a ValueError on unsupported or malformed syntax.
    """
    cleaned: list[tuple[int, int, str]] = []
    for idx, raw in enumerate(text.splitlines(), start=1):
        if "\t" in raw:
            raise ValueError(f"{source}:{idx}: tabs are not allowed in YAML")
        stripped = _strip_yaml_comment(raw)
        if not stripped.strip():
            continue
        indent = len(stripped) - len(stripped.lstrip(" "))
        cleaned.append((idx, indent, stripped.strip()))

    doc: dict[str, Any] = {}
    i = 0
    n = len(cleaned)
    while i < n:
        lineno, indent, content = cleaned[i]
        if indent != 0:
            raise ValueError(f"{source}:{lineno}: unexpected top-level indent {indent}")
        if ":" not in content:
            raise ValueError(f"{source}:{lineno}: expected key: value, got {content!r}")
        key, rest = content.split(":", 1)
        key = key.strip()
        rest = rest.strip()
        if not key:
            raise ValueError(f"{source}:{lineno}: empty key")
        if rest:
            doc[key] = _parse_scalar(rest, lineno)
            i += 1
            continue

        # Block sequence of dicts under `key:`
        items: list[dict[str, Any]] = []
        i += 1
        if i >= n or cleaned[i][1] == 0:
            doc[key] = items
            continue
        list_indent = cleaned[i][1]
        while i < n and cleaned[i][1] >= list_indent:
            lno, ind, line = cleaned[i]
            if ind != list_indent or not (line == "-" or line.startswith("- ")):
                raise ValueError(
                    f"{source}:{lno}: expected list item at indent {list_indent}, got {line!r}"
                )
            entry: dict[str, Any] = {}
            after_dash = line[1:].strip()
            i += 1
            field_indent: int | None = None
            if after_dash:
                if ":" not in after_dash:
                    raise ValueError(f"{source}:{lno}: expected mapping field in list item")
                fk, fv = after_dash.split(":", 1)
                fk = fk.strip()
                fv = fv.strip()
                field_indent = ind + 2
                if fv:
                    entry[fk] = _parse_scalar(fv, lno)
                else:
                    sub_list, i = _consume_string_list(cleaned, i, field_indent, source)
                    entry[fk] = sub_list

            while i < n and cleaned[i][1] > list_indent:
                flno, find, fline = cleaned[i]
                if field_indent is None:
                    field_indent = find
                if find != field_indent:
                    raise ValueError(
                        f"{source}:{flno}: inconsistent field indent {find} (expected {field_indent})"
                    )
                if ":" not in fline:
                    raise ValueError(f"{source}:{flno}: expected key: value, got {fline!r}")
                fk, fv = fline.split(":", 1)
                fk = fk.strip()
                fv = fv.strip()
                i += 1
                if fv:
                    entry[fk] = _parse_scalar(fv, flno)
                else:
                    sub_list, i = _consume_string_list(cleaned, i, field_indent, source)
                    entry[fk] = sub_list
            items.append(entry)
        doc[key] = items
    return doc


def _consume_string_list(
    cleaned: list[tuple[int, int, str]],
    i: int,
    parent_indent: int,
    source: str,
) -> tuple[list[str], int]:
    values: list[str] = []
    n = len(cleaned)
    if i >= n or cleaned[i][1] <= parent_indent:
        return values, i
    sub_indent = cleaned[i][1]
    while i < n and cleaned[i][1] >= sub_indent:
        lno, ind, line = cleaned[i]
        if ind != sub_indent or not line.startswith("- "):
            raise ValueError(
                f"{source}:{lno}: expected '- value' at indent {sub_indent}, got {line!r}"
            )
        val = _parse_scalar(line[2:].strip(), lno)
        if not isinstance(val, str) or not val:
            raise ValueError(f"{source}:{lno}: test anchor must be a non-empty string")
        values.append(val)
        i += 1
    return values, i


def strip_go_code_literals_and_comments(text: str) -> str:
    """Strip Go line/block comments and string/raw/rune contents so commented-out
    or string-quoted `func Test...` declarations are never matched as real tests."""
    out: list[str] = []
    i = 0
    n = len(text)
    while i < n:
        c = text[i]
        if c == "/" and i + 1 < n and text[i + 1] == "/":
            j = text.find("\n", i)
            if j == -1:
                break
            out.append("\n")
            i = j + 1
        elif c == "/" and i + 1 < n and text[i + 1] == "*":
            j = text.find("*/", i + 2)
            if j == -1:
                break
            out.extend("\n" for ch in text[i : j + 2] if ch == "\n")
            i = j + 2
        elif c == '"':
            out.append('""')
            i += 1
            while i < n and text[i] != '"':
                if text[i] == "\\" and i + 1 < n:
                    i += 2
                else:
                    i += 1
            i = min(i + 1, n)
        elif c == "`":
            out.append("``")
            j = text.find("`", i + 1)
            if j == -1:
                break
            out.extend("\n" for ch in text[i + 1 : j] if ch == "\n")
            i = j + 1
        elif c == "'":
            out.append("''")
            i += 1
            while i < n and text[i] != "'":
                if text[i] == "\\" and i + 1 < n:
                    i += 2
                else:
                    i += 1
            i = min(i + 1, n)
        else:
            out.append(c)
            i += 1
    return "".join(out)


def _discover_go_test_funcs(pkg_dir: Path, cache: dict[Path, set[str]]) -> set[str]:
    if pkg_dir in cache:
        return cache[pkg_dir]
    funcs: set[str] = set()
    if pkg_dir.is_dir():
        decl_re = re.compile(r"^func\s+((?:Test|Benchmark|Fuzz)[A-Za-z0-9_]+)\s*\(", re.M)
        for go_file in sorted(pkg_dir.glob("*_test.go")):
            raw = go_file.read_text(encoding="utf-8", errors="replace")
            stripped = strip_go_code_literals_and_comments(raw)
            funcs.update(decl_re.findall(stripped))
    cache[pkg_dir] = funcs
    return funcs


def _discover_eval_case_ids(eval_file: Path, cache: dict[Path, set[str]]) -> set[str]:
    if eval_file in cache:
        return cache[eval_file]
    ids: set[str] = set()
    if eval_file.is_file():
        id_re = re.compile(r"^\s*-\s*id:\s*([A-Za-z0-9_-]+)\s*$")
        for raw in eval_file.read_text(encoding="utf-8", errors="replace").splitlines():
            line = _strip_yaml_comment(raw)
            m = id_re.match(line)
            if m:
                ids.add(m.group(1))
    cache[eval_file] = ids
    return ids


def _verify_anchor(
    anchor: str,
    spec_id: str,
    core_root: Path,
    go_cache: dict[Path, set[str]],
    eval_cache: dict[Path, set[str]],
) -> str | None:
    if ":" not in anchor:
        return f"{spec_id}: invalid anchor syntax {anchor!r} (expected kind:target)"
    kind, rest = anchor.split(":", 1)
    if kind == "go":
        if ":" not in rest:
            return f"{spec_id}: go anchor {anchor!r} must be go:<pkg_dir>:<TestOrBenchmarkFunc>"
        rel_pkg, fn_name = rest.rsplit(":", 1)
        if not rel_pkg or ".." in Path(rel_pkg).parts:
            return f"{spec_id}: unsafe go package path in {anchor!r}"
        if not GO_FUNC_NAME_RE.match(fn_name):
            return f"{spec_id}: invalid Go test/benchmark identifier {fn_name!r} in {anchor!r}"
        pkg_dir = core_root / rel_pkg
        if not pkg_dir.is_dir():
            return f"{spec_id}: go package directory does not exist: {rel_pkg}"
        funcs = _discover_go_test_funcs(pkg_dir, go_cache)
        if fn_name not in funcs:
            return f"{spec_id}: Go test function {fn_name!r} not found in {rel_pkg}/*_test.go"
        return None

    if kind == "playwright":
        if not rest or ".." in Path(rest).parts:
            return f"{spec_id}: invalid playwright script path in {anchor!r}"
        script_path = core_root / rest
        if not script_path.is_file():
            return f"{spec_id}: Playwright script not found: {rest}"
        return None

    if kind == "eval":
        if ":" not in rest:
            return f"{spec_id}: eval anchor {anchor!r} must be eval:<yaml_path>:<CASE_ID>"
        rel_yaml, case_id = rest.rsplit(":", 1)
        if not rel_yaml or ".." in Path(rel_yaml).parts or not case_id:
            return f"{spec_id}: malformed eval anchor {anchor!r}"
        yaml_path = core_root / rel_yaml
        if not yaml_path.is_file():
            return f"{spec_id}: eval suite file not found: {rel_yaml}"
        ids = _discover_eval_case_ids(yaml_path, eval_cache)
        if case_id not in ids:
            return f"{spec_id}: eval case {case_id!r} not found in {rel_yaml}"
        return None

    if kind == "web":
        if not rest or ".." in Path(rest).parts or not rest.endswith((".test.ts", ".test.mts", ".test.mjs")):
            return f"{spec_id}: invalid web unit test path in {anchor!r}"
        test_path = core_root / rest
        if not test_path.is_file():
            return f"{spec_id}: web unit test file not found: {rest}"
        stripped = strip_go_code_literals_and_comments(test_path.read_text(encoding="utf-8", errors="replace"))
        if not re.search(r"\b(?:it|test)\s*\(", stripped):
            return f"{spec_id}: web unit test file {rest} contains no executable it()/test() cases"
        return None

    if kind == "solution":
        if not rest or ".." in Path(rest).parts:
            return f"{spec_id}: invalid solution test path in {anchor!r}"
        repo_root = core_root.parent
        solutions_root = repo_root / "solutions"
        # Standalone core-only Docker build contexts do not mount ../solutions.
        if solutions_root.is_dir() and not (repo_root / rest).is_file():
            return f"{spec_id}: solution acceptance file not found: {rest}"
        return None

    return f"{spec_id}: unsupported anchor kind {kind!r} in {anchor!r}"


def check_test_specs(core_root: Path) -> tuple[list[str], dict[str, Any]]:
    errors: list[str] = []
    specs_dir = core_root / "testing" / "specs"
    summary: dict[str, Any] = {
        "spec_files": 0,
        "principles_registered": 0,
        "invariants_registered": 0,
        "specs_total": 0,
        "specs_enforced": 0,
        "specs_gap_tracked": 0,
        "anchors_verified": 0,
    }
    if not specs_dir.is_dir():
        return [f"missing test specifications directory: {specs_dir}"], summary

    yaml_files = sorted(specs_dir.glob("*.yaml"))
    if not yaml_files:
        return [f"no *.yaml specification files found in {specs_dir}"], summary

    summary["spec_files"] = len(yaml_files)
    registered_principles: set[str] = set()
    registered_invariants: set[str] = set()
    seen_spec_ids: set[str] = set()
    all_specs: list[tuple[str, dict[str, Any]]] = []

    for yf in yaml_files:
        rel_name = str(yf.relative_to(core_root))
        try:
            doc = parse_spec_yaml(yf.read_text(encoding="utf-8"), source=rel_name)
        except ValueError as exc:
            errors.append(str(exc))
            continue

        for p in doc.get("principles", []) or []:
            if not isinstance(p, dict) or not p.get("id") or not p.get("name"):
                errors.append(f"{rel_name}: each principle entry requires id and name")
                continue
            pid = str(p["id"])
            if pid in registered_principles:
                errors.append(f"{rel_name}: duplicate principle id {pid}")
            registered_principles.add(pid)

        for inv in doc.get("invariants", []) or []:
            if not isinstance(inv, dict) or not inv.get("id") or not inv.get("name"):
                errors.append(f"{rel_name}: each invariant entry requires id and name")
                continue
            iid = str(inv["id"])
            if iid in registered_invariants:
                errors.append(f"{rel_name}: duplicate invariant id {iid}")
            registered_invariants.add(iid)

        raw_specs = doc.get("specs", [])
        if not isinstance(raw_specs, list):
            errors.append(f"{rel_name}: 'specs' must be a list")
            continue
        for sp in raw_specs:
            if not isinstance(sp, dict):
                errors.append(f"{rel_name}: malformed spec entry {sp!r}")
                continue
            all_specs.append((rel_name, sp))

    missing_principles = [p for p in REQUIRED_PRINCIPLES if p not in registered_principles]
    if missing_principles:
        errors.append(f"missing required DinTal design principles: {', '.join(missing_principles)}")

    missing_invariants = [i for i in REQUIRED_INVARIANTS if i not in registered_invariants]
    if missing_invariants:
        errors.append(f"missing required domain invariants: {', '.join(missing_invariants)}")

    summary["principles_registered"] = len(registered_principles)
    summary["invariants_registered"] = len(registered_invariants)
    summary["specs_total"] = len(all_specs)

    if not all_specs:
        errors.append("no AC-* test specification entries declared")
        return errors, summary

    covered_principles: set[str] = set()
    covered_invariants: set[str] = set()
    go_cache: dict[Path, set[str]] = {}
    eval_cache: dict[Path, set[str]] = {}

    for rel_name, sp in all_specs:
        sid = str(sp.get("id", "")).strip()
        if not sid or not AC_ID_RE.match(sid):
            errors.append(f"{rel_name}: invalid or missing spec id {sid!r} (expected AC-*)")
            continue
        if sid in seen_spec_ids:
            errors.append(f"{rel_name}: duplicate spec id {sid}")
        seen_spec_ids.add(sid)

        if not str(sp.get("requirement", "")).strip():
            errors.append(f"{sid}: missing requirement reference (T01)")
        if not str(sp.get("acceptance_criteria", "")).strip():
            errors.append(f"{sid}: missing acceptance_criteria (T01/T06)")

        cat = str(sp.get("category", "")).strip()
        if cat not in VALID_CATEGORIES:
            errors.append(f"{sid}: invalid category {cat!r}; expected one of {VALID_CATEGORIES}")

        status = str(sp.get("status", "")).strip()
        if status not in VALID_STATUSES:
            errors.append(f"{sid}: invalid status {status!r}; expected one of {VALID_STATUSES}")
        elif status == "enforced":
            summary["specs_enforced"] += 1
        else:
            summary["specs_gap_tracked"] += 1

        prins = sp.get("principles")
        if not isinstance(prins, list) or not prins:
            errors.append(f"{sid}: principles must be a non-empty list")
        else:
            for pid in prins:
                if pid not in registered_principles:
                    errors.append(f"{sid}: unknown principle reference {pid!r}")
                else:
                    covered_principles.add(pid)

        invs = sp.get("invariants")
        if not isinstance(invs, list) or not invs:
            errors.append(f"{sid}: invariants must be a non-empty list")
        else:
            for iid in invs:
                if iid not in registered_invariants:
                    errors.append(f"{sid}: unknown invariant reference {iid!r}")
                else:
                    covered_invariants.add(iid)

        pos = sp.get("positive_tests", [])
        neg = sp.get("negative_tests", [])
        if not isinstance(pos, list) or not isinstance(neg, list):
            errors.append(f"{sid}: positive_tests and negative_tests must be lists")
            continue

        if status == "enforced":
            if not pos:
                errors.append(f"{sid}: enforced spec must have >= 1 positive_tests anchor (T02)")
            if not neg:
                errors.append(f"{sid}: enforced spec must have >= 1 negative_tests anchor (T02)")
        elif status == "gap_tracked":
            if not str(sp.get("gap_reason", "")).strip():
                errors.append(f"{sid}: gap_tracked spec must declare non-empty gap_reason")
            if not str(sp.get("remediation_target", "")).strip():
                errors.append(f"{sid}: gap_tracked spec must declare non-empty remediation_target")

        for anchor in [*pos, *neg]:
            err = _verify_anchor(str(anchor), sid, core_root, go_cache, eval_cache)
            if err:
                errors.append(err)
            else:
                summary["anchors_verified"] += 1

    uncovered_invs = [i for i in REQUIRED_INVARIANTS if i in registered_invariants and i not in covered_invariants]
    if uncovered_invs:
        errors.append(f"domain invariants with 0 mapped AC specs: {', '.join(uncovered_invs)}")

    uncovered_prins = [p for p in REQUIRED_PRINCIPLES if p in registered_principles and p not in covered_principles]
    if uncovered_prins:
        errors.append(f"design principles never practiced in any AC spec: {', '.join(uncovered_prins)}")

    return errors, summary


def collect_live_pyramid_distribution(core_root: Path) -> dict[str, Any]:
    """Scan core Go tests and Playwright verification scripts to measure live
    category distribution against the 50/20/10/10/5/5 target pyramid."""
    skip = {"node_modules", "dist", "bin", ".git", ".gocache", "vendor", "target"}
    fn_re = re.compile(r"^func\s+(Test|Benchmark|Fuzz)([A-Za-z0-9_]+)\s*\(", re.M)
    sec_kw = re.compile(
        r"(Auth|Perm|Tenant|Forbid|Deny|Denied|Unauth|CrossTenant|Scope|Isolation|"
        r"RBAC|SoD|Approval|Guard|Redline|Privilege|ReadOnly|Checker|Maker|Tamper|RejectUndeclared)",
        re.I,
    )
    counts = {k: 0 for k in VALID_CATEGORIES}

    for go_file in sorted(core_root.rglob("*_test.go")):
        rel_parts = go_file.relative_to(core_root).parts
        if any(part in skip or part.startswith(".") for part in rel_parts):
            continue
        if rel_parts and rel_parts[0] == "web":
            continue
        rel = "/".join(rel_parts)
        raw = go_file.read_text(encoding="utf-8", errors="replace")
        stripped = strip_go_code_literals_and_comments(raw)
        uses_db = (
            ("testsupabase" in raw)
            or ("sqlstore" in raw)
            or ("supabase.Open" in raw)
            or ("integration" in rel)
        )
        is_transport = (
            rel.startswith("platform/transport/")
            or rel.startswith("testing/contracts/")
            or "contract" in go_file.name
        )
        is_e2e_go = rel.startswith("testing/e2e/") or rel.startswith("cmd/cognitive/")

        for m in fn_re.finditer(stripped):
            kind, name = m.group(1), m.group(2)
            if kind == "Benchmark":
                counts["performance"] += 1
            elif sec_kw.search(name) or "undeclared_action" in go_file.name or "case_guard" in go_file.name:
                counts["security"] += 1
            elif is_e2e_go:
                counts["e2e"] += 1
            elif is_transport:
                counts["contract"] += 1
            elif uses_db or rel.startswith("testing/integration/") or rel.startswith("internal/integration/"):
                counts["integration"] += 1
            else:
                counts["unit"] += 1

    pw_scripts = sorted((core_root / "scripts").glob("verify-*.mjs"))
    counts["e2e"] += len(pw_scripts)

    web_unit_cases = 0
    web_src = core_root / "web" / "src"
    if web_src.is_dir():
        web_it_re = re.compile(r"\b(?:it|test)\s*\(")
        for ts_test in sorted(web_src.rglob("*.test.ts")):
            rel_parts = ts_test.relative_to(core_root).parts
            if any(part in skip or part.startswith(".") for part in rel_parts):
                continue
            stripped = strip_go_code_literals_and_comments(
                ts_test.read_text(encoding="utf-8", errors="replace")
            )
            web_unit_cases += len(web_it_re.findall(stripped))
    counts["unit"] += web_unit_cases

    total = max(1, sum(counts.values()))

    git_commit = "unknown"
    try:
        res = subprocess.run(
            ["git", "rev-parse", "--short", "HEAD"],
            cwd=core_root,
            capture_output=True,
            text=True,
            timeout=3,
            check=False,
        )
        if res.returncode == 0 and res.stdout.strip():
            git_commit = res.stdout.strip()
    except Exception:
        pass

    breakdown = {}
    for key in VALID_CATEGORIES:
        label, target_pct = CATEGORY_TARGETS[key]
        actual_pct = round(counts[key] / total * 100, 1)
        breakdown[key] = {
            "label": label,
            "count": counts[key],
            "share_pct": actual_pct,
            "target_pct": target_pct,
            "delta_pct": round(actual_pct - target_pct, 1),
        }

    return {
        "git_commit": git_commit,
        "total_executable_cases": sum(counts.values()),
        "web_unit_cases": web_unit_cases,
        "playwright_suites": len(pw_scripts),
        "categories": breakdown,
    }


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description="Verify Cognitive test specification assets.")
    parser.add_argument("--root", type=Path, default=ROOT, help="Path to core directory")
    parser.add_argument("--summary", action="store_true", help="Print 6-category test pyramid distribution")
    parser.add_argument("--json", action="store_true", help="Emit JSON report")
    args = parser.parse_args(argv)

    core_root = args.root.resolve()
    errors, summary = check_test_specs(core_root)
    pyramid = collect_live_pyramid_distribution(core_root) if (args.summary or args.json) else None

    if args.json:
        payload = {"ok": not errors, "errors": errors, "specs": summary}
        if pyramid is not None:
            payload["pyramid"] = pyramid
        print(json.dumps(payload, ensure_ascii=False, indent=2))
        return 1 if errors else 0

    if errors:
        for err in errors:
            print(f"test-specs error: {err}", file=sys.stderr)
        return 1

    print(
        f"test-specs check passed: {summary['specs_total']} AC specs "
        f"({summary['specs_enforced']} enforced, {summary['specs_gap_tracked']} gap_tracked), "
        f"{summary['invariants_registered']}/11 domain invariants mapped, "
        f"{summary['anchors_verified']} code anchors verified"
    )

    if pyramid is not None:
        print(
            f"\n[Cognitive Core 测试类型分布 · commit {pyramid['git_commit']} · "
            f"共 {pyramid['total_executable_cases']} 项]"
        )
        for key in VALID_CATEGORIES:
            item = pyramid["categories"][key]
            print(
                f"  {item['label']:<10s}: {item['count']:4d} ({item['share_pct']:5.1f}%) "
                f"| 目标 {item['target_pct']:4.1f}% | 偏差 {item['delta_pct']:+5.1f}%"
            )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
