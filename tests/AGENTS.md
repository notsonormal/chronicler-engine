# `tests/`

Read [`STRATEGY.md`](STRATEGY.md) before you place a test or write a spec scenario. It gives the tier of each `tests/` folder and the rules for where a test goes. Inside a test binary, file paths mirror the `src/` paths they test.

## When a test fails

Quote the failure message as it is. Read the test code before you explain the failure, and check each assumption you state about it. Never explain a failure away: a failure that looks unrelated or flaky is often related, and it needs a fix either way. If you do not know why a test failed, say so and investigate.

A spawned test server writes the engine output to `tmp/test_server_logs/{port}_{stream}.log`. The files stay after the run. Ports are reused, so check the time stamp.

## Seam recipes

The exemplar file is the documentation of each seam.

- Assert what the narrator was sent: the storage-backed recorder (`make_test_recorder_with_storage`, `src/test_support/fixtures.rs`) and `GameViewQuery::list_latest_llm_messages`.
- Inject a storage failure: `Storage::with_failure` and `TestOverride::internal`, exemplar `tests/http/settings.rs`.
- Wire an Options agent: an `options`-type `AgentConfig` through `AgentRunner::from_configs` (`configured_runner` in test support, and `configured_runner_without` leaves one type out), exemplar `src/application/agents/runner_tests.rs`.
- Observe the generated Options in the UI: `fetch_part(app, "options-dock")` (`tests/http/support/http_requests.rs`), which reads `GET /screen?parts=options-dock`.
