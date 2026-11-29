# The integration test roots stay separate binaries

On 2026-11-29, the chief of staff decided not to merge the integration test roots into one test binary. Source: [issue 36](../issues/closed/36-chore-merge-the-integration-test-roots-into-one-binary.md) and its [measurements](../issues/assets/issue-36-measurements/report.md), taken at `22ffc107`.

- A merge of storage, bootstrap, http and llm saved 2.2 s on the build of all test targets (13.25 s to 11.09 s). It made the narrow `--test-target` loop 0.8 s slower (6.67 s to 7.45 s).
- The gain was small because cargo already linked the test targets in parallel on 4 CPUs.
- Weighed against `logs/build_history.txt` of 2026-11-14 to 2026-11-29, the net saving was about 100 s in two weeks. The change would touch about 45 test files and the build tooling.
- Look at this again if the machine gets fewer CPUs, or if the number of test roots grows a lot.

Related: [issue 37](../issues/pending/37-feature-run-only-the-tests-a-change-can-reach.md), the larger lever for the test run.
