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

# The retired argument/orchestration runtime, quarantined into a standalone
# read-only archive module (old_argue/). No current source root may import it,
# under either its legacy harvest path or the standalone archive module path.
ARCHIVE_LEGACY_PKG = "dintal.io/harvest/old_argue"
ARCHIVE_MODULE_PKG = "dintal.io/archive/old_argue"

# The retired FDE runtime package (fde/runtime) was archived to old_argue. No
# current source root may import it; the local Run / shadow / action-execution
# closure is gone from the active tree.
FDE_RUNTIME_PKG = "dintal.io/harvest/fde/runtime"

# The retired action/orchestration runtime package (aip/action) was archived to
# old_argue/closures/legacy-action. The whole package is retired (block executor,
# orchestration engine/executors/service/draft-store, dsl2skill and their tests),
# so no current source root may import it or any sub-package.
ACTION_PKG = "dintal.io/harvest/aip/action"

# Retired FDE runtime frontend closure: the DTOs, callable API entry points and
# the runtime-center route. Matched as exact identifiers only — never a bare
# "runtime" substring, which would false-positive on unrelated runtime words.
import re as _re  # noqa: E402

_FDE_RETIRED_FRONTEND_IDENTS = (
    "runFactoryWorkspaceRelease", "getFactoryWorkspaceRun",
    "decideFactoryRuntimeAction", "executeFactoryRuntimeAction",
    "listFactoryWorkspaceRuns", "listFactoryWorkspaceShadowRuns",
    "runFactoryWorkspaceShadow", "runFactoryWorkspaceShadowBatch",
    "listFactoryWorkspaceShadowBatches", "assessFactoryWorkspaceShadowBatch",
    "FactoryRuntimeRunRecord", "FactoryRuntimeEvidence",
    "FactoryRuntimeActionProposal", "FactoryRuntimeActionReceipt",
    "FactoryRuntimeExecutionReceipt", "FactoryRuntimeRunEvent",
    "FactoryShadowRunRecord", "FactoryShadowDifference", "FactoryShadowSample",
    "FactoryShadowBatchRecord", "FactoryShadowBatchAssessment",
    "CognitiveRuntimeCenter",
)
_FDE_RETIRED_FRONTEND_RE = _re.compile(
    r"\b(" + "|".join(_FDE_RETIRED_FRONTEND_IDENTS) + r")\b"
)

# Retired action/orchestration frontend closure: the orchestration view, API
# entry points and the capability-orchestration route/redirect. Matched as exact
# identifiers/paths only — a bare "capability" word (e.g. the active
# platform/capability OAG availability list or the capability runtime) is not a
# retired orchestration symbol.
_ACTION_RETIRED_FRONTEND_IDENTS = (
    "CapabilityOrchestrationView",
    "getCapabilityOrchestrationStats", "getCapabilityOrchestrations",
    "getCapabilityOrchestrationDetail", "getCapabilityPool",
    "importOrchestrationYaml", "updateOrchestrationDraft",
    "publishOrchestrationDraft", "runOrchestration", "getOrchestrationRun",
    "haltOrchestrationRun",
    "CapabilityOrchestrationStatsContract", "CapabilityOrchestrationListItemContract",
    "CapabilityOrchestrationListContract", "CapabilityOrchestrationBlockContract",
    "CapabilityOrchestrationDetailContract", "CapabilityPoolContract",
    "CapabilityPoolItemContract", "CapabilityRunContract", "OrchestrationDraftContract",
    "OrchestrationBlockIsolationContract",
    "CapabilityEvalKindEnum", "OrchestrationBlockKindEnum",
    "OrchestrationWriteGateEnum", "OrchestrationFailModeEnum",
    "OrchestrationSideEffectEnum", "CapRunStatusEnum",
    "CognitiveCapabilityOrchestration",
)
_ACTION_RETIRED_FRONTEND_RE = _re.compile(
    r"\b(" + "|".join(_ACTION_RETIRED_FRONTEND_IDENTS) + r")\b"
)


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


# --- build/deploy configuration parsing (archive isolation) -------------------
#
# These validators parse the *actual* syntax of each file and evaluate its
# directive/glob semantics. They fail closed: a structure they cannot prove to
# exclude the archive is reported as an error, never silently passed. Comments
# are not directives. No blacklist of the archive path is used; a broad glob or
# negation that happens to cover/restore the archive is evaluated for real.

def _strip_go_comments(text: str) -> str:
    """Remove Go // and /* */ comments (non-nested, per the Go spec)."""
    out: list[str] = []
    i = 0
    n = len(text)
    while i < n:
        c = text[i]
        if c == "/" and i + 1 < n and text[i + 1] == "/":
            j = text.find("\n", i)
            i = n if j == -1 else j
        elif c == "/" and i + 1 < n and text[i + 1] == "*":
            j = text.find("*/", i + 2)
            i = n if j == -1 else j + 2
        else:
            out.append(c)
            i += 1
    return "".join(out)


def _strip_hash_comment(line: str) -> str:
    """Strip a `#` comment from a line, respecting double/single quotes."""
    out: list[str] = []
    i = 0
    n = len(line)
    quote: str | None = None
    while i < n:
        c = line[i]
        if quote:
            out.append(c)
            if c == quote:
                quote = None
            elif c == "\\" and i + 1 < n:
                out.append(line[i + 1])
                i += 1
        elif c in ('"', "'"):
            quote = c
            out.append(c)
        elif c == "#":
            break
        else:
            out.append(c)
        i += 1
    return "".join(out).rstrip()


def _normalize_local_dir(p: str) -> str:
    """Normalize a local filesystem path (go.work / docker COPY source) to a
    clean posix form so ``./platform/../old_argue`` matches ``old_argue``."""
    p = p.strip().strip('"').strip("`").strip("'")
    import posixpath as _posixpath
    return _posixpath.normpath(p)


def _is_archive_dir(p: str) -> bool:
    p = _normalize_local_dir(p)
    return p == "old_argue" or p.startswith("old_argue/")


def _go_work_refs_archive(text: str) -> bool:
    """Parse go.work use/replace directives (single-line and block forms).

    ``use`` entries are local directory paths; ``replace`` targets follow ``=>``.
    Paths are normalized so ``./platform/../old_argue`` is recognised. Comments
    are stripped, so a comment naming the archive is not a reference."""
    text = _strip_go_comments(text)
    # Collect logical statements: a block statement spans its parenthesised body.
    statements: list[str] = []
    for line in text.splitlines():
        line = line.strip()
        if not line:
            continue
        statements.append(line)

    def _use_path_refs_archive(body: str) -> bool:
        for tok in body.split():
            if _is_archive_dir(_directive_arg(tok)):
                return True
        return False

    def _replace_target_refs_archive(body: str) -> bool:
        # Body may be one or more `module [version] => path` entries.
        for entry in body.splitlines():
            entry = entry.strip()
            if not entry or "=>" not in entry:
                continue
            rhs = entry.split("=>", 1)[1].strip()
            # RHS is `path [version]`; the first token is the local path.
            toks = rhs.split()
            if toks and _is_archive_dir(_directive_arg(toks[0])):
                return True
        return False

    i = 0
    n = len(statements)
    while i < n:
        line = statements[i]
        if line.startswith("use"):
            rest = line[3:].strip()
            if rest.startswith("("):
                body = rest[1:]
                while ")" not in body and i + 1 < n:
                    i += 1
                    body += "\n" + statements[i]
                body = body.split(")", 1)[0]
                if _use_path_refs_archive(body):
                    return True
            elif rest:
                if _is_archive_dir(_directive_arg(rest.split()[0])):
                    return True
        elif line.startswith("replace"):
            rest = line[len("replace"):].strip()
            if rest.startswith("("):
                body = rest[1:]
                while ")" not in body and i + 1 < n:
                    i += 1
                    body += "\n" + statements[i]
                body = body.split(")", 1)[0]
                if _replace_target_refs_archive(body):
                    return True
            elif "=>" in rest:
                rhs = rest.split("=>", 1)[1].strip()
                toks = rhs.split()
                if toks and _is_archive_dir(_directive_arg(toks[0])):
                    return True
        i += 1
    return False


def _directive_arg(tok: str) -> str:
    return tok.strip().strip('"').strip("`").strip("'")


def _reject_double_quote_escape(text: str) -> None:
    """Reject a backslash inside a YAML double-quoted scalar (fail closed).

    YAML double quotes decode escapes (underscore escapes, hex escapes, control
    chars, ...). We do not implement a YAML escape decoder, so a backslash in a
    double-quoted package pattern is treated as unsupported rather than being
    silently read as a safe literal. Single-quoted and plain scalars have no
    escape semantics, so a literal backslash there is fine."""
    i = 0
    n = len(text)
    in_double = False
    in_single = False
    while i < n:
        c = text[i]
        if in_double:
            if c == "\\":
                raise ValueError(
                    "unsupported YAML escape in double-quoted pnpm package pattern"
                )
            if c == '"':
                in_double = False
        elif in_single:
            if c == "'":
                in_single = False
        elif c == '"':
            in_double = True
        elif c == "'":
            in_single = True
        i += 1


def _decode_pnpm_scalar(raw: str) -> str:
    """Decode one quoted pnpm package scalar (no escape decoding).

    Single quotes: content preserved as raw bytes; YAML's doubled single quote
    (``''`` -> ``'``) is supported. Double quotes: backslash escapes were
    already rejected globally, so the quoted content is returned as-is. A bare
    (unquoted) scalar is unsupported and raises."""
    s = raw.strip()
    if not s:
        raise ValueError("empty pnpm package scalar")
    if s[0] == "'":
        if len(s) < 2 or s[-1] != "'":
            raise ValueError(f"unterminated single-quoted scalar: {s!r}")
        return s[1:-1].replace("''", "'")
    if s[0] == '"':
        if len(s) < 2 or s[-1] != '"':
            raise ValueError(f"unterminated double-quoted scalar: {s!r}")
        return s[1:-1]
    raise ValueError(f"unsupported bare pnpm scalar (must be quoted): {s!r}")


def _split_inline_scalars(s: str) -> list[str]:
    """Split an inline pnpm ``packages: [...]`` list into its scalar elements.

    Splits only on commas at the top level (outside quotes); a comma inside a
    single- or double-quoted scalar is not a separator. Single-quoted scalars
    treat ``''`` as an escaped quote. Returns raw scalar text (quotes intact),
    to be decoded by ``_decode_pnpm_scalar``."""
    s = s.strip()
    if not s.startswith("["):
        raise ValueError(f"unsupported pnpm packages form: {s!r}")

    def _find_close(body: str) -> int:
        depth = 0
        in_single = False
        in_double = False
        i = 0
        n = len(body)
        while i < n:
            c = body[i]
            if in_single:
                if c == "'":
                    if i + 1 < n and body[i + 1] == "'":
                        i += 2
                        continue
                    in_single = False
            elif in_double:
                if c == '"':
                    in_double = False
            elif c == "'":
                in_single = True
            elif c == '"':
                in_double = True
            elif c == "[":
                depth += 1
            elif c == "]":
                depth -= 1
                if depth == 0:
                    return i
            i += 1
        return -1

    end = _find_close(s)
    if end == -1:
        raise ValueError(f"unterminated inline pnpm packages list: {s!r}")
    body = s[1:end]

    parts: list[str] = []
    cur: list[str] = []
    in_single = False
    in_double = False
    i = 0
    n = len(body)
    while i < n:
        c = body[i]
        if in_single:
            cur.append(c)
            if c == "'":
                if i + 1 < n and body[i + 1] == "'":
                    cur.append(body[i + 1])
                    i += 1
                else:
                    in_single = False
        elif in_double:
            cur.append(c)
            if c == '"':
                in_double = False
        elif c == "'":
            in_single = True
            cur.append(c)
        elif c == '"':
            in_double = True
            cur.append(c)
        elif c == ",":
            parts.append("".join(cur))
            cur = []
        else:
            cur.append(c)
        i += 1
    if cur:
        parts.append("".join(cur))
    return [p.strip() for p in parts if p.strip() != ""]


def _pnpm_parse_packages(text: str) -> list[str]:
    """Parse the ``packages`` list from a pnpm-workspace.yaml using stdlib only.

    Supports the block form (``packages:`` followed by ``- 'glob'`` lines) and
    the inline flow-sequence form (``packages: ['a', 'b']``). Scalar elements
    are decoded by ``_decode_pnpm_scalar``: single quotes preserve raw bytes,
    double quotes have no escape decoding (backslash already rejected), and bare
    (unquoted) scalars are unsupported. Any unsupported shape raises ValueError
    so the caller reports a diagnostic instead of silently passing."""
    entries: list[str] = []
    lines = [_strip_hash_comment(raw).rstrip() for raw in text.splitlines()]

    # Fail closed on double-quoted escapes (YAML escape semantics) before any
    # quote handling, so an escaped archive path can never be mistaken for a
    # safe literal. Single-quoted scalars have no escape semantics.
    _reject_double_quote_escape("\n".join(lines))

    for idx, line in enumerate(lines):
        s = line.strip()
        if s == "packages:" or s.startswith("packages:"):
            rest = s[len("packages:"):].strip()
            if rest:
                return [_decode_pnpm_scalar(p) for p in _split_inline_scalars(rest)]
            # Block form: gather `- entry` lines until a new top-level key.
            for line2 in lines[idx + 1:]:
                s2 = line2.strip()
                if not s2:
                    continue
                if s2.startswith("-"):
                    entries.append(_decode_pnpm_scalar(s2[1:].strip()))
                elif ":" in s2 and not (s2.startswith("'") or s2.startswith('"')):
                    break
                else:
                    break
            return entries
    raise ValueError("pnpm-workspace.yaml has no 'packages' key")


_GLOB_META = set("*?[")


def _pnpm_positive_covers_archive(pat: str) -> str:
    """Classify a non-negated pnpm package pattern.

    Returns ``"archive"`` (directly names the archive), ``"wide"`` (a broad
    glob that could cover the archive), or ``"safe"`` (provably cannot match
    the archive). Raises ValueError for unsupported/unsafe syntax."""
    if "{" in pat or "(" in pat or ")" in pat:
        raise ValueError(f"unsupported pnpm glob syntax (braces/extglob): {pat!r}")
    parts = pat.split("/")
    first = parts[0]
    if first == "" or first == "." or first == ".." or ".." in parts:
        raise ValueError(f"unsafe pnpm pattern: {pat!r}")
    # A first segment that is a fixed literal `old_argue`, or that names the
    # archive with a glob (e.g. `old_argue*`), covers the archive.
    if first == "old_argue":
        return "archive"
    if first.startswith("old_argue") and any(c in first for c in _GLOB_META):
        return "archive"
    # A wide first segment (a bare glob) could match the archive.
    if any(c in first for c in _GLOB_META):
        return "wide"
    # A fixed literal first segment that is not `old_argue` cannot match it.
    return "safe"


def _pnpm_workspace_covers_archive(text: str) -> bool:
    """Return True if the pnpm ``packages`` globs could cover the archive.

    Positive patterns must have a fixed-literal first segment that is not
    ``old_argue`` (provably safe), or the config must end with the canonical
    full-archive exclusions ``!old_argue`` and ``!old_argue/**`` to make a wide
    glob (e.g. ``*``) safe. Unsupported syntax raises ValueError (fail closed)."""
    entries = _pnpm_parse_packages(text)

    def _unquote(s: str) -> str:
        s = s.strip()
        if len(s) >= 2 and s[0] == s[-1] and s[0] in ("'", '"'):
            return s[1:-1]
        return s

    wide = False
    for raw in entries:
        pat = _unquote(raw)
        if pat.startswith("!"):
            continue  # negation; cannot re-include the archive
        result = _pnpm_positive_covers_archive(pat)
        if result == "archive":
            return True
        if result == "wide":
            wide = True

    if not wide:
        return False

    # A wide glob is only safe when the config ends with the canonical
    # full-archive exclusions (in either order).
    norm = [_unquote(e) for e in entries]
    if len(norm) >= 2 and set(norm[-2:]) == {"!old_argue", "!old_argue/**"}:
        return False
    return True


def _dockerignore_includes_archive(text: str) -> bool:
    """Return True if .dockerignore re-includes the archive after exclusion.

    This is an archive-safety check, not a full Docker-rule simulator. The
    contract: the two last effective (non-comment, non-blank) rules must be the
    exact archive exclusions ``old_argue`` and ``old_argue/**`` (in either
    order). With those as the final rules there is no later negation that could
    re-include the archive, so we do not need to model the full glob semantics
    of the rest of the file.

    A trailing ``!old_argue/...`` or ``!old_argue/**`` (or any other final rule
    that is not one of the two canonical exclusions) is a re-inclusion risk and
    is reported."""
    rules: list[str] = []
    for raw in text.splitlines():
        line = raw.strip()
        if not line or line.startswith("#"):
            continue
        rules.append(line.rstrip("/"))

    if len(rules) < 2:
        return True  # cannot prove the archive is excluded

    canonical = {"old_argue", "old_argue/**"}
    last_two = set(rules[-2:])
    if last_two != canonical:
        return True
    return False


def _dockerfile_refs_archive(text: str) -> bool:
    """Parse Dockerfile COPY/ADD (shell and JSON forms) and report if any source
    path is the archive. Line continuations are joined; comments are stripped."""
    import json as _json

    # Join shell line continuations.
    logical: list[str] = []
    buf = ""
    for raw in text.splitlines():
        line = raw.rstrip()
        if line.endswith("\\"):
            buf += line[:-1] + " "
            continue
        buf += line
        logical.append(buf)
        buf = ""
    if buf:
        logical.append(buf)

    for line in logical:
        line = _strip_hash_comment(line).strip()
        if not line:
            continue
        words = line.split()
        instr = words[0].upper()
        if instr not in ("COPY", "ADD"):
            continue
        args = words[1:]
        # Skip `--flag=value` / `--flag value` options.
        while args and args[0].startswith("--"):
            args = args[1:]

        # JSON form: COPY ["src", ..., "dest"] (only when the first non-option
        # token begins with '[').
        if args and args[0].startswith("["):
            joined = " ".join(args)
            try:
                arr = _json.loads(joined)
            except _json.JSONDecodeError:
                raise ValueError(f"cannot parse JSON-form COPY: {joined!r}")
            if not isinstance(arr, list) or len(arr) < 2:
                raise ValueError(f"malformed JSON-form COPY: {joined!r}")
            sources = arr[:-1]
        else:
            if len(args) < 2:
                continue
            # The last arg is the destination; the rest are sources.
            sources = args[:-1]

        for src in sources:
            s = str(src).strip('"').strip("'")
            if _is_archive_dir(s):
                return True
    return False


def _glob_matches(pattern: str, path: str) -> bool:
    """Retained for tests that import this name (gitignore-style match)."""
    from fnmatch import fnmatchcase
    pat = pattern.rstrip("/")
    if "/" not in pat:
        return fnmatchcase(path.split("/")[-1], pat)
    return fnmatchcase(path, pat) or fnmatchcase(path, pat + "/**")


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

            # The retired argument/orchestration runtime lives only in the
            # read-only archive module. No current source root may import it
            # under either path; files inside old_argue/ itself are historical
            # and intentionally not scanned (old_argue is not a source root).
            for archived in (ARCHIVE_LEGACY_PKG, ARCHIVE_MODULE_PKG):
                if any(_matches(p, archived) for p in imports):
                    errors.append(f"imports archived old_argue package: {relpath}")
                    break

            # The retired FDE runtime package (fde/runtime) is archived: the
            # local Run / decision / execute / shadow / report closure must not
            # be imported by any current source root.
            if any(_matches(p, FDE_RUNTIME_PKG) for p in imports):
                errors.append(f"imports retired fde/runtime package: {relpath}")

            # The retired action/orchestration package (aip/action) is archived
            # as a whole: block executor, orchestration engine/executors/service/
            # draft-store and dsl2skill must not be imported back.
            if any(_matches(p, ACTION_PKG) for p in imports):
                errors.append(f"imports retired aip/action package: {relpath}")

    # Retired FDE runtime frontend closure: the DTOs, callable API entry points
    # and the runtime-center route must not reappear in current web source.
    # Matching is exact-identifier only, so unrelated runtime words are fine.
    web_root = root / "web" / "src"
    if web_root.exists():
        for path in web_root.rglob("*"):
            if not path.is_file():
                continue
            if path.suffix not in (".ts", ".vue", ".tsx"):
                continue
            text = path.read_text(encoding="utf-8")
            match = _FDE_RETIRED_FRONTEND_RE.search(text)
            if match:
                errors.append(
                    f"retired fde runtime frontend identifier "
                    f"{match.group(0)!r} in {path.relative_to(root)}"
                )
            match = _ACTION_RETIRED_FRONTEND_RE.search(text)
            if match:
                errors.append(
                    f"retired orchestration frontend identifier "
                    f"{match.group(0)!r} in {path.relative_to(root)}"
                )

    # The archive module must stay outside every build/deploy configuration:
    # not a workspace/replace target in go.work, not covered by a pnpm-workspace
    # glob, not re-included via `.dockerignore` negation, and not COPY'd into any
    # image. Each file is parsed for its actual directive/glob semantics (not by
    # substring), and unparseable syntax fails loudly rather than passing.
    gowork = root / "go.work"
    if gowork.exists():
        try:
            if _go_work_refs_archive(gowork.read_text(encoding="utf-8")):
                errors.append("go.work references archived old_argue module")
        except Exception as exc:  # noqa: BLE001 - surface any parse failure
            errors.append(f"go.work parse error while checking old_argue: {exc}")

    pnpmws = root / "pnpm-workspace.yaml"
    if pnpmws.exists():
        try:
            if _pnpm_workspace_covers_archive(pnpmws.read_text(encoding="utf-8")):
                errors.append("pnpm-workspace.yaml includes archived old_argue")
        except Exception as exc:  # noqa: BLE001
            errors.append(f"pnpm-workspace.yaml parse error while checking old_argue: {exc}")

    di = root / ".dockerignore"
    if di.exists():
        try:
            if _dockerignore_includes_archive(di.read_text(encoding="utf-8")):
                errors.append(".dockerignore re-includes archived old_argue")
        except Exception as exc:  # noqa: BLE001
            errors.append(f".dockerignore parse error while checking old_argue: {exc}")

    for dockerfile in (root / "Dockerfile", root / "deploy" / "Dockerfile"):
        if dockerfile.exists():
            try:
                if _dockerfile_refs_archive(dockerfile.read_text(encoding="utf-8")):
                    errors.append(f"{dockerfile.name} references archived old_argue")
            except Exception as exc:  # noqa: BLE001
                errors.append(f"{dockerfile.name} parse error while checking old_argue: {exc}")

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
