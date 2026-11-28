# The delegate queue counts five per provider, over every pi process

These claims describe the working tree on 2026-11-28, committed on top of `26f606cb`, tested live in a pi session the same day (seven scouts: five ran, two queued, both cancels freed their places). The work is [issue 29](../issues/closed/29-bug-a-cancel-keeps-a-place-of-the-delegate-queue.md).

- As of `26f606cb`, `MAX_RUNNING_JOBS = 5` counted the jobs of one parent session. A cancel during `herdr pane rename` or `herdr pane run` leaked a place for good.
- On 2026-11-28, the owner decided the limit is five per provider, across every pi process. The reason is the provider's concurrency limit, which counts all sessions together.
- On 2026-11-28, the start moved into `startSequence` in `.pi/extensions/delegate/lib.ts`, with herdr passed in. It sets `paneId` as soon as the pane exists and checks `settled` after each await.
- The count reads `job.json` in each folder of `~/.pi/agent/delegate/` under the lock file `.queue.lock`. Another process may break the lock after 10 s. A holder with `result.json`, `exit` or a `pane-gone` mark holds no place.
- Known limits on 2026-11-28: two processes that break the same stale lock at once can race. A parent that stops between the run and the save of "running" leaves an agent that is not counted.

Related: [The Node tests beside the pi extensions run in the gate](pi-extension-tests-in-the-gate.md).
