from dataclasses import dataclass, field
from enum import Enum
from typing import Any


class QualityState(str, Enum):
    UNVERIFIED = "unverified"
    VERIFIED = "verified"
    REJECTED = "rejected"


class SyncState(str, Enum):
    PENDING = "pending"
    SYNCED = "synced"
    STALE = "stale"


class TaskStatus(str, Enum):
    QUEUED = "queued"
    CRAWLING = "crawling"
    EXTRACTING = "extracting"
    VALIDATING = "validating"
    INDEXING = "indexing"
    DONE = "done"
    FAILED = "failed"


@dataclass
class ExtractionResult:
    entity_type: str
    identity_fields: dict[str, Any]
    props: dict[str, Any]
    confidence: float
    trace_id: str
    source_id: str
    raw_oss_path: str


@dataclass
class ValidatedEntityDelta:
    entity_type: str
    identity_fields: dict[str, Any]
    props: dict[str, Any]
    confidence: float
    trace_id: str
    source_id: str
    raw_oss_path: str
    validation_passed: bool
    validation_errors: list[str] = field(default_factory=list)
