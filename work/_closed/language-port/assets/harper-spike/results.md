# Prototype spike: run the Harper text check from Go (ticket 08)

Status: spike complete, no tracked file changed in either repo; all artifacts live in
`/workspace/chronicler-engine-go/tmp/harper-spike/` (git-ignored `tmp/`). The baseline source lives in
`/tmp/research/harper-baseline*`.

Labels: **[known]** = read from source/docs or directly measured; **[inferred]** = follows from what was
read/measured but was not itself run; **[guessed]** = estimate or unverified expectation.

## 1. Inputs

`/workspace/chronicler-engine-go/tmp/harper-spike/inputs.json` was written before either way ran.

- **[known]** 35 inputs: 15 spec inputs from `actions.md` scenarios 36-43 plus 20 player Actions
  (`p01`-`p20`) with letter reversals, b/d swap, phonetic spellings, missing/inserted letters,
  homophones (their/there, threw/through, were/where, passed/past) and run-together/contraction errors
  (`cant`, `alot`). Modes: 24 `spell` (3 of them engine-command skips), 7 `spell_grammar`,
  2 `grammar`, 2 `disabled`; 30 inputs run through Harper and 5 are skipped (the 3 engine commands
  in scenario 36, `Disabled` in scenario 41 and failed settings read in scenario 42).
- **[known]** The spec inputs are every text-check scenario input found in `actions.md` (36-43),
  `screen.md` and `settings.md`: `screen.md` has only the failed text-check save line and `settings.md`
  scenario 8 only saves `check_mode=spell`, so they contribute no text to check; browser specs say
  "misspelled command" without concrete text. This is why the 20 player Actions fill the gap.
- **[known]** `harper_text` is the string the Rust `ActionCheck::issues_of` passes to `TextChecker`:
  command trimmed, then `{{user}}` replaced by the Persona name; engine commands are marked
  `check_runs=false` because `ActionCheck::before_send` skips the checker for `/guide`, `/impersonate`
  and `/options`.
- **[known]** `ignored_words` carries the Game names for scenarios 38 and 39, and `/guide` for scenario
  40, matching `ViewQuery::game_names` and `dictionary_words` (`word` and `word's` variants).

## 2. Method

### Baseline (Rust, `harper-core` 0.25.x)

- **[known]** `Cargo.toml` asks for `harper-core = "0.25.0"`, but `Cargo.lock` pins **0.25.1**; both
  `=0.25.1` (`/tmp/research/harper-baseline`) and `=0.25.0` (`/tmp/research/harper-baseline-0250`) were
  built and produced **0 differing results on the 35 inputs** (`baseline.json` ==
  `baseline-0.25.0.json` in suggestions, kinds and corrected text). The baseline program copies the
  logic of `src/adapters/driven/text_check/harper_text_checker.rs` and `src/adapters/driven/utils/harper.rs`
  (curated dictionary, `AvoidCurses` off, `Spell`/`Grammar`/`SpellGrammar` rule toggles,
  `dictionary_words`, `apply_suggestions`, `LintKind` mapping).
- **[known]** `ordered-float` was pinned to 5.3.0 (the version in the Rust repo's `Cargo.lock`) because
  the latest 5.5.1 requires rustc 1.90 and this machine has rustc 1.88.0.

### Way A (`harper-ls` helper process)

- **[known]** Downloaded `harper-ls-x86_64-unknown-linux-gnu.tar.gz` and
  `harper-cli-x86_64-unknown-linux-gnu.tar.gz` from release `v3.4.0` (sha256
  `d80ca6f9…` and `7e677037…`). `harper-ls --version` = 3.4.0, `harper-cli core-version` = v3.4.0.
- **[known]** Throwaway Go program `a/main.go` (own `go.mod`, stdlib only) starts `harper-ls --stdio`,
  answers `workspace/configuration` with the mode's full 989-rule `linters` map plus temp dictionary paths
  (`rules-config.json` came from `harper-cli config`), writes ignored words to the user dictionary file,
  sends `textDocument/didOpen`/`didChange` with `languageId:"plaintext"`, waits for
  `textDocument/publishDiagnostics`, then calls `textDocument/codeAction` per diagnostic and reads the
  `HarperIgnoreLint` arguments for `lint_kind`, span and suggestions (quickfix titles were only text).
- **[known]** Observed `harper-ls` behavior: `update_document` pulls `workspace/configuration` on every
  open/change, but an existing document's linter is only rebuilt when its dictionary changes; changing a
  mode on the same document URI left the old rules active. The harness used one document URI per mode
  (`a/doc-spell.txt`, `a/doc-grammar.txt`, `a/doc-spell_grammar.txt`) and writes the dictionary file per
  input, which gave correct mode behaviour.
- **[known]** Warm-up: one checked input run first. Then 3 rounds x 30 checked inputs = 90 timing samples.
  `diag_ms` is send -> `publishDiagnostics`; `total_ms` adds the per-diagnostic `codeAction` round trips.
  RSS is `VmRSS` from `/proc/<pid>/status`.

### Way B (`harper.js`)

- **[known]** `npm install harper.js@3.2.0` in `b/`; npm latest at run time is **3.2.0**, while shipped
  binaries are **3.4.0** (a version skew between the two ways). Node 24.23.0.
- **[known]** Node harness `b/main.mjs` uses `LocalLinter({binary: binaryInlined})`,
  `getDefaultLintConfig()` (971 rules; fewer than harper-cli's 989), per-mode config, cached
  `setLintConfig`/`clearWords`/`importWords`, `lint(..., {language:'plaintext'})`, applies first
  suggestion in descending char-span order. Same 3 rounds x 30 inputs = 90 samples; warm-up first.
- **[known]** Browser harness `b/browser-run.mjs` was served on an ephemeral 127.0.0.1 port, launched
  under the machine browser slot (`machine_slot.hold(m.BROWSER, ...)`) with Playwright 1.66.1's installed
  `chromium_headless_shell`, page imports `/dist/index.js` + `/dist/binaryInlined.js`, same inputs in-page.
  Server closed and browser closed at the end of the run.

### Exact timing commands run

```bash
# Baseline build + run (0.25.1; the 0.25.0 run used the same commands in harper-baseline-0250)
cd /tmp/research/harper-baseline
CARGO_BUILD_JOBS=2 nice -n 10 cargo update ordered-float --precise 5.3.0
CARGO_BUILD_JOBS=2 nice -n 10 cargo build --release
nice -n 10 ./target/release/harper-baseline \
  /workspace/chronicler-engine-go/tmp/harper-spike/inputs.json \
  > /workspace/chronicler-engine-go/tmp/harper-spike/baseline.json

# Way A build + measured run
cd /workspace/chronicler-engine-go/tmp/harper-spike/a
export PATH=$HOME/.local/go/bin:$PATH
go build -o harper-spike-a .
nice -n 10 ./harper-spike-a /workspace/chronicler-engine-go/tmp/harper-spike/a-results.json

# Way B Node measured run
cd /workspace/chronicler-engine-go/tmp/harper-spike/b
nice -n 10 node main.mjs /workspace/chronicler-engine-go/tmp/harper-spike/b-results.json

# Way B headless Chromium measured run (holds the browser slot; ephemeral server lives inside Node script)
cd /workspace/chronicler-engine-go/tmp/harper-spike/b
nice -n 10 python3 run-browser-slot.py

# harper-cli one-shot probe (10 runs after 1 warm-up, stdlib Python timing)
# spawn `a/bin/harper-cli lint --format json --quiet --only SpellCheck` per check, stdin text
```

## 3. Measured numbers

| Metric | Way A: `harper-ls` 3.4.0 stdio helper | Way B Node: `harper.js` 3.2.0 | Way B browser: `harper.js` 3.2.0 |
|---|---|---|---|
| Helper/process start | init response **3.55 ms**; cold first check **797 ms** (another run 684 ms) | import **314 ms** + wasm setup **2.59 s** = **2.91 s** (another run: 2.13 s total) | page goto -> ready **2.97 s** (another run: 2.17 s); module -> ready **2.61 s** (other: 1.85 s); browser launch **113 ms** |
| First check | first check total **798 ms** (includes dictionary build) | first check lint **132 ms**, total **164 ms** (other run 80/108 ms) | first check lint **74 ms**, total **118 ms** |
| Per check lint, warm (90 samples) | diagnostics only: median **5.41 ms**, p90 **20.04 ms**, max 27.5 ms | median **3.49 ms**, p90 **6.62 ms**, max 34.9 ms | median **2.55 ms**, p90 **5.40 ms**, max 12 ms |
| Per check total (incl. suggestions / config/dict) | median **6.29 ms**, p90 **20.83 ms**, max 29.6 ms (earlier run median 5.67, p90 19.5) | median **5.04 ms**, p90 **34.65 ms**, max 61.4 ms | median **4.00 ms**, p90 **16.60 ms**, max 45.1 ms |
| Process memory | `VmRSS` **174.7 MB** after warm, **175.6 MB** after runs (~171-172 MiB) | `rss` **621 MB** after warm, **636 MB** after runs (`heapUsed` ~64 MB, `external` ~221 MB, `arrayBuffers` ~21 MB) | process tree (7 procs, includes Chromium): RSS ~1.01 GB, **PSS ~740-755 MB**; JS heap used **86 MB** / total 91.7 MB |
| What ships beside the Go binary | `harper-ls` executable per platform (Linux gnu **68,393,360 B** / tar.gz 16,768,406 B; musl tar.gz 16,852,258 B; Windows `x86_64-pc-windows-msvc.zip` 15,837,976 B); no data files; user dictionary file is a path option | Nothing beside the Go server on Linux/Windows. Dashboard downloads harper.js assets (below) | Same as Node: server ships harper.js assets, no helper |
| Extra process / lifecycle | one child process (or pool), must supervise, configure, timeout, restart; handles per-check document state | none on server | none on server; browser holds wasm/worker |

- **[known]** Baseline `harper-core` lint-only timing (not server end-to-end; dictionary/linter were built
  outside the timer): median **1.81 ms**, p90 **2.44 ms**, max 6.80 ms over 30 inputs.
- **[known]** `harper-cli` one-shot (spawn per check) took **714-822 ms**, median **732 ms** per check; exits
  **1** when lints are found; JSON suggestions are human strings (`"Replace with: “castle”"`), and rules
  are filtered with `--only`/`--ignore` and `--user-dict-path`. It is 3.4.0 with a 64,269,216 B binary /
  15,536,423 B tar.gz. **[inferred]** It is unsuitable as the per-check helper because ~0.7 s per check
  is 100x the persistent `harper-ls` warm path, while `harper-ls` already covers the same engine.
- **[known]** `harper-ls` on this Linux gnu build dynamically links `libgcc_s`, `librt`, `libpthread`,
  `libm`, `libdl`, `libc` (glibc). A musl tarball is published as an alternative.
- **[inferred]** Windows zip likely contains a single `harper-ls.exe` and the musl build is a standalone
  static substitute; the Windows zip contents and musl binary were not downloaded/extracted in this spike.
- **[known]** Bundled SQLite aside, Way A adds ~175 MB resident helper memory to the Go server host;
  Way B adds a one-time load to the browser and its numbers are browser-process numbers, not an isolated
  measurement of harper.js memory. **[inferred]** Most of the browser PSS is Chromium itself, not the
  wasm module.

### Browser asset sizes (`node_modules/harper.js/dist`, gzip -9)

| File | Raw bytes | gzip bytes |
|---|---:|---:|
| `index.js` | 142,286 | 31,786 |
| `BinaryModule-DMhzYB6c.js` | 90,471 | 17,826 |
| `harper_wasm_bg.wasm` (full) | 20,624,501 | 8,445,401 |
| `harper_wasm_slim_bg.wasm` (slim) | 20,317,998 | 8,342,168 |
| `binaryInlined.js` (full wasm inlined as data URL) | 27,499,637 | 10,386,879 |
| `slimBinaryInlined.js` | 27,090,990 | 10,237,092 |

- **[known]** Package unpacked size on npm is **95,809,831 B** (~92 MB); only the chosen files need
  serving. Separate-wasm layout costs ~232.8 KB JS + 20.62 MB wasm raw (~8.50 MB gzip); inlined layout
  costs ~27.50 MB JS raw (~10.39 MB gzip) + ~232.8 KB code. Browser run measured the **inlined** layout
  only; separate-wasm load timing was not measured.
- **[known]** `harper.js` package.json/README/d.ts do not contain an "unstable" string, but the v3.4.0
  harper.js docs Introduction says the package is "currently in early access. This means that the API is
  not yet stable and we are still working out the kinks." Treat the API as unstable and pin an exact
  version.

## 4. Suggestion comparison per input

Suggestions are shown as `kind: first suggestion` for each issue (every input had at most 2 issues).
Node and browser B produced identical suggestions; harness metadata `rule`/`kind` was normalised to the
Rust `IssueKind` names (`spell`, `grammar`, `style`, `capitalization`, `formatting`, `other`).
Messages differ only in wording from Harper versions (baseline curly quotes `“casle”`; 3.4.0/3.2.0
backticks `` `casle` ``); new 3.4.0 rules also report kinds such as `Grammar`, `Agreement`, `WordChoice`.

| Input | Mode | Baseline harper-core 0.25.x | A: harper-ls 3.4.0 | B: harper.js 3.2.0 (Node = browser) |
|---|---|---|---|---|
| `spec36-engine-guide` | spell | — (not checked) | — (not checked) | — (not checked) |
| `spec36-engine-options` | spell | — (not checked) | — (not checked) | — (not checked) |
| `spec36-engine-options-args` | spell | — (not checked) | — (not checked) | — (not checked) |
| `spec36-plain` | spell | spell: 'castle' | spell: 'castle' | spell: 'cable' |
| `spec37-preview` | spell | spell: 'castle' | spell: 'castle' | spell: 'cable' |
| `spec38-ignored-spell` | spell | spell: 'castle' | spell: 'castle' | spell: 'cable' |
| `spec38-ignored-spellgrammar` | spell_grammar | spell: 'castle' | spell: 'castle' | spell: 'cable' |
| `spec38-names-spell` | spell | none | none | none |
| `spec38-names-spellgrammar` | spell_grammar | none | none | none |
| `spec39-user-casle` | spell | spell: 'castle' | spell: 'castle' | spell: 'cable' |
| `spec39-user-around` | spell | none | none | none |
| `spec40-persona-engine` | spell | none | none | none |
| `spec41-disabled` | disabled | — (not checked) | — (not checked) | — (not checked) |
| `spec42-settings-failed` | disabled | — (not checked) | — (not checked) | — (not checked) |
| `spec43-confirm` | spell | spell: 'castle' | spell: 'castle' | spell: 'cable' |
| `p01` | spell | spell: 'castle' | spell: 'castle' | spell: 'cable' |
| `p02` | spell | spell: 'gourd' | spell: 'guard' | spell: 'gourd' |
| `p03` | spell | spell: 'flak' | spell: 'talk' | spell: 'talk' |
| `p04` | spell_grammar | none | grammar: 'There' | grammar: 'There' |
| `p05` | spell | none | none | none |
| `p06` | spell_grammar | none | none | none |
| `p07` | spell | spell: 'relieve' | spell: 'receive' | spell: 'receive' |
| `p08` | spell_grammar | grammar: 'should have' | grammar: 'should have' | grammar: 'should have' |
| `p09` | spell | spell: 'cumming'; spell: 'mountain' | spell: 'coming'; spell: 'mountain' | spell: 'cumming'; spell: 'mountain' |
| `p10` | spell | spell: 'useful' | spell: 'useful' | spell: 'useful' |
| `p11` | spell | spell: 'wisher' | spell: 'whisper' | spell: 'wisher' |
| `p12` | spell | spell: 'heavy' | spell: 'heavy' | spell: 'heavy' |
| `p13` | spell_grammar | spell: 'gourd' | spell: 'guard' | spell: 'gourd' |
| `p14` | grammar | none | none | none |
| `p15` | spell | spell: 'liberty' | spell: 'liberty' | spell: 'liberty' |
| `p16` | spell | spell: 'fend' | spell: 'friend' | spell: 'friend' |
| `p17` | spell_grammar | none | none | none |
| `p18` | grammar | none | grammar: 'decide' | grammar: 'decide' |
| `p19` | spell | spell: 'windowsill' | spell: 'windows' | spell: 'windowsill' |
| `p20` | spell | spell: 'slot'; spell: 'drawbridge' | spell: 'about'; spell: 'drawbridge' | spell: 'allot'; spell: 'drawbridge' |

Agreement counts (**[known]**, measured on the 35 inputs; 30 are actually checked, 5 skipped):

- **[known]** A vs baseline: exact `(kind, suggestion)` pairs equal on **24/35 inputs** (19/30 checked;
  all 5 skipped agree trivially), issue presence equal on **28/30 checked**, corrected text equal on
  **19/30 checked**. Total issues: baseline 22, A 24 (A finds `Their`→`There` and `decides`→`decide`,
  which 0.25.x misses).
- **[known]** B (Node and browser identical) vs baseline: exact pairs **22/35** (17/30 checked), issue
  presence **28/30**, corrected text **17/30**.
- **[known]** A vs B: issue presence **30/30 checked** and kind multisets **30/30 checked**, exact
  pairs **22/35** (17/30 checked), because the two ways ship different Harper versions (3.4.0 vs 3.2.0)
  with different first suggestions (`castle` vs `cable`, `guard` vs `gourd`, `coming` vs `cumming`,
  `whisper` vs `wisher`, `windows` vs `windowsill`, `about` vs `allot`).
- **[known]** The ignored-name scenarios (38/39), `{{user}}` substitution (39), `/guide waves.` (40),
  disabled/failed-read skips (41/42) and `/options`/`/guide` skips (36) agree in all three columns.

## 5. What each way changes in the dashboard and `POST /action/check`

### Way A — `harper-ls` helper behind the server

- **[known]** Dashboard JS (`assets/`) and HTML (`assets/index.html`) need **no change**: the command form
  already posts `hx-post="/action/check"` into `#action-preview`; the preview's Send Original / Send with
  edits already post `/action`.
- **[known]** HTTP protocol of `POST /action/check` stays the same as the Rust server: a 200 empty body
  when no issue or the mode is Disabled/failed (action started at once), or the same
  `.text-check-preview` HTML fragment (Original, editable Suggested textarea, `.issue-tag <kind>` rows,
  Send Original / Send with edits / Cancel) when issues exist.
- **[known]** Go server work outside the helper: implement the Rust `ActionCheck` rule (trim, skip
  `/guide`, `/impersonate`, `/options`, read settings mode, read Game names, substitute `{{user}}`, pass
  ignored names), port the preview template/kind mapping, and wire the helper as the `TextChecker` adapter.
  Today Go's `/action/check` is aliased straight to `/action` (`internal/adapters/http/server/server.go`).
- **[known]** Helper adapter responsibilities: spawn `harper-ls --stdio`; initialize; answer
  `workspace/configuration`; configure temp user-dictionary/workspace/stats/include paths so it never
  writes HOME; send text as `plaintext`; collect diagnostics; call codeAction per diagnostic to get
  suggestions; convert LSP UTF-16 line/character spans to byte offsets; map 3.4.0 `LintKind` variants
  (`Grammar`, `Agreement`, `Usage`, `WordChoice`, `Malapropism`, `Eggcorn`, `Typo`, `BoundaryError`,
  etc.) onto the six existing kinds; build corrected text from first suggestions in descending order.
- **[known]** Mode changes/ignored words: harper-ls reloads its user dictionary on document update, and a
  mode change needs a new document or a `didChangeConfiguration` rebuild; messages from 3.4.0 are
  backticked rather than curly-quoted, which is a small player-visible wording change inside the same
  pop-up structure.
- **[inferred]** Operational design: one persistent helper behind a mutex (or one per mode/worker),
  warm it at server start with a dummy check so the first player Send does not pay the ~0.7 s dictionary
  build, restart on crash/timeout, and serialize checks to avoid document-state races. `harper-cli`
  remains a possible fallback but costs ~0.73 s per check.

### Way B — `harper.js` in the browser before Send

- **[known]** The dashboard JS must change substantially: load `harper.js` (prefer `WorkerLinter` per
  Harper docs for interactive pages; `LocalLinter` was the Node measurement), get the current check mode,
  ignored names (World, Persona, Characters, Rooms) and Persona name from the server, substitute
  `{{user}}`, lint, build the same preview DOM (Original, Suggested textarea, issue tags, buttons) and
  keep the existing preview/focus/unsaved-draft/send behavior from the browser specs. Browser specs
  currently assume the server returns a preview.
- **[known]** `POST /action/check` protocol consequences: either the dashboard stops calling it and
  checks locally before `POST /action` (then the server-side `/action/check` contract and actions.md
  scenarios 36-43 no longer describe the browser path and must be revised or kept as a second server
  implementation), or `/action/check` is reduced to returning check context and the server check is
  duplicated. Either choice changes the protocol/spec surface that the ticket says stays fixed.
- **[known]** New server/assets surface: serve `index.js`, `BinaryModule-*.js` and either 20.6 MB wasm +
  `binary.js` or 27.5 MB `binaryInlined.js` (sizes above; gzip 8.45-10.39 MB), with correct wasm MIME
  type and cache headers; pin `harper.js` 3.2.0 because the API is early-access/unstable; keep server
  settings/ignored-name data available to the client (new endpoint or embedded metadata).
- **[known]** Cold cost in headless Chromium: ~2.2-3.0 s page/module-to-ready and ~0.1 s first check on a
  local loopback server; on a real network the 8.5-10.4 MB download adds more. Warm check median
  ~2.5-3.5 ms lint / ~4-5 ms total, p90 ~5-35 ms depending on run. Browser process-tree PSS ~740-755 MB
  (includes Chromium).

## 6. Recommendation

**Recommendation: choose Way A — `harper-ls` v3.4.0 as a supervised stdio helper process behind the Go
server's `TextChecker` port.**

- **[inferred]** It preserves the ticket's fixed player-visible boundary: the dashboard JS/index.html and
  the `POST /action/check` request/response (including the preview HTML and the issue kinds the specs
  assert) need no changes, and all game-name/settings data stays server-side. Way B would rewrite the
  check path in the browser and force the spec protocol to change or be duplicated.
- **[known]** Both ways give sub-20 ms warm checks on these 35 small inputs; the meaningful latency is
  A's cold ~0.7-0.8 s, which can be moved to server startup by one warm-up check (**[inferred]**), and B's
  ~2-3 s browser load/download for 8.5-10.4 MB gzip of assets.
- **[known]** A ships a 68 MB Linux binary (16.8 MB tar.gz; 15.8 MB Windows zip) and costs ~175 MB helper
  RSS per process; B ships ~21 MB raw wasm assets (8.5 MB gzip) instead and costs browser load/memory.
  Neither was tested as a packaged Go release; A's helper could later be embedded in the Go binary and
  extracted at startup if a single-file distribution is required (**[inferred]**, not tested).
- **[known]** A's Harper 3.4.0 catches two grammar errors 0.25.x misses (`Their is`→`There`,
  `I decides`→`decide`) and often gives better spelling suggestions than 0.25.x/B 3.2.0 (`guard` vs
  `gourd`, `receive` vs `relieve`, `coming` vs `cumming`, `friend` vs `fend`, `whisper` vs `wisher`);
  the cost is a newer binary with slightly different wording and suggestions (exact pair agreement with
  the 0.25.x baseline: A 19/30 checked, B 17/30 checked; both preserve issue presence on 28/30 and agree
  with each other on all 30 checked inputs' issue presence).
- **Ideal fix:** run `harper-ls` as a persistent stdio child (configured with temp dictionary paths and
  pre-warmed at server start) behind the existing `TextChecker` port, keeping `POST /action/check` and the
  dashboard byte-for-byte unchanged until a measured reason justifies moving the check into the browser.

## 7. Skipped or limited steps

- **[known]** Windows binary and musl binary were not downloaded/extracted; only release asset names/sizes
  were read and the Linux gnu binary was run. (Stopped there because Linux gnu was sufficient to measure
  the process design.)
- **[known]** Browser measurement used the inlined bundle only; separate-wasm load timing was not run
  (sizes were measured from files).
- **[known]** No Go server code was wired and no spec/browser test suite was run (ticket is a throwaway
  spike; harnesses live in `tmp/harper-spike/a` and `b`). No long-lived server was left running.
- **[known]** No `.env` was read; no tracked file in either repo was changed; nothing was committed.
- **[known]** Baseline timing is lint-only inside a release Rust binary, not the Rust HTTP server's
  end-to-end timing; baseline helper/server memory was not measured.
- **[known]** `harper-cli` was probed for feasibility/timing only (not run over all 35 inputs); it does
  not provide a persistent protocol or structured suggestion objects.
