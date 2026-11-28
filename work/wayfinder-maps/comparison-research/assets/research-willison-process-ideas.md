# Research pack: the process and safety ideas from the Willison comparison

Ticket 04. This pack answers the five process and safety ideas on the vault page
`comparisons/chronicler-engine-vs-willison-workflow.md` — "What transfers" items 2, 3, 5, 6 and 8.
It is research, not a decision. Every recommendation is labelled as one, and the owner decides.

Evidence labels: **known** cites a path at the recorded commits or a URL with a date.
**Inferred** is a reading of that evidence. **Guessed** is an estimate with nothing measuring it.

## What was read

- **Vault** `/workspace/mrn-wiki` at `4c2376b` ("fix: 7 releases spanned 17 days, not 18", 2026-11-28 01:04).
  `git fetch` on 2026-11-28 left `origin/main` at `4c2376b`, so the vault did not move. Read-only, no pull.
  known.
- **Chronicler** at `aa715e6f` ("Run the researcher subagent on deepseek-v4.1-flash", 2026-11-28 11:08:32).
  HEAD moved during this session: it was `1fa05a1c` when the session opened, and another session
  committed `aa715e6f` mid-read. known.
- **The checkout is shared and live.** `carla.json` is deleted in the working tree by another session,
  and `.agents/skills/uncomplect/` is untracked. Every file this pack cites matches HEAD
  (`git diff --quiet HEAD -- <path>`) except `logs/build_history.txt`, which is untracked and ignored.
  known.
- The page read Chronicler at `4baba0a` (933 commits). Every check below is at `aa715e6f` (949 commits).

## Verdict table

The ticket numbers these five ideas 1 to 5 in the order below. The first column keeps the page's
own item numbers, so a reader can go straight to the vault page.

| Page item | Claim at HEAD | Recommendation |
|---|---|---|
| 2. Put back a failing-test proof | Gap still open, and already owned by an open ticket | Defer to ticket 23 |
| 3. A session-opening baseline build | Gap still open; the stated cost is 2.5 times the page's figure | Reject as written |
| 5. Enforce commit approval, or reword | Gap still open, and wider than the page says | Adopt a reword and the destructive-command denies |
| 6. Model attribution on commits | Gap still open; the commit count on the page is stale | Adopt a `prepare-commit-msg` hook |
| 8. A clean-install smoke tier | Gap still open; the gate never starts the produced binary | Adopt one gate step |

---

## Item 2. Put back a failing-test step

**The page's claim.** For each new or changed test, break the behaviour, run the test, see it fail,
revert, and keep the failing output in the review bundle. The `tdd` skill was deleted on 2026-11-01
(`087f6a0`) and its trigger had never fired.

**Check at HEAD: still open, and the ownership is taken.** known:

- `.agents/skills/` has no `tdd` directory, and `git show --stat 087f6a0` is "Removing TDD skill"
  (2026-11-01 14:04:22), deleting `SKILL.md`, `mocking.md` and `tests.md`. known.
- The cause in `work/_closed/agent-workflow-friction/assets/synthesis.md:27` is the skill's
  description: it fired only on explicit "TDD" or "red-green-refactor" language, so a session that
  strengthened a test never opened it. That file is at HEAD. known.
- Nothing replaced the rule. `rg -n 'break the behaviour'` finds that closed synthesis only. known.
- `test-police` reports "Each test that cannot fail is reported" (`.agents/skills/test-police/SKILL.md`).
  That is a reviewer's after-the-fact reading, not a proof that the test fails. known.

**Where a proof would sit.** The skills that change tests are `implement-spec` step 4 ("writes and
places its tests per `tests/STRATEGY.md`"), `chronicler-after-plan-workflow-plus-review` step 4
("Update all the unit and integration tests"), and `simple-after-plan` step 5. known. All three are
user-invoked (`disable-model-invocation: true`), so a step added to them always runs when the owner
asks for the pass. That is the structural answer to the old trigger cause: the workflow has no
description to match.

The review bundle cannot hold the output as it stands. `scripts/prepare_review_bundle.py` writes
`stat.txt`, one patch per area, `untracked.txt`, `deleted.txt`, `commits.txt` and a `README.md`
(lines 180–260). There is no place for a transcript, and the script is read-only by design. known.
So a proof step needs either a new artefact kind in that script or a findings file under `tmp/` that
the workflow names. known.

**Why the reviewers cannot produce the proof.** `CODING_STANDARDS.md:24` forbids building or testing
during a review, except for `test-police`. So the author must produce the proof before the review and
the bundle must carry it. known.

**Cost.** Two runs of `python build.py test-pattern "<name>" --test-target lib`, at about 6 s each
after a one-line edit (`AGENTS.md:373`), plus the edit and the revert. Inferred: about 15–20 s for each
changed test. A pass that changes ten tests pays about three minutes.

**Evidence for.** Two dead tests survived a green gate in this repo: `tests/http/games_switch.rs`
asserted a status endpoint that reports `idle` whatever the handler does, and a fixture swallowed its
setup result with `let _ = try_claim(...)`. That is
`work/wayfinder-maps/retro-issue-bucket/issues/23-unconditional-mutation-check.md`, quoted at HEAD.
known. Willison's own evidence is on his side of the gap, not this one: his regressions were caught by
downstream suites, not by reviews (report:1019). Inferred: the failing-output discipline is a claim
the page makes from his method, not from a measured catch.

**Evidence against.** The reviewer grid already has a slot for it (`test-police`), and an open ticket
owns the mechanical form.

**The earlier decision this touches.** `work/wayfinder-maps/retro-issue-bucket/issues/23-unconditional-mutation-check.md`
is open and covers exactly this question: which check replaces the deleted prose rule. The owner
deferred it on 2026-10-25 ("do not implement it yet"). Its further evidence of 2026-11-08 records that
two agents hand-wrote the same mutate, test and restore harness in one afternoon (`549a889a`,
`6f1e3893`), and that neither held the build slot for the cycle. known. Adding a fourth prose rule in
a workflow would compete with that ticket's three options.

`work/wayfinder-maps/statechart-models/issues/02-research-tying-a-tla-model-to-code.md` ranked
generated tests last. A mutation proof is not a generated test, so that decision does not block this
one. known.

**Recommendation (a recommendation, not a decision): defer.** The gap is real, but ticket 23 owns it
and the page's shape — a prose step in the workflow — is the weakest of that ticket's three options.
If the owner wants a move now, reopen ticket 23 and choose the tool. Two hand-written harnesses in one
afternoon are the demand signal, and the tool shape is already written down in that ticket.

---

## Item 3. A session-opening baseline build

**The page's claim.** Add one line to `AGENTS.md`: at session start run `python build.py --no-browser`
(~50 s) and report the result before changing anything.

**Check at HEAD: still open.** `AGENTS.md` has no session-opening build line. known. The Development
Loop table (`AGENTS.md:370–382`) lists the commands and their warm costs and says nothing about when
to run them. known.

**The stated cost is wrong at HEAD.** `AGENTS.md:379` says ~50 s. The journal says otherwise. known:

| Measure | Value | Source |
|---|---|---|
| All recorded successful `--no-browser` runs (n=29) | median 124.1 s, min 78.7 s, max 723.2 s | `logs/build_history.txt` |
| Successful `--no-browser` runs since 2026-11-01 (n=16) | median 127.9 s, range 91.4–163.5 s | same |
| Warm tree, no Rust change, 2026-10-08 | 34 s | `ENVIRONMENT.md:66` |
| Seeded new worktree, before the test speed-ups | 344 s | `ENVIRONMENT.md:68` |
| Seed miss, before the test speed-ups | 728 s | `ENVIRONMENT.md:69` |

`ENVIRONMENT.md` also says the table's cost is a median of recent journal runs (`AGENTS.md:384`). So
the ~50 s figure and the journal disagree on this host by a factor of 2.5. Inferred: the journal rows
include a compile from another session's edit.

**The cost is not only time. The command mutates the tree and removes worktrees.** known:

- `--no-browser` still runs `cargo fmt` in place and the two doc rewriters, because
  `_gate_step_name` swaps `http-routes-check` and `guardrails-doc-check` for their rewriting forms
  unless `--no-fmt` is given (`build.py:1110–1118`). So a session-opening baseline rewrites
  `docs/diataxis/reference/frontend/http_routes.md` and the guardrails doc before any work starts.
- It also runs `remove-worktrees --apply --prune-targets` (`build.py:1164`). At session start that
  deletes linked worktrees that the script judges safe to lose.
- Every heavy cargo step waits on one machine-wide `flock` (`scripts/build_slot.py`, `build.py:912`),
  and the journal row's duration is the whole run including that wait (`build.py:1613`). known.

**The queue effect.** 18 sessions opened in the project directory on 2026-11-28, and 60 across
2026-11-27 and 2026-11-28 (`ls ~/.pi/agent/sessions/--workspace-chronicler-engine--/`). known count;
guessed: some of those are delegate sessions that would not open with a baseline. Inferred: a baseline
at every session start serializes a few minutes of the one build slot for each session, and a later
gate queues behind those baselines.

**Evidence for.** Willison's stated reasons are a baseline, a demonstration of how to run the gate, and
putting testing on the agent's mind (report:1031). The page adds that pre-existing failures otherwise
get blamed on the change. Those reasons are real for his repos, where the instruction files are short
and the test command is the main content.

**Evidence against.** The repo already has the stronger version of the same intent. Step 10 of
`chronicler-after-plan-workflow-plus-review` says all tests must pass and that a failure which "seems
unrelated" must be fixed anyway, and `implement-spec` runs the gate before it reports. A baseline at
session start duplicates a gate that the same session runs at the end, and the shared checkout means
the baseline often compiles another agent's half-finished edit.

**The earlier decision this touches.** The accepted row of `synthesis.md` on serializing mutating
passes on the shared tree, and the `wayfinder` section on parallel tickets and worktrees. known.

**Recommendation (a recommendation, not a decision): reject as written.** The line as the page words
it mutates tracked files, prunes worktrees, and costs about 128 s of a shared queue. If the owner wants
the baseline habit, the narrow version is `python build.py --no-browser --no-fmt` with "report, do not
fix" attached, or else a step-mode run (`python build.py clippy`, about 12 s), which skips the asset
copy, the doc rewriters and the worktree pruning (`build.py:10–13`).

---

## Item 5. Enforce commit approval, or reword it

**The page's claim.** `AGENTS.md:401` says not to commit without approval. `pi-permission-system` lost
its git rules on 2026-09-29 (`5142f1d`), and only `pi-plan-mode` blocks `git commit`, and only while
Plan mode is on.

**Check at HEAD: still open, and wider than the page says.** known:

- `AGENTS.md:405` carries the sentence, unchanged: "Don't commit without explicit approval. Normal git
  commands are fine but destructive git commands should be avoided in general."
- `5142f1d` (2026-09-29) removed 28 lines of git rules from
  `.pi/extensions/pi-permission-system/config.json`. `git show 5142f1d -- <that path>` shows what they
  were: denies for `git tag`, `git rebase`, `git reset`, `git cherry-pick`, `git rm`, `git checkout`,
  `git restore`, `git branch -f`, `git clean -f`, `git pull`, `git switch` and `git symbolic-ref`, and
  explicit **allows** for `git commit` and `git merge`.
- So the permission system never blocked commits. The gap the page names is smaller than it says, and
  the gap it does not name is larger: every destructive command on that list is now allowed, with only
  a prose sentence asking for care. That sentence is vague by design ("avoided in general").
- The config at HEAD is `"*": "allow"` with denies for `.env` paths, for the config file itself, and
  for the repo-root `grep`/`find` shapes. It matches HEAD (`git diff --quiet HEAD --`). known.
- `.pi/extensions/pi-plan-mode/src/index.ts:216` is a regex of mutating commands including `git commit`.
  It applies only while Plan mode is active (`.pi/extensions/pi-plan-mode/README.md`). known.
- No commit-time gate exists: `scripts/git-hooks/` holds `pre-commit` only. known.

**Option A: a permission rule.** Add `"git commit*": "deny"` and `"git push*": "deny"` beside the
existing glob rules. It fits the file's shape. known. The costs, all inferred from the config's
matching form:

- It stops the commits the owner has already approved in the conversation, so the owner must run every
  commit himself, or edit the config to unblock.
- A delegated subagent cannot ask the owner, so approved delegated work stalls until its parent
  commits. This session is a delegate, and it cannot ask.
- A glob rule on the command text is bypassable: `git -c k=v commit`, an alias, or `sh -c '... git
  commit'` do not match `git commit*`.

**Option B: a reword.** Replace the two sentences with a testable rule: a named list of commands that
need approval (commit, push, tag, reset, rebase, checkout, restore, branch -f, clean -f, pull, switch,
merge), and the words "ask, then run it yourself". Cost is one edit. known cost, inferred effect: the
rule stops being advice about "destructive in general" and becomes a checklist an agent can follow.

**Evidence for.** The removal was not a decision to trust agents with git; it was a trim of the config
in a commit whose subject is "Apply updates to configs". known. The prose rule survived it, so the
owner still wants the behaviour.

**Evidence against either option.** Nothing in the tree records an unauthorised commit. The journal
shows 12 commits in the last 7 days, all with the owner present on this box. Guessed: the failure the
page imagines has not been observed.

**The earlier decision this touches.** None. The permission trim has no ticket.

**Recommendation (a recommendation, not a decision): adopt Option B, plus the restore of the
destructive-command denies from `5142f1d`.** An approval is a conversational event, and a config rule
cannot express one. The destructive commands have no approval workflow at all, so a rule can express
them, and their removal was incidental. A commit deny would block the flow the owner already uses.

---

## Item 6. Model attribution on agent commits

**The page's claim.** Add a trailer that names the model. The page counts 0 trailers in 667 commits.

**Check at HEAD: still open, and the count is stale.** known:

- `git log --format='%b' | rg -c '^Co-Authored-By:'` returns 0 at `aa715e6f`.
- HEAD holds 949 commits, 921 of them non-merge (`git rev-list --count HEAD`). 933 at the page's
  baseline `4baba0a`. So 667 matches neither, and the page's number came from an earlier count.
- Two commits carry `Co-authored-by: Sisyphus <clio-agent@sisyphuslabs.ai>` (lowercase, `c9601d6`,
  `eeed498f`). That is a tool's name, not a model. known.

**Which harness writes the commits, and can it add a trailer.** known:

- Nothing owns commit messages now. The harness in this session has no commit tool (its tool list holds
  read, ls, find, grep, bash and the web tools), so commits run as `git commit` in a bash call, and the
  message comes from the conversation.
- The skill that used to prescribe the message, `.agents/skills/commit-and-push`, was deleted on
  2026-10-23 in `44eac750` ("prune the agent skills").
- `PI_PROVIDER` and `PI_MODEL` are in the environment of the agent's bash tool. This session reports
  `opencode-go` and `deepseek-v4.1-flash`.
- A `prepare-commit-msg` hook receives the message file and can append a trailer. `--no-verify` bypasses
  only `pre-commit` and `commit-msg` (`git commit -h`, line 46), so this hook still runs when a commit
  takes the shortcut. The repo's `scripts/git-hooks/` and `scripts/install_git_hooks.py` already
  install one hook, so the shape exists.

**What the trailer would let the owner measure.** `.pi/agents/` sets five model assignments across
two providers and four model families: `anthropic/claude-opus-5-5` (reviewer, strong-implementer, judge-opus),
`anthropic/claude-sonnet-5-5` (implementer), and on `opencode-go` `deepseek-v4.1-flash` (scout, judge,
researcher), `qwen3.7-plus` (judge-qwen) and `glm-5.3-flash` (judge-glm). known. Inferred: the trailer
turns "the repo routes work across families" into a count per family, plus a rework rate per family if
a revert or a fixup is also tagged, and a check on whether the unused judge roles ever land a finding.

**Evidence for.** The page's argument: the record is the experiment. His own numbers show why it
matters — trailer share runs from 90% in a vibe-coded game to 10% in `llm-anthropic` (page's table,
vault). Without a trailer the same split is invisible here.

**Evidence against.** The trailer names the model of the session that ran `git commit`, not the model
that wrote the code, when those differ. Inferred: usually the same session, so the error is small, and
a delegated subagent's commit carries the subagent's model, which is the right answer.

**The earlier decision this touches.** None.

**Recommendation (a recommendation, not a decision): adopt** a `prepare-commit-msg` hook that appends
`Co-authored-by: <provider>/<model>` when `PI_MODEL` is set, and does nothing when it is not. That keeps
the owner's own commits clean and needs no skill prose. The hook is one shell file plus a line in
`scripts/install_git_hooks.py`.

---

## Item 8. A clean-install smoke tier

**The page's claim.** Optional: the nearest equivalent to the downstream test suites that caught
regressions in `sqlite-utils`.

**Check at HEAD: still open.** known:

- The gate's packaging step is `_copy_deployment_assets` (`build.py:1171`). It copies `data/` and
  `assets/` into the target dir, makes `logs/`, deletes the SQLite files, and prints "Package ready".
  It never starts the binary.
- No other gate step starts the produced binary. The nearest tier is `tests/bootstrap/`, which calls
  `bootstrap::run()` in process from the test binary (`tests/bootstrap/run_branches.rs`). Because
  `resolve_engine_data_path()` prefers `<exe_dir>/data` (`src/utils/cli.rs:44–55`), those tests do read
  the copied layout when a gate put it there. They still run the test binary, not `chronicler`.
- `python build.py run` starts the server, but it is a separate command and no gate calls it.

**What clean install means for this server.** A target dir holding `debug/chronicler`, `data/`,
`assets/`, `logs/`, no repository above it, and no database file. The DB is created on first boot next
to the binary (`ENVIRONMENT.md`). Inferred from `ENVIRONMENT.md` and `resolve_engine_data_path`.

**The proposed step.** After the asset copy: start `<target>/debug/chronicler` on a free port with the
target dir as its working directory, poll `/`, request `/` and one fragment route, assert a non-error
status and a created DB file, then kill it. It must use its own DB and its own port so it cannot touch
the dev DB.

**Cost.** Guessed at 2–5 s: one binary start, two or three HTTP requests, one kill. The binary is
already built by the gate, so no compile is added.

**Evidence for.** The failure class is "the packaged artefact is not the tested thing", and it is
exactly what `sqlite-utils` 4.2.1 shipped: `No module named 'typing_extensions'` crashed on import, and
the fix was `uv run --isolated --no-default-groups sqlite-utils --help` as a gate step, later the
`test-no-dev-dependencies` just recipe (report:461 and report:71). known. The report's own reading:
chronicler has no dependents, so a clean-install smoke test is the only downstream it can have
(report:1019).

**Evidence against.** No chronicler packaging regression is on record. known (nothing found). The gate
already copies the assets and the bootstrap tier covers the start-up branches, so the marginal catch is
narrow. Inferred: a missing `assets/` entry or a `data/` path resolved from the working directory would
pass every other tier and fail here.

**The earlier decision this touches.** None. `verify-gate` rejected generated tests and TLC in the
build; this step is neither.

**Recommendation (a recommendation, not a decision): adopt**, as one gate step after packaging, marked
report-only for its first two weeks so a port or data problem cannot fail an unrelated gate.

---

## Questions for the owner

1. Item 2: should ticket 23 be reopened, or does the map wait for that ticket on its own schedule?
   Its deferral is 34 days old and three agents have now hand-written a mutate-and-test harness.
2. Item 3: is the intent a baseline, or a demonstration of the gate? Only the first needs a run at
   session start, and the second is already in the Development Loop table.
3. Item 5: is the commit rule about commits only, or about the whole removed list? The page reads as
   commits only, and the wider list has no rule at all now.
4. Item 6: should the trailer name the provider too, so `opencode-go/deepseek-v4.1-flash` and
   `opencode-go/glm-5.3-flash` are distinguishable across providers with the same vendor names?
5. Item 8: is a report-only first phase acceptable, or must the step fail the gate from the first day?
