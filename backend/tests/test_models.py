from src.core.models import (
    AcquisitionTask,
    Base,
    Entity,
    EntityProvenance,
    ProvenanceMutation,
    SourceRegistry,
)
from src.core.types import QualityState, SyncState, TaskStatus


def test_models_importable():
    assert Entity.__tablename__ == "entities"
    assert SourceRegistry.__tablename__ == "source_registry"
    assert AcquisitionTask.__tablename__ == "acquisition_tasks"
    assert EntityProvenance.__tablename__ == "entity_provenance"
    assert ProvenanceMutation.__tablename__ == "provenance_mutations"


def test_base_metadata_has_all_tables():
    tables = Base.metadata.tables.keys()
    assert "entities" in tables
    assert "source_registry" in tables
    assert "acquisition_tasks" in tables
    assert "entity_provenance" in tables
    assert "provenance_mutations" in tables


def test_enums():
    assert QualityState.UNVERIFIED == "unverified"
    assert QualityState.VERIFIED == "verified"
    assert QualityState.REJECTED == "rejected"
    assert SyncState.PENDING == "pending"
    assert TaskStatus.QUEUED == "queued"
    assert TaskStatus.DONE == "done"
