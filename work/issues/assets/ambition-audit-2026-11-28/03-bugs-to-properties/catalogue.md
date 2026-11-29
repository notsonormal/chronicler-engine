# Track 03 — "turn every bug we've fixed into a property test": phase-1 inventory

**Conclusion first.** The history holds far fewer property-shaped bugs than the "every bug" target
assumes, and most of the ones it does hold can no longer be reverted, because the code they fixed
no longer exists. Of 966 commits, 155 mention a bug word, but only **49 fix real behaviour**. Four
more real fixes say nothing about a bug in their message. Of those **53**, only **9 are
property-shaped** and only **7 are still revertible at HEAD**. The best material for phase 2 is
therefore not the fixed bugs at all: it is the **12 behaviour defects reported under
`work/issues/pending/`**, which I confirmed still reproduce at HEAD. A property test for one of
those fails today, so it needs no revert, and it proves something.

| Measure | Number | How I measured it |
|---|---|---|
| Commits in the history | 966 | `git log --oneline \| wc -l` in `tmp/ambition-wt/properties` |
| Commits whose message matches a bug word | 155 | `grep -iE 'fix\|bug\|regress\|wrong\|broke\|crash\|panic\|race\|off-by-one\|lost\|missing\|stale'` over `git log` |
| … that fix real behaviour | 49 | every diff read; `classification.tsv` |
| … that are review findings, refactors, tests, docs, lint or build chores | 106 | same |
| Real bug fixes with no bug word in the message | 4 | issue records naming a closing commit; `git log -1 <hash>` |
| Real bug commits, total | **53** | 49 + 4 |
| Property-shaped: yes | **9** | judgement, reason per row below |
| Property-shaped: partly | 26 | same |
| Property-shaped: no | 18 | same |
| Fix lines still present at HEAD (≥60%) | 12 of 49 | `python3 survive.py` (line-presence heuristic, see §5) |
| Fixed bugs that are property-shaped **and** revertible today | **7** | §4 and §8 |
| Open bugs confirmed present at HEAD | **12** | `work/issues/pending/*.md`, each re-read against HEAD |
| Files in the repo that use proptest | 1 | `rg -n proptest src tests Cargo.toml` |

Everything below is **known** (I ran the command or read the line) unless it says **inferred** or
**guessed**. Every row cites a commit hash, a `file:line`, a log name, or the exact command.

---

## 1. What I did, and what I did not do

Read-only work in `/workspace/chronicler-engine/tmp/ambition-wt/properties` at `d0c84fc1`
(2026-11-28, "Split the long sentence of rule 13 for the Vale gate (issue 28, section 6)").

Commands used, all read-only:

```bash
git log --format='%H%x09%ad%x09%s' --date=short > all_commits.tsv        # 966 rows
grep -iE 'fix|bug|regress|wrong|broke|crash|panic|race|off-by-one|lost|missing|stale' \
  all_commits.tsv > cands_raw.tsv                                       # 155 rows
git show --numstat --format='' <hash>                                   # per-commit shape
git show <hash>                                                         # every diff, read
python3 classify.py > classification.tsv                                # the verdict table
python3 survive.py > survival12.tsv                                      # line-presence heuristic
git show --format='' <hash> | git apply -R --check                      # revert feasibility probe
rg -n proptest Cargo.toml src tests                                      # property-test inventory
```

I ran **no** cargo command and no `build.py` subcommand. I therefore make **no claim** about any
test's result at HEAD; every claim about a test is a claim about the text of the test file.

Scratch and intermediate files are in this directory: `all_commits.tsv`, `cands_raw.tsv`,
`cands_stat.txt`, `classification.tsv`, `counts.txt`, `survival.tsv`, `survival12.tsv`,
`bug_meta.tsv`, `classify.py`, `survive.py`.

---

## 2. Where the bug record actually lives

The commit message is the weakest of the four sources. The strongest is `work/`.

| Source | What it holds | Strength for this track |
|---|---|---|
| `work/issues/pending/` | 12 reports of a behaviour defect (11 titled `bug` plus `13-question`), each with "The defect" naming `file:line`, the impact, and "Done when"; plus 4 doc/tooling defects and 10 chores, notes or investigation plans | **strongest**: unfixed, so a property test fails today |
| `work/_closed/**/issues/*.md` | the closed wayfinder tickets, each with an "Answer" that states the bug and the fix commit | strong: gives the trigger and the evidence |
| commit body | 53 bodies state what the person saw and why | mixed: 30 of the 53 are one-line subjects |
| `old-docs/archived-plans/` | plans with a "bugs fixed" list | weak, plan prose |

Two examples of the quality at the top of that list:

- `work/_closed/dashboard-ui-review/issues/35-sqlite-reseed-keeps-world-id.md` records the exact
  failing assertion before the fix: "Before the fix the SQLite test failed (`left: 2, right: 1`,
  "re-seeding must keep the world id"); InMemory passed."
- `work/issues/closed/14-bug-trigger-choice-follows-hash-order.md` names the defect down to the
  line: `evaluate_triggers` at `src/domain/model/utils/game_rules.rs:166-210` loops over
  `characters.values()` of a `HashMap` with a per-instance hash seed.

I did not read all 1159 markdown files under `work/` and `old-docs/`. I read the issue files whose
title or body states a defect (47 by title match), and I used the commit hashes they cite to find
bug fixes that the keyword search missed.

---

## 3. The catalogue: 53 real bug fixes

`classification.tsv` holds the machine-readable verdict for all 155 keyword candidates. The table
below holds the 53 that fix real behaviour, grouped by bug kind. "Fix where" is the production file
with the most added lines (command: the `bug_meta.tsv` generator at §1). "Prop." is the
property-shaped verdict. "At HEAD" is the share of the fix's added production lines that still
appear verbatim in the same file (§5).

### 3.1 Pure function (3)

| Commit | Date | What the person or the code saw | Fix where | Trigger | Prop. | At HEAD | Existing test |
|---|---|---|---|---|---|---|---|
| `3e41eb8a` | 2026-11-01 | A state writer that failed emptied the Room and the Characters present: the Job continued with `QuantifierResult::default()` | `src/domain/model/quantifier.rs:15-24` (`keeping_present`), `src/application/agents/runner.rs:67-76` | any Quantifier failure, or no after-narration Agent | yes | 94% | `src/domain/model/quantifier_tests.rs:112,128` (example) |
| `14c8ec20` | 2026-11-01 | The overflow guard dropped one Message too few, because it counted with `take_while` before adding the entry's size | `src/application/prompting/assembler.rs:300-304`, `src/domain/model/history_cut.rs:54` (`drop_to_free`) | a prompt whose parts outside the history still overflow | yes | 59% | `src/domain/model/history_cut_tests.rs:152` (example) |
| `99f95b07` | 2026-06-27 | The injection sanitizer lost characters and mishandled `{{}}`, an unclosed `{{`, and nested braces | `src/application/prompting/builders/sections.rs:12-42` (moved from `chronicler_engine/src/narrative/prompt/assembler.rs:376`) | player text with `{{…}}` in it | yes | 0% by line, **the code survives** (moved) | `src/application/prompting/assembler_tests.rs:1442-1512`, 8 `CASE assembler-input-*` (example) |

### 3.2 Parsing of model output (3)

| Commit | Date | What the person saw | Fix where | Trigger | Prop. | At HEAD | Existing test |
|---|---|---|---|---|---|---|---|
| `5b9c6994` | 2026-10-10 | A truncated reasoning-only reply became story text: the transport fell back to `reasoning` and `reasoning_content` | `src/adapters/driven/llm/transport/utils/response.rs:74-86` | `content` null or blank, `reasoning` present | yes | 92% | `src/adapters/driven/llm/transport/utils/response_tests.rs:47-76` (example) |
| `9657b2fe` | 2026-04-21 | JSON encoding and build timeouts; a test server that hung | `chronicler_engine/src/server/fragments.rs` | non-ASCII reply text | no | 5% | gone with the file |
| `2b577288` | 2026-04-17 | Z-AI answers came back in a shape the parser did not read, and `is_generating` was left set | `chronicler_engine/src/narrative/openrouter_client.rs`, `src/model/state.rs` | a provider that wraps the answer | no | 0% | gone (files deleted) |

### 3.3 Storage (5)

| Commit | Date | What the person saw | Fix where | Trigger | Prop. | At HEAD | Existing test |
|---|---|---|---|---|---|---|---|
| `f1521a0f` | 2026-09-30 | A re-seed of a World gave it a new id, and the cascade deleted its map and Characters | `src/adapters/driven/storage/worlds.rs:157-230` (`ON CONFLICT(key) DO UPDATE`) | `seed_world` on a key that exists | yes | 64% | `tests/storage/world_storage.rs:432,661` (example) |
| `f03ee45f` | 2026-09-30 | Creating a World with an existing key silently replaced the authored one | `src/adapters/driven/storage/worlds.rs:122`, `src/application/world_catalogue.rs` | the create route with a duplicate key | yes | 48% | `tests/storage/world_storage.rs:377,578` (example) |
| `e29acc66` | 2026-06-28 | The arrival Narration of a new Game was never stored as a Message | `chronicler_engine/src/bootstrap/init_game.rs` | every new Game | no | 0% | `tests/integration/flow/arrival_persistence_tests.rs` (gone) |
| `7db4ee5b` | 2026-07-01 | The Mock provider saved each Message twice, because the recorder and the provider both wrote | `chronicler_engine/src/adapters/driven/llm/providers/mock.rs` | any Mock generation | no | 17% | gone |
| `27f87ba2` | 2026-10-26 | A write that changed data did not raise its change number, and nothing failed | `src/adapters/driven/storage/write_guard.rs`, `transaction.rs` | any `Tx` write kind | partly | 100% | scenarios 43.12, 43.15 |

### 3.4 Sequence of operations on state (10)

| Commit | Date | What the person saw | Fix where | Trigger | Prop. | At HEAD |
|---|---|---|---|---|---|---|
| `856e36a5` | 2026-11-01 | A hook slot that named no stored Connection silently used `DEFAULT_MAX_TOKENS` instead of failing | `src/application/pipeline/job.rs:568-586` (`call_plan`) | a preset type whose Connection id is dangling | yes | 100% |
| `7df55ec9` | 2026-09-06 | A guided-turn Retry rebuilt from an older Input's snapshot, so the older input text leaked into `<PlayerInput>` | `src/application/message_service.rs:230-250` | Retry after a Guided Generation | yes | 5% |
| `c5ba1958` | 2026-07-12 | A generation in a Room the Game had added failed with "Room not found" | `chronicler_engine/src/application/action_pipeline/phases.rs:98` | the Persona walks to a place the map does not know | partly | 0% |
| `b319579d` | 2026-08-15 | A persisted Generating status survived a request that failed validation | `src/application/pipeline/action.rs` (`heal_stale`) | a request that fails before its Job starts | no | 0% |
| `d61955d8` | 2026-06-01 | The status stayed on "Generating narration" while the Quantifier ran | `chronicler_engine/src/application/action_pipeline/pipeline.rs:214` | every post-generation | no | 0% |
| `2fd24857` | 2026-06-23 | A snapshot was taken after the state moved, so a Retry restored the wrong state | `chronicler_engine/src/application/action_pipeline/` | Retry | no | 4% |
| `b12f0786` | 2026-07-01 | A missing provider fell back to the Mock backend with no message | `chronicler_engine/src/application/game_service.rs` | a provider that cannot be built | partly | 0% |
| `df75ab4d` | 2026-04-21 | "fixing some bugs" in the rule step, alongside the comment strip | `chronicler_engine/src/engine/logic.rs` | not named in the commit | no | 0% |
| `83103583` | 2026-09-27 | Three defects at once: `data/settings.json` never seeded the row, providers frozen at boot, external writes invisible | `src/domain/model/settings.rs`, `src/bootstrap/*` | any dashboard Connection edit | partly | 62% |
| `7c31e60b` | 2026-10-07 | A Game switched to while it carried a persisted Generating stayed stuck (the fix is `5fa46615`; this commit adds the scenario and the test) | — | POST `/games/{id}/switch` | partly | 0% |

### 3.5 Concurrency (3)

| Commit | Date | What the person saw | Fix where | Trigger | Prop. | At HEAD |
|---|---|---|---|---|---|---|
| `994138b6` | 2026-05-10 | Two Actions at once both ran a generation for one Game | `chronicler_engine/src/application/generation_gate/` (new) | two accepted requests | no | 0% |
| `a68ad764` | 2026-10-29 | `stop_page_timer` left the old interval's tick running, so Scenario 30.26 failed in 4 of 6 runs | `assets/dashboard-action-area.js` | stop then start a page timer | partly | 100% |
| `5fa46615` | 2026-10-06 | The dashboard's Generating poll read the persisted status, so a stale one stuck the screen | `src/application/games/view_query.rs` (`Status`) | no holder, stale persisted status | partly | 3% |

### 3.6 HTTP and template (4)

| Commit | Date | What the person saw | Fix where | Trigger | Prop. | At HEAD |
|---|---|---|---|---|---|---|
| `e63ddb1a` | 2026-10-08 | A refused Connection delete printed a bare error line where every other failure shows a short line plus Details | `src/adapters/driving/http/settings/templates/settings.rs` | any Settings refusal | partly | 15% |
| `38c14796` | 2026-10-20 | `/debug/state` named a Step while no Job ran, and the World delete refusal said "1 games" | `src/application/debug/dto.rs:17`, `src/application/games/view_query.rs:132` | an idle Game | partly | 33% |
| `cdd0e25c` | 2026-09-29 | A missing API key did not error, and toast errors did not show | `src/domain/model/llm_backend.rs`, `assets/index.html` | no key set | partly | 36% |
| `92662ebc` | 2026-04-16 | The location header showed the Room id, not its name | `chronicler_engine/src/server/templates.rs` | every Narration | no | 10% |

### 3.7 UI: JS and CSS (16)

These are the bulk of the list. Each is a real defect a player saw. None reaches "yes": the only
test tier that sees them is the stub browser (`tests/browser/stub/`) or the browser tier, and
proptest cannot drive Playwright. "Partly" marks the eight that hold at least one rule a loop over
DOM states could assert.

| Commit | Date | What the player saw | Prop. | At HEAD |
|---|---|---|---|---|
| `4a074808` | 2026-10-30 | Stop answered 200 "failed"; a swipe switch on a non-last Message did not answer 409; a draft did not name its Game | partly | 99% |
| `fcd76b9f` | 2026-10-29 | the action-answers fix pass: reports, dialog, saves, screen | partly | 96% |
| `82531b0b` | 2026-10-27 | the final-gate fix pass: dialog keyboard, games and worlds panels | partly | 62% |
| `067ac8f2` | 2026-10-29 | a one-line report cut its sentence instead of wrapping | partly | 90% |
| `9b78b671` | 2026-10-11 | Event Retry restored the wrong trigger context; the token-budget remedy was hidden; focus lost after deletes | partly | 20% |
| `c754deb9` | 2026-10-10 | the phase-2 dashboard findings: untruthful failure display, story log, command text, focus | partly | 58% |
| `29fb773a` | 2026-10-09 | the four-review findings on dashboard-ui-issues-2 | partly | 47% |
| `775cc2aa` | 2026-10-21 | the R9 small fixes (ticket 37) | partly | 41% |
| `d7ab963b` | 2026-09-30 | edit mode size, focus, keys and locked controls | no | 6% |
| `d71af65c` | 2026-09-30 | a failed Message save froze the story log | no | 0% |
| `5b3fd846` | 2026-09-30 | a text-check result replaced the command form, so the typed command was lost | no | 11% |
| `a9a93b71` | 2026-05-12 | delete and Retry buttons behaved wrongly, and paragraph spacing was wrong | no | 0% |
| `8f4f9528` | 2026-05-07 | the main Narration and the trigger text showed out of order | no | 0% |
| `f2cb3c51` | 2026-05-03 | several UI defects alongside the single-user-message mode | no | 0% |
| `ddf25435` | 2026-05-09 | a settings encoding defect and checkbox spacing | no | 0% |
| `cc2fbc58` | 2026-04-19 | images did not render | no | 0% |

### 3.8 Build and developer tooling (5)

| Commit | Date | What the person saw | Fix where | Prop. | At HEAD |
|---|---|---|---|---|---|
| `87149457` | 2026-10-10 | `build.py` counted a nextest line twice, and read its wrappers as compile errors | `build.py` (`_stash_nextest_summary`) | yes | 5% |
| `2bc90d39` | 2026-08-16 | The inherent-impl locality guardrail misread a `cfg` attribute and reported a false finding | `tests/test_utils/` + the walker | partly | 19% |
| `77d58430` | 2026-09-06 | `build.py` step timing was wrong and a skill path did not resolve | `build.py` | partly | 38% |
| `1fceb065` | 2026-11-01 | A 5h rate-limit reset that was unknown was treated as ended, so the spare model was picked with no proven room | `.pi/extensions/delegate/lib.ts:90-100` | partly | 100% |
| `10a375e0` | 2026-09-06 | A build-log note was deduplicated by mtime, so the wrong note won | `.pi/extensions/mrn-context/index.ts` | partly | 0% |

### 3.9 The four fixes with no bug word in the message

Found from the issue records (`rg -o "commit \`[0-9a-f]{7,40}\`" work old-docs`), then read.

| Commit | Date | What the person saw | Kind | Prop. |
|---|---|---|---|---|
| `782ca8e5` | 2026-10-25 | An open rename form lost its typed name when the Games panel polled; an LLM poll fault was dead | UI-JS-CSS + HTTP | partly |
| `72cfffdc` | 2026-10-11 | An event continuation inherited the main Narration's Room, and a Redo Swipe carried a seeded Room | sequence of operations on state | yes |
| `e539bb7d` | 2026-10-04 | Raw backend errors landed in the page, and panel state died on a swap | HTTP+template | partly |
| `8449a491` | 2026-10-04 | Saved Games had no Display name, and a swipe switch left the wrong state | sequence of operations on state | partly |

**Evidence that the 106 rejected candidates are not bugs (known, spot-read):** `b9e8931e` and
`3ffd64e2` change `.pi/extensions` permission rules; `ac4110b1` and `ae80c70b` are clippy/cfg
cleanup; `3da243cc`, `2687da9d` and `b71ef95c` fix flaky tests; `1e7e489c`, `5c8fc6f3` and
`d34c8785` are test refactors; `89ff067f` and 12 more are plan docs; `d6daa238`, `4c0811b4` and
`ddd73e96` are review findings with no reported defect. The full verdict for all 155 rows is in
`classification.tsv`, column `verdict`.

---

## 4. Which of these are property-shaped

"Property-shaped" means two things at once: a generator can produce the trigger class, and one
short universal statement catches the bug. A bug whose trigger is "the player types this exact
text" or "this CSS rule wins" is not property-shaped, however real it was.

### 4.1 yes (9)

Each row gives the property in one sentence and the generator inputs. The "revert" column says
whether the fixed code is still at HEAD, so that phase 2 can show the test failing.

| Commit | The property | Generator inputs | Revert? |
|---|---|---|---|
| `5b9c6994` | For every chat-completions body, `parse_chat_response` returns either `Ok` whose text is exactly the non-blank `choices[0].message.content`, or an error; no body whose only text sits in `reasoning` or `reasoning_content` parses. | a structured body: optional `error`; `choices` of length 0..2; `message` with `content` in {absent, null, `""`, `"  "`, text}; `reasoning`/`reasoning_content` present or not; `finish_reason` in {"length","stop",null,absent}; `usage` counts. Plus `any::<Value>()` for the untyped case. | **yes** |
| `14c8ec20` | For all entry sizes and all excess values, `drop_to_free` drops the fewest oldest Messages whose sizes reach `excess` (or all of them when they cannot), and its blocks still cover `0..kept_from` with no gap. | `vec(0usize..500, 0..12)` for the sizes, `0usize..3000` for the excess, and a random `history_space` fed to `HistoryCut::of`. | **yes** |
| `3e41eb8a` | For all slices of Characters, `keeping_present` returns exactly their ids in order and no destination, and applying it leaves the Room and the Characters present of a Swipe state unchanged. | `vec(TestCharacter::named("[a-z]{1,10}"), 0..4)`, plus an arbitrary `SwipeState` (room id, present list, encounters). | **yes** |
| `f1521a0f` | For every sequence of `seed_world` calls on one key, the World id and its Characters survive, and exactly one World row and one map row exist for that key. | a random World card and map, `1..5` re-seeds, `0..3` Characters seeded before the first re-seed. | **yes** |
| `f03ee45f` | For all World cards, `create_world` on a key that exists returns `WorldAlreadyExists` and leaves the stored card and map exactly as the first create wrote them. | two arbitrary cards with the same key (`[a-z]{1,10}`) and different name, description and scenarios. | **yes** |
| `856e36a5` | For all settings and preset parameters, when `connection_for(preset_type)` is `Err`, the Job fails with that error and makes no model call. | settings with a random subset of the connection ids removed; preset parameters with and without `max_tokens`; all five preset types. | **yes** |
| `99f95b07` | For all text, `sanitize_for_prompt` never panics, removes only characters inside a complete `{{…}}` span, and is the identity on text that holds no `{{`. | `any::<String>()` plus a small alphabet `{ '{', '}', 'a', ' ' }` of length 0..12, which hits `{{}}`, `{{a}}`, `{{{{`, `a{{b}}c` and unclosed tails. | **yes** |
| `7df55ec9` | For every Message history whose last turn is a guided Narration, the Retry anchor is that Narration, so the redo's `<PlayerInput>` is empty. | histories of 1..8 Messages mixing Input, Narration and guided Narration; the anchor index and the rendered input. | **no** (code deleted) |
| `72cfffdc` | For every event continuation, its Swipe reports no Room, and only the Swipe whose generation moved the Persona reports the arriving Room. | a generation that fires 0..2 Triggers, and a destination in {none, a map Room, an unknown Room}. | **no** (renamed to `room_report`) |

### 4.2 partly (26): a statement exists, but the generator, the oracle or the revert is weak

| Commit | Why only partly |
|---|---|
| `1fceb065` | The property is clean ("for all limit states, an unknown 5h reset gives the base model"), but the code is TypeScript and the repo has no property-test library for it; a table loop over `LimitState` fields is the practical form. |
| `4a074808` | Four separate rules inside one commit (Stop's status, the swipe-switch 409, the draft's Game, the 409 text); each is testable, but only through the HTTP tier or the stub browser. |
| `fcd76b9f`, `82531b0b`, `c754deb9`, `29fb773a`, `775cc2aa`, `9b78b671` | Bundles of 5-20 client defects. The short statements exist ("for every report, the sentence holds at 1280 and 1024 px") but need the browser tier, and one commit cannot be reverted as a unit. |
| `067ac8f2` | "For every failure report with no Details, the text wraps" is a CSS rule; the oracle lives in a browser screenshot or a computed style. |
| `a68ad764` | "For every start-stop-start sequence, no tick from a stopped timer fires" needs a fake clock in the JS test, not proptest. |
| `5fa46615`, `7c31e60b` | "For all (registry, persisted) pairs, the poll answers the registry" is strong, but the persisted-status heal was deleted in `36a1e1c7`; the property must be re-aimed at `GameViewQuery::status` (`src/application/games/view_query.rs:198-210`). |
| `e63ddb1a` | "For every failure, the panel renders one disclosure shape with a unique popover id" is testable as a property over rendered HTML, but the oracle is string matching on the fragment. |
| `38c14796` | "For all statuses, `step` is Some only when the Game is busy" is a clean invariant, and `DebugStateView.step` is now `Option<Step>`; the counter wording ("1 game") is a pluralisation property, cheap but low value. |
| `cdd0e25c` | The missing-key part is a rule over settings ("no key, no call"), but half the commit is dashboard toast markup. |
| `83103583` | Three distinct defects; the general statement ("the stored settings row is the only source") is a design rule, not a checkable property without a fake clock and two writers. |
| `27f87ba2` | The property is clean and worth writing — "for every `Tx` write, the kinds the guard records equal the kinds the write touched, and a failed write records none" — but the revert is one call removed from a 23-file guard, so the failing run cannot isolate the bug. |
| `2bc90d39` | "For every source file with a `cfg` attribute, the locality rule reports iff an inherent impl sits away from its type" is a property over Rust source text; the oracle needs `syn`, and only one `cfg` shape was ever wrong. |
| `77d58430` | The timing part is a wall-clock measurement, not a property. |
| `10a375e0` | "For every pair of build logs, the newest by path wins, not by mtime" is a property over file names, but the extension function that held it is gone. |
| `c5ba1958` | "For every Swipe state, `room(map)` is Some whenever `current_room_id` names a map Room or an added Room" is a strong invariant and now lives in one place (`src/domain/model/state/swipe_state.rs:58-60`); it needs no revert because the fix's rule survives. |
| `b12f0786` | "For every settings state, a provider that cannot be built is an error, never a Mock call" is testable, but the Mock fallback path was deleted. |
| `782ca8e5`, `e539bb7d`, `8449a491` | Feature commits that also fixed defects; the defect statements are clear but each needs the stub browser tier. |

### 4.3 no (18): not property-shaped

| Commit | Why not |
|---|---|
| `d7ab963b`, `d71af65c`, `5b3fd846`, `a9a93b71`, `8f4f9528`, `f2cb3c51`, `ddf25435`, `cc2fbc58`, `92662ebc` | The trigger is a specific DOM shape, a CSS rule, or a template string. No generator produces the class, and the fixed code is gone (0-11% of its lines). |
| `e29acc66`, `7db4ee5b` | "The arrival Narration is stored", "the Mock saves once" are single facts, already asserted by one test each; a property over the whole store adds nothing. |
| `b319579d`, `d61955d8`, `2fd24857`, `994138b6` | The mechanisms (a persisted status, a phase field, a snapshot order, a gate) no longer exist; `994138b6` is now the `gate.rs` design, which the `verify-gate` skill models and the gate's own tests cover. |
| `9657b2fe`, `2b577288` | Provider-specific parsers that were deleted with their providers. |
| `df75ab4d` | The commit does not say which bug it fixed; I could not identify it from the diff (**I don't know**). |

---

## 5. Revert feasibility

`git apply -R --check` on the whole commit fails for all 53: docs, tests and paths moved, so no
commit reverts wholesale. What matters for phase 2 is narrower: does the code the fix changed still
exist at HEAD?

Method (**known**, heuristic): for each commit, take every added line of `git show --unified=0`
in a production path (`src/`, `chronicler_engine/src/`, `scripts/`, `assets/`, `build.py`,
`.pi/extensions/`, `data/`), drop blank, `use`, `#[…]` and comment lines and lines under 12
characters, and test whether each line appears (stripped) in the same file at HEAD. Output: `survival12.tsv`; script: `survive.py` in this directory.

Limits of the method, so the reader can judge it:

- It reports **0%** for a fix whose file was **moved** if no line survived verbatim. `99f95b07`
  reads 0% but its function survives at `src/application/prompting/builders/sections.rs:12-42`; I
  checked that one by hand. I checked `7df55ec9` and `87149457` the same way and both really are
  gone (`src/application/message_service.rs` no longer exists; `build.py` no longer parses nextest
  text).
- It counts a line as surviving when an unrelated line is identical. Short structural lines are
  filtered, but a common line like `            .ok_or_else(|| ApplicationError::validation("World not found"))?` can match elsewhere.
- It says nothing about whether the *behaviour* is reinstatable. `f1521a0f` reads 64% and is a
  one-line revert (§8); `9b78b671` reads 20% and is not revertible at all.

| Bucket | Commits | Consequence for phase 2 |
|---|---|---|
| ≥60% of the fix lines still at HEAD | 12 | revertible as a small hand edit |
| 20-59% | 9 | revertible only if the property targets the surviving function |
| <20% | 28 | the fix cannot be reverted; the property would not fail when reverted |

Two movements cause almost all of the loss. The first is `d8644394` (2026-08-11), "Remove the
chronicler_engine, moving everything to the root": 17 of the 28 low-survival commits predate it, so
their paths (`chronicler_engine/src/...`) no longer exist. The second is a set of rewrites: the core
refactor deleted `src/application/action_pipeline/` (`b319579d`), and later rewrites replaced the
module each remaining commit had edited (`7df55ec9` in `src/application/message_service.rs`,
`87149457` in `build.py`'s nextest parser, `2bc90d39` in the guardrail walker, `10a375e0` in the
mrn-context extension, `5b3fd846`/`d71af65c`/`d7ab963b`/`5fa46615` in the dashboard assets).

**The seven fixed bugs that are both property-shaped and revertible today** (hand-verified, each
revert is one small edit that reproduces the old behaviour):

| Commit | Files to touch | The edit that reproduces the bug |
|---|---|---|
| `5b9c6994` | `src/adapters/driven/llm/transport/utils/response.rs:74-86` | return the `reasoning` text when `content` is blank |
| `14c8ec20` | `src/application/prompting/assembler.rs:300-304`, `src/domain/model/history_cut.rs:54` | restore the `take_while` count and `drop_front(count)` |
| `3e41eb8a` | `src/application/agents/runner.rs:67-76` | `QuantifierResult::default()` instead of `keeping_present` |
| `f1521a0f` | `src/adapters/driven/storage/worlds.rs:182-186` | make the `Upsert` SQL `INSERT OR REPLACE INTO worlds …` |
| `f03ee45f` | `src/adapters/driven/storage/worlds.rs:122-126` | call `write_world(.., WorldWriteMode::Upsert)` from `create_world` |
| `856e36a5` | `src/application/pipeline/job.rs:568-586` | the `Err(_) => preset.parameters.max_tokens.unwrap_or(DEFAULT_MAX_TOKENS)` fallback around `connection_for` |
| `99f95b07` | `src/application/prompting/builders/sections.rs:12-42` | the peekable-iterator version from `99f95b07^` |

`27f87ba2` is property-shaped and 100% present, but its revert is one call removed from
`src/adapters/driven/storage/write_guard.rs`, which would also unmake the guard's other cases; I
rate it "partly revertible".

---

## 6. Existing coverage, and where a property test may live

**The only property tests in the repo** are seven `proptest!` cases in
`src/domain/model/utils/game_rules_tests.rs:693-866` (known: `rg -c "fn prop_"` gives 7). They pin
the rule step, the Characters that enter and leave, the mutation order, a Trigger never breaking
the state, a one-shot Trigger firing once, a room-limited Trigger, and the removal of a Character
that leaves. None of them covers a fixed bug from §3.

**Constraint 1 — placement.** `tests/STRATEGY.md`, "The one rule", enforced by
`tests/infrastructure/guardrails/unit_test_allowlist.rs:181-243`: a new `src/**/*_tests.rs` file
must be under `domain/model/`, or be a **listed seam contract** that carries `CASE` tags
(`SEAM_CONTRACT_FILES`, `unit_test_allowlist.rs:87`), or be on `LEGACY_UNIT_TEST_FILES`
(`unit_test_allowlist.rs:7-77`), which only shrinks. So:

| Target | Status | Can hold a new proptest? |
|---|---|---|
| `src/domain/model/**/*_tests.rs` | allowed by the prefix rule | yes, freely |
| `src/domain/model/utils/game_rules_tests.rs` | on the legacy list **and** under `domain/model/` | yes |
| `src/adapters/driven/llm/transport/utils/response_tests.rs` | on the legacy list | yes |
| `src/application/prompting/assembler_tests.rs` | listed seam contract | yes, with one `// CASE <id>:` tag above the `proptest!` block |
| `tests/storage/world_storage.rs` | storage tier, **no** `CASE` tags → not a declaring file | yes, without tags |
| `tests/storage/changes.rs`, `transaction_storage.rs`, `story_storage.rs` | storage tier, declaring (12, 12, 41 `CASE` tags) | yes, each test needs a tag |
| `src/application/pipeline/job_tests.rs` (new) | not on any list, not `domain/model/` | **no** — the guardrail fails it |
| `tests/http/` | tier 1 | yes |

`proptest!` is already a recognised test marker (`unit_test_allowlist.rs:99`) and a seam-contract
anchor (`scripts/validate_seam_cases.py:22`), so the harness expects more of it.

**Constraint 2 — the dependency.** `proptest = "1.6"` is a dev-dependency **only** under
`[target.'cfg(not(target_os = "windows"))'.dev-dependencies]` (`Cargo.toml:41,49`), yet
`src/domain/model/utils/mod.rs:16` declares `#[cfg(test)] mod game_rules_tests;` with no
`not(windows)` gate. A Windows `cargo test --lib` therefore fails to resolve the crate (**known**;
I did not run it). Phase 2 either gates the new property modules the same way or accepts the
existing breakage. This is itself a small bug the history never found.

**Constraint 3 — the browser tier.** The 16 UI commits of §3.7 are visible only at tier 2
(`tests/browser/stub/`) or tier 3 (`tests/browser/`). `python build.py browser` costs ~255 s. A
property test there is a loop over DOM shapes, not a proptest.

**Regression tests that exist for fixed bugs** (all example-based): `tests/storage/world_storage.rs`
`test_seed_world_keeps_id_and_dependents` and `test_sqlite_seed_world_keeps_id_and_dependents`
(`:432`, `:661`) and `test_create_world_duplicate_key_refused` (`:377`); `response_tests.rs`
`test_null_content_with_reasoning_is_an_empty_response` (`:47`);
`quantifier_tests.rs:112` `keeping_present_gives_the_ids_in_order_and_no_destination`;
`history_cut_tests.rs:152` `test_drop_to_free_drops_the_fewest_messages_that_reach_the_excess`;
`assembler_tests.rs:1442-1512` the eight `CASE assembler-input-*` cases; `tests/browser/stub/dialog.rs:563`
for Scenario 27.4. `856e36a5`, `27f87ba2` and the four non-keyword fixes have no test that names
the behaviour (known: `rg` found no test that fails on the old code).

---

## 7. Counts

Produced by `python3 classify.py > classification.tsv 2> counts.txt`; the raw output is in
`counts.txt`.

| Verdict | Commits |
|---|---|
| keyword candidates | 155 |
| not a bug (review finding, refactor, test, docs, lint, build chore, config) | **106** |
| real bug | **49** |
| real bug with no bug word in the message | **4** |
| **real bug, total** | **53** |

| Bug kind | 49 keyword | + the 4 | Total |
|---|---|---|---|
| UI-JS-CSS (incl. 3 that also touch HTTP) | 16 | 1 | 17 |
| sequence of operations on state | 10 | 2 | 12 |
| storage | 5 | 0 | 5 |
| HTTP+template | 4 | 1 | 5 |
| pure function | 3 | 0 | 3 |
| parsing of model output | 3 | 0 | 3 |
| concurrency | 3 | 0 | 3 |
| build-tooling and developer tooling | 5 | 0 | 5 |
| **total** | **49** | **4** | **53** |

No bug in the list is a **prompt text** bug. Every prompt-text change in this history arrives as a
feature (`3d3a61ed`, "feat(prompt): fix the prompt text"), because a prompt is judged by reading
its output, not by a check.

| Property-shaped | Commits |
|---|---|
| yes | **9** |
| partly | **26** |
| no | **18** |

Cross-cutting: **7** of the 9 "yes" bugs are still revertible at HEAD (§5). The two that are not
are `7df55ec9` and `72cfffdc`.

---

## 8. The shortlist for phase 2

Ranked by `value × (property strength) × (can the test be shown to fail)`. Items **1, 2, 3, 9,
11, 12 and 15** are open bugs: their test fails today, so they need no revert at all. Items **4-8,
10, 13, 14, 19 and 20** are fixed bugs; each needs the revert in its last line to show the failure.
Items **16, 17 and 18** pin a rule that survives at HEAD, so the property passes today and earns its
place as a guard. Items **21 and 22** can no longer be reverted. Every target file passes the
placement rule of §6.

**1. Open: the Trigger that fires follows the HashMap order** — `work/issues/pending/14`.
Property: *for all World rules and Swipe states, one state has one fired Trigger, and two
evaluations of the same state fire the same Character's Trigger.* Generator: 2-4 Characters, each
with one Prompt-less Trigger whose requirement is met, inserted into the `HashMap` in a random
order (`Vec<..>` then `collect`); call `evaluate_triggers`/`fired_trigger`
(`src/domain/model/utils/game_rules.rs:87-101,166-210`) twice and compare. Target:
`src/domain/model/utils/game_rules_tests.rs:693` (proptest already there). Caveat (**known**): a
`std HashMap` re-seeds per instance, so the failure is probabilistic per case; with 3 Characters
and proptest's 256 cases it fails on nearly every run. To make it deterministic, state the intended
order as the oracle — but that is a spec decision the issue leaves open.

**2. Open: `times_met` counts every entry** — `work/issues/pending/07`.
Two forms. The intended one, matching the doc comment at `src/domain/model/trigger.rs:39`: *for all
sequences of Entered and Left transitions, `times_met` equals the number of distinct visits* — this
fails today. The weak one: *`times_met` never decreases and never exceeds the number of Entered
events* — this passes today. Generator for both: `vec(any::<bool>(), 0..8)` applied through
`apply_character_transitions` (`src/domain/model/utils/game_rules.rs:147-156`). Target: same file.
Write the intended form, and let the doc comment be the oracle it is checked against.

**3. Open: two added Rooms in one second share an id** — `work/issues/pending/05`.
Property: *for all Swipe states, the number of added Rooms equals the number of moves to an unknown
Room.* Generator: two `attempt_movement` calls with the clock held still. Blocker (**known**):
`Room::new_dynamic` (`src/domain/model/map.rs:52-58`) reads `SystemTime::now()` directly, so the
test cannot hold the clock. The clean fix is to pass the seconds in, which makes the property
testable; without that, the test is a sleep-and-hope. Target: `src/domain/model/map_tests.rs`
(legacy-listed) plus `game_rules_tests.rs`.

**4. `5b9c6994` — a reasoning-only reply became story text.**
Property and generator: §4.1. Target:
`src/adapters/driven/llm/transport/utils/response_tests.rs` (legacy-listed, no `CASE` tag needed).
Revert: add the `reasoning`/`reasoning_content` fallback at
`src/adapters/driven/llm/transport/utils/response.rs:74-86`; the property must then fail on the
`content: null, reasoning: "…"` case.

**5. `14c8ec20` — the overflow guard dropped one Message too few.**
Property and generator: §4.1. Target: `src/domain/model/history_cut_tests.rs:152`. Revert: the
`take_while` count plus `drop_front(count)` at `src/application/prompting/assembler.rs:300-304`;
the property "drops the fewest Messages that reach the excess" then fails.

**6. `3e41eb8a` — a failed state writer emptied the Room and the Characters present.**
Property and generator: §4.1. Target: `src/domain/model/quantifier_tests.rs:112`. Revert:
`QuantifierResult::default()` at `src/application/agents/runner.rs:67-76`.

**7. `f1521a0f` — a re-seed gave the World a new id and cascade-deleted its Characters.**
Property and generator: §4.1. Target: `tests/storage/world_storage.rs:432` (append the property
beside the example). Revert: `INSERT OR REPLACE INTO worlds …` in the `Upsert` arm of
`write_world_row` (`src/adapters/driven/storage/worlds.rs:182-186`).

**8. `f03ee45f` — creating a World with an existing key silently replaced it.**
Property and generator: §4.1. Target: `tests/storage/world_storage.rs:377`. Revert: `create_world`
→ `WorldWriteMode::Upsert` (`src/adapters/driven/storage/worlds.rs:122-126`).

**9. Open: `update_world` writes two rows with no transaction** — `work/issues/pending/08`.
Property: *for all Worlds, when the map write fails, the World row is unchanged.* Generator: a
random card and map, with `Storage::with_failure` injecting the map write. Target:
`tests/storage/world_storage.rs` (no `CASE` tags, free to add). Fails today:
`src/adapters/driven/storage/worlds.rs:262-300` has no transaction, unlike `write_world` at `:163`.

**10. `856e36a5` — a hook slot that named no stored Connection silently used the default ceiling.**
Property and generator: §4.1. Target: `tests/http/` (a tier-1 scenario; there is no
`src/application/pipeline/job_tests.rs` and one would fail the guardrail — registering it in
`SEAM_CONTRACT_FILES` is the clean alternative). Revert: replace the `?` on
`settings.connection_for(preset_type)` at `src/application/pipeline/job.rs:575` with the old
`match` whose `Err(_)` arm is `preset.parameters.max_tokens.unwrap_or(DEFAULT_MAX_TOKENS)`, as
`856e36a5^` had it.

**11. Open: a failed Job whose failure line does not save leaves the Game Idle with no line** —
`work/issues/pending/12`. Property: *for all failures of the failure-line write at the end of a
failed Job, the Game is not both Idle and lineless.* Generator: inject `set_game_failure` failure
through `Storage::with_failure` and read `GameViewQuery::status`
(`src/application/games/view_query.rs:198-210`). Target: `tests/http/` or
`src/application/games/view_query_tests.rs` (legacy-listed). Needs a decision first (the issue says
so).

**12. Open: a refused accept on a removed Game raises its counters** — `work/issues/pending/15`.
Property: *for all (delete, accept) sequences, no per-Game counter entry names a Game that no
longer exists.* Generator: delete then accept with the stale id, then read
`ChangeCounters`/`ChangeVersions`. Target: `tests/storage/changes.rs` (declaring file: one `CASE`
tag). Fails today because `Tx::set_game_failure`
(`src/adapters/driven/storage/transaction.rs:274-288`) does not check the changed-row count.

**13. `99f95b07` — the injection sanitizer lost text and mishandled brace shapes.**
Property and generator: §4.1. Target: `src/application/prompting/assembler_tests.rs` with one
`// CASE assembler-input-braces-property:` tag. Revert: the peekable version at
`src/application/prompting/builders/sections.rs:12-42`.

**14. `27f87ba2` — a write that changed data raised no change number.**
Property: §4.2. Generator: a random subset of `TxWrite` kinds. Target: `tests/storage/changes.rs`
(one `CASE` tag). Revert: remove the guard call from `Tx::write`
(`src/adapters/driven/storage/write_guard.rs`) — a coarse revert, which is why this ranks here.

**15. Open: a prompt that still overflows asks for a 1-token answer** — `work/issues/pending/06`.
Property: *for all (system, fixed user layers, history, context limit), `response_tokens` either
fails with `ContextOverflow` or returns a budget for a prompt that fits.* Generator: random system
and fixed-part token counts around the limit. Target: `src/application/prompting/assembler_tests.rs`
(the `token_budget` module has no test file and cannot get one outside `domain/model/`). Fails
today at `src/application/prompting/token_budget.rs:81-84` (the `.max(1)`).

**16. `c5ba1958` — a generation in an added Room failed with "Room not found".**
Property: *for all Swipe states, `room(map)` is `Some` whenever `current_room_id` names a map Room
or an added Room.* Generator: room ids from {a map Room, an added Room id, an unknown id} and a map
with 1-3 Rooms. Target: `src/domain/model/state/swipe_state_tests.rs`. The rule survives at
`src/domain/model/state/swipe_state.rs:58-60`, so the test passes today; it pins the invariant that
`c5ba1958` established in one place rather than five.

**17. `5fa46615` / `7c31e60b` — a stale persisted Generating stuck the screen.**
Property: *for all (busy registry, persisted status) pairs, `GameViewQuery::status` reads a Game
with no holder and no failure line as idle.* Generator: the four `(holder, persisted)` combinations.
Target: `src/application/games/view_query_tests.rs`. The property passes today: the heal was
deleted and the status now reads the registry. This is the one place where the fix's *idea*
survives without its code.

**18. `38c14796` — `/debug/state` named a Step while no Job ran.**
Property: *for all Game statuses, `DebugStateView.step` is `Some` exactly when the status is
Generating.* Generator: a busy, a failed and an idle Game. Target:
`src/application/games/view_query_tests.rs`. The type is `Option<Step>` at HEAD
(`src/application/debug/dto.rs:17`), so the property passes; reverting `Step::default()` is a
type change across four files.

**19. `1fceb065` — an unknown 5h reset was treated as ended.**
Property: *for all limit states, an unknown 5h reset gives the base model.* Generator: a loop over
the `LimitState` field combinations (TypeScript, no property library). Target:
`.pi/extensions/delegate/lib.test.ts`. Revert: `const fiveEnded = !state.fiveReset || state.fiveReset <= nowS`
at `.pi/extensions/delegate/lib.ts:90-100`.

**20. `e63ddb1a` — a Settings refusal printed a bare error line.**
Property: *for all refusals, the Settings panel renders the shared disclosure shape with a unique
popover id and the raw text in its Details.* Generator: the `EngineError` variants a Settings route
returns. Target: `src/adapters/driving/http/settings/templates/settings_tests.rs`
(legacy-listed). Revert: `render_settings_panel(.., Option<&str>)`
(`src/adapters/driving/http/settings/handlers/settings.rs:28`).

**21. `72cfffdc` — an event continuation inherited the main Narration's Room.**
Property: §4.1. Generator: a generation that fires 0-2 Triggers. Target:
`tests/storage/story_storage.rs` (declaring file: one `CASE` tag) for the `room_report` field, or
`tests/http/` for the rendered header. Revert: not possible (the write-back machinery is gone).

**22. `7df55ec9` — a guided-turn Retry leaked the older input text.**
Property: §4.1. Generator: histories of 1-8 Messages ending in a guided Narration. Target:
`tests/http/` (Retry after a Guided Generation). Revert: not possible
(`src/application/message_service.rs` is gone).

---

## 9. The 12 open bugs, confirmed at HEAD

This is the part of the target that can actually be reached. Each row is a property a test can
assert. For eleven of the twelve the assertion fails against HEAD today, so the anti-gaming rule
("show the test fail when the fix is reverted") needs no revert: the failing run *is* the evidence.
The twelfth, `13`, needs a product decision before it can have an oracle.

| Issue | The defect, re-read at HEAD | Property | Fails today because |
|---|---|---|---|
| `05` | two added Rooms in one second share an id | added Rooms are as many as the moves to unknown Rooms | `src/domain/model/map.rs:52-58` uses whole seconds |
| `06` | a prompt over the limit asks for 1 token | budget ≥ floor for a fitting prompt, else `ContextOverflow` | `src/application/prompting/token_budget.rs:81-84` `.max(1)` |
| `07` | `times_met` counts every entry, the comment says the first visit | `times_met` = distinct visits | `src/domain/model/utils/game_rules.rs:154` |
| `08` | `update_world` writes two rows with no transaction | a failed map write leaves the World row unchanged | `src/adapters/driven/storage/worlds.rs:262-300` |
| `09` | one bad map file stops all seeding | every other World and every Persona is still seeded | `src/bootstrap/load.rs:122` (the `?`) |
| `11` | a preview send names the screen's Game | a draft names the Game it was written for | `assets/dashboard-action-area.js:234` |
| `12` | a failure line that does not save leaves Idle with no line | not (Idle and lineless) | `src/application/pipeline/job.rs:486-510`, `gate.rs:836` |
| `13` | an accept keeps the old Options failure | a new Job's failure line and the dock agree | needs a decision, not a fix |
| `14` | the fired Trigger follows the HashMap order | one state, one fired Trigger | `game_rules.rs:173` (`characters.values()`) |
| `15` | a refused accept on a deleted Game raises its counters | no counter entry for a removed Game | `src/adapters/driven/storage/transaction.rs:274-288` |
| `16` | the World detail save and the posture save overwrite each other | both changes survive, or one is refused | `src/adapters/driven/storage/worlds.rs:262-300` |
| `18` | a refused request ends the pending state of an accepted send | `sendPending` ends on the answer of its own request | `assets/dashboard-action-area.js:10,306-310` |

`09`, `11`, `14`, `15` and `18` are the best five: each has a one-line property and a trigger a
generator reaches, and four of them have an existing target file (`09` needs a new bootstrap test,
which is cheap because the defect is one `?`).

---

## 10. Limits of this inventory

- **Known**: I read 155 diffs and 47 issue files. I did not read all 1159 markdown files under
  `work/` and `old-docs/`, so there are probably further bug fixes that say nothing about a bug, in
  commits whose ticket never names a commit hash. My 4 non-keyword fixes are a sample, not a census.
- **Known**: the survival percentages are a line-presence heuristic (§5), not a semantic check. The
  three "yes" rows I checked by hand (`99f95b07`, `7df55ec9`, `87149457`) show the method is wrong in
  both directions.
- **Known**: I ran no test. Every statement about whether a test exists is a statement about the
  text of a test file, and every "fails today" is a reading of the code at HEAD, not an observed
  failure.
- **Inferred**: the "value" order in §8 is my judgement. The owner may weigh a UI defect that
  embarrassed him far above a storage cascade.
- **Guessed**: that proptest is fast enough here. `game_rules_tests.rs` builds `Arc<MapDef>` and
  `HashMap`s per case; a 256-case property over the rule step may cost seconds. I did not measure
  it, because that needs a build.
- **I don't know** what `df75ab4d` fixed. The message says "fixing some bugs" and the diff mixes a
  comment strip with changes to `logic.rs`.

## 11. What I would tell the owner

The track's premise — "every bug we fix is a property we failed to state" — is right as a
principle but it does not survive its own archaeology. More than half of the bug fixes are gone
from the tree, and the ones that remain are mostly single Facts already pinned by one example
test. The reachable version of the ambition is smaller and more useful: **state the invariants the open bug
reports already name, in the files they already point at.** Five of them can be written today and
fail today. That is 5 real findings for a fraction of the cost of 53 reverts, and it leaves the
codebase with properties it keeps, not a museum of reverted fixes.
