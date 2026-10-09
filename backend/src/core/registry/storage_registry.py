from abc import ABC, abstractmethod
from typing import Any


class StorageAdapter(ABC):
    @abstractmethod
    async def write(self, key: str, data: Any, metadata: dict | None = None) -> str:
        ...

    @abstractmethod
    async def read(self, key: str) -> Any:
        ...

    @abstractmethod
    async def exists(self, key: str) -> bool:
        ...


class StorageRegistry:
    def __init__(self):
        self._adapters: dict[str, StorageAdapter] = {}

    def register(self, name: str, adapter: StorageAdapter) -> None:
        self._adapters[name] = adapter

    def get(self, name: str) -> StorageAdapter:
        if name not in self._adapters:
            raise KeyError(f"Storage adapter '{name}' not registered")
        return self._adapters[name]

    def list_adapters(self) -> list[str]:
        return list(self._adapters.keys())


storage_registry = StorageRegistry()
