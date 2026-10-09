"""OA导出包 connector —— 把OA系统导出的证据包规范化为可评测的回放案例。

阶段：S1 seal(封存) -> S2 extract(抽取) -> S3 classify(角色) -> S4 dedup(去重) -> S5 align(对齐)
S1/S3 已实现；S2 抽取依赖 doc-providers（OFD/PDF->text），后续接入。
"""
from .identity import PackageIdentity, normalize_package_id
from .roles import RoleVerdict, classify_role, is_duplicate_copy
from .seal import seal_package

__all__ = [
    "PackageIdentity",
    "normalize_package_id",
    "RoleVerdict",
    "classify_role",
    "is_duplicate_copy",
    "seal_package",
]
