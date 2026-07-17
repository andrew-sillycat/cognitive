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


# ─── ConnectorProfile 三层模型 ───


class OutputSchemaDef(BaseModel):
    entity_type: str
    fields: list[str]
    relations: list[dict[str, str]] = Field(default_factory=list)


class ExtractionDef(BaseModel):
    method: str = "css_extract"
    fallback: str | None = None


class QualityDef(BaseModel):
    trust_level: str = "industry"
    min_confidence: float = 0.7
    cross_validate_with: list[str] = Field(default_factory=list)


class PaginationDef(BaseModel):
    type: str = "page_number"
    param: str = "page"
    max: int = 20


class SiteDef(BaseModel):
    id: str
    base_url: str
    list_path: str = ""
    detail_path: str = ""
    selectors: dict[str, str] = Field(default_factory=dict)
    pagination: PaginationDef | None = None
    schedule: dict[str, str] = Field(default_factory=dict)
    rate_limit: dict[str, Any] = Field(default_factory=dict)


class ConnectorProfileDef(BaseModel):
    id: str
    connector_type: str
    name: str = ""
    output_schema: OutputSchemaDef
    extraction: ExtractionDef = Field(default_factory=ExtractionDef)
    quality: QualityDef = Field(default_factory=QualityDef)
    sites: list[SiteDef] = Field(default_factory=list)


class ConnectorProfilesModel(BaseModel):
    connector_profiles: list[ConnectorProfileDef]
