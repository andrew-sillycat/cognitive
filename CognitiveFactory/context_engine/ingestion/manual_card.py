from .base import MappingSourceAdapter
from ..core.provenance import SourceKind


class ManualCardAdapter(MappingSourceAdapter):
    def __init__(self) -> None:
        super().__init__(SourceKind.MANUAL_CARD)


__all__ = ["ManualCardAdapter"]
