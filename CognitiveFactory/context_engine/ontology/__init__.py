"""TBOX schema and ABOX fact graph primitives."""

from .abox import ABoxGraph
from .loader import load_industry_json, load_json, load_tbox
from .registry import OntologyRegistry
from .tbox import TBox, retail_tbox
from .validator import validate_graph

__all__ = [
    "ABoxGraph",
    "OntologyRegistry",
    "TBox",
    "load_industry_json",
    "load_json",
    "load_tbox",
    "retail_tbox",
    "validate_graph",
]
