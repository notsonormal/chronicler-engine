# Map: Code visualizer

Labels: wayfinder:map
Status: open

## Destination

The owner has one results page and can choose a direction from it. The page shows every prototype of a tool that draws the real Go code of Chronicler Engine, with its scores and screenshots, and links to each running prototype. The best two prototypes are improved until the owner can use them on a real branch. The map ends when the owner chooses what to keep ([ticket 17](issues/17-grilling-choose-the-direction.md)).

## Notes

- **Origin (owner, 2026-12-22).** He knows the code in general and wants to keep that knowledge current while agents change it. A generated explanation page is only a reading of the code. He wants to see the actual types and functions and how they connect, starting from an HTTP request or a UI control and going down to the data layer, and to see how a branch changed them. He is busy over Christmas and has spare usage, so the work runs without him and he gets the results.
- **The rule of the map: the code is the only source of the view.** Every box is a real package, type or function, and every line is a real connection. Nothing comes from docs, and no model invents a box, a line or a group. An agent may highlight, focus and attach notes, and the page shows a note as a note.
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

## Not yet specified

- **The real tool.** What gets built properly, in which repository, and with what tests. It depends on the choice in [ticket 17](issues/17-grilling-choose-the-direction.md).
- **Use in the daily work.** For example, a link to the change view when an agent finishes a branch.

## Out of scope

- **The Rust code of Chronicler Engine.** The Go version replaces it (owner, 2026-12-22).
- **Other languages and other projects.** They matter only after a direction is chosen.
- **Explanations inside Pi's terminal.** The [Pi Explain Panel map](../pi-explain/map.md) covers them.
