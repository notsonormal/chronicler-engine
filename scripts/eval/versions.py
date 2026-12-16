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

A version can name a prompt preset instead of edits::

    {"versions": [
        {"name": "shipped", "preset": "data/prompt_presets/quantifier/default.json"},
        {"name": "old", "preset": "git:<rev>:data/prompt_presets/quantifier/default.json"}
    ]}

The preset is a file of the repo (or an absolute path), or ``git:<rev>:<path>``. The
version replaces everything before the data block of the case's system message with the
preset rendered as the engine renders it (``assemble_text`` of ``prompt_preset.rs`` with
``wrap_xml``): ``<role>``, ``<instructions>``, ``<writing_style>`` and ``<output_format>``
in that order, each a field that is not ``None``, each line indented four spaces, lines
split as Rust's ``lines()`` splits them, the sections joined by a blank line. A preset
that holds ``{{`` after rendering is refused: the engine would fill a template variable
there, and this renderer fills none. The preset's ``preset_type`` must be the type the
kind of call takes (``Quantifier`` for ``quantifier``). The version's ``edits``, if it
has any, apply after the preset: an edit can bring the end of a user message of an older
case set up to date (inferred: the user message ends differently in a set recorded before
the engine changed it). ``trial.json`` records the preset's source and sha256.

Only a kind named in ``PRESET_KINDS`` can take a preset version. The kind has a function
that splits its system message into the head and the data block:

- ``quantifier``: ``split_quantifier_system`` of ``quantifier.py``.
- Any other kind has no data block after the preset and is refused.

A head cut at the first mention keeps a stale copy of the old rules after the new preset.

``check_built`` runs on every case before any call, after the edits. It checks that the
stored system message splits into a head and a data block of the grammar the kind names,
with nothing after the data block (a stale copy of the rules there is refused). On the
built system message it checks that each tag of a section the preset has, opening and
closing, appears once, and that the data block is the stored one. The check does not
compare the head with the rendered preset: that holds by construction, and the engine
oracle test ``test_the_rendered_shipped_preset_is_the_head_of_every_stored_system_message``
compares it with the head the engine recorded.
"""

from __future__ import annotations

import json
import subprocess
from dataclasses import dataclass
from pathlib import Path

from errors import EvalError
from files import sha256_of_text
from quantifier import RequestShapeError, split_quantifier_system

REPO_ROOT = Path(__file__).resolve().parents[2]
GIT_SOURCE = "git:"
PRESET_SECTIONS = ("role", "instructions", "writing_style", "output_format")
PRESET_KINDS = {"quantifier": ("Quantifier", split_quantifier_system)}


class VersionRefused(EvalError):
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

    def sections(self):
        return [tag for tag in PRESET_SECTIONS if self.content.get(tag) is not None]

    def rendered(self):
        """The text of the system message above the data block, with its blank line."""
        return "\n\n".join(wrapped_section(tag, self.content[tag]) for tag in self.sections()) + "\n\n"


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


def rust_lines(text):
    """``str::lines`` of Rust: a final line ending adds no line, ``\\r\\n`` ends a line, a bare ``\\r`` does not."""
    lines = text.split("\n")
    ended = lines[-1] == ""
    if ended:
        lines.pop()
    last = len(lines) - 1
    return [line[:-1] if line.endswith("\r") and (ended or i < last) else line for i, line in enumerate(lines)]


def wrapped_section(tag, content):
    """``wrap_xml`` of ``src/domain/model/utils/xml.rs``."""
    lines = [line if line == "" else "    " + line for line in rust_lines(content)]
    return f"<{tag}>\n" + "\n".join(lines) + f"\n</{tag}>"


def load_preset(source):
    if source.startswith(GIT_SOURCE):
        shown = subprocess.run(
            ["git", "show", source[len(GIT_SOURCE) :]], cwd=REPO_ROOT, capture_output=True, text=True, check=False
        )
        if shown.returncode != 0:
            raise VersionRefused(f"preset {source}: {shown.stderr.strip()}")
        text = shown.stdout
    else:
        path = REPO_ROOT / source
        if not path.is_file():
            raise VersionRefused(f"preset {source}: no such file")
        text = path.read_text(encoding="utf-8")
    try:
        content = json.loads(text)
    except json.JSONDecodeError as error:
        raise VersionRefused(f"preset {source} is not JSON: {error}") from error
    if not isinstance(content, dict):
        raise VersionRefused(f"preset {source} is not a JSON object")
    for tag in PRESET_SECTIONS:
        if content.get(tag) is not None and not isinstance(content[tag], str):
            raise VersionRefused(f"preset {source}: {tag} is not text")
    preset = Preset(source, content)
    if not preset.sections():
        raise VersionRefused(f"preset {source} holds none of {', '.join(PRESET_SECTIONS)}")
    if "{{" in preset.rendered():
        raise VersionRefused(f"preset {source} holds a template variable `{{{{`, which this renderer does not fill")
    return preset


def split_stored(kind, case, position):
    """The head and the data block of the stored system message, or a refusal naming the case."""
    if kind not in PRESET_KINDS:
        raise VersionRefused(
            f"case {case['case_id']} is of kind {kind}, which has no data block after its preset; "
            f"a preset version takes only {', '.join(PRESET_KINDS)}"
        )
    try:
        return PRESET_KINDS[kind][1](case["messages"][position]["content"])
    except RequestShapeError as error:
        raise VersionRefused(f"case {case['case_id']}: {error}") from error


def check_built(preset, case, position, built):
    """Refuses a built system message unless each tag of the preset's sections appears once
    and its data block is the stored one."""
    case_id = case["case_id"]
    problems = []
    for tag in preset.sections():
        for text in (f"<{tag}>", f"</{tag}>"):
            if built.count(text) != 1:
                problems.append(f"{text} appears {built.count(text)} times, not once")
    try:
        data = PRESET_KINDS[case["kind"]][1](built)[1]
    except RequestShapeError as error:
        problems.append(str(error))
    else:
        if data != split_stored(case["kind"], case, position)[1]:
            problems.append("its data block changed")
    if problems:
        raise VersionRefused(f"preset {preset.source}, case {case_id}: the built prompt is wrong: {'; '.join(problems)}")


def system_position(case):
    position = next((i for i, message in enumerate(case["messages"]) if message["role"] == "system"), None)
    if position is None:
        raise VersionRefused(f"case {case['case_id']}: its request has no system message")
    return position


def with_preset(preset, case, position):
    """The messages with everything before the data block replaced by the rendered preset."""
    wanted = PRESET_KINDS.get(case["kind"], (None,))[0]
    if wanted is not None and preset.content.get("preset_type") != wanted:
        raise VersionRefused(
            f"preset {preset.source} has preset_type {preset.content.get('preset_type')!r}; "
            f"a {case['kind']} case takes {wanted}"
        )
    _, data = split_stored(case["kind"], case, position)
    messages = [dict(message) for message in case["messages"]]
    messages[position]["content"] = preset.rendered() + data
    return messages


def apply_version(version, case):
    position = system_position(case) if version.preset else None
    edited = with_preset(version.preset, case, position) if version.preset else [dict(m) for m in case["messages"]]
    case_id = case["case_id"]
    for number, edit in enumerate(version.edits, 1):
        count = sum(message["content"].count(edit.find) for message in edited)
        if count != 1:
            raise VersionRefused(
                f"version {version.name}, edit {number}: its base text appears "
                f"{count} times in case {case_id}, not once"
            )
        for message in edited:
            if edit.find in message["content"]:
                message["content"] = message["content"].replace(edit.find, edit.replace)
    if version.preset:
        check_built(version.preset, case, position, edited[position]["content"])
    return edited


def versions_from(data):
    versions = [BASE]
    for entry in data.get("versions", []):
        name = entry.get("name")
        if not isinstance(name, str) or not name.strip() or "|" in name:
            raise VersionRefused(f"a version needs a name without `|`: {entry!r}")
        if name in (version.name for version in versions):
            raise VersionRefused(f"version {name} is named twice, or takes the reserved name base")
        edits = tuple(TextEdit(edit["find"], edit["replace"]) for edit in entry.get("edits", []))
        preset = load_preset(entry["preset"]) if entry.get("preset") else None
        if (not edits and not preset) or any(not edit.find for edit in edits):
            raise VersionRefused(f"version {name} needs a preset, or edits with a base text to find")
        versions.append(Version(name, edits, preset))
    return versions


def load_versions(path):
    if path is None:
        return [BASE]
    with open(path, encoding="utf-8") as handle:
        return versions_from(json.load(handle))
