"""Context retrieval limits, independent of any industry pack.

The original migration only capped the number of resources per type.  Sierra's
context-engineering model also requires a bounded *relevance* slice, so this
policy now carries optional token and disclosure limits.  It remains
backwards-compatible with callers that only use ``max_items_per_type``.
"""

from __future__ import annotations

from dataclasses import dataclass


@dataclass(frozen=True)
class ContextPolicy:
    max_items_per_type: int = 20
    include_quarantined: bool = False
    token_budget: int | None = None
    disclosure_level: int | None = None
    progressive_disclosure: bool = True
    include_candidates: bool = False

    def __post_init__(self) -> None:
        if int(self.max_items_per_type) < 0:
            raise ValueError("max_items_per_type must be non-negative")
        if self.token_budget is not None and int(self.token_budget) <= 0:
            raise ValueError("token_budget must be positive when provided")
        if self.disclosure_level is not None and int(self.disclosure_level) < 0:
            raise ValueError("disclosure_level must be non-negative")

    @staticmethod
    def estimate_tokens(value: object) -> int:
        """Return a stable, conservative token estimate for a context item.

        This is deliberately not a model tokenizer.  It is a deterministic
        budget guard used before a provider-specific tokenizer is available.
        """

        if value is None:
            return 1
        if isinstance(value, str):
            return max(1, (len(value) + 3) // 4)
        if isinstance(value, dict):
            return max(1, sum(ContextPolicy.estimate_tokens(k) + ContextPolicy.estimate_tokens(v) for k, v in value.items()))
        if isinstance(value, (list, tuple, set, frozenset)):
            return max(1, sum(ContextPolicy.estimate_tokens(item) for item in value))
        return ContextPolicy.estimate_tokens(str(value))

    def apply(self, bundle: dict[str, list[dict]]) -> dict[str, list[dict]]:
        result: dict[str, list[dict]] = {}
        for key, items in bundle.items():
            filtered = [
                item for item in items
                if (self.include_quarantined or item.get("status") != "quarantined")
                and (self.include_candidates or item.get("status") != "candidate")
            ]
            result[key] = filtered[: self.max_items_per_type]
        return result


__all__ = ["ContextPolicy"]
