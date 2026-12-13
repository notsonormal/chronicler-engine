# Task: stop the LLM error snippet from panicking on a multi-byte character

Type: task (AFK)
Status: resolved
Blocked by: —

## Question

`src/adapters/driven/llm/transport/utils/response.rs:149` builds the failure snippet with `&error_body[..500]`. When byte 500 falls inside a multi-byte character, the slice panics and the call never returns its HTTP failure. Cut at the last character boundary at or before 500 bytes instead.

## Context

Found while sorting the survivors of [ticket 11](./11-research-full-mutation-run.md) (asset 11, "Defects found"). Coordinator decision, reported to the owner in [ticket 06](./06-grilling-mutation-testing-value.md) round 3.

## Done when

- A test with an error body whose byte 500 is inside a multi-byte character gets the HTTP failure, with a snippet of at most 500 bytes plus `...`.
- `python build.py --no-browser` passes.

## Answer (2026-11-29)

Landed on `long-term-memory-2` as two commits, built in the worktree `/workspace/worktrees/chronicler-engine/fix-error-body-slice` (branch `fix-error-body-slice` from `8c055b4d`, fast-forwarded):

- `38ae6aa8`: `response.rs` gets a private `failure_body_head` that cuts the body at the last character boundary at or before `FAILURE_BODY_HEAD_BYTES` (500) and adds `...`. Rust 1.88 has no stable `floor_char_boundary`, and the HTTP adapter's `truncated_preview` is out of reach of the transport layer. The test is the new seam case `chat-completions-long-failure-body-cut-at-a-character` in `chat_completions_tests.rs` (the provider's seam contract; `response_tests.rs` is on the legacy list): 499 ASCII bytes, then `é` across bytes 499–500. On the old code it fails with "byte index 500 is not a char boundary; it is inside 'é'" (`logs/build_20261129_213704_3966568.log`); with the fix, `python build.py --no-browser` passes with 251 guardrail and 1,764 integration tests (`logs/build_20261129_222325_4118544.log`).
- `371c8cc0`: `arch-lint.toml` drops the excludes `**/target/**`, `**/.pi/**`, `**/work/**` and `**/tmp/**`, which match nothing since `8c055b4d` set `analyzer.root = "./src"`; they made arch-lint check no file in a checkout whose path holds `/tmp/`. Split from the fix after the standards review; `python build.py guardrails` and `validate-docs` pass.
- Review (two-axis, headless reviewers, bundle at the worktree's `tmp/review/wt13`): spec found nothing missing or wrong; standards found no hard violation. Accepted: split the arch-lint change, rename `error_snippet` to `failure_body_head`, name the red log. Rejected: deriving the test's 499 from the private constant, because the CASE pins 500 bytes as the contract.
- The first worktree sat in `tmp/wt-13`, against the `AGENTS.md` rule that worktrees go in `/workspace/worktrees/chronicler-engine/<name>`; it was moved there before the commits.
