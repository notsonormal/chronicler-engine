# Tools for a small private coding-agent eval

Researched 2026-12-24. Sources are primary: official docs, repositories, release pages, terms pages, and the installed CLIs. Each claim is marked **known** (with a URL or file path) or **inferred**.

## Answer

**Write a small custom script.** **known** — no maintained framework matches this job without adding something the machine does not have.

What the job needs is narrow:

- about 8 model + effort configs, in two harnesses (`pi` and `agy`), on one Go repository;
- one grade per run, from the repo's own `scripts/gate.sh`, on a fresh copy of one past commit;
- a record of pass/fail, tokens, wall time and transcript.

Both harnesses already give a machine-readable run in one command. **known** — `pi --mode json` and `agy --print --output-format json` both return per-run status, token usage, and an event stream (probes below). A Python script of roughly 200–400 lines can mine tasks from the Go repo's git history, seal each task as a single-commit git repo, run each config, run the gate, and write one JSON file per attempt. Nothing else needs to be installed: no Docker, no cloud account.

Every framework I checked is worse for this shape:

- **Harbor** has ready adapters for both `pi` and `agy`, isolation, network policies, verifier sandboxes and a viewer. It needs a container runtime (Docker by default). This container has no Docker, podman, sbx, bubblewrap or firejail, and user-space mounts are denied. Its `agy` adapter also expects a Gemini API key, ADC, or gateway, not the consumer subscription login. **known** — probe and docs below.
- **Inspect AI** is the same story with Python tasks and Docker sandboxes; there is no built-in adapter for `pi` or `agy`.
- **promptfoo** can wrap any executable through its `exec:` provider, but it is built for prompt/assertion evals, not "run the repo's 3-minute gate on a sealed copy". Its isolated-workspace feature only covers its SDK providers.
- The five small "mine tasks from your own commits" tools are single-author, 0–1 stars, with no releases. Two of them (`harness-bench`, `commitbench`) leave the fix commit reachable in the agent's git history.

Sizing, **known** from `scripts/gate.sh`: one gate runs at a time per machine through a slot (`.env`, `gate.sh` header). Eight configs × 20 tasks × one 3-minute gate is about 8 hours of gate time before agent time. **inferred** — pick 10–15 tasks and the cheapest gate step that still proves correctness, and run configs one after another.

What would change the answer:

1. **Docker or another sandbox runtime appears on the machine** and the eval grows to several repos or repeated sweeps. Then Harbor is better: it already has `pi` and `antigravity-cli` agents, network allowlists, separate verifier sandboxes, token/cost/timing records and an ATIF trajectory. Check the `agy` credential path first (API key vs subscription).
2. **You want rubric or pairwise judging of the agent's answer text or diff, not a test gate.** Then promptfoo (`exec:` provider, `llm-rubric`, `agent-rubric`, `--repeat`) is a real fit with no Docker; a script would have to reimplement its report UI and judges.
3. **The Go gate cannot be run per task** (too slow, or needs services). Then the task design changes first, not the tool.

## 1. Tools alive in late 2026

### Harbor

- What: framework from the Terminal-Bench team that runs an agent in a per-trial sandbox against a task, then runs the task's verifier. A task is `instruction.md`, `task.toml`, `environment/Dockerfile`, `solution/solve.sh`, `tests/test.sh`; the verifier writes a reward to `/logs/verifier/reward.txt` or `reward.json`. **known** — `docs-mintlify/tasks/overview.mdx` in the cloned repo (2026-12-24).
- Version and licence: v0.31.0, released 2026-12-21; Apache-2.0; GitHub push 2026-12-23. **known** — https://github.com/harbor-framework/harbor/releases/tag/v0.31.0, https://pypi.org/project/harbor/, GitHub API 2026-12-24.
- Docker or cloud: Docker is the default sandbox; the environment list also has podman, sbx, singularity, Apple containers and many cloud providers (Daytona, Modal, E2B, LangSmith, …). **known** — `src/harbor/models/environment_type.py`, `docs-mintlify/getting-started/installation.mdx`.
- Arbitrary CLI agent: yes. Pre-integrated agents include `pi`, `antigravity-cli`, `claude-code`, `codex`, `gemini-cli` and ~40 more. A custom agent extends `BaseInstalledAgent` and is passed as `--agent module.path:ClassName`. **known** — `docs-mintlify/agents/pre-integrated-agents.mdx`, `docs-mintlify/agents/custom-agents.mdx`.
- The `pi` adapter: installs `@earendil-works/pi-coding-agent` by npm inside the sandbox and runs `pi --print --mode json --session-dir /logs/agent/pi/sessions --provider … --model …`. It forwards `ANTHROPIC_OAUTH_TOKEN` when set and accepts `--thinking` (reasoning effort), `max_turns`, skills, MCP. **known** — `src/harbor/agents/installed/pi.py`.
- The `agy` adapter: requires `GEMINI_API_KEY` (or `AGY_ADC_AUTH`/`AGY_LLM_GATEWAY_URL`), writes `"modelProvider": "gemini"`, runs `agy --dangerously-skip-permissions --print-timeout 24h --output-format stream-json --add-dir "$PWD" --model … --effort … --prompt=…`. It accepts a local `binary_path` to upload a build. **known** — `src/harbor/agents/installed/antigravity_cli.py` in the 2026-12-24 checkout.
- Isolation: one container per trial; separate verifier container optional; network modes `public`, `no-network`, `allowlist` (with `allowed_hosts`), set per environment, agent phase and verifier phase; `docker` supports all three. **known** — `docs-mintlify/tasks/network-policies.mdx`.
- Grading: the task's own test script, any language, reward 0–1 or labelled; RewardKit adds weighted/LLM-judge criteria. **known** — `docs-mintlify/tasks/verifier.mdx`, `docs-mintlify/rewardkit/quick-start.mdx`.
- Records: `TrialResult` has `agent_result` (`n_input_tokens`, `n_cache_tokens`, `n_output_tokens`, `cost_usd`, per-model `model_usage`), `verifier_result.rewards`, `exception_info`, and timings for environment setup, agent setup, agent execution and verifier. Trajectory in ATIF format; logs synced to the host; `harbor view jobs` browses them. **known** — `src/harbor/models/trial/result.py`, `src/harbor/models/agent/context.py`, `docs-mintlify/results/view-job-results.mdx`.
- Setup effort: `uv tool install harbor`, write a task directory (Dockerfile must install Go, Node, Playwright/Lightpanda for the gate), then `harbor run -p <task> -a pi -m …`. In practice: medium–high for this Go gate, because the gate needs Node 24, Lightpanda, Python and Go inside the image (README of `/workspace/chronicler-engine-go`).
- On this machine: **cannot run.** `docker` is not installed and there is no `/var/run/docker.sock`; `podman`, `sbx`, `singularity` are not installed either. **known** — `command -v`, `ls` probes 2026-12-24.

### Inspect AI

- What: UK AI Security Institute's Python eval framework. Tasks = dataset + solver/agent + scorer; logs are `.eval` files in `./logs`. **known** — https://github.com/UKGovernmentBEIS/inspect_ai README, https://inspect.aisi.org.uk/eval-logs.html.md.
- Version and licence: 0.3.298, 2026-12-16; MIT; GitHub push 2026-12-24. **known** — PyPI JSON, GitHub API 2026-12-24.
- Docker or cloud: Docker sandboxes are built in for `bash()`, `python()`, `text_editor()` and for `sandbox_agent_bridge()`; other sandbox extensions exist. **known** — https://inspect.aisi.org.uk/sandboxing.html.md, https://inspect.aisi.org.uk/agent-bridge.qmd (in clone).
- Arbitrary CLI agent: not out of the box. `sandbox_agent_bridge()` launches a CLI that speaks OpenAI/Anthropic/Google API through a localhost proxy; `inspect_swe` provides Claude Code and Codex CLI agents; anything else is a custom `@agent` that calls `sandbox().exec()`. **known** — `docs/agent-bridge.qmd`, https://github.com/meridianlabs-ai/inspect_swe README.
- Grading: deterministic scorers, model-graded (`model_graded_qa`, rubrics), custom scorers; multiple metrics. **known** — https://inspect.aisi.org.uk/scorers.html.md.
- Records: full transcript and events in `.eval` logs, token usage, wall time, `inspect view` viewer. **known** — https://inspect.aisi.org.uk/eval-logs.html.md.
- Setup effort: high for this case. One writes a Python task, a Dockerfile for the Go gate environment, a custom agent that shells out to `pi` or `agy` (and parses its JSON), and a scorer. No built-in `pi`/`agy` integration was found.
- On this machine: Docker needed for the CLI-agent path; not available.

### SWE-bench (SWE-bench/SWE-bench)

- What: benchmark code and harness for the public SWE-bench datasets (verified, lite, multimodal, multilingual); the v5 CLI builds task images from a task repo and runs predictions. **known** — https://github.com/SWE-bench/SWE-bench README.
- Version and licence: MIT; last push 2026-09-18; no GitHub release. **known** — GitHub API 2026-12-24.
- Relevance: built around its own public datasets and Docker images. Adapting it to a private Go repo would mean reimplementing its task spec. **inferred** — README and `swebench dataset check` description.

### promptfoo

- What: CLI/library to evaluate prompts, agents and RAGs; "part of OpenAI" per its README, MIT licensed, evals run locally. **known** — https://github.com/promptfoo/promptfoo README.
- Version and licence: 0.128.0, 2026-12-13; MIT; push 2026-12-24. **known** — GitHub API 2026-12-24.
- Docker or cloud: no account needed; local. Sandboxing is your own job ("A workspace keeps calls from affecting each other, but it isn't a sandbox"). **known** — https://www.promptfoo.dev/docs/guides/evaluate-coding-agents/ (docs, page dated 2026-12-23), `site/docs/guides/evaluate-coding-agents.md`.
- Arbitrary CLI agent: yes via the `exec:` provider — an executable gets prompt, options and context, stdout becomes the response; shell syntax must be in a wrapper script. Built-in coding-agent providers are Codex SDK, Codex app-server, Claude Agent SDK, OpenCode SDK, Open Interpreter — not `pi` or `agy`. **known** — https://www.promptfoo.dev/docs/providers/custom-script/, `docs/agents/coding-agent-provider-taxonomy.md`.
- Isolation: `copy_working_dir` (clone or copy per call) only for the Claude Agent SDK, OpenAI Codex SDK and OpenCode SDK providers. **known** — same guide.
- Grading: deterministic assertions, JavaScript/Python assertions, `llm-rubric`, `agent-rubric`, `select-best` (pairwise), tracing assertions (`trajectory:step-count`, `trajectory:tool-used`), `--repeat N`, cost/latency thresholds. **known** — https://www.promptfoo.dev/docs/configuration/expected-outputs/ , guide.
- Records: outputs, pass/fail, token usage/cost/latency when the provider supplies them; web viewer and CSV/JSON export. With `exec:` the wrapper would have to print the agent transcript and metrics. **known** — custom-script doc, taxonomy doc.
- Setup effort: low for prompt-and-judge; medium for a sealed Go copy plus gate, which all lives in the wrapper script and Python assertion. **inferred**.

### Braintrust

- What: eval/tracing platform with SDKs and a `bt` CLI; `bt eval` runs eval files locally. **known** — https://docs.braintrust.dev/reference/cli/quickstart.md.
- Version and licence: `bt` v0.39.0, 2026-12-21, Apache-2.0; Python SDK `py-sdk-v0.59.0`, 2026-12-21, Apache-2.0; repos active 2026-12-24. **known** — GitHub API 2026-12-24.
- Cloud account: the CLI authenticates with `BRAINTRUST_API_KEY` or a saved profile; the UI and datasets live in the Braintrust service. **known** — quickstart doc. Whether `bt eval` can record nowhere was not checked; the docs show API-key auth first. **inferred** — a cloud account is the normal path.
- Arbitrary CLI agent: no built-in coding-agent harness; the eval function shells out itself. No sandbox, no repo-task mining. Same class as LangSmith.

### LangSmith

- What: LangChain's tracing/eval platform; Python SDK `evaluate(..., upload_results=False)` runs an evaluation locally without recording anything. `langsmith` 0.18.3 on PyPI; `langsmith-cli` v0.9.1, 2026-12-24, MIT. **known** — https://docs.langchain.com/langsmith/local.md , GitHub API, PyPI.
- Relevance: the local path still expects a LangSmith `Client` and dataset object; it is not a coding-agent task runner. **known** — local.md example.

### Vendor eval products

- OpenAI's Evals product is migrating ("Migrate from Evals" in its docs); promptfoo is now part of OpenAI. **known** — https://developers.openai.com/llms.txt and promptfoo README. None of the vendor products is a local, private, repo-history task miner for `pi`/`agy`. **inferred**.

### Tools that build tasks from your own repo's commits or PRs

Five small repos appeared in searches (sources on GitHub, read 2026-12-24):

| Tool | Licence, latest, push | What it does | Isolation | Agent driver | Grade | Records | Problems |
|---|---|---|---|---|---|---|---|
| **agentbench-local** | MIT, v0.1.0 2026-09-20, push 2026-11-29, 0 stars | Mines merged/squashed PRs from test+source changes; human review step | Sealed workspace: copies base tree into new repo with one orphan commit; held-out tests kept outside | Command template with `{{prompt}}`, `{{workdir}}` | Patch applied to pristine base + held-out tests; after-pass only (no fail-at-base check) | Wall time, patch, result JSON; tokens only by heuristic scan of `~/.claude/projects` or `~/.codex/sessions` | Needs PR-style merge/squash subjects; TS build step; single author |
| **Bench** (Celaris-dev1) | Apache-2.0, no release, push 2026-09-25, 0 stars | Mines fix/bug commits changing tests+source; verifies fail-then-pass in a worktree; optional Docker with `--network none` for verification | `git archive` into a brand-new single-commit repo; held-out tests injected after agent stops | `shell:<cmd>` with `BENCH_PROMPT_FILE`, cwd = worktree | Test run in clean tree with held-out tests; gold/noop baselines; pass-rate drift report | Exit codes, diffs, timings, failure classes; optional Claude classification | Go code (needs Go 1.24), 0 stars, Postgres/JSON; gate itself is run by `scripts/gate.sh` only if wrapped as `shell:` |
| **RepoTrials** | Apache-2.0, v0.1.0 2026-08-15, push 2026-12-01, 1 star | Mines local history for changes touching **Python** implementation and tests; BASE/RED/GOLD validation; exports Harbor tasks | Vault outside workspace; one-commit synthetic repo | Any command agent | Frozen set of changed source files + JUnit FAIL_TO_PASS / PASS_TO_PASS | JSON Schemas, run records | Python tests only — not this Go repo |
| **harness-bench** | MIT, no release, push 2026-12-13, 0 stars | Mines commits changing implementation + tests; applies test hunks to parent | **Linked `git worktree`** of your repo — full history reachable, fix commit is in `git log` | `claude-code`, `codex`, `opencode`, `damon`, mock; env override for binary | Tests 0.60 + diff similarity to reference 0.30 + no-regression 0.10 | Exit code, wall time, files/lines, test counts, regressions; "No cost accounting" | History leak; diff-similarity scoring rewards copying the original; git worktree shares `.git` |
| **commitbench** | MIT, no release, push 2026-11-28, 0 stars | Hand-authored case manifests (repo, commit, hidden tests); not a miner in the quickstart | `git clone --local --no-checkout` of the repo, then `checkout <commit>^` — **full history is present**; optional `clear` of listed paths | Any command with `{prompt}` / `{workspace}` | Overwrites hidden tests from the shipped commit after the agent exits, runs `test_command` | Duration, exit codes, diff stats, touched hidden tests, JSON/Markdown report; no tokens | History leak unless the clone is stripped; case-per-file setup |

The design lesson is shared by the three that isolate properly (`agentbench-local`, `Bench`, `RepoTrials`): copy the base tree into a **new repository with a single commit**, keep the held-out tests outside it, and grade the agent's patch in a separate checkout. That is about 40 lines of git in a script.

## 2. Can the installed harnesses run headless?

Probes on 2026-12-24 in `/tmp/eval-probe/`; each harness got trivial one-line "reply OK" prompts only.

### `pi` 1.10.0

Installed: `pi --version` → `1.10.0` (npm registry latest is 1.11.0, GitHub release 2026-12-21; docs at `/home/node/.pi/agent/install/releases/1.10.0/node_modules/@earendil-works/pi-coding-agent/docs/`).

- **Non-interactive:** yes. `-p`/`--print` writes final text; `--mode json` writes JSONL events and exits; `--mode rpc` is long-lived JSONL. **known** — `docs/cli.md`, `docs/cli-integration.md`, `docs/json.md`.
- **Model and thinking:** `--provider <name> --model <id>` (or `provider/id`), `--thinking off|minimal|low|medium|high|xhigh|max`, or `--model sonnet:high`. **known** — `docs/cli.md`.
- **JSON output:** first record `{"type":"session",…}`, then `agent_start`, `turn_start`, `message_start/update/end`, `tool_execution_*`, `turn_end`, `agent_end`, `agent_settled`. `message_end` carries the assistant message with `usage: {input, output, cacheRead, cacheWrite, reasoning, totalTokens, cost: {input, output, cacheRead, cacheWrite, total, totalFromProvider}}`. Streaming deltas are trimmed; `message_end` is authoritative. **known** — `docs/json.md`; observed in probe:
  - DeepSeek: `pi --mode json --no-session --no-extensions --no-skills --no-context-files --no-approve --model neuralwatt/deepseek-v4.1-flash --thinking low -p "…"` → exit 0, 15 events, usage `input 1535, output 3, totalTokens 1538, cost.total 0` (`totalFromProvider: false`), final `agent_settled`.
  - Anthropic (OAuth, auth check: `{"status":"ready","provider":"anthropic","authType":"oauth"}`): with `--agent-dir /tmp/eval-probe/agentdir` containing only copies of `auth.json` and `models.json`, `--model anthropic/claude-sonnet-5-6 --thinking low` → exit 0, usage `input 4, output 4, cacheWrite 2418, cost.total 0.01944`. Stderr warning: `Model "claude-sonnet-5-6" not found for provider "anthropic". Using custom model id.` **inferred** cause: `models-store.json` (the catalog cache) was not copied into the agent dir; `pi --list-models` in the default agent dir lists `anthropic claude-sonnet-5-6`.
- **Session files:** JSONL under `<agent-dir>/sessions/` grouped by cwd; `--session-dir` moves them; `--no-session` keeps the run in memory and writes no session file. **known** — `docs/sessions.md`, `docs/cli.md`. Not verified whether `--no-session` still creates other files under agent dir.
- **Turn off extensions, skills, past sessions, project config:** `-ne/--no-extensions` (also disables built-in `mcp`, `codemode`, `tool_search`), `-ns/--no-skills`, `-np/--no-prompt-templates`, `-nc/--no-context-files` (skips `AGENTS.md` / `CLAUDE.md`), `--no-mcp`, `-na/--no-approve` (ignore project-trusted config in headless modes, which cannot prompt for trust), `--no-session`, and `--agent-dir <fresh dir>` to leave the user's `settings.json`, `packages`, `extensions`, `sessions` behind. **known** — `docs/cli.md`, `docs/security.md`, `docs/configuration.md`.
  - Caveat: `--no-extensions` also removes the **local `nw-daily` virtual provider** (DeepSeek V4.1 Flash on the daily plan), because it is registered by a local extension. **known** — `~/.pi/agent/extensions/neuralwatt-daily/index.ts` (`// Virtual: nw-daily/deepseek-v4.1-flash`); observed: `--provider nw-daily` → `Unknown provider "nw-daily"` under `--no-extensions`, while `pi --list-models` in the default env lists `nw-daily/deepseek-v4.1-flash`. Options: add `-e ~/.pi/agent/extensions/neuralwatt-daily`, or use `neuralwatt/deepseek-v4.1-flash` (worked in the probe).
  - The Anthropic OAuth probe ran with `--no-extensions` (the copied agent dir had none) and returned OK, so the `@gotgenes/pi-anthropic-auth` shaping extension is not required for a short call. **known** — probe. One call is weak evidence for long runs. **inferred**.
- **Tokens and cost:** per-message `usage` and `cost` in JSONL and in the session file (`{"type":"message", … "usage":{…}}`, `{"type":"usage", …}` records). Cost is computed from the model catalog price; `totalFromProvider: false` shows the provider did not report it, so it is a list-price estimate, not a bill or quota measure. **known** — `docs/session-format.md`, `docs/json.md`, probe.
- **Blocker found:** none for headless runs. Two gotchas: the `--print` flag takes the prompt; and the copied agent dir needs `models-store.json` (or the warning above).

### `agy` 1.6.4

Installed: `agy --version` → `1.6.4`; the binary is dated 2026-12-24. `https://antigravity.google/api/releases.json` (fetched 2026-12-24) lists latest CLI 1.5.30, 2026-12-12 — the installed binary is newer than the published list. **known** — not explained.

- **Non-interactive:** yes, `-p`/`--print`/`--prompt`, with `--output-format text|json|stream-json`, `--input-format text|stream-json`, `--print-timeout`, `--json-schema`. **known** — `agy --help`, https://antigravity.google/docs/cli/headless.md.
- **Argument-order gotcha:** `agy --print --output-format json "prompt"` exits 2 with `Error: --print took "--output-format" as its prompt`. Put flags before `--print "prompt"`, or write `--print=…`. **known** — probe.
- **Model and effort:** `--model gemini-4-neon-low` (IDs from `agy models`: `gemini-4-neon-{low,medium,high,xhigh}`, `gemini-helium-{…}`, `gemini-4-carbon-*`, `gemini-4-hydrogen-*`), `--effort none|low|medium|high|xhigh|max`. Also `--mode`, `--agent`, `--add-dir`, `--sandbox`, `--dangerously-skip-permissions`, `--settings <json|file>` (session-only settings). **known** — `agy --help`, `agy models`.
- **JSON output:** observed:
  - `--output-format json` (gemini-4-neon-low, effort low, `--disable-slash-commands --dangerously-skip-permissions`): exit 0, one line: `{"conversation_id":"…","status":"SUCCESS","response":"OK\n","duration_seconds":2.34,"num_turns":1,"usage":{"input_tokens":12708,"output_tokens":24,"thinking_tokens":22,"cache_read_tokens":0,"total_tokens":12732}}`.
  - `--output-format stream-json`: `init` (model, cwd, **full tool list** including browser, subagents, web search, MCP, and `permission_mode`), `step_update` events (`user_input`, `agent_response` with `text_delta` and per-step `usage`, `tool` with `tool_info.name/parameters/output`, `checkpoint`), final `result`. **known** — probe; https://antigravity.google/docs/cli/headless.md.
  - Tool steps expose commands and output; a wrapper can record them as a transcript. No dollar cost in either format. **known** — probe.
- **Token and quota use:** tokens come from the JSON/stream result (`usage` per step and cumulative). Quota: `agy usage --json` prints groups with weekly and 5-hour `remaining_fraction` and `reset_time`; observed 2026-12-24: Gemini Models weekly 37%, 5h 98%; Claude and GPT models 100%/100%. `agy usage` is documented as unavailable with a Gemini API key (check AI Studio instead). **known** — probe, https://antigravity.google/docs/cli/commands/usage.md.
- **Sessions and state:** headless runs are written to `~/.gemini/antigravity-cli/conversations/<uuid>.db` (535 conversations, 1.93 GB on 2026-12-24), `history.jsonl`, `log/`, `brain/`. The 1.6.4 changelog says new `-p` runs are excluded by default from Remote Control lists, search and `@conversation:` completions until resumed interactively, and adds a `showHeadlessSessions` setting; they still appear in `/resume` and Agent View by default. Some `implicit/` and `clipboard`-like per-conversation dirs exist; the Agent View shows past conversations in the same cwd. **known** — `agy changelog`, `ls ~/.gemini/antigravity-cli`.
  - **No clean-profile flag:** `--help` has no `--agent-dir`/`--config-dir`. Changing `HOME` moves all state to a fresh `~/.gemini/antigravity-cli` and `~/.gemini/config` (observed), but then cached credentials are absent and `agy` answers `Authentication required` and waits for a pasted code until timeout. **known** — probe with `HOME=/tmp/eval-probe/fakehome2`. So an eval can either share `HOME` (and the conversation store) or copy the credential files into a per-run HOME (credentials: `~/.gemini/antigravity-cli/antigravity-oauth-token-unified`, `~/.config/antigravity/credential-user-scope`; copying them per run was not tested). **inferred** for the copy.
  - The binary has no environment variable for a config dir in its strings (searched for `AGY_*`/`ANTIGRAVITY_*`). **known** — `strings`. An undocumented variable may exist. **guessed**.
- **Blockers found:** none for headless runs; the only blocker to a **clean per-run state** is that `agy` has no config-dir override, so past conversations and the user's `~/.gemini/config` (rules, skills, agents) are visible unless you use a separate HOME and re-supply credentials. Also `--dangerously-skip-permissions` or `--mode` plus allow/deny rules in `~/.gemini/antigravity-cli/settings.json` currently trust `/workspace/chronicler-engine` only; a sealed copy under `/tmp` is not in `trustedWorkspaces`. **known** — `~/.gemini/antigravity-cli/settings.json`.

### Codex CLI (future GPT subscription)

Not installed here. Docs: `codex exec` is the documented scripted mode; `--ephemeral` avoids session rollout files; `--sandbox workspace-write` / `read-only` / `danger-full-access`; `--ignore-user-config` skips `$CODEX_HOME/config.toml`; `--cd` sets directory. Headless login uses `codex login --device-auth` (beta) or copying `~/.codex/auth.json`. **known** — https://developers.openai.com/codex/noninteractive.md, https://developers.openai.com/codex/auth.md. The same docs say: "Use API key authentication for programmatic Codex CLI workflows, such as CI/CD jobs." **known** — auth.md.

## 3. Do the subscription terms allow scripted headless use?

Not legal advice; quotes as fetched on 2026-12-24.

### Anthropic (Claude Opus 5.6 / Sonnet 5.6 on a subscription, via `pi`)

- Consumer Terms of Service, effective 2025-10-08, section 3 ("Use of our Services"), prohibited conduct: "Except when you are accessing our Services via an Anthropic API Key or where we otherwise explicitly permit it, to access the Services through automated or non-human means, whether through a bot, script, or otherwise." **known** — https://www.anthropic.com/legal/consumer-terms (fetched 2026-12-24).
- Claude Code legal page: "OAuth authentication is intended exclusively for purchasers of Claude Free, Pro, Max, Ultra, Team, and Enterprise subscription plans and is designed to support ordinary use of Claude Code and other native Anthropic applications." And: "Developers building products or services that interact with Claude's capabilities, including those using the Agent SDK, should use API key authentication through Claude Console or a supported cloud provider. Anthropic does not permit third-party developers to offer Claude.ai login into their own applications, or to route requests through Free, Pro, Max, or Ultra plan credentials on behalf of their users." **known** — https://code.claude.com/docs/en/legal-and-compliance (fetched 2026-12-24).
- Pi is a third-party CLI using the user's own Anthropic OAuth login. Pi itself ships a warning that this path is billed differently: the installer's bundle says Anthropic subscription auth draws from "extra usage and is billed per token, not your Claude plan limits" (and the setting `warnings.anthropicExtraUsage` can hide the warning). **known** — `/home/node/.pi/agent/install/releases/1.10.0/node_modules/@earendil-works/pi-coding-agent/dist/bundle/chunks/chunk-A6IMDCBN.js:984`, `docs/settings.md:175`, CHANGELOG 2026 (line 3425).
- Reading: **unclear to disallowed** for scripted headless `pi` on a Claude subscription. The consumer-terms automated-access clause excepts API-key access; the Claude Code page ties OAuth to "ordinary use of Claude Code and other native Anthropic applications". A scripted run of a third-party harness is neither clearly native nor an API key. Anthropic credits since October 2026 for `claude -p` and the Agent SDK come only via an API key from a linked Console org (not verified on an Anthropic page in this research; reported by third parties only, so **guessed**). Using an Anthropic API key in `pi` is the clearly permitted path.
- I found no Anthropic page that names Pi or third-party OAuth harnesses. **known** (absence).

### Google Antigravity (`agy` on a Google AI subscription)

- Antigravity Additional Terms of Service, fetched 2026-12-24 (page shows no effective date): "Do not abuse, harm, interfere with, or disrupt the Service. This includes, but is not limited to: (a) using entitlements or credentials (such as OAuth tokens) provided by the Antigravity service directly within third-party software, tools, or services outside the official Antigravity runtime; (b) modifying or bypassing the Antigravity runtime, or repurposing the Antigravity harness to act as a raw model proxy for an external agent loop or inference backend; or (c) sharing, pooling, or reselling individual entitlements across multiple users. However, running the unmodified Antigravity harness through its supported interfaces—such as wrapping it with a third-party user interface (e.g., via agent client protocol), calling it as a tool or subagent from another harness, using the Antigravity CLI in headless mode, or configuring it through supported customization and extension mechanisms (such as custom agents, MCP servers, skills, rules, hooks, plugins, or supported prompt extensions)—is permitted. Violations may result in suspension of your Antigravity access with an appeal path for re-enablement. This will have no impact on your broader Google account." **known** — https://antigravity.google/terms/.
- Reading: **allowed.** Scripted headless `agy -p` is named permitted, as is calling it from another harness, as long as it is the unmodified CLI and one person's own entitlement. Use the official `agy` binary with its own login; do not extract the token into a proxy. Google's Universal Terms (effective 2026-07-30) prohibit "using automated means to access content from any of our services in violation of the machine-readable instructions on our web pages" — not triggered by the official CLI. **known** — https://policies.google.com/terms?hl=en.
- The same terms also say third-party models (e.g. Claude under Antigravity) are subject to that provider's terms; the account is billed against the Antigravity quota, not Anthropic. **known** — same page.

### OpenAI (future ChatGPT/GPT subscription, Codex CLI)

- Terms of Use, effective 2026-01-01, "What you cannot do": "Automatically or programmatically extract data or Output". **known** — https://openai.com/policies/row-terms-of-use/ (fetched 2026-12-24).
- Codex auth docs: sign-in with ChatGPT vs API key; "When you sign in with an API key, Codex uses standard API pricing instead of included ChatGPT plan credits. Use API key authentication for programmatic Codex CLI workflows, such as CI/CD jobs." In ChatGPT Enterprise, admins can grant Codex access tokens for "trusted, non-interactive Codex local workflows", "intended for trusted scripts, schedulers, and private CI runners." Device-code login is documented for headless machines. **known** — https://learn.chatgpt.com/docs/auth.md, https://developers.openai.com/codex/auth.md.
- Reading: **unclear** for an individual ChatGPT plan in a scripted `codex exec` or in Pi's `openai-codex` provider. The product has `codex exec` and device login, but the docs steer automation to API keys (and Enterprise tokens), and the ToU has the generic programmatic-output wording. No explicit statement either way was found. And using the ChatGPT plan from Pi, a third-party CLI, has the same gap as Anthropic. **known** (absence).

## 4. Isolation so the agent cannot see the solution

What the tools do (all **known** from the READMEs and code read 2026-12-24):

- **Fresh single-commit repo:** `agentbench-local` copies the base tree out of a worktree and `git init`s a new repo with one orphan commit (`src/run.ts`); `Bench` exports with `git archive` into a new repo and commits once, and its comment explains that a linked worktree "keeps the whole history reachable" (`internal/gitx/sandbox.go`); `RepoTrials` does the same and keeps a vault outside the workspace.
- **Not enough:** `harness-bench` runs in a linked `git worktree` (`src/runner.ts`); `commitbench` runs `git clone --local --no-checkout <repo>` and checks out `commit^` (`src/git.ts`). Both leave the fix commit in the object database, so `git log --all` or `git fsck --lost-found` can find it.
- **Held-out tests:** copied in only after the agent stops, into a fresh verifier checkout (`commitbench` overwrites them from the shipped commit; `agentbench-local` keeps them as `.agentbench/tasks/<id>/head-tests/`; Harbor has a separate-verifier option; `Bench` resets and re-applies the agent diff minus test files).
- **Containers and network:** Harbor one container per trial with `no-network` or allowlist per phase; Inspect Docker sandboxes; `Bench --docker` verifies tests with `--network none`; `agy --sandbox` puts shell commands in an OS sandbox with no network by default. **known** — Harbor docs, Inspect docs, Bench README, https://antigravity.google/docs/sandbox.md.
- **Past session logs:** `pi` — fresh `--agent-dir` plus `--no-session`, so user sessions, extensions, skills, settings and MCP are not loaded; a child bash tool still runs as the same OS user, so it could read `~/.pi` and `~/.gemini` by path unless the process is sandboxed (Pi's own security doc says the working folder "does not prevent commands from accessing other paths"). **known** — `docs/security.md`. `agy` — no config-dir flag, so HOME override or a separate OS user is the only observed way to hide past conversations; the agent's shell tools still have the user's filesystem unless `--sandbox`/permission rules block it. **inferred** from `--help` and docs.
- **Prompt-injection / leak surface specific to this repo:** the sealed copy carries `AGENTS.md`, `RESEARCH`-style docs, and `scripts/gate.sh` itself. Any of those can tell the agent the gate steps; that is fine and realistic, but the task prompt must not reveal the commit being replayed, and the sealed `.git` must not contain it. **inferred**.

What is available in this container right now (**known** — probes 2026-12-24):

- No Docker, podman, sbx, singularity, firejail, bubblewrap, proot.
- `unshare --user --map-root-user` succeeds; `--net` succeeds (an empty namespace, so no model API); `--mount` with `--propagation unchanged` starts a shell but `mount -t tmpfs` fails with `EACCES`; no capabilities in `/proc/self/status`.
- Landlock is available (ABI 6 via syscall 444). A small helper could deny reads of `~/.pi`, `~/.gemini`, the original repo and except the model host, without root. **inferred** — feasible; not built.
- Therefore, on this machine the realistic isolation is: fresh single-commit repo per attempt under `/tmp`, `pi` with `--agent-dir` + `--no-session` + `--no-extensions` + `--na`; `agy` with a shared HOME (or a copied-credential HOME) and `--sandbox`; plus an optional tiny Landlock wrapper to hide the real repo and user config. Network egress cannot be blocked cleanly without a sandbox, because the agent needs the model API; a local allowlist proxy is one option. **inferred**.

## Comparison table

| Candidate | Latest (date) | Licence | Needs Docker / cloud | Drives `pi` / `agy` | Isolation | Grading | Records | Setup effort | Fit here |
|---|---|---|---|---|---|---|---|---|---|
| Small script | — | — | no / no | both via CLI JSON | single-commit copy, clean agent dir, optional Landlock | `scripts/gate.sh` or `go test` | JSON per run: tokens, cost estimate, wall time, stdout/JSONL transcript, gate log | low | **best** |
| Harbor v0.31.0 | 2026-12-21 | Apache-2.0 | Docker by default; cloud optional | built-in `pi` and `antigravity-cli` adapters; `agy` adapter wants API key, `pi` accepts `ANTHROPIC_OAUTH_TOKEN` | container per trial, network no-network/allowlist per phase, separate verifier sandbox | task `tests/test.sh` → reward; RewardKit rubric | tokens, cache, cost, timings, ATIF trajectory, viewer | medium–high (Go+Node+Lightpanda image) | blocked: no Docker on machine |
| Inspect AI 0.3.298 | 2026-12-16 | MIT | Docker sandbox built in; no account | no built-in; custom agent + `sandbox_agent_bridge()` or `exec` | Docker container per sample | scorers: match, model-graded, custom | `.eval` logs, events, tokens, times, viewer | high | blocked: no Docker; no adapters |
| SWE-bench | push 2026-09-18 | MIT | Docker | no | per-instance images | its own tests | logs/results | high adaptation | no |
| promptfoo 0.128.0 | 2026-12-13 | MIT | no / no | `exec:` wrapper only; SDK providers are Codex, Claude, OpenCode, Interpreter | per-call clone only for its SDK providers; not a sandbox | assertions, JS/Python, `llm-rubric`, `select-best`, trajectory spans | output, cost/latency if provider reports, viewer, JSON/CSV | low–medium | good only for rubric/pairwise text judging |
| Braintrust `bt` 0.39.0 | 2026-12-21 | Apache-2.0 | API key / service account | no harness; your eval function shells out | none | code/LLM scorers | traces, experiment UI | medium | no gain over script |
| LangSmith | SDK 0.18.3, CLI 0.9.1 (2026-12-24) | MIT (CLI repo) | client + dataset; local `upload_results=False` exists | no | none | your evaluators | runs, traces | medium | no gain over script |
| agentbench-local | v0.1.0 2026-09-20 | MIT | no / no | any command with `{{prompt}}` | single-commit repo | held-out tests, after-pass | patch, result JSON; tokens heuristic for Claude/Codex only | medium | closest small tool; 0 stars; PR-shaped history needed |
| Bench (Celaris-dev1) | no release, push 2026-09-25 | Apache-2.0 | optional Docker for verify | `shell:<cmd>` | single-commit repo via `git archive` | held-out tests in clean tree, drift report | exit codes, diffs, timings, failure classes | high (Go build, Postgres/JSON) | interesting; 0 stars |
| RepoTrials | v0.1.0 2026-08-15 | Apache-2.0 | no (Docker for Harbor export) | any command | vault + one-commit repo | Python JUnit only | JSON schemas, run records | medium | not Go |
| harness-bench | no release, push 2026-12-13 | MIT | no / no | claude-code, codex, opencode, damon, mock; binary override | **leaks history** (linked worktree) | tests + diff similarity + regression | counts, regressions, no cost | medium | no (history leak) |
| commitbench | no release, push 2026-11-28 | MIT | no / no | any command with `{prompt}` | **leaks history** (full clone); optional path clearing | hidden tests overwritten after run | exit codes, durations, diff stats | medium | no (history leak, manifests by hand) |

## What I could not find

- **Anthropic's position on Pi's OAuth subscription path.** The Consumer Terms and the Claude Code legal page never name Pi or third-party OAuth harnesses. Pi's own warning says that traffic is billed as extra usage, not plan limits. No official page confirms or forbids it. Known absence, 2026-12-24.
- **OpenAI's position on individual ChatGPT-plan automation** in `codex exec` or in Pi's `openai-codex` provider. Only the generic ToU clause and the advice to use API keys for CI, plus Enterprise access tokens. Known absence.
- **A consumer-subscription path in Harbor's `antigravity-cli` adapter.** It documents `GEMINI_API_KEY`, `AGY_ADC_AUTH` (Google Cloud ADC), and `AGY_LLM_GATEWAY_URL`. I found no option to supply cached consumer OAuth to the container. **known** about the adapter; whether a community fork or newer version exists is unknown.
- **Any adoption or quality evidence for the five small repo-mining tools.** All are 0–1 stars, single-author, no releases; `agentbench-local` and `commitbench` are not on PyPI, and `harness-bench`'s npm package is 0-star. I did not run them end to end.
- **The `agy` version discrepancy**: installed 1.6.4 (changelog dated with 2026-12-10 entries) vs `releases.json` latest CLI 1.5.30 (2026-12-12). Unexplained.
- **Whether `pi --no-session` writes anything at all** under the agent dir (sessions, caches, logs). Not tested beyond the absence of a session file in the probes.
- **Whether copying `agy`'s credential files into a per-run HOME authenticates.** Not tested.
- **Whether Harbor's or Inspect's token/cost accounting covers subscription usage.** Both record tokens; dollar cost for subscription runs is a list-price figure or absent (`agy` has no cost field; `pi` sets `totalFromProvider: false`).
- I did not install Harbor, Inspect, promptfoo, Braintrust or LangSmith, and did not run any full framework evaluation, because Docker is unavailable and the task was research.
