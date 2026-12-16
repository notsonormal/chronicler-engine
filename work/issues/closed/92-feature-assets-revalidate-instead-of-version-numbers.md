# The browser checks each asset for changes, so `index.html` needs no version numbers

Source: retro ticket 179, decided by the owner on 2026-12-15 (see [the 2026-12-15 audit](../../wayfinder-maps/retro-issue-bucket/audit-2026-12-15.md), group f).

## Problem

`assets/index.html` loads its scripts and style sheets with 16 hand-set `?v=N` numbers. An agent that changes a file must raise its number, or the owner's browser keeps the old file. One miss reached a slice review (`b79d50ad`), and parallel branches conflict on the same numbers. The server sends no `Cache-Control` header: `ServeDir` in `src/adapters/driving/http/builders/router.rs` (the `/assets` service and the fallback) sends only `Last-Modified`, so the browser guesses how long to cache.

## Decision

The server sends `Cache-Control: no-cache` on every response of the asset services. The browser then asks on each page load whether a file changed, and an unchanged file comes back as `304 Not Modified`. The `?v=N` numbers go. The server runs on the owner's machine, so a check per file per load costs almost nothing.

## Done when

1. Every response from the `/assets` service and the asset fallback carries `Cache-Control: no-cache` (for example with the `set-header` feature of `tower-http`).
2. A conditional request for an unchanged asset gets `304`.
3. `assets/index.html` has no `?v=` number, and no doc or skill tells an agent to raise one.
4. An HTTP test checks the header and the `304`.

## Answer

The `/assets` service and the asset fallback now answer with `Cache-Control: no-cache`, so the browser revalidates each file on page load and an unchanged file answers `304 Not Modified`. `assets/index.html` links each script and style sheet without a `?v=` query string. Covered by `test_each_asset_answer_asks_the_browser_to_revalidate_and_an_unchanged_asset_answers_304` and `test_the_shell_links_each_asset_without_a_version_number` in `tests/http/dashboard.rs` (Spec Scenarios 39.28 and 39.29).
