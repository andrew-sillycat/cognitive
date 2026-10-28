"""S1 封存阶段：读取一个OA导出文件夹，产出不可变的 L1 EvidencePackage。

原始文件原地只读，不搬移、不改名。只计算指纹、判定角色，写出元数据描述。
"""
from __future__ import annotations

import hashlib
from pathlib import Path
from typing import Any

from .identity import normalize_package_id
from .roles import classify_role

SCHEMA_VERSION = "oa-replay/evidence-package/1.0"

_FORMAT_BY_SUFFIX = {
    ".pdf": "pdf", ".ofd": "ofd", ".docx": "docx", ".doc": "doc",
    ".xlsx": "xlsx", ".xls": "xls", ".txt": "txt",
}


def _sha256_file(path: Path) -> str:
    h = hashlib.sha256()
    with path.open("rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def _file_format(name: str) -> str:
    suffix = Path(name).suffix.lower()
    return _FORMAT_BY_SUFFIX.get(suffix, "unknown")


def seal_package(
    package_dir: Path,
    *,
    batch_id: str,
    sealed_at: str,
    classification: str = "internal",
) -> dict[str, Any]:
    """封存一个证据包目录，返回符合 evidence_package.schema.json 的对象。

    sealed_at 由调用方传入（ISO时间戳），保持可复现，不在函数内取系统时间。
    """
    if not package_dir.is_dir():
        raise NotADirectoryError(f"证据包目录不存在: {package_dir}")

    ident = normalize_package_id(package_dir.name)

    files: list[dict[str, Any]] = []
    for path in sorted(package_dir.iterdir()):
        if not path.is_file() or path.name.startswith("."):
            continue
        verdict = classify_role(path.name)
        role = "duplicate" if verdict.is_duplicate else verdict.role
        io_side = "context" if verdict.is_duplicate else verdict.io_side
        files.append({
            "path": path.name,
            "sha256": _sha256_file(path),
            "size_bytes": path.stat().st_size,
            "format": _file_format(path.name),
            "role": role,
            "io_side": io_side,
        })

    manifest_sha256 = hashlib.sha256(
        "\n".join(sorted(f["sha256"] for f in files)).encode("utf-8")
    ).hexdigest()

    return {
        "schema_version": SCHEMA_VERSION,
        "source_dir": ident.source_dir,
        "package_uuid": ident.package_uuid,
        "case_id": ident.case_id,
        "batch_id": batch_id,
        "naming_scheme": ident.naming_scheme,
        "sealed_at": sealed_at,
        "classification": classification,
        "files": files,
        "manifest_sha256": manifest_sha256,
        "invariants": {
            "reversible_naming": "'a' + package_uuid + 'a' == source_dir",
        },
    }
