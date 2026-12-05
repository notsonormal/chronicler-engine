# Memory view prototype

PROTOTYPE, throwaway. It belongs to [Decide the memory view of the dashboard](../../issues/19-memory-view.md). Delete this folder when the build ticket of the memory view lands.

## The question

How does a person read, edit and keep a memory entry in the dashboard, and where does the view live? The prototype shows four answers side by side, so that the owner can react to them. The owner questions below are what a build ticket needs.

Plan line: four variants of the memory view, switchable by `?variant=A|B|C|D`, as a static page on the dashboard's real stylesheet, filled with the entries of the ticket 17 check trial.

## How to open it

From the repository root:

```
python3 -m webbrowser "file://$PWD/work/wayfinder-maps/long-term-memory-and-state/assets/memory-view-prototype/index.html?variant=A"
```

The floating bar at the bottom switches the variant (the arrow buttons, or the left and right arrow keys). It also switches the keep rule ("counts in the space" or "extra space") and a demo state that keeps `#1329–#1336` and edits `#1423`. Keep, Edit and Save work in the page, in memory only, and a reload forgets them. Other URL parameters: `keep=outside`, `demo=1`, `sel=<first Message id>` (the selected entry in B and C), `open=<first Message id>` (the edit of that entry) and `open=cut<Message id>` (variant D's list of one cut).

The page needs no server. It links `assets/styles.css`, `worlds.css` and `games.css` of the repository by relative path, and the room picture from `data/images/`.

## The data (known, except where marked)

- **The entries.** The 36 entries of the 10 good writer calls of the ticket 17 check trial, word for word, from [`writer-calls.jsonl`](../scene-entries-build/writer-calls.jsonl). The two failed tries (2832, 2833) are left out, as the engine left them out.
- **Written with.** The Message whose Swipe holds each entry: `#1423`, `#1445`, `#1465`, `#1485` and `#1510`, from the "Scene entries written here" lines of the trial pack (`~/.local/share/chronicler-evidence/long-term-memory-and-state/ltm17/redmist_julian/trial-1/pack.md`, read only).
- **The split.** 34 of 36 entries in the prompt. The last narrator call of the trial (call 3058) holds 34 entries in its `<SceneEntries>` block, starting at `#1340`. So `#1329–#1336` and `#1337–#1339` left the prompt.
- **The sizes (inferred).** The token count of each entry is its prompt text in characters divided by 4, scaled so that the 36 entries sum to the pack's "~8039 tokens" after the last cut. The space (about 7,869 tokens, Opening included) is set between the sizes of 34 and 35 newest entries, so that the trial's split comes out. The real space of that call is not recorded in the pack.
- **The story log.** The newest 50 Messages (`#1480` to `#1529`), the story window that the dashboard shows (`STORY_WINDOW_SIZE`). Room headers come from the Swipe states.
- **The demo edit (made up).** `#1423` names only Louise under "Took part", although its Message answers Julian's input. The writer missed him. The demo edit adds him, as a person would.

`make_data.py` writes `data.js` from these sources.

## The variants

| Id | Name | Where it lives | Read | Edit | Keep | Left the prompt |
|---|---|---|---|---|---|---|
| A | Memory tab | A new top-level tab beside Game | One short row per entry, oldest first, the Opening on top | The edit dialog of the shell | A Keep button on each row | Dashed, dimmed rows above one divider line |
| B | Memory rail beside the story | A column in the Game tab, between the story log and the visual sidebar | Compact items, newest first; a click opens the full text | Inline, inside the rail | A Keep button in the open item | A divider near the bottom of the rail, dimmed items under it |
| C | Space map | The Memory tab, as a map of the prompt block | A timeline by story time, and the selected entry in full | The edit dialog; a Versions list beside the entry | A Keep button with a line that says what leaves | Hatched blocks outside the space bar |
| D | On the Message that wrote them | A chip on the story-log Message whose Swipe holds the entries, and a header button | A dialog with the entries of one cut, and buttons for the other cuts | The edit dialog | A Keep button in the dialog | A label in the dialog, and a count on the chip |

## The screenshots

All at 1440x900, headless Chrome, `preferredColorScheme` light. The dashboard has only a dark theme (`assets/styles.css` sets one dark `:root` and no `prefers-color-scheme` rule), so the light-theme shots are dark.

| Shot | Shows |
|---|---|
| [A-memory-tab](shots/A-memory-tab.png) | The Memory tab: the Opening, the 2 entries that left the prompt, the divider, then the entries in the prompt with Keep and Edit |
| [A-demo-keep-edit](shots/A-demo-keep-edit.png) | Keeping `#1329–#1336` pushes `#1340–#1344` out: still 34 of 36 |
| [A-demo-edit-dialog](shots/A-demo-edit-dialog.png) | The edit dialog of `#1423` with the person's edit, and "Use the writer's text" |
| [B-memory-rail](shots/B-memory-rail.png) | The rail beside the story log, newest entry open |
| [B-demo-inline-edit](shots/B-demo-inline-edit.png) | The inline edit of `#1423` inside the rail |
| [C-space-map](shots/C-space-map.png) | The space bar, the timeline, and the left entry `#1337–#1339` with "Keeping it brings it back; `#1340–#1344` leaves" |
| [C-demo-versions](shots/C-demo-versions.png) | `#1423` with two versions: the writer's and the person's edit |
| [C-demo-keep-extra-space](shots/C-demo-keep-extra-space.png) | The other keep rule: the kept entry sits beyond the space, 35 of 36 in the prompt, and the prompt grows by its size |
| [D-on-the-message](shots/D-on-the-message.png) | The chip "9 memory entries written here" on `#1510` in the story log |
| [D-demo-cut-dialog](shots/D-demo-cut-dialog.png) | The dialog of the cut of `#1423`, which the story log cannot reach |

## What the prototype showed (inferred, from building it)

- **D cannot reach most cuts.** Three of the five Messages that hold entries (`#1423`, `#1445`, `#1465`) are older than the 50 Messages of the story window. So D needs a second way in, and the scroll-back of the story log is out of scope for this map.
- **B costs a second draft inside a part.** The inline Message edit is the one draft inside a part today, and it needs its own list of rules (`docs/diataxis/explanation/dashboard_design.md`, "A draft lives outside the screen"). B's inline edit would add a second one. B also squeezes the story log and the visual sidebar, and the left entries sit at the bottom, out of sight.
- **A and C follow the dashboard's rules.** A list sends short rows, the full item and the form open in the edit dialog, and no load meets a draft.
- **Keep is easier to judge with its effect beside it.** C's line "To make room, `#1340–#1344` leaves the prompt" answers the keep question in the view itself.
- **The range of an entry must not change.** The writer's next call starts at the first Message that no entry covers (`HistoryCut::writer_calls`, `first_uncovered`). An edit of `from` or `to` would change what the next cut writes. So the prototype's edit form shows the range as text only.

## Owner questions

Each question is in the result of ticket 19 for the coordinator. The short form:

1. **Where the view lives.** Recommended: A, a Memory tab beside Game, for the active Game, with C's "what leaves" line and Versions list in it.
2. **What an edit is.** Recommended: a new version beside the writer's version; the prompt shows the newest; "Use the writer's text" returns to it; the range stays fixed.
3. **What keep does to the space.** Recommended: a kept entry counts in the list's space and stays in story order, so the oldest unkept entries leave sooner; a keep that would fill the space with kept entries alone is refused.
4. **How a left entry shows.** Recommended: in place, dimmed and dashed, with the label "Left the prompt", below one divider, and "34 of 36 in the prompt" at the top.
5. **An edit on a Retry or a swipe switch.** Recommended: the edit and the keep belong to the entry, so to the Swipe that holds it; a Retry of that Message shows the new Swipe's own entries; a switch back shows the edit again.
6. **Which version the next writer call reads.** Recommended: the version the prompt shows.
7. **The Opening in the view.** Recommended: shown first, read only, marked "Always in the prompt".
8. **A failed writer call.** Recommended: a row "Not written yet" for Messages that left the history with no entry, until the next cut writes them.
9. **A way to drop an entry from the prompt.** Recommended: not now; the rule names keep and edit only.
10. **An entry whose Messages a person edited later.** Recommended: no mark in the first build; it stays with the open item "An edit of an older Message".
11. **A keep or an edit while a Job runs.** Recommended: refused while the Game is busy, as every other write is.

## Notes

- The map Notes name `/impeccable` for the dashboard. It is not installed in this repository, so the prototype follows `docs/diataxis/explanation/dashboard_design.md` and `docs/diataxis/reference/frontend/dashboard.md` instead.
- The page uses the dashboard's real stylesheet and copies the markup of the story log, the visual sidebar, the action area and the edit dialog from the server templates (`src/adapters/driving/http/templates.rs`). The `mv-` classes in the page are prototype only.
- The floating bar has no production gate, because the engine never serves this page.

## Verdict

Decided by the owner on 2026-12-05. Each question above went as recommended, and each entry also gets "Read its Messages", which opens the Messages it covers, read only. The record is the Answer of [Decide the memory view of the dashboard](../../issues/19-memory-view.md).
