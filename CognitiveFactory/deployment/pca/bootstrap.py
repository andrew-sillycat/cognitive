#!/usr/bin/env python3
"""Verify and start one self-contained PCA snapshot; no Factory checkout needed."""

from __future__ import annotations

import argparse
from contextlib import redirect_stdout
import hashlib
import json
import os
from pathlib import Path
import shutil
import sys
import tempfile

MANIFEST = "runtime-manifest.yaml"  # JSON is also valid YAML; no YAML dependency.


def digest(value):
    return hashlib.sha256(json.dumps(
        value, ensure_ascii=False, sort_keys=True, separators=(",", ":")
    ).encode("utf-8")).hexdigest()


def file_hashes(root):
    result = {}
    for path in sorted(root.rglob("*")):
        if path.is_symlink():
            raise ValueError("symlinks are not allowed in a runtime snapshot")
        if path.is_file() and path != root / MANIFEST:
            result[path.relative_to(root).as_posix()] = hashlib.sha256(path.read_bytes()).hexdigest()
    return result


def verify(root, expected_digest=None):
    root = Path(root).resolve()
    if (root / MANIFEST).is_symlink():
        raise ValueError("manifest must not be a symlink")
    manifest = json.loads((root / MANIFEST).read_text(encoding="utf-8"))
    if manifest.get("schema_version") != "pca-runtime-package/1.0":
        raise ValueError("unsupported runtime package schema")
    declared = manifest.get("package_digest")
    actual = digest({k: v for k, v in manifest.items() if k != "package_digest"})
    if declared != actual or (expected_digest and declared != expected_digest):
        raise ValueError("package manifest digest mismatch")
    if file_hashes(root) != manifest.get("files"):
        raise ValueError("package files changed, missing, or unexpectedly added")
    return manifest


def seed_indexes(root, state):
    """Seed writable state from the immutable package index snapshot."""

    for name in ("knowledge.sqlite", "runtime.lbdb"):
        source = root / "indexes" / name
        target = state / name
        if source.is_file() and not target.exists():
            shutil.copyfile(source, target)


def run(args, root, manifest, state):
    state = state.resolve()
    if state == root or root in state.parents:
        raise ValueError("state directory must be outside the immutable package")
    # Each package has its own case DB and rebuildable index, including A/B runs.
    state = state / manifest["package_digest"]
    if root in state.parents or state == root:
        raise ValueError("state directory must be outside the immutable package")
    state.mkdir(parents=True, exist_ok=True)
    seed_indexes(root, state)
    sys.dont_write_bytecode = True
    os.environ["COGNITIVE_RUNTIME_PACKAGE_ROOT"] = str(root)
    sys.path.insert(0, str(root / "kernel"))
    sys.path.insert(0, str(root))
    from context_engine.adapters.deepseek_harness.package_loader import load_package
    from context_engine.adapters.deepseek_harness.server import McpReferenceServer

    with redirect_stdout(sys.stderr):
        loaded = load_package(
            root / "artifact.json", env_path=args.env_path, provider=args.provider,
            model=args.model, co_model=args.co_model, graph_rag_mode=args.graph_rag_mode,
            case_db_path=state / "cases.sqlite",
            knowledge_index_path=state / "knowledge.sqlite",
        )
    try:
        if args.check:
            # Offline smoke: build graph/FTS locally; never contact an embedding API.
            loaded.pca_runtime.store.graph_rag.vector_config["enabled"] = False
            with redirect_stdout(sys.stderr):
                index_status = loaded.pca_runtime.initialize_indexes()
            print(json.dumps({
                "status": "passed", "check": "offline-runtime-smoke",
                "package_version": manifest["version"], "package_digest": manifest["package_digest"],
                "artifact_id": loaded.artifact.artifact_id,
                "index_built": (state / "knowledge.sqlite").is_file(),
                "index": index_status,
                "case_store_opened": (state / "cases.sqlite").is_file(),
                "model_called": False,
            }, ensure_ascii=False))
        elif args.build_index:
            with redirect_stdout(sys.stderr):
                index_status = loaded.pca_runtime.initialize_indexes()
            print(json.dumps({
                "status": "passed", "check": "runtime-index-build",
                "package_version": manifest["version"],
                "package_digest": manifest["package_digest"],
                "index": index_status,
            }, ensure_ascii=False))
        elif args.case:
            with redirect_stdout(sys.stderr):
                loaded.pca_runtime.initialize_indexes()
            with redirect_stdout(sys.stderr):
                result = loaded.pca_runtime.run_case(args.case)
            print(json.dumps(result, ensure_ascii=False))
        else:
            with redirect_stdout(sys.stderr):
                loaded.pca_runtime.initialize_indexes()
            McpReferenceServer(loaded).serve()
    finally:
        loaded.pca_runtime.case_store.close()


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument("--check", action="store_true", help="offline load + SQLite/FTS smoke; not an accuracy test")
    mode.add_argument("--build-index", action="store_true", help="load or build SQLite/Ladybug indexes in the external state directory")
    mode.add_argument("--verify-only", action="store_true")
    mode.add_argument("--case", type=Path, help="external source-only case JSON; calls the configured model")
    parser.add_argument("--expected-digest", help="trusted digest from your release record")
    parser.add_argument("--state-dir", type=Path, default=os.environ.get("PCA_STATE_DIR"))
    parser.add_argument("--env-path", type=Path, help="external model credentials; never inside the package")
    parser.add_argument("--provider")
    parser.add_argument("--model")
    parser.add_argument("--co-model")
    parser.add_argument("--graph-rag-mode", choices=("off", "graph", "graph_fts", "graph_hybrid"), default="graph_fts")
    args = parser.parse_args(argv)
    root = Path(__file__).resolve().parent
    try:
        manifest = verify(root, args.expected_digest)
        if args.verify_only:
            print(json.dumps({"status": "verified", "package_digest": manifest["package_digest"]}))
        elif args.check:
            with tempfile.TemporaryDirectory(prefix="pca-smoke-") as temporary:
                run(args, root, manifest, Path(temporary))
        else:
            if not args.state_dir:
                raise ValueError("--state-dir or PCA_STATE_DIR is required")
            run(args, root, manifest, Path(args.state_dir))
        return 0
    except Exception as exc:
        print("pca-runtime: %s" % exc, file=sys.stderr)
        return 1


if __name__ == "__main__":
    raise SystemExit(main())
