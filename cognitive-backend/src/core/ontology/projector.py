from dataclasses import dataclass, field
from typing import Any

from src.core.ontology.schema import EntityTypeDef, OntologyModel


@dataclass
class SchedulerView:
    entity_type: str
    freshness_rules: dict[str, dict[str, str]]
    sources: list[dict[str, Any]]


@dataclass
class ValidatorView:
    entity_type: str
    required_fields: list[str]
    validation_rules: dict[str, dict[str, Any]]
    identity_fields: list[str]


@dataclass
class StorageRouterView:
    entity_type: str
    primary: str
    attachments: str
    conflict_strategy: str


class OntologyProjector:
    def __init__(self, ontology: OntologyModel):
        self.ontology = ontology

    def scheduler_view(self, entity_type: str) -> SchedulerView:
        et = self._get_entity_type(entity_type)
        return SchedulerView(
            entity_type=entity_type,
            freshness_rules={
                k: {"interval": v.interval, "priority": v.priority}
                for k, v in et.freshness.items()
            },
            sources=[s.model_dump() for s in et.sources],
        )

    def validator_view(self, entity_type: str) -> ValidatorView:
        et = self._get_entity_type(entity_type)
        required = [k for k, v in et.properties.items() if v.required]
        rules = {}
        for k, v in et.properties.items():
            if v.validation:
                rules[k] = v.validation.model_dump(exclude_none=True)
        return ValidatorView(
            entity_type=entity_type,
            required_fields=required,
            validation_rules=rules,
            identity_fields=et.identity_fields,
        )

    def storage_router_view(self, entity_type: str) -> StorageRouterView:
        et = self._get_entity_type(entity_type)
        return StorageRouterView(
            entity_type=entity_type,
            primary=et.storage.primary,
            attachments=et.storage.attachments,
            conflict_strategy=et.conflict_strategy,
        )

    def _get_entity_type(self, name: str) -> EntityTypeDef:
        if name not in self.ontology.entity_types:
            raise KeyError(f"Entity type '{name}' not found")
        return self.ontology.entity_types[name]
