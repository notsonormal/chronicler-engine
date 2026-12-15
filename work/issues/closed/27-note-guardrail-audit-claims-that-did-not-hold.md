# Claims from the 2026-11-28 guardrail audit that did not hold

Source: the guardrail audit of 2026-11-28. Each claim below was checked again at HEAD `e42069cf`, and each one failed its check.

This record exists so that the next reader does not re-derive these claims and act on them. The audit produced five findings that looked solid and were not.

## 1. "All 15 arch-lint `deny-scope-dep` rules are inert because the scope paths carry a `src/` prefix"

**False.** The rule fires. A deliberate `use crate::adapters::driven::storage as _arch_lint_probe;` at the top of `src/domain/model/action.rs` made `cargo nextest run --test architecture` fail with:

```
deny-scope-dep:model [ALD003] at src/domain/model/action.rs:4:30
  error: Model layer must be pure. The game rules cannot depend on the storage adapter.
Total: 1 error(s), 148 warning(s), 0 info(s) in 238 file(s)
```

Changing `[analyzer] root` from `./src` to `./` changed nothing, which is consistent: the rules already fire. The reading of `arch-lint-core` that produced the opposite conclusion was wrong somewhere between path stripping and scope matching.

## 2. "Two custom checks can never fire because `src/` is stripped before the rule sees the path"

**False at HEAD, and already fixed.** Both checks now key on a scope that is relative to `src/`: `HTTP_ADAPTER_SCOPE = "adapters/driving/http/"` (`layers.rs:51`, used at `:64` and `:173`). `check_handler_return_type` and `check_server_layer_boundaries` are live.

## 3. "The longest run of countable comment lines in `src/` is exactly 4, and every block of five or more physical comment lines hides behind a blank comment line"

**False.** A recount finds runs of 5, 6 and 8 countable lines. They sit inside `#[cfg(test)]` blocks, which `CfgTestTracker` (`style.rs:107-125`) skips on purpose. The earlier measurement ignored that skip. The conclusion drawn from it — that the comment-run rule shapes the layout of the codebase — is unsupported.

## 4. "The guardrail files exempt themselves from the inline-test-module ban"

**False.** `scripts/check_test_structure.py:88-89` applies that rule to `src/` only. The guardrail files that use inline `#[cfg(test)] mod` blocks are under `tests/`, which the script scans only for registration. They break no written rule.

## 5. "`free_fn` and `inherent_impl` can leave code with no legal home"

**Unsupported.** `inherent_impl` requires an impl to sit beside its type or in a folder named for the type (`path_ends_with_type_folder`, `inherent_impl.rs:100-111`). That is a different axis from the folder list in `free_fn`, which governs top-level free functions. No case was found where both rules apply to the same item and neither placement is legal.

## What the audit did establish

Three findings survived, and issues 24, 25 and 26 record them. Severity is not wired to behaviour. Two doc rules disagree, while an exemption matches by substring. Two registers carry entries that refer to nothing.

## Comments

The five claims above share one failure. Each was concluded from reading code. None was tested by making the rule fire. Two of them are cheap to test, and the test changes the answer.
- 2026-12-15 (owner decision): closed. This is a note, and no code or decision follows from it. The information stays in this file, under `closed/`. The audit of 2026-12-15 re-checked claims 2 and 4, and both still hold as written. Issues 24 and 25 are closed, and [issue 26](../ready/26-chore-dead-entries-in-the-guardrail-registers.md) is ready.
