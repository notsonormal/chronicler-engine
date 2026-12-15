"""The versions of a trial: named text edits of the stored request.

A versions file is JSON::

    {"versions": [
        {"name": "G2", "edits": [{"find": "IMPORTANT: Base", "replace": "Base"}]}
    ]}

The version ``base`` is always there and sends the stored request unchanged. Each edit
finds its base text in the messages of the request and replaces it; the base text must
appear exactly once in the whole request, or the edit is refused before any call (as
issue 73's ``variants.py`` did). The edits of one version apply in order, each on the text
the edit before it left.

A version can instead name a prompt preset, and it needs no hand-written edit for it::

    {"versions": [
        {"name": "shipped", "preset": "data/prompt_presets/quantifier/default.json"},
        {"name": "old", "preset": "git:<rev>:data/prompt_presets/quantifier/default.json"}
    ]}

The preset is a file of the repo (or an absolute path), or ``git:<rev>:<path>``. A
version of this kind replaces everything before the data block of the case's system
message with the rendered preset (``<role>``, ``<instructions>`` and ``<output_format>``,
each indented four spaces, as the engine renders them). Its ``edits``, if it has any,
apply after that, so a case set recorded before the engine changed the end of the user
message can add that edit. The version names its preset by a checksum in ``trial.json``.

Where the data block starts depends on the kind of call, and only a kind named in
``DATA_BLOCK_STARTS`` can take a preset version:

- ``quantifier``: the last ``<available_character_ids>`` that opens a block, after a blank
  line. The data block holds the Characters and the Rooms of the request, the added Rooms
  included. The first mention of that tag is inside the rules, so a head cut there keeps a
  stale copy of the old rules after the new preset: that cut gave the ``today`` and
  ``rewrite1`` prompts of prompt-evals ticket 15's first measurement two copies of the
  rules (``work/_closed/prompt-evals/assets/quantifier-added-rooms.md``, Correction
  2026-12-15).
- Any other kind is refused: the system message of a Narration, an Impersonate Input or an
  Options call has no data block after the preset, and its rules sit in the same text.

On every case, the built system message is checked before any call: it must be the
rendered preset and the stored data block, with one ``<output_format>`` and one
``</instructions>``. A built prompt that carries a stale copy of the old rules fails that
check and the trial does not start.
"""

from __future__ import annotations

import json
import subprocess
from dataclasses import dataclass
from pathlib import Path

from errors import EvalError
from files import sha256_of_text

REPO_ROOT = Path(__file__).resolve().parents[2]
GIT_SOURCE = "git:"
PRESET_SECTIONS = ("role", "instructions", "output_format")
CHECKED_TAGS = ("<output_format>", "</instructions>")
DATA_BLOCK_STARTS = {"quantifier": "\n\n<available_character_ids>\n"}


class EditRefused(EvalError):
    pass


@dataclass(frozen=True)
class TextEdit:
    find: str
    replace: str


@dataclass(frozen=True)
class Preset:
    source: str
    content: dict

    @property
    def sha256(self):
        return sha256_of_text(json.dumps(self.content, sort_keys=True, ensure_ascii=False))

    def rendered(self):
        """The text of the system message above the data block, with its blank line."""
        sections = [wrapped_section(tag, self.content[tag]) for tag in PRESET_SECTIONS if self.content.get(tag)]
        return "\n\n".join(sections) + "\n\n"


@dataclass(frozen=True)
class Version:
    name: str
    edits: tuple = ()
    preset: Preset | None = None

    def as_dict(self):
        entry = {"name": self.name}
        if self.preset:
            entry["preset"] = self.preset.source
            entry["preset_sha256"] = self.preset.sha256
        if self.edits or not self.preset:
            entry["edits"] = [{"find": edit.find, "replace": edit.replace} for edit in self.edits]
        return entry


BASE = Version("base")


def wrapped_section(tag, content):
    lines = [line if line == "" else "    " + line for line in content.split("\n")]
    return f"<{tag}>\n" + "\n".join(lines) + f"\n</{tag}>"


def load_preset(source):
    if source.startswith(GIT_SOURCE):
        shown = subprocess.run(
            ["git", "show", source[len(GIT_SOURCE) :]], cwd=REPO_ROOT, capture_output=True, text=True, check=False
        )
        if shown.returncode != 0:
            raise EditRefused(f"preset {source}: {shown.stderr.strip()}")
        text = shown.stdout
    else:
        path = REPO_ROOT / source
        if not path.is_file():
            raise EditRefused(f"preset {source}: no such file")
        text = path.read_text(encoding="utf-8")
    try:
        content = json.loads(text)
    except json.JSONDecodeError as error:
        raise EditRefused(f"preset {source} is not JSON: {error}") from error
    if not isinstance(content, dict) or not any(content.get(tag) for tag in PRESET_SECTIONS):
        raise EditRefused(f"preset {source} holds none of {', '.join(PRESET_SECTIONS)}")
    return Preset(source, content)


def split_system(kind, text, case_id):
    """The head, up to and with the blank line before the data block, and the data block."""
    marker = DATA_BLOCK_STARTS.get(kind)
    if marker is None:
        raise EditRefused(
            f"case {case_id} is of kind {kind}, which has no data block after its preset; "
            f"a preset version takes only {', '.join(DATA_BLOCK_STARTS)}"
        )
    start = text.rfind(marker)
    if start < 0:
        raise EditRefused(f"case {case_id}: its system message holds no data block that starts with {marker.strip()}")
    return text[: start + 2], text[start + 2 :]


def with_preset(preset, case):
    """Everything before the data block becomes the rendered preset, and the result is checked."""
    messages = [dict(message) for message in case["messages"]]
    case_id = case["case_id"]
    position = next((i for i, message in enumerate(messages) if message["role"] == "system"), None)
    if position is None:
        raise EditRefused(f"case {case_id}: its request has no system message")
    _, stored_data = split_system(case["kind"], messages[position]["content"], case_id)
    built = preset.rendered() + stored_data
    head, data = split_system(case["kind"], built, case_id)
    problems = []
    if head != preset.rendered():
        problems.append("its head is not the rendered preset")
    if data != stored_data:
        problems.append("its data block changed")
    problems += [f"{tag} appears {built.count(tag)} times, not once" for tag in CHECKED_TAGS if built.count(tag) != 1]
    if problems:
        raise EditRefused(f"preset {preset.source}, case {case_id}: the built prompt is wrong: {'; '.join(problems)}")
    messages[position]["content"] = built
    return messages


def apply_version(version, case):
    edited = with_preset(version.preset, case) if version.preset else [dict(message) for message in case["messages"]]
    case_id = case["case_id"]
    for position, edit in enumerate(version.edits, 1):
        count = sum(message["content"].count(edit.find) for message in edited)
        if count != 1:
            raise EditRefused(
                f"version {version.name}, edit {position}: its base text appears "
                f"{count} times in case {case_id}, not once"
            )
        for message in edited:
            if edit.find in message["content"]:
                message["content"] = message["content"].replace(edit.find, edit.replace)
    return edited


def versions_from(data):
    versions = [BASE]
    for entry in data.get("versions", []):
        name = entry.get("name")
        if not isinstance(name, str) or not name.strip() or "|" in name:
            raise EditRefused(f"a version needs a name without `|`: {entry!r}")
        if name in (version.name for version in versions):
            raise EditRefused(f"version {name} is named twice, or takes the reserved name base")
        edits = tuple(TextEdit(edit["find"], edit["replace"]) for edit in entry.get("edits", []))
        preset = load_preset(entry["preset"]) if entry.get("preset") else None
        if (not edits and not preset) or any(not edit.find for edit in edits):
            raise EditRefused(f"version {name} needs a preset, or edits with a base text to find")
        versions.append(Version(name, edits, preset))
    return versions


def load_versions(path):
    if path is None:
        return [BASE]
    with open(path, encoding="utf-8") as handle:
        return versions_from(json.load(handle))
