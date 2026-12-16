"""Per-machine slot capacity profiles and active machine resolution.

Each profile sets the default capacities for the machine-wide slots in
``scripts/machine_slot.py``:

- ``minipc``: 1 build place, 1 browser place (also the safe fallback default).
- ``wsl``: 2 build places, 1 browser place.

Active machine resolution order (first match wins):

1. ``CHRONICLER_MACHINE`` environment variable (stripped, lowercased).
2. Host config file ``~/.config/chronicler-engine/machine`` (first non-empty
   stripped line, lowercased).
3. WSL auto-detection: non-empty ``WSL_DISTRO_NAME`` in the environment, or
   ``"microsoft"`` in the kernel release string.
4. Fallback to ``minipc``.

An unrecognized machine name in ``CHRONICLER_MACHINE`` or the host config file
falls back safely to ``minipc`` (1 build place, 1 browser place) so an unknown
host never over-commits memory.
"""

from __future__ import annotations

import os
import platform
from dataclasses import dataclass
from pathlib import Path
from typing import Mapping

MACHINE_ENV = "CHRONICLER_MACHINE"
DEFAULT_MACHINE = "minipc"


@dataclass(frozen=True)
class MachineProfile:
    name: str
    build_slot_capacity: int
    browser_slot_capacity: int

    def slot_capacity(self, slot_name: str) -> int:
        if slot_name == "build":
            return self.build_slot_capacity
        if slot_name == "browser":
            return self.browser_slot_capacity
        raise ValueError(f"unknown slot name: {slot_name!r}")


PROFILES: dict[str, MachineProfile] = {
    "minipc": MachineProfile(name="minipc", build_slot_capacity=1, browser_slot_capacity=1),
    "wsl": MachineProfile(name="wsl", build_slot_capacity=2, browser_slot_capacity=1),
}


def _default_config_path() -> Path:
    return Path.home() / ".config" / "chronicler-engine" / "machine"


def _match_profile_or_default(raw: str) -> str:
    candidate = raw.strip().lower()
    return candidate if candidate in PROFILES else DEFAULT_MACHINE


def _read_config_machine(config_path: Path) -> str | None:
    try:
        text = config_path.read_text(encoding="utf-8")
    except (OSError, UnicodeDecodeError):
        return None
    for line in text.splitlines():
        stripped = line.strip()
        if stripped:
            return _match_profile_or_default(stripped)
    return None


def _is_wsl(env: Mapping[str, str], kernel_release: str) -> bool:
    if env.get("WSL_DISTRO_NAME", "").strip():
        return True
    return "microsoft" in kernel_release.lower()


def resolve_profile(
    env: Mapping[str, str] | None = None,
    config_path: Path | None = None,
    kernel_release: str | None = None,
) -> MachineProfile:
    active_env = os.environ if env is None else env
    raw_env = active_env.get(MACHINE_ENV, "").strip()
    if raw_env:
        return PROFILES[_match_profile_or_default(raw_env)]

    active_config = _default_config_path() if config_path is None else config_path
    configured = _read_config_machine(active_config)
    if configured is not None:
        return PROFILES[configured]

    release = platform.release() if kernel_release is None else kernel_release
    if _is_wsl(active_env, release):
        return PROFILES["wsl"]

    return PROFILES[DEFAULT_MACHINE]
