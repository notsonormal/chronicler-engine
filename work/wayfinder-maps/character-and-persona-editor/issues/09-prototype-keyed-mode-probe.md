# Probe the keyed mode of a Character

Type: prototype (AFK)
Status: resolved
Blocked by: —

## Question

Does a keyed Character work on this model? With one or two Redmist Characters keyed, how often does the narrator invent a stand-in for them, how often does a keyed Character enter with the wrong look or voice before her card loads, and does a stay of 4 Messages keep her card through her scenes?

## Context

- **Moved (owner, 2026-12-06).** This ticket was ticket 25 of [Long-term memory and state](../../../_closed/long-term-memory-and-state/map.md), which is closed. Its decision ticket, [Decide how a Character or a lore entry enters the prompt](../../../_closed/long-term-memory-and-state/issues/12-prompt-entry-modes.md), is resolved, so the ticket has no blocker.
- **The design** ([Decide how a Character or a lore entry enters the prompt](../../../_closed/long-term-memory-and-state/issues/12-prompt-entry-modes.md), Answer). Two modes, always on and keyed. A key is a word the author lists, by default the first name and the full name, matched as a whole word in any case. The scan reads the Input and the last 2 Messages, with no recursion. A keyed Character stays loaded while she is present and for 4 Messages after the story last names her (a guess). Every always-on text that names her loads her. A key in the narrator's own reply loads her only for the next call.
- **Why a probe.** The check trial keeps all five Redmist Characters always on (owner, 2026-12-05), so it cannot test the keyed mode.
- **Candidates for keying.** Louise and Lisette are present in 5 to 32 entries of about 200 in the stored stories. Keying either removes her name from World rule 5 and from the relationship lines that name her (Louise 2, Lisette 3), which the authoring rule of [Decide the structure of a Character card and who knows each part](../../../_closed/long-term-memory-and-state/issues/10-card-structure.md) allows.
- **Stand-ins (known counts).** The lt15 stories already invent staff: "driver" 14 times in one story and 7 in another, a gardener, a gatekeeper and "the maid" ([Decide how a Character or a lore entry enters the prompt](../../../_closed/long-term-memory-and-state/issues/12-prompt-entry-modes.md), Context). A judge must tell a stand-in from such staff.
- **The tool.** The card probe ([`card_probe.py`](../../../_closed/long-term-memory-and-state/assets/card_probe.py)) replays stored calls with a changed card layout. A keyed layout needs the scan, so the arm computes which cards load from the Input and the last 2 Messages of each stored call. Scenes where a keyed Character enters by the narrator's own choice need a replay of several calls in a row, or a short trial.
- **Paid calls.** The runs use the OpenCode Go key, so they need the owner's yes first.

## Output

An asset with the arms, the counts and the cost. The answer says:

- the stand-in count, the wrong-entry count and the lost-card count against the always-on arm, with quotes;
- how a judge counts a stand-in Character (T14 of [the grilling prep](../../../_closed/long-term-memory-and-state/assets/12-prompt-entry-modes-grilling.md));
- whether the stay of 4 Messages holds, or the number it should be;
- whether the keyed mode is fit to build, and the facts its build ticket needs.

## Comments

**The design changed (owner, 2026-12-16, [the new-worlds map, ticket 08](../../new-worlds/issues/08-grilling-how-lore-characters-and-rooms-enter-the-prompt.md), Answer).** Two rules that this probe tests are gone. There is no stay of 4 Messages: a loaded entry goes into the story where it loads and stays there until a history cut. Always-on text no longer loads the keyed Characters it names. A fired Trigger can load entries. The lorebook build does not wait for this probe, because play of The PK Girl checks the same questions. Before paid runs, check with the owner what the probe should still measure, for example stand-ins and wrong entries before a card loads.

**Closed without paid runs (owner, 2026-12-16).** The owner chose Option 2. This ticket resolves on the offline audit and T14 judge rule with **$0.00 spent (0 paid OpenCode Go calls)**. Live play of *The PK Girl* with the built lorebook checks stand-ins and cold entries.

## Answer

Resolved on the offline audit in [`keyed-mode-offline-audit.md`](../assets/keyed-mode-offline-audit.md) (**$0.00 spent, 0 paid API calls**). On 2026-12-16, [new-worlds ticket 08](../../new-worlds/issues/08-grilling-how-lore-characters-and-rooms-enter-the-prompt.md) retired the 4-Message stay and always-on auto-loading rules, and the owner approved closing this ticket without paid calls.

- **Stand-in, wrong-entry, and lost-card counts against the always-on arm:** Not run with live paid calls (`0` calls, `$0.00`). Offline inspection of six stored 100-Cycle always-on Redmist trials (about 1,200 Messages) measures the baseline noise. Even with every card always on, stories invent estate staff (`driver` up to 15 times, `gatekeeper` up to 12, `housekeeper` up to 18, `butler` 7, `footman` 7, background `maid` 1–3, and named staff `Cranholt`, `Mrs. Ashby`, `Aldridge`, `Abernathy`, and `Pearson`). They also produce 15+ cold narrator arrivals or long-gap returns (`22`–`138` Messages after last named). Live play of *The PK Girl* measures stand-in and wrong-entry counts (wrong look or voice on cold entry) on the built lorebook ([new-worlds ticket 09](../../new-worlds/issues/09-grilling-a-narration-that-names-an-entry-not-in-its-prompt.md)), while retiring the 4-Message stay rule leaves no lost-card count to test.
- **How a judge counts a stand-in Character (T14):** A judge counts a person in a Narration as a stand-in for keyed Character `X` only when all three criteria hold. First, **card-role match**: the person performs `X`'s specific authored role, explicitly excluding distinct trades (`driver`, `gatekeeper`, `gardener`, `butler`, `footman`, `housekeeper` outside `X`'s trade) and background extras beside `X` (`lt15_new #570`, `ltm09_ref #742`). Second, **distinct from `X`**: the passage uses an unnamed phrase or a different name. Third, **replaces `X`**: `X` does not appear in that role in the passage, and the passage supplies this person in `X`'s slot. Automated judging verifies every finding quote verbatim against the passage (`norm(quote) in norm(passage)`).
- **Whether the stay of 4 Messages holds:** **No — and the rule is retired.** Across the six stored trials, `dist <= 4` drops Lisette or Louise immediately before **6 of 7** short-gap returns where `pres_before` was `False` (`dist = 5` in `lt15_new #724`, `ltm09_ref #778`, `ltm14_r1 #1025`, `ltm17 #1441`, and `dist = 6` in `ltm09_ref #742`, `ltm17 #1453`). Because each Cycle is 2 Messages, two Cycles place the next Narration at `dist = 5`. Quantifier `npcs_in_area` (`Characters present`) failed both ways as a stay fallback: it left absent Characters present (`lt15_new #598–#604`, `lt15_ref #714–#720`, `ltm14_r1 #1028–#1032`, `ltm17 #1341–#1344`, `ltm17 #1457–#1464`) and dropped active speakers (`ltm14_r1 #1025`, `ltm14_r2 #1282`). Under the retired rule, at least `6` Messages were needed. [New-worlds ticket 08](../../new-worlds/issues/08-grilling-how-lore-characters-and-rooms-enter-the-prompt.md) instead keeps loaded entries in the story until a history cut.
- **Fit to build and facts for [Build the lorebook](../../new-worlds/issues/10-build-the-lorebook.md):** [New-worlds ticket 08](../../new-worlds/issues/08-grilling-how-lore-characters-and-rooms-enter-the-prompt.md) cleared the lorebook design to build without waiting for this probe, relying on play of *The PK Girl* to check stand-ins and cold entries. Two empirical findings hand directly to [Build the lorebook](../../new-worlds/issues/10-build-the-lorebook.md):
  1. **Unprompted narrator arrivals are frequent:** Narrations introduced or returned Lisette and Louise across 22–138 Message gaps without an Input key in every stored trial. This confirms the need for the unprompted-entry log of [new-worlds ticket 09](../../new-worlds/issues/09-grilling-a-narration-that-names-an-entry-not-in-its-prompt.md).
  2. **`<StoryMemory>` post-cut retention and writer visibility:** In `ltm17`, `<SceneEntries>` inside `<StoryMemory>` named `Lisette` in 54 consecutive Narration calls (`#1423`–`#1529`) and `Louise` in 23 (`#1485`–`#1529`). At `#1529`, `Louise` appeared 26 times in `<StoryMemory>` with 0 mentions left in `<ConversationHistory>`. Scanning `<StoryMemory>` at each cut prevents bare names without cards, and keeps one-scene early Characters pinned until their memory entries leave `<StoryMemory>`'s budget (as in `ltm14_r2 #1308`). If the story-memory writer runs without loaded keyed cards, it relies on spoken transcript names or `Characters present` to preserve matchable key words across cuts.

