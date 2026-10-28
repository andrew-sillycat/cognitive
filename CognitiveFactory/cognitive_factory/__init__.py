"""Canonical short namespace for Cognitive Factory."""

from context_engine import (
    ARTIFACT_SCHEMA,
    BuildResult,
    CognitiveEngineArtifact,
    CognitiveFactory,
    CognitiveRuntime,
    FACTORY_SCHEMA,
    FACTORY_VERSION,
    FactoryError,
    InferenceMachineArtifact,
    PRIMITIVE_KINDS,
    DraftIssue,
    PrimitiveChange,
    PrimitiveDraft,
    PrimitiveDraftReport,
    PrimitiveGenerator,
    PrimitiveWorkspace,
    PROTOCOL_VERSION,
    ReasoningPackage,
    ReleaseBlockedError,
    TestReport,
    ValidationIssue,
    ValidationReport,
    VerificationReport,
    validate_draft,
)
from eval.dataset_registry import (
    DATASET_SCHEMA,
    DatasetManifest,
    DatasetRegistry,
    SQLiteDatasetRegistry,
    content_digest,
    validate_dataset_payload,
)


def __getattr__(name: str):
    """Load catalog helpers lazily so ``python -m`` has no import warning."""

    if name in {
        "CATALOG_SCHEMA",
        "SOLUTION_STATUSES",
        "SolutionCatalog",
        "SolutionCatalogEntry",
        "load_solution_catalog",
        "MANIFEST_SCHEMA",
        "SolutionManifest",
        "load_solution_manifest",
    }:
        from . import solution_catalog, solution_manifest

        module = solution_catalog if name in {
            "CATALOG_SCHEMA",
            "SOLUTION_STATUSES",
            "SolutionCatalog",
            "SolutionCatalogEntry",
            "load_solution_catalog",
        } else solution_manifest
        return getattr(module, name)
    raise AttributeError(name)

__all__ = [
    "ARTIFACT_SCHEMA",
    "CATALOG_SCHEMA",
    "BuildResult",
    "DATASET_SCHEMA",
    "CognitiveEngineArtifact",
    "CognitiveFactory",
    "CognitiveRuntime",
    "FACTORY_SCHEMA",
    "FACTORY_VERSION",
    "FactoryError",
    "DatasetManifest",
    "DatasetRegistry",
    "InferenceMachineArtifact",
    "PRIMITIVE_KINDS",
    "DraftIssue",
    "PrimitiveChange",
    "PrimitiveDraft",
    "PrimitiveDraftReport",
    "PrimitiveGenerator",
    "PrimitiveWorkspace",
    "PROTOCOL_VERSION",
    "ReasoningPackage",
    "ReleaseBlockedError",
    "SOLUTION_STATUSES",
    "SolutionCatalog",
    "SolutionCatalogEntry",
    "SQLiteDatasetRegistry",
    "TestReport",
    "ValidationIssue",
    "ValidationReport",
    "VerificationReport",
    "validate_draft",
    "content_digest",
    "validate_dataset_payload",
    "load_solution_catalog",
    "MANIFEST_SCHEMA",
    "SolutionManifest",
    "load_solution_manifest",
]
