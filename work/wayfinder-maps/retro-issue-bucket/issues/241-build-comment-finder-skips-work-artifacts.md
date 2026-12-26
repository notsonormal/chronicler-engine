# `comment_finder.py` `--branch` and `--uncommitted` scan `work/**/*.html`

Type: build (AFK)
Status: open
Blocked by: —

## Question

Should `comment_finder.py`'s `--branch` and `--uncommitted` modes skip files under `work/` instead of listing saved HTML work-record assets?

## Context

Source: `/retro` 2026-12-21 of the `new-worlds` integration after-plan pass (`9c2dc486-dfcb-40e0-8c44-da98a8340bdf`, comment-fixer slices `832d1ff5`, `db529b52`, `5528bcf4`, `4a32768d`).

- **known** `.agents/skills/chronicler-comment-fixer/scripts/comment_finder.py:60-67` defines `_is_source(path)` by file suffix alone, without checking the directory.
- **known** `_changed_source_files(diff_base)` (`comment_finder.py:79-91`) passes every changed path through `_is_source(f)`.
- **known** `get_all_source_files()` (`comment_finder.py:96-119`) already limits `.html`, `.css`, and JS scanning to `assets/`, `scripts/`, `.agents/`, and `.pi/`, excluding `work/`.
- **known** Running `comment_finder.py --branch main` emitted 51 comments from `work/wayfinder-maps/new-worlds/assets/pk-girl-round2-overview.html`, requiring manual filtering.

## Done when

1. `_is_source(path)` or `_changed_source_files(diff_base)` in `.agents/skills/chronicler-comment-fixer/scripts/comment_finder.py` excludes paths under `work/` (matching `get_all_source_files()`).
2. `scripts/tests/test_comment_finder.py` pins that a `.html` or `.js` file under `work/` is ignored by `--branch` and `--uncommitted`.
3. `python build.py py-tests` passes.
