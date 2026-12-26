# `validate_work_records.py` ignores linked `Blocked by` numbers and open blockers on resolved tickets

Type: build (AFK)
Status: open
Blocked by: —

## Question

Should `scripts/validate_work_records.py` parse markdown-linked ticket numbers in `Blocked by:` and fail when a `Status: resolved` ticket still lists an `open` or `claimed` blocker?

## Context

Source: `/retro` 2026-12-21 of the `new-worlds` integration audit (`9c2dc486-dfcb-40e0-8c44-da98a8340bdf`, audit scout `0bd5ceac-e6d6-490c-a34a-1baf8e8209e9`).

- **known** `scripts/validate_work_records.py:92` and `:235-242` match `Blocked by:` values only with `LEADING_NUMBERS = re.compile(r"^\d+(?:\s*,\s*\d+)*")`.
- **known** Tickets whose `Blocked by:` line uses markdown links (such as a link with label `36` to the blocker file) bypass `Blocked by:` validation completely.
- **known** `check_ticket_fields` takes only `ticket_numbers` and never checks whether a `Status: resolved` ticket points at an `open` or `claimed` blocker, though `docs/agents/issue-tracker.md:94` says a ticket is unblocked only when every blocker is `resolved`.
- **known** In `new-worlds`, merged Tickets 32 through 36 stayed `Status: open` while downstream Tickets 37 through 41 were `Status: resolved`, and `validate_work_records.py` passed.

## Done when

1. `scripts/validate_work_records.py` extracts comma-separated ticket numbers from both bare digits and markdown-linked ticket numbers in `Blocked by:` lines and checks that each exists in the map.
2. `scripts/validate_work_records.py` reports a violation when a `Status: resolved` ticket names a blocker whose `Status:` is `open` or `claimed`.
3. `scripts/tests/test_validate_work_records.py` covers both linked `Blocked by:` parsing and resolved-with-open-blocker failure, and `python build.py py-tests` and `python build.py validate-work-records` pass.
