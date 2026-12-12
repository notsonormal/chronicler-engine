# Duplicate scenario numbers in one spec file pass spec validation

Type: grilling (HITL)
Status: open
Blocked by: —

## Context

During the document review of [issue 81](../../../issues/closed/81-feature-multiple-starting-scenarios-as-opening-swipes.md) (2026-12-12, session `01a26c49-9a01-76a3-8581-0c8c5d5d7bc0`), the reviewer noticed that `docs/specs/games.md` defines two different scenarios both numbered `20.74`:
- `docs/specs/games.md:347` (tagged in `tests/http/games_authors_note.rs:69`)
- `docs/specs/games.md:532` (tagged in `tests/http/games_fragment.rs:927`)

`python build.py spec-coverage` (`scripts/validate_feature_spec.py`) passed without warning because it stores declared scenario IDs in a set rather than checking for duplicates within a spec file. As a result, a test tag for `20.74` cannot tell the two scenarios apart, and an uncovered duplicate passes coverage silently if its twin is covered.

## Question

Should `scripts/validate_feature_spec.py` fail when a spec file declares the same scenario number twice (and renumber the duplicate `20.74` in `docs/specs/games.md` and its test tag)?

## Options

- **A (recommended):** Make `scripts/validate_feature_spec.py` reject duplicate scenario IDs within the same spec file (with a unit test in `scripts/tests/`), and renumber the second `20.74` in `docs/specs/games.md` and its test tag.
- **B:** Reject duplicate scenario IDs across the whole `docs/specs/` tree as well (note: `games.md` and `settings.md` both use the `20.x` prefix today, so this requires checking whether any `20.x` numbers collide across files).
- **C:** Leave `validate_feature_spec.py` as-is and only fix the duplicate `20.74` by hand.
