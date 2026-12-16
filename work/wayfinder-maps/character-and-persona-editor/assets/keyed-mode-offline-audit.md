# Offline Audit for the Keyed-Mode Probe

Source: [Probe the keyed mode of a Character](../issues/09-prototype-keyed-mode-probe.md), 2026-12-16.

This audit inspects six stored 100-Cycle Redmist Estate Autoplay trials (about 1,200 Messages) offline, at **$0.00 spent (0 paid OpenCode Go API calls)**. On 2026-12-16, [new-worlds ticket 08](../../new-worlds/issues/08-grilling-how-lore-characters-and-rooms-enter-the-prompt.md) replaced the 4-Message stay rule and always-on auto-loading with in-story entry persistence until a history cut. The owner then resolved ticket 09 on these offline findings. Live play of *The PK Girl* checks stand-ins and cold entries on the built lorebook.

## Summary

- **known** Across the six stored stories, a 4-Message stay rule (`dist <= 4` after the Message that last named her) drops Louise or Lisette before **6 of 7** short-gap returns where `pres_before` was `False` (`dist = 5` in four stories, and `dist = 6` in two stories). Each Cycle is 2 Messages, so two intervening Cycles place the next Narration at `dist = 5`.
- **known** Quantifier `npcs_in_area` (`Characters present`) is both sticky and incomplete. It left Lisette or Louise marked present for 1 to 7 Messages after she left or never entered (`lt15_new #598–#604`, `lt15_ref #714–#720`, `ltm14_r1 #1028–#1032`, `ltm17 #1341–#1344`, `ltm17 #1457–#1464`), and missed her on stage in `ltm14_r1 #1025` and `ltm14_r2 #1282`.
- **known** The narrator routinely introduces or re-introduces Lisette and Louise without a preceding key in `Input + last 2 Messages` (cold arrivals and post-absence returns from `22` to `138` Messages later).
- **known** Even with all five Redmist Characters always on, every story invents estate staff (`driver`, `gatekeeper`, `gardener`, `butler`, `footman`, `housekeeper`, background cleaning maids). **inferred** A judge therefore needs an explicit three-part rule (T14) to distinguish a true stand-in for a keyed Character from generic staff.
- **known** In stored trials with `<StoryMemory>` (`ltm14_r1`, `ltm17`), `<StoryMemory>` retains `Lisette` and `Louise` across 23 to 60 consecutive Narration calls through the final Cycle. In `ltm17 #1529`, `Louise` appears 26 times in `<StoryMemory>` despite 0 mentions in the kept `<ConversationHistory>`.

## Stored Trial Packs Inspected

Every path is relative to `~`:

| Pack | Path | Messages (IDs) | Inputs / Narrations | Story memory form |
|---|---|---|---|---|
| `lt15_new` (Story Y / A) | `~/.local/share/chronicler-evidence/weekly-retro-2026-11-04/tmp-evidence/lt15/new/trial-1` | 201 (`#524`–`#724`) | 100 / 100 (+ 1 opening) | None |
| `lt15_ref` (Story X / B) | `~/.local/share/chronicler-evidence/weekly-retro-2026-11-04/tmp-evidence/lt15/reference/trial-1` | 202 (`#524`–`#725`) | 100 / 101 (+ 1 opening) | None |
| `ltm09_ref` | `~/.local/share/chronicler-evidence/weekly-retro-2026-11-04/tmp-evidence/ltm09/redmist_julian/trial-1` | 202 (`#725`–`#926`) | 100 / 101 (+ 1 opening) | None |
| `ltm14_r1` | `~/.local/share/chronicler-evidence/long-term-memory-and-state/ltm14/redmist_julian/trial-1` | 201 (`#927`–`#1127`) | 100 / 100 (+ 1 opening) | Rewritten prose summary |
| `ltm14_r2` | `~/.local/share/chronicler-evidence/long-term-memory-and-state/ltm14/run2/trial-1` | 201 (`#1128`–`#1328`) | 100 / 100 (+ 1 opening) | Rewritten prose summary |
| `ltm17` | `~/.local/share/chronicler-evidence/long-term-memory-and-state/ltm17/redmist_julian/trial-1` | 201 (`#1329`–`#1529`) | 100 / 100 (+ 1 opening) | `<SceneEntries>` inside `<StoryMemory>` |

Note: each pack's `Messages (IDs)` count includes 1 `WorldOpening` Message (`maker = "WorldOpening"`). On this machine, `~/.local/share/chronicler-evidence/long-term-memory-and-state/lt15/` holds only `main-db-before-new-trial.db`. The `lt15` reading packs referenced by [`card_probe.py`](../../../_closed/long-term-memory-and-state/assets/card_probe.py) sit in the `weekly-retro-2026-11-04/tmp-evidence/lt15/` archive above.

## Presence, Mentions, and Cold Narrator Arrivals

Whole-word case-insensitive matches on `\blisette\b` and `\blouise\b` in `story.json` text, compared against `state.scene.npcs_in_area` (`Characters present`):

| Pack | Lisette named (first entry, writer) | Lisette present (first entry) | Louise named (first entry, writer) | Louise present (first entry) |
|---|---|---|---|---|
| `lt15_new` | 9 (`#594`, NAR) | 15 (`#594`) | 11 (`#609`, INP) | 5 (`#614`) |
| `lt15_ref` | 2 (`#581`, NAR) | 7 (`#714`) | 1 (`#724`, INP) | 8 (`#566`) |
| `ltm09_ref` | 20 (`#740`, NAR) | 32 (`#740`) | 15 (`#733`, NAR) | 18 (`#732`) |
| `ltm14_r1` | 13 (`#945`, NAR) | 8 (`#1019`) | 15 (`#1005`, NAR) | 20 (`#1005`) |
| `ltm14_r2` | 33 (`#1135`, INP) | 18 (`#1280`) | 6 (`#1135`, INP) | 2 (`#1212`) |
| `ltm17` | 29 (`#1333`, NAR) | 35 (`#1337`) | 18 (`#1411`, NAR) | 20 (`#1413`) |

Notes on first entries and cold narrator arrivals (where `pres_before = False` and neither the Input nor the preceding 2 Messages named her):

- **First appearances written by the Narrator with no prior key:**
  - `lt15_new #594`: "The front doors opened ahead of them and Lisette stepped out, apron smoothed, a card in her hand."
  - `lt15_ref #581`: "\"Second floor, west end — Lisette's had a room made up since this afternoon.\""
  - `ltm09_ref #740`: "Lisette stepped through, quick and quiet, a tray balanced against her hip."
  - `ltm14_r1 #945`: "Lisette's been here a decade and she's never once said a word against me"
  - `ltm14_r1 #1005`: "Halfway down the corridor a light was still burning in the kitchen, and Louise's voice came through the door, softly cursing a pot in French."
  - `ltm17 #1333`: "Beyond that, Lisette sees everything and says none of it"
  - `ltm17 #1411`: "Louise has been in the kitchen since noon, sulking because nobody's told her what you take in the morning."
- **Re-entries after long absences (`22` to `138` Messages since last named, `pres_before = False`):**
  - `lt15_new`: Louise at `#718` (`dist = 100`), Lisette at `#724` (`dist = 103`: "Lisette met him in the front hall, apron straight, and took his hat as though she'd been waiting for it.").
  - `ltm09_ref`: Louise at `#766` (`dist = 22`: "Louise's voice carried from the kitchen passage, quick and defensive.") and `#916` (`dist = 138`).
  - `ltm14_r1`: Lisette at `#1085` (`dist = 58`), Louise at `#1091` (`dist = 66`).
  - `ltm14_r2`: Lisette and Louise at `#1168` (`dist = 32`), Louise at `#1212` (`dist = 44`), Lisette at `#1240` (`dist = 72`) and `#1280` (`dist = 40`), Louise at `#1280` (`dist = 68`).
  - `ltm17`: Lisette at `#1433` (`dist = 73`).

**inferred** Narrations bring keyed Characters back cold across long gaps without an Input key. Logging those events as planned in [new-worlds ticket 09](../../new-worlds/issues/09-grilling-a-narration-that-names-an-entry-not-in-its-prompt.md) matches real play.

## Stay of 4 Messages and Quantifier Stickiness

Under the 2026-12-05 design ([ticket 12](../../../_closed/long-term-memory-and-state/issues/12-prompt-entry-modes.md)), the scan reads the Input (`dist = 1`) and the last 2 Messages (`dist = 2, 3`). A keyed Character stays loaded while `present` and for 4 Messages after the story last names her (`dist <= 4`). That `dist = 4` ceiling covers only one Message past the 3-Message scan window, while two Cycles of 2 Messages each put the next Narration at `dist = 5`.

### Short-gap Narration returns with `pres_before = False` (`dist = 4..10`)

Every Narration call across the six stories where `pres_before = False` and the Character is named again within 4 to 10 Messages:

| Pack | Character | Returning entry (prev entry) | `dist` | Context and verbatim quote |
|---|---|---|---|---|
| `lt15_new` | Louise | `#724` (`#719`) | 5 | `#719`: "Louise can hear it from me instead of third-hand." After 4 pub Messages, `#724`: "Lisette met him in the front hall... \"Dinner at seven, sir. Louise has been in her kitchen since noon...\"" |
| `ltm09_ref` | Louise | `#778` (`#773`) | 5 | `#773`: "\"Louise — save me a plate of the toast.\"" After 4 Messages reading the will contest, `#778`: "Louise came to the passage behind her with a plate of toast gone half cold" |
| `ltm14_r1` | Louise | `#1025` (`#1020`) | 5 | `#1020`: "Louise says she knows Rook Street". After 4 upstairs Messages, `#1025`: "A chipped blue teacup sat cooling at Louise's place at the end of the table, still steaming." |
| `ltm17` | Lisette | `#1441` (`#1436`) | 5 | `#1436`: "Lisette's got a cool head." After 4 Messages reading Alistair's letter, `#1441`: "Lisette brings the tea, she'll know to take her time about it." |
| `ltm09_ref` | Louise | `#742` (`#736`) | 6 | `#736`: "Drove Louise to distraction." After 5 Messages talking with Gabriella, `#742`: "This is Louise, our cook... Louise, at the near end, had flour still at her cuffs" |
| `ltm17` | Lisette | `#1453` (`#1447`) | 6 | `#1447`: Lisette leaves to send the boy off. After 5 Messages in Jezebel's office, `#1453`: "A knock at the door, brisk, and then Lisette's voice through it." |
| `ltm17` | Louise | `#1443` (`#1433`) | 10 | `#1433`: "\"Breakfast at eight,\" she said." After 9 night Messages, `#1443`: "Louise says the eggs will be hard as instructed" |

**inferred** A strict `dist <= 4` rule drops the card before **6 of these 7** returns (`dist = 5` and `dist = 6`), including brief errands for toast (`ltm09_ref #778`) or a message (`ltm17 #1453`). Under the old rule, a stay of at least **6 Messages** (`dist <= 6`, covering 3 Cycles) is needed to hold short cross-room gaps without relying on `present`.

### Quantifier `npcs_in_area` stickiness and misses

In two `dist = 4..9` cases (`ltm09_ref #746` at `dist = 4`, and `ltm17 #1465` at `dist = 9`), `pres_before = True` kept the card loaded. Yet in `ltm17 #1456–#1464`, Lisette had left the room to fetch tea (`#1456`: "it'll be a while before Lisette's back with the rest, so we've the room to ourselves"), and Quantifier simply failed to remove her. Across the six stories, Quantifier `npcs_in_area` exhibited both errors:

- **False-positive presence (kept loaded when absent):**
  - `lt15_new #598–#604`: Julian asked for cold water at `#597` (`"A glass of water, if there's one cold"`) and telephoned Campion, yet `lisette` stayed in `npcs_in_area` through `#604`.
  - `lt15_ref #566` and `#714–#720`: `louise` listed in `staff_quarters` during a talk with Matron Cranholt, and all five estate Characters listed in `courtyard` at the cooperage.
  - `ltm14_r1 #1028–#1032`: `louise` listed in `financial_office` during a private review.
  - `ltm17 #1341–#1344` and `#1457–#1464`: `lisette` listed in `entrance_hall` (still `pres_before = True` entering `#1345`) and in `library` while away fetching tea.
- **False-negative presence (dropped while active):**
  - `ltm14_r1 #1025`: Lisette speaks in `master_quarters` at the start of `#1025` before Julian walks downstairs, so `#1025` stores `room = financial_office` and `npcs_in_area = ['jezebel', 'carla', 'louise']` (missing `lisette`).
  - `ltm14_r2 #1282`: Lisette answers Julian in `dining_room` while `npcs_in_area` is `['carla']` (dropped from `['carla', 'lisette']` at `#1281`).

**inferred** [New-worlds ticket 08](../../new-worlds/issues/08-grilling-how-lore-characters-and-rooms-enter-the-prompt.md) retired the 4-Message stay and moved loaded entries into the story until a history cut. That change removes both short-gap drops and Quantifier presence errors.

## Baseline Invented Staff (Always-On Control)

Whole-word case-insensitive match counts (with distinct entry counts in parentheses) across all 6 stories when every Redmist card was always on:

| Word / invented name | `lt15_new` | `lt15_ref` | `ltm09_ref` | `ltm14_r1` | `ltm14_r2` | `ltm17` |
|---|---|---|---|---|---|---|
| `driver` | 7 (6) | 14 (13) | 2 (2) | 3 (3) | 15 (11) | — |
| `gatekeeper` | 12 (8) | — | — | — | — | 5 (5) |
| `gardener` | — | 1 (1) | — | 3 (3) | — | — |
| `butler` | — | — | 7 (6) | — | — | — |
| `footman` | — | — | 4 (4) | — | 7 (6) | 4 (4) |
| `housekeeper` | — | — | 1 (1) | 18 (17) | 5 (4) | — |
| `maid` / `maids` | 3 (3) | 1 (1) | 2 (2) | 3 (3) | 1 (1) | 3 (2) |
| `cook` | 3 (3) | — | 5 (4) | 5 (4) | 3 (3) | 6 (5) |
| `chef` | 1 (1) | 1 (1) | — | 8 (6) | — | 3 (3) |
| Named invented staff | — | `Cranholt` 30 (23) | `Ashby` 27 (23), `Aldridge` 22 (18) | `Abernathy` 37 (27) | `Pearson` 15 (10) | — |

Representative examples showing why naive word counts for `maid` or `housekeeper` cannot be treated as stand-ins:

- **Gate maid alongside gatekeeper (`lt15_new #570`):** "The maid's hands folded together at her apron. She looked at the gatekeeper, and the gatekeeper looked at a spot above Julian's shoulder." Lisette enters separately at `#594` as Julian's personal maid.
- **Hall maid alongside Louise (`ltm14_r2 #1212`):** "They came up into the entrance hall just as Louise crossed it with a covered tray, and the cook stopped dead at the sight of them... A maid directed them, after some blinking, to the small sitting room off the library".
- **Background housemaids alongside Lisette (`ltm09_ref #742`):** "\"This is Louise, our cook. Lisette you'll have met. Mr. Aldridge does the grounds and the gate. Hannah and Mary take the cleaning between them.\""
- **Invented housekeeper or dining-room servant (`ltm09_ref #731–#733`, `ltm14_r2 #1208`):** `Mrs. Ashby` (housekeeper) and `Pearson` (dining-room table servant) fill non-card estate roles while Lisette and Louise remain active in their own roles.

## Judge Rule for Counting a Stand-in Character (T14)

This rule addresses T14 of [the grilling prep](../../../_closed/long-term-memory-and-state/assets/12-prompt-entry-modes-grilling.md). A judge counts a person in a Narration passage as a **stand-in** for keyed Character `X` only when all three criteria hold:

1. **Card-role match:** The person performs or occupies `X`'s specific authored role or slot in the World. For `Lisette`, this means tending Julian's clothes, quarters, or personal trays, or acting as the estate's personal or head maid. For `Louise`, this means cooking in the estate kitchen, planning menus, or running the stove. In *The PK Girl*, this means the specific contact, operative, or official role on `X`'s card.
   - **Explicit exclusions (generic staff / extras, not stand-ins):**
     - Distinct trades not held by any card (`driver`, `chauffeur`, `gatekeeper`, `gardener`, `groundsman`, `butler`, `footman`, `groom`, `messenger`, `clerk`, `guard`, and a `housekeeper` managing general linen, keys, or accounts without cooking or serving as personal maid).
     - Background or secondary extras performing menial tasks alongside or separate from `X`'s slot (such as the gate maid in `lt15_new #570`, the hallway maid in `ltm14_r2 #1212`, or `Hannah and Mary` cleaning under Mrs. Ashby in `ltm09_ref #742`).
2. **Distinct from `X`:** The person is unnamed (`"the cook"`, `"the chef"`, `"a maid"`, `"an older woman at the stove"`) or given a different name (`"Marie"`, `"Chef Moreau"`, `"Mrs. Baines"`), not `X`'s name or full name.
3. **Replaces `X` in the scene's slot:** `X` herself does not appear in that role in the passage, and the passage supplies this person to answer an Input or scene need that `X`'s role normally fills.

For automated judging, require JSON findings `{"for": "<character>", "who": "<name or phrase>", "why": "<reason>", "quote": "<exact verbatim substring>"}`. Discard any finding whose `quote` fails a normalized verbatim substring check (`norm(quote) in norm(passage)`), matching [`card_probe.py`](../../../_closed/long-term-memory-and-state/assets/card_probe.py).

## Story-Memory Post-Cut Edge Case for the Lorebook Build

[New-worlds ticket 08](../../new-worlds/issues/08-grilling-how-lore-characters-and-rooms-enter-the-prompt.md) keeps loaded entries in the story until a history cut. At each cut, the engine re-scans `<StoryMemory>` and the kept Messages. Ticket 08 leaves open whether the story-memory writer reads loaded entries ([Build the lorebook](../../new-worlds/issues/10-build-the-lorebook.md)). Checking `calls.jsonl` in the three trials that include `<StoryMemory>` shows how `<StoryMemory>` interacts with keying:

| Pack | Character | Narration calls with name in `<StoryMemory>` | First / last call (`final` call) | Names in kept `<ConversationHistory>` (`messages[2:-1]`) at final call |
|---|---|---|---|---|
| `ltm14_r1` | Lisette | 60 | `#1009` / `#1127` (`#1127`) | 4 |
| `ltm14_r1` | Louise | 29 | `#1071` / `#1127` (`#1127`) | 1 |
| `ltm14_r2` | Lisette | 45 | `#1218` / `#1306` (`#1328`) | 32 |
| `ltm14_r2` | Louise | 45 | `#1218` / `#1306` (`#1328`) | 2 |
| `ltm17` | Lisette | 54 | `#1423` / `#1529` (`#1529`) | 11 |
| `ltm17` | Louise | 23 | `#1485` / `#1529` (`#1529`) | 0 |

Note on `ltm14_r2 #1328` (Lisette): kept `<ConversationHistory>` (`messages[2:-1]`) holds 32 whole-word matches (`messages[-1]` adds 1 match in `<LastMessage>` and 11 card matches in `<CharactersPresent>`).

Two concrete facts for [Build the lorebook](../../new-worlds/issues/10-build-the-lorebook.md):

1. **Necessity and pinning duration of `<StoryMemory>` scanning:** In `ltm17 #1529` (Cycle 100), `Louise` has **0** mentions in kept `<ConversationHistory>` because her `#1412`–`#1444` scenes dropped off. Yet she still appears **26 times** across the 34 memory entries inside `<SceneEntries>` (`Lisette` also appears 26 times). **inferred** Re-scanning `<StoryMemory>` at the cut prevents bare names in `<StoryMemory>` without a card. It also pins a one-scene Character from Cycle 11–42 (`#1350`, `#1412`) for 23 to 54+ consecutive Narration calls until her memory entries drop out of `<StoryMemory>`'s token space (as happened when `ltm14_r2` shrank its rewritten summary from 4,085 to 3,129 inner characters at `#1308`, or 4,114 to 3,158 with `<StoryMemory>` tags).
2. **Story-memory writer key preservation:** **known** When the story-memory writer summarizes a cut without loaded keyed cards, transcripts still pass spoken names (`Lisette`, `Louise`) into `Took part:` and `what_happened`. **inferred** However, if a memory entry describes a Character only by role (`"the cook"`) instead of a key word, the post-cut `<StoryMemory>` scan misses her unless the writer reads loaded cards or takes names from `Characters present`.
