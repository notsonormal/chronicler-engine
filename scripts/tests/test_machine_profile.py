"""Unit tests for scripts/machine_profile.py."""

from __future__ import annotations

import sys
import tempfile
import unittest
from pathlib import Path
from unittest import mock

SCRIPTS = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(SCRIPTS))

import machine_profile  # noqa: E402


class MachineProfileTableTests(unittest.TestCase):
    def test_named_profiles_have_expected_capacities(self):
        minipc = machine_profile.PROFILES["minipc"]
        wsl = machine_profile.PROFILES["wsl"]

        self.assertEqual((minipc.name, minipc.build_slot_capacity, minipc.browser_slot_capacity), ("minipc", 1, 1))
        self.assertEqual((wsl.name, wsl.build_slot_capacity, wsl.browser_slot_capacity), ("wsl", 3, 1))
        self.assertEqual(minipc.slot_capacity("build"), 1)
        self.assertEqual(minipc.slot_capacity("browser"), 1)
        self.assertEqual(wsl.slot_capacity("build"), 3)
        self.assertEqual(wsl.slot_capacity("browser"), 1)

    def test_unknown_slot_name_raises_value_error(self):
        with self.assertRaises(ValueError):
            machine_profile.PROFILES["minipc"].slot_capacity("unknown")


class ResolveMachineTests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.missing_config = Path(self.tmp.name) / "missing-machine"

    def test_env_var_wins_over_config_file_and_wsl_detection(self):
        config = Path(self.tmp.name) / "machine"
        config.write_text("wsl\n", encoding="utf-8")
        name = machine_profile.resolve_machine_name(
            env={machine_profile.MACHINE_ENV: "minipc", "WSL_DISTRO_NAME": "Ubuntu"},
            config_path=config,
            kernel_release="5.15.153.1-microsoft-standard-WSL2",
        )
        self.assertEqual(name, "minipc")

    def test_config_file_wins_over_wsl_detection(self):
        config = Path(self.tmp.name) / "machine"
        config.write_text("minipc\n", encoding="utf-8")
        name = machine_profile.resolve_machine_name(
            env={"WSL_DISTRO_NAME": "Ubuntu"},
            config_path=config,
            kernel_release="5.15.153.1-microsoft-standard-WSL2",
        )
        self.assertEqual(name, "minipc")

        config.write_text("wsl\n", encoding="utf-8")
        name = machine_profile.resolve_machine_name(
            env={},
            config_path=config,
            kernel_release="6.8.0-generic",
        )
        self.assertEqual(name, "wsl")

    def test_wsl_auto_detects_from_distro_env_or_kernel_release(self):
        self.assertEqual(
            machine_profile.resolve_machine_name(
                env={"WSL_DISTRO_NAME": "Ubuntu"},
                config_path=self.missing_config,
                kernel_release="6.8.0-generic",
            ),
            "wsl",
        )
        self.assertEqual(
            machine_profile.resolve_machine_name(
                env={},
                config_path=self.missing_config,
                kernel_release="5.15.153.1-Microsoft-standard-WSL2",
            ),
            "wsl",
        )

    def test_falls_back_to_minipc_without_signals(self):
        profile = machine_profile.resolve_profile(
            env={},
            config_path=self.missing_config,
            kernel_release="6.8.0-generic",
        )
        self.assertEqual(profile, machine_profile.PROFILES["minipc"])

    def test_unknown_profile_name_falls_back_safely_to_minipc(self):
        self.assertEqual(
            machine_profile.resolve_machine_name(
                env={machine_profile.MACHINE_ENV: "unknown-host", "WSL_DISTRO_NAME": "Ubuntu"},
                config_path=self.missing_config,
                kernel_release="5.15.153.1-microsoft-standard-WSL2",
            ),
            "minipc",
        )
        config = Path(self.tmp.name) / "machine"
        config.write_text("mystery-machine\n", encoding="utf-8")
        self.assertEqual(
            machine_profile.resolve_machine_name(
                env={"WSL_DISTRO_NAME": "Ubuntu"},
                config_path=config,
                kernel_release="5.15.153.1-microsoft-standard-WSL2",
            ),
            "minipc",
        )

    def test_normalizes_whitespace_and_case(self):
        self.assertEqual(
            machine_profile.resolve_machine_name(
                env={machine_profile.MACHINE_ENV: "  WSL \t"},
                config_path=self.missing_config,
                kernel_release="6.8.0-generic",
            ),
            "wsl",
        )
        config = Path(self.tmp.name) / "machine"
        config.write_text("\n   \n  MiNiPc  \nwsl\n", encoding="utf-8")
        self.assertEqual(
            machine_profile.resolve_machine_name(
                env={machine_profile.MACHINE_ENV: "   "},
                config_path=config,
                kernel_release="5.15.153.1-microsoft-standard-WSL2",
            ),
            "minipc",
        )

    def test_blank_or_unreadable_config_file_falls_through(self):
        blank_config = Path(self.tmp.name) / "blank-machine"
        blank_config.write_text("\n  \t \n", encoding="utf-8")
        self.assertEqual(
            machine_profile.resolve_machine_name(
                env={"WSL_DISTRO_NAME": "Ubuntu"},
                config_path=blank_config,
                kernel_release="6.8.0-generic",
            ),
            "wsl",
        )

        # Passing a directory path exercises the OSError path cleanly across users.
        dir_config = Path(self.tmp.name) / "dir-machine"
        dir_config.mkdir()
        self.assertEqual(
            machine_profile.resolve_machine_name(
                env={},
                config_path=dir_config,
                kernel_release="6.8.0-generic",
            ),
            "minipc",
        )

        with mock.patch.object(Path, "read_text", side_effect=PermissionError("denied")):
            self.assertEqual(
                machine_profile.resolve_machine_name(
                    env={},
                    config_path=blank_config,
                    kernel_release="6.8.0-generic",
                ),
                "minipc",
            )


if __name__ == "__main__":
    unittest.main()
