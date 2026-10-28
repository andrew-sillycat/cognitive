"""Generic name for the ABOX store; kept separate from ontology loaders."""

from ..ontology.abox import ABoxGraph


class ABoxStore(ABoxGraph):
    """ABOX store facade used by runtime services."""


__all__ = ["ABoxStore"]
