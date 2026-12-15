# Build the eval loop and the test cases

Type: task (AFK)
Status: resolved
Blocked by: 03, 06

## Question

Build what [Decide what the eval loop must do](03-eval-loop-design.md) decides, test first, with the case sets that the trials need.

## Context

- **Case sets.** Carry over the 80 labelled Quantifier cases and the 20 Narration fixed points of issue 73 (`~/.local/share/chronicler-evidence/prompt-evals/issue-73/quantifier/`, `~/.local/share/chronicler-evidence/prompt-evals/issue-73/narrator/`); they come from older trial packs, so today's code may send different text (survey). Add the kinds that [Agree the criteria for good story text](06-agree-the-criteria.md) and [Run the prompt trials](09-run-the-prompt-trials.md) need: Impersonate points, second-person and interactive-fiction points, and more off-map cases if [Decide what the engine does when the story leaves the map](04-moves-off-the-map.md) changes the Quantifier. (Scene-kind labels are no longer needed: length became its own trial of length options in ticket 06, 2026-12-11.) Freeze labels with a hash before the first version call. Check labels the way ticket 03 decides.
- **Outside check.** The issue 73 Quantifier cases, sent as stored with the base prompt, give results inside the spread of the issue 73 base run ([quantifier.md](../../../issues/assets/73-prompt-rule-inventory/trial/quantifier.md): movement right on clear cases 78.0 to 82.9 %). If the loop renders prompts with today's engine, compare the two prompt texts first and explain any score gap by their difference.
- The failure modes of a replay are in the map Notes. Each one needs a test.

- **Checker contract (coordinator, 2026-12-11).** Tickets 07 and 08 are built at the same time, so this is the one seam between them. Ticket 08 owns `scripts/eval/` except the two folders below; ticket 07 owns `scripts/eval/checkers/<criterion>.py` and `scripts/eval/rubrics/`. Both add the same empty `scripts/eval/checkers/__init__.py`.
  - A checker module has `CRITERION` (the criterion's name in [criteria.md](../assets/criteria.md), in snake case), `KINDS` (a set of `"narration"`, `"impersonate"`), `SCOPE` (`"answer"` or `"story"`) `JUDGE` (a `Judge` of `scripts/eval/scoring.py`: the judge's name, and whether it passed the check of [judges.md](../assets/judges.md); added by ticket 07) and `check(item, ctx) -> dict`.
  - `item` holds `case_id`, `kind`, `narrator_mode` (`"novel"` or `"interactive_fiction"`), `perspective` (`"second"` or `"third"`), `tense` (`"past"` or `"present"`), `persona` (the Persona's name), `input` (the player's Input or `None`), `previous` (the earlier Messages, oldest first) and `answer`. With `SCOPE == "story"`, `answers` (a list) replaces `answer`.
  - `ctx` gives `ctx.chat(model, messages, max_tokens, reasoning_effort)` returning `{"text", "finish_reason", "cost", "reasoning_tokens"}`, `ctx.jev(state, question, choices=None, nouls=None)` returning Jev's raw answer, and `ctx.rubric(name)` returning the text of `scripts/eval/rubrics/<name>.md`. A checker never calls a provider itself; ticket 08 implements `ctx` (cost count, the $2 stop, retries, the cut-off rule).
  - The verdict is `{"fault": bool or None, "score": float or None, "probability": float or None, "detail": str, "invalid": str or None}`. `fault` is `None` when the verdict is missing; `invalid` then says why (for example `"cut_off"`). `score` is for a scale (AI prose), `probability` for a Jev answer.
- **Design (2026-12-11).** The Answer of [Decide what the eval loop must do](03-eval-loop-design.md) lists what to build: a Python replay script straight to OpenCode Go, text-edit versions, 3 repeats, a $2 stop, cases in the repo, and three fresh 100-Cycle Autoplay runs at reasoning "low" (Novel third person, Novel second person, Interactive Fiction).
- **The Autoplay runs wait (2026-12-11).** The first attempt was cut short by a session crash, and it showed that the story memory writer fails at "low": [issue 78](../../../issues/closed/78-bug-story-memory-fails-at-reasoning-low.md). The loop, its tests, the old case sets and the outside check go ahead; the three Autoplay runs start after issue 78 is fixed.

## Done when

The loop and the case sets are built with their tests, the outside check holds, and the change merges with the owner's approval.

## Answer, part 1 (2026-12-12)

The loop is merged into `main`: `scripts/eval/` (usage in the docstring of `scripts/eval/loop.py`), with tests in `scripts/tests/test_eval_*.py`. Part 2, the three Autoplay runs and the case sets built from them, waits for issue 78. This ticket stays claimed until then.

- **Case sets in the repo:** `quantifier-issue73` (the 80 labelled cases) and `narration-issue73` (the 20 fixed points), each with a `set.json` that names its source commit and the checksums of its labels. The stored Quantifier text is the prompt from before ticket 05, so a trial of today's prompt needs a version that makes ticket 05's edits.
- **Outside check: it holds.** Movement right on clear cases is 82.1 % at reasoning "none" (repeats 82.9, 82.9, 80.5), inside issue 73's 78.0 to 82.9 %. At "low" it is 80.5 %. Cost about $0.08. Evidence: `~/.local/share/chronicler-evidence/prompt-evals/ticket08-outside-check-{none,low}/`.
- **The Quantifier answer reader is kept matched:** a Rust test (`the_engine_reads_each_fixture_answer_as_the_fixture_says`, in the Quantifier parser tests) and the Python tests read the same fixture of 141 stored answers.
- **The checker contract** is as written above. Ticket 07 renamed its field names `mode`, `person` and the case key `agent` to the glossary words `narrator_mode`, `perspective` and `role`, and added `JUDGE`.

## Answer, part 2 (2026-12-12)

Merged into `main` as `ca463bcb` (commit `a860094c`), after [issue 78](../../../issues/closed/78-bug-story-memory-fails-at-reasoning-low.md) (reasoning-low token budgets), [issue 80](../../../issues/closed/80-feature-link-each-llm-message-to-its-game-and-keep-1000.md) (per-Game call retention and live `calls.jsonl` capture) and [issue 81](../../../issues/closed/81-feature-multiple-starting-scenarios-as-opening-swipes.md) (`bodyguard_intro_second` as opening Swipe 2) landed.

- **Three 100-Cycle Autoplay runs at reasoning effort `"low"`** (source commit `9eac382e`, evidence under `~/.local/share/chronicler-evidence/prompt-evals/ticket-08/autoplay-p2/{third,second,if}/trial-1/`):
  - Novel, third person, past (`bodyguard_intro`): 100/100 Cycles, 0 restarts, 0 failed calls, 9/9 story memory calls OK, 3.36 M tokens, $0.17 list cost.
  - Novel, second person, past (`bodyguard_intro_second`): 100/100 Cycles, 0 restarts, 0 failed calls, 10/10 story memory calls OK, 3.27 M tokens, $0.17 list cost.
  - Interactive Fiction, second person, present (`bodyguard_intro_second`): 100/100 Cycles, 0 restarts, 0 failed calls, 12/12 story memory calls OK, 3.43 M tokens, $0.17 list cost.
- **Six frozen 20-point case sets added to `scripts/eval/cases/`:** `narration-third-low`, `impersonate-third-low`, `narration-second-low`, `impersonate-second-low`, `narration-if-low`, `impersonate-if-low` (`1,087` Python tests OK).
- **Clean-opening diagnostic (known):** With `bodyguard_intro_second`, third-person drift in `second` and `if` practically vanished (`0/100` Inputs and `0/100` Narrations in `if`; `3/100` Inputs and `4/100` Narrations in `second` mention `"Julian"` outside quotes), exposing the real second-person Impersonate fault cleanly: Impersonate slips into first person (`"I"`/`"my"`) from turn 1 (`45/100` Inputs in `second`, `70/100` in `if`), while the Narrator stays in second person (`0/100` `"I"` in `second`, `4/100` in `if`).
