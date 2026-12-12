# old_argue — read-only historical archive

This directory is a **quarantined, read-only historical archive** of the retired
argument/orchestration runtime (legacy Capability/Orchestration/FDE localrun,
shadow and action execution, Logic reasoning/hybrid execution + Guard, MCP,
automatic-evolution write paths).

## Status

- It is **not** part of the active Cognitive source tree.
- It is **not** a workspace module: it is absent from `go.work` (no `use` or
  `replace`) and from `pnpm-workspace.yaml`.
- It is **excluded** from Docker build context and deploy resources via
  `.dockerignore`.
- It does **not** promise to compile independently. Historical imports inside
  this tree are preserved as-is and are intentionally not scanned by the layout
  check.

### Config-format contract enforced by `check_layout`

The layout check proves the archive stays out of build/deploy configs using a
deliberately minimal parser, not a full YAML/Docker parser:

- **pnpm-workspace.yaml** — only the block form (`packages:` then `- 'glob'`
  lines) and the inline list form (`packages: ['a', 'b']`) are parsed. Scalars
  must be quoted: single-quoted scalars are preserved as raw bytes (YAML
  `''`-doubling supported), double-quoted scalars must not contain a backslash
  escape (an escape would be YAML-decoded, which this parser does not implement,
  so it is rejected as unsupported rather than misread as a safe path), and bare
  unquoted scalars are unsupported. Braces/extglobs and unknown shapes fail
  closed with a diagnostic.
- **.dockerignore** — the two final effective rules must be exactly `old_argue`
  and `old_argue/**` (in either order). This guarantees no later negation can
  re-include any archive path, so the rest of the file is not glob-evaluated.
- **go.work** — `use`/`replace` paths are normalized (`./a/../old_argue` matches)
  and comments are not directives.
- **Dockerfile** — `COPY`/`ADD` sources (shell and JSON forms) are checked for
  the archive path.

## Provenance manifest

`archive-manifest.json` records each archived record with `schema_version`,
`origin_head`, and an `entries[]` list. Every entry has:

| field             | meaning                                                        |
| ----------------- | -------------------------------------------------------------- |
| `origpath`        | original path relative to the repository root (pre-move)       |
| `archivepath`     | destination path under `old_argue/` (post-move)                |
| `reason`          | one of `retired`, `archived`, `superseded`                     |
| `scope`           | `full` (whole file) or `snippet` (a selected slice)            |
| `entry`           | import path / entry point for the record, or `""` if none      |
| `source_commit`   | git SHA of the commit the source was read from                 |
| `source_sha256`   | SHA-256 of the **whole** source file (never the snippet hash)  |
| `archive_sha256`  | SHA-256 of the **actual** archived content (the slice, for a   |
|                   | snippet; the whole file, for `full`)                            |
| `sections`        | for `snippet`: `[{start, end, symbol?}]` line ranges (1-based,  |
|                   | inclusive) and an optional symbol name                         |

The manifest stays empty (`entries: []`) until a real move is performed. Do not
fabricate records.

## Recording a move (register + verify, no automatic move)

The helper in `scripts/archive_helper.py` **only registers and verifies
provenance**; it never moves files. Do the move yourself with standard `git mv`
(or, for a snippet, write the slice manually), then register.

Provenance is always **git-authoritative**:

- every record binds a real `source_commit` (a full commit SHA). If `--source-commit`
  is omitted, `HEAD` is resolved to its full SHA; an empty commit is never recorded.
- the source bytes are read from `git show <commit>:<origpath>`. If the file still
  exists in the worktree, its bytes must match the git source exactly — otherwise
  the uncommitted difference is rejected (commit first, or pass the commit that
  does contain the source).
- the archive file must already exist at `archivepath`. For `full` scope its bytes
  must equal the source; for `snippet` they must equal the ordered slice of the
  source selected by `--section`.
- `source_sha256` always records the whole source file; `archive_sha256` records
  the actual archived bytes. These are never conflated.

Register a full file (after `git mv`, so the source is no longer in the worktree):

```bash
# Capture the commit that still contains the source, BEFORE the move.
SOURCE_COMMIT=$(git rev-parse HEAD)
git mv platform/old/action.go old_argue/action.go
python3 scripts/archive_helper.py register \
  --orig platform/old/action.go \
  --archive old_argue/action.go \
  --reason retired --scope full \
  --entry dintal.io/harvest/old_argue/action \
  --source-commit "$SOURCE_COMMIT"
python3 scripts/archive_helper.py verify
git add old_argue/archive-manifest.json
git commit -m "archive: move platform/old/action.go"
```

Register a snippet (lines 10..20, symbol `Run`), after writing the slice to the
archive path:

```bash
SOURCE_COMMIT=$(git rev-parse HEAD)
# write the slice to old_argue/runtime_snippet.go, then:
python3 scripts/archive_helper.py register \
  --orig platform/old/runtime.go \
  --archive old_argue/runtime_snippet.go \
  --reason archived --scope snippet \
  --entry dintal.io/harvest/old_argue/runtime \
  --source-commit "$SOURCE_COMMIT" \
  --section 10:20:Run
python3 scripts/archive_helper.py verify
```

Verify every recorded entry's provenance (re-derives all invariants
independently of registration, so a tampered archive or edited hash fails even
when the two were changed together):

```bash
python3 scripts/archive_helper.py verify
```

Safety invariants enforced by the helper: component-wise symlink and `..`
rejection on every path, archive destinations must live under `old_argue/`, the
manifest must be a real (non-symlink) file at its fixed location, writes are
atomic and never overwrite an unknown file, and re-registering a differing
record raises a conflict instead of silently keeping stale content.

Records are keyed by **archive destination** (`archivepath`), not by source
path. One source file may be archived more than once — e.g. as several snippet
slices from different commits or to different destinations — each with its own
stable record and its own `source_commit`/hashes/sections. A given destination
may be registered only once: an identical re-registration is a no-op, and a
differing record for the same destination raises `ArchiveConflictError` (never
overwrite, never weaken hashes/sections). `verify` likewise rejects two
differing records that share an `archivepath`.

