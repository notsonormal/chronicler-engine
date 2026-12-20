# The server marks how the last Job ended, so the dashboard stops guessing it from a command name

Type: feature
Source: the issue 104 branch (`issue-104/busy-state-gap-scenarios`), 2026-12-20. Scenarios 54, 70 and 72 of `docs/specs/browser_dashboard.md`.

## Today (known, 2026-12-20)

- **The client decides whether a Job ended with its effect.** `endedWithItsEffect` in `assets/dashboard-action-area.js` tests the sent text against `/^\s*\/options(\s|$)/i` and looks for `.options-notice` in the dock. A Job that ended with no new story entry and no failure line gives the Action back, unless this test says its effect was the set in the dock.
- **The client therefore knows the name of one command.** A second command with an effect other than a story entry needs a second pattern in the script, and the pattern can drift from the server's parse of the command.
- **A failure line that could not be saved shows as Ready.** Scenario 70 covers it: the storage fails the write of the line, and the dashboard gives the Action back from the fact that no entry and no line appeared.

## Wanted

The server records how the last Job of each Game ended, and the status display carries it. The dashboard gives the Action back from that mark and does not read the command text.

Sizing (inferred, not built):

1. **State.** A per-Game "last Job ended" value in memory: done with its effect, failed, or stopped. It is written under the same hold as the end of the Job (`Job::end`, `JobWriter`). It is cleared by the events that clear the failure line (`failure_display.md` 26). It records `failed` also when the failure line could not be saved. Its place is the holder or the registry, not the Game row, since a restart loses no information the dashboard needs.
2. **Status attribute.** The status display renders it as a data attribute of the status element, beside `data-status`. `docs/diataxis/reference/frontend/dashboard.md` and the routes reference name the attribute.
3. **JS rewrite.** `endedWithItsEffect` and its regex go. `dashboard-action-area.js` gives the Action back when the mark is `failed` or `stopped`, or when the Job ended with no effect and no new entry.
4. **Model actions.** The gate model (`.agents/skills/verify-gate/model/VerifyGate.tla`) gains the mark as a written value of `TheJobEnds` and of the failure-line save, and as a cleared value for the events of `failure_display.md` 26. A rule says that a failed Job never leaves the mark "done". `verify-gate` runs and its mutants get one that drops the write.
5. **Tests in both tiers.** HTTP (`tests/http`): the status carries the mark after a done Job, a failed Job, a stopped Job, a Job whose failure line cannot be saved, and a Job in the tail. Browser (`tests/browser`): scenarios 54, 70 and 72 pass with no command regex in the script. The scenarios of `browser_dashboard.md` and `dashboard.md` gain the mark in their words.

## Done when

- The script has no pattern on the text of a command.
- Scenarios 54, 70 and 72 of `docs/specs/browser_dashboard.md` hold with the mark as their source.
- The gate and `verify-gate` pass.

## Open

- **Whether the mark is a new status or an attribute of the existing ones.** Not decided.
- **Whether it ships before the Go port.** The go-port map holds back changes that alter what the player sees. This one alters no visible text.
