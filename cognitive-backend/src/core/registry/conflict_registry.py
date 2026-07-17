from abc import ABC, abstractmethod
from typing import Any


class ConflictStrategy(ABC):
    @abstractmethod
    def resolve(self, existing: dict[str, Any], incoming: dict[str, Any]) -> dict[str, Any]:
        ...


class LatestWins(ConflictStrategy):
    def resolve(self, existing: dict[str, Any], incoming: dict[str, Any]) -> dict[str, Any]:
        return incoming


class HighestTrust(ConflictStrategy):
    def resolve(self, existing: dict[str, Any], incoming: dict[str, Any]) -> dict[str, Any]:
        if incoming.get("confidence", 0) >= existing.get("confidence", 0):
            return incoming
        return existing


class ConflictRegistry:
    def __init__(self):
        self._strategies: dict[str, ConflictStrategy] = {}

    def register(self, name: str, strategy: ConflictStrategy) -> None:
        self._strategies[name] = strategy

    def get(self, name: str) -> ConflictStrategy:
        if name not in self._strategies:
            raise KeyError(f"Conflict strategy '{name}' not registered")
        return self._strategies[name]


conflict_registry = ConflictRegistry()
conflict_registry.register("latest_wins", LatestWins())
conflict_registry.register("highest_trust", HighestTrust())
