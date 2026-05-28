from abc import ABC, abstractmethod
from typing import Any


class PipelineHandler(ABC):
    @abstractmethod
    async def execute(self, config: dict[str, Any], context: dict[str, Any]) -> Any:
        ...


class PipelineRegistry:
    def __init__(self):
        self._handlers: dict[str, PipelineHandler] = {}

    def register(self, name: str, handler: PipelineHandler) -> None:
        self._handlers[name] = handler

    def get(self, name: str) -> PipelineHandler:
        if name not in self._handlers:
            raise KeyError(f"Pipeline handler '{name}' not registered")
        return self._handlers[name]

    def list_handlers(self) -> list[str]:
        return list(self._handlers.keys())


pipeline_registry = PipelineRegistry()
