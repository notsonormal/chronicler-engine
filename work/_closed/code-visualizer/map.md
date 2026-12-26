# Map: Code visualizer

Labels: wayfinder:map
Status: closed

## Destination

The owner has one small multi-view local app in `/workspace/code-map` combining three deterministic views — **Package Map** (structure), **Live Trace** (`UI -> HTTP -> SQLite -> UI`), and **State Models** (TLC-verified TLA+ diagrams) — behind one switcher with a shared Claude chat sidebar, and the rejected call-stack prototypes and automated benchmark are retired ([ticket 23](issues/23-build-multi-view-app.md)).

## Where this stands

Updated 2026-12-24 after a fresh review, owner discussion, and building `package-map`. Where this section and the older `## Notes` differ, this section is newer. Claims are marked K (known), I (inferred) or G (guessed).

**In short:** done (2026-12-24). The effort shifted from "pick one winner via an automated diff-quiz benchmark" to **one small multi-view local app** (`/workspace/code-map@84ee3d5`, `node app/start.mjs`, port `19446`) combining three deterministic views behind one switcher with a shared Claude chat sidebar (K). The 10 rejected call-stack prototypes and automated screenshot benchmark (`test/`) are retired (K).

- **View 1 — Structure ([Hexagonal package map](issues/21-prototype-package-map.md)):** Built and kept as it stands (`/workspace/code-map@bc25c3b`, port `19446`, on `chronicler-engine-go@ad4735d`). Shows real Go packages, hexagonal layers, docked `Driven Ports`, nested `Shared Inner Core` (`domain`), 100% of real `package.imports` (no `implied()` edge deletion), separate `Interface bindings`, package/edge symbol inspector, and open Claude chat. In minutes of use it surfaced two real structural smells in the Go repo: flat 18-package sprawl in `internal/application/`, and `server`/`render` importing driven `ports` only for shared sentinel errors and `ports.TextCheckResult` (K).
- **View 2 — Live boundary trace ([Live boundary trace](issues/22-prototype-live-trace.md)):** Built and accepted as a first draft (`/workspace/code-map@b142427`, port `19445`, plain un-instrumented `chronicler-engine-go@ad4735d`). Keeps the compelling part of `live-story` (clicking the real running dashboard) while dropping fine-grained call stacks completely — showing deterministic **UI control -> HTTP requests (`X-Revision`, `GET /screen?parts=...`) -> real SQLite before/after row & JSON diffs -> updated UI parts**, a live 20-table DB browser, and the open Claude chat sidebar (K).
- **View 3 — Behavioral / state models:** The owner already gets strong systemic behavioral clarity from the TLC-verified TLA+ diagrams (`docs/diagrams/` in `chronicler-engine-go`, such as `d1_job_busy_state.md` and `screen_sync_state.md`), which complement code-derived structural and runtime boundary views (K).

### Earlier history (2026-12-22 to 2026-12-23)

Written after the owner used the first two benchmark picks (`review` and `live-story`) on 2026-12-23. Kept for context.

### What the owner said

His words, in the order he said them. The first four are from Pi session `01a29b72-94a2-731b-bbd7-99f14e38c0f6`, before the map.

1. The start of the idea: "You would point it at the code, and it would basically show you all the top-level classes. You could click down on them, and it would show you the call graph." A generated HTML page is "just a reading of the code, not a dive into the code".
2. The chat: he clicks on something and says "explain this", or Claude explains with the picture: "select different parts, color things, draw on things, and highlight things". He gave Lavish as the model for this, with a choice of model and effort level.
3. The purpose: "It's not like I don't understand the code, so you need to quiz me". He wants to see the high-level design of the code "to make sure it is aligned with my understanding", and to keep that understanding while the code changes. A diff between versions is one useful part of that.
4. "An actual view of the actual classes and functions [...] and how everything actually connects to each other. So it shouldn't be built based on the documentation or the design".
5. After he used the two picks: "review" is "not useful at all" and "super super detailed", and it is easier to open the project and read the code. Its sections "what is useful" and "what has changed" seem meaningless. "Live story" is "a bit interesting".
6. The work "hyperfocused on the changes and change diff". The other prototypes were dropped without a word to him, and so was the AI chat.
7. The scores do not matter: "what's important is whether they are useful for me".
8. The main problem: the pages use the call stack, so they show too much detail. That is "a slightly uglier and worse way" to navigate the code than an IDE. This holds for every prototype, and less for "live story".
9. A page made from the app's saved data (what the Narrator was given, what the Quantifier decided, what changed in the Game) made no sense to him. That idea is dropped.
10. The other tools read the code and let an LLM generate the picture from it. He does not want that.

### What the coordinator thinks

- **The rule of the map led to the wrong level** (I). "Every box is a real package, type or function" stops invented pictures, and that part is right. But every builder read it as "show the functions and their calls". So eight prototypes were eight layouts of one list of calls.
- **An IDE shows one place at a time** (I). A picture is worth having only when it shows the whole shape at once. One Send makes about 3,200 calls (K), and a screen holds a few dozen boxes (G). So the picture cannot be made of calls.
- **An LLM may choose where to look, and never what exists** (I). This joins points 2, 4 and 10: a program draws the parts and the connections, and Claude only selects, colours and marks them. The chat commands of the prototypes already work this way.
- **The first tool should have been tried on the owner's code before anything was built** (I). No existing tool except `go-callvis` was run on the Go app.
- **The test measured the wrong thing** (K). It measured how fast a model finds an answer. It did not see false statements, and it did not see that the owner has no use for the pages. Do not use it to choose a direction.
- **Task 1 (what did this branch change) took over** (K). Every prototype except the zoomable map opened on a comparison and could not show the app by itself. A change makes sense only on top of a picture that the owner already knows (I).

### The idea that is not tested

Show the shape of the app: its parts, and which part calls which. Opening a part shows its classes, and then their functions. Reading code stays in the IDE. A branch shows as a change of the shape. Claude marks things on the picture from the chat beside it.

It has not been drawn. The cheapest test is one page with today's app and one large merge marked on it, without a chat. If it neither confirms nor corrects what the owner has in his head, drop the idea.

What was measured, all with a program and no LLM (K, [script](assets/shape-measurement/shape.py.txt), Go `3a65cc7`):

- **Classes are too thin as the top level in Go.** 27 classes do the work: structs with methods that hold an interface or another such class. They hold 8,552 of 23,960 lines in functions, 36%. The prompt and the Game rules, for example, are mostly plain functions. So the top level is the package, with its classes and loose functions inside.
- **The app has 38 packages and 140 connections between them.** 41 connections stay when a line is left out because a longer route already joins its two ends. Without `internal/domain`, there are 29 packages and 73 connections.
- **One Send** (`346d68d`) runs 386 functions, and these belong to 21 packages.
- **The merge `f4670ce`** (155 files, +4,710 and −3,906 lines) becomes four statements. The web server no longer calls the storage code directly: `expandUser` in `action.go` did. Start-up wiring moved from `bootstrap` to the new package `wiring`. `jobsteps` replaced `jobbridge`. The package `errtext` is new.
- **The merges `5e63213` and `3a65cc7` barely touch the shape:** one new connection and none.

Limits and traps:

- The shape shows structure and not behaviour. A changed rule inside one part shows only as "this part changed".
- The lines that are left out matter. The lost connection from the web server to storage is one that a longer route also joins, so a view must compare all connections and always draw a changed one.
- Two pairs of packages call each other: `httpkit` with `server`, and `calls` with `jobsteps`. In such a loop, one new connection changes which lines are left out: 45 lines at `17f3ecc` and 41 at `3a65cc7`. The rule needs a fix for loops before a picture can stay stable.
- Leave out the package initializers that Go generates. They add false connections, such as `markdown` to `jobsteps`. Treat a call into a function literal as a callback, or the arrows point the wrong way.
- A call through an interface counts as a connection to the real type behind it. So `catalogue` shows a line to `sqlite`, although its code names only `ports.Store`.

### Questions for the owner

- Is the package the right top level, or does he think of the app in other parts?
- Does he want a change view at all, or first only the app as it is?
- When did he last feel out of touch with the code, and what did he want to find out? He was asked this and has not answered.

### Other tools

From the first conversation, with what each lacks. K from their READMEs; only `go-callvis` was run. More tools are in the [report](assets/existing-tools-report.md).

| Tool | What it does | What it lacks |
| --- | --- | --- |
| [Lavish](https://github.com/kunchenguid/lavish-axi) | Click a part of a page and tell the agent what to change. The owner's own example | Knows nothing about code |
| [CodeBoarding](https://codeboarding.org) | A map of components that opens up, and the components that a pull request changes. Reads Go | Static analysis finds the relations, but an LLM groups and names the components |
| [Archify](https://archify.si/gallery) | Interactive diagrams, also of a pull request | An LLM writes the diagram |
| [Windsurf Codemaps](https://cognition.com/blog/codemaps) | A map for one question, linked to the code | An LLM chooses the content, and it works only in their editor |
| [Helios](https://github.com/OYGUS/Helios) | A desktop map from real imports, which the user can draw on | Does not read Go |
| [code-review-graph](https://github.com/tirth8205/code-review-graph) | A graph of what a change can break | Made for AI tools, and it marks too much |

Ten early sketches are in the same Pi session: Ride-along, Fog of war, Control tower, You draw it, Tug, Reroll, Power cut, Life of a thing, Interview the cast, and The score. The owner rejected the ones that work as a quiz or a game.

### What exists and can be used again

All in `/workspace/code-map`, which is local only.

- **The index, the comparison of two commits and the recorder of real requests** work and are checked against `gopls`. They do not depend on any page. `node prepare.mjs <commit> [--live]` prepares a commit.
- **The chat sidebar** (`lib/chat/`) runs a Pi session that can read only the indexed commit and can highlight, mark a path and attach notes. It has no login.
- **Live story** (port 19447, `node prototypes/live-story/start.mjs`) was changed after the owner's comments. It opens on the app alone, with the chat open, and the chat now knows what he clicked. Before that, the chat was not connected to the page, although the coordinator had said that it worked.
- **The recorder** knows the calls and their times, and not the values. The app itself saves each prompt and reply in `llm_messages` and the state of each Swipe in `swipes.state`.
- **The results page** (port 19449) is out of date. It still recommends the two picks.
- **The hidden questions are used up.** The second set gave 100% right for both picks and for the plain diff page, in 4 (review), 5 (live story) and 11 actions (plain diff page).

## Notes

- **Origin (owner, 2026-12-22).** He knows the code in general and wants to keep that knowledge current while agents change it. A generated explanation page is only a reading of the code. He wants to see the actual types and functions and how they connect, starting from an HTTP request or a UI control and going down to the data layer, and to see how a branch changed them. He is busy over Christmas and has spare usage, so the work runs without him and he gets the results.
- **The rule of the map: the code is the only source of the view.** This rule set the wrong level: see [What the coordinator thinks](#what-the-coordinator-thinks). Every box is a real package, type or function, and every line is a real connection. Nothing comes from docs, and no model invents a box, a line or a group. An agent may highlight, focus and attach notes, and the page shows a note as a note.
- **Rejected by the owner:** quizzes, games, hidden code, and a design picture drafted from the architecture docs.
- **Owner decisions, 2026-12-22.**
  - The end is Option C: all rough prototypes, plus the best two improved.
  - He leans towards two sections: the visualization, and an AI chat sidebar like the one in Visual Studio Code. He wants to see how a working version looks and feels, and the visualization in that first version does not matter. It is not the final version he wants. Prototypes are completely free in form, even if the chat window is thrown away.
  - All four tasks of the test count, and task 1 counts most: (1) what did this branch change, and which requests does it affect; (2) where does this UI control or request end up; (3) who uses this function or type, and what would a change to it touch; (4) what is newly connected, or no longer connected, since last week.
  - All views get a prototype: request tree, zoomable map, three columns, recorded run, change view, live page, and two free slots.
- **No owner in the loop.** The prototype tickets run without the owner, by his decision. This overrides the rule of `/wayfinder` that a prototype ticket needs him. Only ticket 17 needs him. Settle a question that comes up by the rule of the map and the four tasks, and write the choice in the Answer.
- **Models: Anthropic only** (owner): `anthropic/claude-opus-5-6`, `anthropic/claude-sonnet-5-6` and `anthropic/claude-haiku-5-5`. Opus coordinates and reviews, Sonnet builds, Sonnet or Haiku tests. The roles `implementer`, `researcher`, `scout` and `second-opinion` default to other providers, so use `strong-implementer` and `reviewer`, or pass `model`.
- **Usage.** The owner allows the whole 7-day limit. On 2026-12-22 it was at 12 % and resets on 2026-12-28 at about 07:00 UTC. He also holds one full reset that expires on 2026-12-25 at 07:59 UTC, and only he can apply it. The `rate-limit-wait` extension waits out the 5-hour limit. At the 7-day limit the run ends, so keep the map and the tickets current enough for a new session to continue from them.
- **Where the code lives.** A new local git repository, `/workspace/code-map`, with nothing on GitHub until the owner has seen it. Commit there freely. Each prototype has its own folder, `prototypes/<name>/`, with one start command.
- **Never change `/workspace/chronicler-engine-go`.** Clone it into the git-ignored `cache/` of `/workspace/code-map`, and check out, build or instrument only the clone.
- **Toolchain.** `export PATH=$HOME/.local/share/mise/installs/go/1.27.5/bin:$PATH`. Node 24 is on `PATH`. Playwright's headless Chromium is in `~/.cache/ms-playwright`, and Chrome is at `/usr/bin/google-chrome`.
- **The machine is shared.** It has a 3-CPU quota and an 8 GiB memory cap, and the [Go gate speed map](../../_closed/go-gate-speed/map.md) takes timing measurements on it. Run one heavy job at a time. Run each index build and Go build inside the gate slot (`python3 scripts/gate_slot.py --label code-map -- <command>` in the Go repo), and each browser run inside the browser slot (`scripts/browser_slot.py`, same form). The slots wait while a measurement holds them. Release a slot between runs.
- **Ports.** Serve on `19440`-`19449`, bound to `0.0.0.0`. Record each port in the README of `/workspace/code-map`.
- **What the first test proved** [K, 2026-12-22, [script](assets/call-graph-spike/main.go.txt)]. `golang.org/x/tools` (`go/packages`, `go/ssa`, `callgraph/vta`) builds the call graph of the whole app in 18 to 28 s. At Go `346d68d` it finds 1,783 functions and 5,176 calls between them, and it follows a call through an interface to the real type. Five older commits also index. Four lessons:
  - Go's generated wrapper functions have no package. A filter by package drops them, and then no path reaches SQLite. The script's `pkgOf` handles this.
  - Calls to `error.Error()` and to the response writers fill the tree with noise. Hide them by default.
  - The graph shows what *can* be called. `POST /action` can reach about 900 functions, and under `Engine.prepare` it lists callbacks that belong to other requests. Mark such a call as possible.
  - The routes are a table in `internal/adapters/http/server/routes.go`, and 66 `hx-get` or `hx-post` attributes in `assets/index.html` and `internal/adapters/http/render/templates/` name the request of each control.
- **Other tools seen** [K, READMEs only]: CodeBoarding, code-review-graph, Helios, Archify, Windsurf Codemaps, and Lavish. None combines a map drawn only from code with an agent that points at it.
- **The Answer of a prototype ticket** gives: the commit in `/workspace/code-map`, the start command and URL, two or three screenshots in `assets/`, the scores, what worked, what did not, and what is worth taking into another prototype.
- **Evidence** goes in `~/.local/share/chronicler-evidence/code-visualizer/`. Mark claims known, inferred or guessed.
- **All builders follow one brief**, `/workspace/code-map/prototypes/BRIEF.md`: the same requirements, the same number of scored runs, and no look at the questions.
- **Builds may start before the test** (coordinator, 2026-12-22). Tickets 07 to 13 need [ticket 04](issues/04-task-build-the-test.md) only for their scores, so a build can start before it is resolved. A prototype ticket still resolves only with its scores.
- **Order.** The first working version comes early, so that the owner can try it before Christmas if he has a moment. Then the prototypes, one or two at a time.
- **Skills:** `/prototype` (its cap on variants does not apply here), `/divergence` for the free slots, `/chronicler-ui-investigator` for the live page.

## Decisions so far

<!-- one line per closed ticket -->

- [Build the code index](issues/01-task-build-the-code-index.md) — `codemap index <commit>` writes one JSON file per commit in 28 to 50 s; it agrees with `gopls` and with the app's own route list on all ten test commits; its weakness is functions passed as parameters, which make a request look wider than it is, and ticket 02 fixes that first.
- [Build the test that scores a prototype](issues/04-task-build-the-test.md) — `node test/run.mjs <name>`: a screenshot-only Sonnet tester answers 20 questions 3 times (working set), and 12 harder ones (hard set). A plain diff page gets 100 % right on the first in 16.5 actions and 91 % on the second, so the hard set decides about right answers and the first about speed.
- [Compare two commits in the index](issues/02-task-compare-two-indexes.md) — `codemap diff <old> <new>` lists every added, removed, changed and moved item and the requests it affects; an independent check passes on all four merges; a precise graph per request cut the median reach from 374 to 74.5 functions; a change in shared code marks all 84 requests, so a view must separate shared from specific changes.
- [First working version with an AI chat sidebar](issues/03-prototype-first-working-version.md) — it works on port 19441: requests, call tree, source and a Pi chat that highlights and annotates the view; the chat can read only the indexed commit; there is no login.
- [Record the path of real requests](issues/05-task-record-real-requests.md) — 17 requests recorded on three commits without a change to the Go repo; the index missed no recorded call; 94 % of the calls of `POST /action` happen after its answer.
- [Learn from tools that draw code](issues/06-research-learn-from-existing-tools.md) — never draw the whole graph; a plain call tree saved no time in a study, but always-visible callers and callees did, and so did one path with a choice at each step; show direct, possible and recorded calls differently; for a change, order by connection with the diff beside it ([report](assets/existing-tools-report.md)).
- [Request tree](issues/07-prototype-request-tree.md) — readable for one request, because it folds what ends in no effect; weak for a large branch and for new or lost connections; below the plain diff page on hard questions (76 % against 91 %).
- [Zoomable map](issues/08-prototype-zoomable-map.md) — one fixed place for every function, a good overview at one glance, but the lowest score on hard questions (71 %); its value would come from months of use, which the test cannot measure.
- [Three columns](issues/09-prototype-three-columns.md) — a calm page for a single function (95 % right within 5 actions), without a good form for a whole branch (78 % on hard questions).
- [Recorded run](issues/10-prototype-recorded-run.md) — the 3,195 calls of `POST /action` as 28 steps in the order of time; the only view that shows the order of time, but only 17 of 84 requests are recorded (89 % on hard questions).
- [Change view](issues/11-prototype-change-view.md) — the clearest page for "what did this branch change": 100 % right on both sets; the plain diff page gets 100 % and 91 %, and needs five times as many actions on the first set. The lead on the hard set is inside the spread.
- [Live page](issues/12-prototype-live-page.md) — a click in the running dashboard shows its code; the best entrance from a button (hard questions of task 2: 100 % in 10 actions), weak for the change of a branch.
- [Two free slots](issues/13-prototype-two-free-slots.md) — "unrolled request", a request as one long text with the diff inside, gets 100 % on both sets; "matrix", all requests against all changes, gets 100 % and 87 % and is the fastest for "who uses this".
- [Compare the prototypes and pick two](issues/14-task-compare-the-prototypes-and-pick-two.md) — "review" (change view plus the continuous change text of unrolled request) and "live story" (a click in the running dashboard shows the recorded story of its request); on hard questions no prototype beats a plain diff page beyond the spread, and only two have every answer right.
- [Build the first pick: review](issues/18-prototype-first-pick-review.md) — the whole change of a branch as one text, request by request, with a counter of what was read; it reads faster than change view, but its first version lost the quick way to where a request ends.
- [Build the second pick: live story](issues/19-prototype-second-pick-live-story.md) — a click in the running dashboard shows its story from page to database in one to five chapters; the clearest picture of one request, and weak as a review of a branch.
- [Write fresh questions, and count changes in one way](issues/20-task-fresh-questions-and-one-way-to-count.md) — a second hard set on `134b89b` separates views by actions only; `lib/` now defines what a change is and when it belongs to a request.
- [Improve the first pick](issues/15-task-improve-the-first-pick.md) — stopped: the owner finds "review" not useful at all.
- [Improve the second pick](issues/16-task-improve-the-second-pick.md) — stopped: the owner finds "live story" a bit interesting, but it still shows a list of calls.
- [Hexagonal package map](issues/21-prototype-package-map.md) — kept as View 1 (Structure) at `/workspace/code-map@bc25c3b` (port `19446`): real Go packages, hexagonal layout, 100% of real imports (no edge deletion), docked `Driven Ports`, nested `Domain` core, edge symbol inspector, and open Claude chat; immediately surfaced `application/` sprawl and HTTP->`ports` error-sentinel coupling.
- [Live boundary trace](issues/22-prototype-live-trace.md) — accepted as first draft of View 2 (Live boundary trace) at `/workspace/code-map@b142427` (port `19445`): live mock-LLM dashboard, zero call-stack dumps, UI trigger -> HTTP (`X-Revision`, `GET /screen`) -> read-only SQLite row/JSON diffs & live DB browser -> updated UI part highlights, plus open Claude chat.
- [Choose the direction](issues/17-grilling-choose-the-direction.md) — owner chose Option 2: wrap Package Map, Live Trace, and State Models (TLA+ diagrams) into one multi-view local app on one port and retire the 10 call-stack prototypes and automated benchmark.
- [Build the unified multi-view app](issues/23-build-multi-view-app.md) — built in `/workspace/code-map@32471ac` and cleaned up in `@84ee3d5` (`node app/start.mjs`, port `19446`): Package Map, lazy Live Trace, offline State Models (`docs/diagrams/`), unified Claude chat, updated `prepare.mjs`, and retired old prototypes/benchmark; Go tests, backend verification, and 3-tab Playwright checks all pass.

## Not yet specified

- **Post-use additions.** After using the unified multi-view app in real work, decide whether to add a lightweight structural branch-delta overlay on Package Map or a dedicated SQLite schema/ownership view.
- **Use in the daily work.** For example, opening the unified app after an agent finishes a branch.

## Out of scope

- **The Rust code of Chronicler Engine.** The Go version replaces it (owner, 2026-12-22).
- **Other languages and other projects.** They matter only after a direction is chosen.
- **Explanations inside Pi's terminal.** The [Pi Explain Panel map](../../wayfinder-maps/pi-explain/map.md) covers them.
