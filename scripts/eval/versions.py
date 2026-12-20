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
version replaces the stored preset sections with the preset rendered as the engine renders
it (``assemble_text`` of ``prompt_preset.rs`` with ``wrap_xml``): ``<Role>``,
``<Instructions>``, ``<WritingStyle>`` and ``<OutputFormat>`` in that order, each a
field that is not ``None``, each line indented four spaces, lines split as Rust's
``lines()`` splits them, the sections joined by a blank line. The reader accepts the old
lower-case names too; a version that writes sections writes the names the stored request
uses, so an old request stays old and a new one stays new. A ``Quantifier`` preset
replaces everything before the data block of the system message, and refuses ``{{``
anywhere after rendering. A ``System`` preset on a ``narration`` case replaces
``<Role>`` and ``<Instructions>`` in the system message (preserving ``<GlobalRules>``)
and ``<WritingStyle>`` and ``<OutputFormat>`` in the final user message (preserving the
scene layers before them and any ``<PlayerInput>`` or ``<Guide>`` after them), resolving
``{{user}}``, ``{{narrative_perspective}}``, ``{{narrative_tense}}``, ``{{response_length}}``,
``{{story_frame}}`` and ``{{writing_style}}`` from the case's ``item`` and the preset's
``response_length``.
The preset's ``preset_type`` must be the type the kind of call takes (``Quantifier`` for
``quantifier``, ``System`` for ``narration``). The version's ``edits``, if it has any,
apply after the preset: an edit can bring the end of a user message of an older case set
up to date (inferred: the user message ends differently in a set recorded before the engine
changed it). ``trial.json`` records the preset's source and sha256.

A version of an ``objective`` case can name the form of its question instead::

    {"versions": [{"name": "list", "form": "list"}, {"name": "parts", "form": "parts"}]}

``whole`` is the form of ``base``: one Objective with the stored sentence. ``list`` asks one
Objective whose sentence holds the endings of the stored sentence as lists, and ``parts`` asks one
Objective for each part of its endings (``objective_request.py``). Only the kinds of
``FORM_KINDS`` take a form, as only the kinds of ``PRESET_KINDS`` take a preset, and a version
names a preset or a form, not both. ``trial.json`` records the form, and the scorer joins the
answers of the ``parts`` form (``objective_scoring.py``). The edits of a version apply after
its form. ``check_built`` runs on every ``objective`` case in every version, ``base`` included:
the story messages must be the stored ones, and the ``<Objectives>`` block must hold what the form
says.

Only a kind named in ``PRESET_KINDS`` can take a preset version:

- ``quantifier``: ``parse_quantifier_request`` of ``quantifier.py``, which reads the data block in
  the system message or, in the full-story shape, at the start of the last user message.
- ``narration``: ``split_narration_system`` and ``split_narration_user``.
- Any other kind is refused.

A head cut at the first mention keeps a stale copy of the old rules after the new preset.

``check_built`` runs on every case before any call, after the edits. It checks that the
stored messages split into the preset sections and the stored data blocks of the grammar
the kind names, with nothing stale after them. On the built messages it checks that each
tag of a section the preset has, opening and closing, appears once in its slot, no template
variable remains unrendered in a ``System`` preset section, and the data blocks say the same
thing. For the Quantifier the built data block must hold the same Characters, Rooms and
sentence of Objective 1 as the stored request; a version may rename the tags, change the
question and add Objectives. In the full-story shape the story messages, ``<CurrentRoom>``,
``<PreviousCharactersPresent>``, ``<PlayerInput>`` and ``<LatestMessage>`` must be the stored ones too. The check does not compare the head with the rendered preset: that holds by
construction, and the engine oracle tests compare it with the head the engine recorded.
"""

from __future__ import annotations

import json
import re
import subprocess
from collections.abc import Callable
from dataclasses import dataclass
from pathlib import Path

from errors import EvalError
from files import sha256_of_text
from full_story import GLOBAL_RULES_BLOCK, GLOBAL_RULES_MARKER
from full_story_quantifier import FullStoryShapeError, parse_full_story_user
from objective_request import (
    FORMS,
    OBJECTIVE_KIND,
    WHOLE,
    ObjectiveRequestError,
    objectives_for_form,
    parse_objective_request,
    replace_objectives,
)
from quantifier import RequestShapeError, parse_quantifier_request

REPO_ROOT = Path(__file__).resolve().parents[2]
GIT_SOURCE = "git:"
PRESET_SECTIONS = ("role", "instructions", "writing_style", "output_format")
SYSTEM_PROMPT_SECTIONS = ("role", "instructions")
POST_HISTORY_SECTIONS = ("writing_style", "output_format")
OLD, NEW = "old", "new"
SECTION_TAG_NAMES = {
    "role": ("role", "Role"),
    "instructions": ("instructions", "Instructions"),
    "writing_style": ("writing_style", "WritingStyle"),
    "output_format": ("output_format", "OutputFormat"),
}
PERSPECTIVES = ("second", "third")
TENSES = ("past", "present")
NARRATOR_MODES = ("novel", "interactive_fiction")
RESPONSE_LENGTH_PROMPTS = {
    "flexible": (
        "flexible, based on the current scene. During a conversation, keep it concise "
        "(under 150 words) to allow back-and-forth. For scene transitions, travel, or "
        "plot developments, build content (above 150 words), but allow the player to react."
    ),
    "short": "Keep your response length under 150 words.",
    "moderate": "Keep your response length between 150\u2013300 words.",
    "long": "Keep your response length above 300 words.",
}
SYSTEM_TEMPLATE_VARS = frozenset(
    {"user", "narrative_perspective", "narrative_tense", "response_length", "story_frame", "writing_style"}
)
STORY_FRAME_LEAD_IN = "Follow this World's story frame:"
TEMPLATE_VAR_PATTERN = re.compile(r"\{\{([^{}]*)\}\}")
NARRATION_BEFORE_ENDINGS = ("</GameState>", "</CharactersPresent>", "</AuthorsNote>")


def tag_alternation(field):
    return "|".join(SECTION_TAG_NAMES[field])


def tag_block(field):
    names = tag_alternation(field)
    return rf"<(?:{names})>\n(?:(?!</?(?:{names})>)[\s\S])*\n</(?:{names})>"


def tag_of(field, style):
    style_index = 0 if style == OLD else 1
    return SECTION_TAG_NAMES[field][style_index]


def request_tag_style(*texts):
    joined = "\n".join(text for text in texts if text)
    old_found = any(f"<{old}>" in joined for old, _ in SECTION_TAG_NAMES.values())
    new_found = any(f"<{new}>" in joined for _, new in SECTION_TAG_NAMES.values())
    if old_found and not new_found:
        return OLD
    return NEW


def last_section_marker(text, field):
    names = tag_alternation(field)
    matches = list(re.finditer(rf"\n\n<(?:{names})>\n", text))
    return matches[-1].start() if matches else -1


SYSTEM_HEAD_BLOCK = re.compile(
    rf"(?:{tag_block('role')}(?:\n\n)?)?(?:{tag_block('instructions')})?"
)
POST_HISTORY_BLOCK = re.compile(
    rf"{tag_block('writing_style')}(?:\n\n{tag_block('output_format')})?|{tag_block('output_format')}"
)
AFTER_POST_HISTORY = re.compile(
    r"(?:\n\n<PlayerInput>\n(?:(?!</?PlayerInput>)[\s\S])*\n</PlayerInput>)?"
    r"(?:\n\n<Guide>\n(?:(?!</?Guide>)[\s\S])*\n</Guide>)?"
)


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

    def rendered(self, tags=None, transform=None, style=NEW):
        chosen = self.sections() if tags is None else [tag for tag in tags if self.content.get(tag) is not None]
        render = transform or (lambda text: text)
        return "\n\n".join(
            wrapped_section(tag_of(tag, style), render(self.content[tag])) for tag in chosen
        )


@dataclass(frozen=True)
class Version:
    name: str
    edits: tuple = ()
    preset: Preset | None = None
    form: str | None = None

    def as_dict(self):
        entry = {"name": self.name}
        if self.form:
            entry["form"] = self.form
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


def validate_preset_fields(source, content, preset):
    if content.get("response_length") is not None and content.get("response_length") not in RESPONSE_LENGTH_PROMPTS:
        raise VersionRefused(f"preset {source}: unknown response_length {content.get('response_length')!r}")
    modes = content.get("allowed_modes")
    if modes is not None and (not isinstance(modes, list) or not all(m in NARRATOR_MODES for m in modes)):
        raise VersionRefused(f"preset {source}: invalid allowed_modes {modes!r}")
    rendered = preset.rendered()
    if content.get("preset_type") == "System":
        if not any(content.get(tag) is not None for tag in SYSTEM_PROMPT_SECTIONS):
            raise VersionRefused(f"preset {source}: a System preset needs role or instructions")
        if not any(content.get(tag) is not None for tag in POST_HISTORY_SECTIONS):
            raise VersionRefused(f"preset {source}: a System preset needs writing_style or output_format")
        cleaned = TEMPLATE_VAR_PATTERN.sub(
            lambda match: "" if match.group(1) in SYSTEM_TEMPLATE_VARS else match.group(0),
            rendered,
        )
        if "{{" in cleaned:
            raise VersionRefused(
                f"preset {source} holds an unsupported template variable `{{{{`, which this renderer does not fill"
            )
        return
    if "{{" in rendered:
        raise VersionRefused(f"preset {source} holds a template variable `{{{{`, which this renderer does not fill")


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
    validate_preset_fields(source, content, preset)
    return preset


def split_narration_system(text):
    markers = list(GLOBAL_RULES_MARKER.finditer(text))
    if markers:
        pos = markers[-1].start()
        head, data = text[:pos], text[pos + 2 :]
        if not GLOBAL_RULES_BLOCK.fullmatch(data):
            raise RequestShapeError("its system message holds unexpected content around <GlobalRules>")
    else:
        head, data = text, ""
    if not head or not SYSTEM_HEAD_BLOCK.fullmatch(head):
        raise RequestShapeError("its system message is not <Role> and <Instructions> followed only by <GlobalRules>")
    return head, data


def split_narration_user(text):
    ws = last_section_marker(text, "writing_style")
    of = last_section_marker(text, "output_format")
    candidates = [pos for pos in (ws, of) if pos >= 0]
    for pos in candidates:
        before = text[:pos]
        if not before.rstrip("\n").endswith(NARRATION_BEFORE_ENDINGS):
            continue
        rest = text[pos + 2 :]
        match = POST_HISTORY_BLOCK.match(rest)
        if not match:
            continue
        after = rest[match.end() :]
        if AFTER_POST_HISTORY.fullmatch(after):
            return before, match.group(0), after
    if not candidates:
        raise RequestShapeError("its user message holds no <WritingStyle> or <OutputFormat> block")
    raise RequestShapeError(
        "its user message does not place post-history rules cleanly between scene layers and any <PlayerInput>/<Guide>"
    )


def replace_optional_block(text, placeholder, block):
    """Mirrors ``TemplateVars::replace_optional_block`` in ``src/domain/model/template.rs``."""
    if placeholder not in text:
        return text
    if block:
        return text.replace(placeholder, block)
    out = []
    skip_following_blank = False
    removed_trailing_line = False
    for line in rust_lines(text):
        if line.strip() == placeholder:
            skip_following_blank = True
            removed_trailing_line = True
            continue
        if skip_following_blank and line == "":
            skip_following_blank = False
            continue
        skip_following_blank = False
        removed_trailing_line = False
        out.append(line.replace(placeholder, "") if placeholder in line else line)
    if removed_trailing_line:
        while out and out[-1] == "":
            out.pop()
    return "\n".join(out)


def narration_template_vars(preset, case):
    item = case.get("item")
    if not isinstance(item, dict):
        raise VersionRefused(f"case {case['case_id']}: narration preset requires item metadata")
    perspective = item.get("perspective")
    tense = item.get("tense")
    mode = item.get("narrator_mode")
    persona = item.get("persona")
    if perspective not in PERSPECTIVES or tense not in TENSES or mode not in NARRATOR_MODES or not isinstance(persona, str) or not persona.strip():
        raise VersionRefused(f"case {case['case_id']}: narration item metadata is incomplete")
    allowed = preset.content.get("allowed_modes")
    if allowed is not None and mode not in allowed:
        raise VersionRefused(
            f"preset {preset.source} allows modes {allowed}; case {case['case_id']} is {mode!r}"
        )
    length_prompt = RESPONSE_LENGTH_PROMPTS[preset.content.get("response_length") or "flexible"]
    story_frame_raw = item.get("story_frame") or ""
    writing_style_raw = item.get("writing_style") or ""
    if not isinstance(story_frame_raw, str) or not isinstance(writing_style_raw, str):
        raise VersionRefused(f"case {case['case_id']}: story_frame and writing_style must be text")

    def render_base(text):
        return (
            text.replace("{{user}}", persona)
            .replace("{{narrative_perspective}}", perspective)
            .replace("{{narrative_tense}}", tense)
            .replace("{{response_length}}", length_prompt)
        )

    story_frame_trimmed = story_frame_raw.strip()
    story_frame_block = (
        f"{STORY_FRAME_LEAD_IN}\n<StoryFrame>\n{render_base(story_frame_trimmed)}\n</StoryFrame>"
        if story_frame_trimmed
        else ""
    )
    writing_style_trimmed = writing_style_raw.strip()
    writing_style_block = (
        f"<WorldWritingStyle>\n{render_base(writing_style_trimmed)}\n</WorldWritingStyle>"
        if writing_style_trimmed
        else ""
    )

    def render(text):
        with_story_frame = replace_optional_block(text, "{{story_frame}}", story_frame_block)
        with_world_blocks = replace_optional_block(with_story_frame, "{{writing_style}}", writing_style_block)
        return render_base(with_world_blocks)

    return render


def system_position(case):
    position = next((i for i, message in enumerate(case["messages"]) if message["role"] == "system"), None)
    if position is None:
        raise VersionRefused(f"case {case['case_id']}: its request has no system message")
    return position


def check_tags_once(tags, text, problems):
    for tag in tags:
        for marker in (f"<{tag}>", f"</{tag}>"):
            if text.count(marker) != 1:
                problems.append(f"{marker} appears {text.count(marker)} times, not once")


def final_user_position(case):
    position = len(case["messages"]) - 1
    if case["messages"][position]["role"] != "user":
        raise VersionRefused(f"case {case['case_id']}: its request has no final user message")
    return position


def apply_quantifier_preset(preset, case):
    position = system_position(case)
    user_position = final_user_position(case)
    try:
        stored = parse_quantifier_request(case["messages"][position]["content"], case["messages"][user_position]["content"])
    except RequestShapeError as error:
        raise VersionRefused(f"case {case['case_id']}: {error}") from error
    style = request_tag_style(case["messages"][position]["content"], case["messages"][user_position]["content"])
    messages = [dict(message) for message in case["messages"]]
    messages[position]["content"] = preset.rendered(style=style) + (
        "" if stored.in_user_message else "\n\n" + stored.data
    )
    return messages, {
        "pos": position,
        "user_pos": user_position,
        "stored": stored,
        "stored_messages": case["messages"],
        "style": style,
    }


def full_story_blocks(messages, user_position):
    try:
        return parse_full_story_user(messages[user_position]["content"])
    except FullStoryShapeError as error:
        raise VersionRefused(str(error)) from error


def check_quantifier_built(preset, case, messages, state):
    built = messages[state["pos"]]["content"]
    problems = []
    style = state["style"]
    check_tags_once([tag_of(field, style) for field in preset.sections()], built, problems)
    stored = state["stored"]
    try:
        parsed = parse_quantifier_request(built, messages[state["user_pos"]]["content"])
    except RequestShapeError as error:
        problems.append(str(error))
    else:
        if parsed.in_user_message != stored.in_user_message:
            problems.append("its data block moved between the system message and the user message")
        if parsed.characters != stored.characters:
            problems.append("its data block changed: its Characters changed")
        if parsed.rooms != stored.rooms:
            problems.append("its data block changed: its Rooms changed")
        if parsed.objectives.get("1") != stored.objectives.get("1"):
            problems.append("its data block changed: the sentence of Objective 1 changed")
    if stored.in_user_message and not problems:
        problems += changed_full_story_parts(state["stored_messages"], messages, state["user_pos"])
    if problems:
        raise VersionRefused(f"preset {preset.source}, case {case['case_id']}: the built prompt is wrong: {'; '.join(problems)}")


def changed_full_story_parts(stored_messages, built_messages, user_position):
    problems = []
    if stored_messages[1:user_position] != built_messages[1:user_position]:
        problems.append("its story messages changed")
    stored = full_story_blocks(stored_messages, user_position)
    built = full_story_blocks(built_messages, user_position)
    for name in ("room", "previous", "player_input", "latest"):
        if getattr(stored, name) != getattr(built, name):
            problems.append(f"its {name} block changed")
    return problems


def apply_narration_preset(preset, case):
    sys_pos = system_position(case)
    user_pos = len(case["messages"]) - 1
    if user_pos <= sys_pos or case["messages"][user_pos]["role"] != "user":
        raise VersionRefused(f"case {case['case_id']}: its request has no final user message")
    render = narration_template_vars(preset, case)
    style = request_tag_style(case["messages"][sys_pos]["content"], case["messages"][user_pos]["content"])
    try:
        _, global_rules = split_narration_system(case["messages"][sys_pos]["content"])
        before, _, after = split_narration_user(case["messages"][user_pos]["content"])
    except RequestShapeError as error:
        raise VersionRefused(f"case {case['case_id']}: {error}") from error
    sys_head = preset.rendered(SYSTEM_PROMPT_SECTIONS, render, style=style)
    post_head = preset.rendered(POST_HISTORY_SECTIONS, render, style=style)
    if "{{" in sys_head or "{{" in post_head:
        raise VersionRefused(f"preset {preset.source}, case {case['case_id']}: unrendered template variable `{{{{` remains")
    messages = [dict(message) for message in case["messages"]]
    messages[sys_pos]["content"] = sys_head + ("\n\n" + global_rules if global_rules else "")
    messages[user_pos]["content"] = before + "\n\n" + post_head + after
    return messages, {
        "sys_pos": sys_pos,
        "user_pos": user_pos,
        "global_rules": global_rules,
        "before": before,
        "after": after,
        "style": style,
    }


def check_narration_built(preset, case, messages, state):
    built_sys = messages[state["sys_pos"]]["content"]
    built_usr = messages[state["user_pos"]]["content"]
    problems = []
    style = state["style"]
    sys_tags = [tag_of(tag, style) for tag in SYSTEM_PROMPT_SECTIONS if preset.content.get(tag) is not None]
    post_tags = [tag_of(tag, style) for tag in POST_HISTORY_SECTIONS if preset.content.get(tag) is not None]
    check_tags_once(sys_tags, built_sys, problems)
    try:
        sys_head, global_rules = split_narration_system(built_sys)
    except RequestShapeError as error:
        problems.append(str(error))
    else:
        if global_rules != state["global_rules"]:
            problems.append("its <GlobalRules> data block changed")
        if "{{" in sys_head:
            problems.append("unrendered template variable `{{` in system prompt")
    try:
        built_before, built_post, built_after = split_narration_user(built_usr)
    except RequestShapeError as error:
        problems.append(str(error))
    else:
        if built_before != state["before"]:
            problems.append("its scene layers before post-history changed")
        if built_after != state["after"]:
            problems.append("its <PlayerInput>/<Guide> after post-history changed")
        check_tags_once(post_tags, built_post, problems)
        if "{{" in built_post:
            problems.append("unrendered template variable `{{` in post-history prompt")
    if problems:
        raise VersionRefused(f"preset {preset.source}, case {case['case_id']}: the built prompt is wrong: {'; '.join(problems)}")


@dataclass(frozen=True)
class PresetKindSpec:
    preset_type: str
    apply_preset: Callable[..., tuple[list[dict], dict]]
    check_built: Callable[..., None]


PRESET_KINDS = {
    "quantifier": PresetKindSpec("Quantifier", apply_quantifier_preset, check_quantifier_built),
    "narration": PresetKindSpec("System", apply_narration_preset, check_narration_built),
}


def apply_objective_form(form, case):
    try:
        stored = parse_objective_request(case["messages"])
        objectives = objectives_for_form(case, form)
        built_last = replace_objectives(case["messages"][-1]["content"], objectives)
    except ObjectiveRequestError as error:
        raise VersionRefused(f"case {case['case_id']}: {error}") from error
    messages = [dict(message) for message in case["messages"]]
    messages[-1]["content"] = built_last
    return messages, {"stored": stored, "objectives": objectives}


def check_objective_built(form, case, messages, state):
    problems = []
    stored = state["stored"]
    try:
        built = parse_objective_request(messages)
    except ObjectiveRequestError as error:
        problems.append(str(error))
    else:
        if built.global_rules != stored.global_rules:
            problems.append("its <GlobalRules> block changed")
        if built.story_messages != stored.story_messages:
            problems.append("its story messages changed")
        if (built.player_input, built.latest) != (stored.player_input, stored.latest):
            problems.append("its <PlayerInput> or <LatestMessage> changed")
        if built.objectives != state["objectives"]:
            problems.append(f"its <Objectives> block does not hold what the {form} form says")
    if problems:
        raise VersionRefused(f"form {form}, case {case['case_id']}: the built prompt is wrong: {'; '.join(problems)}")


@dataclass(frozen=True)
class FormKindSpec:
    apply_form: Callable[..., tuple[list[dict], dict]]
    check_built: Callable[..., None]


FORM_KINDS = {OBJECTIVE_KIND: FormKindSpec(apply_objective_form, check_objective_built)}


def with_preset(preset, case):
    kind = case["kind"]
    if kind not in PRESET_KINDS:
        raise VersionRefused(
            f"case {case['case_id']} is of kind {kind}, which does not support preset substitution; "
            f"a preset version takes only {', '.join(PRESET_KINDS)}"
        )
    spec = PRESET_KINDS[kind]
    if preset.content.get("preset_type") != spec.preset_type:
        raise VersionRefused(
            f"preset {preset.source} has preset_type {preset.content.get('preset_type')!r}; "
            f"a {kind} case takes {spec.preset_type}"
        )
    return spec.apply_preset(preset, case)


def apply_version(version, case):
    kind = case["kind"]
    if version.form and kind not in FORM_KINDS:
        raise VersionRefused(
            f"case {case['case_id']} is of kind {kind}, which has no forms; a form version takes only {', '.join(FORM_KINDS)}"
        )
    if version.preset:
        edited, state = with_preset(version.preset, case)
    elif kind in FORM_KINDS:
        edited, state = FORM_KINDS[kind].apply_form(version.form or WHOLE, case)
    else:
        edited, state = [dict(m) for m in case["messages"]], None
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
        PRESET_KINDS[kind].check_built(version.preset, case, edited, state)
    elif kind in FORM_KINDS:
        FORM_KINDS[kind].check_built(version.form or WHOLE, case, edited, state)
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
        form = entry.get("form")
        if form is not None and form not in FORMS:
            raise VersionRefused(f"version {name} names the form {form!r}, which is not one of {', '.join(FORMS)}")
        if form and preset:
            raise VersionRefused(f"version {name} names a preset and a form; a preset takes a quantifier or narration case, a form an objective case")
        if (not edits and not preset and not form) or any(not edit.find for edit in edits):
            raise VersionRefused(f"version {name} needs a preset, a form, or edits with a base text to find")
        versions.append(Version(name, edits, preset, form))
    return versions


def load_versions(path):
    if path is None:
        return [BASE]
    with open(path, encoding="utf-8") as handle:
        return versions_from(json.load(handle))
