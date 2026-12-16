# Map: Fixes from the UI review of 2026-12-14

Labels: wayfinder:map
Status: closed

## Destination

Every in-scope finding of the 2026-12-14 UI review is fixed on the branch `ui-review-fixes/integration` and merged into `main` with the owner's approval. Or it is handed to another map. Or it is ruled out with its reason (owner, charting, 2026-12-14). The outside check: a fresh agent runs `/chronicler-ui-investigator` again on that branch, with the [review report](assets/review-2026-12-14/report.md) as its checklist. It finds none of the in-scope findings again, and no new P1 or P2 finding.

## Notes

- **Origin (owner, 2026-12-14).** The owner asked for a UI review and a play-through on `main` at `88427bbc`, from a worktree. The agent played about 25 real turns and wrote [the review report](assets/review-2026-12-14/report.md). Its shots are in the same folder. The report is a dated record: do not edit its findings. It holds one update from charting.
- **Scope decisions (owner, charting, 2026-12-14).**
  - (a) Discovery and build stay in this map.
  - (b) The boundary with the [Dashboard design](../../wayfinder-maps/dashboard-design/map.md) map: this map fixes where the screen hides content or names things wrong. The look, the phone layout and the app-wide confirm boxes go to that map.
  - (c) This map decides the save rule of the World editor. It took over issues [The World detail save and the World posture save can overwrite each other](../../issues/closed/16-bug-world-posture-and-detail-saves-can-overwrite-each-other.md) and [The posture tests do not check the request the browser sends](../../issues/closed/51-chore-the-posture-tests-do-not-check-the-request-the-browser-sends.md).
  - (d) The small findings a to e of the report are in scope.
  - (e) One branch, `ui-review-fixes/integration`. The coordinator of `/implement-batch` makes it from `main`, in a worktree at `/workspace/worktrees/chronicler-engine/ui-review-fixes-integration`. Every build ticket lands there. The final review runs on it. Then the agent asks the owner once to merge.
- **Correction (charting, 2026-12-14).** The owner first accepted "fix the portrait clip in this map" on the premise that it was a bug. The layout test shows that it is a tested choice (`check_character_portraits_horizontal_layout` in `tests/browser/stub/layout.rs`). So it moved to [Decide what the visual sidebar shows](../../wayfinder-maps/dashboard-design/issues/08-the-visual-sidebar.md) in Dashboard design.
- **The Rewrite map (known).** The [Rewrite](../../wayfinder-maps/rewrite/map.md) map is open and waits only on the owner's use. The Rewrite panel scroll finding belongs to [Decide when the Rewrite panel shows a new Draft](issues/01-grilling-when-the-screen-follows-new-content.md), not to that map.
- **Probe rules.** Start the probe's own server from a worktree, on its own port and with its own DB. Never point a probe at the live dashboard. The Ollama Connections fail by design in this container.
- **Build tickets.** Write the test first when behaviour changes. A behaviour change edits its spec in `docs/specs/` and its test (`docs/AGENTS.md`, "Direction of edits"). Run `python build.py browser` for any screen change. End with `/simple-after-plan`. Implement the ready build tickets with `/implement-batch`.
- **Skills.** `/chronicler-ui-investigator`, `/grilling`, `/domain-modeling`, `/simple-after-plan`, `/implement-batch`.

## Decisions so far

<!-- the index — one line per closed ticket: enough to judge relevance, then zoom the link for the detail the ticket holds -->

- [Name the /impersonate status and the Story memory Role by their glossary words](issues/04-build-name-the-work-on-screen-by-its-glossary-words.md) resolved (2026-12-15): a new Step with the label "Writing an Impersonate Input…", also in the Autoplay status. The LLM Messages tab shows each Role by its glossary name ("Story memory"). The stored name and the provider session header stay.
- [Show that a Role change saved, and explain an in-use Connection's Delete before the click](issues/05-build-settings-feedback-for-roles-and-connection-delete.md) resolved (2026-12-15): each Role row shows "Saved" through the Text Check mechanism. A Delete that the server would refuse (in use, or the last Connection) is disabled, and its title is the server's refusal sentence. The server refusal stays as the guard.
- [Render Option text like story text, and start the Options label with a capital](issues/06-build-option-text-like-story-text.md) resolved (2026-12-15): an inline renderer keeps emphasis, strong text, strikethrough and code on one line, and Use and Edit send the raw text. The label reads "Options — pick one, or type your own".
- [Decide what the Prompt Presets tab calls the presets that a Narrator Mode starts with](issues/02-grilling-what-the-presets-tab-calls-a-modes-starting-presets.md) resolved (2026-12-15): the Mode badge reads "Novel default" with a "Make Novel default" button, the built-in badge reads "Built-in", and a "Used by this Game" badge marks the active Game's presets. `CONTEXT.md` gains **Mode default**. Build: [Name a Mode's starting presets "Mode default", and show the presets the active Game uses](issues/08-build-mode-default-and-used-by-this-game.md).
- [Decide whether the World editor saves with one Save, like the Game settings dialog](issues/03-grilling-one-save-for-the-world-editor.md) resolved (2026-12-15): one Save through "Update World" for every field, no group heading, and one hint that the three fields set the starting values of new Games. "Posture" leaves the copy, code and specs. Build: [Save the World editor with one Save](issues/09-build-one-save-for-the-world-editor.md), which closes pending issues 16 and 51.
- [Decide when the Rewrite panel shows a new Draft](issues/01-grilling-when-the-screen-follows-new-content.md) resolved (2026-12-15): when a Draft arrives, the panel scrolls the request and the start of the Draft to the top of its view; when a request is sent, the panel scrolls to it. The story log parts of the first version of this ticket went to [The story log reaches the whole story](../../wayfinder-maps/story-log/map.md). Build: [Show a new Draft in the Rewrite panel](issues/10-build-show-a-new-draft-in-the-rewrite-panel.md).
- [Name a Mode's starting presets "Mode default", and show the presets the active Game uses](issues/08-build-mode-default-and-used-by-this-game.md) resolved (2026-12-15): Mode default badges/buttons/tooltips ("Novel default" / "Make Novel default"), "Built-in" badge, "Used by this Game" badge with reload on Game/settings changes, `/prompt-presets/:id/mode-default` route rename, and **Mode default** in `CONTEXT.md`.
- [Show a new Draft in the Rewrite panel](issues/10-build-show-a-new-draft-in-the-rewrite-panel.md) resolved (2026-12-15): `.rewrite-part` scrolls pending requests into view on send/new-Draft arrow/Try again, scrolls new Drafts so the request and start of Draft sit at the top, and leaves scroll untouched on unrelated screen loads.
- [Save the World editor with one Save](issues/09-build-one-save-for-the-world-editor.md) resolved (2026-12-15): Narrator Mode, Perspective, and Tense save with "Update World" (Cancel discards all changes), `/worlds/:key/posture` and "posture" are removed across code/CSS/specs, World save requires all three fields strictly (400 on omitted/unknown), and issues 16 and 51 are closed.
- [Run the UI review again on the branch](issues/07-task-run-the-ui-review-again-on-the-branch.md) resolved (2026-12-15): clean pass on `ui-review-fixes/integration` at `e1b02a01` ([review report](assets/review-2026-12-15/report.md)). All in-scope 2026-12-14 findings verified fixed across ~12 real turns and 20 inspected shots, all 10 screen parts returned 200, 0 console errors, 0 narrow-viewport regressions, and 0 new P1/P2/P3 findings. Ready for final `/simple-after-plan` pass and owner merge approval.

## Not yet specified

- **The record title repeats the Role (2026-12-15, ticket 04 review).** The LLM Messages record title reads "Story memory (Story memory)": the Role, then the call kind. The shape is older than ticket 04 ("Quantifier (Quantifier)"). Possible follow-up: show the call kind only when it differs from the Role name. The header's capital letters (`text-transform: uppercase` on `.llm-message-agent`) are a look choice for [Dashboard design](../../wayfinder-maps/dashboard-design/map.md).

## Out of scope

- **The third portrait is cut off at 1280 px with three Characters.** Handed to [Decide what the visual sidebar shows](../../wayfinder-maps/dashboard-design/issues/08-the-visual-sidebar.md): the layout is a tested choice, and that ticket decides what the sidebar shows.
- **The phone: the story log gets 137 px with Options open, and the Rewrite panel gets 68 px, at 375×812.** Handed to the phone note of the [Dashboard design](../../wayfinder-maps/dashboard-design/map.md) map. The phone layout is out of scope there too, so this stays recorded and not planned.
- **The refused-delete notice in Settings has no warning colour and pushes the tabs down about 32 px.** Handed to [Dashboard design](../../wayfinder-maps/dashboard-design/map.md): it is a look decision.
- **The World editor labels end in colons ("Key:", "Name:").** Handed to [Dashboard design](../../wayfinder-maps/dashboard-design/map.md): it is a look and copy decision for the whole app.
- **The browser's own confirm box** on story-entry delete, Reset game, Connection delete and preset delete. Handed to [Dashboard design](../../wayfinder-maps/dashboard-design/map.md): the app-wide confirm box is a design decision. See also [A screenshot of a native confirm dialog hangs, and the browser notes do not say so](../../wayfinder-maps/retro-issue-bucket/issues/151-native-confirm-dialog-blocks-the-shot.md).
- **The story log follows new content, the Options dock hides the end of the Narration, and the focus jump after a delete.** Handed to the map [The story log reaches the whole story](../../wayfinder-maps/story-log/map.md) (owner, 2026-12-15): the owner asked to rethink the story log as a whole, including which Messages it shows. The Rewrite panel scroll stays here.
- **Findings that other maps already track** are not part of this map: the left-aligned story column, the 768 px sidebar strip and the phone tab bar.
