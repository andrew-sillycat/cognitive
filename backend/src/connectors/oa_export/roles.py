"""OA导出包的文档角色判定规则。

这是connector的领域知识核心：区分输入文档与藏有人类拟办决定的输出文档。
防泄漏第一道闸门 —— routing_decision / circulation_history 必须标为 output_side，
其正文绝不能进入喂给模型的 input.text。
"""
from __future__ import annotations

import re
from dataclasses import dataclass

# 角色 -> IO归属 的固定映射
ROLE_IO_SIDE: dict[str, str] = {
    "incoming_main": "input",
    "incoming_attachment": "input",
    "doc_form": "context",
    "layout_file": "context",
    "routing_decision": "output",       # ← 金标源，防泄漏
    "circulation_history": "output",    # ← 金标源，防泄漏
    "duplicate": "context",
}

# 文件名 -> 角色 的规则（按优先级匹配，先命中先生效）
_ROLE_PATTERNS: list[tuple[str, re.Pattern[str]]] = [
    ("routing_decision", re.compile(r"转办处理表|拟办|处理表|办理单")),
    ("circulation_history", re.compile(r"抄送历程|历程信息|流转历程|办理历程")),
    ("doc_form", re.compile(r"公文表单|收文表单|文件表单")),
    ("layout_file", re.compile(r"版式文件")),
]


@dataclass(frozen=True)
class RoleVerdict:
    role: str
    io_side: str
    is_duplicate: bool


def _base_stem(filename: str) -> str:
    """去掉扩展名和 _1 / _2 之类的重复份后缀，得到基名。"""
    stem = re.sub(r"\.[^.]+$", "", filename)
    stem = re.sub(r"_\d+$", "", stem)
    return stem


def is_duplicate_copy(filename: str) -> bool:
    """带 _数字 后缀的是重复份（如 版式文件_1.pdf）。"""
    stem = re.sub(r"\.[^.]+$", "", filename)
    return bool(re.search(r"_\d+$", stem))


def classify_role(filename: str) -> RoleVerdict:
    """判定单个文件的角色与IO归属。

    未命中任何模式的文件默认视为来文正文（incoming_main）——
    符合硬约束："未提取到正文不代表阅知"，宁可当输入也不误判为无关。
    """
    dup = is_duplicate_copy(filename)
    for role, pattern in _ROLE_PATTERNS:
        if pattern.search(filename):
            return RoleVerdict(role=role, io_side=ROLE_IO_SIDE[role], is_duplicate=dup)
    # 兜底：正文类
    return RoleVerdict(role="incoming_main", io_side="input", is_duplicate=dup)
