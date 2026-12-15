# Comment-fixer carve-outs miss `sleep` reasons, `src/lib.rs` deny rationales, and `src/`-only enum doc scope

Type: grilling (HITL)
Status: open

## Question

Should `.agents/skills/chronicler-comment-fixer/SKILL.md` §Carve-outs list the remaining machine-enforced comment rules (`sleep has a reason (src)`, `sleep has a reason (tests)`, and `guardrails_clippy_denies_have_rationales`), and note that `check_enum_variant_docs` applies to `src/` only?

## Context

- **Source:** Retro of `test-suite-lean` ticket 04 (`T04 Comment Fixer`, 2026-12-13).
- Deleting the `//` line above `tokio::time::sleep(SUBMIT_SETTLE).await;` in `tests/browser/stub/options.rs:56` broke `guardrails_sweep_tests` (`sleep has a reason (tests)`, `tests/infrastructure/guardrails/mod.rs:408`, `test_hygiene.rs:13-40`) during `python build.py clippy`, costing a failed 2m04s run plus a 4m15s re-run.
- `.agents/skills/chronicler-comment-fixer/SKILL.md:104-114` lists 5 carve-outs and omits three machine-enforced rules in `tests/infrastructure/guardrails/mod.rs`: `sleep has a reason (src)` (`:267`), `sleep has a reason (tests)` (`:408`), and `guardrails_clippy_denies_have_rationales` (`:420`, `src/lib.rs`).
- The same section omits that `check_enum_variant_docs` (`:275`) sweeps `src/` only, causing `T04 Comment Fixer` to spare 6 test-enum variant docs in `tests/browser/stub/action_controls.rs:571-577`.

## More evidence (2026-12-14, `test-suite-lean` coordinator session `01a27189` and its sub-agents)

- Ticket 12: `enum PageUse` in `tests/browser/stub/support.rs` carries variant docs only because `check_enum_variant_docs` forces them; the cleaner shape is a `/// [TRIVIAL_ENUM]` marker with no variant docs. The enum doc scope question here covers `tests/` as well as `src/`.

## Comments

- 2026-12-15: the owner chose a fix; [Build: the comment finder reads Python, spec tags and `.mjs` correctly](189-build-comment-finder-fixes.md) builds it.
