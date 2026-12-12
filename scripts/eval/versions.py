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
"""

from __future__ import annotations

import json
from dataclasses import dataclass

from errors import EvalError


class EditRefused(EvalError):
    pass


@dataclass(frozen=True)
class TextEdit:
    find: str
    replace: str


@dataclass(frozen=True)
class Version:
    name: str
    edits: tuple = ()

    def as_dict(self):
        return {
            "name": self.name,
            "edits": [{"find": edit.find, "replace": edit.replace} for edit in self.edits],
        }


BASE = Version("base")


def apply_version(version, messages, case_id):
    edited = [dict(message) for message in messages]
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
        if not edits or any(not edit.find for edit in edits):
            raise EditRefused(f"version {name} needs edits with a base text to find")
        versions.append(Version(name, edits))
    return versions


def load_versions(path):
    if path is None:
        return [BASE]
    with open(path, encoding="utf-8") as handle:
        return versions_from(json.load(handle))
