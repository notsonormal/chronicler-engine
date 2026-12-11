# Choose the Narrator style block and reasoning from the reading pack

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

The owner reads the blind reading pack of issue 73. Which version of the Narrator style block does he keep? Does the narrator Connection run with reasoning on or off? Which failures does he see in the Narrations, in his own words?

## Context

- **The pack (known).** [narrator-reading-pack.md](../../../issues/assets/73-prompt-rule-inventory/trial/narrator-reading-pack.md): 20 fixed points from one `redmist_julian` story. At each point, each version wrote the next Narration twice from the same history and the same player Input. Labels 1 to 4 hide the version. The key is [narrator-key.md](../../../issues/assets/73-prompt-rule-inventory/trial/narrator-key.md); read it after the pack. One 20-Cycle Autoplay story per version is in `~/.local/share/chronicler-evidence/prompt-evals/issue-73/narrator/autoplay-stories/`. Sent to the owner in the Plannotator Inbox on 2026-12-10 (thread "Narrator style block reading pack").
- **The versions.** The current style block (inventory rows N48 to N53: "No GPTisms … BAN and NEVER", "Describe what DOES happen", "CRITICAL! DO NOT repeat"); the current block with `reasoning_effort: medium`; Marinara's Universal Preset v13 Output Format, adapted (the key lists each change); a plain rewrite that says what to do, with no booster words and no phrase list. The "Response Length:" paragraph is the same in all four ([Decide the length rule and check that the model follows it](14-length-rule.md)).
- **The script counts (known, [narrator-measures.md](../../../issues/assets/73-prompt-rule-inventory/trial/narrator-measures.md)).** No clear gap between versions. Median 131 to 148 words. The bad-phrase list gets 0 to 3 hits per 40 Narrations, also in the versions without the list. 26 to 31 of 40 Narrations copy 3 or more words from the player Input in every version.
- **Reasoning (known).** At `medium`, reasoning used a median of 122 tokens and at most 607 per call, and cut off no Narration at the 2048-token limit. The trial ran it on its own Connection in the probe's copy of `data/`. Settings have four Connection slots (`narration_connection_id`, `quantifier_connection_id`, `impersonate_connection_id`, `options_connection_id`). `data/settings.json` points the narration and Quantifier slots at the same Connection, so reasoning for the Narrations alone needs a new Connection in the narration slot (known).
- **Source history (known, [issue 73](../../../issues/closed/73-task-inventory-the-rules-in-the-engine-prompts.md), comments of 2026-12-10).** The current block is Marinara's Output Format of May 2026 (commit `2d4fdeab`). Marinara rewrote it in v12 (June) and v13 (December). Every Marinara version asks the model to reason first.
- **The owner's view (2026-12-09).** He doubts that "No GPTisms/AI Slop" helps, because DeepSeek output still feels AI. He suspects that the negative framing is a mistake and that the whole block needs a rewrite.

## Done when

The owner picks a version, or asks for another round with named changes, and decides reasoning on or off. His failure names go to `../assets/narration-failures.md` for [Write what good output looks like for each call and voice](06-good-output-per-call-and-voice.md). A kept text goes into both system presets (`data/prompt_presets/system/default.json` and `if_default.json`) in this session.
