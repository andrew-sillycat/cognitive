from typing import Any

from pydantic import BaseModel, Field


class ValidationDef(BaseModel):
    min: float | int | None = None
    max: float | int | None = None
    pattern: str | None = None
    enum: list[str] | None = None


class PropertyDef(BaseModel):
    type: str
    required: bool = False
    description: str = ""
    validation: ValidationDef | None = None


class SourceDef(BaseModel):
    type: str
    pipeline: str
    config: dict[str, Any] = Field(default_factory=dict)


class FreshnessDef(BaseModel):
    interval: str
    priority: str = "normal"


class StorageDef(BaseModel):
    primary: str = "registry"
    attachments: str = "obs"


class EntityTypeDef(BaseModel):
    description: str = ""
    identity_fields: list[str]
    properties: dict[str, PropertyDef]
    sources: list[SourceDef] = Field(default_factory=list)
    freshness: dict[str, FreshnessDef] = Field(default_factory=dict)
    storage: StorageDef = Field(default_factory=StorageDef)
    conflict_strategy: str = "latest_wins"


class OntologyModel(BaseModel):
    version: str
    domain: str
    description: str = ""
    entity_types: dict[str, EntityTypeDef]
