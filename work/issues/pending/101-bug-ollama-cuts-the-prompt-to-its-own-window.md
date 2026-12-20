# Ollama may cut the prompt to its own window without saying so

Source: the research for [issue 100](../closed/100-feature-give-each-call-the-output-room-it-has.md), 2026-12-18 ([report](../assets/100-output-room/token-limits-research.md), section A3). Owner decision: its own issue, not part of issue 100.

## Problem

- **known** Chronicler assumes an Ollama Connection has a context window of 8,192 tokens when the Connection sets none (`LlmBackendType::default_max_context_tokens`, `src/domain/model/llm_backend.rs`). It fills the prompt to fit that size.
- **known** (research) Ollama's own default window depends on the machine's video memory: 4,096 tokens below 23 GiB, 32,768 from 23 GiB, 262,144 from 47 GiB. Only `OLLAMA_CONTEXT_LENGTH` on the server or `PARAMETER num_ctx` in a Modelfile changes it. The OpenAI-compatible endpoint that Chronicler calls (`http://localhost:11434/v1`) cannot set it.
- **known** (research) When prompt plus output pass the window, Ollama cuts the start of the prompt and shifts the window (`truncate` and `shift` default to true). **inferred** The OpenAI-compatible endpoint still does this by default. The docs do not say.
- **inferred** On a machine below 23 GiB, an Ollama Game with the default settings sends about 8,192 tokens into a 4,096-token window. Ollama then drops the start of the prompt, which holds the instructions and the World, and nothing tells the player.
- Not tested: no Ollama server runs on the `minipc` machine.

## Options to decide

- **A.** Lower the Ollama default window to 4,096. The prompt then fits on any machine, and players with more video memory raise the Context window field.
- **B.** Call Ollama's own `/api/chat` endpoint and send the Connection's Context window as `options.num_ctx`. The window the engine assumes is then the window Ollama uses.
- **C.** Keep 8,192, and tell the player on the Connection form to set `OLLAMA_CONTEXT_LENGTH` to the same value.
- **D.** Ask Ollama for the window of the loaded model before each Game, and use it when the Connection sets none. I don't know whether Ollama reports this.

## Done when

- One option is chosen and built, with a test.
- A check on a real Ollama server shows that the start of the prompt reaches the model.

## Comments

- 2026-12-20 (go-port S4, Go `main` `a252fda`): Go kept Rust's current Ollama default context window (8,192) and OpenAI-compatible endpoint so Go matches `docs/specs/settings.md` and Rust until the owner chooses option A/B/C/D.
