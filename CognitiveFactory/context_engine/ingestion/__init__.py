"""Source adapter interfaces and built-in channel adapters."""

from .base import MappingSourceAdapter, SourceAdapter, SourceProjection, adapt_mapping
from .business_pull import BusinessPullAdapter
from .cdc import CdcAdapter
from .dialogue import DialogueAdapter
from .manual_card import ManualCardAdapter

__all__ = [
    "BusinessPullAdapter",
    "CdcAdapter",
    "DialogueAdapter",
    "ManualCardAdapter",
    "MappingSourceAdapter",
    "SourceAdapter",
    "SourceProjection",
    "adapt_mapping",
]
