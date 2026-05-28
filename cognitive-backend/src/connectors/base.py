from abc import ABC, abstractmethod
from dataclasses import dataclass
from typing import Any


@dataclass
class CrawlResult:
    content: str
    content_type: str
    url: str
    metadata: dict[str, Any]


class BaseConnector(ABC):
    @abstractmethod
    async def fetch(self, config: dict[str, Any]) -> CrawlResult:
        ...
