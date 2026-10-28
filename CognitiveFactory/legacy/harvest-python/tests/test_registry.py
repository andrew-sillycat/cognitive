import pytest

from src.core.registry.conflict_registry import (
    ConflictRegistry,
    HighestTrust,
    LatestWins,
    conflict_registry,
)
from src.core.registry.pipeline_registry import PipelineRegistry, pipeline_registry
from src.core.registry.storage_registry import StorageRegistry, storage_registry


def test_conflict_latest_wins():
    strategy = LatestWins()
    existing = {"brand": "比亚迪", "confidence": 0.9}
    incoming = {"brand": "比亚迪", "confidence": 0.7}
    assert strategy.resolve(existing, incoming) == incoming


def test_conflict_highest_trust():
    strategy = HighestTrust()
    existing = {"brand": "比亚迪", "confidence": 0.9}
    incoming = {"brand": "BYD", "confidence": 0.7}
    assert strategy.resolve(existing, incoming) == existing

    incoming_higher = {"brand": "比亚迪汽车", "confidence": 0.95}
    assert strategy.resolve(existing, incoming_higher) == incoming_higher


def test_conflict_registry_builtin():
    assert conflict_registry.get("latest_wins") is not None
    assert conflict_registry.get("highest_trust") is not None


def test_conflict_registry_missing():
    with pytest.raises(KeyError):
        conflict_registry.get("nonexistent")


def test_pipeline_registry():
    reg = PipelineRegistry()
    assert reg.list_handlers() == []
    with pytest.raises(KeyError):
        reg.get("missing")


def test_storage_registry():
    reg = StorageRegistry()
    assert reg.list_adapters() == []
    with pytest.raises(KeyError):
        reg.get("missing")
