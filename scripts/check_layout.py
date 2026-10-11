#!/usr/bin/env python3
"""Reject legacy product boundaries from the current Cognitive source tree."""

from __future__ import annotations

from pathlib import Path
import sys


ROOT = Path(__file__).resolve().parents[1]


def main() -> int:
    errors: list[str] = []

    for name in ("backend", "cognitive-app"):
        if (ROOT / name).exists():
            errors.append(f"legacy top-level directory exists: {name}/")

    forbidden_frontend = ROOT / "web" / "src" / "features"
    if forbidden_frontend.exists():
        errors.append("legacy frontend boundary exists: web/src/features/")

    # Scan current Cognitive source only. Onto-Model is an optional upstream
    # tool and keeps its own backend directory, so it is intentionally outside
    # this set.  `backend` is not a valid Cognitive boundary: new code must be
    # placed under a domain package (platform/foundry/aip/fde) or an entrypoint.
    source_roots = ("ontology", "platform", "foundry", "aip", "fde", "cognitive", "cmd", "internal")

    # Layer-direction rules (docs/2026-10-10-repository-layout-review-for-claude
    # §4): ontology depends on nothing in harvest; foundry never imports aip or
    # fde; aip never imports fde.
    layer_forbidden = {
        "ontology": ('"dintal.io/harvest',),
        "foundry": ('"dintal.io/harvest/aip', '"dintal.io/harvest/fde'),
        "aip": ('"dintal.io/harvest/fde',),
    }
    for root_name in source_roots:
        root = ROOT / root_name
        if not root.exists():
            continue
        for path in root.rglob("*"):
            if path.is_dir() and path.name.lower() == "backend":
                errors.append(f"forbidden Cognitive source directory: {path.relative_to(ROOT)}/")
        for path in root.rglob("*.go"):
            text = path.read_text(encoding="utf-8")
            if "dintal.io/harvest/backend" in text or "dintal.io/harvest/cognitive-app" in text:
                errors.append(f"legacy Go import in {path.relative_to(ROOT)}")

            # Domain packages must not acquire a dependency on the transitional
            # compatibility monolith. HTTP transport is the one deliberate
            # exception while its handlers are being split, so keep the guard
            # scoped to the domain packages.
            if root_name in {"foundry", "aip", "fde"} and "dintal.io/harvest/cognitive" in text:
                errors.append(f"domain package imports transitional cognitive package: {path.relative_to(ROOT)}")

            # Layer direction: ontology → platform → foundry → aip → fde.
            # Patterns carry a leading quote so only Go import specs match, not
            # prose in comments. platform is intentionally unconstrained here:
            # transport is the assembly-adjacent HTTP adapter and may reference
            # domain packages while handlers are being split.
            for forbidden in layer_forbidden.get(root_name, ()):
                if forbidden in text:
                    errors.append(
                        f"layer violation in {path.relative_to(ROOT)}: "
                        f"must not import {forbidden.lstrip(chr(34))}"
                    )

            # Only cmd/cognitive assembles the binary; nothing may import back
            # into an entrypoint.
            if root_name != "cmd" and '"dintal.io/harvest/cmd' in text:
                errors.append(f"domain code imports cmd entrypoint: {path.relative_to(ROOT)}")

    if errors:
        print("layout check failed:", file=sys.stderr)
        for error in errors:
            print(f"- {error}", file=sys.stderr)
        return 1

    print("layout check passed: current source uses ontology/platform/foundry/aip/fde/cmd/web boundaries with layer direction enforced")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
