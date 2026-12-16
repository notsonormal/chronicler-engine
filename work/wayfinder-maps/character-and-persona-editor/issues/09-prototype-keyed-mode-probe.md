# Probe the keyed mode of a Character

Type: prototype (AFK)
Status: claimed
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

