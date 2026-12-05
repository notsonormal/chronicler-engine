"""The mutation config: the standing exclusions and the accepted survivors of ``.config/mutation.toml``.

A standing exclusion keeps cargo-mutants from making mutants in a file or a function at all. An
accepted survivor is one mutant that survives on purpose: the run still tests it, and
``python build.py mutants status`` leaves it out of the survivor list. Each entry carries a
non-empty ``reason``, and the config is refused without one.

An accepted survivor names its file, its function and its mutation (the text of the mutant name
after ``file:line:col:``), never a line: a line moves with every edit above it. A mutant outside
any function (in a ``const`` block, for example) has no function name, so its entry leaves ``function`` out.

The format::

    [[exclude]]
    file = "**/*_tests.rs"               # a cargo-mutants file glob
    reason = "..."

    [[exclude]]
    function = "AutoplayRun::log_cycles"  # one function, by its exact cargo-mutants name
    reason = "..."

    [[exclude]]
    function_pattern = '<impl (std::fmt::)?Debug for .+>::fmt'  # a regex over the whole name
    reason = "..."

    [[accepted]]
    file = "src/application/errors.rs"
    function = "<impl std::error::Error for ApplicationError>::source"
    mutation = "replace <impl std::error::Error for ApplicationError>::source -> ... with None"
    reason = "..."

    [[accepted]]                          # a mutant outside any function: no ``function`` key
    file = "src/adapters/driven/storage/utils/plumbing.rs"
    mutation = "replace < with =="
    reason = "..."
"""

from __future__ import annotations

import re
import tomllib
from dataclasses import dataclass
from pathlib import Path, PurePosixPath

CONFIG_PATH = Path(".config") / "mutation.toml"

_EXCLUDE_TARGETS = ("file", "function", "function_pattern")
_ACCEPTED_KEYS = ("file", "function", "mutation", "reason")
_ACCEPTED_REQUIRED = ("file", "mutation", "reason")
_MUTANT_NAME = re.compile(r"^(?P<file>[^:]+):(?P<line>\d+):(?P<column>\d+): (?P<mutation>.+)$")


class ConfigError(ValueError):
    pass


@dataclass(frozen=True)
class Exclusion:
    """Exactly one of ``file``, ``function`` and ``function_pattern`` is set."""

    reason: str
    file: str | None = None
    function: str | None = None
    function_pattern: str | None = None

    def function_regex(self) -> str | None:
        if self.function is not None:
            return re.escape(self.function)
        return self.function_pattern

    def cargo_mutants_args(self) -> list[str]:
        if self.file is not None:
            return ["--exclude", self.file]
        return ["--exclude-re", mutant_name_regex(self.function_regex())]


@dataclass(frozen=True)
class AcceptedSurvivor:
    """``function`` is empty for a mutant outside any function, as on ``Mutant``."""

    file: str
    function: str
    mutation: str
    reason: str


@dataclass(frozen=True)
class Mutant:
    """One cargo-mutants mutant. ``function`` is empty for a mutant outside any function."""

    name: str
    file: str
    line: int
    function: str
    mutation: str

    @classmethod
    def from_cargo_mutants(cls, scenario: dict) -> Mutant:
        """``scenario`` is one entry of ``--list --json``, or the ``Mutant`` of an ``outcomes.json`` entry."""
        match = _MUTANT_NAME.match(scenario["name"])
        if match is None:
            raise ValueError(f"unexpected mutant name: {scenario['name']!r}")
        function = (scenario.get("function") or {}).get("function_name", "")
        return cls(scenario["name"], scenario["file"], int(match["line"]), function, match["mutation"])

    def location(self) -> str:
        return f"{self.file}:{self.line}"


@dataclass(frozen=True)
class MutationConfig:
    exclusions: tuple[Exclusion, ...]
    accepted: tuple[AcceptedSurvivor, ...]

    def cargo_mutants_args(self) -> list[str]:
        return [arg for exclusion in self.exclusions for arg in exclusion.cargo_mutants_args()]

    def excludes_file(self, path: str) -> bool:
        return any(
            exclusion.file is not None and file_glob_matches(exclusion.file, path)
            for exclusion in self.exclusions
        )

    def is_accepted(self, mutant: Mutant) -> bool:
        return any(
            entry.file == mutant.file
            and entry.function == mutant.function
            and entry.mutation == mutant.mutation
            for entry in self.accepted
        )


def mutant_name_regex(function_regex: str, file_regex: str = "[^:]+") -> str:
    """A regex over a whole cargo-mutants name that matches the mutants of the named functions.

    cargo-mutants names a function in one of two places: ``replace <function> [-> <type>] with
    <value>`` for a whole-body replacement, and ``... in <function>`` for every other mutation.
    """
    function = f"(?:{function_regex})"
    return rf"^{file_regex}:\d+:\d+: (?:replace {function}(?: -> .*)? with .*|.* in {function})$"


def file_glob_matches(glob: str, path: str) -> bool:
    """The cargo-mutants rule: a glob with a slash matches the whole path, one without matches the file name."""
    pure = PurePosixPath(path)
    if "/" in glob:
        return pure.full_match(glob)
    return PurePosixPath(pure.name).full_match(glob)


def _reason(entry: dict, where: str) -> str:
    reason = entry.get("reason")
    if not isinstance(reason, str) or not reason.strip():
        raise ConfigError(f"{where}: an entry without a reason")
    return reason.strip()


def _check_string_keys(entry: dict, where: str, allowed: tuple[str, ...]) -> None:
    unknown = sorted(set(entry) - set(allowed))
    if unknown:
        raise ConfigError(f"{where}: unknown keys {', '.join(unknown)}")
    for key, value in entry.items():
        if not isinstance(value, str) or not value.strip():
            raise ConfigError(f"{where}: {key} must be a non-empty string")


def _exclusion(entry: dict, where: str) -> Exclusion:
    reason = _reason(entry, where)
    _check_string_keys(entry, where, (*_EXCLUDE_TARGETS, "reason"))
    targets = [key for key in _EXCLUDE_TARGETS if key in entry]
    if len(targets) != 1:
        raise ConfigError(f"{where}: name exactly one of {', '.join(_EXCLUDE_TARGETS)}")
    if "function_pattern" in entry:
        try:
            re.compile(entry["function_pattern"])
        except re.error as err:
            raise ConfigError(f"{where}: function_pattern is not a regex ({err})") from None
    return Exclusion(reason=reason, **{targets[0]: entry[targets[0]]})


def _accepted(entry: dict, where: str) -> AcceptedSurvivor:
    reason = _reason(entry, where)
    _check_string_keys(entry, where, _ACCEPTED_KEYS)
    missing = [key for key in _ACCEPTED_REQUIRED if key not in entry]
    if missing:
        raise ConfigError(f"{where}: missing {', '.join(missing)}")
    return AcceptedSurvivor(entry["file"], entry.get("function", ""), entry["mutation"], reason)


def parse_config(text: str, source: str = str(CONFIG_PATH)) -> MutationConfig:
    try:
        data = tomllib.loads(text)
    except tomllib.TOMLDecodeError as err:
        raise ConfigError(f"{source}: {err}") from None
    unknown = sorted(set(data) - {"exclude", "accepted"})
    if unknown:
        raise ConfigError(f"{source}: unknown tables {', '.join(unknown)}")
    exclusions = tuple(
        _exclusion(entry, f"{source}: exclude #{index}")
        for index, entry in enumerate(data.get("exclude", []), start=1)
    )
    accepted = tuple(
        _accepted(entry, f"{source}: accepted #{index}")
        for index, entry in enumerate(data.get("accepted", []), start=1)
    )
    return MutationConfig(exclusions, accepted)


def load_config(checkout: Path) -> MutationConfig:
    path = checkout / CONFIG_PATH
    try:
        text = path.read_text(encoding="utf-8")
    except OSError as err:
        raise ConfigError(f"cannot read {path}: {err}") from None
    return parse_config(text, str(path))
