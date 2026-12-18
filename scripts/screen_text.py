"""Turn the parts of ``GET /screen`` into the text that a person reads on the Game tab.

The blind player of ``scripts/blind_playtest.py`` sees only this text. The reader takes
the text nodes that a person sees and drops everything that markup carries besides: the
raw text of a Message (``data-raw-text``), the request values of a control (``hx-vals``),
Message ids, tooltips, the swipe and Rewrite controls, the timestamps and the hidden parts.
A closed ``details`` shows its summary only. A ``q`` element shows its curly quotes, as a
browser does.

Three parts are read: ``story-log``, ``visual-sidebar`` and ``status-display``. The
``options-dock`` part is not asked for, and the reader ignores it when it comes: the
player never sees an Option. The Room image has no text, so its ``alt``, which holds the
Room name, is the one attribute that the reader takes.
"""

from __future__ import annotations

import re
from dataclasses import dataclass
from html.parser import HTMLParser

SCREEN_PARTS_READ = ("story-log", "visual-sidebar", "status-display")

VOID_TAGS = frozenset({"area", "base", "br", "col", "embed", "hr", "img", "input", "link", "meta", "source", "wbr"})
UNREAD_TAGS = frozenset({"button", "svg", "script", "style", "input", "textarea", "select", "img"})
UNREAD_CLASSES = frozenset({"message-actions", "swipe-controls", "timestamp", "location-timestamp", "event-timestamp"})
BLOCK_TAGS = frozenset(
    {"p", "div", "ul", "ol", "blockquote", "pre", "hr", "table", "tr", "details", "summary", "h1", "h2", "h3", "h4", "h5", "h6"}
)
OPENING_QUOTE = "\u201c"
CLOSING_QUOTE = "\u201d"
INPUT_LABEL = "You: "


class ScreenError(Exception):
    pass


@dataclass(frozen=True)
class Screen:
    """``message_count`` counts the Messages of the story log, so the harness can compare it with the
    stored story."""

    text: str
    message_count: int


class Node:
    def __init__(self, tag, attrs):
        self.tag = tag
        self.attrs = dict(attrs)
        self.children = []

    @property
    def classes(self):
        return (self.attrs.get("class") or "").split()

    def descendants(self):
        for child in self.children:
            if isinstance(child, Node):
                yield child
                yield from child.descendants()

    def find_all(self, class_name):
        return [node for node in self.descendants() if class_name in node.classes]

    def find(self, class_name):
        return next(iter(self.find_all(class_name)), None)


class TreeBuilder(HTMLParser):
    def __init__(self):
        super().__init__(convert_charrefs=True)
        self.root = Node("root", {})
        self._open = [self.root]

    def handle_starttag(self, tag, attrs):
        node = Node(tag, attrs)
        self._open[-1].children.append(node)
        if tag not in VOID_TAGS:
            self._open.append(node)

    def handle_startendtag(self, tag, attrs):
        self._open[-1].children.append(Node(tag, attrs))

    def handle_endtag(self, tag):
        for depth in range(len(self._open) - 1, 0, -1):
            if self._open[depth].tag == tag:
                del self._open[depth:]
                return

    def handle_data(self, data):
        self._open[-1].children.append(data)


def parse_parts(body):
    """Maps each ``data-part`` name of a ``GET /screen`` answer to the node that holds its markup."""
    builder = TreeBuilder()
    builder.feed(body)
    builder.close()
    return {
        node.attrs["data-part"]: node
        for node in builder.root.children
        if isinstance(node, Node) and node.tag == "template" and "data-part" in node.attrs
    }


def is_unread(node):
    return (
        node.tag in UNREAD_TAGS
        or "hidden" in node.attrs
        or bool(UNREAD_CLASSES.intersection(node.classes))
    )


def flow(node, out):
    if isinstance(node, str):
        out.append(re.sub(r"\s+", " ", node))
        return
    if is_unread(node):
        return
    children = node.children
    if node.tag == "details" and "open" not in node.attrs:
        children = [child for child in children if isinstance(child, Node) and child.tag == "summary"]
    if node.tag == "br":
        out.append("\n")
    elif node.tag == "li":
        out.append("\n- ")
    elif node.tag == "q":
        out.append(OPENING_QUOTE)
    elif node.tag in BLOCK_TAGS:
        out.append("\n\n")
    for child in children:
        flow(child, out)
    if node.tag == "q":
        out.append(CLOSING_QUOTE)
    elif node.tag in BLOCK_TAGS:
        out.append("\n\n")


def text_of(node):
    out = []
    flow(node, out)
    lines = [re.sub(r" +", " ", line).strip() for line in "".join(out).split("\n")]
    return re.sub(r"\n{3,}", "\n\n", "\n".join(lines)).strip()


def entry_text(entry):
    header = entry.find("location-header") or entry.find("event-header")
    body = entry.find("text")
    lines = []
    if header is not None:
        lines.append(f"[{text_of(header)}]")
    if body is not None:
        label = INPUT_LABEL if "input" in entry.classes else ""
        lines.append(label + text_of(body))
    return "\n".join(lines)


def story_log_text(part):
    sections = []
    description = part.find("world-description")
    if description is not None:
        sections.append(text_of(description))
    entries = part.find_all("log-entry")
    sections.extend(entry_text(entry) for entry in entries)
    return sections, len(entries)


def sidebar_text(part):
    lines = []
    image = part.find("location-image")
    picture = next((node for node in image.descendants() if node.tag == "img"), None) if image else None
    if picture is not None and picture.attrs.get("alt"):
        lines.append(f"Room image: {picture.attrs['alt']}")
    names = [text_of(label) for label in part.find_all("image-label")]
    if names:
        lines.append("Characters here: " + ", ".join(names))
    return "\n".join(lines)


def read_screen(body):
    """The text of one screen, in the order of the page: the story, then the Room and the Characters,
    then the status line."""
    parts = parse_parts(body)
    missing = [name for name in SCREEN_PARTS_READ if name not in parts]
    if missing:
        raise ScreenError(f"the screen answer holds no part {', '.join(missing)}")
    sections, count = story_log_text(parts["story-log"])
    sections.append(sidebar_text(parts["visual-sidebar"]))
    sections.append(f"Status: {text_of(parts['status-display'])}")
    return Screen("\n\n".join(section for section in sections if section), count)
