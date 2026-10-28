from .base import MappingSourceAdapter
from ..core.provenance import SourceKind


class BusinessPullAdapter(MappingSourceAdapter):
    def __init__(self) -> None:
        super().__init__(SourceKind.BUSINESS_PULL)


__all__ = ["BusinessPullAdapter"]
