# Facts behind the plan

Collected on 2026-12-26. Each fact is known unless it says inferred. Code paths are in the Go repo at `aebea4f`.

## Model

- **OpenCode Go cannot power the demo.** Its Terms of Use allow only "your own internal use", and forbid making the service, the key or credits available to a third party without written approval. It has no daily token limit. Budgets are monthly, in dollars, and do not count usage inside the Go plan.
- **OpenRouter** lists DeepSeek V4.1 Flash at $0.05 per million input tokens, $0.018 cached and $0.24 output. A key takes a dollar `limit` with `limit_reset` set to `daily`. Section 7 of its terms (last updated 2026-08-31) forbids reselling API access. A demo app being allowed is inferred. The terms also ask that they are passed on to the users of a product.
- **Tokens.** One trial database (`tmp/style-control/style_3062.db`, 3 Games, 131 calls) used about 915,000 prompt tokens, about 80 % cached, and about 35,000 output tokens for 39 Narrations. From this, $1 buys roughly 1,280 Actions. That is one trial with one World.

## Server

- **Isolation is cheap.** A test ran 20 engines in one process, each with its own SQLite file. Each took about 0.1 s to start and about 0.5 MB of Go memory. This was not measured with the in-memory store.
- **Memory.** One Go server used 35.3 MiB in a live session on 2026-12-21, without the memory of the text checker.
- **Save size.** The trial database above, without its prompts, is 885 KB, and about 155 KB compressed. That is 3 Games without uploaded images.
- **Fly.io.** `shared-cpu-1x` with 256 MB costs $2.19 per 30 days in the cheap US regions. A volume costs $0.15 per GB a month. The free plan with a card covers $5 of usage a month. Above $5, the whole month is billed. `fly deploy` makes two Machines unless `--ha=false` is passed. An idle Machine can stop or suspend. Suspend writes its memory to disk.
- **Hetzner**, the alternative: from EUR 5.49 a month before VAT for one server with 1 GB.

## Code

- **One seam builds an engine over any store:** `wiring.Wire(store, deps)`. It imports no SQLite. `bootstrap.Build` always opens SQLite.
- **A complete in-memory store exists:** `internal/testkit/memstore`, about 3,200 lines, some of them fixtures and assertions. It runs the same contract suite as SQLite (`internal/testkit/storesuite`, `docs/storage-spec.md` S7). A guardrail forbids product code to import `internal/testkit`.
- **One active Game per server.** `httpkit.GameBound` refuses a request that names another Game than the active one. `/screen`, `/changes`, `/debug/state` and the Room dialog read the active Game and ignore the name. Jobs and Autoplay already run per Game.
- **A request can already name its Game:** the header `X-Chronicler-Game`, sent by `assets/dashboard-screen.js`.
- **A data folder is read from any `fs.FS`:** `datafiles.LoadShipped`, with `loadWorld`, `loadTriggers`, `loadLorebook` and `loadObjectives`. A `zip.Reader` is an `fs.FS`. Nothing writes this layout.
- **Extra data folders are half there.** `SeedDirs` in `wiring.Deps` serves only their images, and `bootstrap` never sets it.
- **The Game export** (`internal/application/export`, schema 2) is for the trial tools. It leaves out the map, the Lorebook, the Triggers and the images. Nothing imports it.
- **Prompts are stored on two paths:** `Recorder.record` in `internal/application/calls/calls.go` and `RecordCall` in `internal/application/jobsteps/store.go`. The failure banner reads `NewestPerRole`, so the records themselves must stay.
- **API keys.** The Edit Connection form sends the stored key back to the page (`settings.html`, `value="{{.APIKey}}"`). A Connection without a key uses the server's environment variable when it has the provider's default address.
- **No login exists**, and a Connection takes any address, so a stranger could point the server at a private one.
- **Settings** live in the database. `data/settings.json` fills them once, on a new database.
