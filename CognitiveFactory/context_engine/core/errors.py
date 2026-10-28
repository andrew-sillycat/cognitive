"""Stable exception types for callers of the generic engine."""


class ContextEngineError(Exception):
    """Base class for expected ContextEngine failures."""


class ConfigurationError(ContextEngineError):
    """Raised when an industry pack or runtime configuration is invalid."""


class OntologyValidationError(ContextEngineError, ValueError):
    """Raised when a fact or relation violates an active TBOX."""


class SourceAdapterError(ContextEngineError, ValueError):
    """Raised when an input record cannot be normalized."""
