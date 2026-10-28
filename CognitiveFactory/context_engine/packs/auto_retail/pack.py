"""Automotive retail pack entry point."""

from ..contract import IndustryPack
from ..loader import load_industry_pack


def load() -> IndustryPack:
    return load_industry_pack("auto_retail")


__all__ = ["load"]
