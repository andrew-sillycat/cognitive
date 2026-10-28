"""Reference MCP adapter for DeepSeek Harness.

The adapter is intentionally a thin protocol boundary.  It loads a verified
Reasoning Package, delegates context/reasoning/guard evaluation to the Python
runtime, and never executes an external action.
"""

from .package_loader import LoadedPackage, load_package

__all__ = ["LoadedPackage", "load_package"]
