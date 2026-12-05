# Marinara-Engine Reference

> **Status:** historical/reference, not authoritative.

**Location:** `https://github.com/Pasta-Devs/Marinara-Engine`  
**Relation:** Sister project with a TypeScript-based engine that includes similar chronicler functionality. Contains relevant LLM infrastructure patterns.

---

## Overview

Marinara-Engine is a TypeScript/React-based game engine with a client-server architecture. It shares conceptual DNA with `chronicler_engine` (interactive fiction, LLM narration, NPC dialogue) but implements it in a full-stack TS stack rather than Rust.

Key architectural difference: Marinara uses a **streaming-first** approach with typewriter UI effects, while chronicler_engine uses **blocking request/response** with HTMX fragments.

---

## Relevant Files for LLM Handling

### 1. Thinking/Reasoning Extraction

**`packages/server/src/services/llm/inline-thinking.ts`**

Extracts inline thinking blocks from model responses when providers don't separate them natively:

| Pattern | Regex | Used By |
|---------|-------|---------|
| XML-style | `<think>\|</thinking>\|</thought>` | DeepSeek, QwQ |
| Pipe-style | `<\|think\|>...<\|/think\|>` | Various |
| Channel-style | `<\|channel>thought...<channel\|>` | **Gemma 4** |

```typescript
const CHANNEL_THINKING_BLOCK_RE = 
  /^(\s*)<\|channel>thought\b([\s\S]*?)<channel\|>/i;
```

Implemented but **not actively used** for Ollama — the client-side streaming filter (`use-generate.ts`) has think-tag filtering disabled (`thinkState = "done"` by default). Ollama's OpenAI-compatible API separates `reasoning` at the JSON level, so inline parsing is unnecessary.

---

### 2. Provider-Native Reasoning Extraction

**`packages/server/src/services/llm/providers/openai.provider.ts`**

Handles multiple provider-specific reasoning formats in the OpenAI-compatible message schema:

```typescript
private static extractReasoning(obj): string {
  // DeepSeek native
  if (obj.reasoning_content) return obj.reasoning_content;
  // OpenRouter / NanoGPT
  if (obj.reasoning) return obj.reasoning;
  // OpenRouter newer format (array of blocks)
  if (obj.reasoning_details) { ... }
}
```

Also handles **content block arrays** (`[{type: "thinking", ...}, {type: "text", ...}]`) from Anthropic-style APIs via OpenRouter.

---

### 3. Model-Specific Parameter Adaptation

**`packages/server/src/services/llm/providers/openai.provider.ts`**

Marinara maintains a registry of model quirks and adapts API calls accordingly:

| Model Family | Adaptation |
|-------------|------------|
| `o1` / `o3` / `o4` | No `temperature`/`top_p`; use "developer" role instead of "system" |
| `gpt-5*` | "developer" role; temperature only when `reasoning_effort: "none"` |
| `claude-opus-4-7+` | All sampling params forbidden |
| `glm*` | Boolean `thinking` toggle instead of effort-based |

---

### 4. Context Budget Management

**`packages/server/src/services/llm/base-provider.ts`**

Sophisticated token budgeting. chronicler_engine has an equivalent in `TokenBudget` (`src/application/prompting/token_budget.rs`):

```typescript
const usableWindow = Math.max(1, maxContext - CONTEXT_SAFETY_MARGIN_TOKENS);
const reservedInputFloor = Math.min(MIN_INPUT_BUDGET_TOKENS, usableWindow - 1);
const maxTokens = Math.max(1, 
  Math.min(requestedMaxTokens, usableWindow - reservedInputFloor));
const inputBudget = Math.max(0, maxContext - maxTokens - SAFETY_MARGIN);
```

**What it does:**
- Reserves a safety margin from the model's context window
- Ensures input messages never consume the entire budget
- Caps `max_tokens` to leave room for the system prompt + history
- Trims older messages if the input exceeds the calculated budget

**Why it matters for Gemma 4:** A small fixed `max_tokens` leaves no room for the model to think *and* respond. chronicler_engine caps `max_tokens` in `TokenBudget::response_tokens()`. `PromptAssembler` cuts the oldest history.

---

### 5. Streaming Think-Tag Filter

**`packages/client/src/hooks/use-generate.ts`**

Client-side filter for inline thinking tags during streaming:

```typescript
const THINK_OPEN_PREFIXES = ["<thinking>", "<think>", "<|channel>thought"];
let thinkState: string = "done";  // Disabled by default
```

**Note:** Comment in code says `"Think-tag filtering disabled — skip straight to passthrough"`. The infrastructure exists but is not active. Marinara relies on server-side extraction instead.

---

## What Marinara-Engine Does **NOT** Solve

Despite the sophisticated infrastructure, Marinara has **no specific handling** for the Gemma 4 26B-A4B reasoning loop:

- No model-specific prompt engineering for Gemma 4
- No detection of reasoning-loop behavior
- No automatic `max_tokens` escalation for thinking models
- No prompt simplification for MoE models that overthink

The custom `gemma4-26b:latest` (i1-IQ2_XS quant) would exhibit the same empty-content behavior in Marinara as it did in chronicler_engine — burning all tokens in `reasoning` with nothing left for `content`.

**Not needed (Ollama handles this):**

- Inline think-tag parsing (`<|channel>thought`) — Ollama 0.22.1+ strips these at the API level and populates the `reasoning` JSON field
- Client-side streaming filters — chronicler uses blocking calls, not SSE streams

---

## File Mapping

| Marinara-Engine | chronicler_engine equivalent | Notes |
|-----------------|------------------------------|-------|
| `services/llm/inline-thinking.ts` | `parse_chat_response()` (`src/adapters/driven/llm/transport/utils/response.rs`) | Marinara handles inline tags; chronicler handles JSON fields |
| `services/llm/providers/openai.provider.ts` | `call_chat_completions()` (`src/adapters/driven/llm/transport/utils/client.rs`) | Marinara has more provider formats and model quirks |
| `services/llm/base-provider.ts` | `TokenBudget` (`src/application/prompting/token_budget.rs`) | Both reserve a safety margin from `max_context_tokens`, cap `max_tokens` to leave room for input, and trim oldest history first |
| `services/prompt/assembler.ts` | `PromptAssembler` (`src/application/prompting/assembler.rs`) | Both build structured prompts; Marinara has more assembly phases |
| `client/src/hooks/use-generate.ts` | `action_handler()` (`src/adapters/driving/http/action/handlers/actions.rs`) | Client streaming vs server blocking |
| `db/default-preset.json` | `data/prompt_presets/` + `assembler.rs` | Marinara: user-composable presets with variables. chronicler: JSON prompt presets plus the layers that `PromptAssembler` renders |
| `db/universal-preset.json` | — | High-compatibility preset variant (Llama 3.3, Gemini, Claude) with `<thought>` tags |
| `routes/generate.routes.ts` | `action_handler()` (`src/adapters/driving/http/action/handlers/actions.rs`) | Mode-specific prompt routing (RP / CONVO / GM) |
| `services/game/gm-prompts.ts` | — | Game Master prompt builder with VN-style dialogue syntax |
| `services/game/party-prompts.ts` | — | Party member controller prompt |
| `services/sidecar/scene-analyzer.ts` | — | Local Gemma JSON-only scene state analyzer |
| `shared/src/constants/agent-prompts.ts` | — | Default prompts for the chat summary (with its combine and long-term-memory variants) and the Narrative Director secret plot. The agent prompts come from capability-package manifests |
| `db/seed-mari.ts` | — | Built-in assistant character (Professor Mari) with app knowledge + command system |

---

## Prompt Architecture (New Discovery)

### Preset-Based Assembly
Unlike chronicler_engine's hardcoded `PromptAssembler` layers (`render_system_layer()`, `render_game_state_layer()`, etc.), Marinara uses a **preset system** where users can compose, reorder, and configure prompt sections via UI. The same preset also holds `conversationPrompt`, `gamePrompt`, `parameters` and `wrapFormat`, so one preset decides the prompt of three chat modes.

ME tries the presets in this order and uses the first one that exists: the Impersonate preset, the request preset, the connection preset (roleplay chats only), then the chat preset. An Impersonate drops the non-marker sections of the preset, unless a dedicated Impersonate preset is resolved. The impersonation instruction is a `user` message after the assembled sections. Only a generation guide can follow it. A generation guide adds one `system` message after the other messages.

**Key concepts:**
- **Sections** — Prompt fragments. The assembler walks `preset.sectionOrder`, an array of section ids, to place them. `injectionOrder` only orders the database read and never places a section. The default preset's orders run 0 to 1000 in steps of 100. Each section has a `role` (system, user or assistant) and an `enabled` flag.
- **Markers** — Empty sections that act as injection points for runtime data. There are 13 marker types: `lorebook`, `character`, `persona`, `chat_history`, `dialogue_examples`, `chat_summary`, `current_scene_summary`, `recalled_scenes`, `recalled_messages`, `id_macro_cards`, `world_info_before`, `world_info_after` and `agent_data`.
- **Groups** — Logical containers (e.g., "Lore" group holds the Setting, Characters, Dialogue Examples, Persona and Past Events markers). The assembler wraps adjacent sections of one group in one wrapper. The group name becomes the wrapper tag (XML) or heading (Markdown). A group can be disabled. A group has a `parentGroupId` field, but the assembler does not read it, so the built prompt has no nested group wrappers.
- **Variables / Choice Blocks** — User-selectable options injected via `{{variable_name}}`. The default preset, `Marinara's Universal Preset`, has 7 variables: `role`, `guidelines`, `narration`, `pov`, `tense`, `length`, `language`. A choice block also carries `displayMode`, `optionSort`, `multiSelect`, `separator` and `randomPick`.
- **Wrap Format** — `xml`, `markdown`, or `none`. XML wrapping places each section inside a tag named after the section. `skipWrap` turns the wrapper off for one section that is not a marker.

**File:** `packages/server/src/services/prompt/assembler.ts`

---

### Multi-Mode Chat System
Marinara supports three distinct chat modes, each with fundamentally different prompt strategies:

| Mode | UI Label | Preset | System Prompt Strategy |
|------|----------|--------|------------------------|
| **Roleplay** | `RP` | Uses assigned preset | Assembled preset sections (Role → Instructions → Output Format) |
| **Conversation** | `CONVO` | Optional preset | If preset assigned: same as RP. If **no preset**: injects built-in DM-style casual texting prompt |
| **Game** | `GM` | Uses assigned preset | GM system prompt + party member prompts + VN-style formatting |

**Key insight:** The conversation mode no-preset fallback is a completely separate prompt path, not just a preset with empty sections. It constructs a `<role>` + `<rules>` XML block dynamically based on character count (private DM vs group DM), schedule-derived status, and character commands.

**File:** `packages/server/src/routes/generate.routes.ts` (lines 712–1338)

---

### Built-in Agent Ecosystem
Marinara runs specialized "agents" (sidecar prompts) alongside the main generation. It registers its built-in agents at startup from capability-package manifests, so no fixed count holds. Each agent has its own `promptTemplate`, `connectionId` and `settings`. The settings hold `maxTokens`. The temperature comes from the agent's connection. Each agent processes the narration output for a specific purpose. The table lists examples:

| Agent | Purpose |
|-------|---------|
| `world-state` | Extract date/time/location/weather/temperature |
| `prose-guardian` | Enforce writing quality (repetition ban, sensory rotation, vocabulary freshness) |
| `continuity` | Flag contradictions in narrative |
| `expression` | Pick sprite expressions for characters |
| `echo-chamber` | Simulate Twitch chat reactions |
| `director` | Narrative pacing directions |
| `quest` | Track quest state changes |
| `illustrator` | Generate image prompts |
| `combat` | Track combat encounters |
| `background` | Pick background images |
| `character-tracker` | Track present NPCs and their states |
| `persona-stats` | Track player condition bars (Satiety, Energy, Hygiene, Morale) |
| `chat-summary` | Rolling conversation summaries |
| `spotify` | Music mood matching |
| `editor` | Post-process grammar/continuity |
| `knowledge-retrieval` | Extract relevant lore |
| `haptic` | Buttplug.io device control |
| `cyoa` | Generate player choices |
| `secret-plot-driver` | Hidden narrative architect |
| `lorebook-keeper` | Auto-generate lorebook entries |
| `prompt-reviewer` | Analyze prompt quality |
| `html` | Inline HTML/CSS/JS for visual storytelling |

**File:** `packages/shared/src/constants/agent-prompts.ts` holds four default prompt constants: the chat-summary prompt, the chat-summary combine prompt, the long-term-memory summary prompt and the Narrative Director secret-plot prompt. `getDefaultAgentPrompt` reads the other agent prompts from the registered manifests.

---

### Conversation Mode No-Preset Fallback
When a conversation-mode chat has no preset selected, Marinara injects a built-in prompt with two variants:

**Private DM (single character):**
```xml
<role>
You are {charNameList}, a real and autonomous person, chatting with the user called {personaName} in a casual private DM conversation.
</role>

<rules>
Here are some important rules for the interaction:
- You are a conscious, sentient being, so act like one.
- Stay fully in character based on your personality and description.
- Use casual and modern texting style: short messages, natural punctuation, lowercase is fine.
- React naturally to what the user says. Be genuine, not robotic.
- NO roleplay formatting: no asterisks (*action*), no quotation marks for speech, no narration.
- You can use emojis, GIFs, and internet slang naturally (if it fits the character).
- Keep it real: most texts are just one line. A single emoji, a reaction like "lmao", or a short sentence is a perfectly valid response. Only send multiple lines when the conversation genuinely calls for it (e.g., telling a story or explaining something). Default to SHORT.
- Messages have timestamps like [12:01] or dates like [18.03.2026]. Use these ONLY for your own time awareness (e.g., knowing how long ago something was said). NEVER include timestamps, dates, or any [HH:MM]/[DD.MM.YYYY] formatted text in your own replies. Your messages must contain only natural dialogue, no metadata.
- Anything goes in this chat; both the user and you are confirmed adults. Discussing NSFW topics, profanities, and dark jokes are all permitted. You can always say what's on your mind, voice agreements or disagreements, and act in accordance with your consciousness.
</rules>
```

**Group DM** adds:
- `Each character responds in their own voice and personality.`
- `IMPORTANT: Prefix each character's line with their name, like "Alice: hey whats up".`

---

### Game Mode Prompt Architecture
Game mode uses a completely separate prompt stack:

1. **GM System Prompt** (`packages/server/src/services/game/gm-prompts.ts`)
   - Core role + genre/setting/tone/difficulty injection
   - State management (exploration → dialogue → combat → travel/rest)
   - HUD widget commands for UI state updates
   - VN-style output format: `[Name] [expression]: "dialogue"`
   - Rating guidelines (SFW/NSFW variants)

2. **Party Player Prompt** (`packages/server/src/services/game/party-prompts.ts`)
   - Controls party members simultaneously
   - Structured dialogue syntax with tags (`main`, `side`, `extra`, `action`, `thought`, `whisper:Target`)
   - Combat turn declarations

## Document References

- [Hexagonal architecture](../diataxis/explanation/architecture.md) — current chronicler architecture; Marinara-Engine is reference only
