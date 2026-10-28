"""Evidence-backed identity links for cross-system/cross-channel continuity."""

from __future__ import annotations

from dataclasses import dataclass
from typing import Any, Iterable, Mapping, Optional

from ..core.provenance import Provenance


@dataclass(frozen=True)
class IdentityLink:
    canonical_id: str
    external_id: str
    source_system: str
    provenance: Provenance | Mapping[str, Any]
    confidence: float = 1.0
    status: str = "asserted"

    def __post_init__(self) -> None:
        for name in ("canonical_id", "external_id", "source_system"):
            value = str(getattr(self, name) or "").strip()
            if not value:
                raise ValueError("%s must not be blank" % name)
            object.__setattr__(self, name, value)
        if not isinstance(self.provenance, (Provenance, Mapping)):
            raise TypeError("provenance must be a Provenance or mapping")
        confidence = float(self.confidence)
        if not 0.0 <= confidence <= 1.0:
            raise ValueError("confidence must be between 0 and 1")
        object.__setattr__(self, "confidence", confidence)
        status = str(self.status or "").strip()
        if status not in {"asserted", "candidate", "quarantined"}:
            raise ValueError("unsupported identity status: %s" % status)
        object.__setattr__(self, "status", status)

    def to_dict(self) -> dict[str, Any]:
        provenance = self.provenance.to_dict() if isinstance(self.provenance, Provenance) else dict(self.provenance)
        return {
            "kind": "identity_link",
            "canonical_id": self.canonical_id,
            "external_id": self.external_id,
            "source_system": self.source_system,
            "provenance": provenance,
            "confidence": self.confidence,
            "status": self.status,
        }


class IdentityResolver:
    """Deterministic one-to-one external-key resolver.

    Ambiguous links are rejected instead of being silently merged.  Candidate
    links can be stored for review, but ``resolve`` returns only asserted links
    by default.
    """

    def __init__(self, links: Iterable[IdentityLink] = ()) -> None:
        self._by_external: dict[tuple[str, str], IdentityLink] = {}
        for link in links:
            self.link(link)

    def link(self, link: IdentityLink) -> IdentityLink:
        if not isinstance(link, IdentityLink):
            raise TypeError("link must be an IdentityLink")
        key = (link.source_system, link.external_id)
        existing = self._by_external.get(key)
        if existing is not None and existing.canonical_id != link.canonical_id:
            raise ValueError("ambiguous identity link: %s/%s" % key)
        self._by_external[key] = link
        return link

    add = link

    def resolve(self, external_id: str, source_system: str, *, include_candidates: bool = False) -> Optional[str]:
        link = self._by_external.get((str(source_system or "").strip(), str(external_id or "").strip()))
        if link is None or link.status == "quarantined" or (link.status == "candidate" and not include_candidates):
            return None
        return link.canonical_id

    def for_canonical(self, canonical_id: str, *, include_candidates: bool = False) -> tuple[IdentityLink, ...]:
        wanted = str(canonical_id or "").strip()
        return tuple(
            link
            for key, link in sorted(self._by_external.items())
            if link.canonical_id == wanted
            and link.status != "quarantined"
            and (include_candidates or link.status != "candidate")
        )

    def snapshot(self) -> list[dict[str, Any]]:
        return [link.to_dict() for _, link in sorted(self._by_external.items())]


__all__ = ["IdentityLink", "IdentityResolver"]
