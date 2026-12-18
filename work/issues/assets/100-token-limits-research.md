# Token limits in roleplay / interactive-fiction apps and LLM providers

Research note for issue 100. Sources are primary only: provider docs, API references, source code, papers.
Each claim is tagged **known** (read in the source), **inferred**, **guessed**, or **not found**.

## 10-line summary

1. DeepSeek's current chat/reasoning models have a 1M context and 384K max output; `max_tokens` defaults to 8K (non-thinking), 64K (thinking), 128K (effort `max`), and reasoning tokens take part of that budget.
2. DeepSeek bills output about 4x (Flash) / 3x (Pro) its cache-miss input price, and does not require past `reasoning_content` back unless `tools` is sent.
3. OpenRouter leaves `max_tokens` to the provider when omitted, reserves credit against the allowed completion tokens, and returns HTTP 402 when that estimate exceeds the balance.
4. OpenRouter exposes `top_provider.context_length` and `top_provider.max_completion_tokens` on `/api/v1/models`; on most providers `max_tokens` covers reasoning plus visible text.
5. Ollama defaults to a 4096-token context on typical hardware (32K/262K only with large VRAM), `num_predict` defaults to infinite (`-1`), and it trims/shifts the prompt to fit `num_ctx`.
6. OpenAI recommends reserving at least 25,000 tokens for reasoning and output; Anthropic requires `budget_tokens` < `max_tokens` (min 1024) and suggests 16,000+ for complex tasks.
7. SillyTavern's stock defaults are 4095 context and 300 response tokens; it always subtracts response length from the context budget, and its docs tell you to raise response length for reasoning models.
8. Marinara defaults to 128,000 context and 4,096 output, reserves the full output budget from the prompt, and adds 1K-16K thinking headroom by effort; it turns empty reasoning-limited replies into an explicit "raise Max Tokens or lower Reasoning Effort" message.
9. Roleplay front-ends cluster on a user-set prompt budget separate from the model window (4K-16K in RisuAI/KoboldAI Lite defaults, 128K in Marinara, 80K compaction in Open WebUI); long-context papers show quality drops well before the real window is full.
10. Flat-rate providers mostly cap context per plan (Featherless 32K on the $25 chat plan; Infermatic up to 128K; ArliAI 32K/128K/256K) and rarely publish a per-reply max on the API.

---

## A. Providers (current docs)

### A1. DeepSeek API

Sources: <https://api-docs.deepseek.com/api/create-chat-completion/>, <https://api-docs.deepseek.com/quick_start/pricing>, <https://api-docs.deepseek.com/guides/thinking_mode/>, <https://api-docs.deepseek.com/api/create-response/>, <https://api-docs.deepseek.com/guides/anthropic_api/>.

| Item | Value | Status |
| --- | --- | --- |
| Current models | `deepseek-flash` (V4.1-Flash-1214), `deepseek-v4-pro` | known |
| Context length | 1M tokens | known |
| Max output (hard) | 384K (393,216) | known |
| `max_tokens` accepted range | 1 to 384K | known |
| `max_tokens` default | 8K non-thinking; 64K thinking; 128K with `reasoning_effort: "max"` | known |
| Thinking default | Thinking mode on by default, default effort `high` | known |
| Output price vs input price (Flash) | Output $0.60/$1.20 per 1M off-peak/peak; input cache-miss $0.15/$0.30; cache-hit $0.003/$0.006 | known |
| Output price vs input price (V4 Pro) | Output $1.98/$3.96; input cache-miss $0.66/$1.32; cache-hit $0.022/$0.044 | known |

The pricing page states "We bill model usage based on the total number of input and output tokens by the model" (<https://api-docs.deepseek.com/quick_start/pricing>, known). Off-peak rates are half of peak (<https://api-docs.deepseek.com/quick_start/pricing>, known). Output is roughly 4x the cache-miss input price on Flash and 3x on V4 Pro (inferred from the table above).

**Do reasoning tokens count against `max_tokens`?**
- The Responses API reference says `max_output_tokens` is "an upper bound for the number of tokens that can be generated in the response, including both the visible output tokens and the reasoning tokens" (<https://api-docs.deepseek.com/api/create-response/>, known).
- The Chat Completions reference describes `max_tokens` as "the maximum number of tokens that can be generated in the chat completion" and says the total of input and generated tokens is limited by the context length (<https://api-docs.deepseek.com/api/create-chat-completion/>, known). It does not repeat the "includes reasoning" wording there, so on `/chat/completions` this is inferred to be the same single budget.
- On the Anthropic-compatible endpoint, `thinking.budget_tokens` is ignored, `max_tokens` is optional with a default that "depends on the model, thinking mode, and effort", and for some Claude Code / OpenCode main-agent thinking requests DeepSeek raises the effective `max_tokens`, so it is not a strict output cap (<https://api-docs.deepseek.com/guides/anthropic_api/>, known).

**Past `reasoning_content`:**
- Without the `tools` parameter: `reasoning_content` does not need to be passed back, and if passed it is ignored and not concatenated into context (<https://api-docs.deepseek.com/guides/thinking_mode/, known).
- With `tools`: all previous turns' `reasoning_content` must be passed back; otherwise the API returns 400 (<https://api-docs.deepseek.com/guides/thinking_mode/, known).
- On the Anthropic-compatible endpoint, a request continuing tool calls in thinking mode must preserve the full assistant `content` array including `thinking` blocks; if omitted, DeepSeek may try to recover them and returns 400 if recovery fails (<https://api-docs.deepseek.com/guides/anthropic_api/, known).

So for a game that sends no tools, discarding reasoning after each call matches DeepSeek's documented behaviour (known for "not required", inferred for "discarding is safe").

### A2. OpenRouter

Sources: <https://openrouter.ai/docs/api_reference/parameters>, <https://openrouter.ai/docs/guides/best-practices/reasoning-tokens>, <https://openrouter.ai/docs/api_reference/limits>, <https://openrouter.ai/docs/guides/overview/models>, <https://openrouter.ai/docs/cookbook/evaluate-and-optimize/model-migrations/gemini-4>, <https://openrouter.ai/docs/batch-quickstart>.

| Question | Answer | Status |
| --- | --- | --- |
| Omitted parameters | OpenRouter omits them upstream; provider's own default applies. The listed "Default" is conventional, not injected | known |
| `max_tokens` max | Context length minus prompt length | known |
| `max_tokens` omitted | No single global number. For Gemini 4 Argon it is 65,536 (per-request limit); batch cost estimate uses 1,024 when omitted; credit hold uses a fixed per-request cap when unset | known |
| Reasoning tokens | Count against `max_tokens` / `max_output_tokens` on most providers and are billed as output | known |
| Reasoning consumes all of `max_tokens` | Returns `finish_reason: "length"` with empty `content`; Tokens still billed. On Responses: `status: "incomplete"`, `reason: "max_output_tokens"` | known |
| Credit refusal | HTTP 402 when the upfront estimate (input + allowed completion tokens) does not fit the in-flight budget; `limit_source: "openrouter_credits"`; remedy: "Lower `max_tokens` or the prompt size, or add credits" | known |
| Exact "can only afford N tokens" wording | Not in the docs I read | not found |

The docs describe the credit case as "This request requires more credits, or fewer max_tokens"-style behaviour in effect (the 402 plus remedy), but the exact text with "You requested up to X tokens, but can only afford Y" appears only in third-party bug reports, not in primary OpenRouter docs as of this reading (not found). The documented error body for in-flight exhaustion is different: "This request would exceed your available credits given your current in-flight requests..." (<https://openrouter.ai/docs/api_reference/limits>, known).

**Models list metadata** (<https://openrouter.ai/docs/guides/overview/models>, known):
- `GET /api/v1/models` returns a model object with `context_length`, `top_provider.context_length`, `top_provider.max_completion_tokens`, `top_provider.is_moderated`, and optional `per_request_limits`.
- The docs warn `max_completion_tokens` is "a ceiling for `max_tokens`, not a guaranteed output size" because input and output share the context window.
- Each model may also carry a `reasoning` object: `supported_efforts`, `default_effort`, `default_enabled`, `supports_max_tokens`, `mandatory` (<https://openrouter.ai/docs/guides/best-practices/reasoning-tokens>, known).

**How the `reasoning` parameter relates to `max_tokens`** (<https://openrouter.ai/docs/guides/best-practices/reasoning-tokens>, known):
- `reasoning` takes `effort` (max/xhigh/high/medium/low/minimal/none) or `max_tokens` (Anthropic-style), not both; `enabled` enables default (medium) reasoning.
- For effort-only models, effort is a percentage of the request's output limit: max ~95%, xhigh ~95%, high ~80%, medium ~50%, low ~20%, minimal ~10%, none off.
- For models with `reasoning.max_tokens` (Gemini thinking, Anthropic, some Qwen), it is a direct reasoning budget; the value sets the effort level on effort-only models.
- `reasoning.max_tokens` maps to Anthropic `thinking.budget_tokens` and is capped at 128,000 with a 1,024 minimum; OpenRouter's formula is `budget_tokens = max(min(max_output_tokens * effort_ratio, 128000), 1024)` (<https://openrouter.ai/docs/guides/best-practices/reasoning-tokens-providers>, known via docs search result).
- For Anthropic models `max_output_tokens` must be strictly higher than the reasoning budget (<https://openrouter.ai/docs/guides/best-practices/reasoning-tokens>, known).
- `reasoning.exclude: true` (Chat Completions only) hides reasoning from the response; tokens are still billed and still count against `max_tokens`; with exclude on, an exhausted budget leaves no text and only `finish_reason` plus `usage` (<https://openrouter.ai/docs/guides/best-practices/reasoning-tokens>, known).
- To detect the empty-content case, subtract `usage.completion_tokens_details.reasoning_tokens` from `usage.completion_tokens` (known).

### A3. Ollama

Sources: <https://docs.ollama.com/faq>, <https://docs.ollama.com/modelfile>, <https://docs.ollama.com/api/openai-compatibility>, <https://github.com/ollama/ollama/blob/main/api/types.go>, <https://github.com/ollama/ollama/blob/main/server/routes.go>, <https://github.com/ollama/ollama/pull/12519>.

| Item | Value | Status |
| --- | --- | --- |
| Default `num_ctx` | FAQ: 4096 tokens, overridable by `OLLAMA_CONTEXT_LENGTH` or `num_ctx` | known |
| Default `num_ctx` (current source) | `envconfig.ContextLength()`, and the server picks 262,144 if VRAM >= 47 GiB, 32,768 if >= 23 GiB, else 4,096 | known |
| Modelfile docs `num_ctx` default | Lists 2048 (older figure; contradicts the FAQ) | known |
| Default `num_predict` | `-1`, "infinite generation" | known |
| Open-ended generation cap | `llm/llama_server.go` bounds `num_predict < 0` to `10 * numCtx` | known (from source snippet on GitHub) |
| OpenAI-compatible `max_tokens` | Supported; `max_completion_tokens` (positive) takes precedence; both limit total generated tokens including reasoning tokens | known |
| Setting context size on the OpenAI endpoint | Not via API; use a Modelfile `PARAMETER num_ctx` | known |

**Prompt + output exceeding `num_ctx`** (<https://github.com/ollama/ollama/pull/12519>, known):
- The API has `truncate` (auto-truncate prompt messages) and `shift` (shift the context window at the limit; when false the reply ends with `done_reason: "limit"`).
- Both default to `true` if unset, matching Ollama's historical behaviour.
- The PR says the plan is for the OpenAI-compatible API to disable both by default and eventually for Ollama's own API too.
- The current OpenAI-compatibility docs show `truncation` (`auto`/`disabled`, default `disabled`) for the local server's Responses API only; the default for `/v1/chat/completions` is not stated in the docs I read (inferred: still truncates/shifts by default).

### A4. OpenCode Go / OpenCode Zen

- The Console/Zen docs do not list context or output limits; limits come from the model metadata endpoint (`curl https://opencode.ai/zen/v1/models`), which returns `limit.context` and `limit.output` (<https://opencode.ai/docs/zen/>, known; fetched JSON 2026-12-18).
- Examples from that endpoint: `deepseek-v4.1-flash` context 1,000,000 / output 384,000; `claude-sonnet-5` 1,000,000 / 128,000; `gpt-6.3-astra` 1,050,000 / 128,000 (known, from the live list).
- Go is a monthly plan ($10 / $40 / $20 per member) with shared 5-hour (20%), weekly (50%) and monthly allowances, no published token caps (<https://opencode.ai/docs/go/>, known).

### A5. Anthropic and OpenAI reasoning docs

**Anthropic** (<https://platform.claude.com/docs/en/build-with-claude/extended-thinking>, known):
- `budget_tokens` minimum is 1,024; it must be less than `max_tokens` because "Thinking tokens count toward the `max_tokens` limit for the turn, so the budget must leave room for the final response."
- Exception: interleaved thinking in manual mode, where `budget_tokens` can exceed `max_tokens`.
- "`max_tokens` remains the hard ceiling on total output."
- Tuning advice, quoted: "For simple tasks, start near the 1,024-token minimum ... For complex tasks, start with a larger budget of 16,000 tokens or more and adjust to your latency and quality needs."
- "For thinking budgets above 32k, use batch processing to avoid networking issues. Pushing the model to think beyond 32k tokens produces long-running requests that can hit system timeouts and open-connection limits."
- Manual extended thinking (`type: "enabled"` with `budget_tokens`) is deprecated; Claude 4.7+ rejects it with 400. The replacement is adaptive thinking with `output_config.effort`.
- Billing shows `usage.output_tokens_details.thinking_tokens` as billed output.

**OpenAI** (<https://platform.openai.com/docs/guides/reasoning>, known):
- `max_output_tokens` limits the total generated tokens: reasoning, visible output and non-visible formatting.
- "While reasoning tokens are not visible via the API, they still occupy space in the model's context window and are billed as output tokens."
- If the limit or context runs out, the response is `status: "incomplete"` with `incomplete_details.reason: "max_output_tokens"`, possibly before any visible output.
- Recommendation, quoted: "OpenAI recommends reserving at least 25,000 tokens for reasoning and outputs when you start experimenting with these models. As you become familiar with the number of reasoning tokens your prompts require, you can adjust this buffer accordingly."
- Reasoning length varies "from a few hundred to tens of thousands of reasoning tokens" depending on complexity.

---

## B. Apps (how they size context, history and output)

### B1. SillyTavern

Sources: clone at `/tmp/research/SillyTavern` commit `210c84f12f8e44d4df1fda517a4f4135da458093`, docs <https://docs.sillytavern.app/usage/common-settings/>, <https://docs.sillytavern.app/usage/prompts/reasoning/>.

| Item | Value | Status |
| --- | --- | --- |
| Default context size (`openai_max_context`) | 4095 (`max_4k = 4095`) | known |
| Default max response (`openai_max_tokens`) | 300 | known |
| Subtract response from context? | Yes. Docs: "Context (tokens): The maximum number of tokens that SillyTavern will send to the API as the prompt, minus the response length." Code: `tokenBudget = openai_max_context - openai_max_tokens` | known |
| Reasoning consumes output budget? | Yes, docs say it "consumes part of your response token allowance" and advise raising Max Response Length | known |
| Reasoning advice in docs | "For reasoning models, it's typical to use significantly higher token limits - anywhere from 1024 to 4096 tokens - compared to standard conversational models." | known |
| Reasoning effort to budget mapping | Claude: Low 15%, Medium 25%, High 50%, Maximum 95% of max response (min 1024); OpenRouter/xAI/DeepSeek/etc. get an OpenAI-style keyword only | known |
| Past reasoning sent back? | By default no; "Add to Prompts" opt-in, with "Max Additions" count from the end of the prompt. Continuing an incomplete reasoning-only message sends the partial reasoning block back | known |

SillyTavern caps the context slider by the model's known context length and unlocks to 128K / 200K / 1M by model table (<https://github.com/SillyTavern/SillyTavern/blob/210c84f12f8e44d4df1fda517a4f4135da458093/public/scripts/openai.js#L5097>, known). Its 4095/300 stock defaults are older/smaller than the model windows it now supports (inferred).

### B2. Marinara Engine

Sources: clone at `/tmp/research/Marinara-Engine`; `packages/shared/src/constants/defaults.ts`, `packages/shared/src/schemas/prompt.schema.ts`, `packages/server/src/services/llm/base-provider.ts`, `packages/server/src/services/generation/output-token-limits.ts`, `packages/server/src/services/generation/agent-generation-parameters.ts`, `packages/shared/src/utils/empty-response-reason.ts`, `packages/server/src/services/llm/local-context-limit.ts`.

| Item | Value | Status |
| --- | --- | --- |
| Default `maxContext` | 128,000 (constants, schema, DB default) | known |
| Default `maxTokens` (output) | 4,096 (schema; `DEFAULT_GENERATION_PARAMS`) | known |
| Default `reasoningEffort` | `"maximum"` in `DEFAULT_GENERATION_PARAMS` | known |
| Reserve max output from prompt? | Yes: `usableWindow = maxContext - reservedTokens`; `inputBudget = usableWindow - maxTokens`; reservedTokens includes safety margin (max(500, 2% of context)) plus tool/response-format tokens | known |
| If prompt doesn't fit | Trims oldest `history` messages first; lowers `maxTokens` only when there is no removable history or the prompt is near the whole window, with a minimum output floor | known |
| Safety margin helper | `contextWindowForInputBudget(input, maxTokens)` = input + maxTokens + max(500, ceil(usable / 0.98)) | known |
| Thinking headroom | Extra output by effort: low 1024, medium 4096, high 8192, xhigh 12288, max 16384; clamped to min(requested, max(1024, 2 x visible budget)) | known |
| Provider output cap | `maxTokensOverride` ("e.g. DeepSeek at 8192") capped with `Math.min` | known |
| Local servers | Reads server capacity from `/props` (`n_ctx`), `/api/extra/true_max_context_length`, `/v1/model` (`max_seq_len`), or `truncation_length` rather than the model's training window | known |

**Empty reply handling** (`empty-response-reason.ts`, known):
- If `finish_reason == "length"` or (had thinking and completion tokens >= max tokens), it reports: "The model used its whole output budget (X of Y output tokens, Z of them reasoning) before writing any visible text. Raise Max Tokens or lower Reasoning Effort, then try again."
- It also maps `model_context_window_exceeded` to "Lower Max Context or shorten the prompt" and handles `refusal` and `sensitive` separately.
- If thinking finished but no visible text and no limit was reported, it says so and suggests retrying.

This is the closest match to the owner's desired defaults: reserve real output space including reasoning headroom, then explain the failure at the end (inferred comparison).

### B3. Other apps

#### RisuAI

Source: <https://github.com/kwaroran/RisuAI> (clone at `/tmp/research/apps/risuai`; `src/ts/storage/database.svelte.ts`, `src/ts/process/index.svelte.ts`, `src/lib/Others/WelcomeRisu.svelte`).

| Item | Value | Status |
| --- | --- | --- |
| Default `maxContext` | 4,000 | known |
| Default `maxResponse` | 500 | known |
| Onboarding presets | 16,000/1,000; 8,000/500; 12,000/800; 100,000/1,000 | known |
| Fitting | Drops oldest removable messages while input tokens > `maxContext`; then if input + `maxResponse` > `maxContext`, sets output tokens to `maxContext - inputTokens` | known |
| Reserve output before trimming? | No: trims history to `maxContext`, then cuts output to whatever remains | known |
| Separate from model window? | Yes; `maxContext` is a user setting passed to backends and not derived from the model's window | inferred |

#### KoboldAI Lite and KoboldCpp

Sources: <https://github.com/LostRuins/lite.koboldai.net> (`index.html`), <https://github.com/LostRuins/koboldcpp/blob/concedo/koboldcpp.py>.

| Item | Value | Status |
| --- | --- | --- |
| Lite default context | 16,384 when embedded/local (`?local`), otherwise 8,192 | known |
| Lite default max output | 2,048 local, otherwise 768 | known |
| Lite clamp | Output clamped to at most 85% of context on input | known |
| Lite fitting | "The oldest text is trimmed once this reaches the context size." | known |
| KoboldCpp server defaults | `--contextsize` 16,384, `--defaultgenamt` 2,048 | known |
| KoboldCpp output headroom | Rejects/warns when `max_length` is within 45% of context; hard limit keeps at least 20% of context free (input < 25% of ctx) or 35% otherwise | known |
| Reasoning effort | Maps `minimal/low/medium/high` to 10%/25%/50%/75% of `max_length` as the reasoning budget | known |

#### Open WebUI

Sources: <https://docs.openwebui.com/features/models/system-prompts-and-parameters/>, <https://docs.openwebui.com/features/models/model-settings/>, <https://docs.openwebui.com/troubleshooting/slow-or-cut-off>, <https://docs.openwebui.com/reference/env-configuration/>, <https://docs.openwebui.com/reference/api/completions/>.

| Item | Value | Status |
| --- | --- | --- |
| Default `max_tokens` / context in Open WebUI | None: `DEFAULT_MODEL_PARAMS` defaults to `{}`; context length is per-model / per-chat, with `num_ctx` sent to Ollama | known |
| Ollama mapping | `max_tokens` or `max_completion_tokens` reaches Ollama as `num_predict`; `max_completion_tokens` wins | known |
| Context compaction | Off by default; threshold default 80,000 tokens; docs say "Set it below your model's real window" | known |
| Provider metadata | Model editor shows context window and max output reported by the provider | known |
| Reasoning and fixed budgets | Default background title budget 1,000 tokens: "Thinking counts against the same 1000 tokens, so the budget can be gone before any answer is written. Raise `max_tokens` or turn `reasoning_effort` down." | known |
| Model controls | Admin-defined controls (e.g. "Thinking" option setting `reasoning_effort`) | known |

#### LibreChat

Sources: <https://github.com/LibreChat-AI/LibreChat> (clone at `/tmp/research/apps/librenchat`; `packages/data-provider/src/parameterSettings.ts`, `packages/data-provider/src/types/runs.ts`, `api/app/clients/BaseClient.js`), docs <https://www.librechat.ai/docs/configuration/librechat_yaml/object_structure/model_specs>.

| Item | Value | Status |
| --- | --- | --- |
| Default `maxContextTokens` | Not fixed; optional per-model/endpoint with placeholder "Default" | known |
| Default `max_tokens` | Optional `maxOutputTokens`; no fixed default found | not found |
| Docs example | `maxContextTokens: 128000`, `max_tokens: 4096` in a model spec | known |
| History fitting | `getMessagesWithinTokenLimit` adds messages newest to oldest until the token limit is reached | known |
| Output reserve | Agent run budget: "Usable budget this call: `maxContextTokens` minus output reserve" | known |

### B4. Flat-rate / subscription providers popular for roleplay

All rows read from first-party pages; check date in the citation text.

| Provider | Context limit | Output limit | Status / source |
| --- | --- | --- | --- |
| Featherless | PAYG up to 256K context; Chat plan ($25/mo) up to 32K context | `/v1/models` reports `max_completion_tokens` (example 32,768); error when input + `max_tokens` exceed context | known, <https://featherless.ai/pricing>, <https://featherless.ai/docs/plans>, <https://featherless.ai/docs/api-reference-models>, <https://featherless.ai/docs/api-reference-plan> |
| Infermatic | Homepage: models with up to 128K context | Web chat reply 60 tokens (Free) / 2,048 (paid). API reply limit not documented | known, <https://infermatic.ai/>, <https://infermatic.ai/pricing/>; API max: not found |
| ArliAI | Unlimited tokens plans: 32K on Core ($15), 128K on Select Plus, 256K on Pro/Max ($30/$160) | "Max Tokens" is a request parameter; numeric ceiling not stated | known context, <https://www.arliai.com/pricing>; output max: not found |
| NanoGPT | Per-model metadata from `/models`; subscription $12/mo gives 60M input tokens/week, output free on included open-source models | No separate reply cap documented on the subscription page | known, <https://nano-gpt.com/subscription>, <https://docs.nano-gpt.com/llms.txt> |
| Chutes | Prepaid credits, per-model rates; no flat-rate plan limits found | Per-model; not summarized here | not found, <https://chutes.ai/pricing>, <https://docs.chutes.ai/> |
| AI Horde | Community workers declare `max_context_length` (rendered messages and reply together) and `max_length` | Chat `max_tokens` is lowered to the largest online chat worker `max_length`; example worker `max_length` default 80; prompt overflow policy `ignore`/`reject`/`grow`/`truncate_oldest`. KoboldAI Lite caps anonymous key generation to 512 | known, <https://aihorde.net/api/swagger.json>, <https://github.com/LostRuins/lite.koboldai.net/blob/master/index.html> |

---

## C. Evidence on long-context quality

**Chroma, "Context Rot"** (<https://research.trychroma.com/context-rot>): across 18 models, performance "consistently degrades with increasing input length" even in deliberately simple controlled tasks at fixed difficulty (known). Lower needle-question semantic similarity makes degradation faster, distractors compound it, and on LongMemEval (conversational QA) focused ~300-token prompts scored far higher than the same question inside ~113K-token full prompts, including on current Claude models (known). The report also found models performed better on shuffled haystacks than logically coherent ones (known).

**NoLiMa** (Modarressi et al., ICML 2025, <https://arxiv.org/abs/2502.05167>): in a needle benchmark with minimal lexical overlap, 13 models claiming at least 128K context degrade sharply with length; "At 32K, for instance, 11 models drop below 50% of their strong short-length baselines" and GPT-4o falls from 99.3% to 69.7% (known). The authors note that even models enhanced with reasoning or CoT prompting struggle in long contexts (known).

Takeaway: real capability drops well before a 1M window is full (inferred).

---

## D. Synthesis (inference — my reading, not a source claim)

**(i) A prompt-size limit separate from the model's real window is common, and usually far smaller.**
- Apps expose a user-set "context" or "max context" that caps the prompt, separate from whatever the model allows: SillyTavern 4095 default, RisuAI 4000 default, KoboldAI Lite 8192/16384 default, Marinara 128K default, Open WebUI compaction at 80K (inferred from B1-B3).
- The common structure is a budget: prompt room = user context budget - output allowance - safety margin. SillyTavern, Marinara and KoboldCpp all subtract the response allowance; RisuAI is the outlier that trims history first and then cuts output (inferred from B1-B3).
- Why a smaller limit despite 1M windows: output is 3-4x input price, long-context quality falls before the window is full (C), and local models run at 4K-32K by default (A3). A default in the 16K-32K band with an explained cost/quality note fits this evidence (inferred).

**(ii) Default output limit for reasoning models.**
- Providers treat reasoning and visible text as one output budget (A1, A2, A3, A5), so a small cap can be eaten by thinking (known from provider docs).
- Apps handle this in three ways: add explicit headroom by effort (Marinara: 1K at low to 16K at max, capped at 2x the visible budget), express reasoning as a percentage of the response limit (SillyTavern 15-95%; KoboldCpp 10-75%), or set a flat raised limit and let the user adjust (SillyTavern docs suggest 1024-4096; OpenAI suggests reserving 25,000 for reasoning plus output on early experiments).
- A reasonable default policy: visible answer budget (~6K) plus effort-scaled reasoning headroom (e.g. 4K-16K), capped by provider max output and the hidden `max_tokens_ceiling` (inferred, consistent with Marinara).

**(iii) Handling a reply that hits the limit with only reasoning.**
- The documented, provider-supported signal is: `finish_reason == "length"` (Chat Completions) or `status: "incomplete"` with `reason: "max_output_tokens"` (Responses), with completion tokens at/near the cap and most of them reasoning (A2, A5). If reasoning is excluded from the response, `finish_reason` plus `usage` is the only signal (A2).
- Best current practice seen in an app: Marinara detects the case and tells the user plainly ("used its whole output budget ... Raise Max Tokens or lower Reasoning Effort"), separating it from content refusals and context-window overflow (B2). SillyTavern's docs give the same advice in prose (B1). Open WebUI notes the same for a fixed 1,000-token title budget (B3).
- No source I read describes an automatic retry with a higher cap or lower effort after an empty reasoning-only reply (not found). A one-shot retry with a larger cap, or reducing reasoning effort and retrying, is a plausible inference but not documented (guessed).

---

## Questions I could not answer from primary sources

1. Exact OpenRouter 402 text "You requested up to N tokens, but can only afford M" — not in OpenRouter docs I read (only in third-party reports).
2. DeepSeek `/chat/completions` explicit statement that reasoning tokens count toward `max_tokens` — explicit only on the Responses API page; the Chat Completions wording implies the same.
3. DeepSeek Anthropic-format default `max_tokens` numbers for each model/mode — the compatibility page says it depends on model/mode/effort without giving numbers.
4. Ollama's current default `num_ctx` conflict: FAQ/current source say 4096 (VRAM-tiered), Modelfile docs still say 2048.
5. Ollama's current default `truncate`/`shift` behaviour specifically on `/v1/chat/completions` — PR says defaults true and OpenAI middleware was planned to disable them; docs only state `truncation` for Responses.
6. Whether Ollama's OpenAI endpoint maps `max_tokens` to `num_predict` identically to `max_completion_tokens` (yes per docs) and any cap it applies — no cap documented.
7. OpenCode Zen/Go context and output limits in prose docs — only available from the live `/zen/v1/models` metadata.
8. LibreChat's default `maxContextTokens` and `max_tokens` values — settings are optional with "Default" placeholder; no fixed default in source found.
9. Per-reply output limits for Infermatic, ArliAI, NanoGPT and Chutes APIs.
10. OpenAI/Anthropic guidance on automatic retry after reasoning-only empty replies — not found.
