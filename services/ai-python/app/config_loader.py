import os
from pathlib import Path
from typing import Any

import yaml


def load_config() -> dict[str, Any]:
    path = Path(os.getenv("AIOPS_AI_CONFIG", default_config_path()))
    if not path.exists():
        return {}
    with path.open("r", encoding="utf-8") as file:
        data = yaml.safe_load(file) or {}
    if not isinstance(data, dict):
        return {}
    return data


def get(config: dict[str, Any], dotted_key: str, fallback: Any) -> Any:
    current: Any = config
    for part in dotted_key.split("."):
        if not isinstance(current, dict) or part not in current:
            return fallback
        current = current[part]
    return current


def get_env(name: str, fallback: Any) -> Any:
    value = os.getenv(name)
    return value if value not in (None, "") else fallback


def get_bool_env(name: str, fallback: bool) -> bool:
    value = os.getenv(name)
    if value in (None, ""):
        return fallback
    return value.lower() in ("1", "true", "yes", "on")


def get_int_env(name: str, fallback: int) -> int:
    value = os.getenv(name)
    if value in (None, ""):
        return fallback
    try:
        return int(value)
    except ValueError:
        return fallback


def get_float_env(name: str, fallback: float) -> float:
    value = os.getenv(name)
    if value in (None, ""):
        return fallback
    try:
        return float(value)
    except ValueError:
        return fallback


def default_config_path() -> str:
    candidates = [
        Path("config.yml"),
        Path("../../config/ai-python.yaml"),
        Path("config/ai-python.yaml"),
    ]
    for candidate in candidates:
        if candidate.exists():
            return str(candidate)
    return "config.yml"
