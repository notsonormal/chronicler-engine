# Narration System

## Connections

The Connection slots in `settings.Settings` map call kinds to saved Connections.
The stored Settings own the Connections and slots. The `connections.json` files of the data folders only fill stored Settings that hold no Connection. Settings that hold a Connection always fill the `Narration` and `Quantifier` slots.

- **`Narration`** (required): Narration, event Narration, Draft of a Narration, and the Story memory writer.
- **`Quantifier`** (required): the Quantifier.
- **`Objective check`** (optional): the Objective check. An empty slot falls back to `Quantifier`.
- **`Impersonate`** (optional): Impersonate, Retry of an Impersonate Input, and Draft of an Input. An empty slot falls back to `Narration`.
- **`Options`** (optional): the Options Agent. An empty slot falls back to `Narration`.

Each Step reads the settings and builds both the prompt and the `calls.Call` from one `Connection`, so a call never sizes its prompt for one Connection and sends it to another.

The API key of a call comes from its Connection. Failing that, it comes from the environment variable of the provider (`OPENROUTER_API_KEY`, `OPENCODE_GO_API_KEY`, `NANOGPT_API_KEY` or `NEURALWATT_API_KEY`), and only when the Connection uses the default address of the provider (`Connection.APIKeyEnvVarAtDefaultAddress`). A key from the environment never reaches another address.

OpenRouter gets a session id derived from the Game id, as `session_id` in the request body. OpenCode Go gets it in the `x-opencode-session` header, followed by the Role of the call. With it, the prompt cache of the provider holds across the calls of one Game.

Structured answers fix the shape of an answer and not its truth, and a Connection can have them off. The reader of each Agent therefore checks every answer itself.

## Narrator

The Narrator writes all story prose: Narration, event Narration, Impersonate Input, and Rewrite Drafts. The model writes prose only, and the engine changes the state of the Game through pure rules (`rules.Apply`) after the text is saved.

Each Game owns its Game settings (`story.GameSettings`), the Narrator Mode and the preset choices included. A new Game takes its starting values from the World and the engine settings, and Reset carries the Game's own values to the new Game.

## Objectives across generation kinds

The table shows which Agents run for each generation kind, whether it adds to the Narration count, and whether it evaluates Triggers.

| Generation kind | Quantifier runs | Objective check runs | Adds to the Narration count | Evaluates Triggers |
|---|---|---|---|---|
| Action, Continue, Guide | Yes | Yes | Yes | Yes |
| Retry, Draft then Use (on Narration) | Yes, from start state | Yes | Yes (from start state) | Yes |
| Event Narration, Retrigger, Manual Event (`POST /events/trigger`) | Yes | Yes | No | No |
| Impersonate Input | Yes | No | No | Yes (load-only Triggers, and event Triggers unless `Events` is `manual`; no nudges) |
| Draft call (Rewrite) | No | No | No | No |
| Options (`/options`) | No | No | No | No |

The opening Narration that a World author wrote adds no Narration count. A Retry of it adds one. When `Events` is `manual`, Action, Continue, Guide, Retry, Draft then Use, and Impersonate Input still evaluate load-only Triggers and skip automatic event Triggers.

## Roles

Each model call records its health under one Role (`internal/domain/failure`):

- `failure.Narrator` (`narrator`): Narration, Impersonate, Rewrite Draft
- `failure.Trigger` (`trigger`): event Narration, Retrigger, and manual Event (`POST /events/trigger`)
- `failure.Quantifier` (`quantifier`): Quantifier
- `failure.ObjectiveCheck` (`objective_check`): Objective check
- `failure.Options` (`options`): Options Agent
- `failure.StoryMemory` (`memory`): Story memory writer

## Document References

- [Game Flow Reference](game-flow.md): the order of `rules.Apply`, Triggers, and Jobs.
