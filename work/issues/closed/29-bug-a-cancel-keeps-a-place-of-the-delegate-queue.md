# A cancel can keep a place of the delegate queue, and the limit counts one session only

Source: the review of the branch `long-term-memory-2` against `main` on 2026-11-28, at HEAD `26f606cb` (commit `32f0bdf4`, "Queue delegate agents above a global limit of five"). Split out of [issue 28](../ready/28-chore-fix-the-long-term-memory-2-review-findings.md). Line numbers are at `26f606cb`; the symbols are the stable reference.

## The defect and the fix

`.pi/extensions/delegate/index.ts`, `startJob`. The `job.settled` check runs once, after `openPane`. `job.paneId` is set only after `herdr pane rename`.

- A `delegate_cancel` during the rename finds no `paneId`, so it closes no pane. `startJob` then saves `status: "starting"` over `"cancelled"`, runs the agent and adds it to `jobs`.
- When the result arrives, `finish` returns at `if (job.settled) return;`, so the job never leaves `jobs`. Its place stays taken, and `settled: true` in `job.json` keeps it taken after a restart.
- A cancel during `herdr pane run` leaks the same way if the run succeeds.
- The commit title of `32f0bdf4` says "global limit of five". `MAX_RUNNING_JOBS` counts the jobs of one parent session (`jobs` and `starting` live in `parentMode`).
- `JobStatus` in `lib.ts` has no `"starting"`, which `startJob` saves (`index.ts` is `@ts-nocheck`).

Done when:

- A cancel at any await of `startJob` ends with no agent left running and the place free. The fix sets `job.paneId` as soon as the pane exists, and checks `job.settled` after each await before it saves or adds to `jobs`.
- The start sequence is tested with Node's test runner (`build.py` step `pi-tests`). `index.ts` calls `herdr` directly, so move the start sequence into `lib.ts` with the herdr call passed in, as `pickSplit` and `childCommand` already are, and test a cancel before the rename, between the rename and the run, and after the run.
- The limit is five running and starting delegates **per provider**, counted across every pi process on the machine (decisions 1 and 2). The reason for the limit is a provider's concurrency limit, which counts requests from all sessions together. Design points for the implementer:
  - The provider of a job is the part of its model before the `/` (`opencode-go/deepseek-v4.1-flash` → `opencode-go`). Use the model that `pickModel` picks. Today the spare model has the provider of the role's model, so the provider is known before the start.
  - One constant, `MAX_RUNNING_JOBS = 5`, applies to every provider. No table and no provider named in the code.
  - The job folders in `~/.pi/agent/delegate/<id>/` already hold `job.json` with a status and `queuedAt`. The count reads them, so no second registry is needed.
  - Claiming a place is a check-and-write that two processes can race. Hold a lock around it (an exclusive create of a lock file in `~/.pi/agent/delegate/`), and release it in a `finally`.
  - A holder whose pane is gone and that wrote no `exit` or `result.json` (a killed pane, a crashed parent) must not keep its place for good. The poll already checks panes (`lastPaneCheck`); a job whose pane is gone frees its place.
  - The oldest queued job of a provider, across all processes, starts first (`queuedAt`). A parent starts a queued job of its own only when no older queued job of the same provider waits.
  - The notice of a queued job (`queueNotice`) names its place in the queue of its provider.
- Tests in `lib.test.ts` cover the count over job folders of two parents, two providers that do not block each other, a dead holder, and the order across parents.

## Decisions

1. **One count across every pi process** (owner, 2026-11-28). The limit of five exists because a provider such as opencode-go limits concurrent use, and it does not matter to the provider whether the agents come from one session or two.
2. **Five per provider** (owner, 2026-11-28). The same limit for every provider, with no special case for one provider. A role can move to another provider, and the limit follows it.

## What already exists

- `pickSplit`, `childCommand`, `pickModel` and `startsNow` in `.pi/extensions/delegate/lib.ts`, tested in `lib.test.ts`: the shape for the start sequence and the count.
- `job.json` in each job folder, with its status and `queuedAt`: the data of the count.
- The pane check of the poll (`lastPaneCheck` in `index.ts`): the way to find a dead holder.

## Failure modes

- A herdr call that fails after a cancel must not throw past the cancel. The cancelled job stays cancelled and gets no result message.
- A parent that dies while it holds the lock. The lock must not block every other process for good: give it an age after which another process may break it.
- A job folder that another process writes while this one reads it. A `job.json` that does not parse is skipped for that count, not a crash.

## Not in scope

- A limit per role or per model.
- Any change to `pickModel` and the spare model.

## Done when

- Every point of "The defect and the fix" holds.
- `python build.py pi-tests` passes, and the full gate passes.
- `.agents/` and `AGENTS.md` text that says "a global limit of five" says "five per provider". The `delegate` tool description says it too.
