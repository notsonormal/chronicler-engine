# record-prompts

One data-driven script that records what a Chronicler Engine program sends to the
model and the HTML of its worlds page. It drives any program that serves the same
HTTP forms, never calls a real model, and needs no API key.

## Files

- `record_prompts.py`: the recorder (Python standard library only).
- `recordings.json`: all scenarios. Each entry names the world, persona, seed,
  connection, reply queues, actions and recorded output files.
- `inputs/`: states, response texts and seed data copied from the Go repository's
  `internal/application/prompt/testdata/rust/` (`state_*.json`, `*.response.txt`).

## Record a Rust commit

```bash
python3 work/wayfinder-maps/go-port/assets/record-prompts/record_prompts.py \
  0ca44729 /tmp/record-prompts/0ca44729
```

The script creates a detached worktree at
`/workspace/worktrees/chronicler-engine/record-prompts` (or `--worktree`), starts
the program through `build.py run -- ...` in its build slot, and removes the
worktree when it finishes. `build.py` keeps one cargo target folder for that
checkout path under `~/.cache/chronicler-targets/record-prompts-<hash>`, so later
commits reuse the same build folder.

`--compare <reference_dir>` compares every recorded file with the same-named file
in the reference folder:

```bash
python3 work/wayfinder-maps/go-port/assets/record-prompts/record_prompts.py \
  0ca44729 /tmp/record-prompts/0ca44729 \
  --compare /tmp/record-prompts/today
```

`--only <scenario>` records one scenario.

## Outputs

The output folder gets one `*.request.json` file per recording and `worlds.html`.
At Rust `2481a08c` these are 51 requests (52 files). The `objective_stream` and
`objective_cut` scenarios record the Objective blocks that start at that commit.
The request formats in `recordings.json` keep the exact JSON layout of the
existing recordings (`raw`, `raw-messages`, `pretty-all`, `pretty-escaped`,
`pretty-escaped-nl`, `pretty-utf8-nl`), so the request comparison is
byte-for-byte.

A screen recording with the format `page-without-times` writes `HH:MM` for each
clock time, so two runs compare equal.

Across two programs, compare the requests byte-for-byte; the raw `worlds.html`
bytes are not expected to be equal. Go `html/template` removes whitespace between
HTML tags, which Rust templates keep. `TestScreenPartDOMParityAgainstRust`
normalizes `worlds` with `reInterTagSpace` (`>\s+<` to `><`) and `TrimSpace`
(and date/time normalization, though the worlds page has no dates or times). At
Rust `0ca44729` versus Go `rust-catch-up`, that normalization makes the two
worlds pages equal; the raw files differ only in that whitespace.

Each HTTP POST to the fake model server is classified as narration, quantifier,
options, memory or objective_check from its prompt text, and the next queued reply
of that kind is returned. An objective_check call with no queued reply gets `[]`:
no Objective is done, so a program that does not make the call records the same
requests. The fake server accepts any path under the connection's base URL, so it
works for the OpenAI-compatible providers. Missing replies and failed jobs fail the
run instead of being hidden.

## Driving another program

Run all scenarios on the Go program and compare with the Rust `0ca44729`
recording:

```bash
export OPENCODE_GO_API_KEY=recorded
python3 work/wayfinder-maps/go-port/assets/record-prompts/record_prompts.py \
  --start-cmd '/tmp/record-prompts/go-chronicler -addr {host}:{port} -db {db} -world {world} -persona {persona} -data {data} -skip-text-check-warmup' \
  --start-cwd /workspace/worktrees/chronicler-engine-go/rust-catch-up \
  --data-dir /workspace/worktrees/chronicler-engine-go/rust-catch-up/data \
  /tmp/record-prompts/go --compare /tmp/record-prompts/0ca44729
```

Add `--only <scenario>` to run one scenario. Placeholders: `{python}`, `{host}`,
`{port}`, `{db}`, `{world}`, `{persona}`, `{seed_dir}`, `{seed_args}` (empty or
`--seed-dir <dir>`), and `{data}`. With `--start-cmd` no Rust worktree is created
and no `build.py` runs.

With `--start-cmd`, `--data-dir` and a scenario that has a seed, `{data}` is a
temporary folder under the run's work directory: it symlinks the shipped `data/`
entries and adds the scenario's seed in the same data layout (`worlds/`,
`characters/`, `personas/`). A program without `--seed-dir` therefore sees the
shipped data plus the seeded World. Without a seed, `{data}` is the `--data-dir`
value unchanged.

`GET /debug/state` writes a Message kind differently in the two programs: Rust
serializes the `MessageKind` enum (for example `"Narration"` and
`{"EventNarration": {...}}`), while Go writes lowercase snake string kinds
(`"narration"`, `"event_narration"`, `"opening_narration"`, `"typed_input"`,
`"impersonate_input"`). The script maps both to one internal name.

## HTTP contract used

The script edits the existing connection `opencode-go-deepseek-v4.1-flash` through
`POST /connections/{id}/edit` to point at the fake server, optionally updates game
settings through `POST /games/{game}/settings`, creates games with `POST /games`,
and sends actions, `/options`, `/swipe/new`, `/rewrite`, `/rewrite/new-draft`,
`/history/delete`, and `/retrigger`. It reads message IDs from `GET /debug/state`,
the active game from `GET /screen?parts=header`, job state from
`GET /debug/is_busy`, and the worlds page from `GET /screen?parts=worlds`. It sends
`X-Chronicler-Game` on game-bound requests. The fake connection uses dummy
`OPENCODE_GO_API_KEY`/`OPENROUTER_API_KEY` values and `RUST_LOG=warn`.
