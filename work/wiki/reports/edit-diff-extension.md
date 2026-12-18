# The edit-diff extension and the re-read baseline

On 2026-12-18 the owner chose to show the model the diff of each successful `edit`, and to leave bash output as Pi cuts it. The idea comes from Oppi (`huggingface/oppi`, `extension/oppi.ts`), a Pi harness that Hugging Face built from its harness leaderboard trajectories. Oppi itself was not installed, because it replaces Pi's system prompt and its `bash` tool, and plan mode then stops checking bash commands.

Look at this again when a Pi release changes the `edit` result text or `details.diff`, or after the follow-up measurement below.

## Decisions (2026-12-18)

- Only the edit change was built. Oppi's bash change keeps the start and the end of long output. The owner dropped it: Oppi backs it only with where errors sit in long output (the last error is near the end 66 % of the time, the first error near the start 33 %), not with a measured gain, and it carried most of the complexity (it depends on the text of Pi's truncation marker, needs its own path for timed-out commands, and changes the TUI).
- The extension uses Pi's `tool_result` hook, not `registerTool`, so Pi's `edit` tool, plan mode and the permission system stay unchanged. It lives in `agent-extensions` as `pi/extensions/edit-diff/`, on branch `edit-diff` at `agent-extensions@83e36f7`. It rewrites only the first text block, so `smoke-break`'s reminder block survives. The diff is capped at 3,000 characters.
- The read tool's image change from Oppi was left out.

Facts checked in Pi 1.10.0 on 2026-12-18: the TUI draws the edit view from `details.diff` and the bash view from the result text. A bash command that times out or is aborted throws, and the agent loop turns that into `details: {}`. Providers in `pi-ai` never send `structuredContent` to the model; only codemode scripts read it.

## Baseline before the change (2026-12-18)

`scripts/edit-rereads.mjs` on branch `edit-rereads` (`agent-extensions@6195541`) scanned 5,286 sessions from both machines (2026-06-27 to 2026-12-18), with 20,515 successful edits. All of them returned only "Successfully replaced". A re-read is a `read` of the same file within the next 3 tool calls; the bash variant also counts `cat`/`sed -n`/`head`/`tail`/`grep`/`nl` with the file's basename, so it is an upper bound.

| Group | Edits | `read` within 3 | `read` or bash within 3 |
|---|---|---|---|
| Overall | 20,515 | 7.9 % | 24.9 % |
| claude-opus-5-5 | 1,536 | 2.8 % | 32.6 % |
| deepseek-v4.1-flash | 5,272 | 7.4 % | 28.8 % |
| MiniMax-M3 | 3,106 | 13.4 % | 27.8 % |
| kimi-for-coding | 1,573 | 10.1 % | 12.1 % |

Our `read` rate (7.9 %) is already below Oppi's "with a diff" figure (9–12 %), so the gain here is likely smaller than Oppi's numbers suggest (inferred).

**Update, 2026-12-18 (code review):** the bash column above is wrong. The first script counted a bash call when the file's basename and a read command appeared anywhere in it, so `git add foo.rs && … | tail -1` counted. It also would have excluded the edit-diff results from the rerun, because it kept only results that start with "Successfully replaced". `agent-extensions@55cb8c0` fixes both: it splits a command on `&&`, `||`, `;`, `|` and newlines, counts only a part that starts with a read command and names the file by path, and reports "bare success" and "diff shown" edits side by side. Corrected baseline (20,527 bare-success edits): `read` within 3 is still 7.9 %; `read` or bash within 3 is 16.3 % (Opus 14.8 %, deepseek-v4.1-flash 18.3 %, MiniMax-M3 19.6 %, kimi-for-coding 11.5 %).

## Release (2026-12-18)

Merged and tagged as `agent-extensions@v0.1.14` (`11dcc61`), which also commits `package-lock.json`: Pi's git install (`npm install --omit=dev --legacy-peer-deps`) installs nothing from the package with or without it, so the reason `9cb2e08` gave for ignoring it does not hold. `chronicler-engine@7ec4dd75` loads it on minipc; a sub-agent's edit showed the diff the same day. The `wsl` machine still needs `pi update`. The comparison window starts on 2026-12-18.

To compare, rerun `node scripts/edit-rereads.mjs --since 2026-12-18` (from `agent-extensions@55cb8c0` or later) after one or two weeks of use, and compare the "diff shown" rows with the "bare success" rows per model.
