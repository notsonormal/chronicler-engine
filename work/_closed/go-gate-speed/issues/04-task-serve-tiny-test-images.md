# Task: serve tiny test images with the real sizes

Type: task
Status: resolved
Blocked by: 01, 12

## Question

Does it cut the browser step to serve tiny, valid images with each original's pixel size, instead of the 41 MB of real images in `data/images/`?

## Context

- Read the map's [Notes](../map.md#notes) first: branch, measuring and Answer rules.
- The plan is step 1 of go-port [ticket 36](../../../wayfinder-maps/go-port/issues/36-build-cut-browser-chromium-and-harness-overhead.md): a mirror of `data/images/` in `tmp/browser-images/`, made once in `tests/browser/support/global-setup.ts`, with valid solid-colour PNG and JPEG files of the same width and height. `tests/browser/support/engine.ts` links the mirror instead of `data/images`. Go still serves the files through its real `/data/images/` route.
- Ticket 36 lists the failure modes: a broken image header, and the tests that read image size or decoding (`story_log.spec.ts` near lines 864–1015, `characters.spec.ts`, `personas.spec.ts`). Do not stub images with `page.route`: it adds a round trip to Node per request and hides real serving bugs.
- Label: same coverage, unless a test checks the image bytes.

## Done when

The experiment branch is pushed, and the Answer follows the map's Answer rules, including Chromium's CPU time before and after.

## Comments

- 2026-12-22 (coordinator): parked until the owner rules on Lightpanda. With the split suite of [ticket 12](12-task-try-other-browser-tools-on-real-tests.md), Chromium uses about 39 CPU-seconds of the browser step in place of 257 [K], and Lightpanda does not draw the pictures [I]. If he accepts it, close this ticket without work, unless a small trial looks worth it. If he refuses it, this ticket is open again.

## Answer

**Verdict: keep.** Branch `speed/tiny-images`, commit `8a0dab4` on `d1a3fbd`. Merged into `speed/integration` as `39bf10b` (coordinator, 2026-12-23).

**What it does.** The global setup runs `scripts/small_images.go`, which deletes `tmp/browser-images/` and writes a one-colour copy of each of the 44 pictures, with the same name, format and pixel size (41 MB → 30 KB, about 0.5 s). The engines link that folder, and Go serves it through its normal route. `data/` and product code are unchanged.

**Split suite**, `browser` scenario, A = `d1a3fbd`, B = branch, raw data in `~/.local/share/chronicler-evidence/go-gate-speed/tiny-images/` (`split-valid/`). The machine was busy (other sessions), so the runs spread widely. Seconds.

| round | wall A | wall B | wall B − A | CPU A | CPU B | CPU B − A | CPU of others, A / B |
|---|---|---|---|---|---|---|---|
| 1 | 167.7 | 132.8 | −34.8 | 218.4 | 183.7 | −34.7 | 280 / 197 |
| 3 | 86.9 | 118.1 | +31.2 | 179.2 | 177.1 | −2.1 | 49 / 173 |
| 4 | 145.5 | 79.7 | −65.8 | 208.5 | 155.5 | −52.9 | 225 / 53 |
| 5 | 137.5 | 120.6 | −16.9 | 205.0 | 170.4 | −34.6 | 199 / 173 |
| 6 | 148.3 | 113.0 | −35.3 | 211.4 | 176.1 | −35.3 | 232 / 142 |
| median of differences | | | −34.8 | | | −34.7 | |

- At equal CPU use of others: wall **−18.2 ± 4.0 s**, CPU **−28.9 ± 2.7 s** [K]. In round 3, B ran beside 3.5 times more work of others.
- Chromium's sampled CPU: 69.5 → 48.9 CPU-s (medians, counts). Peak memory of the process tree: 2101 → 2034 MB (within noise).
- **On a quiet machine the saving is likely smaller** [I], because it grows with load. The one quiet pair, across rounds 3 (A, others at 0.56 CPUs) and 4 (B, 0.66 CPUs): 86.9 → 79.7 s, 179 → 156 CPU-s. The report's cost of one CPU of others (62 s) puts that pair at about 13 s. So expect 7–13 s of wall on a quiet machine, from one pair.

**Runs.** Full split runs of the branch: 6 of 6 passed, in a row. Full Chromium run: 219 passed. `--repeat-each=5` of `story_log`, `characters`, `personas`, `rewrite` and `slash_menu`: 270 passed. `./scripts/gate.sh --no-browser`: passed. Public check: no finding.

**One failure, in a baseline run** (round 2, A): all 172 Lightpanda tests failed with `setpriv: failed to execute …/mise/shims/lightpanda: No such file or directory`. The shim was written again at 10:47, during the run [I: the `mise install` of our own agent on `speed/review-fixes`, whose commit that pins Lightpanda has the same minute]. Round 2 is left out of the table (B passed it: 107.5 s). Rounds 3–6 name the binary with `CHRONICLER_LIGHTPANDA`. `tests/browser/run.py` took the shim from `PATH`; `speed/review-fixes` replaces that lookup.

**The one test with the shipped pictures:** `story_log.spec.ts`, "a picture that arrives after the swap keeps a bottom-pinned log at its bottom" (`browser_story_log.md` scenario 21). It runs on Chromium and reads that `death_flag/game.png` is loaded (`naturalWidth > 0`) and taller than 100 px, so it shows that a browser draws a shipped picture.

**Claims that depend on a late picture** (`story_log.spec.ts`):

- Scenario 21: holds `game.png` with a route, and has the shipped picture.
- Scenario 22: holds `game.png` with a route. The hold keeps it late, and the small copy has the same height.
- Scenarios 11 and 18: hold every picture for the whole test. Unchanged.
- Scenarios 15, 16, 20 and 23 wait until the pictures are complete before they scroll, so they do not depend on it.

**Label: same coverage of the claims.** Two things are weaker. A damaged shipped picture other than `game.png` would now reach no browser (I found no test that reads that such a picture decodes [I]). A timing defect that only slow pictures show, and that no test claims, is less likely to appear by chance.

