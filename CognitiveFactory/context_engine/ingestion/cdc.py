from .base import MappingSourceAdapter
from ..core.provenance import SourceKind


class CdcAdapter(MappingSourceAdapter):
    def __init__(self) -> None:
        super().__init__(SourceKind.CDC)


__all__ = ["CdcAdapter"]
