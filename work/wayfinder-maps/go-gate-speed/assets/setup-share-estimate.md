# Setup share of the browser tests with "UI setup: yes"

Made for [ticket 23](../issues/23-task-start-browser-tests-from-prepared-state.md) of the map [Make the Go gate fast](../map.md). It answers: how much test time goes into setup that a test builds through the page before the step it checks, so that "start browser tests from prepared state" can be judged big or small.

## Sources

- Tests and helpers: Go worktree `/workspace/worktrees/chronicler-engine-go/speed-integration`, branch `speed/integration` at `229f16a4fa13916cba9d4461a266a7808427329e`: `tests/browser/*.spec.ts`, `tests/browser/support/{engine,fixtures,screen,global-setup}.ts`, `internal/adapters/storage/sqlite/sql.go` (schema).
- Test list, classes and "UI setup" marks: [browser-test-classes.md](browser-test-classes.md) (Go `main` at `346d68d`).
- Times: `~/.local/share/chronicler-evidence/go-gate-speed/baseline-346d68d/runs/browser-baseline-{1,2,3}.browser.json` (median of 3 runs per test; phases `before_hooks_ms`, `pre_goto_ms`, `goto_ms`, `ready_ms`, `after_hooks_ms`, `duration_ms`).
- Reading task only: no test, build or benchmark was run. The line numbers of the tests are those of `346d68d`; I read them in `229f16a` by file and line, and the file names and the order of the tests matched.

Epistemic status: **known** = read in a file. **inferred** = derived from what the lines do and from the times. **guessed** = a judgement with no direct evidence.

## Result in one paragraph

The 78 tests with "UI setup: yes" take 123.7 test-seconds (known). Of that, 28.9 s are fixed phases (known), 11.5 s are mock `delay_ms` waits (known), and about 83 s are test body without delays. Setup in that body is 14.7–36.1 s (inferred). A prepared state could remove 11.6–28.3 s of it, middle about 20 s (inferred): 6–14 s of wall time with 2 workers, or 4–10 % of all 292 browser test-seconds. That is a small win, not a big one. The estimate is rough, about ±50 %.

## Method

1. Take the 40 slowest "UI setup: yes" tests (by the median seconds of the table). Read each body. Split it into setup (state that the scenario does not check) and the checked part. For the 38 shorter tests I read the top of the body and judged the rest by title and scenario.
2. Fixed phases per test are the sum of the five hook and page-load phases of the JSON (known). They average 0.37 s per test and are not setup.
3. Setup seconds are an estimate (inferred) with a low and a high value, from a cost per operation. I calibrated the cost against short tests of the "no" class that do one such thing, and I capped every estimate by the body time (total minus fixed phases):
   - a narration turn under the page's default 1 s poll: 0.3–1.1 s (the spread is where the poll tick falls);
   - a turn, a `/options` call or a rewrite Draft with `slowTheTimer`: 0.12–0.3 s; a `/options` call with the default poll: 0.1–0.3 s;
   - open a dialog, a panel or a tab: 0.03–0.1 s; a stub preview: 0.1–0.25 s; create a Connection in the Settings dialog: 0.15–0.4 s.
4. Delay seconds count only `delay_ms` waits that the test really waits for (known from the code). The 60 s holds are not waited: the engine is killed with SIGKILL when the test ends.
5. Preparable: **Y** all of the setup could come from a SQLite file or data folder that the real engine made; **N** it is page state or a held request; **P** part of it. P counts as 50 % in the totals.
   What the file can hold (known, `sql.go`): Messages and swipes, `docks` (offered options, failure line), `llm_messages` (role health is read from the newest call record), rewrite chats and drafts, a second Game, presets, Connections. What it cannot hold: a running Job, a held route, an open dialog or panel, a popover, focus, `sessionStorage`, a page route stub.

## The 40 slowest tests with "UI setup: yes"

Seconds are test-seconds (divide by 2 workers for wall time). `dash_p1` is `dashboard_part1.spec.ts`, `dash_p2` is `dashboard_part2.spec.ts`. Setup is the estimate, low–high.

| file:line | total s | setup s | delay s | prep | what the setup builds |
|---|---|---|---|---|---|
| rewrite:117 | 10.51 | 0.15–0.40 | 7.5 | Y | Open panel, first Draft. The 3×2.5 s delays are in the checked part. |
| story_log:914 | 4.78 | 0.50–1.10 | 0 | Y | Case 4 only: one played turn, default poll. |
| rewrite:501 | 3.71 | 0.30–0.70 | 2.0 | Y | One turn, panel, one Draft. The 2 s Quantifier delay is in the checked part. |
| dash_p1:22 | 3.52 | 0.10–0.25 | 2.0 | N | Preview stub plus intercepted send. This is the scenario itself. |
| screen:392 | 3.29 | 0.50–1.10 | 0 | Y | Two `/options`, one failing turn, edit/selection/popover state. |
| dash_p2:1182 | 3.27 | 0.45–1.10 | 0 | Y | Two Games, `/options` in each, one turn, switch and reload. |
| prompt_presets:68 | 2.94 | 0.25–0.55 | 0 | Y | Duplicate a preset, create a second Game through the dialog. |
| dash_p1:490 | 2.87 | 0.10–0.25 | 0 | N | Preview stub plus send. This is the scenario. |
| options:110 | 2.82 | 0.30–1.10 | 0 | Y | One "look" turn. |
| autoplay:90 | 2.79 | 0.20–0.40 | 0 | Y | Games tab check, one turn. |
| dash_p2:542 | 2.70 | 0.15–0.40 | 0 | Y | Second Connection through the Settings dialog. |
| llm_messages:43 | 2.67 | 0.30–1.10 | 0 | Y | One turn, to get an LLM message. |
| dash_p1:85 | 2.64 | 0.10–0.25 | 0 | N | Preview stub plus send. This is the scenario. |
| dash_p2:113 | 2.48 | 0.12–0.30 | 0 | Y | One `/options`. |
| dash_p2:450 | 2.35 | 0.10–0.30 | 0 | N | Stubbed 500 on a World delete raises the notice (page state). |
| dash_p2:824 | 2.27 | 0.45–1.00 | 0 | Y | `/options` in two Games, two switches. |
| dash_p2:868 | 2.13 | 0.45–1.00 | 0 | Y | The same. |
| dash_p2:1143 | 2.07 | 0.25–0.60 | 0 | P | Second Game plus switch (file). Preview open (page). |
| story_log:138 | 1.90 | 0.40–1.10 | 0 | Y | One turn, default poll. |
| story_log:484 | 1.84 | 0.40–1.10 | 0 | Y | The same. |
| dash_p1:187 | 1.72 | 0.40–1.10 | 0 | Y | One turn with a failing Quantifier. |
| games:481 | 1.70 | 0.70–1.10 | 0 | Y | 51 `POST /games` (HTTP seeding). The UI part is about 0; Enter on Next is the scenario. |
| story_log:278 | 1.59 | 0.40–1.10 | 0 | Y | One turn, default poll. |
| screen:994 | 1.58 | 0.12–0.30 | 0 | Y | One `/options`. |
| swipes:4 | 1.52 | 0.60–1.15 | 0 | Y | Turn, Retry (second swipe), `/options`. |
| rewrite:689 | 1.50 | 0.15–0.40 | 0 | Y | Panel, one Draft. |
| screen:684 | 1.44 | 0.15–0.35 | 0 | N | Open Games dialog with five typed fields. The open dialog is the state. |
| story_log:623 | 1.43 | 0.40–1.10 | 0 | Y | One turn. |
| screen:605 | 1.40 | 0.25–0.60 | 0 | P | Two turns for cases 2–3. Case 1 holds a Job. |
| dash_p2:224 | 1.39 | 0.20–0.40 | 0 | P | `/options` (file). Injected Retrigger button and stubs (page). |
| screen:276 | 1.39 | 0.08–0.20 | 0 | N | Open edit and type. The posts that follow are the scenario. |
| rewrite:543 | 1.37 | 0.30–0.70 | 0 | Y | One turn, panel, one Draft. |
| rewrite:653 | 1.35 | 0.30–0.70 | 0 | Y | One turn, panel, one Draft. |
| dash_p1:739 | 1.25 | 0.25–0.50 | 0 | N | Settings dialog, fill, Test click raises the error. |
| dash_p1:653 | 1.24 | 0.00–0.10 | 0 | N | The dialog open is the scenario. |
| room:42 | 1.23 | 0.03–0.10 | 0 | N | Open the Rewrite panel (page state). |
| dash_p1:255 | 1.22 | 0.12–0.30 | 0 | Y | One `/options`. |
| rewrite:619 | 1.21 | 0.15–0.40 | 0 | Y | Panel, one Draft. |
| dash_p2:626 | 1.19 | 0.12–0.30 | 0 | Y | One `/options`. |
| options:64 | 1.19 | 0.10–0.30 | 0 | Y | One `/options`. The held "look" Job is the scenario. |

The 40 tests add up to 91.5 s. Fixed phases are 15.8 s and delays are 11.5 s. Setup is 10.4–25.3 s, of which 9.1–22.2 s is preparable.

Of the 38 tests not in the table, I judged setup as 0.0–0.45 s each for the page-state tests (open dialog, stub preview, held Job: class N), and 0.1–1.0 s for the turn, `/options` and Draft tests (class Y or P). For these 38 I did not read every line of the body.

## Totals for the 78 tests (123.7 test-seconds)

| part | seconds | status |
|---|---|---|
| Fixed phases | 28.9 | known |
| Mock delays | 11.5 (rewrite:117 7.5, rewrite:501 2.0, dash_p1:22 2.0) | known |
| Body without delays | about 83.3 | known |
| Setup inside the body | 14.7–36.1 | inferred |
| Setup that a prepared state could remove | 11.6–28.3, middle about 20 | inferred |

By preparability:

| prep | tests | total s | setup low–high |
|---|---|---|---|
| Y | 41 | 79.9 | 11.1–27.1 |
| P | 6 | 7.8 | 1.1–2.6 |
| N | 31 | 36.0 | 2.5–6.5 |

- The "yes" mark is wider than the real setup. In about 31 of the 78 tests the "UI setup" is the scenario's own first step: a stub preview, an open dialog, a held Job, or a stubbed error that raises the notice. That setup cannot be prepared and is small.
- The real setup is played turns, `/options` calls and rewrite Drafts. By file, the setup estimate is largest in `rewrite` (13 tests, 2.6–6.0 s), `dashboard_part2` (12 tests, 2.7–6.3 s), `story_log` (8 tests, 2.5–6.4 s), `dashboard_part1` (16 tests, 1.7–4.5 s) and `screen` (8 tests, 1.4–3.4 s).
- Against all 292.3 test-seconds, the removable part is 4–10 %.

## Prepared states that serve the most tests

Savings are in test-seconds (inferred). The states overlap, so the savings do not add up. Several can be chained, for example state 1 plus state 2.

1. **One played turn** (the opening, the input and one narration: three entries). Serves story_log:138, 278, 370, 439, 484, 528, 623 and 914 (case 4), options:110, llm_messages:43, autoplay:90, screen:355, and the turn part of rewrite:443, 501, 543 and 653. 16 tests, about 3.7–10 s. Narration text must match, because some tests assert it ("First narration.", "Retry text.").
2. **A rewrite chat with one or two Drafts on the last Message.** Serves rewrite:91, 117, 284, 376, 619 and 689, and adds to state 1 for rewrite:443, 501, 543 and 653. 10 tests, about 1.6–4 s. The open panel stays in the page.
3. **A Game whose dock holds 2 options, and a 3-option variant.** Serves dash_p2:113, 224 and 626, dash_p1:255, screen:994 and 392, and options:16, 38, 64 and 90. 10 tests, about 1.3–3 s. A test that asserts an empty dock needs a different state.
4. **Two Games, each with a dock, one active.** Serves dash_p2:824, 868, 1182 and 1143. About 1.6–3.7 s. A second Game with no dock would also serve about 5 "no" tests in `games.spec.ts` that seed it by POST (not measured).
5. **50 saved Games plus one active Game.** Serves games:337, 394, 426 and 481 (only :481 is "yes"). The four tests together would save about 2.8–4.4 s of POST loops. One state for four tests.
6. (Sixth, smaller.) **A failed Quantifier call record.** Serves dash_p1:187 and 304, settings:129 and dash_p2:1361, about 1–2.9 s.

## Confidence

**Known:** the test bodies; the per-test seconds and fixed phases; what the schema can and cannot hold; that all delay waits of the 78 tests sit in three tests; that the "UI setup: yes" mark includes scenario steps.

**Inferred:** the cost per operation (calibrated on a few "no" tests with a known body time, from medians of 3 runs taken while two workers ran); the setup split of every test; the preparable class. My confidence that the true removable part lies in 11.6–28.3 s is about 70 %.

**Guessed:** the setup split of the 38 shorter tests, which I judged from the top of the body or the title.

**What would change the estimate:**
- **Turns under the default 1 s poll.** The largest uncertainty. About 12 tests have 0.3–1.1 s each, which is about 7 s of the range. A timestamp per step (for example `performance.now()` around each step) would settle it.
- **A prepared file can go stale.** If the state must be rebuilt per run, or tests must change their scripts to match it, the saving shrinks.
- **Folding (ticket 22).** Folding tests that share a setup removes the same seconds, so the two savings overlap.
- **POST seeding in the 141 "no" tests.** Not counted here. `createSecondGame` and the 51 `POST /games` calls probably add 3–6 more test-seconds that a prepared data folder would also remove. Not measured.
- **Tests that assert the text or count of a seeded state** (for example three entries, two options) fix what a prepared state must contain.

Ideal fix: the same as the proposal, a seed made once by the real engine and copied per test. The win is small enough that states 1 and 5 come first, and the rest can wait for the folding in ticket 22.
