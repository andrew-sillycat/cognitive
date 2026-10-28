#!/usr/bin/env python3
"""内容寻址的责任事实快照。

事实快照属于运行状态，不是知识，也不是评测答案。它只冻结一次已经完成的
责任事实抽取，使相同原文、相同抽取契约、相同知识版本、相同模型与相同代码
重复运行时复用完全相同的事实包。任何输入身份变化都会生成新的快照键。
"""

from __future__ import annotations

from copy import deepcopy
import hashlib
import json
from pathlib import Path
from typing import Any


SNAPSHOT_SCHEMA = "responsibility-fact-snapshot/1.0"
SUPPORTED_MODES = {"off", "reuse_or_create", "refresh"}


def _canonical_bytes(value: Any) -> bytes:
    return json.dumps(
        value,
        ensure_ascii=False,
        sort_keys=True,
        separators=(",", ":"),
    ).encode("utf-8")


def content_digest(value: Any) -> str:
    return hashlib.sha256(_canonical_bytes(value)).hexdigest()


def build_snapshot_identity(
    *,
    source_package: dict[str, Any],
    extraction_context: dict[str, Any],
    knowledge_fingerprint: str,
    contract_fingerprint: str,
    extractor_fingerprint: str,
    model_identity: dict[str, Any],
    extraction_ir_mode: str,
) -> dict[str, Any]:
    """构造快照身份；不得传入候选、角色结果或隐藏参考。"""
    identity = {
        "schema_version": SNAPSHOT_SCHEMA,
        "source_fingerprint": content_digest(source_package),
        "extraction_context_fingerprint": content_digest(extraction_context),
        "knowledge_fingerprint": str(knowledge_fingerprint or ""),
        "contract_fingerprint": str(contract_fingerprint or ""),
        "extractor_fingerprint": str(extractor_fingerprint or ""),
        "model_identity": {
            str(key): str(value)
            for key, value in sorted((model_identity or {}).items())
            if value not in (None, "")
        },
        "extraction_ir_mode": str(extraction_ir_mode or ""),
    }
    identity["snapshot_key"] = content_digest(identity)
    return identity


class FactSnapshotStore:
    """原子读写内容寻址快照；损坏或身份不匹配时失败关闭。"""

    def __init__(self, root: Path | str | None, *, mode: str = "off") -> None:
        normalized_mode = str(mode or "off")
        if normalized_mode not in SUPPORTED_MODES:
            raise ValueError(f"不支持的事实快照模式: {normalized_mode}")
        self.root = Path(root) if root is not None else None
        self.mode = normalized_mode
        if self.mode != "off" and self.root is None:
            raise ValueError("启用事实快照时必须配置快照目录")

    @property
    def enabled(self) -> bool:
        return self.mode != "off"

    def path_for(self, identity: dict[str, Any]) -> Path:
        if self.root is None:
            raise ValueError("事实快照目录未配置")
        key = str(identity.get("snapshot_key") or "")
        if len(key) != 64 or any(char not in "0123456789abcdef" for char in key):
            raise ValueError("事实快照键无效")
        return self.root / key[:2] / f"{key}.json"

    def load(self, identity: dict[str, Any]) -> dict[str, Any] | None:
        if not self.enabled or self.mode == "refresh":
            return None
        path = self.path_for(identity)
        if not path.is_file():
            return None
        payload = json.loads(path.read_text(encoding="utf-8"))
        if payload.get("schema_version") != SNAPSHOT_SCHEMA:
            raise ValueError(f"事实快照协议不匹配: {path}")
        if payload.get("identity") != identity:
            raise ValueError(f"事实快照身份不匹配: {path}")
        packet = payload.get("packet")
        if not isinstance(packet, dict):
            raise ValueError(f"事实快照缺少责任事实包: {path}")
        if content_digest(packet) != payload.get("packet_digest"):
            raise ValueError(f"事实快照内容校验失败: {path}")
        return deepcopy(packet)

    def save(
        self,
        identity: dict[str, Any],
        packet: dict[str, Any],
    ) -> Path | None:
        if not self.enabled:
            return None
        path = self.path_for(identity)
        path.parent.mkdir(parents=True, exist_ok=True)
        payload = {
            "schema_version": SNAPSHOT_SCHEMA,
            "identity": deepcopy(identity),
            "packet_digest": content_digest(packet),
            "packet": deepcopy(packet),
            "boundary": (
                "仅冻结原文责任事实；不包含候选排序、主办协办结论或隐藏参考"
            ),
        }
        temporary = path.with_suffix(path.suffix + ".tmp")
        temporary.write_text(
            json.dumps(payload, ensure_ascii=False, indent=2) + "\n",
            encoding="utf-8",
        )
        temporary.replace(path)
        return path


def snapshot_receipt(
    identity: dict[str, Any],
    *,
    mode: str,
    reused: bool,
) -> dict[str, Any]:
    return {
        "schema_version": "responsibility-fact-snapshot-receipt/1.0",
        "snapshot_key": identity.get("snapshot_key"),
        "source_fingerprint": identity.get("source_fingerprint"),
        "contract_fingerprint": identity.get("contract_fingerprint"),
        "knowledge_fingerprint": identity.get("knowledge_fingerprint"),
        "extractor_fingerprint": identity.get("extractor_fingerprint"),
        "model_identity": identity.get("model_identity") or {},
        "extraction_ir_mode": identity.get("extraction_ir_mode"),
        "mode": mode,
        "status": "reused" if reused else "created",
        "boundary": "同一身份重复运行复用冻结事实；身份变化自动生成新快照",
    }
