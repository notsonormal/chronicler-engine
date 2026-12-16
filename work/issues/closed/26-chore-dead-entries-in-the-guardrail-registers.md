# Two guardrail registers carry entries that no longer refer to anything

Source: the guardrail audit of 2026-11-28, verified at HEAD `e42069cf`

## The defect

**1. Two of the five grandfathered free-function paths have no file.** `PATH_EXEMPT_PATHS` (`tests/infrastructure/guardrails/free_fn.rs:22-30`) lists five paths. Two do not exist:

- `application/generation/slot.rs`
- `application/pipeline/spawn.rs`

The other three exist, and all three are on the LLM path: `application/prompting/prompt_merge.rs`, `application/prompting/sanitize.rs`, `application/prompting/token_budget.rs`. The list carries the comment "Do not any add any others to this list. The plan is to eventually get rid of them."

Nothing checks that an entry names a real file, so a deleted file leaves a permanent exemption behind. A future file at the same path inherits the exemption with no review.

**2. `clippy.toml` has a config block with no key.** Lines 9-11 read:

```
# Line length alignment with rustfmt.toml
# Note: this only affects certain lints that reference line length
```

No key follows. The block states an intent that nothing implements.

## Impact

Low. Both are dead weight that misleads the next reader. One claims an exemption for a file that is gone. The other claims a setting that does not exist.

The free-fn list is worse. Its three live entries are exactly the files that hold the prompt token budget, so the exemption hides the place where the caps live.

## Done when

- The two dead entries are gone from `PATH_EXEMPT_PATHS`.
- A test fails when an entry names no file.
- The empty block in `clippy.toml` is deleted or given its key.
- The unused `parking_lot = "0.12"` line is removed from `Cargo.toml`. No `.rs` file uses it. This is the last item of patch A of the old [issue 33](../closed/33-chore-land-the-ambition-audit-deletions.md).

## Comments

- 2026-12-15 (owner decision): ready for an agent. The audit of 2026-12-15 found both registers still stale: `application/generation/slot.rs` and `application/pipeline/spawn.rs` still sit in `PATH_EXEMPT_PATHS` with no file, and `clippy.toml` still holds a block with no key. The `parking_lot` line was added to Done when, because the closing of issue 33 left it with no owner. It can ride with uncomplect-audit ticket 12.
- 2026-12-15: closed by `afd5aeb9`. The two dead paths are gone from `PATH_EXEMPT_PATHS`, and `guardrails_free_fn_exempt_paths_exist` fails when an entry names no file under `src/`. The empty `clippy.toml` block and the unused `parking_lot` dependency are removed.
