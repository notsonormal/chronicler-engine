# Retry a model call that gets HTTP 429, and record how long each call took

Type: feature
Source: new-worlds tickets 19 and 24. The owner accepted it on 2026-12-19 (proposal 48 of the ticket 24 results).

## Today (known, 2026-12-19, unless marked)

- **The engine does not retry a call that gets HTTP 429, "too many requests".** It turns the failure into `GenerationFailureKind::RateLimited` (`src/domain/model/state/generation_status.rs:210`). The player then sees "Too many requests. Wait a moment and try again." A code search of `src/adapters/driven/llm/` finds no retry, no wait and no `Retry-After` handling.
- **Two ticket 19 playtests lost a call this way.** One was the kidnapping event of the first Killer run (`~/.local/share/chronicler-evidence/new-worlds/pk-girl-objectives-trials-2/killer-lost-kidnapping-429/`). The other was a Narration of a Socialiser run (`~/.local/share/chronicler-evidence/new-worlds/pk-girl-objectives-trials-2/socialiser-stopped-rate-limit/`). The blind player has no Retrigger, so a lost event stays lost.
- **The eval tools already retry.** After a 429, `scripts/eval/provider.py` waits and sends the call again, up to 5 tries. On 2026-12-19, four replays ran 16 calls at once and lost no call.
- **The timeout.** A call times out after 180 s by default (`DEFAULT_CALL_TIMEOUT_SECS`, `src/domain/model/settings.rs:484`), and a Connection can set its own. A timed-out call fails and is not retried (inferred from the same code search).
- **No call time.** The `llm_messages` table stores `created_at`, but not how long a call took (`src/adapters/driven/storage/utils/schema.sql`).

## Done when

- A call that gets HTTP 429 waits and is sent again, up to 3 times, with a longer wait each time. When the provider sends `Retry-After`, the wait follows it, up to a cap. After the last try, the call fails as it does today.
- The Game stays busy while the engine waits, and the player sees no failure until the last try fails.
- Each stored call records how long it took, the waits of its retries included.
- A scenario states the retry. A test with a scripted 429 shows the retries, the wait, and the failure after the last try.

## Open

- **A timeout for each kind of call.** A Narration needs much longer than a short JSON answer. The timeouts wait for the call times that this issue records.
- **Rust now or the Go port.** The go-port map holds back features that change what the player sees until after the switch.

## Comments

### 2026-12-24 — More evidence, and two more causes

The [test and trial audit](../../wiki/reports/test-and-trial-audit-2026-12-23.md) counted 9 of 92 stored Games that stopped early. Three stopped on a 429, two on a 503 and two on an empty answer. This issue covers the 429 only.

- **Open:** does the same retry also cover a 503 and an empty answer? Recommended: yes, because they were as common as the 429 and a new try is the normal remedy.
- `scripts/trial.py` gets no retry of its own. A retry in the engine serves the player and the trials.
- Go has no retry either (known, `chronicler-engine-go@ad4735d`: `internal/adapters/llm/llm_test.go` expects one attempt).
