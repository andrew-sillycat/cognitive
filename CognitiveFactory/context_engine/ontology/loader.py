"""Load versioned TBOX and supporting JSON configuration."""

from __future__ import annotations

import json
from pathlib import Path
from typing import Any

from ..core.errors import ConfigurationError
from .tbox import TBox


def load_json(path: str | Path) -> dict[str, Any]:
    source = Path(path)
    if not source.is_file():
        raise ConfigurationError(f"configuration file not found: {source}")
    try:
        value = json.loads(source.read_text(encoding="utf-8"))
    except json.JSONDecodeError as exc:
        raise ConfigurationError(f"invalid JSON: {source}") from exc
    if not isinstance(value, dict):
        raise ConfigurationError(f"configuration root must be an object: {source}")
    return value


def load_tbox(data_dir: str | Path) -> TBox:
    try:
        return TBox.from_directory(data_dir)
    except (OSError, KeyError, TypeError, ValueError) as exc:
        raise ConfigurationError(f"cannot load TBOX from {data_dir}") from exc


def load_industry_json(data_dir: str | Path, relative_path: str) -> dict[str, Any]:
    return load_json(Path(data_dir) / relative_path)


__all__ = ["load_industry_json", "load_json", "load_tbox"]
