# The decision-model API

Ticket 01. The question: which providers offer Jev's request shape (a `state` plus typed `questions`: Choice, Noul, Score), and what must a Connection for decision models hold so that it is not tied to Jev or to one provider?

Short answer: there is no single typed-decision API. There are three wire shapes, and Jev is one model profile inside the first (`inferred` grouping; the field differences are `known` from [S2], [S15], [S19], [S21] and [S22]):

1. **System One shape:** a `state` plus a `questions` **map**. Questions are `noul`, `choice`, `score`, and on Jev 1.14 `box`. TypeSafe direct, OpenRouter and OpenCode serve this shape (`known` [S1][S2][S6][S7][S8][S13][S14][S15]).
2. **OpenAI Decisions shape:** an `input` plus a `questions` **array**. Questions are `predicate`, `choice` and `score`. OpenAI direct, Azure OpenAI and OpenCode's OpenAI Decisions route serve this shape (`known` [S6][S8][S19][S21]).
3. **Gemini Decisions shape:** an `input` plus a `questions` **map**. Questions are `noul`, `choice` and `score`, and every answer carries a `confidence`. The Gemini Developer API serves this shape (`known` [S22]).

Jev is not the boundary. OpenCode Go and OpenCode Console expose Jev, Gemini Decision 1 and GPT-6 Luna Decision on the same decision routes (`known` [S6][S7]). OpenRouter exposes Jev and a larger decision-model catalogue through its Decisions API (`known` [S14][S15]; live model list [S28]). A decision Connection therefore needs a codec for its wire shape, a provider profile, an explicit model profile and its own execution policy, not Jev fields (`inferred`; see section 4).

**Labels used in this report**

- **known**: read at the cited primary source, or measured in the cited ticket evidence.
- **inferred**: follows from known facts, but the source does not state it directly.
- **guessed**: a tentative supposition, not relied on here.
- **unverified**: could not be confirmed at the source. Section 8 lists every such claim.

The live calls and raw files for this ticket are in `~/.local/share/chronicler-evidence/jev-quantifier/ticket-01/` [S28]. The older OpenCode Go runs in [jev.md](../../../_closed/prompt-evals/assets/jev.md) [S26] come from the prompt-evals evidence folders, not from this ticket.

## 1. Providers, endpoints and models

All rows in the table are **known** from the sources named in the last column, except where marked.

| Access path | Request shape and endpoint | Auth | Decision models | Source |
|---|---|---|---|---|
| **TypeSafe direct** | System One: `POST https://api.typesafe.ai/v1/systemone`. `GET /v1/models` lists names. | `Authorization: Bearer <TypeSafe key>` | Jev 1.14 (`jev-1.14.0`), Jev 1.13 (`jev-1.13.0`). Aliases `jev-latest` and `jev-preview` both point to `jev-1.14.0` as of the page. A response's `model` field reports the versioned ID that answered. | [S1][S2] |
| **OpenCode Go** | System One: `POST https://opencode.ai/inference/go/systemone/v1/systemone`. OpenAI Decisions: `POST https://opencode.ai/inference/go/openai/v1/decisions`. Models list: `GET https://opencode.ai/inference/go/v1/models`. Usage: `GET https://opencode.ai/inference/go/v1/usage`. | `Authorization: Bearer <Go key>` | `jev-1.14`, `gemini-decision-1`, `gpt-6-luna-decision` (`known` [S6][S28]). | [S6][S8][S28] |
| **OpenCode Console** | System One: `POST https://opencode.ai/inference/systemone/v1/systemone`. OpenAI Decisions: `POST https://opencode.ai/inference/openai/v1/decisions`. Models list: `GET https://opencode.ai/inference/v1/models`. | `Authorization: Bearer <OpenCode API key>` (personal or service-account key) | `jev-1.14`, `jev-1.13`, `jev-1.13-free` (limited-time free model running Jev 1.13), `gemini-decision-1`, `gpt-6-luna-decision` (`known` [S7][S8][S28]). | [S7][S8][S28] |
| **OpenRouter** | Decisions API: `POST https://openrouter.ai/api/alpha/decisions` (alpha; takes the System One shape, `state` plus a `questions` map (`known` [S15]); shape may change). System One API: `POST https://openrouter.ai/api/v1/systemone` (same shape, for the TypeSafe SDK pointed at OpenRouter). | `Authorization: Bearer <OpenRouter key>` | Jev: `typesafe/jev-1.14`, `~typesafe/jev-latest` (alias), `typesafe/jev-1.13`. The Jev hub says that as of 2026-10-16 there are 22 decision models from 13 makers on the same Decisions API (`known` [S14]). A live model list query returned 50 entries with `output_modalities=decisions`, including aliases and `:free` variants (`known`, measured [S28]). | [S13][S14][S15][S28] |
| **OpenAI direct** | OpenAI Decisions: `POST https://api.openai.com/v1/decisions`. | `Authorization: Bearer <OpenAI key>` | `gpt-6-luna`, the only currently supported model (`known` [S19]). | [S19][S20] |
| **Azure OpenAI** | OpenAI Decisions: `POST https://<resource>.openai.azure.com/openai/v1/decisions`. | `api-key` header, or Microsoft Entra ID (`known` [S21]). | `gpt-6-luna` only; the `model` field takes the Azure **deployment name**, and the examples use `gpt-6-luna` as that name (`known` [S21]). Rollout excludes East US 2 (`known` [S21]). | [S21] |
| **Gemini Developer API** | Gemini Decisions: `POST https://generativelanguage.googleapis.com/v1beta/decisions`. | `x-goog-api-key` header | `gemini-decision-1` only. Available on the Gemini Developer API (`v1beta`) only (`known` [S22]). | [S22] |

**Other models on OpenRouter.** The Jev hub names OpenAI, Microsoft, Perplexity, Cloudflare, Inception, Liquid AI and Upstage as decision-model makers, plus Nace.AI, Respan, ScaleDown, Together and Jared Palmer, and says Box is Jev-only while ScaleDown Classify-1 and Respan Span-01 take their own `state` shapes (`known` [S14]). The live model list has entries from those and other makers such as Morph, Baseten, HeyGen, Google, Parallel and Ant Digital (`known`, measured [S28]). Direct APIs of those makers other than OpenAI, Google and Azure were not checked (`unverified`).

**Model names and versions that differ by provider** (`known` [S1][S6][S7][S14][S19][S21][S22][S28]):

- TypeSafe uses versioned IDs such as `jev-1.14.0`, and the aliases move between releases.
- OpenCode uses short IDs: `jev-1.14`, `gemini-decision-1`, `gpt-6-luna-decision`.
- OpenRouter uses prefixed IDs: `typesafe/jev-1.14` and the alias `~typesafe/jev-latest`.
- OpenAI uses `gpt-6-luna`.
- Azure uses the deployment name in `model`, not necessarily the model name.
- Gemini uses `gemini-decision-1` with no version choice on the page.

## 2. Request and answer shapes

The table compares the three shapes. All rows are **known** from the cited schemas, except where marked.

| Part | System One (TypeSafe, OpenRouter, OpenCode) | OpenAI Decisions (OpenAI, Azure, OpenCode) | Gemini Decisions | Sources |
|---|---|---|---|---|
| Shared input field | `state`: string, object or array | `input`: string or message array (with `input_text`, `input_image`, `input_json`, conversation and tool items) | `input`: string or content-block array | [S2][S15][S19][S21][S22] |
| Questions container | Map keyed by question name | Array; each question has a unique `name`, and answers are returned in question order | Map keyed by question name | [S2][S15][S19][S21][S22] |
| Boolean question | `type: "noul"`; answer is `noul` (probability of yes) | `type: "predicate"`; answer is `probability` | `type: "noul"`; values 0.01–0.99 | [S2][S19][S21][S22] |
| Choice question | `criteria`: map of option name to description | `choices`: array of `{ value, description }` | `criteria`: map of option name to description | [S2][S19][S21][S22] |
| Score question | `criteria`: ordered array of 1–10 level descriptions; 1–10 on TypeSafe (`known` [S2]) | `levels`: array of `{ label, description }`, 2–10 levels | `criteria`: ordered array of 2–255 strings (2–10 recommended) | [S2][S19][S21][S22] |
| Answer container | `answers`: map keyed by question name | `answers`: array in question order, with `name` echoed | `answers`: map keyed by question name | [S2][S15][S19][S21][S22] |
| Noul/predicate confidence | TypeSafe `NoulAnswer` has `type` and `noul` only. OpenRouter schema shows `confidence` on answers, but does not require it on Noul | Predicate answers show `probability` only; choice and score answers include `confidence` | Every answer includes `confidence`; for a Noul it equals `max(p, 1−p)` | [S2][S15][S17][S18][S19][S21][S22] |
| Choice and score probabilities | TypeSafe: `probabilities` map keyed by option or level; choice and score include required `confidence`, and score returns `legend` and probability-weighted `score` | `probabilities` array; choice and score include `confidence` | `probabilities` map; score returns probability-weighted `score`, `legend` and `confidence`; option keys are sorted alphabetically before evaluation and exact ties go to the alphabetically first key | [S2][S15][S19][S21][S22] |
| Refusal | OpenRouter Decisions schema defines a `refusal` answer type. TypeSafe and Gemini schemas define no refusal. No refusal appeared in 1,203 OpenCode Go calls in jev.md's ticket-02 run | `refusal` answer entry with the question `name` | Not documented | [S2][S15][S18][S19][S21][S22][S26] |
| Box | System One `type: "box"` returns four edges and `confidence`; TypeSafe requires header `TypeSafe-Danger-Zone-Images: true`. OpenRouter Jev 1.14 accepts Box; Jev 1.13 returns 400 | Not supported | Not supported | [S1][S2][S14][S15] |
| Instructions | String, object or array | String, or content parts (`input_text`, `input_image`) | Text only | [S2][S19][S21][S22] |
| Media | TypeSafe: text, PNG/JPEG images, `assets` map; images require `TypeSafe-Danger-Zone-Images: true`. OpenRouter: `image_url`, `input_audio`, `video_url` in `state`, or PNG/JPEG in `assets`. OpenCode: chat-style `image_url`, `input_audio`, `video_url`, `file` in `state` | Text, images, JSON (`input_json`), conversation messages, tool calls and outputs. Files, audio and item references are not supported | Text, images, audio, video, PDF documents. Media inside questions, conversation history, thought and tool-call blocks are not supported; `gs://` URIs are not supported | [S2][S7][S15][S19][S21][S22] |
| Prompt caching | Not described for System One in the cited sources (`unverified`) | Supported: implicit cache breakpoint at end of shared `input`; prefix of at least 1,024 tokens; `prompt_cache_key`; explicit breakpoints | Not supported; repeated input counts in full | [S19][S22] |
| Usage fields | TypeSafe: `input_tokens`, `output_tokens`. OpenRouter adds `id`, `provider`, `usage.cost`, `cost_details`, `is_byok`. OpenCode adds `cost` and `opencode` details | `input_tokens`, `input_tokens_details`, `output_tokens`, `output_tokens_details`, `total_tokens` (Azure example shows `output_tokens: 0`) | `total_input_tokens`, `input_tokens_by_modality`, `total_output_tokens: 0`, `total_tokens` | [S2][S8][S15][S21][S22] |

Two facts matter for media: OpenCode calls the placement setting `mediaInput` and lists values `assets`, `state` and `root` (`known` [S25]); OpenRouter sends `assets` to TypeSafe models as written and resolves whole-string references to `image_url` parts for other providers, rejecting a reference inside longer text (`known` [S15]). Media placement is therefore part of the model profile for each provider, not a single global field (`inferred` from those two sources).

## 3. Limits, cost and failures

All rows are **known** from the cited sources unless marked. "Timeout" says what the source documents; a server-side deadline is `unverified` for every provider.

| Provider | Limits and capabilities | Pricing and cost reporting | Errors, rate limits and timeout | Sources |
|---|---|---|---|---|
| **TypeSafe** | Jev: 64K per request and 32K per question; 262K each with `TypeSafe-Danger-Zone-Long-Context: true`; no separate question limit. Choice criteria accept an object; score has 1–10 levels; Box and image assets need `TypeSafe-Danger-Zone-Images: true`. | $0.042 per 1M input tokens; output tokens free. System One usage has tokens only, no cost field. | 400 (rules; `max_tokens_exceeded` when context exceeded), 401, 413 (body over 32 MiB), 415, 422 (validation), 429 (token or request rate limit), 529 (overloaded). Org-level token/sec and request/sec limits; 429 may carry `retry-after`. Python SDK default retry policy: 2 retries, 30 s total timeout budget, backoff 0.5 s to 5 s, 25% jitter, retries 408, 429, 500–599, connection and timeout errors; honors `Retry-After`. Server timeout `unverified` (not documented). | [S1][S2][S3][S4] |
| **OpenCode Go** | Decisions are billed at list price. Monthly decision allowance: $10 Go, $40 Go Plus, $15 Go Teams. Shared Go windows: 5-hour = 20% of monthly allowance, weekly = 50% (resets Monday 00:00 UTC), monthly resets each billing month. Decision calls do not need `x-opencode-session`; clients should send their own User-Agent. Model contexts in the live Go list: Jev 64,000, Gemini Decision 1 262,144, GPT-6 Luna Decision 1,050,000. | List prices: Jev $0.042/M input; Gemini Decision 1 $0.10/M; GPT-6 Luna Decision $0.10/M at ≤272K tokens and $0.20/M above 272K; output free; GPT cached read/write $0.01/$0.125 (and double above 272K). On Go, `usage.cost` is 0 while within the plan; `opencode.list_cost` is the list price and `opencode.allowance` is what counted against the Go allowance. | Live ticket-01 checks: 401 invalid credential; 400 model not included in Go (`jev-1.13`) and 400 invalid question; 403 Cloudflare `error code: 1010` for Python's default User-Agent; usage endpoint reports rolling, weekly and monthly meters. Rate overrun is 429 (docs; jev.md's ticket-02 run had 4 calls out of 3,353 at 8 workers hit a 429 that outlasted 6 retries and were re-sent). Server timeout `unverified` (not documented). | [S6][S8][S26][S28] |
| **OpenCode Console** | Same decision models as the live Console list; Jev 1.13 Free is a limited-time free model. Model contexts in the live Console list match Go (Jev 64K, Gemini 262,144, GPT-6 Luna 1,050,000). | List prices same as Go table. Pay-as-you-go with credits. `usage.cost` is the USD charged to the balance (0 for free models); `opencode.list_cost` is USD at list price; `opencode.billing_source` is `free`, `balance`, `go`, `go-plus` or `byok`; `opencode.allowance` is present for Go. | Paid requests fail with 402 when balance reaches zero or an invoiced credit limit is reached or an invoice is overdue. Budgets reset on the 1st at 00:00 UTC; reaching a budget returns 429. A live invalid-key request returned 401 `authentication_error`. Other per-model HTTP error shapes are `unverified` from the pages read. Server timeout `unverified` (not documented). | [S7][S8][S9][S10][S28] |
| **OpenRouter** | Jev context 262,144 tokens. Requests over about 32,000 bytes of text, and every request with an image, use TypeSafe long-context mode; shorter text uses default mode. Jev 1.14 supports Box; Jev 1.13 and other models do not. Per-provider question, media and asset support varies; unsupported combinations fail with 400 before reaching the provider. | Jev $0.042/M input, output free (live model list and cookbook). `usage.cost` is present. The Decisions API schema describes it as credits; the Jev hub says it is USD. The credit-to-USD ratio is `unverified`. | Documented statuses: 400, 401, 402, 403, 404, 413, 429, 500, 502, 503, 524, 529 (schema). 402 has several cases: transient in-flight budget (`metadata.limit_source = openrouter_in_flight_budget`) carries `Retry-After`; key limit; credits exhausted. 403 is an org/guardrail/workspace/key budget. 429 can be free-model limits (20 RPM; 50/day under 10 credits purchased; 1,000/day at 10 or more), new-account limits, upstream provider limits or DDoS protection. Paid variants have no platform-level request cap. Cookbook client uses 60 s timeout, 5 retries, backoff 1–30 s with jitter, honors `Retry-After`, handles transient 402; the cookbook's 550-item run included a 400-item batch that ran in 8.6 s at 8 workers with no retries. Server timeout `unverified` (not documented). | [S14][S15][S16][S18][S28] |
| **OpenAI direct** | `gpt-6-luna` only. 1–400 questions per request. Score levels 2–10. Files, audio and item references not supported. Model page lists 1,050,000 context, 922,000 maximum input tokens, 128,000 maximum output tokens; applying the model-page context and input limits to Decisions is `inferred`, as the Decisions guide does not restate them. | $0.10/M uncached input; cached input $0.01/M; cache writes $0.125/M; output tokens not charged for Decisions. Over 272K input tokens, model page prices input and cache at 2x. Regional premiums and long-context multipliers apply. Usage reports tokens, no per-call provider cost field was found in the pages read (`unverified`). | Refusals are returned as answer entries, not HTTP errors. HTTP error table, rate limits and timeout behavior were not read at source in this ticket (`unverified`). | [S19][S20] |
| **Azure OpenAI** | `gpt-6-luna` only, by deployment name. Up to 400 questions per request. PNG, JPG, WebP and GIF images; up to 128 images and 32 MB combined. Rolling out to regions where `gpt-6-luna` is available; East US 2 excluded. | Page points to Azure OpenAI pricing; exact per-token rates not listed on the Decisions page (`unverified`). Response usage has tokens, no cost field in the example. | Refusals are answer entries. Error codes, rate limits, retry defaults and timeout behavior were not read at source here (`unverified`). | [S21] |
| **Gemini Developer API** | `gemini-decision-1` on `v1beta` only. 1–1,000 questions; choice 2–255 options; score 2–255 levels; question key 1–64 ASCII chars; context 262,144 tokens; JSON nesting depth 100. Question instructions text only; no media in questions; no conversation, thought or tool-call blocks; no `gs://` URIs; no context caching, Batch API, Flex or Priority inference. | $0.10/M input tokens; output price not applicable because output tokens are always 0; free tier available. Usage returns input tokens by modality and `total_output_tokens: 0`. | 400 for invalid request or limit breach, including safety error codes (`safety`, `prohibited_content`, `blocklist`, `image_safety`, `content_blocked`). 429 `RESOURCE_EXHAUSTED` for rate or spend limits. Standard interactive rate limits on Decision 1: Free 200 RPM / 50,000 TPM / 10,000 RPD; Tier 1 4,500 / 3,000,000 / 150,000; Tier 2 15,000 / 12,000,000 / unlimited; Tier 3 90,000 / 60,000,000 / unlimited. Server timeout `unverified` (not documented). | [S22][S23][S24] |

## 4. What a decision Connection must hold

A Connection is a named way to reach one model: provider, address and model (`known`, [CONTEXT.md](../../../../CONTEXT.md)). Today's `LlmConnection` has `id`, `name`, `provider`, `model`, `api_key`, `base_url`, `single_user_message`, `max_tokens_ceiling`, `max_context_tokens`, `max_history_tokens`, `reasoning_effort`, `provider_order` and `pin_provider_order` (`known`, code [S27]).

The fields below are **inferred design**: each row follows from the `known` provider differences above. The facts cited in the last column are `known`; the field choice is a proposal for the later design tickets (section 5).

| Field group | What the Connection holds | Why it is needed, and source facts |
|---|---|---|
| **Identity** | `id`, `name`; connection kind `decision` (or an equivalent discriminated type, separate from chat `LlmConnection`). | A Connection is named and can be shared by Connection slots. Decision calls do not carry chat fields such as history or `max_tokens` semantics (`inferred` from [CONTEXT.md] and [S27]). |
| **Provider profile** | Profile name for provider defaults (for example `typesafe`, `opencode-go`, `opencode-console`, `openrouter`, `openai`, `azure-openai`, `gemini`, `custom`). | Supplies default path, auth header, usage parser and client quirks. OpenCode and OpenRouter each serve more than one decision route, so provider alone does not determine the wire shape (`known` [S6][S8][S13][S14][S15]). |
| **Wire shape** | `system_one`, `openai_decisions` or `gemini_decisions`. | Selects the request and answer envelope; a codec implements one wire shape. Same provider can serve multiple model families and two wire routes; same wire shape is used by several providers (`known` [S2][S6][S7][S8][S15][S19][S21][S22]). |
| **Address** | Exact endpoint or base URL for the chosen route. | Chat base URLs do not work. OpenCode has separate System One and OpenAI Decisions paths; OpenRouter's Decisions route is `/api/alpha/decisions` while its System One route is `/api/v1/systemone` (`known` [S2][S6][S7][S8][S13][S15][S22]). |
| **Auth** | Auth scheme and credential or environment-variable reference. Scheme is one of: Bearer for TypeSafe direct, OpenCode, OpenRouter and OpenAI; `x-goog-api-key` for the Gemini Developer API; `api-key` or Microsoft Entra ID for Azure OpenAI. | The header name and token source differ by provider. Azure additionally uses the deployment name in the `model` field (`known` [S2][S6][S8][S13][S15][S19][S21][S22]). |
| **Client headers and options** | User-Agent; TypeSafe danger-zone headers; optional provider headers; per-profile namespaced request options (for example OpenRouter routing/session fields, including provider order, and OpenAI prompt cache options). | OpenCode says a client should identify itself with its own User-Agent; ticket-01 live probe showed Python's default User-Agent gets a Cloudflare 403. TypeSafe needs explicit headers for images, Box and long context. OpenRouter has session/trace/provider options and provider order; OpenAI has cache options. (`known` [S1][S2][S6][S15][S19][S28]). |
| **Model identity and pinning** | Provider-specific model ID, deployment name or alias, plus a policy for whether an alias may move. Record the returned model ID on each call. | IDs differ by provider: `jev-1.14.0` vs `jev-1.14` vs `typesafe/jev-1.14`; Azure uses deployment name; OpenAI uses `gpt-6-luna`; Gemini uses `gemini-decision-1`. TypeSafe aliases move and responses report the actual versioned ID (`known` [S1][S6][S7][S14][S19][S21][S22]). |
| **Model capability and limits profile** | Supported question types (`noul`/`predicate`, `choice`, `score`, `box`); max questions; choice and score bounds; per-request and per-question context limits; supported media and placement (`assets`, `state`, `root`, message parts); refusal and confidence support; prompt caching. Reference a model profile and allow connection overrides. | Capabilities vary by model and route, not only by provider: Jev 1.14 has Box and Jev 1.13 does not; TypeSafe score max is 10, Gemini 255, OpenAI 2–10; Gemini takes audio/video/PDF and 1,000 questions while OpenAI takes 400; OpenCode serves Gemini/GPT on System One with `mediaInput`; Gemini has no caching. (`known` [S1][S2][S7][S15][S19][S21][S22][S25]). |
| **Cost and usage profile** | Tokens reported; cost field to read; currency/unit; price table with cache and context-tier rates; Go allowance semantics. Normalize to a result that keeps tokens, provider-reported cost (if any), computed list cost (if needed) and `cost_basis`. | Provider reports differ: TypeSafe and Gemini give tokens only (`known` [S1][S2][S22]); OpenRouter gives `usage.cost` (`known` [S15]); OpenCode Console gives `usage.cost` USD and `opencode.list_cost` (`known` [S8]); OpenCode Go gives `cost = 0` within the plan while `opencode.list_cost` and `opencode.allowance` carry the real accounting (`known` [S6]). No per-call cost field was found for OpenAI (`unverified` [S19][S20]). OpenAI has cache and 272K-tier rates (`known` [S20]); Gemini has 0 output tokens (`known` [S22]); Jev/OpenAI/Gemini output tokens are free while GPT cache writes are charged (`known` [S1][S19][S20][S22][S24]). |
| **Timeout, retry and concurrency policy** | Per-call deadline; retry count or total retry budget; backoff and jitter; retryable statuses; `Retry-After` handling; max in-flight requests. | No cited provider publishes a server deadline (`unverified`, section 8). Client defaults differ: TypeSafe Python SDK 30 s total timeout and 2 retries; OpenRouter cookbook 60 s timeout and 5 retries with transient-402 handling. The OpenRouter cookbook used 8 workers. jev.md's OpenCode Go run hit 429s at the same 8 workers. Error policy must distinguish OpenRouter transient 402 from permanent 402/403, and OpenCode budget 429 from upstream 429. (`known` [S4][S16][S18][S26]). |
| **Response validation and error mapping** | Parser checks: one answer per requested question, matching type, finite probabilities/scores in range; explicit refusal handling; HTTP error mapping; enough detail for Role health and LLM messages later. | Answer shapes differ: map vs array, `noul` vs `predicate`, confidence present or absent, refusal present or absent. OpenRouter cookbook explicitly checks answer types and probabilities in `[0,1]`, and refusals are normal answer entries on OpenAI/Azure/OpenRouter. (`known` [S2][S15][S17][S18][S19][S21][S22]). |

**What a decision Connection must not carry from `LlmConnection`** (`inferred` from the schema and provider differences): `single_user_message`, `max_tokens_ceiling`, `max_history_tokens` and `reasoning_effort` describe chat generation. `provider_order` and `pin_provider_order` are chat Connection fields; OpenRouter's provider order for decision requests moves into the per-profile request options (see above), because it applies only to that provider. `max_context_tokens` is too coarse because TypeSafe distinguishes per-request from per-question context. Quantifier questions, thresholds and Jev-specific answer names belong to the Quantifier, not to the Connection (`inferred`; schema facts from [S1][S2][S27]).

## 5. Proposal for the later design tickets (not a decision)

**This section is a proposal for the map's later design tickets. It does not decide tickets 04 or 05.** The codec split and order below are `inferred` suggestions from the known API differences; tickets 04 and 05 own the questions listed after them.

**Codec proposal (not a decision).** Use one canonical decision request and result, and three codecs, one per wire shape, behind a decision-provider boundary:

- Canonical question kinds: Noul/predicate (yes/no), Choice, Score, and an optional Box capability. Keep `label` and `description` on score levels because OpenAI requires labels while System One and Gemini use ordered descriptions (`known` differences [S2][S19][S22]).
- Canonical result: answers keyed by question name, plus probabilities, confidence when present, refusal state, usage tokens, provider-reported cost and returned model (`inferred`).
- Provider profile holds endpoint, auth scheme, default headers, usage parser, pricing/capability defaults and quirks. The codec holds envelope and answer conversion. Quantifier code sees only canonical types (`inferred`).
- Validate every response before returning: all requested names present, type matches, values finite and in range, refusal and absent-confidence handled explicitly (`inferred`; checks shown in [S18]).

**Implementation order proposal (not a decision).**

1. `system_one` codec first. It covers the owner's first provider, OpenCode Go, and also TypeSafe direct, OpenCode Console and OpenRouter's System One route (`known` coverage [S1][S6][S7][S13]).
2. `openai_decisions` codec next. It covers OpenAI, Azure OpenAI and OpenCode's alternate Decisions route (`known` coverage [S6][S8][S19][S21]).
3. `gemini_decisions` codec only if direct Gemini Developer API calls are wanted. OpenCode already serves Gemini Decision 1 through System One (`known` [S7]; choice `inferred`).
4. Use the engine's existing HTTP/JSON transport. None of the cited docs lists a Rust decision SDK; three small codecs avoid adding vendor SDKs (`known` absence in [S4][S5][S13][S17][S19][S22]; `inferred` design).

**Questions for ticket 04 (Decide how the decision Connection appears to the player).** Ticket 04 must answer, not this report:

- Where a decision Connection appears in Settings and which Connection slots can name it.
- Whether decision calls appear in Role health on their own line, and what health means for a decision model.
- What the LLM messages panel shows for a call that returns typed answers, probabilities, refusal and cost, and what it stores.
- How an empty slot resolves, and whether a decision Connection is optional beside chat Connections.
- How the player sees the model version or pin policy, and how a model change is presented.

**Questions for ticket 05 (Decide how Jev and an LLM share the Quantifier's work).** Ticket 05 must answer, not this report:

- Which parts of the Quantifier's result a decision model decides and which an LLM decides, including room, movement, Characters present and naming an added Room.
- Whether the Quantifier makes one call, two calls conditional on an off-map answer, or keeps the LLM Quantifier.
- How thresholds and calibration are chosen per question and stored.
- What a Cycle does on refusal, timeout, malformed answer, 429 or provider failure, and how long it waits.
- How the engine behaves when no decision model is set.
- Which case sets and whole-Game check decide whether the design is at least as right as today's Quantifier.

## 6. SDKs and the Rust client

All rows are **known** from the cited docs except where marked.

| Provider | Documented clients | Notes | Sources |
|---|---|---|---|
| TypeSafe | Python `typesafe-sdk`; JavaScript/TypeScript `@typesafe-ai/sdk`. | Python `RetryPolicy` defaults: 2 retries, 30 s timeout budget, backoff 0.5–5 s, jitter 0.25, retries 408/429/500–599 and connection/timeout errors, honors `Retry-After`. | [S1][S4][S5] |
| OpenRouter | TypeScript `@openrouter/sdk`, Python `openrouter`, Go `go-sdk`. TypeSafe SDK can be pointed at OpenRouter with base URL `https://openrouter.ai/api` and an OpenRouter key. | TypeSafe SDK's `client.models.list()` fails against OpenRouter because `/api/v1/models` has OpenRouter's response shape, not TypeSafe's. | [S13][S17] |
| OpenCode | TypeScript AI SDK provider `@opencode/ai-sdk-provider`; `opencode.decisionModel("jev-1.14")`. | No Python, Go or Rust decision client is documented on the pages read. Go chat calls require a session ID; direct decision calls do not need `x-opencode-session` (`known` [S6][S11]). | [S6][S11][S12] |
| OpenAI / Azure OpenAI | OpenAI SDKs show `.decisions` examples in TypeScript, Python, Go, Java, .NET and Ruby. Azure shows Python (`openai>=3.26.0`), JavaScript (`openai>=7.30.0`), .NET (`OpenAI 2.15.0`) and REST. | Azure's typed `DecisionsClient` is marked experimental. | [S19][S21] |
| Gemini Developer API | `google-genai` Python (`pip install -U google-genai`) or `@google/genai` JavaScript; SDK 3.2 or later. | REST shown too. | [S22] |
| **Rust** | No Rust decision SDK is listed in the cited docs. | The engine's existing transport has only `call_chat_completions`, which builds `{base_url}/chat/completions` (`known`, code [S27]). A decision call needs a new request path on the underlying HTTP client, not just a new payload (`inferred`). | [S4][S5][S13][S17][S19][S22][S27] |

## 7. Live calls made

All ticket-01 calls and saved outputs are in `~/.local/share/chronicler-evidence/jev-quantifier/ticket-01/` [S28]. The table lists the recorded calls. Rows are **known**, measured in those files.

| Call | What it verified | Result and cost |
|---|---|---|
| **Paid decision call:** `POST https://opencode.ai/inference/go/systemone/v1/systemone` with Go key and `User-Agent: curl/8.5.0`; model `jev-1.14`; one `noul` question. File: `live-call-systemone.json`. | Go System One accepts `state` plus a `questions` map; answer shape is `{type:"noul", noul:0.88}`; response usage has `input_tokens: 303`, `output_tokens: 21`, `cost: 0`, `opencode.billing_source: "go"`, `opencode.list_cost: 0.00001273`, `opencode.allowance: 0.00007636`. | HTTP 200, 0.302 s. **`list_cost: $0.00001273`**. |
| **Go model list:** `GET https://opencode.ai/inference/go/v1/models` with Go key (`live_models.py`; file `opencode-go-models.json`). | 37 entries; decision models are `jev-1.14`, `gemini-decision-1`, `gpt-6-luna-decision`; model entries include `recommended_api: systemone`, context limits, prices, media modalities and API base URL. | HTTP 200. No model call; `list_cost: $0`. |
| **Console model list:** `GET https://opencode.ai/inference/v1/models` with Console key (`live_models.py`; file `opencode-console-models.json`). | 59 entries; decision models are `jev-1.14`, `jev-1.13`, `jev-1.13-free`, `gemini-decision-1`, `gpt-6-luna-decision`; confirms Console System One base URL. | HTTP 200. No model call; `list_cost: $0`. |
| **OpenRouter decision model list:** `GET https://openrouter.ai/api/v1/models?output_modalities=decisions` without auth (`live_models.py`; file `openrouter-decision-models.json`). | 50 entries; Jev entries `typesafe/jev-1.14`, `typesafe/jev-1.13`, `~typesafe/jev-latest`; Jev context 262,144 and price `0.000000042` per token; other decision models and prices. | HTTP 200. No model call; `list_cost: $0`. |
| **OpenRouter endpoint metadata reads** (files `or-jev-endpoints.json`, `or-zdr-decision-endpoints.json`, `or-zdr-typesafe.json`). | Jev endpoint records show two TypeSafe endpoints (default and ZDR tag) with context 262,144 and price `0.000000042`; decision endpoint list contains 33 endpoint records across 8 providers, including 17 distinct model IDs. | Metadata only, no decision call; `list_cost: $0`. |
| **Invalid key on System One** (`live-trap-checks.json`, `invalid_key_401`). | Error body is `{"error":{"type":"authentication_error","message":"Invalid credential"}}`. | HTTP 401. No model call; `list_cost: $0`. |
| **Jev 1.13 on Go** (`live-trap-checks.json`, `jev_1_13_on_go`). | Go key is rejected for `jev-1.13` with 400: "Model jev-1.13 isn't included in OpenCode Go." | HTTP 400. No model call; `list_cost: $0`. |
| **Go usage endpoint** (`live-trap-checks.json`, `usage`). | `GET /inference/go/v1/usage` returns `rolling`, `weekly` and `monthly` status, percent used and reset times. | HTTP 200. No model call; `list_cost: $0`. |
| **Default Python User-Agent with invalid key** (`live-trap-checks-2.json`, `default_ua_invalid_key`). | Cloudflare intercepts the default Python User-Agent and returns `error code: 1010` as plain text instead of the JSON 401. | HTTP 403. No model call; `list_cost: $0`. |
| **No User-Agent with invalid key** (`live-trap-checks-2.json`, `no_ua_invalid_key`). | Missing User-Agent reaches the API and returns the JSON authentication error. | HTTP 401. No model call; `list_cost: $0`. |
| **Bogus question type** (`live-trap-checks-2.json`, `bogus_question_type`). | Invalid question type returns 400 `{"detail":{"error_type":"api_usage_error","message":"Invalid request."}}`. | HTTP 400. No model call; `list_cost: $0`. |

**Total live-call cost for ticket 01: $0.00001273 in `list_cost`.** The paid decision call is the only call with a non-zero `list_cost`. The other calls are metadata reads, validation errors or authentication/User-Agent probes and report no usage. The `opencode.allowance` on the paid call was $0.00007636; it is the amount counted against the Go allowance, not the list price.

**Script-only probes without a saved output.** `live_call.py` also contains a POST to the base URL without `/systemone` and two User-Agent model-list probes. Their outputs are not present in the saved JSON files in `ticket-01/`. I do not count them as verified ticket-01 results. The 404 for a POST to the base URL is reported in [jev.md](../../../_closed/prompt-evals/assets/jev.md) from the earlier prompt-evals ticket-02 run (`known` there [S26]) and is `unverified` for ticket-01 here.

## 8. Unverified claims and open questions

These claims could not be verified at their primary source in this ticket. They are marked `unverified` here and should not be treated as known.

- **Server-side request timeouts for every provider.** No fixed deadline was published in the decision docs read ([S1–S4], [S6–S8], [S14–S19], [S22]). Actual server timeout values are `unverified`.
- **OpenRouter `usage.cost` unit conversion.** The Decisions API schema says credits; the Jev hub says USD. The ratio between credits and USD is `unverified` on the pages read.
- **OpenRouter `/api/v1/systemone` parity for non-Jev models.** The parity of features between `/api/v1/systemone` and `/api/alpha/decisions` for all models is `unverified`; only Jev and the System One path were documented together.
- **OpenCode Console complete HTTP error table.** 402 (balance/credit limit), 429 (budget) and the live 401 are verified. Other model-specific error codes and their body shapes are `unverified`.
- **OpenAI HTTP error codes, rate limits and per-call cost field.** The Decisions guide documents refusals and answer entries, not the full HTTP error table, rate limits or a per-call cost field. These are `unverified` in this report.
- **Azure OpenAI pricing, HTTP error codes, retry defaults and timeouts.** The page links to Azure pricing; it does not list token rates or error/timeout behavior. These are `unverified`.
- **Direct APIs of decision-model makers other than TypeSafe, OpenAI and Google.** Only their OpenRouter exposure was checked. Their direct APIs and support are `unverified`.
- **OpenAI context/input limits applied to Decisions.** The 1,050,000 context and 922,000 input-token numbers come from the `gpt-6-luna` model page. The Decisions guide does not restate them; applying them to Decisions is `inferred` and `unverified` at the Decisions endpoint.
- **Prompt caching for System One.** No prompt caching behavior was found in the cited System One sources; this is `unverified` (not necessarily absent).
- **Whether every provider returns `confidence` on every answer type.** TypeSafe noul lacks it and OpenRouter schema does not require it; Gemini documents it on answers. Behavior for every edge case is `unverified`.
- **The base-URL-without-`/systemone` 404 for ticket 01.** It is known from jev.md's ticket-02 run, but no saved ticket-01 output exists; this is `unverified` for ticket 01.
- **OpenRouter bare/unprefixed model ID mapping.** The pages read document prefixed IDs and aliases; an unprefixed-ID mapping rule was not verified (`unverified`), so use prefixed IDs.

## Sources

- **[S1]** TypeSafe, *Models* — https://docs.typesafe.ai/models.md
- **[S2]** TypeSafe, *System One API reference* — https://docs.typesafe.ai/api/system-one.md (also https://docs.typesafe.ai/api)
- **[S3]** TypeSafe, *Request rules and errors* — https://docs.typesafe.ai/api/errors.md
- **[S4]** TypeSafe Python SDK, *Retries* — https://docs.typesafe.ai/sdk/python/api/retries.md
- **[S5]** TypeSafe, *Client SDKs* — https://docs.typesafe.ai/sdk.md; *Quick start* — https://docs.typesafe.ai/introduction/quickstart.md
- **[S6]** OpenCode, *Go* — https://opencode.ai/docs/console/go
- **[S7]** OpenCode, *Console models* — https://opencode.ai/docs/console/models
- **[S8]** OpenCode, *Inference API* — https://opencode.ai/docs/console/api/inference
- **[S9]** OpenCode, *Billing* — https://opencode.ai/docs/console/billing
- **[S10]** OpenCode, *Budgets* — https://opencode.ai/docs/console/budgets
- **[S11]** OpenCode, *AI SDK* — https://opencode.ai/docs/console/api/ai-sdk/
- **[S12]** OpenCode, *API Overview* — https://opencode.ai/docs/console/api
- **[S13]** OpenRouter, *Jev SDK for TypeScript and Python (TypeSafe SDK)* — https://openrouter.ai/docs/guides/community/typesafe-sdk.md
- **[S14]** OpenRouter, *Jev documentation hub* — https://openrouter.ai/docs/guides/community/jev.md
- **[S15]** OpenRouter, *Submit a Decisions request* — https://openrouter.ai/docs/api/api-reference/alphadecisions/submit-a-decisions-request.md
- **[S16]** OpenRouter, *Limits* — https://openrouter.ai/docs/api-reference/limits.md
- **[S17]** OpenRouter, *Client SDKs* — https://openrouter.ai/docs/client-sdks/overview.md
- **[S18]** OpenRouter, *Classify and Tag Text at Scale with Jev* — https://openrouter.ai/docs/cookbook/evaluate-and-optimize/jev-classification.md
- **[S19]** OpenAI, *Decisions* — https://developers.openai.com/api/docs/guides/decisions
- **[S20]** OpenAI, *GPT-6 Luna model page* — https://developers.openai.com/api/docs/models/gpt-6-luna
- **[S21]** Microsoft Learn, *Use the Azure OpenAI Decisions API* — https://learn.microsoft.com/en-us/azure/foundry/openai/how-to/decisions
- **[S22]** Google, *Gemini Decisions API* — https://ai.google.dev/gemini-api/docs/decisions
- **[S23]** Google, *Gemini API rate limits* — https://ai.google.dev/gemini-api/docs/rate-limits
- **[S24]** Google, *Gemini Developer API pricing* — https://ai.google.dev/gemini-api/docs/pricing
- **[S25]** OpenCode, *Models* (`mediaInput`, `assets` / `state` / `root`) — https://opencode.ai/docs/models
- **[S26]** [jev.md](../../../_closed/prompt-evals/assets/jev.md) — prompt-evals ticket 02 (Parts 1 and 2) and ticket 12 runs. Raw evidence: `~/.local/share/chronicler-evidence/prompt-evals/ticket-02/`, `~/.local/share/chronicler-evidence/prompt-evals/ticket-02/part-2/`, `~/.local/share/chronicler-evidence/prompt-evals/ticket-12/`. This is the source for the older 1,203-call and 3,353-call OpenCode Go measurements, including the 4 persistent 429s at 8 workers, the 3.54 s maximum, the 403 User-Agent trap, and the 64K/32K limits.
- **[S27]** Current code: `src/domain/model/settings.rs` (`LlmConnection`), `src/domain/model/llm_backend.rs` (`LlmBackendType`) and `src/adapters/driven/llm/transport/utils/client.rs` (`call_chat_completions`).
- **[S28]** Ticket-01 live evidence: `~/.local/share/chronicler-evidence/jev-quantifier/ticket-01/`. Files: `live_call.py`, `live_models.py`, `live-call-systemone.json`, `live-trap-checks.json`, `live-trap-checks-2.json`, `opencode-go-models.json`, `opencode-console-models.json`, `openrouter-decision-models.json`, `or-jev-endpoints.json`, `or-zdr-decision-endpoints.json`, `or-zdr-typesafe.json`.
