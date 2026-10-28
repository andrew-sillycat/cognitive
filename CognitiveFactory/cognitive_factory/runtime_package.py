"""Build/verify/compare immutable, self-contained PCA runtime directories.

This exports a candidate, not a production approval. Publication still goes
through eval.publish_pca_release and its evaluation gates.
"""

from __future__ import annotations

import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tempfile

from context_engine.adapters.deepseek_harness.package_loader import _bundle_digest
from context_engine.factory import CognitiveFactory, InferenceMachineArtifact
from deployment.pca.bootstrap import MANIFEST, digest, file_hashes, verify

ROOT = Path(__file__).resolve().parents[1]
EVAL_MODULES = ("__init__.py", "dataset_registry.py", "runner.py", "metrics.py", "simulation.py")
TEMPLATES = ("bootstrap.py", "Dockerfile", ".dockerignore", "requirements.txt", "README.md")
DERIVED_INDEX_SUFFIXES = {".db", ".sqlite", ".sqlite3", ".lbdb"}


def _copy(source, target):
    if source.is_symlink() or not source.is_file():
        raise ValueError("snapshot input must be a regular file: %s" % source)
    if source.name.startswith(".env") or source.suffix in {".pem", ".key"}:
        raise ValueError("credential files cannot enter a snapshot: %s" % source.name)
    target.parent.mkdir(parents=True, exist_ok=True)
    shutil.copyfile(source, target)


def _source_git(root):
    def git(*args):
        return subprocess.run(["git", "-C", str(root), *args], text=True,
                              capture_output=True, check=True).stdout.strip()
    try:
        # An unrelated parent repository is not this Factory's source history.
        if Path(git("rev-parse", "--show-toplevel")).resolve() != root:
            raise ValueError("not a dedicated Factory repository")
        return {"commit": git("rev-parse", "HEAD"), "dirty": bool(git("status", "--porcelain"))}
    except (OSError, ValueError, subprocess.CalledProcessError):
        return {"commit": None, "dirty": None, "status": "unversioned-source-snapshot"}


def _component(path):
    if path.startswith("pca_runtime/data/"):
        return "domain_" + path.split("/")[2]
    for name in ("ontology", "knowledge", "schemas", "config", "indexes"):
        if path.startswith(name + "/"):
            return "domain_" + name
    if path.startswith("pca_runtime/scripts/") or path.startswith("scripts/"):
        return "domain_python"
    if path.startswith("pca_runtime/skills/") or path.startswith("skills/"):
        return "skills"
    if path.startswith(("context_engine/", "kernel/", "eval/")):
        return "runtime_core"
    if path.startswith("data/") or path == "artifact.json":
        return "definition"
    return "deployment"


def build_package(artifact_path, package_root, *, source_root=ROOT, parent_version=None,
                  package_version=None, definition_root=None):
    source_root, package_root = Path(source_root).resolve(), Path(package_root).resolve()
    artifact_text = Path(artifact_path).read_text(encoding="utf-8")
    artifact = InferenceMachineArtifact.from_json(artifact_text)
    version = package_version or artifact.pack_revision
    if not re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9._-]*", version):
        raise ValueError("unsafe package version")
    if artifact.pack_id != "pca-context-engine":
        raise ValueError("this exporter only packages PCA")
    validation = CognitiveFactory().verify(artifact)
    if not validation.eligible:
        raise ValueError("artifact verification failed: %s" % (validation.failures,))
    binding = artifact.package.get("runtime_binding") or {}
    if binding.get("runtime_root") != "pca_runtime":
        raise ValueError("unsupported PCA runtime root")
    runtime = source_root / "pca_runtime"
    if _bundle_digest(runtime) != binding.get("runtime_bundle_sha256"):
        raise ValueError("source runtime no longer matches the artifact")
    target = package_root / version
    if target.is_symlink():
        raise ValueError("version target must not be a symlink")
    parent = None
    if parent_version:
        if not re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9._-]*", parent_version):
            raise ValueError("unsafe parent version")
        if parent_version == version:
            raise ValueError("a package cannot be its own parent")
        parent = verify(package_root / parent_version)

    package_root.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(prefix=".pca-build-", dir=package_root) as temporary:
        stage = Path(temporary) / "snapshot"
        stage.mkdir()
        (stage / "artifact.json").write_text(artifact_text, encoding="utf-8")
        for path in sorted((source_root / "context_engine").rglob("*")):
            if path.is_symlink():
                raise ValueError("core contains a symlink")
            relative = path.relative_to(source_root / "context_engine")
            if relative.parts[0] == "packs" and len(relative.parts) > 2:
                continue  # Generic loader/contracts only, no other industry's example pack.
            if path.is_file() and path.suffix == ".py":
                _copy(path, stage / "kernel" / path.relative_to(source_root))
        for name in EVAL_MODULES:
            _copy(source_root / "eval" / name, stage / "kernel" / "eval" / name)
        # Public-facing directories make the package layout inspectable. The
        # runtime uses these paths directly; the artifact still carries the
        # control-plane industry definition as one embedded, immutable JSON.
        for name in ("ontology", "knowledge", "schema", "config"):
            (stage / ({"schema": "schemas"}.get(name, name))).mkdir(parents=True, exist_ok=True)
        (stage / "scripts").mkdir(); (stage / "skills").mkdir(); (stage / "indexes").mkdir()
        (stage / "indexes" / ".gitkeep").write_text("", encoding="utf-8")
        domain_files = {}
        domain_source_hashes = {}
        domain_source_paths = {}

        def domain_destination(relative):
            parts = relative.parts
            if parts == ("README.md",):
                return Path("runtime.README.md")
            if parts[0] == "data":
                groups = {"ontology": "ontology", "knowledge": "knowledge", "schema": "schemas", "config": "config", "index": "indexes"}
                return Path(groups.get(parts[1], parts[1]), *parts[2:])
            return Path(*parts)

        source_domain_digest = _bundle_digest(runtime)
        for path in sorted(runtime.rglob("*")):
            if path.is_symlink():
                raise ValueError("domain runtime contains a symlink")
            if not path.is_file() or "__pycache__" in path.parts:
                continue
            derived_index = path.parent.name == "index" and path.suffix in DERIVED_INDEX_SUFFIXES
            relative = path.relative_to(runtime)
            if relative.parts[0] not in {"data", "scripts", "skills", "README.md", ".DS_Store"}:
                raise ValueError("undeclared domain runtime input: %s" % relative)
            if path.name != ".DS_Store" and path.suffix not in {".py", ".json", ".md", ".yaml", ".yml", *DERIVED_INDEX_SUFFIXES}:
                raise ValueError("unexpected domain runtime file: %s" % relative)
            destination = domain_destination(relative)
            source_path = path
            if definition_root and not derived_index:
                source_path = Path(definition_root).resolve() / destination
                # Runtime ABox/operational ontology is editable alongside the
                # control-plane pack, but must not be scanned as TBox by the
                # IndustryPack loader.
                if not source_path.is_file() and destination.parts and destination.parts[0] == "ontology":
                    source_path = Path(definition_root).resolve() / "runtime" / destination
                if not source_path.is_file():
                    # Runtime README/metadata are packaging provenance, not
                    # editable engine inputs; keep the Factory copy there.
                    if relative.as_posix() not in {"README.md", ".DS_Store"}:
                        raise ValueError("editable definition is missing runtime input: %s" % destination)
                    source_path = path
            if relative.as_posix() == "scripts/routing_runtime.py":
                text = source_path.read_text(encoding="utf-8")
                text = text.replace("import hashlib\n", "import hashlib\nimport os\n", 1)
                text = text.replace(
                    "RUNTIME_ROOT = Path(__file__).resolve().parents[1]",
                    "RUNTIME_ROOT = Path(os.environ.get(\"COGNITIVE_RUNTIME_PACKAGE_ROOT\") or Path(__file__).resolve().parents[1])",
                    1,
                )
                text = text.replace('DATA_DIR = RUNTIME_ROOT / "data/knowledge"', 'DATA_DIR = RUNTIME_ROOT / "knowledge"', 1)
                text = text.replace('CONFIG_PATH = RUNTIME_ROOT / "data/config/runtime.json"', 'CONFIG_PATH = RUNTIME_ROOT / "config/runtime.json"', 1)
                text = text.replace('"schema/', '"schemas/')
                text = text.replace("'schema/", "'schemas/")
                (stage / destination).parent.mkdir(parents=True, exist_ok=True)
                (stage / destination).write_text(text, encoding="utf-8")
            else:
                if relative.suffix == ".py":
                    text = source_path.read_text(encoding="utf-8")
                    text = text.replace('"schema/', '"schemas/').replace("'schema/", "'schemas/")
                    text = text.replace('/ "schema" /', '/ "schemas" /')
                    text = text.replace('/ "index" /', '/ "indexes" /')
                    destination.parent.mkdir(parents=True, exist_ok=True)
                    (stage / destination).write_text(text, encoding="utf-8")
                else:
                    if destination == Path("config/runtime.json"):
                        # The source tree uses data/index; the published
                        # snapshot maps that directory to package/indexes.
                        text = source_path.read_text(encoding="utf-8")
                        text = text.replace('"index/', '"indexes/')
                        (stage / destination).parent.mkdir(parents=True, exist_ok=True)
                        (stage / destination).write_text(text, encoding="utf-8")
                    else:
                        _copy(source_path, stage / destination)
            domain_files[relative.as_posix()] = destination.as_posix()
            domain_source_hashes[relative.as_posix()] = hashlib.sha256(source_path.read_bytes()).hexdigest()
            if not derived_index:
                # Generated indexes belong to the package snapshot, but not
                # to the logical source digest bound by the artifact.
                domain_source_paths[relative.as_posix()] = source_path
        # The source tree is still checked using the historical hash. The
        # package itself gets a separate mapped-file digest below.
        source_digest = hashlib.sha256()
        for old, source_path in sorted(domain_source_paths.items()):
            # Keep the same logical path convention as the runtime bundle
            # digest (relative to pca_runtime), while recording the original
            # source files separately in domain_source_files.
            source_digest.update(old.encode("utf-8")); source_digest.update(b"\0")
            source_digest.update(source_path.read_bytes()); source_digest.update(b"\0")
        # The normal source tree is still checked against the artifact. The
        # editable definition is checked by the logical file set above.
        if (not definition_root and source_domain_digest != binding["runtime_bundle_sha256"]):
            raise ValueError("copied runtime differs from the evaluated domain runtime")
        if definition_root and source_digest.hexdigest() != binding["runtime_bundle_sha256"]:
            raise ValueError("copied runtime differs from the evaluated domain runtime")

        # Only definitions declared by the artifact are checked; the runtime
        # uses the explicit root component directories above, never data wholesale.
        source_manifest = artifact.package["sources"]["manifest"]
        definition = Path("data/industries/pca-context-engine")
        pack_root = Path(definition_root).resolve() if definition_root else source_root / "runtime" / definition
        if (pack_root / "pack.json").is_file():
            # A solution's editable definition is itself an industry-pack root.
            definition = Path("data/industries/pca-context-engine")
        else:
            pack_root = source_root / "runtime" / definition
        for row in source_manifest["files"]:
            relative = Path(row["path"])
            if relative.is_absolute() or ".." in relative.parts or relative.suffix != ".json":
                raise ValueError("unsafe definition source path")
            source = pack_root / relative
            if any(p.is_symlink() for p in [source, *source.parents] if p != source_root.parent):
                raise ValueError("definition source contains a symlink")
            if hashlib.sha256(source.read_bytes()).hexdigest() != row["sha256"]:
                raise ValueError("definition source changed: %s" % relative)
        for name in TEMPLATES:
            _copy(source_root / "deployment" / "pca" / name, stage / name)
        (stage / "api").mkdir()
        (stage / "api" / "__init__.py").write_text("", encoding="utf-8")
        (stage / "api" / "mcp_server.py").write_text(
            "import sys\nfrom pathlib import Path\nsys.path.insert(0, str(Path(__file__).resolve().parents[1] / 'kernel'))\nfrom context_engine.adapters.deepseek_harness.server import main\n\nif __name__ == '__main__':\n    raise SystemExit(main())\n",
            encoding="utf-8",
        )
        (stage / "adapters").mkdir()
        (stage / "adapters" / "README.md").write_text(
            "运行适配器实现位于 kernel/context_engine/adapters；此目录是包边界说明。\n",
            encoding="utf-8",
        )
        (stage / "requirements.lock").write_text(
            (source_root / "deployment" / "pca" / "requirements.txt").read_text(encoding="utf-8"), encoding="utf-8"
        )
        (stage / "checksums.json").write_text(
            json.dumps({"schema_version": "pca-package-checksums/1.0", "source": "runtime-manifest.yaml"}, ensure_ascii=False, indent=2), encoding="utf-8"
        )
        files = file_hashes(stage)
        domain_package_files = {mapped: files[mapped] for mapped in domain_files.values()}
        groups = {}
        for path, checksum in files.items():
            groups.setdefault(_component(path), {})[path] = checksum
        manifest = {
            "schema_version": "pca-runtime-package/1.0",
            "engine_id": artifact.pack_id, "version": version,
            "engine_revision": artifact.pack_revision,
            "parent": {"version": parent["version"], "package_digest": parent["package_digest"]} if parent else None,
            "artifact_id": artifact.artifact_id, "artifact_digest": artifact.digest,
            "domain_runtime_digest": binding["runtime_bundle_sha256"],
            "domain_files": domain_files,
            "domain_source_files": domain_source_hashes,
            "domain_source_digest": binding["runtime_bundle_sha256"],
            "domain_package_files": domain_package_files,
            "domain_package_digest": digest(domain_package_files),
            "layout": {"kernel": "kernel", "api": "api/mcp_server.py", "adapters": "adapters", "ontology": "ontology", "knowledge": "knowledge", "scripts": "scripts", "skills": "skills", "schemas": "schemas", "config": "config", "indexes": "indexes"},
            "source_git": _source_git(source_root),
            "component_digests": {name: digest(rows) for name, rows in sorted(groups.items())},
            "files": files,
            "interface": "mcp-stdio", "entrypoint": "bootstrap.py",
            "state_policy": "external/package_digest; no automatic state migration",
            "models": "external services; pin provider/model/embedding profile in deployment and evaluation",
            "release_approval": "separate release record required; packaging is not accuracy certification",
        }
        manifest["package_digest"] = digest(manifest)
        (stage / MANIFEST).write_text(json.dumps(manifest, ensure_ascii=False, indent=2, sort_keys=True), encoding="utf-8")
        verify(stage)
        if target.exists():
            existing = verify(target)
            if existing["package_digest"] != manifest["package_digest"]:
                raise ValueError("immutable version exists with different content; choose a new version: %s" % target)
            return target, existing
        # Isolated interpreter, foreign cwd; no PYTHONPATH or Factory imports.
        smoke = subprocess.run(
            [sys.executable, "-I", "-B", str(stage / "bootstrap.py"), "--check"],
            cwd=tempfile.gettempdir(), text=True, capture_output=True, timeout=120,
        )
        if smoke.returncode:
            if os.environ.get("PCA_KEEP_STAGE"):
                shutil.copytree(stage, package_root / ".debug-pca-stage", dirs_exist_ok=True)
            raise ValueError("isolated runtime smoke failed: %s" % smoke.stderr[-4000:])
        verify(stage)  # The smoke must not have written into the package.
        stage.rename(target)  # Atomic on this filesystem; never overlay an old version.
    return target, manifest


def compare_packages(left, right):
    a, b = verify(left), verify(right)
    af, bf = a["files"], b["files"]
    return {
        "left": {"version": a["version"], "package_digest": a["package_digest"]},
        "right": {"version": b["version"], "package_digest": b["package_digest"]},
        "components_changed": sorted(k for k in a["component_digests"].keys() | b["component_digests"].keys()
                                     if a["component_digests"].get(k) != b["component_digests"].get(k)),
        "added": sorted(bf.keys() - af.keys()), "removed": sorted(af.keys() - bf.keys()),
        "changed": sorted(k for k in af.keys() & bf.keys() if af[k] != bf[k]),
        "accuracy": "not measured; evaluate both versions on the same sealed dataset",
    }


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    commands = parser.add_subparsers(dest="command", required=True)
    build = commands.add_parser("build")
    build.add_argument("--artifact", required=True, type=Path)
    build.add_argument("--package-root", required=True, type=Path)
    build.add_argument("--parent-version")
    build.add_argument("--package-version", help="new full-package revision for deployment/core-only changes")
    build.add_argument("--definition-root", type=Path, help="editable industry-pack root; defaults to Factory runtime/data")
    check = commands.add_parser("verify")
    check.add_argument("package", type=Path)
    compare = commands.add_parser("compare")
    compare.add_argument("left", type=Path)
    compare.add_argument("right", type=Path)
    args = parser.parse_args(argv)
    if args.command == "build":
        path, manifest = build_package(args.artifact, args.package_root, parent_version=args.parent_version,
                                       package_version=args.package_version, definition_root=args.definition_root)
        result = {"package": str(path), "package_digest": manifest["package_digest"]}
    elif args.command == "verify":
        manifest = verify(args.package)
        result = {"status": "verified", "package_digest": manifest["package_digest"]}
    else:
        result = compare_packages(args.left, args.right)
    print(json.dumps(result, ensure_ascii=False, indent=2))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
