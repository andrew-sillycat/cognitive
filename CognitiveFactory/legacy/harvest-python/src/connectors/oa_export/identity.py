"""OA导出包的身份规范化。

物理文件夹名形如 a{UUID}a（首尾包裹 'a'），是OA系统导出约定。
我们不物理重命名，只在元数据里做可逆的去壳映射：
    source_dir  ->  package_uuid  ->  case_id
不变式：'a' + package_uuid + 'a' == source_dir
"""
from __future__ import annotations

import re
from dataclasses import dataclass

_WRAPPED_RE = re.compile(
    r"^a([0-9A-Fa-f]{8}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{12})a$"
)

NAMING_SCHEME = "oa-export-wrapped/1.0"


@dataclass(frozen=True)
class PackageIdentity:
    source_dir: str
    package_uuid: str
    case_id: str
    naming_scheme: str = NAMING_SCHEME

    def assert_reversible(self) -> None:
        """校验去壳可逆——source_dir必须能由package_uuid重建。"""
        if f"a{self.package_uuid}a" != self.source_dir:
            raise ValueError(
                f"命名不可逆: 'a'+{self.package_uuid}+'a' != {self.source_dir}"
            )


def normalize_package_id(source_dir: str) -> PackageIdentity:
    """从物理文件夹名派生规范身份。

    >>> ident = normalize_package_id("a0bedb97d-03dc-4de1-ad12-783d379cdc97a")
    >>> ident.package_uuid
    '0bedb97d-03dc-4de1-ad12-783d379cdc97'
    >>> ident.case_id
    'lb-0bedb97d'
    """
    m = _WRAPPED_RE.match(source_dir)
    if not m:
        raise ValueError(f"不符合 oa-export-wrapped 命名规则: {source_dir}")
    uuid = m.group(1)
    case_id = f"lb-{uuid[:8].lower()}"
    ident = PackageIdentity(source_dir=source_dir, package_uuid=uuid, case_id=case_id)
    ident.assert_reversible()
    return ident
