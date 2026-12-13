"""Regression tests for `scripts/extract_http_routes.py`.

Run via ``python -m unittest discover scripts/tests`` or via ``build.py``.
"""

from __future__ import annotations

import io
from contextlib import redirect_stdout
import re
import sys
import tempfile
import unittest
from pathlib import Path
from unittest import mock

REPO_ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(REPO_ROOT / "scripts"))

import extract_http_routes as er  # noqa: E402

ENGINE_ROOT = REPO_ROOT


def _run_main(argv: list[str]) -> tuple[int, str]:
    """Run the script's ``main`` on ``argv``, returning its exit code and stdout."""
    captured = io.StringIO()
    with redirect_stdout(captured):
        return er.main(argv), captured.getvalue()


def _run_extract(source: str) -> list[er.Route]:
    return er.extract_routes(source)


def _render(routes: list[er.Route]) -> str:
    grouped = er.group_routes_by_area(routes)
    return er._render_document(grouped)


def _front_matter() -> str:
    return "---\ndiataxis: reference\ntitle: HTTP Routes\n---\n"


def _single_line_fixture() -> str:
    return (
        _front_matter()
        + "\n"
        + ".route(\"/\", get(handlers::index_handler))\n"
        + ".route(\"/fragment/header\", get(fragments::header_fragment))\n"
        + ".route(\"/action\", post(fragments::action_handler))\n"
        + ".route(\"/games\", post(games_fragment::create_game_handler))\n"
        + ".route(\"/debug/state\", get(debug::debug_state_handler))\n"
    )


def _multi_line_fixture() -> str:
    return (
        _front_matter()
        + "\n"
        + ".route(\n"
        + "    \"/fragment/visual-sidebar\",\n"
        + "    get(fragments::visual_sidebar_fragment),\n"
        + ")\n"
        + ".route(\n"
        + "    \"/worlds/:key/delete\",\n"
        + "    post(worlds_fragment::delete_world_handler),\n"
        + ")\n"
        + ".route(\"/debug/state\", get(debug::debug_state_handler))\n"
    )


def _bare_handler_fixture() -> str:
    return (
        "use super::handlers::index_handler;\n"
        + "use super::fragments;\n"
        + "use super::debug;\n"
        + "\n"
        + ".route(\"/\", get(index_handler))\n"
        + ".route(\"/fragment/header\", get(fragments::header_fragment))\n"
        + ".route(\"/debug/state\", get(debug::debug_state_handler))\n"
    )



class TestParserSingleLine(unittest.TestCase):

    def test_parses_each_route(self) -> None:
        routes = _run_extract(_single_line_fixture())
        self.assertEqual(len(routes), 5)

    def test_extracts_method_get(self) -> None:
        routes = _run_extract(_single_line_fixture())
        self.assertEqual(routes[0].verb, "GET")
        self.assertEqual(routes[1].verb, "GET")

    def test_extracts_method_post(self) -> None:
        routes = _run_extract(_single_line_fixture())
        self.assertEqual(routes[2].verb, "POST")

    def test_extracts_path(self) -> None:
        routes = _run_extract(_single_line_fixture())
        self.assertEqual(routes[0].path, "/")
        self.assertEqual(routes[1].path, "/fragment/header")
        self.assertEqual(routes[2].path, "/action")

    def test_extracts_handler(self) -> None:
        routes = _run_extract(_single_line_fixture())
        self.assertEqual(routes[0].handler, "handlers::index_handler")
        self.assertEqual(routes[4].handler, "debug::debug_state_handler")


class TestParserMultiLine(unittest.TestCase):
    def test_multi_line_parses_as_single_route(self) -> None:
        routes = _run_extract(_multi_line_fixture())
        self.assertEqual(len(routes), 3)

    def test_multi_line_extracts_path(self) -> None:
        routes = _run_extract(_multi_line_fixture())
        self.assertEqual(routes[0].path, "/fragment/visual-sidebar")
        self.assertEqual(routes[1].path, "/worlds/:key/delete")

    def test_multi_line_extracts_handler(self) -> None:
        routes = _run_extract(_multi_line_fixture())
        self.assertEqual(
            routes[0].handler, "fragments::visual_sidebar_fragment"
        )
        self.assertEqual(
            routes[1].handler, "worlds_fragment::delete_world_handler"
        )


class TestParserPathParameters(unittest.TestCase):
    def test_id_param_preserved(self) -> None:
        routes = _run_extract(
            ".route(\"/history/:id\", post(fragments::edit_history_handler))\n"
        )
        self.assertEqual(routes[0].path, "/history/:id")

    def test_key_param_preserved(self) -> None:
        routes = _run_extract(
            ".route(\"/worlds/:key\", post(worlds_fragment::update_world_handler))\n"
        )
        self.assertEqual(routes[0].path, "/worlds/:key")

    def test_index_param_preserved(self) -> None:
        routes = _run_extract(
            ".route("
            "\"/message/:id/swipe/:index\", "
            "post(fragments::switch_swipe_handler))\n"
        )
        self.assertEqual(routes[0].path, "/message/:id/swipe/:index")

    def test_multiple_params_in_one_path(self) -> None:
        routes = _run_extract(
            ".route("
            "\"/prompt-presets/:id/activate\", "
            "post(prompt_presets_fragment::activate_preset_handler))\n"
        )
        self.assertEqual(routes[0].path, "/prompt-presets/:id/activate")


class TestParserUseImportNormalization(unittest.TestCase):
    def test_bare_handler_normalized(self) -> None:
        routes = _run_extract(_bare_handler_fixture())
        self.assertEqual(routes[0].handler, "handlers::index_handler")

    def test_already_qualified_handler_unchanged(self) -> None:
        routes = _run_extract(_bare_handler_fixture())
        self.assertEqual(routes[1].handler, "fragments::header_fragment")

    def test_unknown_bare_handler_left_alone(self) -> None:
        routes = _run_extract(
            "use super::fragments;\n"
            + ".route(\"/x\", get(some_unknown_handler))\n"
        )
        self.assertEqual(routes[0].handler, "some_unknown_handler")



class TestGrouping(unittest.TestCase):
    def test_areas_initialized(self) -> None:
        routes = _run_extract(_single_line_fixture())
        grouped = er.group_routes_by_area(routes)
        for _prefix, area in er.AREA_GROUPS:
            self.assertIn(area, grouped)

    def test_fragments_grouped_together(self) -> None:
        routes = _run_extract(
            ".route(\"/a\", get(layout::a))\n"
            + ".route(\"/b\", get(layout::b))\n"
            + ".route(\"/c\", get(layout::c))\n"
        )
        grouped = er.group_routes_by_area(routes)
        self.assertEqual(len(grouped["Layout fragments"]), 3)

    def test_unknown_prefix_bucketed(self) -> None:
        routes = _run_extract(
            ".route(\"/x\", get(mystery_module::handler))\n"
        )
        grouped = er.group_routes_by_area(routes)
        self.assertEqual(len(grouped["_unknown"]), 1)



class TestDocEmission(unittest.TestCase):
    def setUp(self) -> None:
        self.routes = _run_extract(_single_line_fixture())
        self.doc = _render(self.routes)

    def test_front_matter_diataxis_reference(self) -> None:
        self.assertIn("diataxis: reference", self.doc)

    def test_front_matter_title(self) -> None:
        self.assertIn("title: HTTP Routes", self.doc)

    def test_overview_h2(self) -> None:
        self.assertIn("## Overview", self.doc)

    def test_empty_areas_no_h2(self) -> None:
        self.assertIn("## Overview", self.doc)
        self.assertIn("## Core", self.doc)
        self.assertEqual(self.doc.count("## Core"), 1)
        self.assertIn("## Unknown areas", self.doc)
        for _prefix, area in er.AREA_GROUPS:
            if area != "Core":
                self.assertNotIn(f"## {area}", self.doc)

    def test_table_row_count_matches_routes(self) -> None:
        rows = re.findall(r"^\| (?:GET|POST) \|", self.doc, flags=re.MULTILINE)
        self.assertEqual(len(rows), len(self.routes))

    def test_table_renders_backticked_path_and_handler(self) -> None:
        self.assertIn("| GET | `/` | `index_handler` |", self.doc)



class TestRealRouter(unittest.TestCase):
    def test_real_router_route_count_matches_grep(self) -> None:
        # Cross-check against `grep -c '\.route('` on the same file —
        # guards against parser drift from the file's structure.
        router_path = ENGINE_ROOT / er.ROUTER_REL
        if not router_path.exists():
            self.skipTest(f"router.rs not found: {router_path}")
        source = router_path.read_text(encoding="utf-8")
        grep_count = source.count(".route(")
        routes = er.extract_routes(source)
        self.assertEqual(len(routes), grep_count)

    def test_real_router_doc_passes_validator(self) -> None:
        # Write the doc to a temp file under a fake engine root; run the
        # validator in single-file mode so unrelated warnings from other
        # docs do not contaminate the result.
        router_path = ENGINE_ROOT / er.ROUTER_REL
        if not router_path.exists():
            self.skipTest(f"router.rs not found: {router_path}")

        sys.path.insert(
            0,
            str(REPO_ROOT / "scripts"),
        )
        import validate_docs as vd

        source = router_path.read_text(encoding="utf-8")
        routes = er.extract_routes(source)
        grouped = er.group_routes_by_area(routes)
        rendered = er._render_document(grouped)

        with tempfile.TemporaryDirectory(
            prefix="http-routes-validate-"
        ) as tmp_str:
            fake_engine_root = Path(tmp_str)
            # docs_root for a reference doc under docs/diataxis/reference/
            # is <engine_root>/docs/diataxis; doc's relative links traverse
            # `../../` back into engine_root territory, so stub those files.
            (
                fake_engine_root / "docs" / "diataxis" / "reference" / "frontend"
            ).mkdir(parents=True)
            (fake_engine_root / "docs" / "AGENTS.md").write_text(
                "# stub\n", encoding="utf-8"
            )
            (
                fake_engine_root / "src" / "adapters" / "driving" / "http" / "builders"
            ).mkdir(parents=True)
            (
                fake_engine_root
                / "src"
                / "adapters"
                / "driving"
                / "http"
                / "builders"
                / "router.rs"
            ).write_text("// stub\n", encoding="utf-8")
            (fake_engine_root / "scripts").mkdir(
                parents=True
            )
            (
                fake_engine_root
                / "scripts"
                / "extract_http_routes.py"
            ).write_text("# stub\n", encoding="utf-8")

            doc_path = (
                fake_engine_root
                / "docs"
                / "diataxis"
                / "reference"
                / "http_routes.md"
            )
            doc_path.write_text(rendered, encoding="utf-8")

            report = vd.scan_file(doc_path, fake_engine_root)
            self.assertEqual(
                [v.rule for v in report.violations],
                [],
                f"violations: {report.violations}",
            )


class TestWriter(unittest.TestCase):
    def test_write_document_round_trip(self) -> None:
        with tempfile.TemporaryDirectory(prefix="http-routes-write-") as tmp_str:
            tmp = Path(tmp_str)
            routes = _run_extract(_single_line_fixture())
            grouped = er.group_routes_by_area(routes)
            rendered = er._render_document(grouped)

            out_path = (
                tmp / "docs" / "diataxis" / "reference" / "frontend" / "http_routes.md"
            )
            written = er.write_document(tmp, rendered)
            self.assertEqual(written, out_path)
            self.assertTrue(out_path.exists())
            self.assertEqual(out_path.read_text(encoding="utf-8"), rendered)

    def test_stdout_flag_does_not_write_file(self) -> None:
        rc, out = _run_main(["--stdout", "--router", str(ENGINE_ROOT / er.ROUTER_REL)])
        self.assertEqual(rc, 0)
        self.assertTrue(out.startswith("---"))

    def test_a_second_run_reports_the_doc_unchanged(self) -> None:
        router_path = ENGINE_ROOT / er.ROUTER_REL
        if not router_path.exists():
            self.skipTest(f"router.rs not found: {router_path}")

        with tempfile.TemporaryDirectory(prefix="http-routes-unchanged-") as tmp_str:
            out_path = Path(tmp_str) / "http_routes.md"
            argv = ["--router", str(router_path), "--output", str(out_path)]

            rc, first = _run_main(argv)
            self.assertEqual(rc, 0)
            self.assertIn("Wrote", first)

            with mock.patch.object(Path, "write_text") as write_text:
                rc, second = _run_main(argv)

            self.assertEqual(rc, 0)
            self.assertIn("unchanged", second)
            write_text.assert_not_called()


class TestRouteCheck(unittest.TestCase):
    """`unknown_routes`: route strings in docs and skills must be in the generated table."""

    TABLE = (
        "| Method | Path | Handler |\n|---|---|---|\n"
        "| GET | `/` | `index_handler` |\n"
        "| GET | `/status/busy` | `busy_status_handler` |\n"
        "| POST | `/games/:id/switch` | `switch_game_handler` |\n"
        "| POST | `/message/:id/swipe/:index` | `switch_swipe_handler` |\n"
        "| GET | `/fragment/header` | `header_fragment` |\n"
    )

    def setUp(self) -> None:
        self._tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self._tmp.cleanup)
        self.root = Path(self._tmp.name)
        table = self.root / er.OUTPUT_REL
        table.parent.mkdir(parents=True)
        table.write_text(self.TABLE, encoding="utf-8")
        self.routes = er.load_route_table(self.root)

    def unknown(self, text: str) -> list[tuple[int, str]]:
        return er.unknown_routes(text, self.routes)

    def test_prefixes_come_from_the_table(self) -> None:
        self.assertEqual(er.route_prefixes(self.routes), {"status", "games", "message", "fragment"})

    def test_listed_routes_pass_including_params_and_hosts(self) -> None:
        text = (
            "Poll `/status/busy`, then `curl http://localhost:3001/fragment/header`.\n"
            "```sh\ncurl -X POST localhost:$PORT/games/7/switch\n```\n"
            "Use `/message/{id}/swipe/2` or `/games/:id/switch`.\n"
        )
        self.assertEqual(self.unknown(text), [])

    def test_unknown_route_has_its_line_and_route(self) -> None:
        text = "ok `/status/busy`\nstale `/status/generating` here\n"
        self.assertEqual(self.unknown(text), [(2, "/status/generating")])

    def test_wrong_segment_count_is_unknown(self) -> None:
        self.assertEqual(len(self.unknown("`/games/7/switch/now` and `/games/7`")), 2)

    def test_source_paths_and_file_paths_are_not_routes(self) -> None:
        text = (
            "`application/games/active.rs`, `data/settings.json`, "
            "`<target-dir>/status/x`, `http/fragment/y`.\n"
        )
        self.assertEqual(self.unknown(text), [])

    def test_family_mentions_are_not_routes(self) -> None:
        self.assertEqual(self.unknown("`/fragment/\u2026`, `/fragment/*`, `/fragment/<name>`, `/fragment/`"), [])

    def test_trailing_punctuation_is_not_part_of_the_route(self) -> None:
        self.assertEqual(self.unknown("See /status/busy. Also (/fragment/header)."), [])

    def test_a_missing_table_loads_as_none(self) -> None:
        (self.root / er.OUTPUT_REL).unlink()
        self.assertIsNone(er.load_route_table(self.root))

    def test_live_table_lists_a_param_route_and_rejects_a_removed_one(self) -> None:
        routes = er.load_route_table(REPO_ROOT)
        self.assertTrue(er.route_is_listed("/message/3/swipe/1", routes))
        self.assertTrue(er.route_is_listed("/screen", routes))
        self.assertFalse(er.route_is_listed("/status/generating", routes))


if __name__ == "__main__":
    unittest.main()