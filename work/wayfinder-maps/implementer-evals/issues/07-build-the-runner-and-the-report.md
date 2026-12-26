# Build the runner and the report

Type: build
Status: claimed
Blocked by: 04, 05

## Question

Can one command run a set of tickets on a set of model settings, and make a report that the owner can read without help?

## Context

- **The steps of a run and the meaning of each column** are in the [map's Notes](../map.md#notes). Follow them.
- **Start from the scripts of 2026-12-04**, in [the harness folder](../../../issues/assets/agent-text-audit-2026-12-04/harness/README.md). `queue.py`, `run_one.py`, `grade.py` and `make_packets.py` cover most of the steps. They lack the review and the fix round, Antigravity, and the report.
- **It lives in `/workspace/implementer-evals`**, a git repo of its own without a remote.
- **Time** is the time that the model worked. Waits for the build slot, the browser slot or a usage limit do not count. Record them apart.
- **The time limit** is one value in the settings file, the same for every model. The trial of 2026-12-04 used 75 minutes, for small tickets.
- **Cost** is tokens at list price, for every model in the same way. `agy` gives tokens only, so its price comes from Google's list. The cost of the reviewer is a separate figure. Record the quota that each run used where a harness shows it.

- **The seal exists** ([ticket 04](04-task-seal-a-run.md)). The runner builds on `workspace.py`, `seal/` and `harness/`, and does not start processes in another way.
- **A first full gate in a new copy takes about 28 minutes and 4.5 GB**, mostly compiling. Measured on 2026-12-24. Consider one build of the start commit per ticket, made inside the seal, from which each run gets a copy. It must hold nothing that was built from later code.
- **DeepSeek can be served by two hosts**, NeuralWatt and then OpenCode Go. Record which one answered.
- **The grading exists** ([ticket 05](05-task-prepare-the-two-pilot-tickets.md)): `grade.py` runs the hidden tests and the repo's own checks inside the seal, and `attempt.py` makes one attempt. The runner replaces `attempt.py`.
- **Waiting is a large part of a run.** Sonnet took 138 minutes, 56 of them in the build and browser queues. Neon took 85 minutes, 35 of them in the queues. The build logs give each wait ("slot acquired after"). So a time limit must not count the waits either.
- **Browser tests time out on a busy machine**, on a correct solution too. Both models met this. Run a failed browser test again before it counts. A failure that repeats every time is real: the overflow guard showed that.
- **Hidden tests that cannot load are a fault of the eval, not of the model.** `grade.py` stops with an error then. Such a run is void.
- **The reviewers are chosen** ([ticket 06](06-task-choose-and-test-the-reviewer.md)): Sonnet 5.6 high and Gemini Neon high. `review.py` runs one review. For the fix round, the model gets both reviews as they are, without a check. For the last count, both review the final work anew. `check.py` then gives their serious reports to Opus 5.6 high, Sonnet 5.6 high and Gemini Neon high, and a fault counts when at least two of them call it serious. Two reports of one fault count once.
- **The report calls that column "serious faults found"** and says that the reviewers miss some.

## Done when

1. One command takes a list of tickets, a list of settings and a number of repeats. The order is mixed, so that no model gets all the quiet hours.
2. A stopped run set goes on where it stopped, also after a usage limit. A run that failed for a reason outside the model is run again and never counts as "still wrong".
3. A new model in a known harness needs one line in a settings file. A third harness needs one new part and no change elsewhere.
4. The report has the table of the map, split into routine and hard, and one page for each ticket in plain words. Each number links to the runs behind it. The report ranks nothing.
5. The rule for "too close to tell" is written down and tested on invented results before the first real run.
6. A scripted stand-in for a model produces one run of each outcome: worked first time, worked after one review, still wrong, broken by its own fix, false "done", time limit, and void. The report shows each one correctly.
7. The free disk space is checked before each run, and the copies of finished runs are removed.

## Failure modes

- **A model changes or deletes tests that the repo already had.** Run the original versions of those tests, and list the change on the ticket's page. Some tickets must change old tests, so the ticket folder says which.
- **The review names the model.** Strip model names from the change and from the report before the reviewer reads them.
- **A build by the owner waits for a run.** The runner must be easy to pause, and `README.md` says how.

## Not in scope

- A web service, a database or a dashboard. Files and one HTML report are enough.
