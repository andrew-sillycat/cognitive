#!/usr/bin/env python3
"""Reject legacy product boundaries from the current Cognitive source tree."""

from __future__ import annotations

from pathlib import Path
import sys


ROOT = Path(__file__).resolve().parents[1]

# The retired transitional compatibility monolith. After the compatibility
# layer is deleted, no current source root may import it or any of its
# sub-packages.
COGNITIVE_PKG = "dintal.io/harvest/cognitive"

_HEX = set("0123456789abcdefABCDEF")
_OCTAL = set("01234567")

# Go simple escape sequences (spec: \a \b \f \n \r \t \v \\ \' \").
_SIMPLE_ESCAPES = {
    "a": "\a", "b": "\b", "f": "\f", "n": "\n", "r": "\r",
    "t": "\t", "v": "\v", "\\": "\\", "'": "'", '"': '"',
}


def _escape_span(text: str, i: int) -> int:
    """Return the number of chars consumed by an escape sequence starting at
    ``text[i]`` (a backslash). Used only to advance a scanner past an escape;
    a malformed escape yields a conservative span so scanning never stalls."""
    n = len(text)
    if i + 1 >= n:
        return 1
    c = text[i + 1]
    if c in _SIMPLE_ESCAPES:
        return 2
    if c == "x" and i + 3 < n and text[i + 2] in _HEX and text[i + 3] in _HEX:
        return 4
    if c == "u" and i + 5 < n and all(ch in _HEX for ch in text[i + 2:i + 6]):
        return 6
    if c == "U" and i + 9 < n and all(ch in _HEX for ch in text[i + 2:i + 10]):
        return 10
    if c in _OCTAL and i + 3 < n and all(ch in _OCTAL for ch in text[i + 1:i + 4]):
        return 4
    return 2


def _decode_go_literal(tok: str) -> str | None:
    """Decode a Go string literal with Go semantics (strconv.Unquote rules).

    Returns the decoded value, or None if the literal is not a valid Go string
    literal. Raw literals discard carriage returns per the Go spec; interpreted
    literals decode standard escapes, 3-digit octal, \\xHH, \\uHHHH and
    \\UHHHHHHHH. An invalid escape makes the whole literal non-decodable rather
    than treating it as a valid path."""
    if len(tok) < 2:
        return None
    if tok[0] == "`" and tok[-1] == "`":
        return tok[1:-1].replace("\r", "")
    if tok[0] != '"' or tok[-1] != '"':
        return None
    body = tok[1:-1]
    out: list[str] = []
    i = 0
    n = len(body)
    while i < n:
        c = body[i]
        if c != "\\":
            out.append(c)
            i += 1
            continue
        if i + 1 >= n:
            return None  # trailing backslash
        e = body[i + 1]
        if e in _SIMPLE_ESCAPES:
            out.append(_SIMPLE_ESCAPES[e])
            i += 2
        elif e == "x":
            if i + 3 < n and body[i + 2] in _HEX and body[i + 3] in _HEX:
                out.append(chr(int(body[i + 2:i + 4], 16)))
                i += 4
            else:
                return None
        elif e == "u":
            if i + 5 < n and all(ch in _HEX for ch in body[i + 2:i + 6]):
                cp = int(body[i + 2:i + 6], 16)
                if 0xD800 <= cp <= 0xDFFF:
                    return None  # surrogates are not valid code points
                out.append(chr(cp))
                i += 6
            else:
                return None
        elif e == "U":
            if i + 9 < n and all(ch in _HEX for ch in body[i + 2:i + 10]):
                cp = int(body[i + 2:i + 10], 16)
                if cp > 0x10FFFF or 0xD800 <= cp <= 0xDFFF:
                    return None
                out.append(chr(cp))
                i += 10
            else:
                return None
        elif e in _OCTAL:
            if i + 3 < n and all(ch in _OCTAL for ch in body[i + 1:i + 4]):
                v = int(body[i + 1:i + 4], 8)
                if v > 255:
                    return None
                out.append(chr(v))
                i += 4
            else:
                return None
        else:
            return None
    return "".join(out)


def _tokenize(text: str) -> list[tuple[str, str]]:
    """Split Go source into (kind, value) tokens, dropping whitespace/comments.

    Kinds: "ident", "string", "rune", "punct". String tokens include their
    quotes (single-line "..." or raw `...`). Rune literals ('...') are consumed
    whole so a `"` inside one cannot start a string scan. Comments are skipped
    so prose and non-import string literals never surface as import candidates.
    """
    tokens: list[tuple[str, str]] = []
    i = 0
    n = len(text)
    while i < n:
        c = text[i]
        if c.isspace():
            i += 1
        elif c == "/" and i + 1 < n and text[i + 1] == "/":
            j = text.find("\n", i)
            i = n if j == -1 else j
        elif c == "/" and i + 1 < n and text[i + 1] == "*":
            j = text.find("*/", i + 2)
            i = n if j == -1 else j + 2
        elif c == '"':
            j = i + 1
            while j < n and text[j] != '"':
                if text[j] == "\\":
                    j += _escape_span(text, j)
                else:
                    j += 1
            j = min(j + 1, n)
            tokens.append(("string", text[i:j]))
            i = j
        elif c == "`":
            j = text.find("`", i + 1)
            j = n if j == -1 else j + 1
            tokens.append(("string", text[i:j]))
            i = j
        elif c == "'":
            j = i + 1
            while j < n and text[j] != "'":
                if text[j] == "\\":
                    j += _escape_span(text, j)
                else:
                    j += 1
            j = min(j + 1, n)
            tokens.append(("rune", text[i:j]))
            i = j
        elif c.isalpha() or c == "_":
            j = i + 1
            while j < n and (text[j].isalnum() or text[j] == "_"):
                j += 1
            tokens.append(("ident", text[i:j]))
            i = j
        else:
            tokens.append(("punct", c))
            i += 1
    return tokens


def go_import_paths(text: str) -> set[str]:
    """Return the set of package paths imported by a Go source file.

    Handles single-line imports, aliased imports, raw-string imports and
    multi-line import blocks. Only strings in import position count: a quoted
    path inside a comment or a plain string literal is ignored.
    """
    tokens = _tokenize(text)
    paths: set[str] = set()
    i = 0
    while i < len(tokens):
        kind, val = tokens[i]
        if kind == "ident" and val == "import":
            i += 1
            if i < len(tokens) and tokens[i][0] == "punct" and tokens[i][1] == "(":
                i += 1
                while i < len(tokens) and not (tokens[i][0] == "punct" and tokens[i][1] == ")"):
                    if tokens[i][0] == "string":
                        decoded = _decode_go_literal(tokens[i][1])
                        if decoded is not None:
                            paths.add(decoded)
                    i += 1
                i += 1  # consume ')'
            else:
                # Optional alias: an identifier or the dot-import marker `.`.
                if i < len(tokens) and (tokens[i][0] == "ident" or (tokens[i][0] == "punct" and tokens[i][1] == ".")):
                    i += 1
                if i < len(tokens) and tokens[i][0] == "string":
                    decoded = _decode_go_literal(tokens[i][1])
                    if decoded is not None:
                        paths.add(decoded)
                    i += 1
        else:
            i += 1
    return paths


def _matches(path: str, prefix: str) -> bool:
    """Match an import path against a package prefix at a segment boundary."""
    return path == prefix or path.startswith(prefix + "/")


def check_layout(root: Path) -> list[str]:
    errors: list[str] = []

    for name in ("backend", "cognitive-app"):
        if (root / name).exists():
            errors.append(f"legacy top-level directory exists: {name}/")

    if (root / "cognitive").exists():
        errors.append("retired cognitive compatibility directory exists: cognitive/")

    forbidden_frontend = root / "web" / "src" / "features"
    if forbidden_frontend.exists():
        errors.append("legacy frontend boundary exists: web/src/features/")

    # Scan current Cognitive source only. Onto-Model is an optional upstream
    # tool and keeps its own backend directory, so it is intentionally outside
    # this set (tools/onto-model is a third-party exception). `backend` is not
    # a valid Cognitive boundary: new code must live under a domain package
    # (platform/foundry/aip/fde) or an entrypoint. The retired `cognitive`
    # compatibility monolith is no longer a source root.
    source_roots = ("ontology", "platform", "foundry", "aip", "fde", "cmd", "internal")

    # Layer-direction rules (docs/2026-10-10-repository-layout-review-for-claude
    # §4): ontology depends on nothing in harvest; foundry never imports aip or
    # fde; aip never imports fde.
    layer_forbidden = {
        "ontology": ("dintal.io/harvest",),
        "foundry": ("dintal.io/harvest/aip", "dintal.io/harvest/fde"),
        "aip": ("dintal.io/harvest/fde",),
    }
    for root_name in source_roots:
        source_root = root / root_name
        if not source_root.exists():
            continue
        for path in source_root.rglob("*"):
            if path.is_dir() and path.name.lower() == "backend":
                errors.append(f"forbidden Cognitive source directory: {path.relative_to(root)}/")
        for path in source_root.rglob("*.go"):
            # Read raw bytes so a carriage return inside a raw-string import
            # path survives to the decoder (Go raw literals strip CR, but
            # read_text's universal-newline translation would fold it to LF
            # first and defeat exact path matching).
            text = path.read_bytes().decode("utf-8")
            imports = go_import_paths(text)
            relpath = path.relative_to(root)

            for legacy in ("dintal.io/harvest/backend", "dintal.io/harvest/cognitive-app"):
                if any(_matches(p, legacy) for p in imports):
                    errors.append(f"legacy Go import in {relpath}")

            # The transitional cognitive compatibility monolith is retired.
            # Every current source root must stop importing it or any of its
            # sub-packages; the HTTP transport exemption no longer applies.
            if any(_matches(p, COGNITIVE_PKG) for p in imports):
                errors.append(f"imports retired cognitive package: {relpath}")

            # Layer direction: ontology → platform → foundry → aip → fde.
            # platform is intentionally unconstrained here: transport is the
            # assembly-adjacent HTTP adapter and may reference domain packages
            # while handlers are being split.
            for forbidden in layer_forbidden.get(root_name, ()):
                if any(_matches(p, forbidden) for p in imports):
                    errors.append(
                        f"layer violation in {relpath}: "
                        f"must not import {forbidden}"
                    )

            # Only cmd/cognitive assembles the binary; nothing may import back
            # into an entrypoint.
            if root_name != "cmd" and any(_matches(p, "dintal.io/harvest/cmd") for p in imports):
                errors.append(f"domain code imports cmd entrypoint: {relpath}")

    return errors


def main() -> int:
    errors = check_layout(ROOT)
    if errors:
        print("layout check failed:", file=sys.stderr)
        for error in errors:
            print(f"- {error}", file=sys.stderr)
        return 1

    print("layout check passed: current source uses ontology/platform/foundry/aip/fde/cmd/web boundaries with layer direction enforced")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
