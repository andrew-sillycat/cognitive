import uuid
from datetime import datetime

from sqlalchemy import JSON, DateTime, Enum, String, Text, func
from sqlalchemy.orm import Mapped, mapped_column

from src.core.models.base import Base
from src.core.types import QualityState, SyncState


class Entity(Base):
    __tablename__ = "entities"

    id: Mapped[str] = mapped_column(
        String(36), primary_key=True, default=lambda: str(uuid.uuid4())
    )
    entity_type: Mapped[str] = mapped_column(String(100), index=True)
    tenant_id: Mapped[str] = mapped_column(String(50), index=True, default="default")
    content_hash: Mapped[str] = mapped_column(String(64), index=True)
    identity_fields: Mapped[dict] = mapped_column(JSON, nullable=False)
    props: Mapped[dict] = mapped_column(JSON, nullable=False, default=dict)
    sync_state: Mapped[str] = mapped_column(
        Enum(SyncState), default=SyncState.PENDING
    )
    quality_state: Mapped[str] = mapped_column(
        Enum(QualityState), default=QualityState.UNVERIFIED
    )
    oss_refs: Mapped[dict | None] = mapped_column(JSON, nullable=True)
    created_at: Mapped[datetime] = mapped_column(
        DateTime, server_default=func.now()
    )
    updated_at: Mapped[datetime] = mapped_column(
        DateTime, server_default=func.now(), onupdate=func.now()
    )
