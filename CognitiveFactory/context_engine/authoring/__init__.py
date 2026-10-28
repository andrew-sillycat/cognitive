"""Small authoring contracts for AI-generated ontology changes.

The authoring layer deliberately stops at a reviewable draft.  It does not
silently mutate a published pack or execute a runtime action.  A caller can
feed the same draft to a UI, a review queue, or a pack compiler.
"""

from .primitives import (
    PRIMITIVE_KINDS,
    DraftIssue,
    PrimitiveChange,
    PrimitiveDraft,
    PrimitiveDraftReport,
    PrimitiveGenerator,
    PrimitiveWorkspace,
    validate_draft,
)

__all__ = [
    "PRIMITIVE_KINDS",
    "DraftIssue",
    "PrimitiveChange",
    "PrimitiveDraft",
    "PrimitiveDraftReport",
    "PrimitiveGenerator",
    "PrimitiveWorkspace",
    "validate_draft",
]
