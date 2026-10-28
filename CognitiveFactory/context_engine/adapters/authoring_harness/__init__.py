"""CognitiveFactory authoring adapter for Codex/DeepSeek-style Harnesses.

This adapter is a thin protocol boundary.  It delegates semantic authority to
the CognitiveFactory HTTP API and never embeds ontology rules or executes
runtime actions.
"""

from .client import FactoryAuthoringClient

__all__ = ["FactoryAuthoringClient"]
