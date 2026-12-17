# `.ruff.toml` sets Python lint rules, but no gate runs ruff

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

`.ruff.toml` sets a line length of 100 and a set of lint rules, but `build.py` never runs ruff, and `ruff` is not installed. Should the gate run ruff, or should the config go?

## Context

Source: `/retro` 2026-12-17 of the issue 221 sub-agent sessions (`trial.py resume`).

- **Known:** `.ruff.toml:2` sets `line-length = 100`. `grep ruff build.py scripts/` finds nothing, and `which ruff` is empty.
- **Known:** the comment-fixer session `01a283fb` spent about 6 calls (msgs 44–55) working out whether a rename that pushed lines past 100 would break a check, then wrapped them by hand. The implementer session `01a283ed` (msg 84) scanned for long lines itself and left a 108-character line that a later review removed.
- **I don't know** how many existing violations ruff would report, because ruff is not installed.

## Options

- **A.** Install ruff and run `ruff check` (and maybe `ruff format --check`) in `clippy` or `py-tests`, after fixing or baselining the existing violations.
- **B.** Delete `.ruff.toml`, so no agent reads it as a rule.
- **C.** Keep it as editor-only config and say so in a comment at the top of the file.
