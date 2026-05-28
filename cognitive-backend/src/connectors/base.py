from abc import ABC, abstractmethod
from dataclasses import dataclass, field
from typing import Any


@dataclass
class CrawlResult:
    content: str
    content_type: str
    url: str
    metadata: dict[str, Any]
    items: list[dict[str, Any]] = field(default_factory=list)


class BaseConnector(ABC):
    @abstractmethod
    async def fetch(self, config: dict[str, Any]) -> CrawlResult:
        ...


class ConnectorRegistry:
    def __init__(self):
        self._connectors: dict[str, type[BaseConnector]] = {}

    def register(self, name: str, cls: type[BaseConnector]) -> None:
        self._connectors[name] = cls

    def get(self, name: str) -> type[BaseConnector]:
        if name not in self._connectors:
            raise KeyError(f"Connector type '{name}' not registered")
        return self._connectors[name]


connector_registry = ConnectorRegistry()
