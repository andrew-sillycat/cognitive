import uuid
from datetime import datetime

from sqlalchemy import DateTime, Enum, ForeignKey, String, Text, func
from sqlalchemy.orm import Mapped, mapped_column

from src.core.models.base import Base
from src.core.types import TaskStatus


class AcquisitionTask(Base):
    __tablename__ = "acquisition_tasks"

    id: Mapped[str] = mapped_column(
        String(36), primary_key=True, default=lambda: str(uuid.uuid4())
    )
    source_id: Mapped[str] = mapped_column(
        String(36), ForeignKey("source_registry.id"), index=True
    )
    entity_type: Mapped[str] = mapped_column(String(100))
    status: Mapped[str] = mapped_column(
        Enum(TaskStatus), default=TaskStatus.QUEUED
    )
    raw_oss_path: Mapped[str | None] = mapped_column(String(500), nullable=True)
    trace_id: Mapped[str] = mapped_column(
        String(36), default=lambda: str(uuid.uuid4())
    )
    error_message: Mapped[str | None] = mapped_column(Text, nullable=True)
    created_at: Mapped[datetime] = mapped_column(
        DateTime, server_default=func.now()
    )
    updated_at: Mapped[datetime] = mapped_column(
        DateTime, server_default=func.now(), onupdate=func.now()
    )
