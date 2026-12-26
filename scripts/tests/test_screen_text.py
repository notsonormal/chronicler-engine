"""Unit tests for scripts/screen_text.py: the text that a person reads on the Game tab.

The first tests read ``fixtures/screen/pk_girl_opening.html``, the answer of ``GET /screen`` that
a real probe server gave for a fresh Game of The PK Girl (no model call). The others read
small pages built from the markup of the real templates, to place a marker where the
markup holds more than a person sees.
"""

from __future__ import annotations

import sys
import unittest
from pathlib import Path

SCRIPTS = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(SCRIPTS))

import screen_text  # noqa: E402

FIXTURE = Path(__file__).resolve().parent / "fixtures/screen/pk_girl_opening.html"

RAW_MARKER = "marker-in-data-raw-text"
VALUES_MARKER = "marker-in-hx-vals"
TITLE_MARKER = "marker-in-title"
OPTION_TEXT = "Ask the guard about the door"
OPTION_MARKER = "marker-in-an-option"


def entry(kind, text, entry_id=7, header="", controls=""):
    return (
        f'<div class="log-entry {kind}" id="entry-{entry_id}" data-id="{entry_id}" '
        f'data-raw-text="{RAW_MARKER}"><div class="message-header"><div class="message-info">'
        f'{header}</div><div class="message-actions"><button class="action-btn delete-btn" '
        f"hx-post=\"/history/delete\" hx-vals='{{\"message\": \"{VALUES_MARKER}\"}}' "
        f'title="{TITLE_MARKER}" aria-label="Delete">Delete</button></div></div>'
        f'<span class="text">{text}</span>{controls}</div>'
    )


SWIPE_CONTROLS = (
    '<div class="swipe-controls"><button class="action-btn swipe-btn" disabled title="Previous swipe">'
    '</button><span class="swipe-counter">2 / 3</span><button type="button" class="action-btn rewrite-btn">'
    '<span class="rewrite-btn-label">Rewrite</span></button><button class="action-btn room-btn">'
    '<span class="room-btn-label">Hall</span></button></div>'
)
TIMESTAMP = '<span class="timestamp">10:32</span>'
LOCATION = (
    '<span class="location-header">The Front Gates</span>'
    '<span class="location-timestamp">- 10:32</span>'
)
EMPTY_SIDEBAR = (
    '<div id="visual-sidebar" class="location-header-bar"><div class="image-container no-image">'
    '<div class="placeholder">No Room Image</div></div></div>'
    '<div class="character-portrait-divider"></div><div class="character-portraits"></div>'
)
READY = '<span class="status ready" data-status="idle">Ready</span>'


def screen(story="", sidebar=EMPTY_SIDEBAR, status=READY, options=""):
    return (
        f'<template data-part="story-log">{story}</template>'
        f'<template data-part="visual-sidebar">{sidebar}</template>'
        f'<template data-part="options-dock">{options}</template>'
        f'<template data-part="status-display">{status}</template>'
    )


def read(story="", include_options=False, **parts):
    return screen_text.read_screen(screen(story, **parts), include_options=include_options)


class RealScreenTests(unittest.TestCase):
    def setUp(self):
        self.read = screen_text.read_screen(FIXTURE.read_text(encoding="utf-8"))

    def test_the_opening_of_a_fresh_game_reads_as_the_world_block_then_the_room_and_its_story(self):
        sections = self.read.text.split("\n\n")

        self.assertEqual(sections[0], "About this World")
        self.assertTrue(sections[1].startswith("Rittersburg is a mid-sized American city"))
        self.assertTrue(sections[1].endswith("a choice of whom to trust."))
        self.assertTrue(sections[2].startswith("[Majesty Mall: Front]\nThe tires of your motorcycle"))
        self.assertTrue(sections[3].startswith("It is relatively early in the evening"))
        self.assertTrue(sections[3].endswith("the best ice cream parlor in town."))
        self.assertEqual(sections[4], "Status: Ready")
        self.assertEqual(len(sections), 5)
        self.assertEqual(self.read.message_count, 1)

    def test_nothing_that_only_the_markup_holds_shows_in_the_text(self):
        for markup in (
            "data-raw-text",
            "hx-post",
            "entry-2",
            "1 / 3",
            "Rewrite",
            "Edit",
            "Previous swipe",
            "17:50",
            "#i-pencil",
            "<",
            ">",
        ):
            self.assertNotIn(markup, self.read.text, markup)

    def test_the_room_with_no_image_adds_no_line(self):
        self.assertNotIn("Room image", self.read.text)
        self.assertNotIn("No Room Image", self.read.text)


class MarkupOnlyTests(unittest.TestCase):
    def test_a_marker_in_an_attribute_or_a_control_never_shows(self):
        story = entry("narration", "<p>The gate is shut.</p>", header=TIMESTAMP, controls=SWIPE_CONTROLS)

        text = read(story).text

        self.assertEqual(text, "The gate is shut.\n\nStatus: Ready")
        for marker in (RAW_MARKER, VALUES_MARKER, TITLE_MARKER):
            self.assertNotIn(marker, text)

    def test_the_text_of_an_option_never_shows_even_when_the_options_part_comes(self):
        options = (
            f'<div class="options-strip"><div class="option-item"><button type="button" class="option-btn" '
            f'data-raw-text="{OPTION_MARKER}">{OPTION_TEXT}</button></div></div>'
        )

        text = read(entry("narration", "<p>Hello.</p>"), options=options).text

        self.assertNotIn(OPTION_TEXT, text)
        self.assertNotIn(OPTION_MARKER, text)

    def test_a_page_without_one_of_the_three_parts_is_refused(self):
        body = '<template data-part="story-log"></template><template data-part="status-display"></template>'

        with self.assertRaisesRegex(screen_text.ScreenError, "visual-sidebar"):
            screen_text.read_screen(body)

    def test_a_hidden_element_and_a_closed_details_show_only_what_a_person_sees(self):
        story = (
            '<div class="log-entry narration"><span class="text"><p>Seen.</p>'
            '<div hidden>Hidden text.</div>'
            "<details><summary>More</summary>Folded text.</details>"
            "<details open><summary>Open</summary>Unfolded text.</details></span></div>"
        )

        text = read(story).text

        self.assertIn("Seen.", text)
        self.assertNotIn("Hidden text.", text)
        self.assertNotIn("Folded text.", text)
        self.assertIn("More", text)
        self.assertIn("Unfolded text.", text)


class StoryTests(unittest.TestCase):
    def test_a_typed_input_is_marked_as_the_players_own_and_a_narration_is_not(self):
        story = entry("narration", "<p>The door creaks.</p>", 1) + entry("input", "<p>open the door</p>", 2)

        screen_read = read(story)

        self.assertEqual(
            screen_read.text,
            "The door creaks.\n\nYou: open the door\n\nStatus: Ready",
        )
        self.assertEqual(screen_read.message_count, 2)

    def test_a_room_header_and_an_event_header_head_their_message_without_the_timestamp(self):
        story = entry("narration", "<p>Night falls.</p>", 1, header=LOCATION) + entry(
            "narration",
            "<p>A bell rings.</p>",
            2,
            header=(
                '<span class="header-end"><span class="event-header"><span class="visually-hidden">Event: </span>'
                'The bell</span><span class="event-timestamp">- 10:40</span></span>'
            ),
        )

        self.assertEqual(
            read(story).text,
            "[The Front Gates]\nNight falls.\n\n[The bell]\nA bell rings.\n\nStatus: Ready",
        )

    def test_paragraphs_line_breaks_lists_and_curly_quotes_keep_their_shape(self):
        text_html = (
            "<p>She said <q>wait</q> and <em>left</em>.<br>Then silence.</p>"
            "<ul><li>a key</li><li>a coin</li></ul><p>It&#39;s &amp; done.</p>"
        )

        text = read(entry("narration", text_html)).text

        self.assertEqual(
            text,
            "She said \u201cwait\u201d and left.\nThen silence.\n\n- a key\n- a coin\n\nIt's & done.\n\nStatus: Ready",
        )

    def test_an_unclosed_paragraph_still_reads(self):
        self.assertEqual(
            read(entry("narration", "<p>One.<p>Two.")).text,
            "One.\n\nTwo.\n\nStatus: Ready",
        )

    def test_the_message_count_is_zero_for_a_story_log_with_no_message(self):
        self.assertEqual(read("").message_count, 0)

    def test_the_world_block_reads_with_its_title(self):
        story = (
            '<details class="world-description" open data-keep="open"><summary>About this World</summary>'
            '<div class="world-description-text"><p>A <q>quiet</q> town.</p></div></details>'
        )

        screen_read = read(story)

        self.assertEqual(screen_read.text, "About this World\n\nA \u201cquiet\u201d town.\n\nStatus: Ready")
        self.assertEqual(screen_read.message_count, 0)


class SidebarTests(unittest.TestCase):
    def sidebar(self, image, portraits):
        return (
            f'<div id="visual-sidebar" class="location-header-bar">{image}</div>'
            f'<div class="character-portrait-divider"></div><div class="character-portraits">{portraits}</div>'
        )

    def portrait(self, name):
        return (
            f'<div class="image-container character-portrait"><img src="/img/{name}.png" alt="{name}" />'
            f'<div class="image-label" aria-hidden="true" title="{TITLE_MARKER}">{name}</div></div>'
        )

    def test_the_room_image_gives_its_alt_and_the_portraits_give_their_names(self):
        sidebar = self.sidebar(
            '<div class="image-container location-image"><img src="/img/gate.png" alt="The Front Gates" /></div>',
            self.portrait("Mara") + self.portrait("Jo"),
        )

        self.assertEqual(
            read(sidebar=sidebar).text,
            "Room image: The Front Gates\nCharacters here: Mara, Jo\n\nStatus: Ready",
        )

    def test_a_portrait_title_and_an_image_path_never_show(self):
        sidebar = self.sidebar("", self.portrait("Mara"))

        text = read(sidebar=sidebar).text

        self.assertNotIn(TITLE_MARKER, text)
        self.assertNotIn("/img/", text)


class StatusTests(unittest.TestCase):
    def test_a_busy_step_reads_as_its_label(self):
        status = '<span class="status thinking" data-status="thinking">Generating narration…</span>'

        self.assertEqual(read(status=status).text, "Status: Generating narration…")

    def test_a_failure_line_shows_without_its_details_or_their_button(self):
        status = (
            '<div data-status="failed"><div class="error-disclosure"><span class="error-disclosure-message">'
            '<span class="error-disclosure-text">The narrator failed.</span></span>'
            '<button type="button" class="error-details-toggle">Details</button>'
            '<div class="error-detail-popover" id="p" hidden><pre>raw body of the failure</pre></div></div></div>'
        )

        self.assertEqual(read(status=status).text, "Status: The narrator failed.")


class OptionsTests(unittest.TestCase):
    def test_options_dock_shows_the_label_and_numbered_shown_text_without_buttons_forms_or_raw_text(self):
        options = (
            '<div class="options-strip">'
            '<div class="options-label">'
            '<span>Options — pick one, or type your own</span>'
            '<form class="options-regen-form" hx-post="/action/check">'
            '<input type="hidden" name="command" value="/options" />'
            '<button type="submit" class="mini-btn" title="New options" aria-label="New options">Regen</button>'
            "</form></div>"
            '<div class="option-item">'
            f'<button type="button" class="option-btn" data-raw-text="{OPTION_MARKER}" onclick="useOption(this)">'
            '<em>Ask</em> the <q>guard</q></button>'
            '<button type="button" class="mini-btn" title="Edit before send">Edit</button>'
            "</div>"
            '<div class="option-item">'
            '<button type="button" class="option-btn" data-raw-text="/walk north">Walk north</button>'
            "</div></div>"
        )

        screen_read = read(entry("narration", "<p>Hello.</p>"), include_options=True, options=options)

        self.assertEqual(
            screen_read.text,
            "Hello.\n\n"
            "Options — pick one, or type your own\n"
            "1. Ask the \u201cguard\u201d\n"
            "2. Walk north\n\n"
            "Status: Ready",
        )
        self.assertEqual(
            screen_read.options,
            (
                screen_text.ScreenOption("Ask the \u201cguard\u201d", OPTION_MARKER),
                screen_text.ScreenOption("Walk north", "/walk north"),
            ),
        )
        self.assertIsNone(screen_read.options_failure)
        for hidden_text in (OPTION_MARKER, "/walk north", "/options", "New options", "Edit before send", "Regen"):
            self.assertNotIn(hidden_text, screen_read.text)

    def test_options_failure_shows_only_the_failure_line_without_details(self):
        options = (
            '<div class="options-notice" role="status">'
            '<span class="options-notice-line">Options generation failed</span>'
            '<details class="options-notice-details" data-keep="open">'
            "<summary>Details</summary><pre>secret raw error body</pre></details></div>"
        )

        screen_read = read(entry("narration", "<p>Hello.</p>"), include_options=True, options=options)

        self.assertEqual(screen_read.text, "Hello.\n\nOptions generation failed\n\nStatus: Ready")
        self.assertEqual(screen_read.options, ())
        self.assertEqual(screen_read.options_failure, "Options generation failed")
        self.assertNotIn("Details", screen_read.text)
        self.assertNotIn("secret raw error body", screen_read.text)

    def test_empty_options_dock_adds_no_section(self):
        screen_read = read(entry("narration", "<p>Hello.</p>"), include_options=True, options="")

        self.assertEqual(screen_read.text, "Hello.\n\nStatus: Ready")
        self.assertEqual(screen_read.options, ())
        self.assertIsNone(screen_read.options_failure)

    def test_reading_with_options_refuses_a_page_missing_options_dock(self):
        body = (
            '<template data-part="story-log"></template>'
            '<template data-part="visual-sidebar"></template>'
            '<template data-part="status-display"></template>'
        )

        with self.assertRaisesRegex(screen_text.ScreenError, "options-dock"):
            screen_text.read_screen(body, include_options=True)


if __name__ == "__main__":
    unittest.main()
