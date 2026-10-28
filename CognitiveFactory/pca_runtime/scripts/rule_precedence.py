"""规则层级与冲突排序。

规则层级是治理定义，不是业务人员填写的分数。运行时只使用知识文件中
声明的层级顺序和同层具体性；旧版 ``precedence_rank`` 仅作为迁移期间的
兼容字段，不能出现在新的规则投影中。
"""

from __future__ import annotations

from typing import Any


class RuleOrdering:
    """把语义化规则层级编译成稳定、可解释的排序键。"""

    def __init__(self, definition: dict[str, Any]) -> None:
        if not isinstance(definition, dict):
            raise ValueError("规则排序定义必须是对象")
        raw_levels = definition.get("层级顺序") or []
        levels: list[dict[str, str]] = []
        for raw in raw_levels:
            if isinstance(raw, str):
                levels.append({"代码": raw, "名称": raw})
            elif isinstance(raw, dict) and str(raw.get("代码") or "").strip():
                levels.append({
                    "代码": str(raw["代码"]).strip(),
                    "名称": str(raw.get("名称") or raw["代码"]).strip(),
                })
        if not levels:
            raise ValueError("规则排序定义缺少层级顺序")
        self.levels = levels
        self._level_rank = {
            row["代码"]: len(levels) - index
            for index, row in enumerate(levels)
        }
        self._level_name = {row["代码"]: row["名称"] for row in levels}
        self.criteria = [
            item
            for item in definition.get("同层具体性顺序") or []
            if isinstance(item, dict) and str(item.get("字段") or "").strip()
        ]

    @staticmethod
    def _rule_code(rule: dict[str, Any]) -> str:
        return str(
            rule.get("规则层级代码")
            or rule.get("规则层级")
            or rule.get("优先语义")
            or rule.get("precedence")
            or ""
        ).strip()

    def _specificity(self, rule: dict[str, Any]) -> tuple[int, ...]:
        values: list[int] = []
        for criterion in self.criteria:
            field = str(criterion.get("字段") or "")
            expected = criterion.get("等于")
            values.append(int(rule.get(field) == expected))
        return tuple(values)

    def key(self, rule: dict[str, Any]) -> tuple[Any, ...]:
        """返回可供 ``max`` 使用的排序键，越大越强。"""
        code = self._rule_code(rule)
        if code in self._level_rank:
            return (
                self._level_rank[code],
                self._specificity(rule),
            )

        # 只给旧测试夹具和迁移数据一个过渡期兼容入口。生产规则必须有
        # 规则层级代码；新规则缺失时应由治理校验发现，而不是静默猜测。
        legacy_rank = int(
            rule.get("优先级")
            or rule.get("precedence_rank")
            or 0
        )
        return (
            0,
            self._specificity(rule),
            legacy_rank,
        )

    def describe(self, rule: dict[str, Any]) -> dict[str, Any]:
        code = self._rule_code(rule)
        if code in self._level_name:
            matched = [
                str(item.get("名称") or item.get("字段") or "")
                for item, flag in zip(self.criteria, self._specificity(rule))
                if flag
            ]
            return {
                "规则层级代码": code,
                "规则层级": self._level_name[code],
                "同层具体性": matched,
            }
        return {
            "规则层级代码": "legacy",
            "规则层级": "迁移兼容规则",
            "同层具体性": [],
        }
