from .base import MappingSourceAdapter
from ..core.provenance import SourceKind


class DialogueAdapter(MappingSourceAdapter):
    def __init__(self) -> None:
        super().__init__(SourceKind.DIALOGUE)


__all__ = ["DialogueAdapter"]
