"""Type inheritance closure over a TBOX."""

from __future__ import annotations

from ..ontology.tbox import TBox


class TypeClosure:
    def __init__(self, tbox: TBox) -> None:
        self.tbox = tbox

    def ancestors(self, class_id: str) -> tuple[str, ...]:
        result: list[str] = []
        current = str(class_id or "").strip()
        while current and current not in result:
            result.append(current)
            spec = self.tbox.classes.get(current)
            current = spec.parent_id if spec else ""
        return tuple(result)

    def is_instance_of(self, class_id: str, expected_class: str) -> bool:
        return expected_class in self.ancestors(class_id)


__all__ = ["TypeClosure"]
