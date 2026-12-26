# Task: find the browser tests that catch nothing of their own

Type: task
Status: resolved
Blocked by: 01, 06, 08, 12, 16, 22, 24

## Question

If we break the code on purpose, many times, which browser tests notice a fault that no other test notices, and which ones only repeat what cheaper tests already catch?

## Context

- Read the map's [Notes](../map.md#notes) first. The owner picked this idea on 2026-12-21 from a round of unusual ideas. Until now, [ticket 03](03-task-classify-the-browser-tests.md) judged by reading which tests are needed. This ticket measures it.
- **It waits for the switch to Go** (coordinator, 2026-12-23). Its list says which browser tests could go, and [ticket 13](13-task-move-server-only-browser-tests-out-of-the-browser.md) then moves or removes them in the specs that are frozen until the switch.
- It runs late because it runs the browser suite hundreds of times. The suite should be faster, folded and free of random failures first. At the baseline's 148 s per browser run, 200 faults take about 8 hours [I].
- It takes the browser slot for hours, so agree the time with the coordinator, run it while no timing experiment runs, and make it able to stop and go on later.
- `gremlins` 0.9.2 is in the Go repo's `ENVIRONMENT.md` for faults in Go code. For `assets/dashboard-*.js` (3,226 lines), choose a tool or write a small script. Never commit a planted fault.
- The map of [ticket 16](16-task-run-only-the-browser-tests-a-change-can-reach.md) (which test reaches which file) lets each fault run only the tests that can see it.

## Steps

1. Plant faults in the page scripts, the HTML fragments and the server code that the page uses. Spread them over the files by their size. Leave out a fault that changes nothing a player could notice.
2. For each fault, run the Go tests, then every browser test that can reach it, without stopping at the first failure. Count a test as noticing the fault only if it fails twice.
3. **Outside check.** Take real bugs that were fixed in the Go history, put each one back, and run the same tests. If the planted faults and the real bugs give a different picture, say so and trust the real bugs.
4. Give each browser test one label: it alone noticed at least one fault; only other browser tests noticed the same faults; cheaper tests noticed the same faults; or it noticed nothing.

## Limits

- Do not remove a test. The report names each candidate with its scenario, and the owner rules in [ticket 19](19-grilling-choose-what-goes-into-go-main.md).
- A test that noticed nothing is not proven useless: the faults may have missed its subject. Before you name it as a candidate, plant at least 3 faults aimed at its scenario.
- Faults that no test noticed are a useful result too. List them.

## Done when

The table (test, label, faults noticed, faults that only it noticed) is in `../assets/browser-test-worth.md`, and the Answer gives the browser time that the candidates would remove, the result of the outside check, and the faults that nobody noticed. Label: **coverage trade**.

## Answer

**Moved to the Go-port map on 2026-12-23** (owner): [move browser tests that need no browser into Go tests](../../../wayfinder-maps/go-port/issues/39-task-move-browser-tests-that-need-no-browser-into-go-tests.md). Its list is step 2 there, because it says which tests can go. Nothing was built here. The text above stays as the context that the new ticket cites.
