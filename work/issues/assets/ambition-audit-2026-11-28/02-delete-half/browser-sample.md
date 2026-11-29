# Browser tier: 15-scenario overlap sample (measure only, no code change)

Sample rule: every 14th `#### Scenario` heading across `docs/specs/browser_*.md` (rg order), plus 27.2 and 26.2 to reach two more files.
For each scenario I read the Gherkin and searched `tests/http/` for a test that asserts the same Then lines.

| Scenario | What the Then lines check | http-tier overlap |
|---|---|---|
| 30.2 Cancel edit restores text | DOM: textarea removed, text restored | none (client only) |
| 30.16 Failed save releases edit lock | DOM attribute `data-editing-entry` | none (client only) |
| 44.3 New server id loads the screen | client reload on a changed `server` | partial: `changes.rs` checks the answer carries `server`; the reload is client only |
| 44.17 Failed save keeps dialog open | notice sentence + dialog state | partial: `answer_words.rs:384` checks "The Game was not renamed."; dialog state is client only |
| 44.32 Direct morph skips a control in flight | screen-script morph | none |
| 44.47 Unanswered ask shows the Unreachable banner | client timeout | none |
| 42.5 Busy Game refuses a story write | notice + editor kept open | partial: `races.rs` checks 409 "Still thinking..."; editor state is client only |
| 16.10 Status error after a preview confirm | status display text | partial: `failure_display.rs` 38.3 checks the clamped status line |
| 16.26 Open Details survives a load | DOM `open` state | none |
| 16.40 Failed confirm keeps the preview open | client state | none |
| 16.54 Send for a stale Game keeps the typed text | notice + input | partial: `screen.rs:434` checks the Game header refusal; the kept text is client only |
| 16.69 Pending state ends with its answer | client state | none |
| 16.84 Action input keeps focus through a send | focus | none |
| 27.2 Posture select keeps focus | focus | none |
| 26.2 Current set survives a page reload | dock after reload | partial: the dock part renders the stored offered set (`options.rs`); the reload is client only |

Result (known, for this sample): 0 of 15 browser scenarios are fully duplicated by an http test. 6 of 15 have an http test for the server half only. The other 9 check client-only behaviour (focus, DOM state, morphing, timeouts).

Inferred: deleting the browser tier deletes the only check of client behaviour. It is not a duplicate-removal; it is an owner decision to stop specifying client behaviour.

Gate time, from `logs/build_history.txt` of the main checkout (known): passing full gate median 354 s (13 runs since 2026-11-14), `--no-browser` median 132 s (8 runs), so the browser tier costs about 220 s of the 354 s (62%). The only passing `browser`-alone run took 256 s.
