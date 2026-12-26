# Which tools could run the eval, and can both harnesses run without a person?

Type: research
Status: resolved
Blocked by: —

## Question

Is an existing eval tool better than our own script? Can `pi` and Antigravity do a run without a person, with the model, the effort and the tokens on record?

## Answer

Report: [research-tools.md](../assets/research-tools.md), 2026-12-24, by a `researcher` sub-agent. It tried both harnesses with one-line prompts only.

- **Our own script.** Harbor has adapters for both harnesses, but needs Docker. The report measured the Go gate, so its time estimates do not hold for Rust.
- **`pi` 1.10.0** runs without a person and records tokens and a list-price cost. The model `nw-daily/deepseek-v4.1-flash` exists only while the `neuralwatt-daily` extension is loaded.
- **`agy` 1.6.4** does too, but reports tokens and no price. `agy usage --json` shows the quota that is left. It has no setting for a clean profile, so past conversations stay readable unless we block them.
- **Terms.** Google's terms name headless use of the CLI as permitted. Anthropic's consumer terms forbid access "through a bot, script, or otherwise" without an API key or explicit permission (the coordinator checked the text on 2026-12-24). The owner chose the subscription; see the map's Notes.
